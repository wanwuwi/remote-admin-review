# Teardown experiment results

Run on 17 December 2026 in an isolated cloud workspace, with Go 1.27.5 built from commit `f5502b7` on Linux 6.18, amd64, 2 CPUs. Every scenario ran three times in each mode, once normally and once with `go test -race`. The method and its limits are in [README.md](README.md). The raw rows are in `results-normal.jsonl` and `results-race.jsonl`. Times given to one decimal place are rounded to the nearest 0.1 ms, so a bound such as "within 5.0 ms" is approximate. Times given to three decimal places are the exact measured values.

Reviewed in Rev 10 by Astra and Antigravity, both REVISE, and corrected without a rerun. Claims the instruments cannot support are now marked unverified, and the tables were regenerated from the same rows with the measures the reviews asked to see. Finding IDs are in brackets.

## Summary

- **The cancellation-only control fails where the Rev 9 reviews said it would.** Whenever the phone stopped reading, or the backend half-closed, the control left its handler and the phone's socket open until the phone resumed, 1,000 ms after the trigger. Writes to the phone then returned bytes after the allowance: the stalled relay's 32 KiB write, up to 32,776 bytes, about 32 KiB, of a stalled download, and, when the session ended between admission and upgrade, up to 36 KiB including the upgrade response (4 KiB under the race detector). Some of those bytes may have been queued before the trigger [S7-10A]. Its graceful shutdown waited for the stalled phone, returning 1,054.9 to 1,075.6 ms after the trigger.
- **The control passes only when both sides keep reading.** The busy relays, including the one opened late, ended within 5.0 ms of the deadline in both modes.
- **The corrected mechanism passed every request under the published rule, 36 of 36 in each run.** That rule only requires the handler to return and the gateway to start closing the phone's socket before the stalled phone resumes, 1,000 ms after the trigger [R10-JUDGE-STRICTNESS]. Measured against the trigger, every handler except the deliberately held upgrade had returned by 2.636 ms in the normal run and 3.084 ms with the race detector, the measured maxima, and the gateway had started closing the phone's socket by 2.524 and 3.066 ms. Close started is not close completed [S7-10B]. No write returning bytes was logged after the allowance in either direction, but writes inside the allowance cannot be told apart from new ones [S7-10A].
- **The held upgrade was refused.** The upgrade was released 600 ms after the deadline by construction. The gateway started closing the socket 600.1 to 600.5 ms after the deadline, the handler returned by 600.7 ms, and no upgrade response reached the phone. This does not cover the moment between the deadline and the timer firing [S7-10C].
- **Shutdown in the corrected mode returned in 0.4 to 2.3 ms**, with every session ended first. That return shows the ordinary handler finished. It does not show the relay handlers finished, because Go's shutdown does not wait for taken-over connections [S7-10G].
- **A synthetic late relay ended at the deadline.** It was an HTTP/1.1 upgrade to a test protocol carrying raw bytes, opened 300 ms before a 2.5-second deadline. That is 12% of the session, not a scaled 29:50, which would be 13.9 ms, and it is not WebSocket [S7-10H].
- **Moving the write deadline to now ended a stalled download.** On sign-out, `ResponseController.SetWriteDeadline(time.Now())` ended a download within 0.4 ms in the normal run and 1.5 ms with the race detector. The download looked blocked on a full send buffer: no write returned in the 200 ms before the trigger. That check would also pass with an idle sender, so this is consistent with backpressure, not proof of it [S7-10D].
- **The race detector reported no data races in this run.** The normal run's clean exit follows from `run.sh`, which stops at the first failure and went on to start the race run. The race run's exit status was seen at the time but not recorded with the rows [S7-10I].

## Results

### Normal run · go1.27.5 · 3 repetitions · late after 100 ms

Times are milliseconds after the trigger, median / maximum over every probe and repetition. Late bytes are maxima. Read after resume is the range over stalled probes. The measures are defined in README.md. In half-closed-backend, phone saw end is only the phone's first read after it resumed. That phone had already read end-of-file at the backend's half-close, so a later read error does not show that the whole connection ended [S7-10H].

| Scenario | Trigger | Mode | Passed (published rule) | Handler done | Close started | Last phone write returning bytes | Late bytes to phone | Late bytes to backend | Read after resume | Phone saw end | Consistent with backpressure | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stalled-relay | deadline | cancel-only | 0/3 | 1000.9 / 1001.0 | 1000.9 / 1000.9 | max 1000.9 | 32768 | 0 | 19456–43008 | 1000.9 / 1001.0 | 3/3 | – |
| stalled-relay | deadline | corrected | 3/3 | 1.3 / 1.8 | 1.3 / 1.8 | max 1.8 | 0 | 0 | 4096–7168 | 1000.3 / 1000.7 | 3/3 | – |
| busy-relays-29:50 | deadline | cancel-only | 6/6 | 0.4 / 2.3 | 0.4 / 2.3 | max 2.3 | 0 | 0 | – | 0.4 / 2.3 | – | – |
| busy-relays-29:50 | deadline | corrected | 6/6 | 1.3 / 2.0 | 1.3 / 2.0 | max 2.1 | 0 | 0 | – | 1.5 / 2.2 | – | – |
| half-closed-backend | deadline | cancel-only | 0/3 | 1000.7 / 1001.3 | 1000.6 / 1001.3 | max -2499.3 | 0 | 0 | – | 1000.6 / 1001.2 | – | – |
| half-closed-backend | deadline | corrected | 3/3 | 2.4 / 2.6 | 2.3 / 2.5 | max -2499.2 | 0 | 0 | – | 1000.4 / 1000.4 | – | – |
| admission-to-upgrade | deadline | cancel-only | 0/3 | 601.4 / 601.5 | 601.3 / 601.5 | max 601.5 | 36864 | 0 | – | 601.4 / 601.6 | – | – |
| admission-to-upgrade | deadline | corrected | 3/3 | 600.6 / 600.7 | 600.4 / 600.5 | max – | 0 | 0 | – | 600.6 / 600.7 | – | – |
| sign-out | sign-out | cancel-only | 3/9 | 1000.5 / 1000.6 | 1000.5 / 1000.6 | max 1000.6 | 32776 | 0 | 14336–44048 | 1000.5 / 1000.7 | 6/6 | – |
| sign-out | sign-out | corrected | 9/9 | 0.3 / 0.4 | 0.3 / 0.4 | max 0.4 | 0 | 0 | 4096–13320 | 1000.4 / 1001.0 | 6/6 | – |
| replacement | new sign-in | cancel-only | 0/3 | 1000.4 / 1001.0 | 1000.4 / 1001.0 | max 1001.0 | 32768 | 0 | 25600–45056 | 1000.5 / 1001.0 | 3/3 | new session read ≥ 59014020 bytes |
| replacement | new sign-in | corrected | 3/3 | 0.1 / 0.1 | 0.0 / 0.1 | max 0.1 | 0 | 0 | 5120–7168 | 1000.0 / 1000.2 | 3/3 | new session read ≥ 57566744 bytes |
| shutdown | shutdown | cancel-only | 0/6 | 1000.3 / 1001.5 | 1000.3 / 1001.4 | max 1001.4 | 32768 | 0 | 15368–46080 | 1000.3 / 1001.5 | 6/6 | shutdown returned 1065.8 / 1075.6 |
| shutdown | shutdown | corrected | 6/6 | 0.2 / 1.1 | 0.2 / 1.0 | max 1.0 | 0 | 0 | 4096–17408 | 1000.3 / 1000.3 | 6/6 | shutdown returned 1.5 / 2.3 |
| stalled-download | deadline | cancel-only | 0/3 | 1001.1 / 1001.6 | 1001.1 / 1001.6 | max 1001.5 | 28680 | 0 | 12296–29704 | 1001.2 / 1001.7 | 3/3 | – |
| stalled-download | deadline | corrected | 3/3 | 1.3 / 2.0 | 1.1 / 1.8 | max 1.8 | 0 | 0 | 13320–17416 | 1000.4 / 1001.0 | 3/3 | – |

### Race run · go1.27.5 · 3 repetitions · late after 500 ms

Times are milliseconds after the trigger, median / maximum over every probe and repetition. Late bytes are maxima. Read after resume is the range over stalled probes. The measures are defined in README.md. In half-closed-backend, phone saw end is only the phone's first read after it resumed. That phone had already read end-of-file at the backend's half-close, so a later read error does not show that the whole connection ended [S7-10H].

| Scenario | Trigger | Mode | Passed (published rule) | Handler done | Close started | Last phone write returning bytes | Late bytes to phone | Late bytes to backend | Read after resume | Phone saw end | Consistent with backpressure | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| stalled-relay | deadline | cancel-only | 0/3 | 1001.3 / 1002.0 | 1001.1 / 1001.9 | max 1001.9 | 32768 | 0 | 28672–47104 | 1001.2 / 1002.0 | 3/3 | – |
| stalled-relay | deadline | corrected | 3/3 | 1.5 / 1.5 | 1.3 / 1.5 | max 1.6 | 0 | 0 | 4096–7168 | 1000.4 / 1000.9 | 3/3 | – |
| busy-relays-29:50 | deadline | cancel-only | 6/6 | 0.6 / 5.0 | 0.5 / 4.9 | max 4.9 | 0 | 0 | – | 0.6 / 5.0 | – | – |
| busy-relays-29:50 | deadline | corrected | 6/6 | 0.5 / 3.1 | 0.5 / 3.1 | max 3.4 | 0 | 0 | – | 0.7 / 3.3 | – | – |
| half-closed-backend | deadline | cancel-only | 0/3 | 1000.5 / 1001.3 | 1000.4 / 1001.2 | max -2498.5 | 0 | 0 | – | 1000.4 / 1001.2 | – | – |
| half-closed-backend | deadline | corrected | 3/3 | 0.8 / 2.2 | 0.6 / 2.0 | max -2498.4 | 0 | 0 | – | 1000.5 / 1001.1 | – | – |
| admission-to-upgrade | deadline | cancel-only | 0/3 | 601.0 / 601.4 | 601.0 / 601.3 | max 601.3 | 4096 | 0 | – | 601.2 / 601.5 | – | – |
| admission-to-upgrade | deadline | corrected | 3/3 | 600.5 / 600.7 | 600.3 / 600.4 | max – | 0 | 0 | – | 600.5 / 600.6 | – | – |
| sign-out | sign-out | cancel-only | 3/9 | 1000.8 / 1000.9 | 1000.7 / 1001.0 | max 1000.9 | 32768 | 0 | 21504–39952 | 1000.8 / 1001.0 | 6/6 | – |
| sign-out | sign-out | corrected | 9/9 | 0.5 / 1.5 | 0.4 / 1.3 | max 1.3 | 0 | 0 | 4096–15368 | 1000.3 / 1001.1 | 6/6 | – |
| replacement | new sign-in | cancel-only | 0/3 | 1000.1 / 1000.8 | 1000.0 / 1000.6 | max 1000.6 | 32768 | 0 | 21504–23552 | 1000.2 / 1000.7 | 3/3 | new session read ≥ 27572118 bytes |
| replacement | new sign-in | corrected | 3/3 | 0.2 / 0.3 | 0.1 / 0.1 | max 0.2 | 0 | 0 | 6144–7168 | 1000.3 / 1000.4 | 3/3 | new session read ≥ 32012288 bytes |
| shutdown | shutdown | cancel-only | 0/6 | 1000.4 / 1000.7 | 1000.3 / 1000.6 | max 1000.6 | 32768 | 0 | 22536–46080 | 1000.4 / 1000.7 | 6/6 | shutdown returned 1056.2 / 1069.7 |
| shutdown | shutdown | corrected | 6/6 | 0.4 / 0.6 | 0.2 / 0.4 | max 0.4 | 0 | 0 | 4096–12800 | 1000.1 / 1000.2 | 6/6 | shutdown returned 1.6 / 1.8 |
| stalled-download | deadline | cancel-only | 0/3 | 1001.2 / 1001.5 | 1001.3 / 1001.5 | max 1001.4 | 28680 | 0 | 16392–38928 | 1001.3 / 1001.6 | 3/3 | – |
| stalled-download | deadline | corrected | 3/3 | 2.1 / 2.2 | 2.0 / 2.0 | max 2.0 | 0 | 0 | 12288–15360 | 1000.5 / 1000.6 | 3/3 | – |

## What C's specification needs

The three proposals in the first version of this file are replaced by these requirements. The owner accepted every Rev 10 finding as reconciled. None of them has been tested here, and C's own tests must show them.

1. **Close taken-over relay sockets with a reset, and leave other sockets open as a question** [S7-10E, R10-RESET-UNPROVEN]. The first version claimed that the gateway's send buffer explained why a resumed phone read 12 to 17 KiB on a download against 4 to 8 KiB on a relay, and that a reset everywhere would discard it. Neither was shown. The two cases differ in traffic, buffering and framing, cancellation can close the socket before the reset is attempted, and a reset cannot recall bytes the phone has already received. The reset was only tested on taken-over relay sockets, so it stays there. Resetting ordinary sockets would need a like-for-like comparison of close and reset on matching traffic first. Go's `*tls.Conn` has no `SetLinger`, so C must reach the TCP connection underneath before it can reset a TLS socket.
2. **Keep the write deadline through the final flush, and stop a request's aborts before its handler returns** [S7-10F, R10-KEEPALIVE-RACE]. The first version's premise was wrong. Go already clears the write deadline after every request, once the response is flushed (`server.go` 2168–2169). Clearing it inside the handler, as `gateway.go` does, leaves the final flush unprotected. Also, `Session.End` takes the abort functions under the lock and runs them afterwards, so a late abort could touch a `ResponseController` after its handler returned, which Go forbids, or set an expired deadline on the next request on the same connection. C must set no deadline before the request is registered, guard each abort so it cannot run once its handler has finished, and leave the reset to Go. If safe reuse of a connection cannot be shown, C closes it after the request.
3. **Interrupt reads as well as writes** [R10-UPLOAD-READ]. A phone that stops sending an upload can hold the handler open: Go's proxy closes the request body when it returns, and closing a body waits for any read already in progress and may read up to 256 KiB more (`transfer.go` 1003–1039, `reverseproxy.go` 445). A write deadline does not interrupt those reads. C must move the read deadline to the session's deadline and to now when the session ends, or close the connection. Stalled uploads were not tested here.
4. **Check the deadline itself when registering a connection** [S7-10C]. Registration checks only whether the session has ended, and the timer that ends it fires a little after the deadline. In that gap a held upgrade could still be registered and answered. C must check the absolute deadline under the same lock, for connections and for aborts.
5. **End sessions before graceful shutdown, and complete the sequence** [S7-10G, R10-SHUTDOWN-RACE]. Keep the order. First refuse new sign-ins and requests, in the same step that ends every session, so nothing new starts in between. Then shut down, wait a bounded time for the relay handlers, which Go does not wait for, check the shutdown result, and keep the whole sequence well inside the service's stop timeout.

## Not for C

Three shortcuts in `gateway.go` are fine for a short test and wrong for the gateway [R10-SPEC-HYGIENE]:

- Sessions that expire stay in the gateway's session map. C must remove them.
- It deletes every cookie before forwarding. C must remove only its own cookies, because MeshCentral needs its own.
- When registration fails after the connection has been taken over, `Hijack` returns an error, so the proxy calls its error handler on a taken-over connection. C must not write an error response there.

## Unverified here, for C's tests

- Two requests on one phone connection, a stalled final flush, and an abort delayed past its handler [S7-10F, R10-KEEPALIVE-RACE].
- Stalled uploads, chunked and with a declared length [R10-UPLOAD-READ].
- A timer held past the deadline while an upgrade is released: no upgrade response, no payload, and proof that the request reached the gate [S7-10C].
- New sign-ins and requests during shutdown, and every relay handler finished within the bound [S7-10G, R10-SHUTDOWN-RACE].
- Close and reset compared on matching downloads and relays, if reset is wanted beyond relays [S7-10E].
- Stronger measurements: the start, return, byte count and error of every write in each direction, close completion on both sides, a backpressure check that needs earlier progress and a write pending at the trigger, a pass rule with tight bounds that fails an unconfirmed stall, and a request with the old cookie refused after sign-out and replacement [S7-10A, S7-10B, S7-10D, R10-JUDGE-STRICTNESS].
- A record of each run: toolchain, command, exit status and row count [S7-10I].

## Still for the Windows lab

Windows sockets and timers, Tailscale Serve, MeshCentral, real WebSocket traffic, the full 30-minute timescale, and whether revoking the phone in Tailscale ends streams within a minute. Final acceptance stays with T02, T05 and T12. D6 stays open until revocation without the phone is settled.
