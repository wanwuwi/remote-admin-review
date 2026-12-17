---
reviewer: Antigravity
date: 2026-12-17
basis: c040a79
verdict: REVISE
---

# Revision 10 Teardown Experiment Review (`c040a79`)

- **PR:** `#8` (`teardown-experiment`, draft) compared against `main` (`1d6e7f2`) at commit `c040a79`.
- **In scope:** Revision 10 as feasibility evidence for gateway **C**'s teardown ([`RESULTS.md`](../experiments/teardown/RESULTS.md), [`README.md`](../experiments/teardown/README.md), [`gateway.go`](../experiments/teardown/gateway.go), [`teardown_test.go`](../experiments/teardown/teardown_test.go), [`probe_test.go`](../experiments/teardown/probe_test.go), and [`cmd/report/main.go`](../experiments/teardown/cmd/report/main.go)): method soundness and whether the results support the three proposals for **C**'s specification (`RESULTS.md:64–66`).
- **Out of scope (not reopened):** **C** as the experimental direction, **B** as a sign-in alternative only, a new sign-in ending the earlier session, `D6` staying open, Windows behaviour (left to the lab), and general design review.

## Verdict: `REVISE`

### Method Soundness & Summary
On Linux `amd64` loopback TCP (`go1.27.5` at `f5502b7`), the experiment's core comparison is **sound for hijacked WebSocket relays and stalled HTTP downloads**, and every cell in [`RESULTS.md`](../experiments/teardown/RESULTS.md) reconciles cleanly against `results-normal.jsonl` and `results-race.jsonl`:
- The **cancellation-only control** passes only `9/36` probes in both the normal and `-race` runs (passing only when both peers keep reading), confirming Rev 9's analysis: stalled relays, half-closed backends, admission-to-upgrade races, and stalled downloads stay open until the phone resumes (`1,000 ms`) and leak `28,680–36,864` late bytes (`4,096` bytes in `-race` admission-to-upgrade).
- The **corrected mechanism** passes `36/36` probes in both the normal and `-race` runs, ending non-held handlers and phone sockets within `0–3.084 ms` with `0` late bytes in either direction and zero `-race` reports.

However, **four must-fix gaps** and **three should-fix hygiene/reporting gaps** prevent freezing [`RESULTS.md`](../experiments/teardown/RESULTS.md)'s proposals and `gateway.go`'s mechanics directly into **C**'s specification:

### Direct Assessment of the Three Specification Proposals (`RESULTS.md:64–66`)
1. **Reset-closing every socket of an ended session (`RESULTS.md:64`):** **Not supported** by the results for ordinary HTTP sockets (never tested in `gateway.go`, `4–8 KiB` of pre-trigger queued bytes still reached resumed phones even with `SetLinger(0)` on relays, and blanket reset-closing `net/http`-owned sockets introduces keep-alive/Serve pool hazards).
2. **Resetting write deadlines after each request (`RESULTS.md:65`):** **Not supported / mischaracterised** (keep-alive reuse was never tested; Go 1.27.5 `server.go:2169` already clears the write deadline after `w.finishRequest()`, whereas `gateway.go:248–257` introduces an unsynchronised post-`ServeHTTP` `ResponseController` race and inverted LIFO defers).
3. **Ending sessions before shutdown (`RESULTS.md:66`):** **Supported in principle, requires two spec fixes** (must block new sign-ins/requests and close listeners before/with `EndAll()`, and wait boundedly on active hijacked handlers because `http.Server.Shutdown` returns without waiting for hijacked sockets).

In addition, **stalled HTTP uploads (`phone → gateway → backend`) were not tested**, and `gateway.go` does not bound `SetReadDeadline` on ordinary HTTP requests.

---

## Findings

### Must-Fix Findings

#### `R10-UPLOAD-READ` (`must_fix`) — Stalled HTTP uploads (`POST`/`PUT`) are untested and can hang in `ReverseProxy` body cleanup without `SetReadDeadline`
- **Test IDs:** `T02`, `T05`, `T12`
- **Evidence:**
  - `teardown_test.go` exercises only `GET /relay` and `GET /download` (`teardown_test.go:199–235`), and the fake backend's relay handler drains stdin unconditionally with `io.Copy(io.Discard, brw)` (`teardown_test.go:92, 94`). Across all 72 JSONL rows (including all 36 `cancel-only` rows), `bytes_to_backend_late` is `0`.
  - In [`gateway.go:246–258`](../experiments/teardown/gateway.go#L246-L258), `Corrected` mode sets `SetWriteDeadline` only and never sets `SetReadDeadline` (`server.go:501–503`).
  - Direct inspection of `golang/go@f5502b7` shows `httputil.ReverseProxy.ServeHTTP` registers `defer outreq.Body.Close()` (`src/net/http/httputil/reverseproxy.go:445`), and Go's `(*body).Close()` (`src/net/http/transfer.go:1003–1039`) drains up to `maxPostHandlerReadBytes` (256 KiB) via `io.CopyN(io.Discard, bodyLocked{b}, maxPostHandlerReadBytes+1)` (`transfer.go:1030`) on chunked uploads or bodies within 256 KiB of completion. If the phone stalls mid-upload when the deadline fires, sign-out occurs, or shutdown begins, `outreq.Body.Close()` and `w.reqBody.Close()` (`server.go:1741`) block until a read deadline (or direct socket closure) interrupts the socket read.
- **Consequence:** A stalled MeshCentral file upload or POST request can hang `ServeHTTP` and `http.Server.Shutdown` past 1,800 seconds and past `T12`'s one-minute cut-off, violating [`README.md:104`](../README.md#L104) (*"transfers in progress"*).
- **Smallest correction:** Extend **C**'s ordinary-request teardown design to apply a synchronised `SetReadDeadline` (capped at `s.Deadline` and moved to `time.Now()` on `s.End()`) or direct active-request connection close alongside `SetWriteDeadline`, and add a `stalled-upload` scenario covering chunked/`Content-Length` POST bodies before closing teardown verification.

#### `R10-KEEPALIVE-RACE` (`must_fix`) — Proposal #2 mischaracterises Go keep-alive deadline resets and `gateway.go` races `ResponseController` across `ServeHTTP` return
- **Test IDs:** `T02`, `T05`, `T12`
- **Evidence:**
  - Proposal #2 ([`RESULTS.md:65`](../experiments/teardown/RESULTS.md#L65)) claims a gateway must reset write deadlines when each request ends to protect keep-alive connections (`gateway.go:255–257`), yet **keep-alive reuse was never tested**: `openDownload` sends `Connection: close` (`teardown_test.go:223`) and the backend transport sets `DisableKeepAlives: true` (`teardown_test.go:141`).
  - Inspection of [`gateway.go:109–123, 246–258`](../experiments/teardown/gateway.go#L246-L258) against `golang/go@f5502b7` shows four concrete defects:
    1. **Post-return `ResponseController` race:** `src/net/http/responsecontroller.go:16` explicitly forbids using a `ResponseController` after `Handler.ServeHTTP` has returned. However, `s.End()` (`gateway.go:109–123`) copies `aborts` under `s.mu`, releases the lock, and calls `rc.SetWriteDeadline(time.Now())` (`:249`) with no synchronisation against `ServeHTTP` returning — risking use-after-return on a recycled `net/http` `response` and setting an expired write deadline on a persistent keep-alive connection (e.g. Tailscale Serve's connection pool) reused by a later request.
    2. **Inverted `defer` order:** `defer s.removeAbort(id)` (`:254`) executes **after** `defer rc.SetWriteDeadline(time.Time{})` (`:257`) in LIFO order, widening the window where `s.End()` runs after `:257` cleared the deadline.
    3. **Leaked deadline on early `!ok` return:** `rc.SetWriteDeadline(s.Deadline)` (`:248`) runs *before* `s.addAbort(...)` (`:249`). When `!ok`, `:251–252` returns without registering `:257`, leaving an expired deadline on `w`.
    4. **Redundant premature clear:** `src/net/http/server.go:2168–2169` already executes `c.rwc.SetWriteDeadline(time.Time{})` *after* `w.finishRequest()` before keep-alive reuse (and resets `SetReadDeadline` at `server.go:2188–2205`). Clearing `WriteDeadline` inside `ServeHTTP` (`gateway.go:257`) drops the deadline *before* `w.finishRequest()` flushes buffered tail bytes (`server.go:1718–1728`).
- **Consequence:** Copying `gateway.go:246–258` and Proposal #2 into **C**'s specification creates a keep-alive connection poisoning race behind Tailscale Serve, weakens response-flush deadline enforcement, and rests on zero keep-alive evidence.
- **Smallest correction:** Replace Proposal #2 ([`RESULTS.md:65`](../experiments/teardown/RESULTS.md#L65)) with three exact requirements for **C**: (1) rely on `net/http`'s post-`finishRequest()` deadline reset (`server.go:2169, 2188–2205`) instead of clearing deadlines prematurely inside `ServeHTTP`; (2) guard each registered abort callback with a per-request mutex and `done` flag set before `ServeHTTP` exits so `s.End()` never touches `ResponseController` after return, and never set deadlines before registration succeeds; and (3) add HTTP/1.1 keep-alive reuse probes (same connection across normal requests, deadline expiry, and replacement) to meet [`README.md:103`](../README.md#L103).

#### `R10-RESET-UNPROVEN` (`must_fix`) — Proposal #1 (`SetLinger(0)` on every socket) is untested for ordinary HTTP and unsafe on keep-alive pools
- **Test IDs:** `T02`, `T05`, `T12`
- **Evidence:**
  - Proposal #1 ([`RESULTS.md:64`](../experiments/teardown/RESULTS.md#L64)) recommends reset-closing every socket of an ended session because resumed phones read `12,288–17,416` bytes on corrected downloads vs `4,096–8,192` bytes on corrected relays (`0` late bytes in both).
  - As [`RESULTS.md:64`](../experiments/teardown/RESULTS.md#L64) notes, reset-closing ordinary HTTP sockets was **not tested**: `abortClose` (`gateway.go:129–134`) runs only on hijacked sockets (`:118–120, 287`).
  - Even with `SetLinger(0)`, `4–8 KiB` of data handed to the OS before the trigger still arrived at the resumed phone (and behind Tailscale Serve in production, Serve's own loopback read + tailnet send buffers sit between **C** and the phone). Conversely, invoking `SetLinger(0); Close()` on a `net.Conn` owned by `net/http`'s keep-alive loop (especially without synchronising against request completion via `ConnContext`) risks sending TCP RST across pooled connections; furthermore, `c.(interface{ SetLinger(int) error })` (`:130`) does not match `*tls.Conn` without unwrapping `NetConn()`.
- **Consequence:** Freezing Proposal #1 as a mandatory specification rule adds unverified keep-alive and Serve pool disruption risk for at most one kernel send buffer of lawfully pre-trigger loopback data.
- **Smallest correction:** Withdraw blanket Proposal #1 as unsupported by the evidence: retain `SetLinger(0)` only on hijacked relay sockets (never pooled, actually tested), and gate any optional ordinary-HTTP reset-close on a dedicated keep-alive + TLS `NetConn()` verification showing zero impact on pooled/replacement traffic.

#### `R10-SHUTDOWN-RACE` (`must_fix`) — Ending sessions before `http.Server.Shutdown` leaves a late-admission window and ignores hijacked-handler completion
- **Test IDs:** `T09`, `T11`, `T12`
- **Evidence:**
  - Proposal #3 ([`RESULTS.md:66`](../experiments/teardown/RESULTS.md#L66)) cites `shutdown returned 2 / 2` ms (`RESULTS.md:35, 58`) from `r.gw.EndAll()` followed by `r.srv.Shutdown(ctx)` (`teardown_test.go:548–550`).
  - Two race windows prevent specifying that sequence verbatim for **C**:
    1. `EndAll()` (`gateway.go:209–217`) sets no `closing` state and runs *before* `Shutdown` closes listeners (`server.go:3283`): a concurrent `SignIn` or already-accepted HTTP request entering `ServeHTTP` between `EndAll()` and `closeListenersLocked()` can start or attach a session that `EndAll()` never ends.
    2. `http.Server.Shutdown` (`server.go:3268–3272`) neither closes nor waits for hijacked connections; the `2 ms` shutdown return proves only that the non-hijacked download handler exited, not that hijacked relay goroutines finished `unregister()` or cleanup before process exit.
- **Consequence:** **C** could admit a late session during stop or terminate the process while hijacked handler cleanup or logging is still running.
- **Smallest correction:** Refine Proposal #3 ([`RESULTS.md:66`](../experiments/teardown/RESULTS.md#L66)) for **C**: (1) set a `closing` flag refusing new `SignIn` calls and requests, call `srv.Shutdown(ctx)` (closing listeners via `RegisterOnShutdown` or failing new admissions atomically with `EndAll()`), and end every session; and (2) track active hijacked handlers with a `sync.WaitGroup` and wait boundedly (well inside WinSW's `<stoptimeout>`) before exiting cleanly.

---

### Should-Fix Findings

#### `R10-JUDGE-STRICTNESS` (`should_fix`) — Probe pass criteria omit required stall enforcement, tight completion bounds, and post-revocation `401` denial
- **Test IDs:** `T02`, `T05`, `T12`
- **Evidence:** In `teardown_test.go:385–394, 622–624`, failed stall confirmation logs (`t.Logf`) without failing `r.Pass` (all 24 stalled probes per run showed `StallConfirmed = true`, so existing pass counts hold); `r.Pass` checks `doneAt` and `closedAt` against `resumeAfter` (`1,000 ms`) instead of `lateAfter` (`100 ms`/`500 ms`) for non-held scenarios; and neither `sign-out` nor `replacement` attempts a follow-up request with the old `s.ID` cookie to verify immediate HTTP `401` rejection (`T02`).
- **Consequence:** Re-runs or adapted lab harnesses using the same `judge()` logic would silently pass an un-stalled run or a `900 ms` hang with no late writes, and leave post-revocation cookie denial unmeasured.
- **Smallest correction:** Require `!p.stalled || *r.StallConfirmed` and scenario-appropriate `doneAt`/`closedAt` bounds in `judge()`, and add a post-trigger request assertion with the old cookie (`401`) in `sign-out` and `replacement` (either in any re-run or in **C**'s unit/lab harness).

#### `R10-REPORT-OMISSIONS` (`should_fix`) — `cmd/report` omits metrics cited by `RESULTS.md`, and race-run download closure exceeded `1 ms`
- **Test IDs:** `T02`, `T05`, `T12`
- **Evidence:** [`cmd/report/main.go:85, 153`](../experiments/teardown/cmd/report/main.go#L85) omits `phone_bytes_after_resume`, `phone_saw_end_ms`, and `last_forward_to_backend_ms` from the generated tables even though [`README.md:39, 41`](../experiments/teardown/README.md#L39) defines them under *Measures* and [`RESULTS.md:64`](../experiments/teardown/RESULTS.md#L64) relies on `phone_bytes_after_resume` (`4–8 KiB` vs `12–17 KiB`) for Proposal #1. Separately, [`RESULTS.md:11`](../experiments/teardown/RESULTS.md#L11) states `SetWriteDeadline(time.Now())` ended a stalled download *"within 1 ms"*: raw JSONL confirms `0.330–0.386 ms` in the normal run, whereas race-run repetition 1 recorded `handler_done_ms = 1.454` and `phone_socket_closed_ms = 1.298` (rounded to `1` by `%.0f` in `cmd/report/main.go:172`).
- **Consequence:** Readers cannot see the key `phone_bytes_after_resume` and `phone_saw_end_ms` metrics in the summary tables, and `RESULTS.md:11` slightly overstates the `-race` timing.
- **Smallest correction:** Add `phone_bytes_after_resume` (min/max or med/max) and `phone_saw_end_ms` to `cmd/report` (or a compact appendix in `RESULTS.md`), and qualify `RESULTS.md:11` to `"within 1 ms in the normal run (within 2 ms under the race detector)"`.

#### `R10-SPEC-HYGIENE` (`should_fix`) — Record three throwaway `gateway.go` shortcuts explicitly before freezing C's spec
- **Test IDs:** `T02`, `T05`, `T07`
- **Evidence:** Three shortcuts in [`gateway.go`](../experiments/teardown/gateway.go) are harmless for short tests but must not carry into **C**:
  1. `s.timer = time.AfterFunc(lifetime, s.End)` (`:178`) never removes expired `s.ID` entries from `g.sessions` (`:102–124`), leaking map entries over long runs.
  2. `out.Header.Del("Cookie")` (`:261`) wipes all cookies (including MeshCentral's own cookies), violating [`README.md:106`](../README.md#L106) (`remove [its own cookies] before forwarding to MeshCentral`).
  3. Returning `errSessionEnded` from `Hijack()` after `ResponseController.Hijack()` already succeeded (`:287–288`) causes `ReverseProxy` (`reverseproxy.go:860`) to invoke `ErrorHandler` on an already-hijacked writer (`ErrorLog` is `io.Discard` here at `:159`).
- **Consequence:** Copying those patterns verbatim into **C** leaks session memory, breaks MeshCentral cookies, or writes stray 502 responses onto closed hijacked sockets.
- **Smallest correction:** Note in [`experiments/teardown/README.md`](../experiments/teardown/README.md) or [`RESULTS.md`](../experiments/teardown/RESULTS.md) that **C**'s spec must delete expired sessions from its session map, strip only gateway cookies, and suppress `ErrorHandler` response writes on post-hijack errors (`errors.Is(err, errSessionEnded)`).

---

## Disposition Table

| ID | Priority | Target | Test IDs | Summary |
| :--- | :--- | :--- | :--- | :--- |
| `R10-UPLOAD-READ` | `must_fix` | `teardown_test.go`, `gateway.go:246–258`, C spec | `T02`, `T05`, `T12` | Add synchronised `SetReadDeadline`/close for ordinary HTTP requests (`transfer.go:1003–1039`) and test stalled POST uploads |
| `R10-KEEPALIVE-RACE` | `must_fix` | `RESULTS.md:65`, `gateway.go:246–258` | `T02`, `T05`, `T12` | Rewrite Proposal #2: rely on Go's `server.go:2169` reset, synchronise per-request abort handles, add HTTP/1.1 keep-alive tests |
| `R10-RESET-UNPROVEN` | `must_fix` | `RESULTS.md:64`, `gateway.go:129–134` | `T02`, `T05`, `T12` | Reject blanket ordinary-socket reset-close Proposal #1 as untested/unsafe for keep-alive pools; keep `SetLinger(0)` on hijacked sockets only |
| `R10-SHUTDOWN-RACE` | `must_fix` | `RESULTS.md:66`, `gateway.go:209–217` | `T09`, `T11`, `T12` | Prevent late `SignIn`/requests during shutdown and wait boundedly on hijacked-handler `WaitGroup` |
| `R10-JUDGE-STRICTNESS` | `should_fix` | `teardown_test.go:385–394, 467–521` | `T02`, `T05`, `T12` | Enforce `StallConfirmed`, tight timing bounds in `judge()`, and post-revocation `401` assertions |
| `R10-REPORT-OMISSIONS` | `should_fix` | `cmd/report/main.go:85, 153`, `RESULTS.md:11` | `T02`, `T05`, `T12` | Surface `phone_bytes_after_resume`/`phone_saw_end_ms` in tables and note `-race` `1.45 ms` sign-out download timing |
| `R10-SPEC-HYGIENE` | `should_fix` | `gateway.go:178, 261, 287–288`, `README.md` | `T02`, `T05`, `T07` | Flag session map cleanup, gateway-only cookie stripping, and post-hijack `ErrorHandler` guard for C's spec |

---

## Verification Basis

- **Repository basis:** `remote-admin-review`, PR `#8` (`teardown-experiment`), commit `c040a79` (`c040a79d51906376b2d402fc483d781f489dcc7a`) vs `main` (`1d6e7f2`).
- **Experiment artefacts & raw data audited:** `experiments/teardown/README.md`, `RESULTS.md`, `gateway.go`, `teardown_test.go`, `probe_test.go`, `cmd/report/main.go`, `race_off_test.go`, `race_on_test.go`, `go.mod`, `run.sh`, `results-normal.jsonl` (72 rows), and `results-race.jsonl` (72 rows), cross-checked programmatically.
- **Upstream runtime source inspected:** `golang/go@f5502b7` (`go1.27.5`: `src/net/http/httputil/reverseproxy.go`, `src/net/http/server.go`, `src/net/http/responsecontroller.go`, `src/net/http/transfer.go`).
- **Execution scope:** Read-only code, data, and source review; no code was run on the local PC and no host/network state was changed.
