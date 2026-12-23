# Gateway feasibility · step 2

**Revision 9 · Reviewed and corrected · Desk research only**

**Historical screening.** The experiment proposed here is complete. For current requirements use [Gateway C](GATEWAY-C.md), the [test plan](GATEWAY-TEST-PLAN.md) and [D1 proposal](WINDOWS-SERVICES.md). These take precedence over the provisional steps below.

This note screens gateway candidates against the [gateway requirements](README.md#gateway-requirements) set by S7 and M3, as [step 2](IMPLEMENTATION.md#2-approve-the-design) requires before D1 closes and D6 selects a gateway. It records read-only research of 17 December 2026, corrected after the two [Rev 9 reviews](reviews/). Nothing was installed, built, configured or run, and no PC was inspected or changed. Evidence that only a build or the lab can give is left to the tests named in each row.

## Answer

No screened off-the-shelf option demonstrated all of S7 on Windows. The Windows-capable candidates examined here check the sign-in when a request arrives and not again once a WebSocket is open. The one product found that disconnects live sessions when a sign-in expires, Teleport, does not run its server on Windows.

Meeting S7 therefore needs new code. This note recommends **C**, a minimal single-binary gateway on Go's standard reverse proxy, as the provisional choice until D1 closes and the owner considers D6. **B**, Caddy with caddy-security and a custom module, stays conditional: it uses the same teardown approach as C, so it is an alternative only if C's sign-in code proves impractical. Neither has yet shown that a connection opened at 29:50 ends at 30:00. A teardown experiment is the first step after approval.

## What ends an open connection

After an upgrade, a proxy copies bytes in both directions until something closes one side. In Go's reverse proxy at go1.27.5, and in Caddy 2.11.9, which adopted Go's code for this, only the following end a tunnel.

| What ends the tunnel | Go 1.27.5 `httputil` | Caddy 2.11.9 `reverseproxy` |
| --- | --- | --- |
| Either peer closing, or an I/O error. The handler returns when either copy loop fails or both finish cleanly. | [882–887][g-wait], [890–926][g-copy] | [242–278][c-wait] |
| Cancelling the request's context, which closes the **backend** connection only. The client connection closes when the handler returns. | [847–857][g-cancel], [863][g-close] | [156–174][c-cancel] |
| `stream_timeout`, a timer that starts when that stream is upgraded | None | [227–232][c-timeout] |
| Unloading the configuration, unless `stream_close_delay` postpones it | None | [476–490][c-unload], [186–203][c-opts] |
| The process exiting | Yes | Yes |

Sign-in runs before the upgrade, and the shortlisted products' sign-in code never sees the stream afterwards. A per-stream timer is the per-connection cap that S7 rules out.

Cancellation is a stop signal, not proof that a stream has ended. It closes the backend at once, but the phone-side socket closes only when the handler returns, which needs either copy loop to fail or both to finish cleanly. If the phone stops reading, one loop waits in a write to it and the other in a read from it, and closing the backend wakes neither. After a clean half-close, one direction stays open. Go clears socket deadlines when it hands a connection over ([318–327][g-hijack]). An ordinary response blocked writing to the phone is not interrupted either ([725–753][g-write]), and graceful server shutdown leaves upgraded connections open ([3268–3272][g-shutdown]).

**How C would end them.**

1. At successful MFA the gateway creates an in-memory session: a random identifier, a deadline 1,800 seconds later and a context that ends at that deadline.
2. Every request on the phone entry is checked against the session before anything is forwarded, including each request on a reused keep-alive connection and every upgrade. A missing, expired or ended session is refused without upgrading.
3. The gateway wraps each response so that it sees every connection Go's proxy takes over, and registers that phone-side socket with the session. If the session ended between admission and the upgrade, the socket is closed at once. Each ordinary request gets a write deadline no later than the session's deadline.
4. At the deadline, on sign-out, when a new sign-in replaces the session, or at shutdown, the gateway cancels the session's context, closes every registered phone-side socket and backend connection itself, and moves the write deadline of any ordinary response still sending to now. Closing a socket wakes any read or write blocked on it.
5. Each request's link to its session is released when the request ends. Shutdown waits a bounded time for handlers to finish, then exits.
6. Whether this ends a relay opened at 29:50 by 30:00, with the phone stalled, a transfer in progress or a stream half-closed, is the first experiment after approval (T02, T05, T12). The cloud run of that experiment is in [experiments/teardown](experiments/teardown/RESULTS.md), and its review adds [five requirements](experiments/teardown/RESULTS.md#what-cs-specification-needs) to these steps, including interrupting reads in step 4. Windows remains for the lab.

The reviewers also linked teardown to T12. In C, sign-out, replacement and restart end every stream the gateway holds. Whether revoking the phone in Tailscale alone ends open streams within T12's minute depends on Serve, and is a lab question for every option.

## What survives a restart

In C, sessions and sign-in state have different needs.

| State | Kept in | After a restart | Why |
| --- | --- | --- | --- |
| Sessions, deadlines and live connections | Memory only | Gone. Connections close with the process and fresh MFA is needed. | S7's restart rule, by denial |
| Last accepted TOTP step | Protected state file | Kept, so a code accepted before the restart is still refused | One-time use ([RFC 6238 §5.2][rfc6238]) |
| Recovery codes, as hashes, and which are used | Protected state file | Kept, so a used code stays used | Single-use codes in the account checks |
| Failed attempts and lockout | Protected state file | Kept, so a restart cannot reset them | T13 |

The gateway checks and records a TOTP step, a recovery code or a failed attempt under one lock, so two simultaneous submissions of one code give one success. If the state file cannot be read or written, the gateway refuses sign-in rather than forget what it holds. The file sits in its own non-executable folder, separate from the read-only binary, configuration and certificate key, and is covered by the encrypted backups in T14 and T15. Restoring an older backup must never bring back a used recovery code or revoked access. On any restore or rebuild, the gateway's recovery codes, TOTP seed and password are replaced rather than trusted from the backup, and T15 checks this.

## Revocation without the phone

The lost-phone procedure revokes gateway sessions from an independent trusted device. Under the fixed ingress rules only the phone reaches the gateway remotely, so no option has an evidenced path for that.

- Revoking the phone in Tailscale from another device cuts its network path (T12).
- In C, gateway sessions end at their deadline, on sign-out or replacement from the phone, or when someone at the PC stops the gateway. In A and B, signed tokens also survive a restart.
- Keeping gateway access off through a reboot needs the local cut-off (M5) or a persistent deny that someone can set without the phone.

This is **unresolved** for every option, and D6 stays open until it is settled. T04, T11, T12 and T13 measure cut-off and fresh denial at both layers, including after a reboot with no phone available.

## Shortlist

- **A · Caddy 2.11.9 with caddy-security 1.8.1** (go-authcrunch 1.7.1), as shipped. The strongest off-the-shelf candidate, published with Windows builds ([release][a-release]).
- **B · A plus a custom module.** The module must establish its own session identifier and deadline, keep its own revocation list, add recovery codes and track connections as C does. Conditional: an alternative only if C's sign-in code proves impractical.
- **C · Minimal gateway.** One executable written for this project on Go 1.27's standard reverse proxy and TLS, serving HTTP/1.1 only. Its direct imports are the standard library and a pinned `golang.org/x/crypto`, which brings `golang.org/x/sys` with it ([Argon2][xc-argon], [module][xc-mod]).

**Supported** means the pinned version does it, confirmed in its source or documentation. **Unsupported** means it cannot without new code. **To verify** means the evidence says it can work, but only the lab, or review of new code, can show it. Every rule still needs its acceptance tests. *As A* means B inherits A's result.

| Rule | A · Caddy and caddy-security | B · A and a custom module | C · Minimal gateway |
| --- | --- | --- | --- |
| **S7** · Own password and TOTP sign-in with single-use recovery codes, no remembered factor | **Unsupported.** Password then TOTP works ([docs][a-mfa]) and no remember-me option was found, but the recovery handler is an unfinished stub that answers 501 ([23–27][a-recover]). | **To verify**, new code. Recovery codes in the module. | **To verify**, new code. Argon2id from `x/crypto`, TOTP to RFC 6238 with one-time use, hashed single-use recovery codes and attempt limits. |
| **S7** · One deadline 1,800 s after MFA, kept on the server, never extended | **Unsupported** for the exact clock. The absolute expiry counts from the password step ([login evidence][a-time], [password check][a-time2]) and caps every access token ([134][a-abs], [285–291][a-cap]). Its default is 8 hours, so it must be set to 1,800 s ([defaults][a-defaults]). | **To verify**, new code. The plugin gives Caddy no session identifier or MFA time ([182–200][a-meta]), so the module must establish both. | **To verify**, new code. Set once, in memory, when MFA completes. A new sign-in ends the previous session and its connections and starts its own deadline. Nothing extends a deadline. |
| **S7** · Every request and upgrade checked, and refused once expired or revoked, whatever MeshCentral credential it carries | **Unsupported** for revocation. Every request is authorised ([41–81][a-authz]), but the token check is stateless ([176–276][a-check], [238–270][a-parse]), so a token issued before sign-out still works until it expires. | **To verify**, new code. The module checks its own revocation list on every request and upgrade. | **To verify**, new code. Session lookup before forwarding. MeshCentral cookies and `?auth=` tickets are passed on, never accepted as sign-in. |
| **S7** · Every live connection stopped by the deadline | **Unsupported.** go-authcrunch's `authn` and `authz` code never touches an open stream (searched at 1.7.1), and Caddy ends one only by the means above. With `stream_timeout` at 1,800 s, a relay opened at 29:50 runs to 59:50. | **To verify**, new code. Cancellation closes only the backend ([156–174][c-cancel]), so the module must also hold and close the phone-side sockets. | **To verify**, new code. The gateway closes each session's sockets itself and ends stalled responses by deadline, as described above. |
| **S7** · Live connections ended at once on sign-out or revocation | **Unsupported.** Sign-out deletes the cookies and revokes refresh state ([36–54][a-logout]). Nothing ends open streams. | **To verify**, new code. The module must catch sign-out, keep its own revocation list and close the sockets. | **To verify**, new code. Sign-out and replacement close the session's sockets. Revocation without the phone is unresolved, as above. |
| **S7** · Original deadline kept across a gateway restart, or deny | **Supported** for existing expiry only. Tokens keep their signed expiry and refresh sessions their absolute expiry, or lose it with the in-memory store. Earlier denials, such as a sign-out, are not kept. | **To verify**, including earlier denials | **To verify**, new code. Sessions exist only in memory, so a restart denies and needs fresh MFA, once the old process has gone (D1). |
| **S7** · Own cookies `Secure`, `HttpOnly` and `SameSite`, removed before forwarding | **To verify.** The access cookie is Secure and HttpOnly unless configured insecure, with SameSite configurable ([29–71][a-cookie]). The sandbox and session cookies set no SameSite ([146–186][a-cookie2]), and stripping removes only the accepted token ([333–385][a-strip]). | **To verify.** The module must remove every portal cookie. | **To verify**, new code. One cookie with all three flags, removed from `Cookie` when the request is rewritten. |
| **Screening** · A desktop opened at 29:50 gets only 10 s | **No.** It runs until closed or until its own timer fires. | **To verify** | **To verify.** The first experiment. |
| **M3** · Two entries: the phone behind Serve, and loopback HTTPS recovery with its own certificate | **Supported.** Two sites on separate loopback listeners. | As A | **To verify**, new code. Two entry listeners and a separate loopback health listener, all HTTP/1.1 only. Go 1.27 offers no WebSockets over HTTP/2 unless enabled ([44–60][g-h2]), and pinning HTTP/1.1 ([Protocols][g-protocols]) keeps one protocol and per-connection control. |
| **M3** · Gateway sign-in on the phone entry only | **Supported.** Authorisation configured on the phone site only. | As A | **To verify**, new code. Sign-in check on the phone listener only. |
| **M3** · Route and upgrade allowlist per entry, refusing agent, MQTT and anything unlisted | **To verify.** Path and header matchers exist, but the complete allowlist needs T05. | As A | **To verify**, new code. A fixed route table per listener, refusing by default. |
| **M3** · Wrong `Host`, no HTTPS, and missing, repeated or unapproved forwarding headers rejected | **To verify.** The checks must run before the plugin, which rewrites forwarding headers during authorisation ([27–50][a-normalise]). | As A | **To verify**, new code. Explicit checks before forwarding, rejecting repeated and comma-joined values. |
| **M3** · One client address, a fixed host and the HTTPS scheme, with competing claims dropped | **To verify.** Caddy keeps incoming forwarding headers only from a trusted proxy and appends the peer ([955–1052][c-xff]), so Serve's loopback hop needs an explicit trust decision. Other claims need deletions. | As A | **To verify**, new code. Go's rewrite step removes exactly `Forwarded`, `X-Forwarded-For`, `X-Forwarded-Host` and `X-Forwarded-Proto` ([487–494][g-rewrite]). The gateway rejects ambiguity first, deletes every other forwarding or identity header, then sets single values, including the outbound Host. |
| **M3** · Fail closed, never direct Serve-to-MeshCentral forwarding | **To verify.** No fallback route unless configured, and a closed plugin answers 503 ([45–50][a-closed]). Its other failure modes need lab proof. | As A | **To verify**, new code. No fallback path in the code. Bad configuration or unreadable state stops the start. |
| **M3** · Own identity, health check, shutdown, rollback and recovery owner | **To verify.** A Windows service through WinSW or `sc.exe` ([docs][c-running]). The complete rule needs the lab. | As A | **To verify**, new code. Health check on a loopback listener of its own, never on the phone entry. Service details under D1. |
| **Platform** · Native on Windows, with no Docker, WSL or cloud identity provider | **Supported** for packaging, with published Windows builds ([release][a-release]). Operation on Windows is to verify. | **To verify.** A custom Windows build with the module. | **Supported.** Go's `windows/amd64` port ([docs][go-port]), with no runtime to install. |
| **Component rule** · What the owner keeps updated | Caddy with the plugin as one published build, and the wrapper | Caddy, the plugin and the module in a custom build, and the wrapper | The gateway's source, Go, a pinned `x/crypto` with its `x/sys`, and the wrapper |

## Not shortlisted

| Candidate | Why not | Source |
| --- | --- | --- |
| Teleport | Can disconnect app sessions when the user's certificate expires, the behaviour S7 needs, but its server does not run on Windows. | [Windows support][tp-win], [setting][tp-disc] |
| Pomerium | Official server binaries for Linux and macOS only, and sign-in comes from an identity provider. | [Install][pom] |
| Authentik | Runs under Docker Compose or Kubernetes. | [Install][ak] |
| Authelia | A sign-in service that a proxy consults per request, so the proxy alone decides once a stream is open. Its bare-metal guide lists Linux and FreeBSD packages, not Windows. | [Proxies][au-proxy], [bare metal][au-bare] |
| oauth2-proxy | Sign-in, and so MFA, comes from an external OAuth or OIDC provider. | [Providers][o2p] |
| Traefik ForwardAuth, Caddy `forward_auth` | Delegate each request's check to another service, which still has to be chosen, and nothing re-checks an open stream. | [Traefik][tr-fa], [Caddy][c-fa] |
| nginx for Windows | Officially a beta version, and it would still need a separate sign-in service. | [nginx][ngx-win] |
| IIS with Application Request Routing, Apache httpd | Reverse proxies only. Sign-in, TOTP and session-bound teardown would all be new modules, the same new code as C inside a larger server. Apache's project publishes source only, leaving Windows builds to third parties. | [ARR][iis-arr], [Apache on Windows][httpd-win] |

## Off-the-shelf against a minimal binary

A cannot meet S7, so the comparison is between B, the least new code that might make the best off-the-shelf candidate pass, and C.

| | B · Caddy, caddy-security and a module | C · Minimal gateway |
| --- | --- | --- |
| Code trusted | Caddy plus about 98,000 non-blank lines of non-test Go in caddy-security and go-authcrunch, with 26 direct module dependencies in go-authcrunch alone. It includes features this project would not use, such as SAML, LDAP, OAuth and an OIDC provider. | Go's standard library, `x/crypto` and `x/sys`, plus the gateway, estimated at roughly 800 to 1,500 lines before tests |
| New code | Session identifier and deadline, revocation list, socket tracking, recovery codes and cookie removal | Sign-in, TOTP with one-time use, recovery codes, sessions, socket tracking, routes, header checks and the state file |
| Writable state | The plugin's user database, which records each TOTP use ([1805–1824][a-counter]), plus the module's revocation list | One small state file |
| Security record | A 2023 review by Trail of Bits found ten vulnerabilities ([report][tob]). 2024 CVEs included sign-out not ending sessions ([CVE-2024-21492][cve-492]), header spoofing ([CVE-2024-21494][cve-494]) and unrestricted 2FA attempts ([CVE-2024-21500][cve-500]). The current source limits password and MFA attempts ([password][a-limit], [MFA][a-mfalimit]) and keeps refresh sessions on the server. | None yet. It starts with the teardown experiment, code review and the lab. |
| Release pace | 22 caddy-security and 58 go-authcrunch tags in the past year. Tag counts measure change, not how often the owner must rebuild. | A rebuild when a Go or `x/crypto` security release touches what it uses. Go ships minor releases about monthly and fixes the two latest major versions ([policy][go-sec], [release cycle][go-cycle]). |
| Maintainers | One person wrote 219 of 224 caddy-security commits and 292 of 333 go-authcrunch commits in the past year. | The owner, with AI contributors under [CONTRIBUTING](CONTRIBUTING.md) |
| Line-by-line review | Not practical | Practical, and required before the lab |

B is not a fallback for teardown. It uses Caddy's copy of the same code, so a teardown design that fails in C fails in B. It remains an alternative only if C's sign-in code proves impractical, and even then it needs new code for recovery codes, the session identifier, immediate revocation and socket tracking. A third shape, a Caddy module holding C's session code without caddy-security, would share the same teardown code and add Caddy's dependencies. The review can ask for it.

C's risk is that it is new security code, and mistakes would matter most in sign-in, TOTP, recovery codes, sessions and header checks. It stays acceptable only if it stays small, carries a unit test for each S7 and M3 rule, protects sign-in and sign-out against cross-site requests, compares secrets in constant time, sets header and idle timeouts, and passes line-by-line review by at least two reviewers before it reaches the lab. The line estimate is a guide, not a cap that would squeeze out any of these.

## Recommendation

Keep C as the provisional choice until D1 closes and the owner considers D6, subject to review of its code and the lab. B stays conditional, as above. A could be used only by relaxing S7, which the owner set on 17 December 2026.

If the owner approves C as the direction, the first work is a teardown experiment in a throwaway environment, not on the PC. A minimal proxy that holds one session's sockets is tested with a stalled phone, a busy relay and one opened at 29:50, a half-closed stream, a stalled download, sign-out and early revocation. If it cannot end every connection on time, C and B both fail and the design returns to the owner. If it passes, C's specification joins the design to freeze in step 2. Its code then goes through draft pull request review before the runbook pins it in step 3, and it first runs on Windows in the lab in step 4.

## What C means for D1

D1 asks for a pinned Windows service set-up and a separate recovery owner for the gateway. With C:

- **Two services.** MeshCentral keeps its own service and wrapper. The gateway is a second service with its own recovery owner, and neither restarts the other. T09 exercises each exit separately.
- **One wrapper type.** Run the gateway under the same pinned [WinSW 2.15.0][winsw] as the server, so the binary needs no Windows service code. It starts no child process, so the parent launch question does not arise for it. WinSW stops it by sending Ctrl+C, waiting its stop timeout and then killing it ([52–92][w-stop]). The gateway treats Ctrl+C as a stop request and ends every session and closes its sockets well within that timeout. Go's own service support is the alternative, removing this service's wrapper but adding Windows-specific code to the security binary.
- **One crash supervisor (S1).** Windows service control is the only crash supervisor, through WinSW's failure actions: restarts after, for example, 10 and then 30 seconds, a final entry of no action, because WinSW otherwise repeats the last action, and a stated reset period ([failure actions][w-failure]). Whether recovery fits T09's two minutes is a lab result.
- **Exit codes.** WinSW reports an exit with code 0 as a clean stop, which triggers no failure action ([394–416][w-exit]). The gateway exits with 0 only after a requested stop, and with an error code otherwise.
- **Readiness.** WinSW reports the service running once it has started the process ([264–274][w-start]). The gateway counts as ready only when it owns all three exact listeners, the phone entry, the local recovery entry and the separate health listener, and its upstream check passes. If any of the three is taken, it exits with an error and the route stays withdrawn (T03).
- **A restart revokes, once the old process has gone.** Each start begins with no sessions. A restart counts as revocation only after the old gateway process is confirmed gone, because a wrapper failure can leave it running ([runaway processes][w-orphan]).
- **Identity, for D3.** Its own restricted virtual service account. It reads its binary, configuration and certificate key, writes only its logs and its state folder, which is not executable, and has no rights over MeshCentral's files or service.
- **Health.** A loopback readiness check on its own listener, never on the phone entry, covering the two entry listeners and the upstream, with no session data in its answer.
- **Build.** Built offline, outside the service folders, from a pinned `go.mod` and `go.sum` with `-mod=readonly` and `-trimpath`. The full SHA-384 is recorded privately, as the package checks require.
- **Updates and rollback.** Rebuild when a Go or `x/crypto` security release affects the gateway, keep the previous binary and record hashes privately.
- **Recovery owner.** The owner. Both entries live in the gateway, so a stopped gateway also closes local recovery. D6's console repair procedure must therefore work with the gateway stopped.

Under B the same holds, with Caddy and its plugin in place of the gateway binary and the plugin's user database as its writable state.

## For the owner

After the gateway feasibility review, the owner approves or changes:

1. the shortlist and the exclusions
2. C as the provisional choice, B as a sign-in alternative only, and the teardown experiment as the first step
3. the D1 implications above
4. later, under D6, revocation without the phone

Each decision is recorded privately, as for step 1.

## Versions read

| Source | Version, commit date | Commit |
| --- | --- | --- |
| Go, `src/net/http` | go1.27.5, 8 December 2026 | [`f5502b7`][go-at] |
| Caddy, `modules/caddyhttp/reverseproxy` | v2.11.9, 4 November 2026 | [`0d98cae`][caddy-at] |
| caddy-security | v1.8.1, 30 November 2026 | [`053009d`][cs-at] |
| go-authcrunch | v1.7.1, 30 November 2026 | [`b458c95`][ga-at] |
| WinSW | v2.15.0, 12 December 2026 | [`944f999`][winsw-at] |
| `golang.org/x/crypto` | v0.62.0, 15 December 2026 | [`e3d827e`][xc-at] |

Dates are commit dates. Release pages can show a later publication date: caddy-security v1.8.1 was published on 1 December 2026 (UTC). Documentation was read on 17 December 2026. Line counts are non-blank lines in non-test `.go` files at these tags. Commit and tag counts cover 17 December 2025 to 17 December 2026.

[g-wait]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/httputil/reverseproxy.go#L882-L887
[g-copy]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/httputil/reverseproxy.go#L890-L926
[g-cancel]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/httputil/reverseproxy.go#L847-L857
[g-close]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/httputil/reverseproxy.go#L863
[g-write]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/httputil/reverseproxy.go#L725-L753
[g-rewrite]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/httputil/reverseproxy.go#L487-L494
[g-hijack]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/server.go#L318-L327
[g-shutdown]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/server.go#L3268-L3272
[g-protocols]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/server.go#L3177-L3186
[g-h2]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/internal/http2/http2.go#L44-L60
[c-wait]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/modules/caddyhttp/reverseproxy/streaming.go#L242-L278
[c-cancel]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/modules/caddyhttp/reverseproxy/streaming.go#L156-L174
[c-timeout]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/modules/caddyhttp/reverseproxy/streaming.go#L227-L232
[c-unload]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/modules/caddyhttp/reverseproxy/streaming.go#L476-L490
[c-opts]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/modules/caddyhttp/reverseproxy/reverseproxy.go#L186-L203
[c-xff]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/modules/caddyhttp/reverseproxy/reverseproxy.go#L955-L1052
[c-running]: https://caddyserver.com/docs/running
[c-fa]: https://caddyserver.com/docs/caddyfile/directives/forward_auth
[a-mfa]: https://docs.authcrunch.com/docs/authenticate/authentication-challenges
[a-release]: https://github.com/greenpau/caddy-security/releases/tag/v1.8.1
[a-recover]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/handle_http_recover.go#L23-L27
[a-abs]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/token_refresh/manager.go#L134
[a-cap]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/token_refresh/manager.go#L285-L291
[a-defaults]: https://github.com/greenpau/caddy-security/blob/053009de7fe44a135ce2cc6e963434cdcf416e55/caddyfile_authn_token_refresh.go#L78-L89
[a-time]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/login_proof.go#L36-L83
[a-time2]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/identity/database.go#L733
[a-meta]: https://github.com/greenpau/caddy-security/blob/053009de7fe44a135ce2cc6e963434cdcf416e55/plugin_authz.go#L182-L200
[a-normalise]: https://github.com/greenpau/caddy-security/blob/053009de7fe44a135ce2cc6e963434cdcf416e55/request_metadata.go#L27-L50
[a-authz]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authz/authenticate.go#L41-L81
[a-closed]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authz/authenticate.go#L45-L50
[a-check]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authz/validator/sources.go#L176-L276
[a-parse]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/kms/crypto_keystore.go#L238-L270
[a-logout]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/handle_http_logout.go#L36-L54
[a-cookie]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/cookie/cookie_get.go#L29-L71
[a-cookie2]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/cookie/cookie_get.go#L146-L186
[a-strip]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authz/authenticate.go#L333-L385
[a-counter]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/identity/database.go#L1805-L1824
[a-limit]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/password_attempt_limiter.go
[a-mfalimit]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/handle_http_sandbox.go#L309
[w-stop]: https://github.com/winsw/winsw/blob/944f999ca21ead4f0268f2934c6a704701565bba/src/WinSW.Core/Util/ProcessHelper.cs#L52-L92
[w-failure]: https://github.com/winsw/winsw/blob/944f999ca21ead4f0268f2934c6a704701565bba/doc/xmlConfigFile.md#L220-L252
[w-exit]: https://github.com/winsw/winsw/blob/944f999ca21ead4f0268f2934c6a704701565bba/src/WinSW/WrapperService.cs#L394-L416
[w-start]: https://github.com/winsw/winsw/blob/944f999ca21ead4f0268f2934c6a704701565bba/src/WinSW/WrapperService.cs#L264-L274
[w-orphan]: https://github.com/winsw/winsw/blob/944f999ca21ead4f0268f2934c6a704701565bba/doc/extensions/runawayProcessKiller.md#L1-L8
[xc-argon]: https://github.com/golang/crypto/blob/e3d827ec689428c63f8691979ac3058a4b1a4cb9/argon2/blamka_amd64.go#L5-L13
[xc-mod]: https://github.com/golang/crypto/blob/e3d827ec689428c63f8691979ac3058a4b1a4cb9/go.mod#L1-L9
[rfc6238]: https://www.rfc-editor.org/rfc/rfc6238.html#section-5.2
[tob]: https://blog.trailofbits.com/2023/09/18/security-flaws-in-an-sso-plugin-for-caddy/
[cve-492]: https://nvd.nist.gov/vuln/detail/CVE-2024-21492
[cve-494]: https://nvd.nist.gov/vuln/detail/CVE-2024-21494
[cve-500]: https://nvd.nist.gov/vuln/detail/CVE-2024-21500
[tp-win]: https://goteleport.com/docs/installation/single-machine/windows/
[tp-disc]: https://goteleport.com/docs/reference/infrastructure-as-code/terraform-provider/data-sources/scoped_role/
[pom]: https://www.pomerium.com/docs/deploy/core
[ak]: https://docs.goauthentik.io/install-config/install/docker-compose/
[au-proxy]: https://www.authelia.com/integration/proxies/support/
[au-bare]: https://www.authelia.com/integration/deployment/bare-metal/
[o2p]: https://oauth2-proxy.github.io/oauth2-proxy/configuration/providers/
[tr-fa]: https://doc.traefik.io/traefik/reference/routing-configuration/http/middlewares/forwardauth/
[ngx-win]: https://nginx.org/en/docs/windows.html
[iis-arr]: https://learn.microsoft.com/en-us/iis/extensions/url-rewrite-module/reverse-proxy-with-url-rewrite-v2-and-application-request-routing
[httpd-win]: https://httpd.apache.org/docs/current/platform/windows.html
[go-port]: https://go.dev/doc/install/source
[go-sec]: https://go.dev/doc/security/policy
[go-cycle]: https://go.dev/wiki/Go-Release-Cycle
[winsw]: https://github.com/winsw/winsw/releases/tag/v2.15.0
[go-at]: https://github.com/golang/go/tree/f5502b774a978526436e7e00b1ddcdd37467d183
[caddy-at]: https://github.com/caddyserver/caddy/tree/0d98caea58f794f88e709b1bef2880996a471bca
[cs-at]: https://github.com/greenpau/caddy-security/tree/053009de7fe44a135ce2cc6e963434cdcf416e55
[ga-at]: https://github.com/greenpau/go-authcrunch/tree/b458c95cc4a7f5d10228755b906ee0ae630b76a0
[winsw-at]: https://github.com/winsw/winsw/tree/944f999ca21ead4f0268f2934c6a704701565bba
[xc-at]: https://github.com/golang/crypto/tree/e3d827ec689428c63f8691979ac3058a4b1a4cb9
