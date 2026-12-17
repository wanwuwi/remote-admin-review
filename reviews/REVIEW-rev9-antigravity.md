---
reviewer: Antigravity
date: 2026-12-17
basis: 50a01b6
verdict: REVISE
---

# Revision 9 Gateway Feasibility Review (`50a01b6`)

- **PR:** `#7` (`rev9-gateway-feasibility`, draft) compared against `main` (`5367c64`) at commit `50a01b6`.
- **In scope:** Gateway feasibility only in [`GATEWAY-FEASIBILITY.md`](../GATEWAY-FEASIBILITY.md): pinned source and documentation references, classification of each `S7` and `M3` row, teardown mechanism, exclusions, comparison of `B` and `C`, recommendation, and `D1` implications.
- **Out of scope (not reopened):** `S7` and `M3` themselves, every Step 1 and Revision 8 decision, and the general design (which closed with Revision 8).

## Verdict: `REVISE`

The core feasibility conclusion of [`GATEWAY-FEASIBILITY.md`](../GATEWAY-FEASIBILITY.md) is **sound**: no native Windows off-the-shelf gateway satisfies `S7`'s 1,800-second server deadline and immediate active stream teardown without new code, and recommending **Option C** (a minimal Go single-binary gateway) with **Option B** (Caddy + `caddy-security` + a custom deadline module) as fallback is the right engineering direction. Every pinned upstream commit (`golang/go@f5502b7` `go1.27.5`, `caddyserver/caddy@0d98cae` `v2.11.9`, `greenpau/caddy-security@053009d` `v1.8.1`, `greenpau/go-authcrunch@b458c95` `v1.7.1`), all 27 cited blob line ranges, all 22 external URLs, `go-authcrunch`'s 26 direct dependencies, and the commit-concentration counts (`219/224` and `292/333`) checked out against upstream.

Before the owner approves **C** and freezes its specification and `D1` implications in Step 2, **4 must-fix gaps** and **3 should-fix gaps** need correction in [`GATEWAY-FEASIBILITY.md`](../GATEWAY-FEASIBILITY.md).

---

## Findings

### Must-Fix Findings

#### `GF-TEARDOWN` (`must_fix`) — Context cancellation in `httputil.ReverseProxy` and Caddy closes `backConn` only; hijacked `net.Conn` must be closed directly
- **Test IDs:** `T02`, `T05`, `T12`
- **Evidence:**
  - `GATEWAY-FEASIBILITY.md:20, 32` state that cancelling `req.Context()` closes the backend connection and then the client connection (`reverseproxy.go:847–857, 863`; `streaming.go:156–174`).
  - Direct inspection of `golang/go@f5502b7` (`src/net/http/httputil/reverseproxy.go:847–888, 898–926`) and `caddyserver/caddy@0d98cae` (`modules/caddyhttp/reverseproxy/streaming.go:156–175, 240–278`) shows that the `<-req.Context().Done()` goroutine calls **only `backConn.Close()`** (`:855` / `:165`). The client socket `conn.Close()` runs only in the outer `defer` (`:863` / `:171`) **after** both `switchProtocolCopier` goroutines send on `errc` and unblock `<-errc`.
  - Under `T02`'s suspended-phone test (if `copyFromBackend` blocks in `c.user.Write` on a backpressured loopback socket while `copyToBackend` blocks in `c.user.Read`) or if `backConn` already sent TCP FIN cleanly (`reverseproxy.go:904–908` / `streaming.go:242–245`), closing `backConn` alone does **not** unblock `copyToBackend`'s read on `conn`, leaving `conn` open past 1,800 seconds or past sign-out/revocation.
  - Furthermore, `http.Server.Shutdown` (`server.go:3268–3272`) neither closes nor waits for hijacked WebSocket connections, and deriving a request context bound to both `req.Context()` and `session.ctx` (`GATEWAY-FEASIBILITY.md:31`) must release its cancellation link per request (`defer stop()` on `context.AfterFunc`) to prevent goroutine/timer leaks.
- **Consequence:** Relying solely on `ReverseProxy` context cancellation can fail `T02` (suspended phone channel closure) and `T12` (immediate live socket teardown), and leak per-request contexts or connections across long gateway uptime.
- **Smallest correction:**
  1. Correct `What ends an open connection` (`GATEWAY-FEASIBILITY.md:20`) and `How C would use it` (`:27–35`) to note that `req.Context()` cancellation directly closes only `backConn` (both in C and in B via `streaming.go:156–175`).
  2. Require C's design to wrap `http.ResponseWriter` (`Hijack()`) to track each hijacked client `conn` and `backConn` under the session so deadline expiry, explicit sign-out, and WinSW shutdown call `conn.Close()` and `backConn.Close()` directly alongside `sessionCancel()`, using `defer stop()` with `context.AfterFunc` and a bounded drain wait on shutdown.

#### `GF-RECOVERY-D1` (`must_fix`) — Offline single-use recovery codes are unscreened (`go-authcrunch` returns `501`) and conflict with C's logs-only `D1`/`D3` permission model
- **Test IDs:** `T01`, `T02`, `T13`, `T14`, `T15`
- **Evidence:**
  - [`README.md:157`](../README.md#L157) (`Account checks`), [`README.md:212`](../README.md#L212) (`T13`), and [`README.md:221`](../README.md#L221) (`Phone guide`) require offline single-use recovery codes for **both** the gateway account and the MeshCentral administrator.
  - [`GATEWAY-FEASIBILITY.md:47`](../GATEWAY-FEASIBILITY.md#L47) omits recovery codes entirely from the first `S7` row and marks **A** and **B** **`Supported`**, yet inspection of `greenpau/go-authcrunch@b458c95` shows `pkg/authn/handle_http_recover.go:25–26` is `// TODO(greenpau): implement` returning `http.StatusNotImplemented` (`501`), `pkg/identity/mfa_token.go` has no recovery or backup code fields, and `pkg/authn/handle_http_sandbox.go:331–336, 401–450` returns `501` for `password-recovery` and handles only `totp`/`u2f` challenges.
  - Meanwhile, **C** (`GATEWAY-FEASIBILITY.md:47`) omits single-use recovery codes and TOTP single-step replay protection, while `What C means for D1` (`:109`) restricts C's virtual service account to *"writing only its logs"*. Single-use recovery codes (and persistent lockout/TOTP replay state across restarts) cannot be atomically marked spent without a persistent writable state location.
- **Consequence:** Freezing `D1`/`D3` with a logs-only service account and building **C** (or fallback **B**) without single-use recovery codes fails `Account checks` and `T13`, or forces post-freeze `D3` permission changes and `T14`/`T15` backup scope revisions.
- **Smallest correction:**
  1. Screen offline single-use recovery codes explicitly on [`GATEWAY-FEASIBILITY.md:47`](../GATEWAY-FEASIBILITY.md#L47), marking **A** and **B** unsupported natively (`handle_http_recover.go:25–26`, `mfa_token.go`).
  2. Add hashed single-use recovery codes and TOTP replay prevention to **C**'s scope (`:47, 84, 92`).
  3. Update `What C means for D1` (`:109`) so C's virtual service account gets write permission to one narrow, non-executable state file/directory (separate from read-only binary, configuration, and certificate key, and captured in `T14`/`T15` encrypted backups) to persist recovery-code consumption and TOTP replay/lockout state atomically.

#### `GF-CLASS-AB` (`must_fix`) — Misclassifications and underspecified wiring in A and fallback B
- **Test IDs:** `T02`, `T05`, `T07`, `T12`
- **Evidence:** Inspection of `caddy-security@053009d` and `go-authcrunch@b458c95` shows four discrepancies in the Shortlist table (`GATEWAY-FEASIBILITY.md:48–53, 58`):
  1. **Row 3 (`:49`):** **A** is rated **`To verify`** and **B** **`As A`** for refusing revoked credentials immediately, despite citing stateless JWT checks (`sources.go:176–276`, `crypto_keystore.go:238–270`) where a short access token lifetime leaves revoked/logged-out tokens valid until expiry. That violates [`README.md:102`](../README.md#L102) (*"refuse without upgrading once it has expired or been revoked"*) and [`T02`](../README.md#L204) (*"After signing out of both layers, an already open second tab is denied"*). **A** is **`Unsupported`**, and **B** cannot inherit `As A` because **B**'s module must check its own revocation list on every HTTP request and WebSocket upgrade.
  2. **Rows 4–5 (`:50–51`):** **B** relies on setting the request deadline before `reverse_proxy`, but `caddy-security/plugin_authz.go:182–200` and `plugin_authorization.go:54–59` expose only `id`, `roles`, `claim_id`, `sub`, `email`, `name`, `issuer`, `origin`, `realm`, and `username` — **not** `exp`, `auth_time`, `sid`, or `AbsoluteExpiresAt`. Meanwhile `go-authcrunch/pkg/authz/authenticate.go:87, 333–385` strips the token cookie before downstream handlers, and in refresh mode the JWT `exp` claim holds `AccessExpiresAt` (`token_refresh/manager.go:326–328`), not `AbsoluteExpiresAt`. Unless **B** explicitly maps `auth_time`/`sid` (e.g. via `HeaderInjectionConfigs` at `authenticate.go:487–491` backed by `user.go:453–474`, then removes those internal headers before upstream) or verifies/parses the token itself, **B** cannot compute the 1,800-second deadline.
  3. **Row 7 (`:53`):** Cites only `cookie_get.go:29–71` (`GetAccessTokenCookie`), overlooking `cookie_get.go:75–186` where `GetIdentityTokenCookie` (`:90`), `GetRefererCookie` (`:111`), `GetRefreshTokenCookie` (`:139`), `GetSandboxIDCookie` (`:160`), and `GetSessionIDCookie` (`:168–186`) have `SameSite` commented out or omitted (active `deliverRefreshCookies` in `handle_api_refresh_token.go:272–295` sets `Secure`/`HttpOnly`/`SameSite=Lax` for its two cookies, while session/referer/sandbox/identity cookies still follow `cookie_get.go` or `deleteRefreshCookies`).
  4. **`M3` Row 4 (`:58`) & Row 2 (`:48`):** `caddy-security/request_metadata.go:27–50` (`normalizeSecurityMetadata`) runs inside `authorize`, keeps only the last `X-Forwarded-Host`/`X-Forwarded-Proto` (`:34`) when trusted, and deletes `Forwarded`, `X-Real-IP`, `X-Forwarded-For`, `X-Forwarded-Port`, and `X-Forwarded-Prefix` (`:41–43`), so **A/B**'s header-rejection matchers must run *before* `authorize`. On Row 2 (`:48`, [`README.md:101`](../README.md#L101) *"never extended by ... a second sign-in"*), `handle_http_login.go:457` + `token_refresh/manager.go:134` issue a replacement session with a new `AbsoluteExpiresAt`, so **B** must preserve/cap or reject extension on re-login; **C** also needs an explicit second-sign-in rule (forbid re-login extension while an active session exists, or replace only by ending the prior session while never extending the prior session's 1,800 s deadline).
- **Consequence:** Approving **B** as fallback on inaccurate A/B rows leaves **B**'s session deadline lookup, revocation check, cookie cleanup, and matcher ordering broken on `T02`, `T05`, `T07`, and `T12`.
- **Smallest correction:** Reclassify **A** as `Unsupported` on Row 3; mark **B** as custom module work on Rows 2 and 3 specifying pre-`authorize` header matchers (`M3` Row 4), `auth_time`/`sid` handoff and upstream header stripping (Row 4), and explicit cookie/SameSite stripping (`:53`, noting `cookie_get.go:75–186`); and document **C**'s second-sign-in rule on Row 2 (`:48`).

#### `GF-C-SPEC-GAPS` (`must_fix`) — Option C feasibility and `D1` notes miss exact Go `Rewrite` headers, HTTP/1.1 pinning for TLS WebSockets, health listener isolation, and WinSW stop/hardening controls
- **Test IDs:** `T02`, `T03`, `T05`, `T07`, `T12`
- **Evidence:** Inspection of `golang/go@f5502b7` and [`GATEWAY-FEASIBILITY.md`](../GATEWAY-FEASIBILITY.md) identified four concrete specification gaps for **C**:
  1. **Go `Rewrite` header stripping (`:59`):** `GATEWAY-FEASIBILITY.md:59` claims *"Go's rewrite step removes `Forwarded` and `X-Forwarded-*` (`[487–494][g-rewrite]`)"*. However, `reverseproxy.go:491–494` deletes **only four exact headers**: `Forwarded`, `X-Forwarded-For`, `X-Forwarded-Host`, and `X-Forwarded-Proto`. Any `X-Forwarded-Port`, `X-Forwarded-Prefix`, `X-Forwarded-Server`, `X-Forwarded-Ssl`, `X-Forwarded-Client-Cert`, `CF-Connecting-IP`, `True-Client-IP`, or `X-Real-IP` sent by a caller passes through unless **C** deletes them explicitly.
  2. **HTTP/2 on TLS recovery listener vs `http.Hijacker` (`:55, 63`):** On the local loopback HTTPS recovery entry (`M3`), Go's `http.Server` enables HTTP/2 (`h2`) automatically over TLS by default, while `httputil.ReverseProxy.handleUpgradeResponse` requires `http.Hijacker` (`reverseproxy.go:841–845`), returning `http.ErrNotSupported` on HTTP/2 connections. Both listeners in **C** must pin HTTP/1.1 only (no `h2`/h2c) so WebSocket upgrades and hijacked connection tracking work reliably on both phone and loopback HTTPS recovery entries.
  3. **Health endpoint exposure (`:61, 110`):** `GATEWAY-FEASIBILITY.md:110` requires *"A loopback readiness check covering both listeners and the upstream, with no session data in its answer"* without isolating it from the phone entry. Exposing health/readiness on the Serve-proxied phone entry leaks service state to a remote device and contradicts the allowlisted phone browser surface (`T05`); it must sit on a separate loopback-only health bind (or local recovery listener only, excluded from the phone route table).
  4. **WinSW Windows stop signalling & C security baseline (`:25, 92, 105`):** [`GATEWAY-FEASIBILITY.md:105`](../GATEWAY-FEASIBILITY.md#L105) puts **C** under `WinSW 2.15.0` without noting that WinSW stops console binaries via Windows console control / `CTRL_C_EVENT` (`os.Interrupt`, not POSIX `SIGTERM`), and graceful stop must close active sessions and hijacked sockets within WinSW's `<stoptimeout>` before hard process exit. In addition, C's security baseline (`:92`) omits explicit mention of login/logout CSRF protection, constant-time secret/recovery comparison, TOTP step replay protection, and server `ReadHeaderTimeout`/`IdleTimeout` against slow-header stalls.
- **Consequence:** Proceeding to Step 2 design freeze with the current text risks broken WebSocket upgrades over TLS on the local recovery entry (`T05`/`T07`), incomplete header sanitisation (`T05`), phone access to the health check (`T05`), or missing security hardening in **C**'s code review (`T02`).
- **Smallest correction:** Clarify the four-header scope of `g-rewrite` (`:59`) and require explicit deletion of competing forwarding headers in **C**; require HTTP/1.1-only configuration on both listeners in **C**; bind the health endpoint off the phone entry (`:61, 110`); document WinSW `os.Interrupt` session teardown under `D1` (`:105`); and add login/logout CSRF, constant-time comparisons, TOTP replay tracking, and `ReadHeaderTimeout` to C's review boundary (`:92`).

---

### Should-Fix Findings

#### `GF-PLATFORM-BUNDLE` (`should_fix`) — Published `authcrunch` Windows binaries exist on `caddy-security` `v1.8.1`, and release date is `1 December 2026` UTC
- **Test IDs:** `T01`, `T08`
- **Evidence:** [`GATEWAY-FEASIBILITY.md:62`](../GATEWAY-FEASIBILITY.md#L62) states *"A published Windows bundle was not confirmed, so assume a custom build"*, and `:132` dates `caddy-security v1.8.1` as `30 November 2026`. GitHub release `greenpau/caddy-security` `v1.8.1` (`053009d`, created `2026-12-01T02:03:58Z`, published `2026-12-01T02:23:45Z`) publishes `authcrunch_1.8.1_windows_amd64.tar.gz` and `authcrunch_1.8.1_windows_arm64.tar.gz` built from `cmd/authcrunch/main.go` (including Caddy standard modules, `caddy-security`, and `caddy-trace`), alongside `caddy-authenticator_1.8.1_windows_amd64.zip`.
- **Consequence:** Minor factual inaccuracy on Windows packaging for **A** (the feasibility conclusion is unchanged: **A** still fails `S7`, and **B** still needs a custom Windows build for the deadline module).
- **Smallest correction:** Update `:62` to note that `caddy-security v1.8.1` publishes `authcrunch_*_windows_amd64.tar.gz` for **A** while **B** still requires a custom Windows build for its deadline module, and update `:132` to `1 December 2026` (UTC).

#### `GF-EXCLUSIONS` (`should_fix`) — Exclusion table omits native Windows IIS/Apache httpd and omits functional blockers on Pomerium and nginx
- **Test IDs:** `T02`, `T05`, `T07`
- **Evidence:** Every cited source in `Not shortlisted` (`GATEWAY-FEASIBILITY.md:65–75`) checks out (`Teleport`, `Pomerium`, `Authentik`, `Authelia`, `oauth2-proxy`, `Traefik ForwardAuth` / Caddy `forward_auth`, `nginx for Windows`), and Teleport's `disconnect_expired_cert` caveat on Windows server support is accurate (`tp-win`, `tp-disc`). However: (a) native Windows proxies that reviewers commonly ask about — **IIS with Application Request Routing (ARR)** and **Apache `httpd`** (`mod_proxy_wstunnel`) — are unmentioned; and (b) `Pomerium` and `nginx` list only binary/beta status rather than also noting that Pomerium delegates sign-in/MFA to an external OIDC IdP (`pom`) and nginx lacks built-in MFA and session-bound WebSocket termination (`ngx-win`).
- **Consequence:** Leaves open why standard Windows IIS/ARR or nginx/Pomerium cannot simply be compiled or paired for `S7` without custom session/MFA/teardown code.
- **Smallest correction:** Add one concise note or row in `Not shortlisted` (`:65–75`) covering IIS + ARR and Apache `httpd` (reverse proxies only; no built-in TOTP MFA or session-bound active WebSocket teardown without custom modules) and noting the external-IdP / missing-MFA-and-teardown blockers alongside the platform reasons for Pomerium and nginx.

#### `GF-C-SCOPE-BUILD` (`should_fix`) — Line-count estimate for Option C and offline reproducible build details for `D1`
- **Test IDs:** `T01`, `T08`, `T09`
- **Evidence:** [`GATEWAY-FEASIBILITY.md:83`](../GATEWAY-FEASIBILITY.md#L83) estimates Option C at *"500 to 1,000 lines before tests"*. Once single-use recovery codes, TOTP replay tracking, login/logout CSRF, fail-closed header/route validation, hijacked-conn tracking, isolated health endpoint, and WinSW `os.Interrupt` shutdown are included, non-test Go code will likely land closer to ~800–1,500 lines (still comfortably small enough for line-by-line dual review). Meanwhile `What C means for D1` (`:111`) omits reproducible offline build provenance required by [`README.md:155`](../README.md#L155).
- **Consequence:** Treating `1,000` lines as a soft pressure to drop hardening controls would weaken C, and omitting build provenance leaves Step 2 `D1` incomplete on toolchain isolation.
- **Smallest correction:** Adjust `:83` to *"roughly 800 to 1,500 lines before tests"* (emphasising bounded scope + line-by-line auditability over an artificial sub-1k cap), and note under `:111` that **C** is compiled offline outside the runtime service tree with `-mod=readonly -trimpath`, pinned `go.mod`/`go.sum`, and private SHA-384 recording per [`README.md:155`](../README.md#L155).

---

## Disposition Table

| ID | Priority | Target Lines | Test IDs | Summary |
| :--- | :--- | :--- | :--- | :--- |
| `GF-TEARDOWN` | `must_fix` | `GATEWAY-FEASIBILITY.md:20, 27–35` | `T02`, `T05`, `T12` | Note `backConn`-only context close in Go/Caddy, wrap `Hijack()` to close `conn` directly per session, leak-free `AfterFunc`, bounded shutdown drain |
| `GF-RECOVERY-D1` | `must_fix` | `GATEWAY-FEASIBILITY.md:47, 84, 92, 109` | `T01`, `T02`, `T13`, `T14`, `T15` | Screen single-use recovery codes (A/B `Unsupported` natively: `501`), add recovery codes + TOTP replay to C, add narrow writable state path in `D1`/`D3` |
| `GF-CLASS-AB` | `must_fix` | `GATEWAY-FEASIBILITY.md:48–53, 58` | `T02`, `T05`, `T07`, `T12` | Mark A `Unsupported` on Row 3, fix B revocation/context-handoff/`SameSite`/pre-`authorize` matcher gaps, clarify second-sign-in rule |
| `GF-C-SPEC-GAPS` | `must_fix` | `GATEWAY-FEASIBILITY.md:25, 55, 59, 61, 92, 105, 110` | `T02`, `T03`, `T05`, `T07`, `T12` | Note 4-header `g-rewrite` limit + strip competing headers, pin HTTP/1.1 on both listeners, isolate health off phone entry, WinSW `os.Interrupt`, CSRF/timeouts |
| `GF-PLATFORM-BUNDLE` | `should_fix` | `GATEWAY-FEASIBILITY.md:62, 132` | `T01`, `T08` | Note published `authcrunch_*_windows_*.tar.gz` release for A (B still custom build) and align `v1.8.1` UTC date (`1 December 2026`) |
| `GF-EXCLUSIONS` | `should_fix` | `GATEWAY-FEASIBILITY.md:65–75` | `T02`, `T05`, `T07` | Mention IIS+ARR and Apache `httpd` alongside functional MFA/teardown blockers on Pomerium and nginx |
| `GF-C-SCOPE-BUILD` | `should_fix` | `GATEWAY-FEASIBILITY.md:83, 111` | `T01`, `T08`, `T09` | Widen line-count estimate to ~800–1,500 lines and record offline `-mod=readonly -trimpath` provenance + SHA-384 in `D1` |

---

## Verification Basis

- **Repository basis:** `remote-admin-review`, PR `#7` (`rev9-gateway-feasibility`), commit `50a01b6` (`50a01b633d71c0514f111d4ea38818eac064b5e0`) vs `main` (`5367c64`).
- **Upstream tags/commits verified directly:** `golang/go@f5502b7` (`go1.27.5`), `caddyserver/caddy@0d98cae` (`v2.11.9`), `greenpau/caddy-security@053009d` (`v1.8.1`), and `greenpau/go-authcrunch@b458c95` (`v1.7.1`), plus all 22 external vendor/NVD links in `GATEWAY-FEASIBILITY.md`.
- **Execution scope:** Read-only documentation and upstream source verification; no gateway software was built or installed, and no live host, network, or service state was inspected or modified.
