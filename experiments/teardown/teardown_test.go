package teardownexp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strconv"
	"sync"
	"syscall"
	"testing"
	"time"
)

// Scenario timing, scaled down from 1,800 seconds. What matters is whether
// traffic ends at the trigger, not the absolute length of a session.
const (
	lifetime     = 2500 * time.Millisecond // deadline scenarios
	longLifetime = 30 * time.Second        // scenarios ended by another trigger
	earlyTrigger = 1200 * time.Millisecond // sign-out, replacement, shutdown
	readBefore   = 500 * time.Millisecond  // a stalled phone reads this long first
	resumeAfter  = 1000 * time.Millisecond // stalled phones resume this long after the trigger
	observeAfter = 2200 * time.Millisecond // observation ends this long after the trigger
	lastMinute   = 300 * time.Millisecond  // "opened at 29:50", scaled
)

type probeKey struct{}
type connKey struct{}

// lateAfter is the allowance after the trigger for a write already in
// flight. Race detection slows everything down, so it gets more.
func lateAfter() time.Duration {
	if raceEnabled {
		return 500 * time.Millisecond
	}
	return 100 * time.Millisecond
}

// ---- backend: stands in for MeshCentral ----

type backend struct {
	srv   *http.Server
	url   *url.URL
	mu    sync.Mutex
	conns []net.Conn
}

func startBackend(t *testing.T) *backend {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	b := &backend{url: &url.URL{Scheme: "http", Host: ln.Addr().String()}}
	b.srv = &http.Server{Handler: http.HandlerFunc(b.serve), ErrorLog: log.New(io.Discard, "", 0)}
	go b.srv.Serve(ln)
	return b
}

func (b *backend) serve(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/relay":
		conn, brw, err := http.NewResponseController(w).Hijack()
		if err != nil {
			return
		}
		b.mu.Lock()
		b.conns = append(b.conns, conn)
		b.mu.Unlock()
		defer conn.Close()
		fmt.Fprint(brw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: test-relay\r\nConnection: Upgrade\r\n\r\n")
		if brw.Flush() != nil {
			return
		}
		chunk := make([]byte, 1024)
		switch r.URL.Query().Get("mode") {
		case "halfclose":
			// Send some data, then close the write side cleanly and keep reading.
			for i := 0; i < 8; i++ {
				if _, err := conn.Write(chunk); err != nil {
					return
				}
			}
			_ = conn.(*net.TCPConn).CloseWrite()
			_, _ = io.Copy(io.Discard, brw)
		default: // "stream": send as fast as the path allows, read whatever arrives
			go func() { _, _ = io.Copy(io.Discard, brw) }()
			for {
				if _, err := conn.Write(chunk); err != nil {
					return
				}
			}
		}
	case "/download":
		w.Header().Set("Content-Type", "application/octet-stream")
		rc := http.NewResponseController(w)
		chunk := make([]byte, 32*1024)
		for {
			if _, err := w.Write(chunk); err != nil {
				return
			}
			if rc.Flush() != nil {
				return
			}
		}
	default:
		http.NotFound(w, r)
	}
}

func (b *backend) close() {
	_ = b.srv.Close()
	b.mu.Lock()
	for _, c := range b.conns {
		_ = c.Close()
	}
	b.mu.Unlock()
}

// ---- gateway under test ----

type rig struct {
	gw   *Gateway
	srv  *http.Server
	addr string
	rec  *recorder
	be   *backend
}

func startRig(t *testing.T, mode Mode) *rig {
	be := startBackend(t)
	rec := newRecorder()
	transport := &http.Transport{
		DisableKeepAlives: true,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			c, err := (&net.Dialer{}).DialContext(ctx, network, addr)
			if err != nil {
				return nil, err
			}
			l := &connLog{}
			if id, ok := ctx.Value(probeKey{}).(string); ok {
				rec.update(id, func(p *probe) { p.backend = l })
			}
			return &countConn{TCPConn: c.(*net.TCPConn), log: l}, nil
		},
	}
	gw := NewGateway(mode, be.url, transport)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	r := &rig{gw: gw, addr: ln.Addr().String(), rec: rec, be: be}
	r.srv = &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			id := req.Header.Get("X-Probe-ID")
			if cc, ok := req.Context().Value(connKey{}).(*countConn); ok {
				rec.update(id, func(p *probe) { p.phone = cc.log })
			}
			defer func() { rec.update(id, func(p *probe) { p.doneAt = time.Now() }) }()
			gw.ServeHTTP(w, req.WithContext(context.WithValue(req.Context(), probeKey{}, id)))
		}),
		ConnContext: func(ctx context.Context, c net.Conn) context.Context {
			return context.WithValue(ctx, connKey{}, c)
		},
		ErrorLog: log.New(io.Discard, "", 0),
	}
	go r.srv.Serve(smallBufListener{ln})
	return r
}

func (r *rig) close() {
	r.gw.EndAll()
	_ = r.srv.Close()
	r.be.close()
}

// ---- phone: stands in for Serve and the phone behind it ----

func dialPhone(addr string) (net.Conn, error) {
	d := net.Dialer{Control: func(_, _ string, rc syscall.RawConn) error {
		var serr error
		if err := rc.Control(func(fd uintptr) {
			serr = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_RCVBUF, phoneRcvBuf)
		}); err != nil {
			return err
		}
		return serr
	}}
	return d.Dial("tcp", addr)
}

func openRelay(addr, session, id, mode string) (net.Conn, *bufio.Reader, error) {
	c, err := dialPhone(addr)
	if err != nil {
		return nil, nil, err
	}
	fmt.Fprintf(c, "GET /relay?mode=%s HTTP/1.1\r\nHost: gateway\r\nConnection: Upgrade\r\nUpgrade: test-relay\r\nCookie: gw=%s\r\nX-Probe-ID: %s\r\n\r\n", mode, session, id)
	br := bufio.NewReader(c)
	resp, err := http.ReadResponse(br, nil)
	if err != nil {
		c.Close()
		return nil, nil, err
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		c.Close()
		return nil, nil, fmt.Errorf("relay %s: status %d", id, resp.StatusCode)
	}
	return c, br, nil
}

func openDownload(addr, session, id string) (net.Conn, *bufio.Reader, error) {
	c, err := dialPhone(addr)
	if err != nil {
		return nil, nil, err
	}
	fmt.Fprintf(c, "GET /download HTTP/1.1\r\nHost: gateway\r\nConnection: close\r\nCookie: gw=%s\r\nX-Probe-ID: %s\r\n\r\n", session, id)
	br := bufio.NewReader(c)
	resp, err := http.ReadResponse(br, nil)
	if err != nil {
		c.Close()
		return nil, nil, err
	}
	if resp.StatusCode != http.StatusOK {
		c.Close()
		return nil, nil, fmt.Errorf("download %s: status %d", id, resp.StatusCode)
	}
	return c, br, nil // The raw body follows in br.
}

// phoneStall reads for readBefore, then stops reading until resumeAt, then
// reads until the connection ends or stopAt.
func phoneStall(c net.Conn, br *bufio.Reader, id string, resumeAt, stopAt time.Time, rec *recorder) {
	buf := make([]byte, 1024)
	until := time.Now().Add(readBefore)
	_ = c.SetReadDeadline(until)
	for time.Now().Before(until) {
		if _, err := br.Read(buf); err != nil {
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				break
			}
			rec.update(id, func(p *probe) { p.sawEndAt = time.Now() })
			return
		}
	}
	rec.update(id, func(p *probe) { p.stalled = true })
	time.Sleep(time.Until(resumeAt))
	_ = c.SetReadDeadline(stopAt)
	var n int64
	for {
		k, err := br.Read(buf)
		n += int64(k)
		if err != nil {
			var ne net.Error
			end := time.Now()
			rec.update(id, func(p *probe) {
				p.readAfterResume = n
				if !(errors.As(err, &ne) && ne.Timeout()) {
					p.sawEndAt = end
				}
			})
			return
		}
	}
}

// phoneBusy reads and writes continuously until the connection ends or stopAt.
func phoneBusy(c net.Conn, br *bufio.Reader, id string, stopAt time.Time, rec *recorder) {
	_ = c.SetDeadline(stopAt)
	go func() {
		out := make([]byte, 512)
		for time.Now().Before(stopAt) {
			if _, err := c.Write(out); err != nil {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
	buf := make([]byte, 1024)
	for {
		if _, err := br.Read(buf); err != nil {
			var ne net.Error
			if !(errors.As(err, &ne) && ne.Timeout()) {
				rec.update(id, func(p *probe) { p.sawEndAt = time.Now() })
			}
			return
		}
	}
}

// phoneHalfClosed reads until the backend's half-close arrives, stays idle
// until resumeAt, then sends a little data and waits for the end.
func phoneHalfClosed(c net.Conn, br *bufio.Reader, id string, resumeAt, stopAt time.Time, rec *recorder) {
	_ = c.SetReadDeadline(stopAt)
	_, _ = io.Copy(io.Discard, br) // Returns at the half-close.
	time.Sleep(time.Until(resumeAt))
	_, _ = c.Write(make([]byte, 1024))
	buf := make([]byte, 1024)
	for {
		if _, err := br.Read(buf); err != nil {
			var ne net.Error
			if !(errors.As(err, &ne) && ne.Timeout()) {
				rec.update(id, func(p *probe) { p.sawEndAt = time.Now() })
			}
			return
		}
	}
}

// ---- results ----

type row struct {
	Run             string   `json:"run"`
	Go              string   `json:"go"`
	Scenario        string   `json:"scenario"`
	Mode            Mode     `json:"mode"`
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
	StallConfirmed  *bool    `json:"stall_confirmed,omitempty"`
	ShutdownMS      *float64 `json:"shutdown_returned_ms,omitempty"`
	NewSessionBytes *int64   `json:"new_session_bytes,omitempty"`
	Pass            bool     `json:"pass"`
}

func ms(t, trigger time.Time) *float64 {
	if t.IsZero() {
		return nil
	}
	v := float64(t.Sub(trigger).Microseconds()) / 1000
	return &v
}

// judge turns one probe into a row. A probe passes when, before the stalled
// phone resumes, the gateway has finished the handler and closed the phone's
// socket, and nothing was forwarded in either direction after the trigger
// plus the in-flight allowance.
func judge(p probe, trigger time.Time) row {
	late := trigger.Add(lateAfter())
	resume := trigger.Add(resumeAfter)
	var r row
	r.LateAfterMS = float64(lateAfter().Milliseconds())

	phoneWrites, closedAt := p.phone.snapshot()
	backendWrites, _ := p.backend.snapshot()

	var lastPhone, lastBackend, lastPhoneBefore time.Time
	for _, w := range phoneWrites {
		lastPhone = w.t
		if w.t.After(late) {
			r.LateToPhone += int64(w.n)
		}
		if !w.t.After(trigger) {
			lastPhoneBefore = w.t
		}
	}
	for _, w := range backendWrites {
		lastBackend = w.t
		if w.t.After(late) {
			r.LateToBackend += int64(w.n)
		}
	}
	r.HandlerDoneMS = ms(p.doneAt, trigger)
	r.PhoneClosedMS = ms(closedAt, trigger)
	r.LastToPhoneMS = ms(lastPhone, trigger)
	r.LastToBackendMS = ms(lastBackend, trigger)
	r.PhoneSawEndMS = ms(p.sawEndAt, trigger)
	r.ReadAfterResume = p.readAfterResume
	if p.stalled {
		// The gateway was blocked writing to the phone when the trigger came:
		// no write to the phone completed in the 200 ms before it.
		ok := lastPhoneBefore.IsZero() || trigger.Sub(lastPhoneBefore) >= 200*time.Millisecond
		r.StallConfirmed = &ok
	}
	r.Pass = !p.doneAt.IsZero() && p.doneAt.Before(resume) &&
		!closedAt.IsZero() && closedAt.Before(resume) &&
		r.LateToPhone == 0 && r.LateToBackend == 0
	return r
}

// ---- scenarios ----

type scenario struct {
	name    string
	trigger string
	run     func(t *testing.T, r *rig) (trigger time.Time, extra func(*row))
}

func await(wg *sync.WaitGroup) { wg.Wait() }

var scenarios = []scenario{
	{"stalled-relay", "deadline", func(t *testing.T, r *rig) (time.Time, func(*row)) {
		s := r.gw.SignIn("owner", lifetime)
		c, br, err := openRelay(r.addr, s.ID, "relay", "stream")
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		phoneStall(c, br, "relay", s.Deadline.Add(resumeAfter), s.Deadline.Add(observeAfter), r.rec)
		return s.Deadline, nil
	}},
	{"busy-relays-29:50", "deadline", func(t *testing.T, r *rig) (time.Time, func(*row)) {
		s := r.gw.SignIn("owner", lifetime)
		var wg sync.WaitGroup
		stop := s.Deadline.Add(observeAfter)
		a, abr, err := openRelay(r.addr, s.ID, "relay-a", "stream")
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()
		wg.Add(1)
		go func() { defer wg.Done(); phoneBusy(a, abr, "relay-a", stop, r.rec) }()
		time.Sleep(time.Until(s.Deadline.Add(-lastMinute)))
		b, bbr, err := openRelay(r.addr, s.ID, "relay-b", "stream")
		if err != nil {
			t.Fatal(err)
		}
		defer b.Close()
		wg.Add(1)
		go func() { defer wg.Done(); phoneBusy(b, bbr, "relay-b", stop, r.rec) }()
		await(&wg)
		return s.Deadline, nil
	}},
	{"half-closed-backend", "deadline", func(t *testing.T, r *rig) (time.Time, func(*row)) {
		s := r.gw.SignIn("owner", lifetime)
		c, br, err := openRelay(r.addr, s.ID, "relay", "halfclose")
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		phoneHalfClosed(c, br, "relay", s.Deadline.Add(resumeAfter), s.Deadline.Add(observeAfter), r.rec)
		return s.Deadline, nil
	}},
	{"admission-to-upgrade", "deadline", func(t *testing.T, r *rig) (time.Time, func(*row)) {
		s := r.gw.SignIn("owner", lifetime)
		// Admit the request 200 ms before the deadline and hold the upgrade
		// until 600 ms after it, beyond both in-flight allowances.
		hold := func(s *Session) { time.Sleep(time.Until(s.Deadline.Add(600 * time.Millisecond))) }
		r.gw.beforeHijack.Store(&hold)
		time.Sleep(time.Until(s.Deadline.Add(-200 * time.Millisecond)))
		c, br, err := openRelay(r.addr, s.ID, "relay", "stream")
		if err == nil {
			defer c.Close()
			phoneStall(c, br, "relay", s.Deadline.Add(resumeAfter), s.Deadline.Add(observeAfter), r.rec)
		} else {
			r.rec.update("relay", func(p *probe) { p.sawEndAt = time.Now() })
			time.Sleep(time.Until(s.Deadline.Add(observeAfter)))
		}
		return s.Deadline, nil
	}},
	{"sign-out", "sign-out", func(t *testing.T, r *rig) (time.Time, func(*row)) {
		s := r.gw.SignIn("owner", longLifetime)
		trigger := time.Now().Add(earlyTrigger)
		resume, stop := trigger.Add(resumeAfter), trigger.Add(observeAfter)
		var wg sync.WaitGroup
		stalled, sbr, err := openRelay(r.addr, s.ID, "stalled-relay", "stream")
		if err != nil {
			t.Fatal(err)
		}
		defer stalled.Close()
		busy, bbr, err := openRelay(r.addr, s.ID, "busy-relay", "stream")
		if err != nil {
			t.Fatal(err)
		}
		defer busy.Close()
		dl, dbr, err := openDownload(r.addr, s.ID, "stalled-download")
		if err != nil {
			t.Fatal(err)
		}
		defer dl.Close()
		wg.Add(3)
		go func() { defer wg.Done(); phoneStall(stalled, sbr, "stalled-relay", resume, stop, r.rec) }()
		go func() { defer wg.Done(); phoneBusy(busy, bbr, "busy-relay", stop, r.rec) }()
		go func() { defer wg.Done(); phoneStall(dl, dbr, "stalled-download", resume, stop, r.rec) }()
		time.Sleep(time.Until(trigger))
		trigger = time.Now()
		r.gw.SignOut(s.ID)
		await(&wg)
		return trigger, nil
	}},
	{"replacement", "new sign-in", func(t *testing.T, r *rig) (time.Time, func(*row)) {
		s := r.gw.SignIn("owner", longLifetime)
		trigger := time.Now().Add(earlyTrigger)
		resume, stop := trigger.Add(resumeAfter), trigger.Add(observeAfter)
		c, br, err := openRelay(r.addr, s.ID, "relay", "stream")
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		var wg sync.WaitGroup
		wg.Add(1)
		go func() { defer wg.Done(); phoneStall(c, br, "relay", resume, stop, r.rec) }()
		time.Sleep(time.Until(trigger))
		trigger = time.Now()
		s2 := r.gw.SignIn("owner", longLifetime)
		// The new session must work.
		var got int64
		if n, nbr, err := openRelay(r.addr, s2.ID, "new-relay", "stream"); err == nil {
			_ = n.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
			got, _ = io.Copy(io.Discard, nbr)
			n.Close()
		}
		await(&wg)
		return trigger, func(row *row) { row.NewSessionBytes = &got }
	}},
	{"shutdown", "shutdown", func(t *testing.T, r *rig) (time.Time, func(*row)) {
		s := r.gw.SignIn("owner", longLifetime)
		trigger := time.Now().Add(earlyTrigger)
		resume, stop := trigger.Add(resumeAfter), trigger.Add(observeAfter)
		var wg sync.WaitGroup
		relay, rbr, err := openRelay(r.addr, s.ID, "stalled-relay", "stream")
		if err != nil {
			t.Fatal(err)
		}
		defer relay.Close()
		dl, dbr, err := openDownload(r.addr, s.ID, "stalled-download")
		if err != nil {
			t.Fatal(err)
		}
		defer dl.Close()
		wg.Add(2)
		go func() { defer wg.Done(); phoneStall(relay, rbr, "stalled-relay", resume, stop, r.rec) }()
		go func() { defer wg.Done(); phoneStall(dl, dbr, "stalled-download", resume, stop, r.rec) }()
		time.Sleep(time.Until(trigger))
		trigger = time.Now()
		var returned time.Time
		done := make(chan struct{})
		go func() {
			// Both modes end every session first: CancelOnly by cancelling,
			// Corrected by cancelling and closing. Then graceful shutdown,
			// bounded at 3 seconds.
			r.gw.EndAll()
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			_ = r.srv.Shutdown(ctx)
			cancel()
			returned = time.Now()
			close(done)
		}()
		await(&wg)
		<-done
		return trigger, func(row *row) { row.ShutdownMS = ms(returned, trigger) }
	}},
	{"stalled-download", "deadline", func(t *testing.T, r *rig) (time.Time, func(*row)) {
		s := r.gw.SignIn("owner", lifetime)
		c, br, err := openDownload(r.addr, s.ID, "download")
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		phoneStall(c, br, "download", s.Deadline.Add(resumeAfter), s.Deadline.Add(observeAfter), r.rec)
		return s.Deadline, nil
	}},
}

func TestTeardown(t *testing.T) {
	reps := 3
	if v, err := strconv.Atoi(os.Getenv("TEARDOWN_REPS")); err == nil && v > 0 {
		reps = v
	}
	run := "normal"
	if raceEnabled {
		run = "race"
	}
	out := os.Getenv("TEARDOWN_RESULTS")
	if out == "" {
		out = t.TempDir() + "/results.jsonl"
	}
	f, err := os.OpenFile(out, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	enc := json.NewEncoder(f)

	for _, sc := range scenarios {
		for _, mode := range []Mode{CancelOnly, Corrected} {
			for rep := 1; rep <= reps; rep++ {
				name := fmt.Sprintf("%s/%s/%d", sc.name, mode, rep)
				t.Run(name, func(t *testing.T) {
					r := startRig(t, mode)
					trigger, extra := sc.run(t, r)
					r.close()
					time.Sleep(100 * time.Millisecond)
					r.rec.mu.Lock()
					ids := make([]string, 0, len(r.rec.probes))
					for id := range r.rec.probes {
						ids = append(ids, id)
					}
					r.rec.mu.Unlock()
					for _, id := range ids {
						if id == "new-relay" {
							continue
						}
						row := judge(r.rec.view(id), trigger)
						row.Run, row.Go, row.Scenario, row.Mode, row.Rep, row.Probe, row.Trigger =
							run, runtime.Version(), sc.name, mode, rep, id, sc.trigger
						if extra != nil {
							extra(&row)
						}
						if err := enc.Encode(row); err != nil {
							t.Fatal(err)
						}
						if mode == Corrected && !row.Pass {
							t.Errorf("%s: corrected mode failed: %+v", id, row)
						}
						if row.StallConfirmed != nil && !*row.StallConfirmed {
							t.Logf("%s: stall not confirmed", id)
						}
						if row.NewSessionBytes != nil && *row.NewSessionBytes == 0 {
							t.Errorf("%s: the new session did not work", id)
						}
					}
				})
			}
		}
	}
}
