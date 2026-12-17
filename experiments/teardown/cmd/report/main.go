// Command report turns the experiment's JSON lines into Markdown tables.
//
//	go run ./cmd/report results-normal.jsonl results-race.jsonl
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
)

type row struct {
	Run             string   `json:"run"`
	Go              string   `json:"go"`
	Scenario        string   `json:"scenario"`
	Mode            string   `json:"mode"`
	Rep             int      `json:"rep"`
	Probe           string   `json:"probe"`
	Trigger         string   `json:"trigger"`
	LateAfterMS     float64  `json:"late_after_ms"`
	HandlerDoneMS   *float64 `json:"handler_done_ms"`
	PhoneClosedMS   *float64 `json:"phone_socket_closed_ms"`
	LastToPhoneMS   *float64 `json:"last_forward_to_phone_ms"`
	LastToBackendMS *float64 `json:"last_forward_to_backend_ms"`
	LateToPhone     int64    `json:"bytes_to_phone_late"`
	LateToBackend   int64    `json:"bytes_to_backend_late"`
	PhoneSawEndMS   *float64 `json:"phone_saw_end_ms"`
	ReadAfterResume int64    `json:"phone_bytes_after_resume"`
	StallConfirmed  *bool    `json:"stall_confirmed"`
	ShutdownMS      *float64 `json:"shutdown_returned_ms"`
	NewSessionBytes *int64   `json:"new_session_bytes"`
	Pass            bool     `json:"pass"`
}

var order = []string{
	"stalled-relay", "busy-relays-29:50", "half-closed-backend", "admission-to-upgrade",
	"sign-out", "replacement", "shutdown", "stalled-download",
}

func main() {
	for _, path := range os.Args[1:] {
		rows, err := read(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if len(rows) == 0 {
			continue
		}
		table(rows)
	}
}

func read(path string) ([]row, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var rows []row
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var r row
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			return nil, err
		}
		rows = append(rows, r)
	}
	return rows, sc.Err()
}

func table(rows []row) {
	r0 := rows[0]
	reps := 0
	for _, r := range rows {
		reps = max(reps, r.Rep)
	}
	fmt.Printf("### %s run · %s · %d repetitions · late after %.0f ms\n\n", strings.ToUpper(r0.Run[:1])+r0.Run[1:], r0.Go, reps, r0.LateAfterMS)
	fmt.Println("Times are milliseconds after the trigger, median / maximum over every probe and repetition. Late bytes are maxima. Read after resume is the range over stalled probes. The measures are defined in README.md.")
	fmt.Println()
	fmt.Println("| Scenario | Trigger | Mode | Passed (published rule) | Handler done | Close started | Last phone write returning bytes | Late bytes to phone | Late bytes to backend | Read after resume | Phone saw end | Consistent with backpressure | Other |")
	fmt.Println("| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |")
	for _, sc := range order {
		for _, mode := range []string{"cancel-only", "corrected"} {
			var sel []row
			for _, r := range rows {
				if r.Scenario == sc && r.Mode == mode {
					sel = append(sel, r)
				}
			}
			if len(sel) == 0 {
				continue
			}
			pass, stall, stallN := 0, 0, 0
			var done, closed, last, sawEnd []float64
			resumeMin, resumeMax, resumeN := int64(math.MaxInt64), int64(0), 0
			var nullDone, nullClosed int
			var latePhone, lateBackend int64
			var shutdown []float64
			newMin := int64(math.MaxInt64)
			hasNew := false
			for _, r := range sel {
				if r.Pass {
					pass++
				}
				if r.HandlerDoneMS != nil {
					done = append(done, *r.HandlerDoneMS)
				} else {
					nullDone++
				}
				if r.PhoneClosedMS != nil {
					closed = append(closed, *r.PhoneClosedMS)
				} else {
					nullClosed++
				}
				if r.LastToPhoneMS != nil {
					last = append(last, *r.LastToPhoneMS)
				}
				if r.PhoneSawEndMS != nil {
					sawEnd = append(sawEnd, *r.PhoneSawEndMS)
				}
				if r.StallConfirmed != nil {
					resumeN++
					resumeMin = min(resumeMin, r.ReadAfterResume)
					resumeMax = max(resumeMax, r.ReadAfterResume)
				}
				latePhone = max(latePhone, r.LateToPhone)
				lateBackend = max(lateBackend, r.LateToBackend)
				if r.StallConfirmed != nil {
					stallN++
					if *r.StallConfirmed {
						stall++
					}
				}
				if r.ShutdownMS != nil {
					shutdown = append(shutdown, *r.ShutdownMS)
				}
				if r.NewSessionBytes != nil {
					hasNew = true
					newMin = min(newMin, *r.NewSessionBytes)
				}
			}
			stallCell := "–"
			if stallN > 0 {
				stallCell = fmt.Sprintf("%d/%d", stall, stallN)
			}
			resumeCell := "–"
			if resumeN > 0 {
				resumeCell = fmt.Sprintf("%d–%d", resumeMin, resumeMax)
			}
			var other []string
			if len(shutdown) > 0 {
				other = append(other, "shutdown returned "+medMax(shutdown, 0))
			}
			if hasNew {
				other = append(other, fmt.Sprintf("new session read ≥ %d bytes", newMin))
			}
			otherCell := "–"
			if len(other) > 0 {
				otherCell = strings.Join(other, "; ")
			}
			fmt.Printf("| %s | %s | %s | %d/%d | %s | %s | max %s | %d | %d | %s | %s | %s | %s |\n",
				sc, sel[0].Trigger, mode, pass, len(sel),
				medMax(done, nullDone), medMax(closed, nullClosed), maxOf(last),
				latePhone, lateBackend, resumeCell, medMax(sawEnd, 0), stallCell, otherCell)
		}
	}
	fmt.Println()
}

func medMax(v []float64, missing int) string {
	if len(v) == 0 {
		return "never"
	}
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	med := s[len(s)/2]
	if len(s)%2 == 0 {
		med = (s[len(s)/2-1] + s[len(s)/2]) / 2
	}
	out := fmt.Sprintf("%.1f / %.1f", med, s[len(s)-1])
	if missing > 0 {
		out += fmt.Sprintf(" (%d never)", missing)
	}
	return out
}

func maxOf(v []float64) string {
	if len(v) == 0 {
		return "–"
	}
	m := v[0]
	for _, x := range v {
		m = math.Max(m, x)
	}
	return fmt.Sprintf("%.1f", m)
}
