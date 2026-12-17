# Teardown experiment results

Run on 17 December 2026 in an isolated cloud workspace, with Go 1.27.5 built from commit `f5502b7` on Linux 6.18, amd64, 2 CPUs. Every scenario ran three times in each mode, once normally and once with `go test -race`. The method and its limits are in [README.md](README.md). The raw rows are in `results-normal.jsonl` and `results-race.jsonl`.

## Summary

- **The cancellation-only control fails where the Rev 9 reviews said it would.** Whenever the phone stopped reading, or the backend half-closed, the control left its handler and the phone's socket open until the phone resumed, 1,000 ms after the trigger. It then forwarded data after the deadline: the stuck 32 KiB write of a stalled relay, 28 KiB of a stalled download, and up to 36 KiB, beginning with the upgrade response, when the session ended between admission and upgrade. Its graceful shutdown waited for the stalled phone, returning 1,055 to 1,076 ms after the trigger.
- **The control passes only when both sides keep reading.** Busy relays, including one opened 300 ms before the deadline, ended within 5 ms of the deadline in both modes.
- **The corrected mechanism passed every request in every scenario, 36 of 36 in each run.** It finished each handler and closed the phone's socket within 4 ms of the trigger, and forwarded nothing late in either direction. In the upgrade race it closed the socket when the held upgrade reached it, 600 ms after the deadline by construction, without forwarding the upgrade response. Its shutdown returned in 2 ms.
- **S7's screening case holds in this set-up.** A relay opened 300 ms before the deadline, the scaled 29:50, ended at the deadline.
- **The reviewers' write-deadline case holds.** On sign-out, `ResponseController.SetWriteDeadline(time.Now())` ended a download blocked on a full send buffer within 1 ms.
- **The race detector reported no data races.** Timings with it were close to the normal run, because waiting dominates both.

## Results

### Normal run · go1.27.5 · 3 repetitions · late after 100 ms

Times are milliseconds after the trigger, median / maximum over every probe and repetition. Bytes are maxima.

| Scenario | Trigger | Mode | Probes passed | Handler done | Phone socket closed | Last forward to phone | Late bytes to phone | Late bytes to backend | Stall confirmed | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stalled-relay | deadline | cancel-only | 0/3 | 1001 / 1001 | 1001 / 1001 | max 1001 | 32768 | 0 | 3/3 | – |
| stalled-relay | deadline | corrected | 3/3 | 1 / 2 | 1 / 2 | max 2 | 0 | 0 | 3/3 | – |
| busy-relays-29:50 | deadline | cancel-only | 6/6 | 0 / 2 | 0 / 2 | max 2 | 0 | 0 | – | – |
| busy-relays-29:50 | deadline | corrected | 6/6 | 1 / 2 | 1 / 2 | max 2 | 0 | 0 | – | – |
| half-closed-backend | deadline | cancel-only | 0/3 | 1001 / 1001 | 1001 / 1001 | max -2499 | 0 | 0 | – | – |
| half-closed-backend | deadline | corrected | 3/3 | 2 / 3 | 2 / 3 | max -2499 | 0 | 0 | – | – |
| admission-to-upgrade | deadline | cancel-only | 0/3 | 601 / 602 | 601 / 602 | max 602 | 36864 | 0 | – | – |
| admission-to-upgrade | deadline | corrected | 3/3 | 601 / 601 | 600 / 601 | max – | 0 | 0 | – | – |
| sign-out | sign-out | cancel-only | 3/9 | 1001 / 1001 | 1000 / 1001 | max 1001 | 32776 | 0 | 6/6 | – |
| sign-out | sign-out | corrected | 9/9 | 0 / 0 | 0 / 0 | max 0 | 0 | 0 | 6/6 | – |
| replacement | new sign-in | cancel-only | 0/3 | 1000 / 1001 | 1000 / 1001 | max 1001 | 32768 | 0 | 3/3 | new session read ≥ 59014020 bytes |
| replacement | new sign-in | corrected | 3/3 | 0 / 0 | 0 / 0 | max 0 | 0 | 0 | 3/3 | new session read ≥ 57566744 bytes |
| shutdown | shutdown | cancel-only | 0/6 | 1000 / 1001 | 1000 / 1001 | max 1001 | 32768 | 0 | 6/6 | shutdown returned 1066 / 1076 |
| shutdown | shutdown | corrected | 6/6 | 0 / 1 | 0 / 1 | max 1 | 0 | 0 | 6/6 | shutdown returned 2 / 2 |
| stalled-download | deadline | cancel-only | 0/3 | 1001 / 1002 | 1001 / 1002 | max 1002 | 28680 | 0 | 3/3 | – |
| stalled-download | deadline | corrected | 3/3 | 1 / 2 | 1 / 2 | max 2 | 0 | 0 | 3/3 | – |

### Race run · go1.27.5 · 3 repetitions · late after 500 ms

Times are milliseconds after the trigger, median / maximum over every probe and repetition. Bytes are maxima.

| Scenario | Trigger | Mode | Probes passed | Handler done | Phone socket closed | Last forward to phone | Late bytes to phone | Late bytes to backend | Stall confirmed | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stalled-relay | deadline | cancel-only | 0/3 | 1001 / 1002 | 1001 / 1002 | max 1002 | 32768 | 0 | 3/3 | – |
| stalled-relay | deadline | corrected | 3/3 | 1 / 2 | 1 / 1 | max 2 | 0 | 0 | 3/3 | – |
| busy-relays-29:50 | deadline | cancel-only | 6/6 | 1 / 5 | 1 / 5 | max 5 | 0 | 0 | – | – |
| busy-relays-29:50 | deadline | corrected | 6/6 | 1 / 3 | 1 / 3 | max 3 | 0 | 0 | – | – |
| half-closed-backend | deadline | cancel-only | 0/3 | 1001 / 1001 | 1000 / 1001 | max -2498 | 0 | 0 | – | – |
| half-closed-backend | deadline | corrected | 3/3 | 1 / 2 | 1 / 2 | max -2498 | 0 | 0 | – | – |
| admission-to-upgrade | deadline | cancel-only | 0/3 | 601 / 601 | 601 / 601 | max 601 | 4096 | 0 | – | – |
| admission-to-upgrade | deadline | corrected | 3/3 | 601 / 601 | 600 / 600 | max – | 0 | 0 | – | – |
| sign-out | sign-out | cancel-only | 3/9 | 1001 / 1001 | 1001 / 1001 | max 1001 | 32768 | 0 | 6/6 | – |
| sign-out | sign-out | corrected | 9/9 | 0 / 1 | 0 / 1 | max 1 | 0 | 0 | 6/6 | – |
| replacement | new sign-in | cancel-only | 0/3 | 1000 / 1001 | 1000 / 1001 | max 1001 | 32768 | 0 | 3/3 | new session read ≥ 27572118 bytes |
| replacement | new sign-in | corrected | 3/3 | 0 / 0 | 0 / 0 | max 0 | 0 | 0 | 3/3 | new session read ≥ 32012288 bytes |
| shutdown | shutdown | cancel-only | 0/6 | 1000 / 1001 | 1000 / 1001 | max 1001 | 32768 | 0 | 6/6 | shutdown returned 1056 / 1070 |
| shutdown | shutdown | corrected | 6/6 | 0 / 1 | 0 / 0 | max 0 | 0 | 0 | 6/6 | shutdown returned 2 / 2 |
| stalled-download | deadline | cancel-only | 0/3 | 1001 / 1001 | 1001 / 1002 | max 1001 | 28680 | 0 | 3/3 | – |
| stalled-download | deadline | corrected | 3/3 | 2 / 2 | 2 / 2 | max 2 | 0 | 0 | 3/3 | – |

## Observations for the design

1. **Data queued before the trigger can still reach the phone on downloads.** After resuming, a phone read 4 to 8 KiB on a corrected relay but 12 to 17 KiB on a corrected download. Both figures are data the gateway had handed over before the trigger: nothing was forwarded after it. The difference is the gateway's own send buffer. A relay's socket is closed with a reset, which discards that buffer, while an aborted download is closed normally by Go's server, which still sends it. A reset close for every socket of an ended session would discard it there too. This is a proposal for the gateway's specification, not something this run tested.
2. **A write deadline must not outlive its request.** On a keep-alive connection the next request would inherit an expired deadline. The corrected code resets it when each request ends, and the gateway must do the same.
3. **Shutdown must end sessions first.** Go's graceful shutdown leaves taken-over connections open. Ending every session before it made the corrected shutdown return in 2 ms, against more than a second for the control.

## Still for the Windows lab

Windows sockets and timers, Tailscale Serve, MeshCentral, the full 30-minute timescale, and whether revoking the phone in Tailscale ends streams within a minute. Final acceptance stays with T02, T05 and T12. D6 stays open until revocation without the phone is settled.
