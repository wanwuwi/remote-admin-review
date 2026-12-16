# Final design review · Revision 7

**REVISE before design freeze.** Keep MeshCentral on the PC and the owner's choice of Tailscale with private Serve. Close the findings below with the owner. Resolve open controls and freeze the design before drafting the runbook. Review that runbook before the lab rehearsal. No installation or system change is authorised here.

[Decision checklist](IMPLEMENTATION.md#1-decide-every-finding) · [Connection design](README.md#connection-design) · [T01–T20](README.md#acceptance-tests) · [Original Rev 6 questions][base]

**Basis · 16 December 2026.** Static review of [Rev 6 at 289922a][base], the published [MeshCentral 1.3.2 package][npm], Tailscale v1.106.7 and WinSW v2.15.0. The downloaded package's SHA-512 matched the registry and [Rev 6 record][integrity]. I compared the cited MeshCentral source files with npm's `gitHead` (`7d16cba`), allowing for line endings. I did not run these components, probe a network or verify an installed build. All acceptance tests are pending.

## Changes that affect the design

The first three answers cover the disputed route, the 30-minute requirement and the offline install. Each affects what the runbook must be able to prove. The [decision register](IMPLEMENTATION.md#1-decide-every-finding) also covers the findings that need no further technical change.

### 1. Keep private Serve, with a restricted web gateway

**Q4 · Recommend option A under D6.** Use one loopback gateway behind Serve. Send the phone only to the browser surface. Keep the direct, encrypted local agent connection outside that route. The gateway must fail closed if it cannot establish the intended host, scheme or phone address. During initial setup and recovery use a separate, trusted local HTTPS entry, with Serve off. The [endpoint map](README.md#connection-design) defines the boundaries.

- **Rev 6 is right about header precedence.** [Serve's rewrite][rewrite] sets the host and [forwarded values][forward] and replaces its identity headers. Neither this code nor [Go's automatic header removal][go] guarantees removal of `CF-Connecting-IP`. On trusted proxy paths, [MeshCentral][ip] uses that field ahead of the forwarded address. Do not rely on the application allowlist alone. This finding concerns a caller already admitted to Serve. It does not show a way through a denying tailnet policy or prove a login.
- **Narrow the Rev 6 conclusion.** [Local domain selection][local] also checks the hostname, a domain selector and the immediate peer. A wrong logged address alone does not establish that a different domain was selected or that an agent enrolled. T05 must observe the actual routing decision.
- **Do more than delete two fields.** Accept one unambiguous Serve-derived source address matching the approved phone. Rebuild a single client address, fixed external host and HTTPS scheme, discarding competing forwarding and identity claims. Default-deny unexpected paths and upgrades. Permit the tested [browser relay][relay] while excluding [agent registration and MQTT][agent] from the phone route. Check both HTTP and WebSockets. A proxy's [ordinary defaults][caddy] can replace the source with loopback or the scheme with HTTP. A local process can also reach loopback. Require application authentication throughout.
- **What this costs.** The gateway needs its own restricted identity, verified configuration, health check, shutdown and rollback. It must never fall back to direct Serve-to-Node forwarding. Native TLS can remove forwarding trust, but direct binding changes D2's private Serve route, requires a fresh binding and offline recovery design, and makes the operator responsible for [certificate installation and renewal][renew]. Return to the owner if option A fails.

### 2. Enforce the session limit at the server

**S7 · Treat as a must-fix under D5–D6.** In this build, `sessionTime` sets [cookie maxAge][cookie]. The [mobile view][refresh] schedules an automatic refresh at 80% of the interval, **24 minutes** for the proposed 30. An authenticated request can [renew the cookie][touch]. The [userSessionIdleTimeout timer][idle] runs in the browser. A suspended tab may never perform its logout.

The [password login path][auth] clears the explicit expiry and sets one conditionally for a login token. The [control connection timer][expiry] depends on that explicit expiry. The [session middleware][session] distinguishes browser expiry from server-side invalidation. Logout and IP checks remain useful, but the two 30-minute settings do not establish a server-enforced cutoff.

**Decision needed.** Keep the requirement of no control after 30 minutes without human activity. The simplest conservative alternative is a hard 30-minute session limit, including active sessions, if the owner accepts interruptions. Either way, name a supported enforcement component before freeze. It must reject prior authorisation, close established control and data channels and require a fresh password and second factor. A header filter, an idle TCP timeout or an expiring outer cookie alone is insufficient. No such enforcing configuration has been proven here.

**T02, T05 and T12.** In a disposable lab, distinguish ordinary logout, an idle foreground view, a suspended phone, an open relay and a fresh request under the old session. Leave the VPN connected to isolate the application result. Background refresh or transport keepalives must not extend control. Require evidence of denial on reconnect and loss of existing control, with no session material in the evidence. If the requirement cannot be met, return to D5–D6. Do not lower the pass criterion silently.

### 3. Stage the agent before starting the server

**M4 and S4 · Amend.** The [shipped manifest][manifest] lists 28 files across two releases. [Initial preparation][prepare] considers missing default files independently of [scheduled release checks][poll]. Disabling polling and fetching new releases does not limit startup to one Windows download. [The server can start][startup] before its required agent is ready.

Use a separate, supervised staging step to verify the required release files, dependencies and hashes. Supply verified files locally, rule out unapproved overrides and set `agentDownloads.enabled` to `false` before the first service start. [Cached files still load][cache]. Account explicitly for unused platforms. A missing required Windows asset is a stop.

[Windows signing][stamp] can independently require an online timestamp. Approve a bounded signing arrangement or explicitly assess the vendor's [offline signing option][offline] and its certificate-lifetime trade-off. Do not silently accept an unsigned fallback. In T01/T08 check release → verified cache → signed installer → registered local agent. Include cold start with outbound access denied and a missing-asset case. Keep S4's 48-hour observation separate from that first-start check.

## Material changes by ID

Positions below are recommendations. The owner records the disposition separately. The severity of S7 is raised without renumbering it.

### must_fix

| ID | Position | Evidence and consequence | Smallest correction | Test ID |
| --- | --- | --- | --- | --- |
| M1 | Amend | [Creation returns][create] before the [admin action][admin]. Some error paths also exit without a failure code. The [hash helper][hash] accepts a command-line value. | Separate offline creation and promotion with registration closed. Keep passwords and verifiers out of arguments, history and logs. Require a proven protected input method and independently verify exactly one administrator, TOTP and recovery. Never use history clearing as the control. | T01–T03 |
| M2 | Agree with Rev 6, narrow impact | [Header analysis](#1-keep-private-serve-with-a-restricted-web-gateway). A phone grant cannot narrow another broader grant. | Check the entire policy and enforce one phone on both address families. Test a second approved peer under the same owner with the route live. | T04–T06 |
| M3 | Amend | A [dotless certificate name][mode] can force LAN mode. [Secure cookies][cookie] depend on the recognised protocol under offload. A missing [default agent key pair][keys] can prevent the [TLS agent listener][alt]. [Automatic backup][backup] otherwise defaults to a daily interval. | Use a matching dotted name, trusted HTTPS on both browser entries, explicit secure cookies and automatic ZIP backups off. Verify effective listeners, cookies, restart, certificate rotation and offline recovery. Reject plaintext agent fallback. | T02, T03, T05, T07, T08, T14 |
| M4 | Amend | [Staging and signing](#3-stage-the-agent-before-starting-the-server) are distinct from polling. | Keep the service offline for staging. Require an explained signed result before installation. | T01, T08 |
| M5 | Amend | [Serve reset][reset] clears the configuration. [Down][down] changes the node's running intent. Neither is scoped to one project route. | Distinguish planned maintenance, lost phone and suspected host compromise. Withdraw only the project mapping for ordinary stops while the daemon is available. Disable retries, stop all project components and prove no session survives. | T09–T13 |
| M6 | Amend | An archive check alone misses a failed restore. A connected test machine and a restored production identity cannot safely share the same network state. | Use independent lab identities. Rehearse a no-adapter restore before the change. Repeat with the real encrypted snapshot before routine access. | T14, T15 |
| M9 | Agree, change timing | [VPN conflicts][vpn] and [pre-login behaviour][unattended] are real constraints. A new VPN installation is itself a change. | Inventory during discovery. Rehearse in the lab. Make the first authorised PC change a VPN-only trial with no admin route, before installing MeshCentral. Stop on conflict. Repeat the full phone tests later. | T04, T18, T19 |
| S7 | Dispute sufficiency | [Session analysis](#2-enforce-the-session-limit-at-the-server). Cookie lifetime and browser timers do not bound a live control session. | Name the server-side enforcement mechanism and its failure behaviour before freeze. Retain the original security requirement. | T02, T05, T12 |

### should_fix

| ID | Position | Evidence and consequence | Smallest correction | Test ID |
| --- | --- | --- | --- | --- |
| S1 | Amend | [WinSW][wrapper] observes its direct child. [MeshCentral's launch mode][launch] determines whether there is another parent. [Port collision][port] can end cleanly. | Pin one launch mode. Verify the whole process tree and closed-service state, including an unavailable web or agent port. Alert on missing readiness without restarting a conflicting service. | T03, T09–T11, T13 |
| S4 | Amend | The [download switch][switch] controls missing files as well as checks. Timestamping has a separate setting. | Record the signed staging decision and denied outbound observations. Do not infer them from settings alone. | T01, T08 |
| S8 | Amend | A Linux restore does not exercise Windows identity, ACLs, service registration or wrapper behaviour. | Prefer a licensed offline Windows guest. A Linux restore is useful partial evidence only, with the missing platform checks still blocked. | T01, T09, T15 |

## Recovery verdict

**The proposed crash map is plausible for the normal parent launch, with limits.** [Expected restarts][expected] stay in MeshCentral. For an unexpected child error, [restartOnServerError set to false][crash] lets the parent exit non-zero. [WinSW][wrapper] distinguishes a clean exit from failure and [installs SCM actions][scm]. Test the exact installed service, including the actual parent, wrapper and agent separately. Do not infer agent recovery from the server wrapper. Under option A, the gateway also needs a named recovery owner.

Use one Windows retry sequence for the wrapped server, proposed at 10 seconds, 30 seconds, then [no action][xml], with an explicit reset interval. An exit code of zero is possible on a port collision. A healthy wrapper or an open port alone is not evidence of the expected listener. Keep the phone route closed if the endpoint owner, response or authenticated agent is wrong. Check that a surviving child cannot keep serving after a stop.

[Queued SCM restarts][queued] cannot simply be cancelled. Keep the service disabled past the longest outstanding delay and verify the stop before local reactivation. A deliberate disconnect must persist. Rehearse live-session loss and new-login denial separately. During a [coordination outage][outage] remote revocation may be unavailable. Record access as potentially live until independent containment is observed. The one-minute target is a measured healthy-path goal, never a guarantee.

## Open questions for the owner

| ID | Decision | Recommended answer for sign-off |
| --- | --- | --- |
| Q4 | D6, D2 if changing route | Choose A with the gateway and local HTTPS entry described above. Identify the concrete gateway and session control before freezing. |
| Q5 | D7 | Record the identity provider privately. At Gate B, prove a fresh admin sign-in from another trusted device with the phone unavailable, using an independent factor. An already signed-in tab is insufficient. |
| Q6 | D4 | If either VPN cannot retain its existing protections, stop and roll back the trial. Keep local use only until an alternative is approved. |
| Q7 | D10 | Name the hypervisor, Windows guest and licence, isolation method and encrypted media. Require a disconnected restore. If unavailable, keep full T15 blocked when attempted. |

Continue with [Step 1 · Decide every finding](IMPLEMENTATION.md#1-decide-every-finding). Do not start another general review to resolve a decision that belongs to the owner.

[base]: https://github.com/wanwuwi/remote-admin-review/blob/289922a10cffbdf300c377e37410b32d333c575c/README.md#next-review
[integrity]: https://github.com/wanwuwi/remote-admin-review/blob/289922a10cffbdf300c377e37410b32d333c575c/README.md#rev-6-source-evidence
[npm]: https://registry.npmjs.org/meshcentral/1.3.2
[rewrite]: https://github.com/tailscale/tailscale/blob/v1.106.7/ipn/ipnlocal/serve.go#L999-L1026
[forward]: https://github.com/tailscale/tailscale/blob/v1.106.7/ipn/ipnlocal/serve.go#L1159-L1177
[down]: https://github.com/tailscale/tailscale/blob/v1.106.7/cmd/tailscale/cli/down.go#L37-L62
[go]: https://pkg.go.dev/net/http/httputil#ReverseProxy
[caddy]: https://caddyserver.com/docs/caddyfile/directives/reverse_proxy#defaults
[renew]: https://tailscale.com/docs/how-to/set-up-https-certificates
[session]: https://expressjs.com/en/resources/middleware/cookie-session/
[offline]: https://docs.meshcentral.com/meshcentral/agent-downloads/#offline-servers
[reset]: https://tailscale.com/docs/reference/tailscale-cli/serve
[vpn]: https://tailscale.com/docs/reference/faq/other-vpns
[unattended]: https://tailscale.com/docs/how-to/run-unattended
[outage]: https://tailscale.com/docs/reference/coordination-server-down
[queued]: https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-changeserviceconfig2w
[wrapper]: https://github.com/winsw/winsw/blob/v2.15.0/src/WinSW/WrapperService.cs#L396-L415
[scm]: https://github.com/winsw/winsw/blob/v2.15.0/src/WinSW/Program.cs#L294-L298
[xml]: https://github.com/winsw/winsw/blob/v2.15.0/src/WinSW.Core/Configuration/XmlServiceConfig.cs#L565-L595
[ip]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L7400-L7417
[local]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L1001-L1010
[relay]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L7690-L7699
[agent]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L8137-L8174
[cookie]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L7285-L7297
[touch]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L7496-L7501
[auth]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L1718-L1732
[alt]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L7230-L7245
[port]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L9687-L9694
[mode]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshcentral.js#L1988-L1994
[backup]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshcentral.js#L2293-L2307
[create]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshcentral.js#L1121-L1145
[admin]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshcentral.js#L1184-L1196
[hash]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshcentral.js#L244
[startup]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshcentral.js#L2004-L2013
[stamp]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshcentral.js#L3413-L3422
[launch]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshcentral.js#L603-L614
[expected]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshcentral.js#L623-L630
[crash]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshcentral.js#L690-L710
[keys]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/certoperations.js#L940-L944
[expiry]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshuser.js#L133-L138
[refresh]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/views/default-mobile.handlebars#L1492-L1515
[idle]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/views/default-mobile.handlebars#L1598-L1625
[manifest]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/agents/agent-defaults.json
[prepare]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/agentbuilds.js#L596-L630
[poll]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/agentbuilds.js#L226-L232
[cache]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/agentbuilds.js#L503-L515
[switch]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshcentral-config-schema.json#L582-L601
