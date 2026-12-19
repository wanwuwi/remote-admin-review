# Gateway C · design contract

**Revision 11 · Fixed requirements for candidate C.** These are the behaviours to build and test if C is selected. [D1](WINDOWS-SERVICES.md) is a proposal. Product selection, independent revocation and the certificate lifecycle remain open under D6. The overall design still awaits the other gates. This document gives no permission to build on or change a live host.

[Gateway requirements](README.md#gateway-requirements) apply throughout. [Rev 9](GATEWAY-FEASIBILITY.md) is the screening record. [Rev 10](experiments/teardown/RESULTS.md) tested a synthetic Linux relay. Its cancellation-only control failed. The experimental code and its timing allowances are unsuitable as acceptance criteria. B is an alternative for sign-in only. A teardown failure in C also blocks B.

## Entry boundaries

Use one small Go executable, its standard reverse proxy and TLS, with the [pinned dependency and review limits](GATEWAY-FEASIBILITY.md#off-the-shelf-against-a-minimal-binary). Serve HTTP/1.1 only on three distinct, explicitly bound loopback listeners.

| Listener | Trust and permitted traffic |
|---|---|
| Phone behind private Serve | Require the approved host, protected origin and verified HTTPS scheme. Validate the expected hop and single approved phone address before authentication or forwarding. Only the gateway’s sign-in flow is available before gateway authentication. Require MeshCentral’s own authentication for its protected functions. |
| Local recovery | Separate trusted local HTTPS origin. Works without Serve, external DNS or the phone. Require MeshCentral login and MFA with offline recovery. No gateway sign-in or phone session on this entry. Reject remote forwarding claims. |
| Health | Local readiness only. Check listener ownership and the expected upstream. Expose no session details, credentials or management functions. Never publish through Serve. |

For each browser entry use its own fixed allowlist of methods, paths and upgrades. Deny by default, including MQTT and agent registration. The agent uses its own authenticated loopback WSS listener. Gate B must supply the reviewed table and trusted hop policy before use. Loopback alone proves neither identity nor origin.

Check input before rewriting. Refuse missing required values, wrong host or scheme, repeated, comma-joined and unapproved forwarding or identity claims. Strip competing claims and reconstruct a single validated client address, fixed host (including outbound Host) and HTTPS scheme. Never pass a local classification to the phone. Reject cross-site sign-in and sign-out. Apply header and idle timeouts. Fail closed on ambiguous routes, unavailable checks or an invalid upstream. Never bypass C.

## One session per phone sign-in

Use the separate [account controls](README.md#installation-boundaries), Argon2id, single-use TOTP and hashed single-use recovery codes, attempt limits and constant-time secret comparisons. Persist replay, recovery and lockout changes before granting access under the [D1 state contract](WINDOWS-SERVICES.md#authentication-state). Reject sign-in if state cannot be trusted. No remembered factors.

After successful MFA issue a fresh unpredictable opaque identifier. Keep one in-memory session with its own cancellation context, connection and request sets, and immutable deadline **MFA completion + 1,800 seconds**. Use elapsed time, guard against clock rollback and check expiry on resume before any traffic. If elapsed time cannot be trusted, end the session. A new MFA sign-in terminates the previous session and its streams before new access. Activity, tickets, reconnection, suspend and backend restarts never extend access.

Scope C’s cookie to the phone origin with Secure, HttpOnly and SameSite. Remove only C’s cookies on forwarding, preserve application cookies and prevent the upstream from setting C’s cookie. Never accept an upstream cookie or ticket as gateway authentication. Check every request, including every keep-alive reuse and WebSocket upgrade. A relay opened at 29:50 gets at most ten seconds.

## Five teardown requirements

Expiry, logout, revocation, replacement and service stop use the same termination path. Under the admission lock mark the session ended, remove it from the live lookup, invalidate the identifier and take ownership of the outstanding work. Reject further admissions. Interrupt all work promptly outside the lock without allowing one blocked operation to hold up the rest. Retain tracking until both sides and handlers finish.

| ID | Required behaviour | Evidence to collect |
|---|---|---|
| C1 · relay close | Track both ends of each taken-over relay. On termination arrange abortive TCP close on those sockets only, reaching the TCP transport below TLS. Serialise ownership of close so cancellation cannot silently win the race before reset is requested. Close both ends even on error or half-close. Report failures separately. Received bytes cannot be recalled. Ordinary connections use ordinary close. Any wider reset policy remains an open question. | [Relay and close tests](GATEWAY-TEST-PLAN.md#teardown-cases) |
| C2 · final flush | Register a request and its abort before setting session deadlines. Keep the write deadline through the server’s final flush. Leave clearing to the HTTP server. Fence a captured abort against handler completion, disarm it and join any running callback before returning. Never use a response controller after return. Keep connection-level ownership through flush so early termination can still close a blocked connection. Close after the request unless safe reuse is proved. | Flush, delayed abort and reuse |
| C3 · both directions | Bound reads **and** writes by the session deadline. At termination move both deadlines to now or close the connection, including blocked request bodies, uploads, downloads and backend I/O. Interrupt before waiting on body cleanup. A context cancellation or a write timeout alone cannot establish completion. | Fixed-length and chunked uploads, stalled downloads |
| C4 · atomic admission | Under the same lock as termination check service admission, current session identity, ended state and **now < absolute deadline** when registering each request, abort and connection, including after takeover and before a successful upgrade response. A late timer gives no grace. If admission fails, refuse before forwarding. After takeover close both ends without writing an HTTP error on the taken-over connection. | Delayed timer and held upgrade |
| C5 · service stop | Atomically bar new sign-ins, requests and upgrades and mark all sessions ended, including fencing in-flight MFA completion. Drain as above, then perform bounded graceful HTTP shutdown. Check the result. Separately join all taken-over relay handlers within the same total stop budget. Force remaining owned connections closed on failure, report incomplete shutdown and fail the stop check. | Concurrent stop and [wrapper timing](WINDOWS-SERVICES.md#failure-and-stop-behaviour) |

Start with no sessions. A replacement process cannot claim revocation while an old process or its connections survive. Ended sessions must leave no growing registry. A trusted independent cut-off with the phone absent is **unresolved**. Network removal, gateway revocation, denial at both layers and persistent isolation across reboot need separate evidence. Keep D6 open and treat access as potentially live until verified. Provide local console repair even with C stopped.

[Go HTTP lifetimes and shutdown](https://pkg.go.dev/net/http#ResponseController) · [Server shutdown](https://pkg.go.dev/net/http#Server.Shutdown) · [TCP close semantics](https://pkg.go.dev/net#TCPConn.SetLinger) · [Test plan](GATEWAY-TEST-PLAN.md)
