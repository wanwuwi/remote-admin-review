# Gateway feasibility · step 2

**Revision 9 · Draft for the gateway feasibility review · Desk research only**

This note screens gateway candidates against the [gateway requirements](README.md#gateway-requirements) set by S7 and M3, as [step 2](IMPLEMENTATION.md#2-approve-the-design) requires before D1 closes and D6 selects a gateway. It records read-only research of 17 December 2026. Nothing was installed, built, configured or run, and no PC was inspected or changed. The owner decides after the review.

## Answer

No off-the-shelf gateway that runs natively on Windows meets S7. The Windows-capable candidates examined here check the sign-in when a request arrives and not again once a WebSocket is open, so a desktop relay opened at 29:50 runs past the deadline. The one product found that disconnects live sessions when a sign-in expires, Teleport, does not run its server on Windows.

Meeting S7 therefore needs new code, whichever product carries it. This note recommends **C**, a minimal single-binary gateway on Go's standard reverse proxy. It keeps **B**, Caddy with caddy-security and a small deadline module, as the fallback, and sets out what C means for D1.

## What ends an open connection

After an upgrade, a proxy copies bytes in both directions until something closes one side. In Go's reverse proxy at go1.27.5, and in Caddy 2.11.9, which adopted Go's code for this, only the following end a tunnel.

| What ends the tunnel | Go 1.27.5 `httputil` | Caddy 2.11.9 `reverseproxy` |
| --- | --- | --- |
| Either peer closing, or an I/O error | [882–886][g-wait] | [263–278][c-wait] |
| Cancelling the request's context: the backend connection closes, then the client connection | [847–857][g-cancel], [863][g-close] | [156–174][c-cancel] |
| `stream_timeout`, a timer that starts when that stream is upgraded | None | [227–232][c-timeout] |
| Unloading the configuration, unless `stream_close_delay` postpones it | None | [476–490][c-unload], [186–203][c-opts] |
| The process exiting | Yes | Yes |

Sign-in runs before the upgrade, and the shortlisted products' sign-in code never sees the stream afterwards. A per-stream timer is the per-connection cap that S7 rules out. Cancellation is the only mechanism that can end every stream at a session's deadline, and only if the gateway derives each request's context from the session. Go's graceful server shutdown leaves upgraded connections open ([3268–3272][g-shutdown]), so a gateway must also end its sessions before it shuts down.

**How C would use it.**

1. At successful MFA the gateway creates an in-memory session: a random identifier, a deadline 1,800 seconds later and a context that ends at that deadline.
2. Every request on the phone entry is checked against the session before anything is forwarded, including each request on a reused keep-alive connection and every upgrade. A missing, expired or ended session is refused without upgrading.
3. An accepted request is forwarded with a context that ends when either the request or the session ends.
4. At the deadline, on sign-out or at shutdown, the session's context ends, and with it every request forwarded under it. Go's proxy then closes each backend connection and the phone's connection, and aborts any HTTP response still streaming ([605–615][g-abort]). A crash closes every connection with the process and leaves no session behind.
5. A desktop relay opened at 29:50 inherits the deadline and gets 10 seconds, which answers the screening question. T02 must show it.

Deriving every forwarded request from its session gives the per-session register of live connections that the reviewers asked for, without separate bookkeeping. They also linked this to T12. In C, the gateway's own sign-out and restart end every stream at once. Whether revoking the phone in Tailscale alone ends open streams within T12's minute depends on Serve, and is a lab question for every option.

## Shortlist

- **A · Caddy 2.11.9 with caddy-security 1.8.1** (go-authcrunch 1.7.1), as shipped. The strongest off-the-shelf candidate: a proxy that runs as a Windows service, with a plugin that adds its own password and TOTP sign-in.
- **B · A plus a deadline module.** A small Caddy module, written for this project, binds each request's context to the sign-in's deadline and ends streams on sign-out.
- **C · Minimal gateway.** One executable written for this project on Go 1.27's standard reverse proxy and TLS, with `golang.org/x/crypto` for password hashing.

**Supported** means the pinned version does it, confirmed in its source or documentation. **Unsupported** means it cannot without new code. **To verify** means the evidence says it can work, but only the lab, or review of the new code, can show it. Every rule still needs its acceptance tests. *As A* means B inherits A's result.

| Rule | A · Caddy and caddy-security | B · A and a deadline module | C · Minimal gateway |
| --- | --- | --- | --- |
| **S7** · Own password and TOTP sign-in, no remembered factor | **Supported.** Local accounts with a password-then-TOTP policy ([docs][a-mfa]). Neither repository has a remember-me option. | As A | **To verify**, new code. Argon2id from `x/crypto`, TOTP to RFC 6238 and attempt limits. Nothing can remember a factor. |
| **S7** · One deadline 1,800 s after MFA, kept on the server, never extended | **Supported** with refresh sessions. An absolute expiry is fixed at sign-in, kept in the server's store and caps every access token ([134][a-abs], [285–291][a-cap]). It counts from the password step, seconds before MFA ([login evidence][a-time], [password check][a-time2]), so the session ends slightly early. | As A | **To verify**, new code. Set once, in memory, at MFA. Nothing writes it again. |
| **S7** · Every request and upgrade checked, and refused once expired or revoked, whatever MeshCentral credential it carries | **To verify.** Every request is authorised ([41–81][a-authz]) and only the gateway's own token counts. The token check is stateless ([176–276][a-check], [238–270][a-parse]), so a token issued before sign-out still works until it expires. A short access lifetime bounds that gap. | As A | **To verify**, new code. Session lookup before forwarding. MeshCentral cookies and `?auth=` tickets are passed on, never accepted as sign-in. |
| **S7** · Every live connection stopped by the deadline | **Unsupported.** go-authcrunch's `authn` and `authz` code never touches an open stream (searched at 1.7.1), and Caddy ends one only by the means above. With `stream_timeout` at 1,800 s, a relay opened at 29:50 runs to 59:50. | **To verify**, new code. The module sets the request's deadline before `reverse_proxy`. Caddy keeps that context on the proxied request ([1642–1645][c-clone]) and closes the stream when it ends ([156–174][c-cancel]). | **To verify**, new code. Each request's context ends with its session ([847–857][g-cancel], [863][g-close]). |
| **S7** · Live connections ended at once on sign-out or revocation | **Unsupported.** Sign-out deletes the cookies and revokes refresh state ([36–54][a-logout]). Nothing ends open streams. | **To verify**, new code. The module must catch sign-out and keep its own revocation list, because the plugin raises no revocation event. | **To verify**, new code. Sign-out ends the session's context. Restarting the service revokes every session. |
| **S7** · Original deadline kept across a gateway restart, or deny | **Supported.** Tokens keep their signed expiry. Refresh sessions keep their absolute expiry, or are lost with the in-memory store. Neither path extends the deadline. | As A | **To verify**, new code. Sessions exist only in memory, so a restart denies and needs fresh MFA. |
| **S7** · Own cookies `Secure`, `HttpOnly` and `SameSite`, removed before forwarding | **To verify.** Secure and HttpOnly unless configured insecure, and SameSite configurable ([29–71][a-cookie]). Token stripping removes only the accepted token cookie ([333–385][a-strip]), so the other portal cookies need a header rule. | As A | **To verify**, new code. One cookie with all three flags, removed from `Cookie` when the request is rewritten. |
| **Screening** · A desktop opened at 29:50 gets only 10 s | **No.** It runs until closed or until its own timer fires. | **Yes**, once the module works | **Yes**, by design |
| **M3** · Two entries: the phone behind Serve, and loopback HTTPS recovery with its own certificate | **Supported.** Two sites on separate loopback listeners. | As A | **To verify**, new code. Two listeners. The recovery entry serves its own certificate. |
| **M3** · Gateway sign-in on the phone entry only | **Supported.** Authorisation configured on the phone site only. | As A | **To verify**, new code. Sign-in check on the phone listener only. |
| **M3** · Route and upgrade allowlist per entry, refusing agent, MQTT and anything unlisted | **Supported.** Path and header matchers ending in a refusal. The route list itself is a T05 item for every option. | As A | **To verify**, new code. A fixed route table per listener, refusing by default. |
| **M3** · Wrong `Host`, no HTTPS, and missing, repeated or unapproved forwarding headers rejected | **To verify.** Host matching is standard. Refusing a repeated or missing header needs matcher rules shown to work. | As A | **To verify**, new code. Explicit checks before forwarding. |
| **M3** · One client address, a fixed host and the HTTPS scheme, with competing claims dropped | **To verify.** Caddy keeps incoming forwarding headers only from a trusted proxy and appends the peer ([955–1052][c-xff]), so Serve's loopback hop needs an explicit trust decision. Other claims need deletions. | As A | **To verify**, new code. Go's rewrite step removes `Forwarded` and `X-Forwarded-*` ([487–494][g-rewrite]). The gateway sets single values and deletes the rest. |
| **M3** · Fail closed, never direct Serve-to-MeshCentral forwarding | **To verify.** No fallback route unless configured, and a closed plugin answers 503 ([45–50][a-closed]). Its other failure modes need lab proof. | As A | **To verify**, new code. No fallback path in the code. Bad configuration stops the start. |
| **M3** · Own identity, health check, shutdown, rollback and recovery owner | **Supported.** A Windows service through WinSW or `sc.exe` ([docs][c-running]), a health route and the previous binary for rollback. | As A | **To verify**, new code. The same service pattern and a loopback health endpoint. |
| **Platform** · Native on Windows, with no Docker, WSL or cloud identity provider | **To verify.** Caddy runs as a Windows service, but the plugin is not in standard Caddy, and its install walkthrough assumes macOS, Linux or WSL ([docs][a-install]). A published Windows bundle was not confirmed, so assume a custom build. | As A, plus the module | **Supported.** Go's `windows/amd64` port ([docs][go-port]), with no runtime to install. |
| **Component rule** · What the owner keeps updated | Caddy, the plugin and the wrapper | As A, plus the module | The gateway's source, Go, `x/crypto` and the wrapper |

## Not shortlisted

| Candidate | Why not | Source |
| --- | --- | --- |
| Teleport | Can disconnect app sessions when the user's certificate expires, the behaviour S7 needs, but its server does not run on Windows. | [Windows support][tp-win], [setting][tp-disc] |
| Pomerium | Official server binaries for Linux and macOS only. | [Install][pom] |
| Authentik | Runs under Docker Compose or Kubernetes. | [Install][ak] |
| Authelia | A sign-in service that a proxy consults per request, so the proxy alone decides once a stream is open. Its bare-metal guide lists Linux and FreeBSD packages, not Windows. | [Proxies][au-proxy], [bare metal][au-bare] |
| oauth2-proxy | Sign-in, and so MFA, comes from an external OAuth or OIDC provider. | [Providers][o2p] |
| Traefik ForwardAuth, Caddy `forward_auth` | Delegate each request's check to another service, which still has to be chosen, and nothing re-checks an open stream. | [Traefik][tr-fa], [Caddy][c-fa] |
| nginx for Windows | Officially a beta version. | [nginx][ngx-win] |

## Off-the-shelf against a minimal binary

A cannot meet S7, so the comparison is between B, the least new code that makes the best off-the-shelf candidate pass, and C.

| | B · Caddy, caddy-security and a module | C · Minimal gateway |
| --- | --- | --- |
| Code trusted | Caddy plus about 98,000 non-blank lines of non-test Go in caddy-security and go-authcrunch, with 26 direct module dependencies in go-authcrunch alone. It includes features this project would not use, such as SAML, LDAP, OAuth and an OIDC provider. | Go's standard library and `x/crypto`, plus the gateway, estimated at 500 to 1,000 lines before tests |
| New code | The deadline module, sign-out handling and a revocation list | Sign-in, TOTP, sessions, the deadline, routes and header checks |
| Security record | A 2023 review by Trail of Bits found ten vulnerabilities ([report][tob]). 2024 CVEs included sign-out not ending sessions ([CVE-2024-21492][cve-492]), header spoofing ([CVE-2024-21494][cve-494]) and unrestricted 2FA attempts ([CVE-2024-21500][cve-500]). The current source limits password and MFA attempts ([password][a-limit], [MFA][a-mfalimit]) and keeps refresh sessions on the server. | None yet. It starts with this review and the lab. |
| Release pace | 22 caddy-security and 58 go-authcrunch tags in the past year, each needing a Windows build that includes the plugin | A rebuild when a Go security release touches what it uses. Go ships minor releases about monthly and fixes the two latest major versions ([policy][go-sec], [release cycle][go-cycle]). |
| Maintainers | One person wrote 219 of 224 caddy-security commits and 292 of 333 go-authcrunch commits in the past year. | The owner, with AI contributors under [CONTRIBUTING](CONTRIBUTING.md) |
| Line-by-line review | Not practical | Practical, and required before the lab |

B is worth choosing only if the review prefers Caddy's matchers and header handling to explicit code. Because the plugin offers no stream or revocation hooks, B's new code approaches C's session code in size, and it adds the plugin to what must be trusted. A third shape, a Caddy module holding C's session code without caddy-security, would use Caddy's copy of the same teardown code and add Caddy's dependencies. The review can ask for it.

C's risk is that it is new security code, and mistakes would matter most in sign-in, TOTP, sessions and header checks. It stays acceptable only if it stays small, uses nothing beyond the standard library and `x/crypto`, carries a unit test for each S7 and M3 rule, and passes line-by-line review by at least two reviewers before it reaches the lab.

## Recommendation

Select C as the gateway under D6, subject to this review, review of its code and the lab. Keep B as the fallback if C fails any of them. A could be used only by relaxing S7, which the owner set on 17 December 2026.

If the owner approves C, its specification joins the design to freeze in step 2. Its code then goes through the same draft pull request review before the runbook pins it in step 3, and it first runs in the lab in step 4. No code is written before that approval.

## What C means for D1

D1 asks for a pinned Windows service set-up and a separate recovery owner for the gateway. With C:

- **Two services.** MeshCentral keeps its own service and wrapper. The gateway is a second service with its own recovery owner, and neither restarts the other. T09 exercises each exit separately.
- **One wrapper type.** Run the gateway under the same pinned [WinSW 2.15.0][winsw] as the server, so the binary needs no Windows service code. It starts no child process, so the parent launch question does not arise for it. Go's own service support is the alternative, removing this service's wrapper but adding Windows-specific code to the security binary.
- **One crash supervisor (S1).** Bounded restarts, for example after 10 and then 30 seconds and none after that, within T09's two-minute target. Use the wrapper's restart or the [service failure actions][scm], never both.
- **Fail-closed start.** The gateway validates its configuration and binds both exact loopback listeners before it reports running, and exits with an error otherwise, which covers T03's port conflict.
- **A restart revokes.** Each start begins with no sessions, so restarting the service is the gateway's emergency revocation, separate from revoking the phone in Tailscale (T12).
- **Identity, for D3.** Its own restricted virtual service account, reading its binary, configuration and certificate key, writing only its logs, with no rights over MeshCentral's files or service.
- **Health.** A loopback readiness check covering both listeners and the upstream, with no session data in its answer.
- **Updates and rollback.** Rebuild from pinned source when a Go security release affects the gateway, keep the previous binary and record hashes privately.
- **Recovery owner.** The owner. Both entries live in the gateway, so a stopped gateway also closes local recovery. D6's console repair procedure must therefore work with the gateway stopped.

Under B the same holds, with Caddy and its plugin in place of the gateway binary.

## For the owner

After the gateway feasibility review, approve or change:

1. the shortlist and the exclusions
2. C for selection under D6, with B as the fallback
3. the D1 implications above

Record each decision privately, as for step 1.

## Versions read

| Source | Version | Commit |
| --- | --- | --- |
| Go, `src/net/http` | go1.27.5, 8 December 2026 | [`f5502b7`][go-at] |
| Caddy, `modules/caddyhttp/reverseproxy` | v2.11.9, 4 November 2026 | [`0d98cae`][caddy-at] |
| caddy-security | v1.8.1, 30 November 2026 | [`053009d`][cs-at] |
| go-authcrunch | v1.7.1, 30 November 2026 | [`b458c95`][ga-at] |

Documentation was read on 17 December 2026. Line counts are non-blank lines in non-test `.go` files at these tags. Commit and tag counts cover 17 December 2025 to 17 December 2026.

[g-wait]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/httputil/reverseproxy.go#L882-L886
[g-cancel]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/httputil/reverseproxy.go#L847-L857
[g-close]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/httputil/reverseproxy.go#L863
[g-abort]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/httputil/reverseproxy.go#L605-L615
[g-rewrite]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/httputil/reverseproxy.go#L487-L494
[g-shutdown]: https://github.com/golang/go/blob/f5502b774a978526436e7e00b1ddcdd37467d183/src/net/http/server.go#L3268-L3272
[c-wait]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/modules/caddyhttp/reverseproxy/streaming.go#L263-L278
[c-cancel]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/modules/caddyhttp/reverseproxy/streaming.go#L156-L174
[c-timeout]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/modules/caddyhttp/reverseproxy/streaming.go#L227-L232
[c-unload]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/modules/caddyhttp/reverseproxy/streaming.go#L476-L490
[c-opts]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/modules/caddyhttp/reverseproxy/reverseproxy.go#L186-L203
[c-clone]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/modules/caddyhttp/reverseproxy/reverseproxy.go#L1642-L1645
[c-xff]: https://github.com/caddyserver/caddy/blob/0d98caea58f794f88e709b1bef2880996a471bca/modules/caddyhttp/reverseproxy/reverseproxy.go#L955-L1052
[c-running]: https://caddyserver.com/docs/running
[c-fa]: https://caddyserver.com/docs/caddyfile/directives/forward_auth
[a-mfa]: https://docs.authcrunch.com/docs/authenticate/authentication-challenges
[a-install]: https://docs.authcrunch.com/docs/start/install
[a-abs]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/token_refresh/manager.go#L134
[a-cap]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/token_refresh/manager.go#L285-L291
[a-time]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/login_proof.go#L36-L83
[a-time2]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/identity/database.go#L733
[a-authz]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authz/authenticate.go#L41-L81
[a-closed]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authz/authenticate.go#L45-L50
[a-check]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authz/validator/sources.go#L176-L276
[a-parse]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/kms/crypto_keystore.go#L238-L270
[a-logout]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/handle_http_logout.go#L36-L54
[a-cookie]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/cookie/cookie_get.go#L29-L71
[a-strip]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authz/authenticate.go#L333-L385
[a-limit]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/password_attempt_limiter.go
[a-mfalimit]: https://github.com/greenpau/go-authcrunch/blob/b458c95cc4a7f5d10228755b906ee0ae630b76a0/pkg/authn/handle_http_sandbox.go#L309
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
[go-port]: https://go.dev/doc/install/source
[go-sec]: https://go.dev/doc/security/policy
[go-cycle]: https://go.dev/wiki/Go-Release-Cycle
[winsw]: https://github.com/winsw/winsw/releases/tag/v2.15.0
[scm]: https://learn.microsoft.com/en-us/windows/win32/api/winsvc/ns-winsvc-service_failure_actionsa
[go-at]: https://github.com/golang/go/tree/f5502b774a978526436e7e00b1ddcdd37467d183
[caddy-at]: https://github.com/caddyserver/caddy/tree/0d98caea58f794f88e709b1bef2880996a471bca
[cs-at]: https://github.com/greenpau/caddy-security/tree/053009de7fe44a135ce2cc6e963434cdcf416e55
[ga-at]: https://github.com/greenpau/go-authcrunch/tree/b458c95cc4a7f5d10228755b906ee0ae630b76a0
