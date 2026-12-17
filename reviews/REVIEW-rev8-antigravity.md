---
reviewer: Antigravity
date: 2026-12-17
basis: 4e66a7a
verdict: REVISE
---

# Revision 8 Independent Review (`4e66a7a`)

- **PR:** `#6` (`rev8-step1-decisions`, draft) compared against `main` (`db9f838`) at commit `4e66a7a`.
- **In scope:** Whether Revision 8 records the owner's Step 1 decisions faithfully; whether [Gateway requirements](../README.md#gateway-requirements) in `README.md` are complete, testable and make the 30-minute limit (`S7`) enforceable; whether `Rev 8 session evidence` is accurate and supports those decisions; and cross-document consistency across `README.md`, `IMPLEMENTATION.md` and `FINAL-REVIEW.md`.
- **Out of scope (not reopened):** The Step 1 decisions themselves, `D2` (Tailscale Personal with private Serve), and choosing the Step 2 gateway product.

## Verdict: `REVISE`

Revision 8 captures the owner's Step 1 dispositions faithfully and provides sound `Rev 8 session evidence` explaining why MeshCentral alone cannot enforce a hard 30-minute remote-session cap. However, **4 must-fix gaps** leave the Step 2 gateway contract under-specified against `M3`, `S7` and `T12` (server-side expiry on HTTP and WebSocket upgrades vs MeshCentral `?auth=` tickets, immediate logout/revocation teardown, two-listener fail-closed ingress/loopback recovery topology, the `25 + 5` cap note with a vendor link, and operational alignment in account checks, `T02`, the phone guide, emergency cut-off and backups), alongside **3 should-fix consistency and citation updates** (`S8`/`Q7`, source line precision, and Step 2 ordering/summary phrasing).

---

## Summary of Step 1 Fidelity and Passing Checks

- **Step 1 dispositions faithful:** `README.md` (lines 32, 44–46, 56, 112) and `IMPLEMENTATION.md` (Section 1 register and Section 2) accurately record owner acceptance of `M1–M7` and `M9` with Rev 7's amendments, elevation of `S7` to a gateway-enforced must-fix, acceptance of `S1–S4` and `S8`, `Q6` resolved under `M9` (Tailscale-only initial trial with no admin route, stop/rollback on any loss of existing VPN protection), `M4` signing without online timestamping, and `Q4` option A routed to a separate gateway under `D6`.
- **Core technical conclusion sound:** Static inspection of `meshcentral@1.3.2` (`Ylianst/MeshCentral@7d16cba`) and `cookie-session@2.1.1` supports the main finding of `Rev 8 session evidence`: `sessionTime` sets cookie duration rather than active termination of already-upgraded relays, client idle logout runs in browser JavaScript, and session invalidation (`destroyedSessions`) lives only in process RAM while `sessionKey` is unset across restarts.
- **Markdown link integrity:** Every reference link and anchor target resolves across `README.md`, `IMPLEMENTATION.md` and `FINAL-REVIEW.md` (one unused `[ps-pid]` definition remains in `README.md`).

---

## Findings

### Must-Fix Findings

#### `S7` (`must_fix`) — Gateway session enforcement leaves HTTP/WebSocket upgrades, `?auth=` tickets, remembered MFA and immediate teardown underspecified
- **Test IDs:** `T02`, `T05`, `T07`, `T12`
- **Evidence:**
  - `README.md:94–101` states the gateway must "require its own sign-in with a password and a second factor, ending 30 minutes after login and never extended by use" and "close every connection it carries by the time that sign-in ends", but does not state how HTTP keep-alive/HTTP/2 requests, WebSocket upgrades (`/control.ashx`, `/meshrelay.ashx`), MeshCentral query authentication (`?auth=`), remembered MFA, or explicit logout/revocation invalidation are enforced at the gateway.
  - Static source verification in `meshcentral@1.3.2` (`7d16cba`) confirms: `webserver.js:9528–9531` accepts `req.query.auth` decoded via `decodeCookie(..., obj.parent.loginCookieEncryptionKey, 60)` (`meshcentral.js:2215–2225` persists `LoginCookieEncryptionKey` in the database; `meshcentral.js:4109–4132` allows a 60-minute lifetime or `o.expire`). Even if MeshCentral restarts or drops `destroyedSessions` (`webserver.js:203, 1058, 11249–11253`), valid `?auth=` tickets can authorise fresh HTTP or WebSocket requests up to 60 minutes if unauthenticated at the gateway.
  - Neither `README.md:94–101` nor `README.md:112` requires the gateway to authenticate every HTTP request and every WebSocket upgrade against a valid, non-expired, non-revoked gateway session before forwarding upstream, strip/scope its own session cookies (`Secure`, `HttpOnly`, `SameSite`) so MeshCentral never receives them, ban persistent/remembered second-factor tokens, or invalidate the gateway session immediately on explicit logout and incident cut-off.
- **Consequence:** A candidate gateway could pass the current wording by only gating `/login`, honouring `?auth=` deep-links or stale keep-alive HTTP streams past minute 30, issuing "remember this device" MFA cookies, or failing to reject new requests immediately after logout or revocation (`T02`, `T12`).
- **Smallest correction:** Extend `### Gateway requirements` (`README.md:94–101`) with explicit, testable session rules:
  1. Validate the gateway's own server-side session on **every** inbound HTTP request (including keep-alive/reused HTTP/2 streams) and **every** WebSocket upgrade before proxying to MeshCentral, returning HTTP 401/403 (with no upgrade) once expired or revoked — regardless of any MeshCentral session cookie or `?auth=` query ticket.
  2. Forbid persistent/remembered MFA tokens or sliding TTL extension; keep gateway session state server-side (revokable immediately on explicit logout or `T12` cut-off).
  3. Issue gateway session cookies with `Secure`, `HttpOnly`, and restrictive `SameSite`, and strip gateway auth headers/cookies before forwarding upstream.

#### `M3` (`must_fix`) — Two-listener topology, inbound forwarding validation, local recovery entry and offline recovery MFA policy missing from `Gateway requirements`
- **Test IDs:** `T02`, `T05`, `T07`, `T13`
- **Evidence:**
  - `README.md:70–88` and `FINAL-REVIEW.md:15, 19` depend on two distinct browser access paths (remote phone via Serve vs local loopback console recovery independent of Tailscale/Serve and `ts.net` certs).
  - `README.md:99` only specifies outbound reconstruction ("rebuild a single client address, fixed host and HTTPS scheme, and discard CF-Connecting-IP and every other competing forwarding or identity claim") and omits inbound listener validation and listener separation.
  - Under `D6` (`README.md:46`), Step 2 must choose "a gateway that meets the [gateway requirements](#gateway-requirements), a trusted local recovery origin and a certificate lifecycle", yet `### Gateway requirements` never mentions the local loopback recovery origin, how local recovery interacts with gateway MFA during an offline or lost-phone incident (`T13`), or fail-closed rejection of invalid/spoofed forwarding headers on ingress.
- **Consequence:** Without explicit inbound validation rules and dual-path specification, a gateway could pass rewritten headers constructed from spoofed multi-valued `X-Forwarded-For` or unverified hosts, break `ts.net`-independent local console recovery, or accidentally lock out offline local recovery when phone TOTP is unavailable (`T13`).
- **Smallest correction:** Add two bullets to `### Gateway requirements` (`README.md:94–101`):
  1. Require the remote listener to **validate inbound requests and fail closed** (reject mismatched `Host`, missing `X-Forwarded-Proto: https`, or missing/multi-valued/non-approved source IPv4/IPv6 forwarding metadata rather than blindly copying headers into rebuilt upstream metadata).
  2. Specify the local loopback HTTPS recovery entry (trusted local origin independent of Serve/`ts.net`) and state explicitly whether gateway auth applies only to the remote listener or also provides an offline local recovery factor under `T13` so offline host administration does not depend on the phone or internet access.

#### `S7-CAP` (`must_fix`) — Connection-duration cap (`25 + 5`) conflicts with `T12` active termination and embeds a vendor link in Step 2 criteria
- **Test IDs:** `T02`, `T05`, `T12`
- **Evidence:**
  - `README.md:103` states: "A [connection cap][caddy-stream] that counts from when each connection opened meets the first two rules only if the sign-in and the cap fit inside 30 minutes together, such as 25 plus 5. That interrupts remote control every 5 minutes." And `README.md:324` defines `[caddy-stream]` as a Caddy `reverse_proxy` documentation link.
  - A transport-level per-connection max-age timer (`5` minutes after open) cannot terminate an active WebSocket within `T12`'s 1-minute target (`README.md:201`: "Live control ends and a fresh login fails. Measure each separately against the one-minute target") when the phone is revoked or emergency cut-off fires at second `0` of a 5-minute connection.
  - Linking `[caddy-stream]` inside product-neutral Step 2 requirements introduces vendor bias while `D6` product selection belongs to Step 2.
- **Consequence:** Selecting a gateway relying on passive `5`-minute transport caps would satisfy `README.md:103` on paper while failing `T12` ("Live control ends ... within one minute") by up to 4 minutes, and violates Step 1 product neutrality.
- **Smallest correction:** Replace `README.md:103` and remove `[caddy-stream]` (`README.md:324`) with product-neutral enforceability criteria:
  - Any duration-capped fallback MUST refuse new upgrades once the 30-minute sign-in expires (`sign_in_ttl + connection_cap <= 30m`) **and** provide an active session/connection teardown mechanism (e.g. session-bound expiry or immediate upstream/listener close on logout or revocation) capable of ending live control and relay sockets within `T12`'s 1-minute target. State clearly that passive per-connection caps alone do not satisfy `T12`.

#### `R8-OPS` (`must_fix`) — Gateway auth layer is omitted from account checks, `T02` Exercise, phone guide, emergency cut-off and backup inventory
- **Test IDs:** `T02`, `T12`, `T13`, `T14`, `T15`
- **Evidence:**
  - `README.md:96, 112` establish that the gateway enforces its own password + second-factor sign-in (with MeshCentral login/MFA retained as a second layer).
  - However, five operational and test sections were not updated to reflect two auth layers:
    1. `Account checks` (`README.md:141`) covers only "One administrator, a unique password of at least 16 characters, TOTP at fresh sign-in and offline single-use recovery codes" without scoping those requirements explicitly to the gateway account(s) as well as MeshCentral (including separate non-shared credentials/secrets if both prompt).
    2. `T02` Exercise column (`README.md:191`) tests "idle and backgrounded phone sessions", whereas the Expected column (`README.md:191`) requires ending existing control at 30 minutes "whether active or idle" (active control at the 30-minute boundary is never exercised).
    3. `Phone guide` (`README.md:217, 220, 225, 227`) lists only MeshCentral sign-in, MeshCentral TOTP, single-session use, and clicking MeshCentral logout — omitting the mandatory gateway sign-in/second factor, gateway logout, and the unavoidable 30-minute session interruption (`S7`).
    4. `Emergency access cut-off` step 4 (`README.md:238`) revokes MeshCentral/Tailscale sessions and passwords, without revoking active gateway sessions or gateway credentials/TOTP secrets.
    5. `Backup and restore` (`README.md:245`) includes "gateway policy and recovery certificate material" but omits gateway user/MFA/credential material required to restore remote login cleanly.
- **Consequence:** Executing the runbook or `T02`/`T12`/`T13`/`T15` as written can reuse credentials across layers, miss gateway session teardown during an incident, surprise the phone operator at minute 30, fail `T02` active-control verification, or omit gateway auth state on bare-metal/VM restore.
- **Smallest correction:** Update all five locations in `README.md`:
  - `Account checks` (`:141`): apply unique password (`>=16` chars), TOTP, and independent recovery codes explicitly to **both** the gateway account and the MeshCentral administrator (no shared passwords or TOTP seeds unless documented under `Q5`).
  - `T02` (`:191`): explicitly exercise an **active** remote control/relay stream across the 30-minute gateway expiry mark in addition to idle and backgrounded cases.
  - `Phone guide` (`:217–227`): add gateway sign-in/MFA before MeshCentral sign-in, warn that remote control ends 30 minutes after gateway login (requiring fresh sign-in), and instruct signing out of **both** MeshCentral and the gateway.
  - `Emergency access cut-off` (`:238`): add gateway session invalidation and gateway credential/TOTP rotation.
  - `Backup and restore` (`:245`): include the gateway user/MFA credential store (or declaratively reproducible config + offline MFA seed backup) alongside gateway policy and recovery certificate material.

---

### Should-Fix Findings

#### `S8` (`should_fix`) — Accepted `S8` (`guest scope`) is still listed as open under `Q7`
- **Test IDs:** `T15`
- **Evidence:** `README.md:32` states S8 was accepted and "No finding is open", and `IMPLEMENTATION.md:60` records: `S8 | Accepted. Use a qualified Windows guest for full rehearsal. A Linux check covers only the data subset.` Yet `README.md:56` still lists `Q7` as open covering "guest scope", while neither `README.md:50` (`C · D10`) nor `IMPLEMENTATION.md:79` (`D10 · Q7`) reflects S8's accepted scope boundary.
- **Consequence:** Readers cannot tell whether guest scope (Windows full vs Linux data-subset) is settled by `S8` or still open under `Q7`.
- **Smallest correction:** Record `S8`'s outcome explicitly in `README.md:50` and `IMPLEMENTATION.md:79`, and narrow `README.md:56` so `Q7` asks only for the remaining open D10 specifics (qualified Windows guest licensing/source, encryption method, external medium, hypervisor, isolation and cleanup) rather than re-opening guest OS scope.

#### `R8-EVID` (`should_fix`) — Five line-range and behaviour details in `Rev 8 session evidence` need tightening for audit traceability
- **Test IDs:** `T02`, `T05`, `T12`
- **Evidence:** Direct inspection of `meshcentral@1.3.2` (`7d16cba`) and `cookie-session@2.1.1` against `README.md:274–291` and `README.md:112` found five precision gaps (the underlying conclusion remains valid):
  1. **Row 1 (`README.md:280`):** Cites `webserver.js:7285-7293`, which clamps `sessionTime` to `[5, 65535]` and warns, but omits where `sessiontime` is passed to the UI (`webserver.js:3486, 3785`) and where the mobile UI schedules `refresh.ashx` every `0.8 * sessionTime` (`views/default-mobile.handlebars:1493–1515`).
  2. **Row 5 (`README.md:284`):** Explains `cookie-session` cookie sliding, yet omits that WebSocket relay handlers in `meshrelay.js:163–164, 764–776` only inspect `cookie.expire` (for share/guest cookies) and never check `req.session.expire`.
  3. **Row 7 (`README.md:286`):** Cites only `webserver.js:11249-11253` (the `clearDestroyedSessions()` cleanup loop on logout that prunes entries >2h old) rather than the RAM-only object definition (`webserver.js:203`), write on logout (`webserver.js:11312–11314`), or request check (`webserver.js:1058, 7333–7340`).
  4. **Row 9 (`README.md:288`) & `README.md:112`:** Row 9 cites `meshcentral.js:2215-2223` (two lines short of `:2225`, `obj.db.Set({ _id: 'LoginCookieEncryptionKey', ... })` where database persistence happens) and omits `meshcentral.js:4109–4132` (`decodeCookieAESGCM` expiry enforcement). Meanwhile `README.md:112` states leaving `sessionKey` unset "replaces the session-cookie key" on restart without noting that DB-persisted `LoginCookieEncryptionKey` keeps `?auth=` tickets valid across MeshCentral restarts up to 60 minutes.
  5. **Row 11 (`README.md:290`):** Cites `certoperations.js:697-703` (`IssueWebServerCertificate`), omitting the root CA `2049` call (`certoperations.js:675–681`) and code-signing certificate caller (`certoperations.js:1198–1205`).
- **Consequence:** Future reviewers checking the cited lines may not find the client refresh timer, relay expiry blind spot, `destroyedSessions` writes, or DB key persistence without searching further, and `README.md:112` slightly overstates what MeshCentral restart invalidates.
- **Smallest correction:** Expand the five `Rev 8 session evidence` citations to include the exact write/enforce sites above, and clarify in `README.md:112` that leaving `sessionKey` unset rotates the HTTP cookie key on restart while `LoginCookieEncryptionKey`-signed `?auth=` tickets remain DB-backed.

#### `R8-SYNC` (`should_fix`) — Cross-document Step 2 ordering, `M4` summary parity and stale status phrasing
- **Test IDs:** `T01`, `T08` (documentation alignment)
- **Evidence:**
  - `IMPLEMENTATION.md:7` states "Choose a gateway that meets the gateway requirements, then settle D1 before D3–D7, with D10 brought forward", whereas `IMPLEMENTATION.md:70` and `README.md:58` explicitly order **Gate A (`D1`) before Gate B (`D3–D7`, which includes `D6` gateway choice)**.
  - `IMPLEMENTATION.md:75` (`D4 · Q6`) omits `M4`'s settled constraint recorded in `README.md:44` ("Signing needs no network access").
  - `README.md:10` and `IMPLEMENTATION.md:9` link `FINAL-REVIEW.md` without noting that it preserves the frozen Rev 7 pre-Step-1 review (`REVISE` prior to Step 1 closure) rather than Rev 8.
  - `README.md:16` carries leftover Rev 2/Rev 7 phrasing ("This review did not inspect the live host or change it") inside a Step 1 closure status line.
- **Consequence:** Step 2 execution order can be misread between Gate A (`D1`) and `D6`, and `FINAL-REVIEW.md`'s older `REVISE` header can be mistaken for a post-Step-1 verdict.
- **Smallest correction:** Align `IMPLEMENTATION.md:7` with `Gate A (D1)` before `Gate B (D3–D7)` (keeping `D10` brought forward), add "Signing needs no network access" to `IMPLEMENTATION.md:75`, label `FINAL-REVIEW.md` links in `README.md:10` and `IMPLEMENTATION.md:9` as the Rev 7 pre-Step-1 record, and replace "This review did not inspect..." in `README.md:16` with "Documentation review only; no live host inspection or change occurred."

---

## Disposition Table

| ID | Priority | Target Docs | Test IDs | Summary |
| :--- | :--- | :--- | :--- | :--- |
| `S7` | `must_fix` | `README.md:94–101, 112` | `T02`, `T05`, `T07`, `T12` | Enforce gateway session per HTTP request & WS upgrade, ignore `?auth=`, ban remembered MFA, server-side logout/revocation, strip gateway cookies |
| `M3` | `must_fix` | `README.md:94–101` | `T02`, `T05`, `T07`, `T13` | Require fail-closed inbound forwarding validation, local loopback HTTPS recovery listener, and offline `T13` recovery MFA policy |
| `S7-CAP` | `must_fix` | `README.md:103, 324` | `T02`, `T05`, `T12` | Reject passive `25+5` caps unless active teardown meets `T12` (`<=1m`); remove vendor `[caddy-stream]` link |
| `R8-OPS` | `must_fix` | `README.md:141, 191, 217–245` | `T02`, `T12`, `T13`, `T14`, `T15` | Align account checks, `T02` active test, phone guide, emergency cut-off, and backup/restore with two auth layers |
| `S8` | `should_fix` | `README.md:50, 56`, `IMPLEMENTATION.md:79` | `T15` | Record accepted `S8` boundary under `D10`/`Q7` instead of leaving "guest scope" open |
| `R8-EVID` | `should_fix` | `README.md:112, 280–290` | `T02`, `T05`, `T12` | Tighten 5 `Rev 8 session evidence` citations and note DB-persisted `LoginCookieEncryptionKey` for `?auth=` |
| `R8-SYNC` | `should_fix` | `README.md:10, 16`, `IMPLEMENTATION.md:7, 9, 75` | `T01`, `T08` | Fix Gate A (`D1`) before `D6` ordering, `M4` offline signing parity, Rev 7 label for `FINAL-REVIEW.md`, and `README.md:16` wording |

---

## Verification Basis

- **Repository basis:** `remote-admin-review`, PR `#6` (`rev8-step1-decisions`), commit `4e66a7a` vs `main` (`db9f838`).
- **Source packages inspected statically:** `meshcentral@1.3.2` (matching `Ylianst/MeshCentral@7d16cbafae07aebb6b0519b2df0c9e2544c3c419`) and `cookie-session@2.1.1`.
- **Execution scope:** Read-only documentation and upstream package source inspection; no live host, Tailscale, firewall or service state was inspected or modified.
