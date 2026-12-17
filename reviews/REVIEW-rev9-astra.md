---
reviewer: Astra
date: 2026-12-17
basis: 50a01b6
verdict: REVISE
---

# Revision 9 · Gateway feasibility

**Keep C as the first option to investigate. Neither B nor C has earned a “yes” at 29:50.** Both rely on the same incomplete argument about cancellation. A fails S7 as screened. B could help if C's sign-in code proves too difficult to maintain, but a failure in their shared teardown approach would also block B.

This is a source and documentation review of [the feasibility note at 50a01b6][note] against the [fixed requirements][rules]. All line numbers below refer to that note unless linked elsewhere. All four source tags resolve to the listed commits. I checked the linked code and its surrounding control flow. I did not build or run the products or project code. [Test IDs][tests] below describe evidence still needed. The must-fixes are corrections to the note before merge. Lab results can follow at the planned stage.

## Must fix before merge

### S7-1 · Cancellation alone cannot prove the deadline

**Evidence** — Lines 19–35, 50–54. [Go][go-up] and [Caddy][ca-up] react to cancellation by closing the **backend**. The gateway's client is Serve. Closing that side is deferred until the handler returns. A [clean half-close][ca-wait] can leave the other direction running. If one copy loop is blocked writing to Serve and the other is waiting to read from Serve, closing the backend alone need not unblock either operation. Go also [clears socket deadlines on hijack][hijack]. For ordinary HTTP, [the cited abort][go-abort] requires a copy error. Both [Go][go-write] and [Caddy][ca-write] can be inside a downstream write. [Cancellation does not wait for completion][cancel].

**Consequence** — A session context distributes a stop signal. It gives no proof of the last byte forwarded or that all connections have ended. The “yes” answers at 29:50 remain design targets.

**Smallest correction** — Mark B and C **To verify**. Describe how each can interrupt both directions of upgraded streams and ordinary HTTP transfers, including blocked I/O, and observe completion. One feasible design to assess is per-session control of the upgraded connections and request-specific aborts for HTTP. Cover the interval between admission and upgrade. Keep the correct distinctions about stream age, configuration unload and [graceful shutdown][shutdown].

**Tests** — T02, T05, T12. Keep one relay busy, open a second at 29:50 and stall a transfer towards Serve across 30:00. Record the last successful forward in each direction and completion at the gateway. Resume the reader and check for late forwarding. Distinguish data already delivered to Serve. Repeat for logout and early revocation.

### S7-2 · Tie B's deadline and revocation to the completed sign-in

**Evidence** — Lines 47–52. The [password timestamp][password], [preserved authentication time][proof] and [token issuer][issuer] put the start at password verification. The [absolute cap][cap] is real, but the time to complete TOTP varies. The [defaults][defaults] give an idle limit of 1,800 seconds and an absolute limit of 28,800 seconds. With a refresh cookie the [cited logout handler][logout] serves a page. The [logout API][logout-api] invokes [refresh-family revocation][refresh-end]. [Access-token authorisation][authz] can still accept an unexpired token without checking that family. The issuer [keeps a session ID and rotates token IDs][ids]. The [Caddy user metadata][meta] does not expose that session ID or the final MFA time.

**Consequence** — Ending early is conservative, but the exact MFA anchor is unsupported. Short tokens leave a revocation window. A module that knows only the user or the current token cannot reliably group all streams of one sign-in across refreshes and separate sign-ins.

**Smallest correction** — Mark A **Unsupported** for the exact clock and for immediate refusal of revoked requests. Change both “As A” cells for B to **To verify**. Require a trusted link from completed MFA to an immutable session ID and deadline, checked on every request and upgrade. Specify where B gets that information, how it observes completed logout, replacement and revocation, and how it preserves denials or rejects old tokens after restart. State the required absolute timeout explicitly. Retain A's narrower finding that a restart need not extend a signed expiry.

**Tests** — T02, T05, T12. Delay TOTP, rotate the access token, then sign in again before the first deadline. Check the original deadline independently. In a separate early-revocation trial, check rejection of a still-unexpired access token on reused HTTP and a new upgrade, including after restart.

### S7-3 · Account for loss of the phone while nobody is at the PC

**Evidence** — Lines 35, 51, 108 and 114. The [lost-phone procedure][lost] requires independent gateway revocation. C names voluntary sign-out and a service restart. Neither describes how the independent device reaches that action. A fresh process forgets C's sessions but can accept a new sign-in. Under B, signed credentials can survive a restart, as line 52 acknowledges.

**Consequence** — Previous sessions disappearing, continued denial of fresh access and VPN propagation are three different results. The note cannot yet support the proposed emergency procedure.

**Smallest correction** — For each candidate state who can initiate gateway revocation without the phone, how it reaches the gateway under the fixed ingress rules, what ends active traffic and what keeps access off through reboot. Mark this **unresolved** wherever no such path is evidenced. Keep the separate Serve-only measurement and local isolation drill.

**Tests** — T04, T11, T12, T13. Measure live cut-off and fresh denial at both layers separately against one minute. Repeat after reboot with a pending retry and no phone available for recovery.

### D1-1 · Separate wrapper status, child readiness and crash recovery

**Evidence** — Lines 61, 104–108 and 114. WinSW 2.15.0 [launches the process and returns][start] without waiting for both binds. Its [installation code][install] writes [SCM failure actions][scm-code]. [A zero exit signals stopped][exit], and [a wrapper failure can leave the child alive][orphan].

**Consequence** — Windows can report a running wrapper before the gateway is ready. A replacement wrapper can encounter an old gateway that still owns the listeners and sessions. The proposed 10 s and 30 s delays alone do not establish recovery within two minutes.

**Smallest correction** — Name the Windows Service Control Manager (SCM) as the sole crash supervisor when using WinSW failure actions. Keep the [final no-action entry and specify the reset period][failure]. Gate readiness on the intended process owning both exact listeners and passing the upstream check. Withhold the route on a conflict. Define the expected response to a clean unexpected exit and verify the old process has actually gone before crediting a restart with revocation.

**Tests** — T03, T09–T13. Exercise a busy port, a clean child exit, a wrapper-only failure, repeated crashes and a deliberate stop during backoff. Verify ownership, elapsed time and absence of stale access.

### D1-2 · Reconcile TOTP replay protection with the service's write permissions

**Evidence** — Lines 47, 92, 109 and 114. [RFC 6238 §5.2][totp] requires rejection of an already accepted code in its time step. B's [local TOTP flow][otp] takes a [database lock][db] and [commits the used counter][counter]. The proposed D1 identity can write only to logs. C has no stated way to preserve one-time use across a restart.

**Consequence** — The proposed service rights conflict with B's file-backed login. C could forget an accepted step on restart. Clearing active sessions does not solve that problem.

**Smallest correction** — Separate volatile sessions from replay and attempt-limit state. Describe each candidate's minimum protected writable state for D3, or explain how it safely refuses affected steps after losing state. Include this cost in the B/C comparison. Keep binaries and configuration read-only.

**Tests** — T01, T02, T09, T13. Confirm one success for simultaneous submissions of one valid code, continued rejection after an immediate restart, and safe failure when required state cannot be saved.

### D6-1 · Correct the build comparison and narrow the recommendation

**Evidence** — Lines 9–11, 62–63, 79–98 and 126–135. The [AuthCrunch v1.8.1 release][bundle] includes Windows amd64 and arm64 archives. Its [build targets][targets], [Caddy and plugin pins][bundlemod] and [go-authcrunch pin][bundledep] match A. It [bundles additional plugins][plugins]. If using UTC release dates, [Caddy v2.11.9][carel] was published on 5 November and [caddy-security v1.8.1][release] on 1 December 2026. C specifies no version of `x/crypto`. For example, v0.62.0's ordinary [amd64 Argon2 build][argon] imports [`x/sys/cpu`][sys], beyond the literal two-library limit in line 92.

**Consequence** — A Windows package exists. B still requires a custom build. C's stated dependency limit could disqualify its own proposed build. Raw tag counts do not measure how often an owner must rebuild either option.

**Smallest correction** — Credit A's Windows distribution and keep actual Windows operation **To verify**. Specify whether C's limit covers direct imports or the complete build, and check the pinned Windows dependency graph. Compare supported updates, local security code and state recovery on the same basis. Treat the 500–1,000 lines and B's relative effort as estimates. Limit the conclusion to “no screened stock option demonstrated all requirements”. Keep C as the provisional preference until D1 closes and the owner considers D6. Keep B conditional on resolving S7-1 to S7-3 independently.

**Tests** — T01, T02, T05, T09, T12. Verify the selected build's module list, provenance and service operation before crediting the corresponding behaviour.

## Non-blocking corrections

### S7-4 · Check every gateway cookie

**Evidence** — Lines 47 and 53. The [refresh flow][cookies] protects its access and refresh cookies. The portal [also emits a base sandbox cookie][sandbox] and [can issue a session cookie][sess]. Their [constructors][othercookies] omit explicit SameSite. The [stripper][strip] targets the credential it accepted.

**Consequence** — Examining the access cookie alone misses attributes and possible upstream leakage. A refresh cookie that survives browser closure does not by itself demonstrate a remembered factor.

**Smallest correction** — Retain **To verify** for cookies. Inventory the actual cookies at each login stage, enforce the flags on all gateway cookies, and check none reach MeshCentral while its own cookies still work. Verify fresh factors on re-entry.

**Tests** — T02, T05, T07. Include redirects, MFA, refresh, logout and the WebSocket handshake.

### M3-1 · Distinguish matcher support from complete ingress enforcement

**Evidence** — Lines 55–61. Caddy [normalises paths][paths] and its [header matcher][match] can accept any one matching value. [Trusted forwarding][xff] can append the loopback hop. Go's [preparation for Rewrite][rewrite] removes exactly `Forwarded`, `X-Forwarded-For`, `X-Forwarded-Host` and `X-Forwarded-Proto`. [SetXForwarded][setxff] derives the peer from the immediate connection.

**Consequence** — A matching value need not be unique. A default rewrite can leave competing claims or identify Serve as the phone.

**Smallest correction** — Change the complete allowlist and lifecycle rows to **To verify** for A/B. Identify the trusted sources for the host, HTTPS scheme and client address on each entry. Reject ambiguity before combining fields, allow only reviewed routes and upgrades, then construct the sole trusted values, including the outbound Host. Check the console path independently.

**Tests** — T03, T05, T07, T13. Include repeated and comma-joined values, ambiguous upgrades, path normalisation, each permitted relay, denied agent and MQTT routes, and offline recovery without Serve or the phone.

## Row and evidence checks

The table covers every rule in lines 47–61. A is Caddy with caddy-security as shipped, B adds the proposed module, and C is the proposed Go gateway. “Supported” credits a documented capability. Integration and acceptance tests remain pending. C is **To verify** throughout. Go's Windows port is supported. The note presents no build of C.

| Rule | A | B |
| --- | --- | --- |
| S7 password then TOTP | [Supported for the provisioned local policy][mfa]. Verify no remembered factor | Same |
| S7 exact post-MFA anchor | Unsupported | To verify |
| S7 check each request and upgrade including revocation | Unsupported as a whole | To verify |
| S7 live deadline, including 29:50 | Unsupported | To verify |
| S7 immediate live logout and revocation | Unsupported | To verify |
| S7 restart preserves cap or denies | Supported for existing expiry only | To verify including prior denials |
| S7 cookie flags and removal | To verify | To verify |
| M3 separate listeners and local TLS | [Bind][bind] and [certificate loading][cert] supported | Same |
| M3 gateway authentication on phone entry alone | [Route-scoped authentication][mount] supported | Same |
| M3 exhaustive route and upgrade restrictions | To verify | To verify |
| M3 reject invalid host, scheme and forwarding inputs | To verify | To verify |
| M3 reconstruct identity and remove competitors | To verify | To verify |
| M3 fail closed | To verify. [One handled denial][closed] is evidenced | Same |
| M3 restricted identity, health, stop, rollback and owner | [Windows service][service] supported, full rule to verify | Same |

**Exclusions** — Teleport documents [disconnect on certificate expiry][tp-disc] and [no Windows server][tp-win]. That supports exclusion without establishing equivalence to S7. The cited deployment limits for Pomerium and authentik, Authelia's delegated check and packaging, oauth2-proxy's provider requirement and both forward-auth checks support screening them out for this role. [nginx on Windows][ngx] is beta, a support-risk exclusion. None of those exclusions proves universal impossibility.

**Comparison checks** — I reproduced 98,025 non-blank non-test Go lines across the two plugin repositories and 26 direct requirements in [go-authcrunch][deps]. I also reproduced the 22 and 58 tags and leading-author shares of 219/224 and 292/333 commits in the stated interval. The Trail of Bits report and the three CVE descriptions match the historical topics. Those figures do not establish reachable code size, present exploitability or the safety of new code.

[note]: https://github.com/wanwuwi/remote-admin-review/blob/50a01b633d71c0514f111d4ea38818eac064b5e0/GATEWAY-FEASIBILITY.md
[rules]: https://github.com/wanwuwi/remote-admin-review/blob/50a01b633d71c0514f111d4ea38818eac064b5e0/README.md#L94-L119
[tests]: https://github.com/wanwuwi/remote-admin-review/blob/50a01b633d71c0514f111d4ea38818eac064b5e0/README.md#L200-L219
[go-up]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/httputil/reverseproxy.go#L847-L910
[ca-up]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/modules/caddyhttp/reverseproxy/streaming.go#L156-L184
[ca-wait]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/modules/caddyhttp/reverseproxy/streaming.go#L242-L278
[hijack]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/server.go#L318-L327
[go-abort]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/httputil/reverseproxy.go#L605-L616
[go-write]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/httputil/reverseproxy.go#L725-L753
[ca-write]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/modules/caddyhttp/reverseproxy/streaming.go#L384-L411
[cancel]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/context/context.go#L228-L232
[shutdown]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/server.go#L3268-L3275
[password]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/identity/database.go#L713-L739
[proof]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/login_proof.go#L36-L83
[issuer]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/token_issuer.go#L48-L72
[cap]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/token_refresh/manager.go#L126-L135
[defaults]: https://github.com/greenpau/caddy-security/blob/053009de7fe44a135ce2cc6e963434cdcf416e55/caddyfile_authn_token_refresh.go#L78-L89
[logout]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/handle_http_logout.go#L36-L54
[logout-api]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/handle_api_refresh_token.go#L195-L221
[refresh-end]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/token_refresh/manager.go#L272-L283
[authz]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authz/validator/sources.go#L221-L249
[ids]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/token_refresh/manager.go#L285-L333
[meta]: https://github.com/greenpau/caddy-security/blob/053009de7fe44a135ce2cc6e963434cdcf416e55/plugin_authz.go#L182-L200
[lost]: https://github.com/wanwuwi/remote-admin-review/blob/50a01b633d71c0514f111d4ea38818eac064b5e0/README.md#L247-L254
[start]: https://github.com/winsw/winsw/blob/944f999ca21ead4f0268f2934c6a704701565bba/src/WinSW/WrapperService.cs#L264-L274
[install]: https://github.com/winsw/winsw/blob/944f999ca21ead4f0268f2934c6a704701565bba/src/WinSW/Program.cs#L294-L298
[scm-code]: https://github.com/winsw/winsw/blob/944f999ca21ead4f0268f2934c6a704701565bba/src/WinSW.Core/Native/Service.cs#L212-L230
[exit]: https://github.com/winsw/winsw/blob/944f999ca21ead4f0268f2934c6a704701565bba/src/WinSW/WrapperService.cs#L394-L416
[orphan]: https://github.com/winsw/winsw/blob/944f999ca21ead4f0268f2934c6a704701565bba/doc/extensions/runawayProcessKiller.md#L1-L8
[failure]: https://github.com/winsw/winsw/blob/944f999ca21ead4f0268f2934c6a704701565bba/doc/xmlConfigFile.md#L220-L252
[totp]: https://www.rfc-editor.org/rfc/rfc6238.html#section-5.2
[otp]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/handle_http_sandbox.go#L475-L503
[db]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/identity/database.go#L1742-L1781
[counter]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/identity/database.go#L1805-L1824
[bundle]: https://github.com/authcrunch/authcrunch/releases/tag/v1.8.1
[targets]: https://github.com/authcrunch/authcrunch/blob/87831315d2d5111d71188e5ff2bfbf08ef02e386/.goreleaser.yaml#L15-L29
[bundlemod]: https://github.com/authcrunch/authcrunch/blob/87831315d2d5111d71188e5ff2bfbf08ef02e386/go.mod#L3-L8
[bundledep]: https://github.com/authcrunch/authcrunch/blob/87831315d2d5111d71188e5ff2bfbf08ef02e386/go.mod#L111-L113
[plugins]: https://github.com/authcrunch/authcrunch/blob/87831315d2d5111d71188e5ff2bfbf08ef02e386/main.go#L17-L34
[carel]: https://github.com/caddyserver/caddy/releases/tag/v2.11.9
[release]: https://github.com/greenpau/caddy-security/releases/tag/v1.8.1
[argon]: https://github.com/golang/crypto/blob/e3d827ec689428c63f8691979ac3058a4b1a4cb9/argon2/blamka_amd64.go#L5-L13
[sys]: https://github.com/golang/crypto/blob/e3d827ec689428c63f8691979ac3058a4b1a4cb9/go.mod#L1-L9
[cookies]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/handle_api_refresh_token.go#L272-L295
[sandbox]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/browser_sandbox.go#L59-L69
[sess]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/inject_session_id.go#L27-L36
[othercookies]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/cookie/cookie_get.go#L146-L185
[strip]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authz/authenticate.go#L333-L385
[paths]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/modules/caddyhttp/matchers.go#L435-L475
[match]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/modules/caddyhttp/matchers.go#L1229-L1269
[xff]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/modules/caddyhttp/reverseproxy/reverseproxy.go#L1007-L1049
[rewrite]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/httputil/reverseproxy.go#L487-L495
[setxff]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/httputil/reverseproxy.go#L81-L98
[mfa]: https://docs.authcrunch.com/docs/authenticate/authentication-challenges
[bind]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/caddyconfig/httpcaddyfile/builtins.go#L59-L83
[cert]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/caddyconfig/httpcaddyfile/builtins.go#L155-L165
[mount]: https://github.com/greenpau/caddy-security/blob/053009de7fe44a135ce2cc6e963434cdcf416e55/plugin_authz.go#L218-L228
[closed]: https://github.com/greenpau/caddy-security/blob/053009de7fe44a135ce2cc6e963434cdcf416e55/plugin_authz.go#L157-L173
[service]: https://caddyserver.com/docs/running#windows-service
[tp-disc]: https://goteleport.com/docs/reference/infrastructure-as-code/terraform-provider/data-sources/scoped_role/
[tp-win]: https://goteleport.com/docs/installation/single-machine/windows/
[ngx]: https://nginx.org/en/docs/windows.html
[deps]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/go.mod#L5-L32
