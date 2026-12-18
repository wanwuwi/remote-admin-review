---
reviewer: Astra
date: 2026-12-17
basis: c040a79
verdict: REVISE
---

# Revision 10 · Gateway C teardown

**Keep the experiment and narrow the claims before merging.** Cancellation alone left stalled handlers waiting for the reader. Explicit teardown freed them promptly. The busy relays passed in **both** modes, so the stalled and half-closed cases make the strongest case for changing the mechanism.

I reviewed the [pinned experiment][exp] and independently recomputed all 32 table rows from the 144 JSON records. In each build, the published rule gives **36/36 corrected and 9/36 control**. Each mode has 24 scenario runs with 36 scored requests, some sharing a trigger. The nine control passes are the six busy deadline relays and three busy sign-out relays. The replacement session also carried data in every trial. I checked the source and records without rerunning the suite.

| Proposed rule | Recommendation |
| --- | --- |
| Reset-close every socket of an ended session | Keep as a hypothesis. Compare close modes on the same traffic before prescribing it. |
| Reset write deadlines after each request | Require isolation between requests. Revise the proposed timing and callback lifetime. |
| End sessions before graceful shutdown | Support this ordering on the strength of Go's shutdown contract. Verify completion separately. |

Paths below are relative to [experiments/teardown][exp]. The must-fixes are corrections to the report and proposed rules. Marking a stronger claim unverified is sufficient for this review. The follow-up tests below describe what would establish it.

## Must fix before merge

### S7-10A · Separate write completion from the last byte forwarded

**Evidence** — [probe_test.go L29–33, L59–65][writes] timestamps a positive write after it returns and the log lock is acquired. [teardown_test.go L354–394][judge] counts bytes only after +100 ms normally or +500 ms under race detection. All 12 corrected busy deadline probes logged a positive write towards the phone after time zero. [Race rows 15–16][busy] also show backend writes at +1.597 and +1.566 ms. Row 16 logs the phone write at +3.441 ms, after handler exit at +3.084 ms.

**Consequence** — No corrected writes with a positive byte count were logged beyond the allowance. Inside it, even a new write could pass. The records cannot distinguish a partial write in progress from one begun after expiry. Conversely, a control write returning on resume could include bytes queued earlier.

**Smallest correction** — Label the metric “last write returning bytes”. Report the unfiltered offsets alongside the allowance and remove the categorical interpretations in README L56 and RESULTS L7–10, L64. For stronger evidence, record write entry, return, byte count and error in each direction. Fail new post-trigger forwarding attempts separately and classify straddling writes as indeterminate.

**Tests** — T02, T05, T12.

### S7-10B · Measure completed closure and correct the timing summary

**Evidence** — [probe_test.go L67–70][close] timestamps the first call **before** TCP close. The judge discards backend close times and accepts handler exit and close initiation any time before +1,000 ms, even before the trigger. [Normal row 28][held] shows +600.537 ms for close initiation and +600.684 ms for handler exit, with no phone write. Across both builds, all six deliberately held corrected upgrades exited at +600.304 to +600.684 ms. The other corrected handler maxima were +2.636 ms normally and +3.084 ms with race detection. The [race sign-out download][signout] reached +1.454 ms.

**Consequence** — [RESULTS L9–11][summary] overstates both the universal 4 ms bound and the 1 ms sign-out bound. Handler exit can precede the other copy loop finishing because [Go returns on the first copy error][proxy].

**Smallest correction** — Separate the held case, give the measured maxima by build and label the current field “close started”. Record close return and error on both legs. Verify the probe was live at the trigger. Use a bounded wait and snapshot before client and rig cleanup (teardown_test.go L178–182, L595–610).

**Tests** — T02, T05, T12.

### S7-10C · Guard the interval between the deadline and the timer callback

**Evidence** — [gateway.go L65–75][register] checks only `ended` at registration. Admission checks the clock, but [the timer][timer] sets `ended` asynchronously. [Go clears deadlines on hijack][hijack]. The [held upgrade][hold] waits until +600 ms, giving the callback time to run. [Go starts its backend cancellation watcher only after Hijack returns][watcher]. The gateway registers only the phone socket.

**Consequence** — The held case shows that the phone got no upgrade response. It gives no backend cut-off time during the hold. If the deadline has passed but the callback has yet to acquire the lock, registration could still succeed and expose a 101 response.

**Smallest correction** — Check the absolute deadline together with `ended` under the registration lock. Hold the expiry callback past the deadline, release the upgrade first and require no 101 or payload. Assert the request actually reached the hook. An arbitrary `openRelay` error is insufficient.

**Tests** — T02, T05, T12.

### S7-10D · Make backpressure a tested precondition

**Evidence** — The small buffers, paused reader and [normal sign-out trial][stalled] are persuasive. The control download handler exited at +1,000.628 ms against +0.354 ms corrected. Yet the [200 ms silence check][judge] even succeeds with zero prior writes. A failed check only logs (teardown_test.go L622–624). The [write-deadline calls][request] ignore errors. No record shows a write outstanding at sign-out.

**Consequence** — An idle producer could earn the same “stall confirmed” result as a full send buffer. Sign-out during a 30-second session is the useful test of advancing the deadline to now, unlike natural expiry where the original deadline can fire independently.

**Smallest correction** — Call the present result consistent with backpressure. For confirmation, require prior progress, a pending socket write across the trigger, successful deadline application and a recorded unblock before the reader resumes. Log actual resume time as well as its scheduled target. Fail or mark inconclusive when a precondition is missing.

**Tests** — T02, T05, T12.

### S7-10E · Compare like-for-like sockets before requiring resets everywhere

**Evidence** — [RESULTS L64][props] compares relays where the gateway attempts reset (4,096–8,192 bytes read on resume) with ordinary downloads (12,288–17,416). They have different traffic, buffering and framing. The phone reads a [buffered raw stream][reader], including any prefetched bytes. [Session.End][end] cancels before attempting reset, so proxy close can win. `SetLinger` errors are discarded.

**Consequence** — The difference cannot identify a particular send queue or prove that reset removes it. [Zero linger][linger] cannot retract bytes already received by the peer. The experiment never compares two ways of closing an otherwise identical download.

**Smallest correction** — Retain prompt interruption. Remove the causal attribution and leave universal reset open. Compare ordinary close and reset on matching downloads and relays with the same deadline, cancellation and reader schedule. Record which close won, linger success, buffered bytes at pause and the last payload sequence seen on resume.

**Tests** — T02, T05, T12.

### S7-10F · Keep protection through the final HTTP flush

**Evidence** — [Every download sends `Connection: close`][reader]. No second request reuses a phone connection. [gateway.go L246–258][request] clears the deadline on handler exit, before Go [flushes buffered output][flush] and [clears the deadline itself][reuse]. Also, [`End`][end] detaches the abort callbacks under lock and invokes them later. Removing an entry cannot recall a detached callback.

**Consequence** — The proposed reset can leave the final flush unprotected. A delayed callback can also set an expired deadline on a later request or use a [ResponseController beyond its lifetime][controller]. A clean race run cannot exclude this ordering.

**Smallest correction** — Specify that the deadline covers the final flush and no old callback can affect a later request. Use Go’s normal HTTP/1.1 reset after the flush and synchronise outstanding aborts with handler return. Exercise a finite buffered response, a stalled final flush and two requests on one client TCP connection, including a deliberately delayed abort. Retire the connection if safe reuse cannot be shown.

**Tests** — T02, T05, T12.

## Non-blocking clarifications

### S7-10G · Separate shutdown ordering from shutdown speed

**Evidence** — [Both arms][shutdown] call `EndAll` before `Shutdown`. The timeout starts after `EndAll`, the shutdown error is ignored and the return time is outside the pass rule. Across six trials per mode the sequence took 0.425–2.279 ms corrected and 1,054.939–1,075.584 ms for the control. [Go's shutdown contract][contract] excludes hijacked connections.

**Consequence** — The comparison supports explicit teardown under the chosen order. It cannot isolate the benefit of the order or make shutdown return proof of relay closure.

**Smallest correction** — Keep the order. Time the whole sequence, check the shutdown result and require separate relay completion within the bound.

**Tests** — T02, T09, T12.

### S7-10H · Name the relay and half-close observations precisely

**Evidence** — teardown_test.go L67–94, L199–215 and L418–438 use a real HTTP/1.1 upgrade to `test-relay` and raw bytes. The second dial is scheduled with 300 ms left in 2.5 s, or 12% of the session. The proportional equivalent of 10 s in 1,800 s is 13.9 ms. [The half-close client][half] reads to EOF, ignores its later write result and times another read on that same half.

**Consequence** — This exercises the proxy's upgrade path and a shared deadline. It cannot establish WebSocket framing, literal 29:50 timing or full socket closure from a repeated EOF.

**Smallest correction** — Label it a late, synthetic upgrade. Record the actual upgrade time, first EOF and opposite-direction progress separately. Confirm that half-close occurred and that the other direction remained live before the trigger.

**Tests** — T02, T05.

### S7-10I · Preserve the race test outcome

**Evidence** — [run.sh L6–10][run] correctly runs uncached normal and race builds separately. The build tags label the records, but [rows are written before the test verdict][encode]. No test process exit status accompanies them.

**Consequence** — The race-labelled measurements are checkable. A clean detector exit remains a reported result.

**Smallest correction** — Retain a sanitised record of the toolchain, command, exit status and expected row count for each run. Check the expected scenario and probe set before summarising.

**Tests** — T02, T05, T12.

[exp]: https://github.com/wanwuwi/remote-admin-review/tree/c040a79d51906376b2d402fc483d781f489dcc7a/experiments/teardown/
[writes]: https://github.com/wanwuwi/remote-admin-review/blob/c040a79d51906376b2d402fc483d781f489dcc7a/experiments/teardown/probe_test.go#L29-L65
[judge]: https://github.com/wanwuwi/remote-admin-review/blob/c040a79d51906376b2d402fc483d781f489dcc7a/experiments/teardown/teardown_test.go#L354-L394
[busy]: https://github.com/wanwuwi/remote-admin-review/blob/c040a79d51906376b2d402fc483d781f489dcc7a/experiments/teardown/results-race.jsonl#L15-L16
[close]: https://github.com/wanwuwi/remote-admin-review/blob/c040a79d51906376b2d402fc483d781f489dcc7a/experiments/teardown/probe_test.go#L67-L70
[held]: https://github.com/wanwuwi/remote-admin-review/blob/c040a79d51906376b2d402fc483d781f489dcc7a/experiments/teardown/results-normal.jsonl#L28-L30
[signout]: https://github.com/wanwuwi/remote-admin-review/blob/c040a79d51906376b2d402fc483d781f489dcc7a/experiments/teardown/results-race.jsonl#L40
[summary]: https://github.com/wanwuwi/remote-admin-review/blob/c040a79d51906376b2d402fc483d781f489dcc7a/experiments/teardown/RESULTS.md#L7-L11
[register]: https://github.com/wanwuwi/remote-admin-review/blob/c040a79d51906376b2d402fc483d781f489dcc7a/experiments/teardown/gateway.go#L65-L75
[timer]: https://github.com/wanwuwi/remote-admin-review/blob/c040a79d51906376b2d402fc483d781f489dcc7a/experiments/teardown/gateway.go#L166-L178
[hold]: https://github.com/wanwuwi/remote-admin-review/blob/c040a79d51906376b2d402fc483d781f489dcc7a/experiments/teardown/teardown_test.go#L450-L466
[request]: https://github.com/wanwuwi/remote-admin-review/blob/c040a79d51906376b2d402fc483d781f489dcc7a/experiments/teardown/gateway.go#L246-L258
[props]: https://github.com/wanwuwi/remote-admin-review/blob/c040a79d51906376b2d402fc483d781f489dcc7a/experiments/teardown/RESULTS.md#L62-L66
[reader]: https://github.com/wanwuwi/remote-admin-review/blob/c040a79d51906376b2d402fc483d781f489dcc7a/experiments/teardown/teardown_test.go#L218-L272
[end]: https://github.com/wanwuwi/remote-admin-review/blob/c040a79d51906376b2d402fc483d781f489dcc7a/experiments/teardown/gateway.go#L101-L134
[shutdown]: https://github.com/wanwuwi/remote-admin-review/blob/c040a79d51906376b2d402fc483d781f489dcc7a/experiments/teardown/teardown_test.go#L522-L558
[half]: https://github.com/wanwuwi/remote-admin-review/blob/c040a79d51906376b2d402fc483d781f489dcc7a/experiments/teardown/teardown_test.go#L298-L315
[run]: https://github.com/wanwuwi/remote-admin-review/blob/c040a79d51906376b2d402fc483d781f489dcc7a/experiments/teardown/run.sh#L6-L10
[encode]: https://github.com/wanwuwi/remote-admin-review/blob/c040a79d51906376b2d402fc483d781f489dcc7a/experiments/teardown/teardown_test.go#L595-L629
[stalled]: https://github.com/wanwuwi/remote-admin-review/blob/c040a79d51906376b2d402fc483d781f489dcc7a/experiments/teardown/results-normal.jsonl#L31-L42
[proxy]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/httputil/reverseproxy.go#L877-L888
[hijack]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/server.go#L317-L326
[linger]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/tcpsock.go#L208-L225
[flush]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/server.go#L1718-L1729
[reuse]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/server.go#L2160-L2176
[controller]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/responsecontroller.go#L14-L19
[contract]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/server.go#L3255-L3276
[watcher]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/httputil/reverseproxy.go#L840-L857
