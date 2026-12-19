# Gateway C · test plan

**All cases pending.** These tests apply to a future implementation of [C](GATEWAY-C.md) and its [service model](WINDOWS-SERVICES.md). They carry forward both open lists from [Rev 10](experiments/teardown/RESULTS.md). Do not rerun the experiment or credit its synthetic results as Windows or application acceptance.

## How to judge a run

Use synthetic identities and payloads. Unit-test every [S7 and M3 rule](README.md#gateway-requirements) and submit the pinned implementation for line-by-line review by at least two independent reviewers before a connected Windows lab. Keep the restore guest offline. Use both ordinary and race-instrumented builds for concurrency cases. Leave raw evidence private.

- **Before running**, pin the build, topology, scenario, expected gates, repeat count, time resolution and maximum cleanup time. Proposed deterministic teardown budget for the harness is 50 ms from trigger to handler return and confirmed closure on both sides, measured separately for each probe. Keep stalled peers blocked beyond that bound. Test C5 against its separate total service budget. Report timing uncertainty. If resolution cannot establish the result, mark it unverified.
- **Forwarding has no grace period.** Track the absolute deadline, actual trigger, admission and upgrade decisions, cancellation, socket identities, each direction’s write start and return, counts and errors, both close starts and completions, and all handler exits. No newly admitted work or new forwarding at or after the cutoff. Distinguish pre-trigger queued bytes from newly forwarded bytes. Investigate every overlapping write and require proof that no new payload passed the cutoff. A fast return, a close start, EOF in one direction or a timer callback alone cannot pass a case.
- **Prove the setup.** For a stall require successful earlier progress and an outstanding blocked operation at the trigger. For races prove arrival at the intended barrier. An unconfirmed stall, missing barrier, incomplete record, race report or exceeded bound fails the run. Never average away a failure. A deliberately gated request released after expiry must be rejected immediately on release. Bound rejection from release and account separately for all resources held during the delay.
- **Keep a run record** with toolchain and build IDs, invocation, mode, exit status, expected and observed row counts, per-case maxima and failures for each repetition. Verify independent observations against the same clock or a documented uncertainty bound. Keep credentials, payloads and operational identifiers out of reports. [S7-10A, S7-10B, S7-10D, S7-10I, R10-JUDGE-STRICTNESS]

## Teardown cases

Repeat with expiry, sign-out, explicit revocation, replacement and stop where applicable. Include simultaneous busy and stalled relays in both directions, half-closed backends and concurrent ordinary transfers. Assert the old cookie fails for a new request and upgrade after each end event. On replacement verify the new session survives with its own fresh deadline.

| Case | Controlled exercise and pass condition | Trace |
|---|---|---|
| C1 | On taken-over relays, including TLS, show transport ownership, reset request and result before competing closes. Prove both sockets actually close even on errors. Observe ordinary traffic using normal close. Before any proposed wider reset, compare close and reset on matched downloads and relays with identical traffic, framing, buffers and stall conditions. No wider reset is authorised. | S7-10E, R10-RESET-UNPROVEN |
| C2 | Stall the final response flush, delay an abort captured before handler return, then attempt a second request on the same connection. Prove the deadline covers the flush, there is no controller use after return and no stale deadline reaches request two. If safe reuse cannot be shown, prove the first connection closes and a fresh one works. | S7-10F, R10-KEEPALIVE-RACE |
| C3 | Stall downloads and both declared-length and chunked uploads mid-body. Observe reads interrupted as well as writes, bounded cleanup and no hanging body close on either hop. | R10-UPLOAD-READ |
| C4 | Hold the expiry timer past the deadline. Release registration just before, exactly at and after expiry for ordinary aborts and upgrades. Confirm arrival at the gate. At and after expiry require no upgrade response or payload, including no HTTP error on a taken-over socket. Previously admitted work must still terminate on time. | S7-10C |
| C5 | Race shutdown against new sign-ins, MFA completion, new requests and upgrades. Prove the atomic stop boundary, shutdown result and completion of every relay and HTTP handler within the budget. Exercise timeout and error paths. A successful HTTP shutdown alone cannot pass. | S7-10G, R10-SHUTDOWN-RACE |

Test repeated expiry for bounded session storage. Check only C’s cookie is removed, application cookies survive and a backend cannot overwrite C’s cookie. Confirm no response after failed takeover. [R10-SPEC-HYGIENE]

## Windows lab and acceptance

Use real Windows sockets and timers, the proposed wrappers and native services, private Tailscale Serve, MeshCentral and actual WebSocket desktop, terminal and file traffic. Use the full 30 minutes. Record remaining physical-device tests separately under [step 4](IMPLEMENTATION.md#4-rehearse-in-a-lab-vm). These cases extend [T01–T20](README.md#acceptance-tests). T02, T05 and T12 remain decisive for teardown.

| Tests | Required evidence |
|---|---|
| T02, T05 | Time from MFA, maintain an active relay and a transfer, then open another at **29:50**. The last relay gets at most ten seconds. Repeat with stalls, half-close, phone suspend, clock changes, reconnect and backend restart. On gateway restart prove the prior process and sockets gone and require fresh MFA. Old sessions, application cookies and tickets cannot renew access. [S7-10H] |
| T04, T05, T07 | Exercise both browser origins, separate health, exact listener ownership, actual Serve metadata and upstream Host and scheme. Check allowed routes and denial of wrong, repeated, joined, missing or competing claims, invalid origin, agent traffic, MQTT, unlisted upgrades and direct backend access. Verify certificate rotation, cross-site request protection, cookie flags and offline console recovery. |
| T03, T09–T11 | Test occupied ports and false readiness, clean unexpected exit, child and parent failures, wrapper-only loss with survivors, gateway exit and agent exit separately. Verify installed SCM actions, reset and final stop, authenticated readiness, retry timing and absence of competing supervisors. Include deliberate stop during backoff, disabled state through reboot and loss of upstream. Distinguish a hang from a crash. |
| T12, T13 | With the phone unavailable, measure independent Tailscale removal to loss of live control and to fresh denial separately against one minute. Check gateway and application sessions independently, including reboot and a pending restart. Verify the independent revocation mechanism once D6 supplies one. Exercise provider outage, local isolation and repair with C stopped. Keep unproven containment blocked even if a network test passes. |
| T02, T13–T15 | Concurrently submit one TOTP step or recovery code twice. At most one success, replay denied across restart. Exercise failed-attempt limits, partial writes, invalid or inaccessible state, competing instances and older encrypted backups. Verify fail-closed sign-in, safe rotation and rejection of all old credentials after restore. |
