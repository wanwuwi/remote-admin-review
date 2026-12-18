# Teardown experiment

Throwaway code that tests the claim the gateway design rests on: that a Go reverse proxy can end every connection of a sign-in session at its deadline, and at once on sign-out, replacement or shutdown. It is not the gateway. It ran in an isolated cloud workspace, and nothing here runs on the PC. Results are in [RESULTS.md](RESULTS.md).

## What is compared

- **cancel-only**, the control. Each forwarded request's context is derived from the session, and ending the session cancels it. This is the mechanism the first draft of the [feasibility note](../../GATEWAY-FEASIBILITY.md) relied on.
- **corrected**. As the control, and the gateway also records each phone-side socket that the proxy takes over and closes it itself, with an immediate reset, when the session ends. An ordinary response gets a write deadline equal to the session's deadline, moved to now when the session ends. This is "How C would end them" in the feasibility note. The Rev 10 reviews found gaps in this code that C must not copy, listed in [RESULTS.md](RESULTS.md#what-cs-specification-needs).

Both modes use the same code path through Go 1.27.5's `httputil.ReverseProxy` and the same measurements. The difference is in [gateway.go](gateway.go): `Session.End`, `hijackWriter` and the write deadline in `ServeHTTP`.

## Set-up

- Go 1.27.5 built from its pinned source, commit `f5502b7`, on Linux amd64 with 2 CPUs, over loopback TCP.
- A backend standing in for MeshCentral. Its relays answer an HTTP/1.1 upgrade to a test protocol, `test-relay`, then carry raw bytes: they either stream as fast as the path allows or send 8 KiB and close their write side. They are synthetic, not WebSocket. Its download never ends.
- A phone client standing in for Serve and the phone, speaking plain HTTP/1.1 to the gateway. Its receive buffer is 4 KiB, and the gateway's sockets towards it have a 4 KiB send buffer. The small buffers are meant to make a phone that stops reading block the gateway's writes quickly, but the experiment did not measure when blocking began [S7-10D].
- The session lifetime is scaled from 1,800 seconds to 2.5 seconds. Sign-out, replacement and shutdown come 1.2 seconds into a 30-second session. The late relay opens 300 ms before the deadline, 12% of the session. A strict scaling of 29:50 would be 13.9 ms, so the scenario name overstates it.
- A stalled phone reads for 500 ms, stops reading, and resumes 1 second after the trigger. Observation ends 2.2 seconds after the trigger.

## Scenarios

| Scenario | Trigger | What happens |
| --- | --- | --- |
| stalled-relay | Deadline | The backend streams and the phone stops reading |
| busy-relays-29:50 | Deadline | One relay busy from the start and a second opened 300 ms before the deadline, both busy in both directions |
| half-closed-backend | Deadline | The backend sends 8 KiB and closes its write side, and the phone stays idle |
| admission-to-upgrade | Deadline | A request is admitted 200 ms before the deadline and its upgrade is held until 600 ms after it |
| sign-out | Sign-out | A stalled relay, a busy relay and a stalled download, then sign-out |
| replacement | New sign-in | A stalled relay, then a new sign-in by the same user. A relay on the new session must work |
| shutdown | Shutdown | A stalled relay and a stalled download. The gateway ends every session, then shuts down gracefully within 3 seconds |
| stalled-download | Deadline | An ordinary download, and the phone stops reading |

## Measures

For each request:

- **Handler done**: when the gateway's handler returned.
- **Close started**: when the gateway called close on its socket to the phone. The time is taken before the call, so it is not when the close completed. Backend closes are not timed.
- **Last write returning bytes**, to the phone or the backend: when the gateway's last write to that side returned with bytes written. The time is taken after the write returns, so it is not when the bytes were forwarded.
- **Late bytes**: bytes in writes that returned after the trigger plus an allowance for a write already in flight. The allowance is 100 ms, or 500 ms with the race detector. A write that returns inside the allowance is not counted, even if it began after the trigger, and a write that returns later may carry bytes queued before it.
- **Read after resume** and **phone saw end**: what the resumed phone read, and when it saw the connection end. A stalled phone sees the end only once it reads again, about 1,000 ms after the trigger.
- **Consistent with backpressure** (recorded as `stall_confirmed`): no write to the phone returned in the 200 ms before the trigger. An idle sender would pass this check too, so it does not prove the gateway was blocked.

A request passes when, before the stalled phone resumes, the gateway's handler has returned and the gateway has started closing its socket to the phone, and no late bytes were counted in either direction. This rule is loose: it allows up to 1,000 ms, and it does not fail a probe whose stall check failed. Every time is measured from the trigger.

## Running

With Go 1.27.5 on `PATH`, `./run.sh` runs the suite normally and then with `go test -race`, and writes `results-normal.jsonl`, `results-race.jsonl` and `tables.md`. `TEARDOWN_REPS` sets the number of repetitions, 3 by default. The code uses only the standard library.

## Limits

- Linux loopback, not Windows. Socket buffers, resets and timer resolution differ there. Final acceptance stays with the Windows lab (T02, T05, T12).
- No Tailscale Serve and no MeshCentral, so their own buffering and timeouts are not represented. Whether revoking the phone in Tailscale ends streams within a minute is still a lab question.
- No sign-in, TOTP, routes or header checks. Only teardown is tested.
- Time is scaled. The mechanisms do not depend on the session's length, but absolute timings in a 30-minute session will differ.
- The write log cannot tell a write in flight at the trigger from one that began after it, because it records only when each write returned.
- No uploads, and no second request on a phone connection. Stalled uploads and keep-alive reuse are untested.
- The rows are written before each test's verdict, and the exit status of each run was not recorded with them.
- Race-detector runs are slower. Their timings are reported separately and judged with the wider allowance.
