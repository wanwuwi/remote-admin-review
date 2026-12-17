# After the review · the path to go-live

**Current step 2 of 7 · Design decisions needed**

**Design freeze pending · Runbook not started · Production changes not approved**

Step 1 closed on 17 December 2026: every finding has a decision, recorded below and privately. Continue with [step 2](#2-approve-the-design): screen gateway candidates against the [gateway requirements](README.md#gateway-requirements), close D1, then select one under D6 and settle the rest of Gate B, with D10 brought forward. The screening is in the [gateway feasibility note](GATEWAY-FEASIBILITY.md), reviewed and corrected. A teardown experiment outside the PC comes first once the owner approves its direction. No PC change is needed to make these choices.

[Gateway feasibility, Rev 9](GATEWAY-FEASIBILITY.md) · [Rev 7 final review, before step 1](FINAL-REVIEW.md) · [Rev 8 and Rev 9 reviews](reviews/) · [Design and T01–T20](README.md) · [Decision and evidence forms](#private-records)

This is the versioned companion to the whiteboard *After the review: the path to go-live*, read on 16 December 2026 and updated on 17 December 2026. The seven steps below follow the board. Step 1 is done, and yellow marks the current step. The ten [engineering phases](README.md#phases) describe the work inside those steps. They are separate numbering systems.

```mermaid
flowchart TD
    A["1 · Decide every finding · done"] -->|"No open must-fix"| B["2 · Approve the design"]
    B -->|"Design frozen"| C["3 · Write the runbook"]
    C -->|"Runbook approved"| D["4 · Rehearse in a lab VM"]
    D -.->|Rehearsal fails| B
    D -->|"Lab evidence accepted"| E["5 · Raise a change request"]
    E -->|"Owner says go"| F["6 · Roll out in phases"]
    F -->|"Acceptance tests pass"| G["7 · Hand over to operations"]
    classDef done fill:#e2f0e5,stroke:#3d7a4c,color:#14301c
    classDef next fill:#fff1ae,stroke:#8a6113,color:#312509
    classDef later fill:#edf1f5,stroke:#657589,color:#182a3c
    class A done
    class B next
    class C,D,E,F,G later
```

**How to advance.** Record the decision or observation in the private log, update the current step and next action there, then move the board marker. Use the same IDs in each place. If the records disagree, use the latest documented private decision and reconcile the board. The public copy is a design snapshot. A merge, tick or reviewer recommendation cannot approve a change or turn a test green.

## 1. Decide every finding

*Close the review on paper · Engineering phases 1–2 · Owner decides · Done on 17 December 2026*

This step reconciled the [Rev 4 proposals][rev4], [Rev 5 owner answers][rev5], [Rev 6 proposals][rev6] and [the Rev 7 review](FINAL-REVIEW.md). The board called for three reviews. Their attribution was checked privately: three different reviewers wrote Rev 4, Rev 6 and Rev 7, so Rev 6 counts as the independent response.

**Must-fix decisions.** The owner accepted every row on 17 December 2026. Accepting a correction closes its design question. It leaves the associated tests pending.

| ID | Decision | What the decision settles | Proof later |
| --- | --- | --- | --- |
| M1 | Accepted with amendment | Closed registration, protected offline account creation and separate promotion, local MFA before exposure | T01–T03 |
| M2 | Accepted with amendment | One phone, entire policy checked, no reliance on client-supplied identity | T04–T06 |
| M3 | Accepted: Q4-A gateway replaces direct forwarding | One filtered browser route, independent local HTTPS recovery and direct local agent TLS | T02, T03, T05, T07, T08, T14 |
| S7 | Accepted and raised to must-fix | A hard 30-minute limit from sign-in, enforced by the gateway on live connections and re-entry. Interruptions accepted | T02, T05, T12 |
| M4 | Accepted: offline staging replaces live fetch | Verified offline staging, signing with no online timestamp, no unsigned fallback | T01, T08 |
| M5 | Accepted with amendment | Intentional stop wins, route-specific withdrawal, bounded recovery, separate incident cut-off | T09–T13 |
| M6 | Accepted with amendment | Encrypted off-PC backup, no-adapter restore and separate rehearsal environment | T14, T15 |
| M7 | Accepted | No default extra listeners, address drift or silent switch to another port | T01, T03 |
| M9 | Accepted with amendment | A Tailscale-only trial as the first PC change, before MeshCentral, after permission to change each environment. Answers Q6 | T04, T18, T19 |

**Other findings.** The owner accepted each recommendation below on 17 December 2026. Earlier outcomes stand.

| ID | Decision or recorded outcome |
| --- | --- |
| S1 | Accepted. One server wrapper and one crash supervisor. Prove bounded retries and independently check readiness. |
| S2 | Accepted. Retain current power settings unless a failure justifies a change under D8–D9. |
| S3 | Accepted. Use versioned templates and one private evidence log. Keep secrets and raw operational records out of Git. |
| S4 | Accepted. Disable automatic downloads separately from polling, with 48 hours of observed evidence. |
| S8 | Accepted. Use a qualified Windows guest for full rehearsal. A Linux check covers only the data subset. |
| M8, S5 | Resolved by D2. The chosen technology still needs T12, T13 and T17. |
| S6 | Closed on the owner's no-PIN report. Disk recovery and actual reboot remain to be checked. |

**Exit** · Every finding has a disposition. Record `ACCEPT` with the correction, `REJECT` with evidence and reason, or `DEFER` with a named risk owner, mitigation and review date. A deferred must-fix still blocks freeze. No unresolved mandatory requirement can be waived by relabelling it. **Met on 17 December 2026.**

**Rev 8 review.** The two [reviews of Rev 8](reviews/) returned REVISE. On 17 December 2026 the owner accepted every finding: one gateway deadline, ingress rules with the gateway's sign-in on the phone entry only, both sign-in layers through operations, the M5 cut-off proof, the M9 rollback triggers, and corrections to evidence, signing, order and S8. This revision folds them in. General design review ends here.

**Rev 9 review.** The two [reviews of Rev 9](reviews/) returned REVISE on gateway feasibility. On 17 December 2026 the owner accepted every finding. Cancellation alone does not end a stream, so a minimal gateway must close each session's connections itself, and a teardown experiment outside the PC comes first. The gateway also needs single-use recovery codes and TOTP replay protection, with one protected state file. B stays only as an alternative for sign-in. A second sign-in ends the earlier session. Revocation without the phone is open under D6. Classifications, headers, cookies, service supervision, build and exclusions are corrected. Evidence that only a build or the lab can give stays with its tests.

**Rev 10 review.** The two [reviews of Rev 10](reviews/) returned REVISE on the teardown experiment. On 17 December 2026 the owner accepted every finding as reconciled. The experiment stands as feasibility evidence for C, with its claims narrowed and the unproven ones marked. Its three proposals for C's specification are replaced by five requirements: reset only taken-over relay sockets, keep the write deadline through the final flush with aborts stopped before the handler returns, interrupt reads as well as writes, check the deadline itself when registering a connection, and complete the shutdown sequence. The new tests go to C's own test suite and the Windows lab. See [the results](experiments/teardown/RESULTS.md#what-cs-specification-needs).

## 2. Approve the design

*Close the review on paper · Engineering phases 1–2 · Owner signs*

Keep **D0** (private operational project) and **D2** (Tailscale Personal with private Serve). [D1, D3–D7 and D10](README.md#decisions) need owner decisions before freeze. Screen gateway candidates against S7 and M3 first, then close Gate A (D1) before selecting under D6 in Gate B (D3–D7). The [gateway feasibility note](GATEWAY-FEASIBILITY.md) does the screening, recommends a gateway and sets out its D1 implications, for review and the owner's decision. If the owner approves its direction, a teardown experiment outside the PC comes before the gateway's specification joins the frozen design. The owner approved C as the experimental direction on 17 December 2026, and the cloud run is in [experiments/teardown](experiments/teardown/RESULTS.md) for review. Bring D10 forward from Gate C to protect the first keys. D8 and D9 stay at phase 9 unless a proposed change brings them forward.

| Decision | Freeze record |
| --- | --- |
| D1, D3 | Pin the Windows launch mode, wrapper, service identities, permissions and retry owner for each component. |
| D4 · Q6 | Define permitted traffic and required staging. Signing needs no network access. Q6 is answered under M9: a Tailscale-only trial comes first and rolls back on any coexistence conflict, including initial denial failing, either VPN failing before login or no recovery two minutes after link loss. No weakening existing protection. |
| D5 | Specify enabled desktop, terminal and file privileges and session visibility. S7 fixed what ends a session on every channel: the gateway's limit, 30 minutes after sign-in. |
| D6 · Q4 | Select the browser gateway, screened against the [gateway requirements](README.md#gateway-requirements) before D1 closes, with the exact local recovery method, DNS and certificate lifecycle. The route, the 30-minute deadline and the phone-only gateway sign-in are decided. Approve public certificate-name disclosure separately. |
| D7 · Q5 | Define one device, initial denial, independent identity-provider access and the lost-phone procedure. At Gate B, verify fresh authentication from a separate trusted device without the phone. Keep live revocation tests for the authorised trials. |
| D10 · Q7 | Name the encryption method, independent media, the licensed Windows guest's source, hypervisor, isolation, restore scope and cleanup. S8 already fixes the guest's scope. |

**Threat model to sign.** Treat the privileged agent, administrator session and recovery material as capable of controlling the whole PC. Check a lost unlocked phone, an unintended peer, misleading proxy identity, an untrusted local process, a compromised service, provider failure and a stolen backup. For each record prevention, detection, containment and residual risk. A terminal on the PC still has local reach even if other apps have no direct phone route.

**Supplier check.** Confirm [Personal eligibility and cost][pricing], proprietary dependencies, the identity provider and independent recovery, [certificate transparency][https], expiry, and [revocation limits during an outage][outage]. Record the exit plan if terms or availability change. Require an independent destination for alerts and audit copies which the server cannot delete.

**Exit** · The risk owner signs a specific private design commit, endpoint map, threat model, supplier review and test plan. Name any assumptions left for the lab and the failure that would invalidate each. Unselected software or an unspecified security control is a design decision still open. Only then begin step 3.

## 3. Write the runbook

*Prepare outside production · Runbook author and independent checker*

Use the frozen design only. For each phase specify environment, prerequisites, operator, exact versioned command or UI action, expected observation, evidence ID, stop condition, rollback and rollback check. Mark irreversible actions before the point of consent. Separate lab variables and real settings. Keep passwords, private endpoints, keys, enrolment material and original logs out of Git.

**Exit** · A peer checks the procedure and rollback like a code change. The owner approves a pinned runbook revision for lab use only. The design review does not grant that approval.

## 4. Rehearse in a lab VM

*Prepare outside production · Lab operator with the owner's permission*

Use a disposable Windows environment, test identities, synthetic files and an isolated test network for live routing tests. No production identity or access to the real PC. Keep the **T15 restore guest offline**, with no virtual network adapter or writable production shares. It cannot double as a connected copy of a restored system.

Cover every ID in the [acceptance catalogue](README.md#acceptance-tests). Capture lab observations and target-PC obligations separately.

| Tests | Evidence required before the change | Evidence reserved for the actual PC |
| --- | --- | --- |
| T01–T03 | Clean installation, permissions, first login, real session cut-off, listeners, port collision, cold start and rollback | Effective Windows rights, actual sockets and local recovery |
| T04–T08 | Denial before grant, second peer denied, correct browser identity, separate authenticated agent, rotation, offline start and S4 observation | Actual policy, phone, LAN, existing applications, certificate and installed agent |
| T09–T13 | Isolated fault and maintenance rehearsals, bounded recovery, active and fresh session cut-off, lost-phone recovery | Supervised verification of installed recovery and revocation using test identities where needed |
| T14–T15 | Encrypted lab snapshot, offline restore, local authentication and cleanup, including the 24-hour backup check | Real encrypted backup and isolated verification, never a second live identity |
| T16–T19 | Rehearse control, file integrity, network loss, restart and reauthentication on the lab setup | Physical displays, carrier, UDP-restricted network, pre-login, real VPN coexistence and Ethernet loss |
| T20 | Review the shutdown, recovery and rollback procedure only | Physical mains-return check only if D9 selects it and it is safe |

**Exit** · Every applicable lab check passes, especially M3 end to end, and rollback works. A lab-only success never grants a PC pass. Carry genuinely hardware-only observations into the change request as explicit checkpoints. A missing lab prerequisite is `BLOCKED`. On rehearsal failure **return to step 2**, record the failed assumption, revise and reapprove the affected design and runbook, then repeat affected tests.

## 5. Raise a change request

*Production approval · Owner acts as the change authority for this personal system*

Record scope, exact revisions, risk and impact, lab evidence, deferred physical checks, time slot, on-site operator, independent recovery device, prior state, rollback trigger, last safe rollback time and how recovery will be verified. Confirm a usable backup before risking existing data. Separate approval for a supervised phone trial from permission for routine access.

**Exit** · Explicit, dated `GO` for the specified change window. `NO-GO`, expiry, a material change or missing recovery access keeps the route closed. A different version needs fresh consideration.

## 6. Roll out in phases

*Production · Owner or explicitly delegated operator, with someone at the PC*

1. Reconfirm phases 1–2. Start with the approved VPN-only coexistence check, including before login and after network loss, with no admin app exposed. Stop and roll back on any coexistence conflict: initial denial failing, existing protection or recovery breaking, either VPN failing before login, or connectivity not recovering two minutes after network loss.
2. Complete phases 3–4 locally with no phone route. Verify the first backup, local isolation and rollback before trial access.
3. Use **temporary, supervised** access for phases 5–9 only when the test needs it. Withdraw it between trials. Record each reauthorisation. Repeat the affected checks after fixes, restarts, revocation or configuration changes.
4. Close the route for phase 10 restore verification. Reconcile the evidence and repeat relevant checks on the final configuration. **Routine phone access is the last release action** and requires explicit owner acceptance.

**Stop on the first FAIL.** Withdraw trial access, contain any exposure, preserve evidence, use the approved rollback, verify local recovery and record the result. Required `BLOCKED` checks also stop progression. Return design failures to step 2, procedure errors to step 3 and changed production scope to step 5 after rehearsal.

**Exit** · Every required T01–T20 result is evidenced for its intended scope. Only an unselected feature may be `N/A`, with the owner's reason. No uncontained risk, missing approval or outstanding mandatory check.

## 7. Hand over to operations

*Operations · Named owner*

Verify alert delivery independently of the PC, audit copies protected against deletion by the service, update and rollback ownership, backup and restore cadence, certificate and device expiry reminders, lost-phone instructions accessible offline, and periodic device and access reviews. Record who acts when nobody is at home. Confirm the operator can recover without the phone. Give each recurring check an owner and next due date.

**Exit** · Hold a post-go-live review. Record the date, owner, unexpected behaviour, access list, failed or slow recoveries and any action with a due date. Reopen only the affected step when something changes.

## Private records

Use these fields in the private project. The public checklist holds no live owners, hostnames, addresses, credentials, raw logs or evidence locations.

| Record | Fields to complete privately |
| --- | --- |
| Finding | ID · source revision · disposition · rationale · correction · risk owner · due date if deferred · linked tests |
| Decision | D/Q IDs · choice · residual risk · owner · UK date · frozen commit · rollback or irreversible consequence |
| Test | T ID · lab or PC · phase · builds · expected · observed · duration · PASS / FAIL / BLOCKED / N/A · redacted reference · rollback |
| Change | Scope · risk · window · operator · lab evidence · rollback trigger and deadline · owner GO / NO-GO · outcome |
| Handoff | Board step · engineering phase · last verified evidence · unresolved IDs · next action · who decides · condition to proceed |

[rev4]: https://github.com/wanwuwi/remote-admin-review/commit/cf45452
[rev5]: https://github.com/wanwuwi/remote-admin-review/commit/991efeb
[rev6]: https://github.com/wanwuwi/remote-admin-review/commit/b4213b7
[pricing]: https://tailscale.com/pricing
[https]: https://tailscale.com/docs/how-to/set-up-https-certificates
[outage]: https://tailscale.com/docs/reference/coordination-server-down
