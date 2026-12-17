---
reviewer: Astra
date: 2026-12-17
basis: 4e66a7a
verdict: REVISE
---

# Revision 8 · Review of the Step 1 record

**Keep Step 1 closed.** I checked [the pinned revision][basis] against the owner's 17 December record and the [Rev 7 review][rev7]. The [register][register] accounts for all 14 acceptances, with M8, S5 and S6 carried forward. The Q4-A route, hard S7 deadline, offline signing and VPN-first trial match. The owner selected the [hard cap][rev7limit] and [offline option][rev7m4] from the alternatives in Rev 7. D1, D3–D7 and D10 remain open. Rev 7's questions and next step are historical. Leave that file unchanged.

**Revise the acceptance criteria before merging.** A gateway can satisfy the draft's worked example while failing its own test. The other gaps below concern how to carry out or verify agreed decisions. All T01–T20 remain pending.

## Must fix before merge

### S7-A · Give every channel the same deadline

**Evidence.** [Gateway requirements][gateway] and [T05][t05] require every connection to end by gateway sign-in expiry. The 25 + 5 example bounds the total to 30 minutes but permits a connection to outlive its sign-in. A relay opened at minute 24 can last until minute 29, four minutes after a 25-minute sign-in expires. A [per-connection timeout][stream] measures stream age. With a full 30-minute sign-in, a five-minute cap on a relay opened at minute 29 alone could allow control until minute 34.

**Consequence.** Testing only a connection opened at sign-in can certify the wrong control.

**Smallest correction.** Remove 25 + 5 as a passing design. Define one server deadline, 1,800 seconds after successful gateway MFA. Bind every protected request, upgrade and live channel to that sign-in. Reject new work at or after the deadline and stop forwarding existing traffic by then, including in-flight file transfers. Activity, reconnects and a second sign-in cannot extend the first grant. If the gateway loses the deadline, close the affected channels and require fresh MFA.

**Tests · T02, T05, T09, T12.** For [T02][t02] and T05, keep the VPN up and record elapsed time from gateway MFA to the last forwarded traffic and channel closure. Keep a session active, start another relay and a transfer at minute 29, and check closure at the original deadline. Repeat with the phone suspended. After a gateway restart, require the original deadline or earlier denial. Verify that old authorisation, including an otherwise valid application session, cannot resume control and that re-entry requires a fresh password and second factor. Test early revocation separately under T12 so it cannot mask a timer failure.

### M3 · Test both gateway entries and the denial rules

**Evidence.** The [route table][routes] and [Rev 7 requirements][route7] distinguish the phone from local recovery with Serve off. [T05][t05] checks enrolment and client classification but omits explicit MQTT denial, unexpected upgrades and an ambiguous client identity. [T07][t07] checks certificates without explicitly withdrawing Serve.

**Consequence.** A working desktop and a valid certificate could pass while the gateway admits an unintended service or recovery still depends on the remote route.

**Smallest correction and tests · T03, T05, T07, T16.** Require D6 to list allowed browser routes and upgrades for each entry. In the lab, verify the desktop, terminal and file relays individually. Require denial of agent registration, MQTT and unlisted routes or upgrades. Confirm the expected phone address, host and HTTPS scheme for HTTP and WebSockets even with competing client headers. Reject missing or ambiguous trusted input. With Serve off, demonstrate local setup, then recovery without the phone. Verify the local agent stays authenticated.

### S7-B / M5 · End both sign-ins and verify containment

**Evidence.** [Gateway MFA][gateway] and [MeshCentral login][settings] are separate. The [phone guide][phone] enrols only MeshCentral MFA and ends only its session. The [lost-phone procedure][emergency] calls for network revocation but omits the accepted M5 service cut-off in [Rev 7][m5].

**Consequence.** Signing out of the application leaves gateway authority unaccounted for. Removing the phone alone cannot demonstrate that local retries are disabled or that every project component stopped.

**Smallest correction and tests · T02, T05, T11–T13.** Add gateway enrolment, independent recovery and the two sign-in steps. On normal exit, end both sessions and check denial from an already open second tab. On loss, revoke remotely at once and invoke the approved local cut-off. Disable retries, withdraw the project route, stop gateway, server and agent, then prove denial of both existing and fresh access through reboot. Record containment as unverified until confirmed.

### M9 / Q6 · Preserve the full rollback condition

**Evidence.** The decision calls for rollback on any VPN conflict. [D4][d4] and the [rollout sequence][rollout] focus on lost protection or recovery. [Phase 2][phase2] also requires pre-login operation and recovery after link loss.

**Consequence.** Both VPNs could retain their protections yet fail to coexist before login. The current wording leaves the trial's rollback ambiguous in that case.

**Smallest correction and tests · T04, T18, T19.** Make any coexistence conflict a stop and rollback before MeshCentral installation. Stop if initial denial fails, either VPN fails before login or connectivity fails to recover after two minutes offline. Verify the previous VPN state and retain local-only use. Keep these prerequisite observations separate from the later full phone tests.

## Should fix

### S7-C · Qualify cookie renewal and ticket lifetime

**Evidence.** [The evidence table][evidence] supports the main conclusion. The [password path][password] clears explicit expiry and restores it only for a qualifying login token. The [control timer][timer] and [WebSocket admission check][admission] depend on it. The [mobile page][mobile] also uses `sessionTime` to schedule refresh when the setting is at least ten minutes. [The minute field][minute] can stay unchanged across requests, and [cookie-session 2.1.1][cs] rewrites an existing session only when its [serialised value changes][csChanged].

A new [session-cookie key][keys] on startup and the [in-memory logout record][logout] are distinct from ticket validation. The cited [ticket path][ticket] passes 60 minutes as a [default age check][age]. [Key reuse][key] can preserve verification across restarts. [Address and logout checks][binding] still apply where relevant. Ticket age does not measure the lifetime of an open relay.

**Consequence.** The table overstates what a cookie refresh or restart proves about access.

**Smallest correction and tests · T02, T05, T09.** State that the reviewed settings provide no absolute deadline for an ordinary password session. The cookie *can* be reissued and an eligible ticket *may* remain valid. Distinguish a fresh request, a new upgrade and an established relay in the recorded results. A MeshCentral restart must never renew the gateway deadline.

### M4 / S4 · Keep offline signing and qualify the evidence

**Evidence.** [The timestamp switch][stamp] supports the decision. [The 2049 date][date] applies to a [newly generated signing certificate][generate]. [An existing signer][existing] or [custom signer][custom] can differ. [Microsoft documents the effect of expiry][ms]. The claim that a timestamp “adds nothing” in [candidate settings][settings] goes beyond that evidence. [S4][s4] and [T08][t08] leave the outbound policy during the 48-hour check implicit.

**Consequence.** A long default lifetime could be mistaken for verification of the installed signer or for evidence that signing stayed offline.

**Smallest correction and tests · T01, T08.** Retain offline signing. Record the effective signer's identity and expiry privately, verify the final signature with outbound access denied and stop on any unsigned fallback. For the separate 48-hour observation, keep outbound access blocked for the staged service and record attempted connections. Require no polling or unapproved downloads.

### D1 / D6 · Distinguish shortlisting from selection

**Evidence.** The [board introduction][intro] says to choose the gateway before settling D1. The [freeze record][freeze] assigns selection to D6, after Gate A.

**Consequence.** A candidate could be treated as approved before its service constraints are known.

**Smallest correction and tests · T01, T09, T11.** Say “screen candidates against S7 and M3, close D1, then select under D6”. Record the launch, recovery and stop checks against the selected build.

---

Static review only. I checked the cited MeshCentral 1.3.2 and cookie-session 2.1.1 sources against their published packages. No gateway product was assessed.

[basis]: https://github.com/wanwuwi/remote-admin-review/tree/4e66a7a14a87adc4881ea26bfe894c8946af952d
[rev7]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/FINAL-REVIEW.md
[register]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/IMPLEMENTATION.md#L32
[gateway]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/README.md#L92
[t05]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/README.md#L194
[stream]: https://caddyserver.com/docs/caddyfile/directives/reverse_proxy
[routes]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/README.md#L82
[route7]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/FINAL-REVIEW.md#L15
[t07]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/README.md#L196
[settings]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/README.md#L105
[phone]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/README.md#L211
[emergency]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/README.md#L231
[m5]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/FINAL-REVIEW.md#L52
[d4]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/README.md#L44
[rollout]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/IMPLEMENTATION.md#L126
[phase2]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/README.md#L174
[evidence]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/README.md#L274
[password]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L1721
[timer]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshuser.js#L133
[admission]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L9361
[mobile]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/views/default-mobile.handlebars#L1493
[minute]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L7500
[cs]: https://github.com/expressjs/cookie-session/blob/beb3ece1bacf56b4e9970bce628f8831855560d6/index.js#L125
[ticket]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L9530
[age]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshcentral.js#L4119
[key]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshcentral.js#L2219
[binding]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L11312
[stamp]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshcentral.js#L3415
[date]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/certoperations.js#L703
[generate]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/certoperations.js#L1200
[existing]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/certoperations.js#L973
[custom]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshcentral.js#L3382
[ms]: https://learn.microsoft.com/en-us/windows/win32/seccrypto/time-stamping-authenticode-signatures
[intro]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/IMPLEMENTATION.md#L7
[freeze]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/IMPLEMENTATION.md#L70
[csChanged]: https://github.com/expressjs/cookie-session/blob/beb3ece1bacf56b4e9970bce628f8831855560d6/index.js#L202
[logout]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/webserver.js#L1058
[keys]: https://github.com/Ylianst/MeshCentral/blob/7d16cbafae07aebb6b0519b2df0c9e2544c3c419/meshcentral.js#L2069
[rev7limit]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/FINAL-REVIEW.md#L28
[rev7m4]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/FINAL-REVIEW.md#L38
[s4]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/IMPLEMENTATION.md#L59
[t08]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/README.md#L197
[t02]: https://github.com/wanwuwi/remote-admin-review/blob/4e66a7a14a87adc4881ea26bfe894c8946af952d/README.md#L191
