---
reviewer: Claude
date: 2026-12-23
basis: e38f2a64979ae0475d007530e40d6f403388ccfc
verdict: REVISE
---

# Revision 11 · Gateway C, Windows services and test plan

**Merge after three corrections.** C1–C5 carry over all five Rev 10 requirements, and the test plan picks up every case Rev 10 left open. The service proposal adopts every correction in D1-2. It also adopts D1-1's corrections on paper, but leaves open who withholds the route when nobody is at the PC.

The blocking gaps lie where the documents meet: live relays when the expiry timer is late, recovery-entry connections that have no gateway session, and unattended starts when only a person can verify readiness.

Everything in the three new documents is a proposed requirement. The only observed results cited here are Rev 10's synthetic Linux measurements. File references are to the reviewed commit.

| ID | Priority | Correction needed in | Tests |
| --- | --- | --- | --- |
| S7-10C, R11-LIVE-CUTOFF | **Must fix** | C3, C4, test case C4 | C3, C4, T02, T05 |
| R11-RECOVERY-LIFECYCLE | **Must fix** | C4, C5, test case C5 | C4, C5, T07, T11, T13 |
| D1-1, R11-READINESS-OWNER | **Must fix** | Service items 2, 3 and 5 | T03, T09, T11, T18 |
| R11-FAILED-STOP | Follow-up | Service item 4 | C5, T11 |
| R11-STOP-BUDGET | Follow-up | C5, service item 4 | C5, T09, T11, T18 |
| R11-NATIVE-RECOVERY | Follow-up, before D1 is decided | Tailscale row | T09, T11 |
| D1-2, R11-STATE-ACCESS | Follow-up | Windows lab table | T01, T09 |
| R11-HOST-SUSPEND | Follow-up | Windows lab, T02 and T05 row | T02, T05 |
| R11-BUDGET-SCOPE | Follow-up | Test plan, judging rules | C1–C4, T02, T05 |
| R10-KEEPALIVE-RACE, backend side | Follow-up | C2, test case C2 | C2, T05 |
| R11-REPLACEMENT-ORDER | Follow-up | Session section | C1, T02 |

## Must fix before merge

### S7-10C, R11-LIVE-CUTOFF · Live relays still depend on the expiry timer

**Evidence**

- C4 says a late timer gives no grace, but applies the absolute-deadline check only when work is registered (`GATEWAY-C.md:38`).
- C3 bounds reads and writes by the session deadline (`GATEWAY-C.md:37`). It does not say those deadlines must be set again after takeover, although Go clears socket deadlines at that point (`GATEWAY-FEASIBILITY.md:29`).
- The test plan holds the expiry timer past the deadline and still requires previously admitted work to "terminate on time" (`GATEWAY-TEST-PLAN.md:23`). It also allows no new forwarding at or after the cutoff (`GATEWAY-TEST-PLAN.md:10`).

**Consequence** — An implementation can follow C1 and C4, rely on the timer to end relays, and keep forwarding on a busy relay while that timer is late. It would then fail test case C4 and S7. The contract does not name the independent bound that the test assumes.

**Smallest correction** — Add to C3: "After takeover, set the absolute session deadline again on both relay connections before forwarding. Check the ended state and absolute deadline before starting each forwarded write. Neither check may depend on the expiry callback." In the test plan, classify a write that began before the cutoff and returned after it separately from one that began at or after it.

**Proving tests** — C4 with the timer held while a busy relay and a stalled relay are already open. C3 in both directions. T02 and T05 at 29:50.

### R11-RECOVERY-LIFECYCLE · Recovery connections have no defined admission or stop path

**Evidence**

- The recovery entry has no gateway sign-in or phone session (`GATEWAY-C.md:14`).
- C4 requires a current session identity and an unexpired deadline when registering *each* request, abort and connection (`GATEWAY-C.md:38`).
- The shared termination path starts by ending a session (`GATEWAY-C.md:31`). C5 drains "as above" and then joins all relay handlers (`GATEWAY-C.md:39`).
- The teardown cases name no recovery-entry traffic (`GATEWAY-TEST-PLAN.md:16-24`).

**Consequence** — Read literally, C4 refuses all local recovery traffic. If an implementer exempts that traffic from registration, a stop has no owner for open recovery relays. They could exhaust the stop budget or force a kill. A shared registry could also let a phone sign-out or replacement end a local recovery session.

**Smallest correction** — State that recovery requests and relays register with a service-lifetime owner under the same admission lock. They are checked for service admission, with no phone session or 1,800-second deadline. Phone session events leave them alone. C5 closes and joins them with the same relay-close rules.

**Proving tests** — C5 with busy and stalled recovery relays open over TLS. C4 for recovery admission racing a stop. T07 and T13 for recovery with no phone session, including a phone sign-out while recovery is in use. T11 for a deliberate stop.

### D1-1, R11-READINESS-OWNER · Unattended starts need a check that only a person is assigned

**Evidence**

- D1-1 asked for readiness to be gated on the intended process, and for the route to be withheld on a conflict (`reviews/REVIEW-rev9-astra.md:52`).
- The proposal states both rules. Ownership is rechecked before credentials flow and after each restart, and the phone route stays withdrawn on uncertainty (`WINDOWS-SERVICES.md:22`).
- After a failure, access is withheld until verified, with positive evidence that the previous process tree is gone (`WINDOWS-SERVICES.md:23`).
- No active watchdog is proposed (`WINDOWS-SERVICES.md:17`), and no component is named to withdraw the route, reopen it or raise the alert.
- SCM restarts services automatically (`WINDOWS-SERVICES.md:21`). T09 targets recovery within two minutes, and T18 needs phone access after a reboot before local sign-in (`README.md:217`, `README.md:226`).

**Consequence** — If a person performs the checks, unattended recovery and T18 cannot pass as designed. If nobody performs them, an automatic restart can serve before verification. The wrapper-only crash that D1-1 described is the hardest case. A surviving C can hold the ports and its live sessions while each SCM retry fails on the busy port. The retry budget then runs out with old access still live. D1 cannot assign recovery owners while this is undefined.

**Smallest correction** — Split the checks by actor:

1. **C, automatically.** On every start C refuses phone traffic until it owns all three listeners, holds the exclusive state lock and passes the upstream check. It rechecks the upstream while running. An ordinary boot or SCM restart that passes needs no operator.
2. **Owner, locally.** A wrapper loss with survivors, a busy port, an unexpected zero exit or an exhausted budget needs local repair. Record these as availability misses under T09, with access treated as potentially live until the survivor is confirmed gone.
3. **D6, still open.** Keep route behaviour while C is absent or its port is taken as the existing D6 proof.

Name what raises the alert, or state that detection is manual until a component is approved.

**Proving tests** — T03 for false readiness and occupied ports. T09 for a wrapper-only crash with a live relay. T11 for reboot while disabled. T18 for an unattended reboot with no operator action.

## Follow-ups

These need not block the merge. R11-NATIVE-RECOVERY should be settled before the owner decides D1.

### R11-FAILED-STOP · An incomplete requested stop must not trigger a restart

**Evidence** — C returns zero only after a complete requested stop (`WINDOWS-SERVICES.md:24`). Reported nonzero stops may count as failures (`WINDOWS-SERVICES.md:21`). A deliberate stop must win over availability (`README.md:164`). Recovery is disabled first for maintenance or isolation, but no rule covers other requested stops.

**Consequence** — Depending on how the wrapper reports the exit, SCM could restart C after an operator asked it to stop.

**Smallest correction** — Require recovery to be disabled before every deliberate stop, or require proof that a failed requested stop never queues a restart. Still report the stop as failed.

**Proving tests** — C5 with a forced incomplete stop. T11 observed through the longest retry delay.

### R11-STOP-BUDGET · The 10-second and 30-second budgets need a breakdown

**Evidence** — One 10-second budget covers graceful shutdown, error handling, forced closure and relay joins (`WINDOWS-SERVICES.md:24`, `GATEWAY-C.md:39`). No part is reserved for the forced path. The MeshCentral service has no stop timeout, although its child must drain. Host shutdown is not mentioned, although restarting the PC from the phone is a core use (`README.md:24`).

**Consequence** — Graceful shutdown can use the whole budget and leave no time to force closure. From general knowledge, not checked against pinned source here, Go's shutdown can wait about five seconds on a new connection that has sent no request, and an ordinary TLS close can wait about five seconds on a blocked peer. Windows may also allow services less time at host shutdown than the wrapper's 30 seconds.

**Smallest correction** — Shut the three listeners down concurrently. Give graceful shutdown a sub-limit, for example 6 seconds, and reserve the rest for forced closure and joins. Propose a server stop timeout. Say whether a forced end during host shutdown is acceptable, given that sessions are memory-only and authentication state is written before success.

The 30-second outer limit leaves a reasonable 20-second margin for an ordinary stop. The 10-second and 30-second retry delays are compatible with T09 only if startup and readiness fit in the remaining time, which has not been measured.

**Proving tests** — C5 with a silent new connection and a blocked TLS peer. T09 for measured recovery. T11 for server stop. T18 for restart with a live relay.

### R11-NATIVE-RECOVERY · Do not assume SCM is Tailscale's only crash supervisor

**Evidence** — The Tailscale row assigns crashes to SCM under vendor policy and ordinary link loss to the client (`WINDOWS-SERVICES.md:14`). The MeshAgent row asks for child behaviour to be checked, but the Tailscale row does not. My recollection is that the Windows Tailscale service supervises a child process with its own retry loop. The supplied files neither confirm nor refute this for the pinned version. D1-1's sole-supervisor rule covers services using WinSW failure actions, so it does not settle the native services.

**Consequence** — If the recollection is right, the recovery owner in D1 is incomplete, and the crash tests could miss a child-only failure.

**Smallest correction** — Add "Check native child processes and any internal restart loop in the pinned version" to the Tailscale row. Record the vendor service as owner of its internal restarts if confirmed. Add no project retry loop.

**Proving tests** — T09 with service and child exits tested separately. T11 for an intentional disconnect.

### D1-2, R11-STATE-ACCESS · Trace the state directory's permissions to a test

**Evidence** — D1-2 named T01, T02, T09 and T13 (`reviews/REVIEW-rev9-astra.md:64`). The lab row for authentication state covers T02 and T13–T15 (`GATEWAY-TEST-PLAN.md:38`). No row in the plan names T01, and the T09 row does not mention state after a crash (`GATEWAY-TEST-PLAN.md:36`). D3 will confirm effective access to the protected state (`IMPLEMENTATION.md:81`), and T01 checks effective permissions generally (`README.md:209`).

**Consequence** — The design is covered, but the plan does not yet ask for evidence that C can write only its state and logs, or that a surviving C and its replacement cannot both write the state after a wrapper crash. Competing instances are listed, but not tied to that failure.

**Smallest correction** — Add T01 to the authentication-state row: C can replace its state file but cannot alter its binary, configuration or keys, and other application identities cannot read or write the state. Add the single-writer check to the wrapper-loss case under T09.

**Proving tests** — T01, T09.

### R11-HOST-SUSPEND · Test suspend on the PC as well as the phone

**Evidence** — C must check expiry on resume before any traffic, and suspend never extends access (`GATEWAY-C.md:25`). The lab row lists phone suspend and clock changes only (`GATEWAY-TEST-PLAN.md:34`).

**Consequence** — A clock that pauses while the PC sleeps could extend a session without failing a listed test.

**Smallest correction** — Add PC suspend and resume across the deadline, with a relay already open and a new request sent on resume.

**Proving tests** — T02, T05.

### R11-BUDGET-SCOPE · Say where the 50 ms bound applies

**Evidence** — The 50 ms budget is "for the harness" (`GATEWAY-TEST-PLAN.md:9`). The Windows lab section gives no closure bound for C1–C4. The rule requires confirmed closure on both sides while a stalled peer stays blocked, but that peer may not observe the close until it reads again.

**Consequence** — Two testers could reach different verdicts from the same run. As a provisional figure, 50 ms is reasonable against Rev 10's non-held maxima of 2.636 ms normally and 3.084 ms under race detection (`experiments/teardown/RESULTS.md:11`). Those were Linux results and measured close *started*, so they do not validate the figure for completed closure on Windows.

**Smallest correction** — Say whether 50 ms applies to race builds and the Windows lab, or require a separate pre-registered lab bound. Define confirmed closure as a completed local close with its result on both sockets, with the peer's observation recorded separately after it resumes. Keep the no-new-forwarding rule separate from this cleanup allowance.

**Proving tests** — C1–C4, T02, T05.

### R10-KEEPALIVE-RACE · Cover reused backend connections

**Evidence** — C2's reuse rule and test follow the phone-side connection (`GATEWAY-C.md:36`, `GATEWAY-TEST-PLAN.md:21`). C3 also bounds backend I/O (`GATEWAY-C.md:37`). The experiment disabled backend keep-alives, so it gives no reuse evidence (`reviews/REVIEW-rev10-antigravity.md:48`).

**Consequence** — A deadline or late abort from one session could affect a pooled backend connection that a later session or the recovery entry uses.

**Smallest correction** — Disable backend connection reuse in C, or require the same isolation proof on that side.

**Proving tests** — C2 with consecutive requests from an ended session, its replacement and the recovery entry. T05.

### R11-REPLACEMENT-ORDER · Define when replacement access may begin

**Evidence** — A new sign-in terminates the previous session and its streams before new access (`GATEWAY-C.md:25`). The termination path marks the session ended first and finishes closure later (`GATEWAY-C.md:31`).

**Consequence** — It is unclear whether new access waits for the mark or for confirmed closure. One choice permits overlap. The other lets a stuck handler block sign-in.

**Smallest correction** — State that new access waits for confirmed closure within the teardown bound, and that the sign-in is refused with a reported fault if closure is not confirmed.

**Proving tests** — C1 with replacement of stalled relays and an injected close failure. T02.

## D1-1 and D1-2 against the proposal

Each row is a correction requested in `reviews/REVIEW-rev9-astra.md:52` or `:62`. "Adopted" means the requirement is written down. No behaviour has been tested.

| Finding | Correction requested | Rev 11 | Result |
| --- | --- | --- | --- |
| D1-1 | SCM as sole crash supervisor under WinSW | `WINDOWS-SERVICES.md:11-12`, `:21` | Adopted for both wrapped services |
| D1-1 | Final no-action entry and a stated reset period | `WINDOWS-SERVICES.md:21` | Adopted: 10 s, 30 s, no action, reset after 86,400 s |
| D1-1 | Readiness from the intended process owning its exact listeners, plus an upstream check | `WINDOWS-SERVICES.md:22` | Adopted and extended to the health listener. The actor is missing |
| D1-1 | Route withheld on a conflict | `WINDOWS-SERVICES.md:22-23` | Rule adopted. The actor is missing, so this is a must-fix |
| D1-1 | Defined response to a clean unexpected exit | `WINDOWS-SERVICES.md:23` | Adopted: possibly no retry, alert, access withheld. The alert has no named source |
| D1-1 | Old process confirmed gone before a restart counts as revocation | `WINDOWS-SERVICES.md:23`, `GATEWAY-C.md:41` | Adopted |
| D1-1 | Busy port, clean exit, wrapper loss, repeated crashes and stop during backoff tested | `GATEWAY-TEST-PLAN.md:36`, `WINDOWS-SERVICES.md:25` | Adopted |
| D1-2 | Volatile sessions separated from replay and attempt-limit state | `WINDOWS-SERVICES.md:31` | Adopted |
| D1-2 | Minimum protected writable state described for D3 | `WINDOWS-SERVICES.md:12`, `:31` | Adopted, with one file, atomic replacement and a single writer |
| D1-2 | Binaries and configuration kept read-only | `WINDOWS-SERVICES.md:12`, `:17` | Adopted |
| D1-2 | One success for simultaneous codes, replay refused after restart, safe failure when state cannot be saved | `GATEWAY-TEST-PLAN.md:38` | Adopted. The T01 and T09 links need the follow-up |

## Match to other earlier requirements

| Area | Result |
| --- | --- |
| C1 | Matches Rev 10 item 1. Reset stays limited to taken-over relays, reaches TCP below TLS, and leaves wider use open. |
| C2 | Matches item 2: registration before deadlines, fenced aborts and protection through the final flush. Backend reuse needs the follow-up above. |
| C3 | Matches item 3 for ordinary requests. The deadline on taken-over connections needs the must-fix. |
| C4 | Matches item 4 for phone admission. Recovery admission needs the must-fix. |
| C5 | Matches item 5: atomic refusal, session end, checked shutdown and a separate relay join. Recovery relays need the must-fix. |
| Open tests | S7-10A to S7-10I and the Rev 10 upload, keep-alive, reset, shutdown, strictness and hygiene IDs are all traced. R10-REPORT-OMISSIONS concerned the earlier report and needs no C test. |
| Rev 9 D1 section | Two WinSW instances, separate identities, no cross-restarts, nonzero failure exits and owner repair agree with `GATEWAY-FEASIBILITY.md:130-144`. |
| Settled decisions | The 1,800-second limit, B as a sign-in alternative only, relay-only reset and D6 staying open are preserved. |

## Checks and limits

- I read the pull request description, contribution and review guides, the three new documents, all four diffs, the current design and implementation board, the feasibility note, the Rev 7 review, the Rev 10 results and method, and the Rev 9 and Rev 10 reviews.
- I compared C1–C5 with the Rev 10 requirements, compared each correction in D1-1 and D1-2 with the proposal, and traced the open test IDs by search and by reading.
- I ran no tests, opened no external links and did not inspect upstream source. Statements marked as general knowledge or recollection need checking against the pinned versions.
- **Supersedes an earlier copy.** My first copy, on this same basis, could not define D1-1 or D1-2 because the Rev 9 reviews were not among the files supplied. This version adds that comparison and R11-STATE-ACCESS, and links the readiness must-fix to D1-1. The verdict and the three must-fixes are unchanged.
- **Prior exposure.** The published Rev 9 and Rev 10 reviews I read include some by this revision's author. I saw no other verdict from this round. An earlier status check on this revision was disclosed to me, but I have no access to its content. I cannot rule out contributions by other Claude sessions to earlier revisions.
