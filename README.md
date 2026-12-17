# Remote administration from a phone

**Revision 8 · Draft for review · Windows, MeshCentral and private Tailscale Serve**

**Step 1 is closed.** On 17 December 2026 the owner accepted every review finding as Rev 7 recommended. The next action is [step 2](IMPLEMENTATION.md#2-approve-the-design): choose a gateway that meets the [gateway requirements](#gateway-requirements) and settle D1, D3–D7 and D10. Runbook writing comes after design approval. No deployment is authorised.

| Start here | Use it for |
| --- | --- |
| [Seven-step implementation board](IMPLEMENTATION.md) | Current step, decisions, lab and production gates, failure path and handover |
| [Final review and source evidence](FINAL-REVIEW.md) | Disputed claims, smallest corrections and recommended answers to Q4–Q7 |
| [Decisions](#decisions) · [Routes](#connection-design) · [Phases](#phases) · [Tests](#acceptance-tests) | Proposed design to freeze, subject to the owner's decisions |
| [Phone](#phone-guide) · [Cut-off](#emergency-access-cut-off) · [Restore](#backup-and-restore) | Outcomes the private runbook must cover |
| [Rev 6 at 289922a][base] | Unmodified review history, alternative designs, candidate JSON and original evidence |
| [Contributing](CONTRIBUTING.md) · [Reviews](reviews/README.md) | How every change names its author and how a revision is reviewed before merging |

**Status on 17 December 2026.** D0 and D2 are approved, every review finding has a decision, and Q1–Q3 and Q6 are answered. D1, D3–D7 and D10 remain open. All T01–T20 remain pending. Rev 2 recorded no installed remote administration stack. This review did not inspect the live host or change it. Merging documentation is not consent to install, configure, enrol or expose a service.

## Scope and constraints

The owner wants to control the Windows desktop, use a terminal, transfer files and restart the PC from a phone on home Wi-Fi or mobile data. It must work after a normal reboot, before Windows sign-in, without an open terminal or an AI session. The target is no recurring fees. Security comes first, then reliability, ease of use, maintenance, cost and extensibility.

- Keep every administration interface off the public internet. No port forwarding to MeshCentral or RDP, public tunnel, Tailscale Funnel or router DMZ. No access for other VPN peers. Local console recovery must remain possible.
- Keep Defender, UAC, Windows application controls and the existing VPN’s protections intact. A security block requires investigation. Do not add blanket exceptions.
- The owner alone handles enrolment, credentials, TOTP codes and recovery material. Keep one MeshCentral administrator. AI assistants get no remote account, secrets or unattended access.
- Treat control of the server as potential control of the whole PC. A low-privilege Node service still directs a powerful Windows agent. A stolen unlocked phone may hold the VPN, password manager and second factor together.
- The server cannot repair the PC while Windows cannot boot. A firmware prompt, dead router, failed disk, lost power or a deliberate shutdown can require someone on site. Use **Restart** when away.

## Review findings

[Disposition register](IMPLEMENTATION.md#1-decide-every-finding) · [Material findings](FINAL-REVIEW.md#material-changes-by-id) · [Rev 6 findings and dissent][findings]

No finding is open. On 17 December 2026 the owner accepted M1–M7 and M9 with Rev 7's amendments, raised S7 to a must-fix enforced by the gateway, and accepted S1–S4 and S8. M8, S5 and S6 keep their Rev 5 outcomes. D2 remains settled. Accepting a correction closes its design question, not its tests. Do not count a pending verification as either a design approval or a failed test.

## Decisions

The owner records the choice, date, evidence, scope and rollback under the original ID in the [private log](#run-log). The seven decisions needed to freeze are **D1, D3–D7 and D10**. D8–D9 remain conditional until phase 9. Resolve questions that affect a safety check before that check.

| Gate and ID | Decision | Status or recommendation |
| --- | --- | --- |
| A · D0 | Project records | **Approved.** Operational project private, separate redacted review history here. |
| A · D1 | Windows service | Evaluate stable [WinSW 2.15.0][stable], one pinned wrapper and explicit parent launch mode. Define a separate recovery owner for the proposed web gateway. |
| A · D2 | Private network | **Approved 16 December 2026.** Tailscale Personal with private Serve. Test independent revocation and UDP-restricted networks. Do not reopen the WireGuard branch. |
| B · D3 | Identities | Test a restricted virtual service account for the server, a separate restricted gateway identity and a privileged Windows agent. Record exact file access. |
| B · D4 | Traffic and existing VPN | Lock down the complete policy before enrolment. Keep the existing VPN protections. **Q6 answered under M9:** the first PC change is a Tailscale-only trial with no admin route, rolled back if the existing VPN loses any protection, with local use only until an alternative is approved. Record the staging traffic separately. Signing needs no network access. |
| B · D5 | Remote authority | Decide which features remain continuously enabled and how local users see sessions. **Set by S7:** the gateway ends every control and data channel 30 minutes after sign-in. Confirm terminal identity and privilege. |
| B · D6 | Browser trust | **Route chosen under M3:** Q4 option A. Select a gateway that meets the [gateway requirements](#gateway-requirements), a trusted local recovery origin and a certificate lifecycle. Approve a non-identifying device name before [public certificate logging][ts-https]. |
| B · D7 | Device and revocation | One untagged phone, private TCP 443 only. Require independent identity-provider access and both live and new session denial. |
| C · D8 | Power | Try existing display and sleep behaviour first. Change one setting only for a demonstrated need. |
| C · D9 | Power restoration | Optional. Check the recovery key without the phone and prior firmware setting. No weakening disk protection. |
| C · D10 | Backup and lab | Before key creation choose encrypted external storage, separate recovery material, approved hypervisor, guest and no-adapter restore method. |

**Owner answers from [Rev 5][answers].** Q1 accepts the Tailscale exception. Q2 rules out Windows Sandbox and Hyper-V on the target. Q3 reports no pre-boot PIN. This does not verify disk recovery or a successful unattended restart.

**Owner decisions in Rev 8.** Every finding has a disposition in the [register](IMPLEMENTATION.md#1-decide-every-finding). The gateway enforces S7 as a hard 30-minute limit from sign-in, and the owner accepts the interruptions. M4 signs the agent without an online timestamp. M9 makes a Tailscale-only trial the first PC change, which answers Q6.

**Still open.** Q4 has its route but not its product: the gateway and its session control are chosen under D6. [Q5 and Q7](FINAL-REVIEW.md#open-questions-for-the-owner) cover non-phone authentication and guest scope. Record only redacted outcomes in review material.

**Order.** Close Gate A before Gate B. Resolve D10 before freeze. Leave D8 and D9 until phase 9 unless requested earlier.

## Connection design

### If open-source additions are required

Historical alternative, closed by D2. [Original trade-offs][alternative]. No router port forwarding, WireGuard experiment or public reachability test is needed for the selected route.

### If the owner accepts the Tailscale exception

**Accepted in Rev 5.** The owner accepted proprietary VPN components to gain an independent revocation point and a fallback when UDP is restricted. The owner chose this Q4-A route under M3 on 17 December 2026. Its components remain subject to D3–D7. Tailscale runs on the phone and the PC. The Windows client must support [unattended operation][ts-unattended]. The owner uses the phone browser. The owner still needs to decide when Terminal and Files should be available.

```mermaid
flowchart TD
    P["Approved phone"] -->|"Private HTTPS · TCP 443"| S["Tailscale Serve"]
    S -->|"Loopback · phone entry"| G["Restricted web gateway"]
    C["Local console"] -->|"Local HTTPS · recovery entry"| G
    G -->|"Filtered browser HTTP and WebSockets"| U["Loopback web listener"]
    A["Local Windows agent"] -->|"Direct WSS · verified TLS"| L["Loopback agent listener"]
    U --> M["MeshCentral"]
    L --> M
    M --> D["Protected data and keys"]
```

| Route | Required behaviour | Stop if |
| --- | --- | --- |
| Phone → Serve | One current phone on the private network. Trusted HTTPS for the approved name, no Funnel, no exit node. | Another peer can reach the UI, a warning appears or the route changes unexpectedly. |
| Serve → gateway → web UI | Separate loopback-only phone entry. Accept only the expected host and unambiguous phone address. Rebuild trusted headers, preserve HTTPS scheme and browser relay upgrades. Restrict paths to the reviewed browser surface. | A remote request is treated as local, an agent registration path is reachable, or the client gets a direct backend route. |
| Local console → gateway → web UI | Separate loopback-only HTTPS entry with a verified hostname and locally trusted certificate independent of Serve. Use a reviewed local name resolution and origin policy. Require normal authentication. | Recovery needs external DNS, the phone, a certificate exception, unprotected HTTP login or global origin relaxation. |
| Local agent → agent listener | Direct encrypted WebSocket on loopback with the expected server identity. No Serve mapping. Confirm an actual authenticated reconnect offline and after rotation. | Plain HTTP, a public hostname dependency, weaker certificate checking or an unrecognised agent. |
| Local health checks | Check each expected process and socket, the gateway and app response, and authenticated agent presence separately. | A port responds but the owning process, protocol, response or identity is wrong. |

**Failure boundary.** Do not make a gateway failure fall back to the direct proxy route. Confirm the real service owns the endpoint before forwarding credentials, including after a restart or port collision. A local program can reach loopback. A forwarded address is never a login. D6 must also specify the trusted console repair procedure if the gateway itself fails. See [the route and session review](FINAL-REVIEW.md#1-keep-private-serve-with-a-restricted-web-gateway).

### Gateway requirements

S7 and M3 fix what the gateway selected under D6 must do. It must:

- require its own sign-in with a password and a second factor, ending 30 minutes after login and never extended by use
- close every connection it carries by the time that sign-in ends, including control, desktop, terminal and file relays
- pass only the reviewed browser surface and tested relay upgrades, refusing agent registration and MQTT
- rebuild a single client address, fixed host and HTTPS scheme, and discard `CF-Connecting-IP` and every other competing forwarding or identity claim
- fail closed, never falling back to direct Serve-to-MeshCentral forwarding
- run under its own restricted identity, with a health check, shutdown, rollback and a named recovery owner

A [connection cap][caddy-stream] that counts from when each connection opened meets the first two rules only if the sign-in and the cap fit inside 30 minutes together, such as 25 plus 5. That interrupts remote control every 5 minutes. A gateway that closes connections when the sign-in ends avoids this. T02, T05 and T12 must show the result.

### Candidate settings

The [Rev 6 example][oldjson] is retained for comparison only. It has no gateway policy and does not enforce the claimed session deadline. Build one private versioned configuration for the frozen route. Do not paste historical templates into the service.

- **Listeners.** Matching dotted `cert` name and actual certificate, WAN-only mode, redirector and MPS off, discovery off, exact ports and explicit loopback binds. Use an encrypted agent listener with `agentPortTls` and the local `agentAliasDNS`. Verify the default key pair is usable. Check for both unexpected listeners and missing required ones.
- **Web.** Limit `tlsOffload` trust to the intended local hop. Preserve the verified HTTPS scheme and set `sessionSecure`. Confirm Secure and HttpOnly cookies on the phone and console. Keep agent access local. Validate the actual routing, including required browser relay traffic, even with the header policy in place.
- **Authentication.** Disable registration before first start. Separate offline account creation and promotion under M1. Keep remembered factors, login tokens, self-service resets, WebRTC and unused invitations off. Restrict downloads. The owner establishes TOTP and offline codes before any network trial. Do not put passwords or equivalent verifiers into command arguments or logs.
- **Session lifetime.** The gateway enforces the 30-minute limit under the [gateway requirements](#gateway-requirements). MeshCentral cannot: `sessionTime` only sets the browser cookie's lifetime, and the idle timer runs in the browser ([Rev 8 session evidence](#rev-8-session-evidence)). Keep MeshCentral's own login and browser idle logout as a second layer. Leave `sessionKey` unset, so a restart replaces the session-cookie key.
- **Offline operation.** Disable automatic ZIP backups and self-update. Disable automatic agent downloads with `agentDownloads.enabled` set to `false` before first service start. Sign with `agentTimeStampServer` set to `false`, as M4 decided. MeshCentral's own code-signing certificate is valid until 31 December 2049, so an online timestamp adds nothing here. Keep the approved assets and dependencies available for recovery.

### Allowed access under the Tailscale option

| Source | Permitted destination | Expected result for everything else |
| --- | --- | --- |
| Approved phone on VPN | Only the PC’s private web entry point over TCP 443 | No access to the agent port, backend, database or developer services |
| Another approved device, including one owned by the owner | None of this project’s endpoints | No MeshCentral login page or direct access to the PC under the phone policy |
| Phone with VPN disconnected, home LAN, guest Wi-Fi or internet | None of this project’s endpoints | No connection to the web UI or agent via any routable address |
| Local PC | Restricted local setup and recovery, agent and health checks | Normal application authentication still applies |

- Before PC enrolment, inspect the **entire** policy, including default permissions, old ACLs, grants, device shares, tags, subnet routes and Funnel capability. Preserve unrelated access. Start with no access to the new PC. Approve devices individually. After local checks, authorise only the current phone’s exact VPN addresses and the single PC destination. Restrict who can assign the PC tag. A shared user name is too broad.
- Add [policy tests][ts-tests] for phone TCP 443 allowed, another peer denied, phone UDP 443 denied and phone access to other services denied. Test both address families. A policy test cannot detect a service exposed directly on the LAN.
- Keep the phone untagged. Check both devices’ actual expiry dates and record a reminder before expiry. Changing tags on an authenticated PC can leave the existing expiry unchanged. [Device approval][ts-approval] · [Tag changes][ts-tags]
- Confirm Windows defaults to blocking unsolicited inbound traffic and verify effective rules across all profiles, protocols and IPv4/IPv6. Under Serve, the Node backend needs no blanket inbound allow. Avoid the Rev 2 host-wide block over IP ranges and changes by display name. An explicit block takes precedence over matching allows. [Firewall precedence][fw]
- Never infer access from address ranges alone. In particular, `100.64.0.0/10` is not proof that a request came from the approved phone. Validate the real route with the current LAN addresses. Do not transmit them to reviewers.

### Installation boundaries

| Area | Restriction |
| --- | --- |
| Application directory | Secure the root before creating secrets. Keep executables, wrapper XML, Node dependencies and reviewed configuration administrator-controlled. Allow service writes only where necessary for data, files and its own logs. Check effective rights on files and parent folders, including rights to delete or replace configuration. |
| Operations directory | Protect the root, scripts, maintenance controls and task configuration from changes by standard users or the web service. Separate application logs from supervisor state. A writable application log directory must never supply executable code or control flags. |
| Local source repository | Keep only reviewed templates, scripts, documentation, dependency locks and redacted test evidence. Never run a privileged task from a user-writable checkout. Inspect the full staged diff and untracked files before committing. |
| Private records | Keep live names, addresses, fingerprints, enrolment files, passwords, recovery codes, keys, archives and raw logs out of Git, chat and the review copy. Store secrets in a password manager or offline. |

**Package and agent checks.** Pin the exact Node, npm, MeshCentral, gateway, wrapper, VPN and agent versions privately. Review advisories, [dependency locks][npm] and the complete staged source before use. Require a read-only code tree under the service identity. Stage verified assets outside the service first. Check the release, architecture, size, full SHA-384 and any override paths. Account for the signing transformation. Compare hashes between copies of the same artefact only. Treat missing evidence, unsigned fallback or a security block as a stop. [Agent staging review](FINAL-REVIEW.md#3-stage-the-agent-before-starting-the-server)

**Account checks.** One administrator, a unique password of at least 16 characters, TOTP at fresh sign-in and offline single-use recovery codes. Verify account count, actual rights and independent recovery. Test failed-login controls last in isolation with local recovery available.

## Recovery and deliberate stops

**Design rule.** A deliberate stop wins over availability. A service crash, a connection failure and a human disconnect need different responses.

| Condition | Who acts | Required behaviour |
| --- | --- | --- |
| Emergency isolation | Owner or pre-authorised local operator | Contain first. Disable recovery, withdraw the route and stop the project services, including the gateway. Stay off through reboot. |
| Maintenance or disabled service | Local operator | Stop recovery before planned work. Drain any queued restart. A marker alone cannot disable Windows service recovery. Restore only previously enabled components after local verification. |
| Intentional VPN disconnect, expired key, approval required or revocation | Owner | Record the state. Never reconnect, approve a node, change security settings or reauthenticate automatically. If intent is unclear, leave the route off. |
| Unexpected process exit | Service Control Manager (SCM) | Proposed actions are restart after 10 seconds, restart after 30 seconds, then take no action. Verify the actual stored actions and reset interval. A repeat of the last restart action can otherwise continue indefinitely. |
| Server hang with process still present | Optional watchdog | Confirm failure twice, separate from startup and maintenance. Recover only the affected local component. Stop after the approved retry budget. |
| Internet or VPN provider outage | VPN client | Let normal reconnection work when connectivity returns. A healthy local server and agent should stay up. No restart loop. |

[Recovery review and source evidence](FINAL-REVIEW.md#recovery-verdict) · [SCM actions][scm] · [Query service settings][query]

**One crash supervisor.** Verify the actual process tree and service actions, including the reset interval and final no-action entry. Treat a missing listener as a fault even if a process exited cleanly. Never re-enable before outstanding Windows restart delays have drained. Verify that a disabled or intentionally disconnected service stays off. Review the agent and VPN defaults separately.

**Add a watchdog only for a demonstrated gap.** It should be able to alert without taking action. If approved for recovery, use a protected location, the least rights needed, an absolute executable path, one instance and bounded execution. Recheck the stop state under a lock immediately before every action, including after a delay. Never restart a deliberately stopped component. Treat missing, unreadable or inconsistent control state as a reason to withhold recovery. As proposed in Rev 4, never start a service whose start type is Disabled, and never run `tailscale up` (M5).

- Match the exact service, executable and responsible process. In PowerShell, `$pid` is the current shell’s constant [`$PID`][ps-pid]. Use `$agentPid` and check which process owns the socket. A connected socket alone does not establish an authenticated agent session.
- Check the selected UI protocol, expected application response and agent status separately. A loss of server connectivity can explain a disconnected agent. Recover the server first and reassess the agent. Do not kill all Node processes.
- With a five-minute poll, 45-second confirmation and 60-second recovery wait, a fault just after a poll can take **6 minutes 45 seconds** before the final check, plus probe and scheduling time. Use a provisional eight-minute target for a single hang and a separate two-minute crash target. Record actual end-to-end time. A scheduler timeout is not a recovery guarantee.
- If automated hang recovery is approved, allow at most three attempts per component per rolling hour. Persist counters atomically, suppress overlapping retries, retain an error event and require local review before clearing the stop. Keep logs restricted, bounded and free of credentials. Test the limit with a simulated failing check.

## Phases

These ten phases define the **technical sequence**. The [whiteboard workflow](IMPLEMENTATION.md) determines who authorises each run. The lab uses separate identities. On the real PC, until step 5 authorises a change, phases 1–2 are limited to discovery and design. For each change present the exact action, effect, irreversible consequences, check and rollback. The owner runs elevated changes unless explicitly delegated.

| Phase | Work | Required evidence |
| --- | --- | --- |
| 1 · Discovery | Check [outstanding items](#evidence-and-history), phone OS, VPN constraints, independent recovery, lab resources and ownership of existing routes. | Known gaps and approved stop criteria. No new VPN installation during discovery. |
| 2 · Design | Freeze decisions, versions, routes, permissions, expiry mechanism and rollback. After lab rehearsal and change approval, start PC rollout with a bare VPN-only check before phase 3. | Non-phone recovery, initial denial, pre-login and two-minute network loss with all VPN protections intact. These are prerequisites, not full T18/T19 passes. |
| 3 · Isolated setup | Require frozen D1, D3–D7 and D10. Record prior state. Restrict roots and traffic before first start. Use verified offline assets, local enrolment and the first backup. | T01, T02, T04 initial denial, T08 and T14. No phone route. |
| 4 · Local verification | Prove recovery, local functionality, service identity and cut-off from the console. | T03, local parts of T05, T06, T11 and T16. Confirm rollback. |
| 5 · Supervised Wi-Fi trial | Approved test phone initially denied. Verify policy before enabling access, repeat live negative tests with someone present and revoke at the end. | T04–T07, T16, then T12. Require explicit local reauthorisation. |
| 6 · Service recovery | Test the agreed supervisor. Keep a watchdog out unless a measured gap warrants it. Rehearse maintenance and isolation. | T09–T11, T13. Repeat T12 after recovery changes. |
| 7 · Mobile trial | Fresh session over mobile data, then restart with the PC supervised. | T16–T17, then T18 before local sign-in. |
| 8 · Security review | Reconcile identities, sessions, effective policy, denial tests, rotation and independent recovery against final settings. | T02–T08, T11–T13. Resolve every unexplained access. |
| 9 · Resilience | Test link and display loss. Only change power settings with D8–D9 approval. | T16 and T18–T20. Explain any unselected feature. |
| 10 · Restore and release | Close trial access. Refresh the encrypted copy, prove isolated restore and repeat affected checks. | T14–T15 and final evidence review. Owner releases routine phone access last, then hands over to operations. |

## Acceptance tests

**All tests are pending.** Keep lab results separate from target results in the [private log](#run-log). The [lab matrix](IMPLEMENTATION.md#4-rehearse-in-a-lab-vm) specifies what cannot be proven on a VM. Missing resources mean `BLOCKED` when a check is attempted. Only unselected features may be `N/A` with a reason. Preserve previous evidence after a rerun.

| ID | Exercise | Passing observation |
| --- | --- | --- |
| T01 | Verify builds, pre-start restrictions, effective permissions, independent staged assets and service identities. | Standard users cannot read secrets or alter privileged files or controls. No service starts before restrictions apply. |
| T02 | Verify one administrator, closed registration, fresh MFA, normal logout, idle and backgrounded phone sessions. | No fresh access without MFA, no remembered factor. The gateway ends existing control and rejects old authorisation 30 minutes after sign-in, whether active or idle. Re-entry needs a fresh password and second factor. |
| T03 | Check real listeners, port ownership and both address families from a second device. Include UDP, local gateway entries, default ports and a lab port conflict. | No wildcard MeshCentral binds, LAN or public access, unexpected listeners, drift or false readiness. Wrong owner or unavailable port keeps the route closed. |
| T04 | Run policy assertions before and after the phone grant. Repeat from another approved peer under the same owner. | Initially neither peer connects. Afterwards only the phone reaches TCP 443. An out-of-VPN failure alone is insufficient. |
| T05 | Check browser requests, control and file relays, agent separation and handling of untrusted forwarding metadata in the lab. | Required WebSockets work. The approved phone is never classified as local. No remote agent enrolment or direct backend access. No connection outlives the gateway sign-in. Gateway failure closes the route. |
| T06 | Verify unrelated local applications still work. Confirm from the phone that their service ports are inaccessible. | Intended local use still works. The phone has no direct network access to those services. |
| T07 | Verify certificate, name, cookie attributes, redirects and expiry on both browser entries. Rehearse rotation and offline local recovery. | Warning-free fresh login. Secure cookies. Agent stays authenticated or reconnects securely after rotation. |
| T08 | Trace the verified asset to the signed installer and authenticated local agent. Observe a cold start offline and test a missing asset in the lab. | Correct identity, no unsigned fallback or unexpected fetch. Agent reconnects without VPN DNS. Missing required assets stop installation. Observe no release polling or unexpected agent downloads over 48 hours (S4). |
| T09 | Rehearse unexpected server child, parent, wrapper, gateway and agent exits separately. | One recovery owner per fault, no stale processes. Target two minutes for safe recovery. No impact to unrelated applications. |
| T10 | Simulate a process that exists but fails its application check. Start the clock just after a poll. | Measured detection and recovery meet the agreed target. If monitoring only alerts, record the unresolved availability gap. |
| T11 | Request maintenance during a delayed restart. Check an intentional VPN disconnect and disabled service. | No unsolicited restart through the longest pending delay, two applicable monitoring intervals and reboot. No unrelated mappings lost. Restore only on explicit local approval. |
| T12 | With a session open, revoke the test phone from a different trusted device. Separately exercise local emergency isolation with a pending retry. | Live control ends and a fresh login fails. Measure each separately against the one-minute target. Verify denial after reboot. Keep access off until the owner reauthorises it. |
| T13 | Simulate repeated failures without corrupting production. Rehearse loss of the only phone. | Recovery reaches its cap and alerts if enabled. The owner can revoke access and recover MFA from a separate trusted device. |
| T14 | Stop writes, encrypt the snapshot and reopen with independent recovery material. Check automatic backup behaviour over 24 hours. | Complete, readable snapshot including keys and stored files. No plaintext automatic ZIP or unprotected staging copy. |
| T15 | Restore in the approved disconnected guest. Compare identities, accounts, records, authentication and one harmless file. | Complete agreed platform checks. No production contact, live-file change, writable shared path or retained duplicate identity. |
| T16 | Test each display, input, lock screen, terminal identity and a harmless file round-trip. Repeat after display sleep. | Both displays work individually. Actual terminal rights are recorded. The returned file hash matches. No UAC protections changed. |
| T17 | Test mobile data with Wi-Fi off, VPN-off denial and return from 30 seconds in aeroplane mode. Repeat with UDP restricted. | No access without VPN. Fresh access recovers, aiming for one minute. Record actual relay and timing. |
| T18 | Sign out, then restart Windows with normal VPN protection. No local login. | A fresh authenticated mobile session controls the lock screen before local sign-in. |
| T19 | Disconnect Ethernet for two minutes and restore it while the PC remains powered. | The local agent stays connected. The VPN and a new phone session recover without weakening the kill switch or changing firewall policy. |
| T20 | Only with D9 approval, confirm off-PC disk recovery material, stop any local databases cleanly, verify they have stopped and shut down Windows fully before switching mains off and back on. | If selected, the PC powers up and passes T18. This simulates AC restoration after shutdown. Never cut power to running Windows. |

## Phone guide

**Until handover use this guide only for approved trials.** Enrol only the chosen phone and keep the application route closed until the relevant gate. Prove independent identity-provider access before relying on the phone.

### One-time setup

1. At the PC, enrol MeshCentral TOTP with the phone’s authenticator. Store recovery codes off the phone and the PC. Keep a second way to access the VPN identity provider. Test that route before leaving home.
2. Install Tailscale from the official store for [iPhone][ios] or [Android][android]. Open the app, accept the VPN profile and sign in to the intended private network. From a trusted device, approve this specific phone. Leave the exit node off. Check for [conflicts with other VPN apps][other-vpn].
3. Verify the PC is running [unattended][ts-unattended]. Confirm the device name, approval, access tests and expiry. With the phone on Wi-Fi, connect the VPN, open the private HTTPS address from the password manager and stop if the browser warns about the certificate.
4. Sign in with password and TOTP. Add a home-screen shortcut from Safari’s Share menu or Chrome’s menu. Repeat the fresh login on mobile data with Wi-Fi off. Test the VPN-off denial before relying on the shortcut. Keep the route off between approved trials.

### Everyday use

1. Connect the phone VPN and open the saved HTTPS shortcut.
2. Sign in, choose the PC and open **Desktop**, **Terminal** or **Files** as authorised. Use landscape and one monitor at a time. Reduce image quality on a slow connection.
3. Use the viewer’s **Send Ctrl+Alt+Del** control if required at the lock screen. Check the terminal identity before making changes. The session may have system privileges.
4. Lock Windows when finished, disconnect the viewer and sign out of MeshCentral. Disconnect the phone VPN if using it manually.

If the page fails, check VPN status, key expiry, the saved name and the PC’s power state. If login works but the screen is black, switch displays and check the local agent. If problems appear only with another VPN, pause the trial and review the conflict. Do not relax TLS, cookie settings or the kill switch as a quick fix.

## Emergency access cut-off

Keep an offline copy away from both the PC and the phone. Never rely on commands completing inside the session being terminated.

1. **Lost phone.** From an independent trusted device, remove the phone from [Machines][machines], withdraw its grant and secure the identity provider. Check that live control ends and fresh access fails. If the service is [unavailable][ts-outage] or the result cannot be confirmed, assume access may still be live and arrange on-site isolation.
2. **Suspected host compromise.** Isolate the PC from all networks immediately where safe. Keep it powered and preserve evidence. Disable project recovery, stop and disable the server, gateway and agent and verify their processes have ended. Withdraw the mapping while the daemon is available, before any authorised VPN shutdown. Containment takes priority if the daemon is unavailable. Do not depend on a remote session.
3. **Planned withdrawal.** Use the recorded, project-specific [Serve off operation][ts-serve-cli]. A global reset or node-wide disconnect affects unrelated services. Verify the prior route inventory, pending restart delays and denial through reboot.
4. **Before restoring access.** From a trusted environment, inspect devices, grants, logins and file activity. Revoke sessions and tokens, rotate affected credentials and replace exposed TOTP and recovery codes. A service restart alone does not prove old sessions are invalid. If privileged access may have been abused, keep the PC isolated pending a trusted rebuild or investigation.
5. **For a replacement phone.** Remove the old device and address entries first. Enrol the replacement as a new device, update both address families and repeat T04–T07, T12 and T17. Only the owner reauthorises access.

## Backup and restore

**Proposed schedule.** Create the first encrypted backup after local enrolment, before remote access. Refresh it after identity, configuration or version changes, before upgrades and at least monthly while in use. Keep two recoverable generations on separate media, one disconnected. Practise a restore at handover and after material changes. The owner can adjust this schedule under D10.

- Enter local maintenance, stop writes and verify a clean server stop. Capture `meshcentral-data`, `meshcentral-files`, any external database if later introduced, version and dependency records, the wrapper definition, gateway policy and recovery certificate material, and the sanitised project source. Record explicitly if a folder is empty. Keep archives and live secrets outside the source repository. [MeshCentral backup guidance][mc-guide]
- Encrypt directly to protected storage using the D10 choice. Verify the archive and check that an unauthorised reader cannot list filenames. Keep the passphrase off the archive device. [7-Zip format][zip] · [VeraCrypt volumes][vc]
- Test in a disposable machine or VM with networking disconnected, no shared writable production paths, no VPN enrolment, no live agent and no outbound notifications. Stage trusted packages first. Check absolute paths, scheduled jobs, update settings and logging destinations before startup. Use a restricted encrypted workspace and destroy the disposable copy after T15. If unavailable, mark full restore **BLOCKED**. Checking an archive proves readability only.
- For a real rebuild, isolate first, restore approved components and permissions, verify server identity and accounts, then reconnect the agent and enrol the VPN separately. Do not restore old access grants or revoked credentials blindly. Repeat local and phone tests before enabling recovery.

**Rollback and removal.** If a trial fails, close the new route first. Restore the last known-good combination of software, configuration and compatible data while isolated. Remove only project-owned tasks, services, rules and settings by recorded identity. Restore each changed value from its saved prior state, subject to the owner’s review of any previously unsafe rule. Never delete a shared policy tree, remove an unrelated VPN installation or erase the last good backup. Recheck T03 and T06.

## Evidence and history

**Outstanding discovery.** Confirm independent disk recovery, existing VPN behaviour before login, other protected services, off-PC backup coverage and the independent recovery device. Check [recovery-key access][bitlocker] privately. Router reachability for the closed WireGuard alternative is out of scope.

### Run log

Append results without overwriting earlier entries. For future runs record UK time, phase, decision or test ID, exact build or commit, operator, expected and observed result, elapsed time, redacted evidence reference, outcome and rollback if needed.

Operational records remain private. The acceptance tests in this review copy remain pending.

### Evidence limits

[Final review](FINAL-REVIEW.md) identifies the exact static sources reviewed. A source match does not establish behaviour on Windows. Recheck the final builds and log actual results privately.

### Rev 4 source evidence

[First source-level proposals and original observations][r4]. Rev 5 records owner decisions only.

### Rev 6 source evidence

[Second source-level proposals, package identity and dissent][r6]. The former candidate JSON is historical and must not be used as a runbook.

### Rev 8 session evidence

Static reading of the MeshCentral 1.3.2 package and cookie-session 2.1.1 on 17 December 2026, linked at `7d16cba`, the commit Rev 7 matched to the package. Nothing was run.

| Observation | Source |
| --- | --- |
| `sessionTime` only becomes the session cookie's `maxAge`. | [webserver.js 7285–7293][s-cookie] |
| Each signed-in request writes the current minute into the session, so the cookie is reissued as it is used. | [webserver.js 7496–7501][s-touch] |
| cookie-session checks the cookie's signature, not its age. | [cookie-session 2.1.1][s-cs] |
| The only server-enforced expiry comes from a login token's end date. Every login first deletes it. | [webserver.js 625–633][s-token], [1718–1732][s-auth] |
| That expiry is what closes the control connection and refuses WebSocket sign-in. | [meshuser.js 133–138][s-expiry], [webserver.js 9358–9363][s-ws] |
| The idle timeout is only sent to the page, which runs the timer. | [meshuser.js 634–639][s-idle] |
| A logout is remembered in memory, and entries over two hours old are dropped at a later logout. | [webserver.js 11249–11253][s-destroyed] |
| Without a configured `sessionKey`, each start generates a new session-cookie key. | [meshcentral.js 2054–2069][s-key] |
| WebSocket tickets last 60 minutes and use a key kept in the database, so they survive a restart. | [webserver.js 9528–9531][s-ticket], [meshcentral.js 2215–2223][s-lcek] |
| `agentTimeStampServer: false` removes the timestamp server, which is otherwise `http://timestamp.sectigo.com`. | [meshcentral.js 3413–3416][s-stamp] |
| MeshCentral issues its own code-signing certificate valid until 31 December 2049. | [certoperations.js 697–703][s-cert] |

## Next review

The broad design review ended with Rev 7, and step 1 is closed. [Approve and freeze the design](IMPLEMENTATION.md#2-approve-the-design), then review the runbook as a change, following [the review process](CONTRIBUTING.md#how-a-revision-is-reviewed). Reopen design only for a failed assumption, new evidence, changed scope or an unresolved mandatory control.

[base]: https://github.com/wanwuwi/remote-admin-review/blob/289922a10cffbdf300c377e37410b32d333c575c/README.md
[answers]: https://github.com/wanwuwi/remote-admin-review/blob/289922a10cffbdf300c377e37410b32d333c575c/README.md#decisions
[findings]: https://github.com/wanwuwi/remote-admin-review/blob/289922a10cffbdf300c377e37410b32d333c575c/README.md#review-findings
[oldjson]: https://github.com/wanwuwi/remote-admin-review/blob/289922a10cffbdf300c377e37410b32d333c575c/README.md#candidate-settings
[alternative]: https://github.com/wanwuwi/remote-admin-review/blob/289922a10cffbdf300c377e37410b32d333c575c/README.md#if-open-source-additions-are-required
[r4]: https://github.com/wanwuwi/remote-admin-review/blob/289922a10cffbdf300c377e37410b32d333c575c/README.md#rev-4-source-evidence
[r6]: https://github.com/wanwuwi/remote-admin-review/blob/289922a10cffbdf300c377e37410b32d333c575c/README.md#rev-6-source-evidence
[mc-guide]: https://docs.meshcentral.com/meshcentral/
[stable]: https://github.com/winsw/winsw/releases/tag/v2.15.0
[ts-https]: https://tailscale.com/docs/how-to/set-up-https-certificates
[ts-serve-cli]: https://tailscale.com/docs/reference/tailscale-cli/serve
[ts-tests]: https://tailscale.com/docs/reference/syntax/policy-file
[ts-approval]: https://tailscale.com/docs/features/access-control/device-management/device-approval
[ts-tags]: https://tailscale.com/docs/features/tags
[fw]: https://learn.microsoft.com/windows/security/operating-system-security/network-security/windows-firewall/rules
[scm]: https://learn.microsoft.com/en-us/windows/win32/api/winsvc/ns-winsvc-service_failure_actionsa
[query]: https://learn.microsoft.com/en-us/windows/win32/services/configuring-a-service-using-sc
[ios]: https://tailscale.com/docs/install/ios
[android]: https://tailscale.com/docs/install/android
[other-vpn]: https://tailscale.com/docs/reference/faq/other-vpns
[ts-unattended]: https://tailscale.com/docs/how-to/run-unattended
[machines]: https://console.tailscale.com/admin/machines
[ts-outage]: https://tailscale.com/docs/reference/coordination-server-down
[zip]: https://www.7-zip.org/7z.html
[vc]: https://veracrypt.io/en/Creating%20New%20Volumes.html
[bitlocker]: https://learn.microsoft.com/en-gb/windows/security/operating-system-security/data-protection/bitlocker/recovery-overview
[ps-pid]: https://learn.microsoft.com/en-us/PowerShell/module/microsoft.PowerShell.core/about/about_automatic_variables?view=powershell-5.1
[npm]: https://docs.npmjs.com/cli/v11/commands/npm-ci/
[caddy-stream]: https://caddyserver.com/docs/caddyfile/directives/reverse_proxy
[s-cookie]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L7285-L7293
[s-touch]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L7496-L7501
[s-cs]: https://www.npmjs.com/package/cookie-session/v/2.1.1
[s-token]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L625-L633
[s-auth]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L1718-L1732
[s-expiry]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshuser.js#L133-L138
[s-ws]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L9358-L9363
[s-idle]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshuser.js#L634-L639
[s-destroyed]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L11249-L11253
[s-key]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshcentral.js#L2054-L2069
[s-ticket]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L9528-L9531
[s-lcek]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshcentral.js#L2215-L2223
[s-stamp]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshcentral.js#L3413-L3416
[s-cert]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/certoperations.js#L697-L703
