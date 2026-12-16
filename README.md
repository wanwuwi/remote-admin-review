# Remote administration from a phone

**Public review copy · Revision 6 · MeshCentral on Windows**

> This proposal is for design review only. Identifying details, machine inventory, local service ports and operational history have been removed. See [Next review](#next-review) for the questions to address.
>
> **Revision 4** adds one reviewer's source-level findings, labelled **Rev 4**. They are proposals only. None of them is approved, and no test has run.
>
> **Revision 5** records the owner's answers to Q1–Q3 on 16 December 2026, labelled **Rev 5**. D2 is decided: Tailscale.
>
> **Revision 6** adds a second independent reviewer's source-level findings against `meshcentral@1.3.2`, Tailscale Serve and WinSW `v2.15.0`, labelled **Rev 6**. They are proposals only. None of them is approved, and no test has run.

| Question | Answer |
| --- | --- |
| What is the verdict? | **REVISE** the design before deployment. Rev 4 and Rev 6 proposals, plus the Rev 5 owner answers, are ready for further independent review. |
| What is approved? | D0 and D2 are complete. D2 selects Tailscale (Rev 5). All other decisions remain open. |
| What is running? | Rev 2 recorded no remote administration stack installed. Neither later review made deployment changes. No acceptance test has run. |
| Who decides? | Only the project owner approves changes. Reviewers can recommend changes and request evidence. |
| What should the next reviewer do? | Read [the findings](#review-findings), challenge [the proposed connections](#connection-design) and return [a verdict](#next-review). No installation or system changes. |

**Recommendation.** Keep MeshCentral and its agent on the same Windows PC. Allow one phone to reach the web interface through a private VPN. Create the sole admin account locally, prove that other devices are excluded, then open the phone route. Start with Windows service recovery and add a watchdog only for failures the simpler setup misses. Turn off MeshCentral's default extra listeners before the first start (M7).

**D2 is decided (Rev 5).** On 16 December 2026 the owner accepted the Tailscale exception, because the open-source branch is weaker on revocation and transport fallback (Q1). The reasoning that led there follows. The original brief favoured avoiding proprietary software. Tailscale operates a proprietary coordination service and its standard Windows graphical client includes closed-source code. Headscale replaces the coordination service only. If the requirement covers all newly added components, evaluate WireGuard first. If the owner accepts the exception, test the Tailscale design below. The choice affects the phone instructions, certificates, access rules and recovery procedure. **Rev 4:** two more factors separate the options. Only the Tailscale option has a revocation point outside the PC (M8), and only it falls back to HTTPS when a network blocks UDP (S5). [Tailscale’s licensing breakdown][ts-open] · [WireGuard client repositories][wg-code]

**How to use this revision.** This review copy combines the project and phone guides. The older commands, configuration and phone policy rely on different network assumptions. Leave them archived. The implementation draft should include only the commands for the chosen design, with a verification and rollback step for each change.

[Decisions](#decisions) · [Phases](#phases) · [Tests](#acceptance-tests) · [Phone](#phone-guide) · [Emergency](#emergency-access-cut-off) · [Restore](#backup-and-restore) · [Evidence](#evidence-and-history)

## Scope and constraints

The owner wants to control the Windows desktop, use a terminal, transfer files and restart the PC from a phone on home Wi-Fi or mobile data. It must work after a normal reboot, before Windows sign-in, without an open terminal or an AI session. The target is no recurring fees. Security comes first, then reliability, ease of use, maintenance, cost and extensibility.

- Keep every administration interface off the public internet. No port forwarding to MeshCentral or RDP, public tunnel, Tailscale Funnel or router DMZ. No access for other VPN peers. Local console recovery must remain possible.
- Keep Defender, UAC, Windows application controls and the existing VPN’s protections intact. A security block requires investigation. Do not add blanket exceptions.
- The owner alone handles enrolment, credentials, TOTP codes and recovery material. Keep one MeshCentral administrator. AI assistants get no remote account, secrets or unattended access.
- Treat control of the server as potential control of the whole PC. A low-privilege Node service still directs a powerful Windows agent. A stolen unlocked phone may hold the VPN, password manager and second factor together.
- The server cannot repair the PC while Windows cannot boot. A firmware prompt, dead router, failed disk, lost power or a deliberate shutdown can require someone on site. Use **Restart** when away.

## Review findings

**must_fix** · M1–M7 and M9 are open. M8 is resolved by the D2 decision (Rev 5). The next reviewer can accept a design correction while its test remains pending. **Rev 4** and **Rev 6** text are proposals from independent reviewers. Their sources are listed under [Rev 4 source evidence](#rev-4-source-evidence) and [Rev 6 source evidence](#rev-6-source-evidence).

| ID | Rev 2 finding and consequence | Proposed change and proof |
| --- | --- | --- |
| M1 | Phase 3 starts Node in step 4 and creates the administrator in step 5. The install root and firewall are locked down in steps 8–9. If broad Node rules exist, the draft relies on application filtering before anyone has tested it. The first account receives admin rights. [First account][mc-start] | Lock both application and operations directories and restrict traffic before first start. Keep the service on loopback and the phone route off until enrolment, MFA and sign-up closure pass. **Rev 4:** 1.3.2 accepts `--createaccount`, `--pass` and `--adminaccount`, so the sole administrator can exist before the web listener first starts. Use a throwaway password, because it lands in shell history, and change it at the first local sign-in before enrolling TOTP. **Rev 6:** `--createaccount` exits immediately (`meshcentral.js:1144`) before `--adminaccount` (`:1184`) is evaluated, so run them as two separate offline commands while MeshCentral is stopped, with `domains[""].newAccounts: false` already set before first start. Prefer `--hashpass` (`:1132`) over `--pass` to avoid exposing even a throwaway password in Windows process command-line telemetry, or clear shell history and rotate at first local sign-in. **T01–T03** |
| M2 | The phone grant can coexist with an older allow-all rule. Those permissions add together. A failed connection from a device outside the VPN says nothing about a second authorised VPN member. [Grant evaluation][ts-grants] | Review the complete policy before joining the PC. Prove that only the phone can reach TCP 443. Test another device under the same owner, both address families and protected local apps. **Rev 4:** once M3's address check passes, add MeshCentral `userAllowedIP` with loopback and the phone's two tailnet addresses, so a wrongly widened policy still meets a refusal. **Rev 6 (disputes Rev 4 header trust):** Tailscale Serve clones inbound headers and overwrites only `X-Forwarded-*` and `Tailscale-*` (`serve.go:1054–1081`, `:1214–1237`); it does not strip `CF-Connecting-IP`. MeshCentral reads `CF-Connecting-IP` before `X-Forwarded-For` (`webserver.js:7409–7412`), so a peer reaching Serve under a widened policy can spoof `CF-Connecting-IP: 127.0.0.1` to bypass `userAllowedIP`. Resolve under Q4 and test in T05. **T04–T06** |
| M3 | D6 offers three TLS designs but the firewall, local agent and health check assume the same HTTPS listener on port 443. A proxy can make remote requests look local. An HTTP backend cannot accept a direct encrypted agent connection. [MeshCentral proxy guidance][mc-guide] | Specify one browser route, one agent route and the actual protocol of each probe. Require a separate, unproxied agent path and verify certificate renewal. **Rev 4:** 1.3.2 accepts agents on the web listener as well as on the agent-only port. Under `tlsOffload` the agent-only port defaults to plain HTTP, and installers target the public name unless `agentAliasDNS` is set. Use the [candidate settings](#candidate-settings), list loopback in `tlsOffload` (never `true`), and leave `certUrl` and `ignoreAgentHashCheck` unset. **Rev 6 (disputes Rev 4 Serve isolation and amends Candidate settings):** (1) Because Tailscale Serve does not strip `CF-Connecting-IP` while `webserver.js:7409–7412` prioritises it over `X-Forwarded-For`, a client reaching Serve can send `CF-Connecting-IP: 127.0.0.1` to bypass `agentAllowedIP: "127.0.0.1"` on `/agent.ashx` (`:8138–8143`) and satisfy `isLocalhostDomainSelect` (`:1002–1009`) — resolve under Q4 (loopback header-stripping proxy blocking `/agent.ashx`, or native `tailscale cert` TLS without `tlsOffload`). (2) Candidate settings omitted `cert` (without it, `CommonName` defaults to `un-configured` and `meshcentral.js:1989` forces `lanonly = true`, emitting `MeshServer=local` while `wanOnly: true` disables LAN discovery), `sessionSecure: true` (required at `webserver.js:7290`, `:7297` for `Secure` `xid` cookies under `tlsOffload`), and `autoBackup: false` (daily unencrypted `.zip` backups default on at `meshcentral.js:2293–2307`). (3) Resolve Connection Design step 1's contradiction between a verified local TLS identity and `tlsOffload`'s plain-HTTP loopback listener. **T02, T03, T05, T07, T08** |
| M4 | Phase 3 expects a generated installer to equal a raw executable under `node_modules`. Current MeshCentral releases use a manifest, downloaded binaries and a separate Windows signing step. A valid signed copy can differ. [Agent downloads][mc-agents] | Verify the original release asset against its pinned manifest, then establish how the locally served installer was produced. Stop on an unexplained difference or a security block. **Rev 4:** the npm package ships no Windows agent. Its manifest pins `MeshService64.exe` from the `Ylianst/MeshAgent` release `legacy-1.2.6`, which the server downloads from github.com on demand. Allow one supervised outbound fetch during Phase 3 staging, verify it against the manifest, then close outbound access (S4). **T01, T08** |
| M5 | The proposed watchdog reverses an intentional VPN disconnect. The emergency script drops the VPN before it launches the final stop, so it may cut off its own shell. A maintenance file cannot suppress every other recovery mechanism. | Make a deliberate stop take priority. Provide independent local containment, bound retries and test with an existing session, a new connection and a reboot. **Rev 4:** use each service's Disabled start type and the VPN's saved `WantRunning=false` as the only stop flags, because SCM and `tailscaled` already read them. Disable, then stop, then withdraw the route. **Rev 6:** re-enabling a `Disabled` service before a queued SCM restart delay expires can still let the timer fire, so maintenance re-enable must wait past the maximum SCM delay. At the PC, run `tailscale serve reset` before `tailscale down` (since Serve reset requires `tailscaled` running), and stop/disable the `Tailscale` service during host-compromise containment. **T09–T13** |
| M6 | Phase 10 backs up only `meshcentral-data` and starts a second copy of the real server on a different port on the live PC. A new port does not isolate identity, log paths or network access. [Backup scope][mc-guide] | Move the first encrypted snapshot ahead of phone exposure. Include `meshcentral-files` and test recovery in an isolated environment with no route to production. **Rev 4:** use Windows Sandbox with `<Networking>Disable</Networking>` and a read-only mapped folder (Pro, Enterprise or Education editions), or a VM with no network adapter. **Rev 5:** Windows Sandbox and Hyper-V are not available on this PC, so use a VM with no network adapter. **T14–T15** |
| M7 | **Rev 4.** By default 1.3.2 opens an HTTP redirector on 0.0.0.0:80, an Intel AMT server on 0.0.0.0:4433 and LAN discovery sockets, and moves to the next free port when one is taken. With a broad Node rule these reach the LAN, and drift on the web port would hand the phone's login to whatever owns that port. | Set `redirPort: 0`, `mpsPort: 0`, `wanOnly: true` and `exactPorts: true`. Extend T03 to UDP and to the owning process of both local ports. **T01, T03** |
| M8 | **Rev 4.** With WireGuard on the PC, only the PC can revoke the phone's key. Revoking from a different trusted device, as T12 requires, then needs a second remote route into the machine being protected. | Record one of these in D2: a separate always-on WireGuard endpoint (one-off hardware) with a second peer limited to its admin interface; a documented home-only revocation limit backed by remote wipe of the phone; or the Tailscale exception. **Rev 5:** resolved, because D2 selects Tailscale. Revocation now depends on reaching the Tailscale identity provider without the phone. **T12–T13** |
| M9 | **Rev 6.** Scope requires keeping the existing VPN's kill switch and protections intact, yet coexistence with Tailscale is deferred to late discovery and Phases 7/9. Third-party Windows VPN kill switches commonly block Tailscale's control plane, DERP HTTPS fallback, `100.64.0.0/10` or MagicDNS, especially before sign-in and after an Ethernet drop. [Other VPNs][other-vpn] | Promote a bare Tailscale-only coexistence check (pre-login and after a two-minute Ethernet drop with the existing VPN kill switch intact) into Phase 1 / Gate B before installing MeshCentral in Phase 3, and record a go/no-go fallback under D4 (Q6). **T18, T19** |

**should_fix**

- **S1 · Reduce moving parts.** WinSW 3.x is a prerelease line. Evaluate the stable 2.x release first. MeshCentral 1.3.2 added its own child restart control. Record which layer owns each retry. **Rev 4:** `v2.15.0` is the newest 2.x tag, and 3.x has only alpha tags. WinSW writes its `<onfailure>` entries into the service's SCM failure actions at install, so define them once in the wrapper XML and confirm them with `sc.exe qfailure`. **Rev 6:** confirmed in WinSW `v2.15.0` `WrapperService.cs:410–415` that non-zero child exit calls `Environment.Exit` without `SignalStopped()`, triggering SCM failure actions even though `Service.cs:212–228` never sets `FAILURE_ACTIONS_FLAG`. Under `exactPorts: true`, a port collision calls `process.exit()` with code 0 (`webserver.js:9691`), causing a silent orderly stop with no SCM failure event. Define `<resetfailure>` and a third `<onfailure action="none"/>` explicitly in WinSW XML. [WinSW releases][winsw] · [MeshCentral change][mc-restart]
- **S2 · Keep power changes optional.** `powercfg /a` reports available states. It cannot establish that Fast Startup is enabled. Windows Restart already performs a full boot. Leave hibernation and adapter settings alone unless a measured fault warrants a change. [Power states][power] · [Restart behaviour][fast]
- **S3 · Keep one source for each fact.** This revision gives each decision and test one ID, removes device-local document links and merges the phone checklist. Keep scripts and settings in private, versioned files. Refer to them by relative path and revision instead of copying them into prose.
- **S4 · Stop agent release polling (Rev 4).** By default 1.3.2 checks api.github.com every 24 hours and copies each new MeshAgent release into `meshcentral-data/agentbuilds`. After M4's verified fetch, set `agentDownloads` to `{ "checkIntervalHours": 0, "fetchReleases": false }` and confirm there are no outbound calls over two days. **T01, T08**
- **S5 · Compare transport fallback (Rev 4).** Plain WireGuard uses UDP only. Tailscale relays over HTTPS on TCP 443 when UDP is filtered. Run T17 on the phone's actual carrier and on one network that blocks UDP. [Connection types][ts-conn] · [NAT traversal][ts-nat] **Rev 5:** resolved by D2. Keep the UDP-blocked run in T17 to confirm the relay works. **T17**
- **S6 · Check the BitLocker protector (Rev 4).** With a TPM-and-PIN protector, a remote **Restart** stops at the pre-boot PIN prompt and T18 cannot pass. `Suspend-BitLocker -RebootCount 1` skips the prompt for one reboot, at the cost of one unprotected boot. The owner decides under D9. [Suspend-BitLocker][bl-suspend] **Rev 5:** closed. The owner reports no PIN prompt at boot. If Device encryption is on, confirm under D9 that its recovery key can be reached without the phone. **T18**
- **S7 · Enforce server-side session expiry and hardening defaults (Rev 6).** In 1.3.2, `domains[""].userSessionIdleTimeout` is client-side JavaScript only (`views/default.handlebars:2552–2572`, `:2681`) and does not expire a replayed `xid` cookie or a suspended mobile tab. `settings.sessionTime` defaults to 60 minutes (`webserver.js:3785`, `:7293`), `twoFactorCookieDurationDays` defaults to 30 days (`:3686–3687`), and public Google/Cloudflare STUN servers are populated unless `lanOnly: true` (`meshcentral.js:1779`, though WebRTC defaults off at `webserver.js:3569`). Set `sessionTime: 30`, `lockAgentDownload: true`, `selfUpdate: false`, `allowLoginToken: false`, `webrtc: false`, and the `domains[""]` policy block explicitly in Candidate settings. **T02**
- **S8 · Specify the T15 VM hypervisor and guest scope (Rev 6).** Rev 5 Q2 leaves T15 as a VM with no network adapter without naming the hypervisor or guest OS. Running a full Windows guest VM adds third-party hypervisor driver friction and guest OS licensing overhead, risking T15 stalling as `BLOCKED` at Phase 10. Decide under D10 (Q7) whether a minimal offline Linux VM suffices to test backup decryption, `meshcentral-data`, `meshcentral-files`, database and local auth (with Windows NTFS ACLs and WinSW XML verified separately on Windows), or whether a full offline Windows VM will be staged. **T15**

## Decisions

**D0 and D2 are complete. D1 and D3–D10 remain open.** Keep Gates A and B in order. Split Gate C so D10 is decided before the first keys are created and D8–D9 wait until Phase 9. Record the owner’s decision, date, chosen option and rollback under the original ID in the run log.

| Gate and ID | Decision for the owner | Recommendation and consequence |
| --- | --- | --- |
| A · D0 | Where should the project live? | **Approved.** Keep the full repository private. This repository contains only the redacted review copy. |
| A · D1 | How should the server start before login? | Use a native Windows service. Evaluate stable WinSW 2.15.0 with a pinned binary and reviewed XML. Compare with the bundled wrapper if compatibility fails. Install only one wrapper. [Release][stable] |
| A · D2 | Are proprietary VPN components acceptable? | **Approved (Rev 5, 16 December 2026).** Tailscale Personal with private Serve. The open-source branch is closed. Signing in to the identity provider used for Tailscale must work without the phone (T12, T13). Earlier analysis: preserve the original preference until the owner decides. For open-source additions, assess router WireGuard support and reachability. For an approved exception, try Tailscale Personal and private Serve. Review [pricing][ts-price] at implementation. **Rev 4:** weigh M8 and S5. Minimum fact: whether a UDP packet sent from mobile data reaches a test listener on the PC through one forwarded port. If it does not, the open-source branch needs a relay. |
| B · D3 | Which identities run the services? | Test `NT SERVICE\<actual-service-name>` for the server. Verify the account can start and write only where needed. Treat the Windows agent as privileged. Escalate any need for extra rights to the owner. |
| B · D4 | What traffic and firewall edits are necessary? | Prefer loopback-only application listeners. Record any broad Node rules by unique ID and scope. Disable or narrow only confirmed conflicts with a tested rollback. **Rev 6:** resolve existing VPN kill-switch coexistence under Q6 in Phase 1 / Gate B (M9). |
| B · D5 | Can the agent work without a person at the PC? | Allow unattended control only for this PC after a lock-screen test. Keep local visibility of sessions. Decide whether Terminal and Files need to be available continuously. |
| B · D6 | How should the phone verify the server? | Require trusted HTTPS with no warning. For Serve, choose an innocuous device name before consenting to public certificate transparency logging. That disclosure cannot be undone. **Rev 6:** decide Q4 (loopback header-stripping proxy behind Serve versus native `tailscale cert` TLS without `tlsOffload`). [HTTPS][ts-https] |
| B · D7 | Which device may connect, and how can access end? | Approve one phone, restrict it to TCP 443 and keep an independent revocation path. Check actual expiry after tagging. Only add Tailnet Lock with a rehearsed signing-key recovery plan. **Rev 6:** verify the non-phone IdP MFA path under Q5 before Phase 5. |
| C · D8 | Which power settings need changing? | Keep the PC awake on mains and test with the existing display timeout first. Change one setting at a time if display or network recovery fails. |
| C · D9 | Should the PC boot when mains power returns? | Optional. Check disk encryption, recovery-key access and the exact motherboard setting. **Rev 4:** record the BitLocker protector type first, because a pre-boot PIN also blocks a remote **Restart** (S6). Automatic boot after an outage may be unwanted. Record the old value. |
| C · D10 | What protects the first and subsequent backups? | Choose encrypted external storage before Phase 3. A 7-Zip AES-256 archive with encrypted filenames is a practical candidate. A VeraCrypt volume is an alternative. Keep the passphrase separately. **Rev 6:** specify the T15 VM hypervisor and guest OS under Q7 (S8). |

**Open questions (Rev 4, Rev 6).** Q1–Q3 were answered by the owner on 16 December 2026 (Rev 5). Q4–Q7 are open proposals from Rev 6.

| ID | Question | Depends on | Answer (Rev 5) / Status (Rev 6) |
| --- | --- | --- | --- |
| Q1 | Accept the proprietary coordination service, gaining a revocation point outside the PC and an HTTPS relay, or take the open-source branch with one of the M8 options? | D2, after the minimum fact | Tailscale is acceptable, because the open-source branch is weaker on M8 and S5. D2 is approved. |
| Q2 | Which Windows edition is installed? It decides whether Windows Sandbox is available for T15. | D10, M6 | Windows Sandbox and Hyper-V are not available on this PC. T15 uses a VM with no network adapter. |
| Q3 | Which BitLocker protector is in use? | D9, S6 | The owner reports no BitLocker PIN at boot. S6 is closed, and a remote **Restart** is not blocked. |
| Q4 | To close the `CF-Connecting-IP` Serve bypass (M2, M3), prefer **(a)** a minimal loopback proxy (e.g. Caddy/Nginx) between Tailscale Serve and MeshCentral that strips `CF-Connecting-IP`/`X-Real-IP` and blocks `/agent.ashx` + `/mqtt.ashx`, or **(b)** moving directly to native MeshCentral TLS (`tailscale cert` on the PC's tailnet IP) with no `tlsOffload`? | D6, M2, M3 | Open (Rev 6) |
| Q5 | Which identity provider backs Tailscale, and which non-phone MFA factor (hardware security key, offline backup codes or a second trusted device) will be verified before Phase 5? | D2, D7, T12–T13 | Open (Rev 6) |
| Q6 | If the existing Windows VPN's kill switch blocks Tailscale before sign-in (T18) or after an Ethernet drop (T19), what is the owner's fallback given weakening the kill switch is out of scope? | D4, M9, T18–T19 | Open (Rev 6) |
| Q7 | With Windows Sandbox and Hyper-V unavailable (Rev 5 Q2), should T15 run in a minimal offline Linux VM (verifying backup decryption, `meshcentral-data`/`meshcentral-files`, database and local auth, with Windows ACLs and WinSW verified separately) or a full offline Windows VM? | D10, M6, S8, T15 | Open (Rev 6) |

## Connection design

### If open-source additions are required

**Not selected (Rev 5).** D2 selects Tailscale. This section is kept for the record only.

First check whether the router can host a [WireGuard][wg-how] endpoint reachable from mobile data. If so, give the phone a unique peer identity. Route only the PC’s private address through the tunnel. Enforce TCP 443 at the router and PC. A tunnel route alone cannot restrict ports. Verify that Windows can distinguish this peer from ordinary LAN traffic. Reject a design that makes the entire LAN trusted.

If the router hosts the VPN, only the phone needs a VPN app. The PC still needs the restricted HTTPS listener, MeshCentral and its local agent. If Windows hosts the VPN, both devices need WireGuard and the phone needs a reachable VPN endpoint. In either case, document how to trust the private hostname, revoke the phone’s public key from a separate device and regain access locally. Never publish the router admin page for recovery.

An IPv4 address mismatch alone does not establish carrier-grade NAT. Check upstream routers, ISP information and IPv6 reachability. If there is no viable direct route, assess the cost and maintenance of a relay or self-hosted coordinator. Check phone client licensing, certificate trust and recovery separately. Headscale does not automatically provide the hosted service’s HTTPS or client features. Keep D2 open if no option meets all constraints. [WireGuard platforms][wg] · [Custom coordination server][ts-custom]

### If the owner accepts the Tailscale exception

**Selected (Rev 5).** The owner accepted this exception on 16 December 2026.

**Candidate to test.** Tailscale runs on **both** devices. The phone supplies the browser. Windows runs the VPN unattended, the private HTTPS proxy, MeshCentral and the local agent. No router change is planned.

```mermaid
flowchart TD
    Phone["Approved phone"] -->|"VPN and HTTPS on TCP 443"| Serve["Tailscale Serve on Windows"]
    Serve -->|"HTTP on loopback"| UI["MeshCentral web listener"]
    Agent["Local Mesh Agent"] -->|"WSS on loopback"| Local["Agent-only TLS listener"]
    UI --> Server["MeshCentral server"]
    Local --> Server
    Server --> Data["Protected database and keys"]
```

Loopback means traffic that stays on the PC. WSS is a WebSocket protected by TLS. The browser and the local agent need separate trust checks.

| Route | Candidate endpoint | Required proof |
| --- | --- | --- |
| Phone browser | `https://<pc-fqdn>/` on private Serve TCP 443 | Valid hostname and certificate, trusted chain, no public Funnel, no exit node. Verify the route persists after console exit, sign-out and reboot. |
| Serve to web UI | `http://127.0.0.1:4430` | Loopback only. Check external host, HTTPS scheme, secure cookies, redirects and WebSocket upgrades. Do not give forwarded identity headers admin rights. |
| Local agent to server | `wss://127.0.0.1:4431/agent.ashx` | Candidate agent-only TLS port. Verify server identity, certificate checks and reconnect on the selected build. No Serve mapping to this port. Prove the web path cannot enrol a remote agent. **Rev 4:** requires `agentPortTls: true` and `agentAliasDNS` set to `127.0.0.1`. The startup log must report an `HTTPS agent-only server`. |
| Local health check | HTTP on the UI loopback port, plus separate evidence of agent connectivity | Check the expected process and application response. An arbitrary redirect or open socket is insufficient. Phone tests must independently exercise the whole route. |

**Compatibility remains unproven.** The [current schema][mc-schema] describes `portBind`, `aliasPort`, `tlsOffload`, `sessionSecure`, `agentPort`, `agentPortBind` and `agentPortTls`. Check their interaction against the exact 1.3.2 package and selected agent before promoting this design. The private browser endpoint uses port 443. The two local ports above are proposed values, subject to a conflict check. **Rev 4:** a read of the 1.3.2 npm package shows how these settings interact. See [Candidate settings](#candidate-settings) and [Rev 4 source evidence](#rev-4-source-evidence). The combination has still not run on Windows.

1. **Set up locally first.** Keep the VPN web route disabled. Establish a trusted local browser path to the restricted listener for the first administrator, using a verified local TLS identity and the intended full hostname. Document how local access works if the VPN is down. Do not rely on the PC reaching its own Serve address. Recheck the account and secure cookies after switching to the proposed proxy mode. **Rev 6:** under `tlsOffload` on `127.0.0.1:4430`, MeshCentral serves plain HTTP rather than a local TLS identity (`webserver.js:7175–7177`), so either accept plain-HTTP loopback recovery under Serve or choose native `tailscale cert` TLS without `tlsOffload` (Q4).
2. **Validate proxy trust.** Limit proxy trust to the intended loopback source. Other local programs can connect there too. Verify what client address the server actually records, whether lockouts affect other users and whether HTTPS-only session cookies survive a mobile login. Never use a loopback source as authentication. Check any `certUrl` requirement against the certificate the agent actually sees. **Rev 4:** Serve overwrites `X-Forwarded-For` with the caller's tailnet address, and MeshCentral uses that value when `tlsOffload` lists loopback. `tlsOffload: true` would trust the header from any peer. The agent-only TLS port uses MeshCentral's own certificate, which the agent check accepts, so `certUrl` is not needed. **Rev 6 (disputes Rev 4 Serve trust):** `serve.go:1054–1081`, `:1214–1237` clones incoming headers without stripping `CF-Connecting-IP` or `X-Real-IP`, while `webserver.js:7409–7412` (and `:7541–7544`) checks `CF-Connecting-IP` before `X-Forwarded-For` on both listeners. Any peer reaching Serve can send `CF-Connecting-IP: 127.0.0.1` to spoof loopback, bypassing `userAllowedIP` and `agentAllowedIP` (resolve under Q4). On normal restarts `certoperations.js:941–944` loads both cert and key into `webdefault`, though regenerating `mps`/`codesign` certs while `webserver-cert-public.crt` exists under `tlsOffload` omits `webPrivateKey` (`:1167–1170`).
3. **Keep the routes separate.** Do not send a secure agent WebSocket to the plain HTTP backend. Do not infer that an agent-only port disables all agent endpoints on the web listener. Reject the candidate if the phone path also accepts agent enrolment, if TLS checks need weakening or if a browser warning is unavoidable. **Rev 4:** 1.3.2 does register `agent.ashx` on both listeners, so `agentAllowedIP` set to loopback has to refuse agent connections that arrive through Serve. Also reject the candidate if MeshCentral records loopback instead of the phone's tailnet address for a request sent through Serve. **Rev 6:** also reject the Serve candidate if `CF-Connecting-IP: 127.0.0.1` through Serve is logged as `127.0.0.1` or enters `/agent.ashx`, if the `xid` cookie lacks `Secure`, if startup logs report `LAN mode` or `HTTP agent-only server`, or if unencrypted `meshcentral-backups` `.zip` archives appear.
4. **If the candidate fails**, turn the route off. Revisit D6 with native MeshCentral TLS on a private VPN address, a verified local recovery path and explicit renewal monitoring. File-based `tailscale cert` delivery makes the operator responsible for renewal, installation and reload. Re-test startup with a late VPN address and the next certificate rotation. No automatic fallback to a wildcard listener.

References include [Serve][ts-serve], [Serve command behaviour][ts-serve-cli] and [MeshCentral proxy configuration][mc-guide]. They describe component capabilities. Compatibility of the combined design is an open review question.

### Candidate settings

**Rev 6 proposal, untested (subject to Q4).** Updates the Rev 4 proposal with required `cert`, `sessionSecure`, `autoBackup` and session/domain hardening settings. For review only; the private versioned configuration remains the source of truth (S3), and placeholders stay placeholders. If Q4 selects native `tailscale cert` TLS instead of Serve + loopback header-stripping proxy, remove `tlsOffload`, bind `portBind` to the PC's tailnet IP, and serve TLS directly on port 443 (`aliasPort` unneeded).

```json
{
  "settings": {
    "cert": "<pc-fqdn>",
    "port": 4430,
    "portBind": "127.0.0.1",
    "aliasPort": 443,
    "tlsOffload": "127.0.0.1",
    "sessionSecure": true,
    "sessionTime": 30,
    "autoBackup": false,
    "selfUpdate": false,
    "allowLoginToken": false,
    "lockAgentDownload": true,
    "webrtc": false,
    "redirPort": 0,
    "mpsPort": 0,
    "wanOnly": true,
    "exactPorts": true,
    "agentPort": 4431,
    "agentPortBind": "127.0.0.1",
    "agentPortTls": true,
    "agentAliasDNS": "127.0.0.1",
    "agentAllowedIP": "127.0.0.1",
    "userAllowedIP": "127.0.0.1,<phone-tailnet-ipv4>,<phone-tailnet-ipv6>",
    "restartOnServerError": false,
    "agentDownloads": { "checkIntervalHours": 0, "fetchReleases": false }
  },
  "domains": {
    "": {
      "newAccounts": false,
      "twoFactorCookieDurationDays": 0,
      "userSessionIdleTimeout": 30,
      "logoutOnIdleSessionTimeout": true,
      "passwordRequirements": {
        "min": 16,
        "force2factor": true,
        "loginTokens": false,
        "allowAccountReset": false
      }
    }
  }
}
```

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

**Package and agent checks.** Use official sources. Record the exact Node, npm, server, wrapper, VPN and agent builds and the approved hashes privately. MeshCentral 1.3.2 is the review target. Check release notes and security updates before using it. Review the [dependency lock][npm] and expected first-start downloads under a restricted identity. Avoid an elevated interactive Node process that can fetch and execute new dependencies. Verify the service runs with a read-only code tree after staging. **Rev 4:** first start needs github.com for the agent download (M4). Close that route afterwards and stop release polling (S4).

For the Windows agent, check the selected release, architecture, size and full SHA-384 against the pinned `agents/agent-defaults.json`. Check for override manifests or binaries. Verify the server’s download and signing records and the intended group, local endpoint and server identity. Compare SHA-256 only between copies of the **same** artefact. Treat a trust warning, unexplained signature or missing evidence as a reason to stop. A successfully started server may still lack the agent binary. [Agent release format][mc-release] · [Startup and signing][mc-agents]

**Account controls.** Require a unique password of at least 16 characters, TOTP at fresh sign-in and offline single-use recovery codes. Close registration after the first administrator. Disable login tokens, remembered second factors, unneeded invitations, unused remote protocols and self-service resets. Keep automatic self-updates and unencrypted automatic backups off. Review security releases regularly and before every deployment. Lock agent downloads to authenticated access. Test actual logout after 30 minutes of inactivity with a live session and a fresh request. A cookie refresh interval alone cannot establish logout. Test failed-login controls last in an isolated setting while local recovery remains available.

## Recovery and deliberate stops

**Design rule.** A deliberate stop wins over availability. A service crash, a connection failure and a human disconnect need different responses.

| Condition | Who acts | Required behaviour |
| --- | --- | --- |
| Emergency isolation | the owner or a pre-authorised local operator | Remove the private route, disable automatic recovery for the project, stop and disable the server and agent. Remain off across reboot until locally reauthorised. |
| Maintenance or disabled service | Local operator | Stop recovery before planned work. Drain any queued restart. A marker alone cannot disable Windows service recovery. Restore only previously enabled components after local verification. |
| Intentional VPN disconnect, expired key, approval required or revocation | the owner | Record the state. Never reconnect, approve a node, change security settings or reauthenticate automatically. If intent is unclear, leave the route off. |
| Unexpected process exit | Service Control Manager (SCM) | Proposed actions are restart after 10 seconds, restart after 30 seconds, then take no action. Verify the actual stored actions and reset interval. A repeat of the last restart action can otherwise continue indefinitely. |
| Server hang with process still present | Optional watchdog | Confirm failure twice, separate from startup and maintenance. Recover only the affected local component. Stop after the approved retry budget. |
| Internet or VPN provider outage | VPN client | Let normal reconnection work when connectivity returns. A healthy local server and agent should stay up. No restart loop. |

**Start with one crash supervisor.** For the proposed Windows service, test `RestartOnServerError=false` against the pinned build so an unexpected MeshCentral child failure reaches the service manager. Verify wrapper exit propagation and any built-in retries. [Check SCM’s stored actions][query] with `sc.exe qfailure` and `sc.exe qfailureflag` for the actual service name. Inspect vendor defaults before touching the agent or VPN service. Test a child exit separately from a wrapper exit. **Rev 4:** in 1.3.2, `restartOnServerError: false` makes the parent exit with code 1 instead of relaunching the child after five seconds. **Rev 6:** in WinSW `v2.15.0` (`WrapperService.cs:410–415`), a non-zero child exit calls `Environment.Exit(proc.ExitCode)` without `SignalStopped()`, so SCM still runs `<onfailure>` (10s, 30s, none) even without `FAILURE_ACTIONS_FLAG`. However, an `exactPorts: true` port collision exits with code `0` (`webserver.js:9691`), producing an orderly stop with no SCM retry; and re-enabling a `Disabled` service before a queued SCM restart delay expires can allow the pending timer to fire, so maintenance reactivation must wait past the max SCM delay. Across layers: expected config reloads stay inside MeshCentral's parent (`xrestart == 1`), server crashes escalate via WinSW to Windows SCM, agent crashes are owned by Windows SCM, and Tailscale reconnects automatically only while `WantRunning=true`. [Built-in restart policy][mc-restart] · [SCM action sequence][scm]

**Add a watchdog only for a demonstrated gap.** It should be able to alert without taking action. If approved for recovery, use a protected location, the least rights needed, an absolute executable path, one instance and bounded execution. Recheck the stop state under a lock immediately before every action, including after a delay. Never restart a deliberately stopped component. Treat missing, unreadable or inconsistent control state as a reason to withhold recovery. **Rev 4:** never start a service whose start type is Disabled, and never run `tailscale up` (M5).

- Match the exact service, executable and responsible process. In PowerShell, `$pid` is the current shell’s constant [`$PID`][ps-pid]. Use `$agentPid` and check which process owns the socket. A connected socket alone does not establish an authenticated agent session.
- Check the selected UI protocol, expected application response and agent status separately. A loss of server connectivity can explain a disconnected agent. Recover the server first and reassess the agent. Do not kill all Node processes.
- With a five-minute poll, 45-second confirmation and 60-second recovery wait, a fault just after a poll can take **6 minutes 45 seconds** before the final check, plus probe and scheduling time. Use a provisional eight-minute target for a single hang and a separate two-minute crash target. Record actual end-to-end time. A scheduler timeout is not a recovery guarantee.
- If automated hang recovery is approved, allow at most three attempts per component per rolling hour. Persist counters atomically, suppress overlapping retries, retain an error event and require local review before clearing the stop. Keep logs restricted, bounded and free of credentials. Test the limit with a simulated failing check.

## Phases

This is a proposed order. **Phase 1 is incomplete. Phase 2 is under review. Rev 2 recorded no work on Phases 3–10.** A review recommendation grants no permission to execute. Before any system change, give the owner the exact proposed command or UI action, its effect, irreversible consequences, verification and rollback. The owner runs elevated changes unless explicitly delegated.

| Phase | Entry and work | Exit evidence |
| --- | --- | --- |
| 1 · Discovery | Check the four outstanding items under [discovery](#evidence-and-history). Confirm phone OS, current VPN use and independent recovery access. Record the BitLocker protector type (S6). **Rev 6:** verify Tailscale coexistence with the existing VPN kill switch pre-login and after an Ethernet drop (M9, Q6), and confirm a non-phone MFA path to the Tailscale identity provider (Q5) before Phase 5. | Record findings or a reason a check is inapplicable to the chosen path. |
| 2 · Design | Resolve Gate A. Choose one design and document the endpoint map, exact component versions, local bootstrap, rollback and outstanding evidence. | D0–D2 recorded. Preserve the earlier plan privately. |
| 3 · Isolated setup | Require D3–D7 and D10. Capture prior rules, permissions, settings and service state. Restrict roots and establish network denial before first start, apart from one supervised fetch of the pinned agent (M4). Enrol locally, verify the agent and take the first backup. | T01, T02, T04 initial denial, T08 and T14. No phone route yet. |
| 4 · Local verification | Test the restricted PC with a second device. Prove local recovery and basic functionality. Test emergency isolation locally before allowing remote access. | T03, local parts of T05, T06, T11 and T16. Record the working rollback point. |
| 5 · Controlled Wi-Fi trial | Enrol the phone with access initially denied. Test the policy before opening the private route. Repeat the denial checks with the route active. Have someone at the PC. | T04–T06 with the route enabled, T07 initial trust, T16 and finally T12. Reauthorise locally before the next trial. Withdraw the route on failure. |
| 6 · Service recovery | Measure SCM behaviour. Decide whether a watchdog adds value. Rehearse maintenance and the stop procedure with all selected recovery mechanisms active. | T09–T11 and T13. Recheck T12 after recovery changes. |
| 7 · Mobile trial | Turn phone Wi-Fi off. Test a fresh session over mobile data and a restart before Windows sign-in. | T16–T18 on mobile data. |
| 8 · Security review | Review the effective policy, identities, active sessions, negative tests and certificate lifecycle. Verify recovery without the phone. | T02–T08 and T11–T13 reviewed against the final configuration. Resolve any unexplained access. |
| 9 · Resilience | Test network and display interruption at the PC. Apply only the power changes the owner approved under D8–D9. Repeat affected checks. | T16 and T18–T20. Record unsupported scenarios explicitly. |
| 10 · Restore and handover | Refresh the encrypted copy, prove isolated recovery and reconcile decisions, versions, rollback and phone steps. | T14–T15. No unresolved security failures. The owner accepts the evidence and documented limits before routine use. |

## Acceptance tests

**All tests are pending.** The network tests describe the Tailscale design that D2 selected in Rev 5. Record results only in [the run log](#run-log). Use `PASS`, `FAIL`, `BLOCKED` or `N/A` with a reason. A missing test device or unavailable isolation environment means `BLOCKED`. Reserve `N/A` for an unselected feature. Always record which design and version the result covers.

| ID | Exercise | Passing observation |
| --- | --- | --- |
| T01 | Check release provenance, service identities, effective file permissions and pre-start network rules. | No standard user can alter privileged code, policy or state, or read secrets. No listener is started before restrictions apply. |
| T02 | Enrol the first admin locally. Try a fresh sign-in without TOTP, unauthorised registration and a 30-minute idle session. | One admin. No fresh access without MFA. No second registration, remembered factor or active idle control session. **Rev 6:** verify both an idle open WebSocket (`userSessionIdleTimeout`) and a fresh HTTP request replaying the saved `xid` cookie after 30 minutes (`sessionTime: 30`, S7). |
| T03 | Check actual listening addresses and process owners, then try the real LAN IPv4 and IPv6 addresses from a second device. | No LAN access, wildcard MeshCentral bind, unplanned listener, port drift or public route. Check ports 80, 443 and 4433 plus both local backend ports. **Rev 4:** include UDP sockets, and confirm the expected service owns both local ports (M7). **Rev 6:** confirm startup logs report `WAN mode` (not `LAN mode`) and note that `exactPorts: true` exits with code 0 on port conflict (M3, S1). |
| T04 | Run policy assertions before and after the phone grant. Repeat from another approved peer under the same owner. | Initially neither peer connects. Afterwards only the phone reaches TCP 443. An out-of-VPN failure alone is insufficient. |
| T05 | Verify desktop, terminal and file WebSockets through the web route. Check the agent path, forwarded client identity and registration restrictions. | The approved agent works locally. A phone or other remote peer cannot enrol an agent or reach either backend directly. **Rev 4:** a test agent connection through Serve to `/agent.ashx` is refused, and MeshCentral records the phone's tailnet address, not loopback (M3). **Rev 6:** send a negative test request and WebSocket upgrade carrying `CF-Connecting-IP: 127.0.0.1` to `/` and `/agent.ashx` through Serve; reject the candidate if MeshCentral records `127.0.0.1` or allows the connection into the agent handshake (M2, M3, Q4). |
| T06 | Verify unrelated local applications still work. Confirm from the phone that their service ports are inaccessible. | Intended local use still works. The phone has no direct network access to those services. |
| T07 | Inspect the real certificate, hostname, secure session cookie, redirects and expiry. Rehearse renewal or rotation in isolation. | Browser login is warning-free. After rotation, the agent stays authenticated and a fresh phone session works. **Rev 6:** verify the `xid` cookie carries `Secure` over Serve (`sessionSecure: true`, M3). |
| T08 | Trace the agent from pinned raw release to installer. Disconnect the home network while observing locally. | Identity and signing provenance are accounted for. Local agent remains connected without VPN DNS or internet. **Rev 4:** the startup log reports an `HTTPS agent-only server` (M3). |
| T09 | In a supervised test, simulate an unexpected server child exit, wrapper exit and agent exit separately. | One recovery path per fault. Phone control returns within the proposed two minutes. Other Node applications remain unaffected. |
| T10 | Simulate a process that exists but fails its application check. Start the clock just after a poll. | Measured detection and recovery meet the agreed target. If monitoring only alerts, record the unresolved availability gap. |
| T11 | Request maintenance while a retry is pending, then test an intentionally stopped VPN and a disabled service. | No unwanted restart or reconnection after two polling intervals or a reboot. Only explicit local reactivation restores service. **Rev 4:** a restart already queued by SCM failure actions does not run once the service is Disabled (M5). **Rev 6:** verify maintenance re-enable waits past the maximum SCM restart delay so a queued retry cannot fire after re-enabling (M5). |
| T12 | With a session open, revoke the test phone from a different trusted device. Separately exercise local emergency isolation with a pending retry. | Live control ends and a fresh login fails. Measure each separately against the one-minute target. Verify denial after reboot. Keep access off until the owner reauthorises it. |
| T13 | Simulate repeated failures without corrupting production. Rehearse loss of the only phone. | Recovery reaches its cap and alerts if enabled. The owner can revoke access and recover MFA from a separate trusted device. |
| T14 | Stop writes, create the encrypted snapshot and reopen the archive using separately stored recovery material. | Integrity passes. Identity, configuration, database and stored files are present. No plaintext copy remains in a shared location. **Rev 6:** confirm `autoBackup: false` prevents any unencrypted `.zip` archive from appearing in `meshcentral-backups` after 24 hours (M3). |
| T15 | Restore in isolation, then compare identities, account counts, device records and one harmless stored file. | Local authentication works. No contact with production, change to live files or persistent duplicate server remains. **Rev 4:** run it in Windows Sandbox with networking disabled or in a VM with no network adapter (M6). **Rev 5:** VM only, because Sandbox is not available on this PC. **Rev 6:** record the approved hypervisor and guest OS scope from Q7 (S8). |
| T16 | Test each display, input, lock screen, terminal identity and a harmless file round-trip. Repeat after display sleep. | Both displays work individually. Actual terminal rights are recorded. The returned file hash matches. No UAC protections changed. |
| T17 | With Wi-Fi off, connect, disable the phone VPN, then reconnect after 30 seconds in aeroplane mode. | Fresh access fails with VPN off. It works again over mobile data. Record time to recovery, aiming for one minute after connectivity returns. **Rev 4:** repeat on one network that blocks UDP (S5). |
| T18 | Sign out, then restart Windows. Leave the PC at the sign-in screen with normal VPN settings. | From mobile data, the phone can open a fresh authenticated session and control the lock screen before anyone signs in locally. **Rev 4:** with a TPM-and-PIN protector, apply the D9 choice first (S6). **Rev 5:** no PIN prompt at boot, so this does not apply. |
| T19 | Disconnect Ethernet for two minutes and restore it while the PC remains powered. | The local agent stays connected. The VPN and a new phone session recover without weakening the kill switch or changing firewall policy. |
| T20 | Only with D9 approval, confirm off-PC disk recovery material, stop any local databases cleanly, verify they have stopped and shut down Windows fully before switching mains off and back on. | If selected, the PC powers up and passes T18. This simulates AC restoration after shutdown. Never cut power to running Windows. |

## Phone guide

**Draft for the Tailscale option, selected under D2 (Rev 5).** Use only in the agreed tests until handover. Do not install both VPNs for this project.

### One-time setup

1. At the PC, enrol MeshCentral TOTP with the phone’s authenticator. Store recovery codes off the phone and the PC. Keep a second way to access the VPN identity provider. Test that route before leaving home.
2. Install Tailscale from the official store for [iPhone][ios] or [Android][android]. Open the app, accept the VPN profile and sign in to the intended private network. From a trusted device, approve this specific phone. Leave the exit node off. Check for [conflicts with other VPN apps][other-vpn].
3. Verify the PC is running [unattended][ts-unattended]. Confirm the device name, approval, access tests and expiry. With the phone on Wi-Fi, connect the VPN, open the private HTTPS address from the password manager and stop if the browser warns about the certificate.
4. Sign in with password and TOTP. Add a home-screen shortcut from Safari’s Share menu or Chrome’s menu. Repeat the fresh login on mobile data with Wi-Fi off. Test the VPN-off denial before relying on the shortcut.

### Everyday use

1. Connect the phone VPN and open the saved HTTPS shortcut.
2. Sign in, choose the PC and open **Desktop**, **Terminal** or **Files** as authorised. Use landscape and one monitor at a time. Reduce image quality on a slow connection.
3. Use the viewer’s **Send Ctrl+Alt+Del** control if required at the lock screen. Check the terminal identity before making changes. The session may have system privileges.
4. Lock Windows when finished, disconnect the viewer and sign out of MeshCentral. Disconnect the phone VPN if using it manually.

If the page fails, check VPN status, key expiry, the saved name and the PC’s power state. If login works but the screen is black, switch displays and check the local agent. If problems appear only with another VPN, pause the trial and review the conflict. Do not relax TLS, cookie settings or the kill switch as a quick fix.

## Emergency access cut-off

**Keep a tested copy of this section off the phone and the PC.** If the host itself may be compromised, use a different trusted device. Do not depend on a command continuing inside the session being disconnected. If you are at the PC during an incident, isolate it first.

1. **From elsewhere.** For Tailscale, remove the lost phone from [Machines][machines] and withdraw its permission. If the PC or server is suspect, remove the PC as well. For WireGuard, revoke the phone’s peer key at the VPN endpoint using the separately tested recovery path. Revoke active identity-provider sessions and secure that account. Device removal normally disconnects the device, but policy changes depend on coordination being available. Check whether a live session and a fresh connection both fail. [Device removal][ts-remove] · [Control service outages][ts-outage]
2. **At the PC.** For immediate containment, disconnect Ethernet and any active Wi-Fi. Leave the PC powered. Disable project recovery, withdraw the private route, stop and disable both MeshCentral services, and verify there are no remaining project listeners or pending restarts. Preserve logs. If nobody is there and remote revocation cannot be confirmed, treat access as potentially live. **Rev 6:** execute local route withdrawal in the order: disable and stop MeshCentral + Mesh Agent → `tailscale serve reset` → `tailscale down` (since Serve reset requires `tailscaled` running), and also disable/stop the `Tailscale` service during host-compromise containment (M5).
3. **Before restoring access.** From a trusted environment, inspect devices, grants, logins and file activity. Revoke sessions and tokens, rotate affected credentials and replace exposed TOTP and recovery codes. A service restart alone does not prove old sessions are invalid. If privileged access may have been abused, keep the PC isolated pending a trusted rebuild or investigation.
4. **For a replacement phone.** Remove the old device and address entries first. Enrol the replacement as a new device, update both address families and repeat T04–T07, T12 and T17. Only the owner reauthorises access.

## Backup and restore

**Proposed schedule.** Create the first encrypted backup after local enrolment, before remote access. Refresh it after identity, configuration or version changes, before upgrades and at least monthly while in use. Keep two recoverable generations on separate media, one disconnected. Practise a restore at handover and after material changes. The owner can adjust this schedule under D10.

- Enter local maintenance, stop writes and verify a clean server stop. Capture `meshcentral-data`, `meshcentral-files`, any external database if later introduced, version and dependency records, the wrapper definition and the sanitised project source. Record explicitly if a folder is empty. Keep archives and live secrets outside the source repository. [MeshCentral backup guidance][mc-guide]
- Encrypt directly to protected storage using the D10 choice. Verify the archive and check that an unauthorised reader cannot list filenames. Keep the passphrase off the archive device. [7-Zip format][zip] · [VeraCrypt volumes][vc]
- Test in a disposable machine or VM with networking disconnected, no shared writable production paths, no VPN enrolment, no live agent and no outbound notifications. Stage trusted packages first. Check absolute paths, scheduled jobs, update settings and logging destinations before startup. Use a restricted encrypted workspace and destroy the disposable copy after T15. If unavailable, mark full restore **BLOCKED**. Checking an archive proves readability only.
- For a real rebuild, isolate first, restore approved components and permissions, verify server identity and accounts, then reconnect the agent and enrol the VPN separately. Do not restore old access grants or revoked credentials blindly. Repeat local and phone tests before enabling recovery.

**Rollback and removal.** If a trial fails, close the new route first. Restore the last known-good combination of software, configuration and compatible data while isolated. Remove only project-owned tasks, services, rules and settings by recorded identity. Restore each changed value from its saved prior state, subject to the owner’s review of any previously unsafe rule. Never delete a shared policy tree, remove an unrelated VPN installation or erase the last good backup. Recheck T03 and T06.

## Evidence and history

**Outstanding discovery.** Check disk encryption and independent recovery-key access, router control and upstream connectivity, the behaviour of other VPN clients before login, and current off-PC backup coverage. Keep any public addresses and key locations private. Record only the outcome. Router reachability mattered mainly to the WireGuard branch, which D2 closed (Rev 5). [BitLocker recovery][bitlocker]

### Run log

Append results without overwriting earlier entries. For future runs record UK time, phase, decision or test ID, exact build or commit, operator, expected and observed result, elapsed time, redacted evidence reference, outcome and rollback if needed.

Operational records remain private. The acceptance tests in this review copy remain pending.

### Evidence limits

The [1.3.2 release][mc-version] identifies the reviewed target. Current documentation and the [development schema][mc-schema] can differ from the npm artefact. This round did not independently inspect every line of the tagged source or validate the combined configuration on Windows. The previous blanket claim that all settings had been verified is withdrawn. The next implementation draft should cite the exact package integrity, matching source revision and observed settings.

### Rev 4 source evidence

Rev 4 read these published sources without running them: `meshcentral@1.3.2` from npm (published 25 November 2026, still the latest release at review), WinSW tag `v2.15.0` and Tailscale `main` at commit `60bedf4` (15 December 2026). Check the installed Tailscale build again at implementation.

| Finding | Source checked | Observation |
| --- | --- | --- |
| M1 | `meshcentral.js:168–169` | `--createaccount`, `--pass` and `--adminaccount` are accepted options. |
| M2, M3 | `webserver.js:966–967`, `:977–979`, `:7402–7412` | User and agent address checks use the forwarded address when the peer is listed in `tlsOffload`. `tlsOffload: true` trusts any peer (`:7404`). |
| M3 | `webserver.js:8138`, `:8169` | `agent.ashx` is registered on the web listener and on the agent-only port. |
| M3 | `webserver.js:7232–7243`, `:6892`, `:6899–6901`, `:9745–9752`; `meshagent.js:487` | Under `tlsOffload` the agent port is plain HTTP unless `agentPortTls: true`. Installers always use `wss://` and take their host from `agentAliasDNS` when set. MeshCentral's default certificate passes the agent hash check. The startup log names an HTTP or HTTPS agent-only server. |
| M3 | Tailscale `ipn/ipnlocal/serve.go:1225` | Serve sets `X-Forwarded-For` to the caller's tailnet address with `Header.Set`. |
| M4, S4 | `agents/agent-defaults.json`; `agentbuilds.js:228–230`, `:312`, `:346`, `:390`, `:395`, `:441`, `:529` | Pinned Windows agents come from GitHub releases. Scheduled release checks and release copies are on by default. |
| M5, S1 | `meshcentral.js:694–709`; WinSW `src/WinSW/Program.cs:294–297`; Tailscale `cmd/tailscale/cli/down.go:59–61` | The parent relaunches a failed child unless `restartOnServerError` is false. WinSW writes SCM failure actions at install. `tailscale down` saves `WantRunning=false`. |
| M7 | `meshcentral.js:1772`, `:1876`, `:2094–2100`; `redirserver.js:163`; `mpsserver.js:42`, `:58`; `meshscanner.js:90–131`; `webserver.js:9688–9693` | The redirector, MPS server and discovery sockets bind all interfaces by default. Ports drift to the next free one unless `exactPorts` is set. |

### Rev 6 source evidence

Rev 6 independently verified the published `meshcentral@1.3.2` npm tarball (`sha512-m6QYZ0jsdIo1Ex4La2a4dvFIlDGYBal/LBNJ6Avt1Bs75ueMOTJ0ADLpYFwwthNf/pE+tB6aNBxtd4ddMew4TA==`), `tailscale/tailscale` `main` (`ipn/ipnlocal/serve.go`) and `winsw/winsw` tag `v2.15.0` without running them on Windows.

| Finding | Source checked | Observation |
| --- | --- | --- |
| M1 | `meshcentral.js:1121–1145`, `:1184–1196` | `--createaccount` exits immediately at `:1144` before `--adminaccount` (`:1184`) runs; `--hashpass` is accepted at `:1132`. |
| M2, M3 | Tailscale `ipn/ipnlocal/serve.go:1054–1081`, `:1214–1237`; `webserver.js:7404–7414`, `:7537–7546`, `:8138–8143`, `:1002–1009` | Serve clones inbound headers and overwrites only `X-Forwarded-*` and `Tailscale-*`; MeshCentral reads `CF-Connecting-IP` ahead of `X-Forwarded-For` on both listeners, allowing `CF-Connecting-IP: 127.0.0.1` to spoof loopback into `userAllowedIP`, `agentAllowedIP` and `isLocalhostDomainSelect`. |
| M3 | `certoperations.js:1005`, `:1235`; `meshcentral.js:1989`, `:1993`, `:2094`; `webserver.js:6901–6902`; `certoperations.js:941–944`, `:1167–1170` | Omitting `settings.cert` leaves `CommonName = 'un-configured'`, forcing `lanonly = true` (`MeshServer=local`) while `wanOnly: true` disables LAN discovery. Normal restarts load `webdefault`, though regenerating `mps`/`codesign` certs under `tlsOffload` omits `webPrivateKey`. |
| M3 | `webserver.js:7290`, `:7297`; `meshcentral.js:2293–2307` | Under `tlsOffload`, `xid` cookies omit `Secure` unless `sessionSecure: true`; `autoBackup` defaults to 24-hour unencrypted `.zip` archives unless `autoBackup: false`. |
| M5, S1 | WinSW `v2.15.0` `src/WinSW/WrapperService.cs:410–415`, `src/WinSW.Core/Native/Service.cs:212–228`; `meshcentral.js:624–625`, `:694–710`, `:718–722`; `webserver.js:9691` | WinSW skips `SignalStopped()` and exits non-zero on child crash (triggering SCM without `FAILURE_ACTIONS_FLAG`); `exactPorts` port collision calls `process.exit()` with code 0. |
| S7 | `views/default.handlebars:2552–2572`, `:2681`; `webserver.js:3569`, `:3686–3687`, `:3785`, `:7293`, `:1939`; `meshcentral.js:1779`; `meshuser.js:5404`, `:5443`, `:7191` | `userSessionIdleTimeout` is client-side JS; `sessionTime` defaults to 60 min; `twoFactorCookieDurationDays` defaults to 30 days; public STUN servers populate unless `lanOnly: true` (`webrtc` defaults false); `loginTokens` and `allowAccountReset` enforce token/reset controls. |

## Next review

**Review the design only.** Read this revision directly. Give one verdict of `APPROVE`, `REVISE` or `BLOCK` and identify its scope. Keep the decision IDs and test IDs stable. Do not infer the owner’s approval from agreement between reviewers. Rev 4 and Rev 6 proposals come from independent reviewers reading source, not running it. Challenge them, especially Rev 6's `CF-Connecting-IP` Serve analysis and Candidate settings changes. Rev 5 records owner decisions. The decisions are not open to review, but their consequences are.

1. Can Q4 be resolved cleanly either by inserting a minimal loopback header-stripping proxy between Tailscale Serve and MeshCentral, or by dropping `tlsOffload` for native `tailscale cert` TLS on the PC's tailnet address? Independently check Rev 6's claims on `CF-Connecting-IP`, `cert`, `sessionSecure` and `autoBackup`.
2. Can M9's bare Tailscale-only coexistence check with the existing Windows VPN's kill switch and Q5's non-phone IdP MFA path be verified early in Phase 1 / Gate B without weakening existing protections?
3. Does the Rev 6 layer-by-layer restart map hold across crashes, `exactPorts` exit-0 port collisions, pending SCM delays, and local cut-off ordering (`disable/stop MeshCentral + Mesh Agent -> tailscale serve reset -> tailscale down`)?
4. Is S7's combination of `sessionTime: 30` + `userSessionIdleTimeout: 30` sufficient against replayed cookies and backgrounded mobile tabs, and which T15 option in Q7 (minimal offline Linux VM vs full offline Windows VM) best avoids `BLOCKED` status at Phase 10?

Return only material changes. For each `must_fix` or `should_fix`, use the format below. For `open_questions`, identify the owner and dependent decision. Preserve dissent with its evidence. If there is no new finding, say so. Leave unrun tests pending.

| ID | Agree, amend or dispute | Evidence and consequence | Smallest correction | Test ID |
| --- | --- | --- | --- | --- |
| Existing ID or new unique ID | Position | Source, version or observation | Proposed edit | Existing or new test |

[ts-open]: https://tailscale.com/opensource
[wg-code]: https://www.wireguard.com/repositories/
[mc-start]: https://docs.meshcentral.com/install/quickstart/
[ts-grants]: https://tailscale.com/docs/features/access-control/grants/grants-explained
[mc-guide]: https://docs.meshcentral.com/meshcentral/
[mc-agents]: https://docs.meshcentral.com/meshcentral/agent-downloads/
[winsw]: https://github.com/winsw/winsw/releases
[stable]: https://github.com/winsw/winsw/releases/tag/v2.15.0
[mc-restart]: https://github.com/Ylianst/MeshCentral/pull/8124
[power]: https://learn.microsoft.com/en-us/windows-hardware/design/device-experiences/powercfg-command-line-options
[fast]: https://learn.microsoft.com/en-us/troubleshoot/windows-client/deployment/fast-startup-causes-system-hibernation-shutdown-fail
[ts-price]: https://tailscale.com/pricing
[ts-https]: https://tailscale.com/docs/how-to/set-up-https-certificates
[wg]: https://www.wireguard.com/install/
[wg-how]: https://www.wireguard.com/
[ts-custom]: https://tailscale.com/docs/how-to/set-up-custom-coordination-server
[mc-schema]: https://raw.githubusercontent.com/Ylianst/MeshCentral/master/meshcentral-config-schema.json
[ts-serve]: https://tailscale.com/docs/features/tailscale-serve
[ts-serve-cli]: https://tailscale.com/docs/reference/tailscale-cli/serve
[ts-tests]: https://tailscale.com/docs/reference/syntax/policy-file
[ts-approval]: https://tailscale.com/docs/features/access-control/device-management/device-approval
[ts-tags]: https://tailscale.com/docs/features/tags
[fw]: https://learn.microsoft.com/windows/security/operating-system-security/network-security/windows-firewall/rules
[mc-release]: https://docs.meshcentral.com/meshcentral/agent-releases/
[scm]: https://learn.microsoft.com/en-us/windows/win32/api/winsvc/ns-winsvc-service_failure_actionsa
[query]: https://learn.microsoft.com/en-us/windows/win32/services/configuring-a-service-using-sc
[ios]: https://tailscale.com/docs/install/ios
[android]: https://tailscale.com/docs/install/android
[other-vpn]: https://tailscale.com/docs/reference/faq/other-vpns
[ts-unattended]: https://tailscale.com/docs/how-to/run-unattended
[machines]: https://console.tailscale.com/admin/machines
[ts-remove]: https://tailscale.com/docs/features/access-control/device-management/how-to/remove
[ts-outage]: https://tailscale.com/docs/reference/coordination-server-down
[zip]: https://www.7-zip.org/7z.html
[vc]: https://veracrypt.io/en/Creating%20New%20Volumes.html
[bitlocker]: https://learn.microsoft.com/en-gb/windows/security/operating-system-security/data-protection/bitlocker/recovery-overview
[mc-version]: https://github.com/Ylianst/MeshCentral/releases/tag/1.3.2
[ps-pid]: https://learn.microsoft.com/en-us/PowerShell/module/microsoft.PowerShell.core/about/about_automatic_variables?view=powershell-5.1
[npm]: https://docs.npmjs.com/cli/v11/commands/npm-ci/
[ts-conn]: https://tailscale.com/docs/reference/connection-types
[ts-nat]: https://tailscale.com/blog/nat-traversal-improvements-pt-1
[bl-suspend]: https://learn.microsoft.com/en-us/powershell/module/bitlocker/suspend-bitlocker
