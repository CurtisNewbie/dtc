# Spec: local and remote access to ticketbox

**Status:** done

## Problem Statement

The Ticket box only listens on loopback, so local access needs no authentication and the macOS app's
WebView and the web page stay safe. The user wants to open the same web page on a phone by scanning
a QR code from the app, and from another computer on the local network. Exposing the server on the
LAN without authentication is unsafe, but local access must stay password-free and the single
embedded frontend must remain the only UI.

## Solution

Keep one web frontend and keep `server.host=127.0.0.1` as the default. Setting `server.host` to a
non-loopback address exposes the server on the LAN; requests from TCP loopback stay unauthenticated
as Local access, while every non-loopback request needs a Remote Session or gets HTTP 401. A new
local-only Remote tab issues a two-minute single-use One-time Link rendered as a QR code (and shown
as a copyable URL). Opening the link on a phone creates a fixed 24-hour Remote Session in an HttpOnly
cookie and opens the same web page; remote sessions get full app access except the Remote tab and
session management, can sign themselves out, and are listed and revocable from the local Remote tab.
Link issue returns `REMOTE_UNAVAILABLE` when `remoteListening` is false or candidates are empty, and
the Remote tab shows a disabled hint. The QR URL uses a configured base URL when set, otherwise
auto-detected LAN IPv4 addresses plus the actual port.

## Repos

- ticketbox — base `main`

## User Stories

1. As a local Ticket box user, I want loopback requests to stay unauthenticated, so that the macOS app
   and local browser work without any login.
2. As a local Ticket box user, I want the server to stay on `127.0.0.1` by default, so that LAN
   exposure is an explicit choice.
3. As a local Ticket box user, I want setting `server.host` to `0.0.0.0` (or another non-loopback
   address) to expose the server on the LAN, so that my phone can reach it.
4. As a local Ticket box user, I want a Remote tab in the existing web UI, so that I can issue a QR
   code from the macOS app without a second frontend.
5. As a local Ticket box user, I want the Remote tab to render a QR code for a One-time Link, so that
   scanning it opens the Ticket box on my phone.
6. As a local Ticket box user, I want the One-time Link to expire after two minutes and work only
   once, so that a leaked or stale link cannot be replayed.
7. As a local Ticket box user, I want the QR code to refresh automatically while the Remote tab is
   open and to rotate when I press Refresh, so that I can scan without reloading the page.
8. As a local Ticket box user, I want the One-time Link URL shown and copyable beside the QR code, so
   that a computer without a camera can open it.
9. As a local Ticket box user, I want the QR URL to use my configured base URL or auto-detected LAN
   IPv4 addresses, so that it works on my network without manual editing.
10. As a local Ticket box user on a multi-interface machine, I want a selector for the detected
    addresses, so that I can choose which LAN address the QR code encodes.
11. As a local Ticket box user with the server bound to loopback only, I want the Remote tab to show
    a disabled state naming `server.host`, so that I know how to enable LAN access.
12. As a phone user, I want scanning the QR code to open the Ticket box page without typing a
    password or key, so that access is quick.
13. As a phone user, I want my Remote Session to last a fixed 24 hours from login, so that expiry is
    predictable and I rescan once a day.
14. As a phone user, I want the full Ticket box page on my phone — tickets, deleted, homes, comments,
    images, edits and live updates — so that I maintain one frontend for every device.
15. As a remote desktop user, I want a copied One-time Link URL to log me in the same way as the QR
    code, so that a device without a camera can connect.
16. As a remote user, I want to stay signed in in my browser across requests, so that I can use the
    server normally after scanning.
17. As a remote user, I want a Sign Out button in the header, so that I can end my own session from
    the device.
18. As a local user, I want the Remote tab to list active Remote Sessions with creation time, last
    seen time, device and address, so that I can see who is connected.
19. As a local user, I want to revoke one Remote Session or all of them from the Remote tab, so that
    a lost or unwanted device loses access.
20. As a local user, I want revocation and expiry to reject the remote request immediately and close
    that device's live event stream, so that access ends cleanly.
21. As an unauthenticated visitor on the LAN, I want HTML, API, image and event-stream requests to
    get HTTP 401, so that nothing is exposed without a session.
22. As an unauthenticated visitor on the LAN, I want a bare 401 response rather than a custom login
    page, so that the server has no extra unauthenticated surface.
23. As a remote user, I want the Remote tab and link/session management hidden and rejected, so that
    a remote session cannot mint new sessions or revoke others.
24. As a phone user, I want the existing narrow layout to work on my screen and concrete blockers
    found in phone verification fixed, so that the page is usable on a phone.
25. As a local user, I want the macOS app to keep using the WebView and the same web page, so that
    there is only one UI to maintain.

## Implementation Decisions

- One embedded frontend only: no native UI for local or remote access. The macOS app keeps loading
  the backend web page in its WebView.
- Remote exposure uses the existing `server.host` setting; no separate remote-enabled flag. The
  server binds the configured host as miso already does. Loopback clients still reach it on
  `127.0.0.1`.
- Local access is decided by the TCP peer address of the request: loopback (`127.0.0.0/8`, `::1`)
  passes without authentication; every other peer is remote and is authenticated. Forwarded headers
  (`X-Forwarded-For`, `Forwarded`, etc.) are never trusted.
- Authentication middleware wraps every route, including `/`, static files, API routes, image
  downloads and the event stream. Only the One-time Link exchange path from a non-loopback peer is
  reachable without a Remote Session. Unauthenticated non-loopback requests receive HTTP 401 with an
  empty body; no custom login page is served.
- One-time Link: a cryptographically random token (at least 128 bits, URL-safe) in
  `/remote/connect?token=<token>`; expires two minutes after issue; single use; at most one active
  link at a time, so issuing a new link invalidates the previous one. Links are in-memory only and do
  not survive a server restart. The in-memory store holds the raw token to rebuild the QR URL plus its
  token hash, expiry and chosen origin; the raw token is never persisted.
- Rate limiting: none is needed for the public `GET /remote/connect` exchange. Remote exposure is
  LAN-only per ADR 0002, there is a single active 256-bit random token with a two-minute TTL, and a
  failed exchange is one constant-time in-memory hash compare with no database work and no guessable
  password.
- Exchanging a valid link creates a Remote Session, sets the session cookie and redirects to the web
  page. A used, expired, unknown or missing token returns HTTP 401. Concurrent exchanges of the same
  link create at most one session.
- Remote Session: cryptographically random token (at least 128 bits, URL-safe) carried in cookie
  `ticketbox_remote_session`; attributes Path=/, HttpOnly, SameSite=Strict, no Secure (plain HTTP),
  Max-Age 24 hours. Expiry is fixed at creation plus 24 hours; activity does not extend it. The
  server stores only a SHA-256 hash of the token.
- Session management endpoints (`POST /remote/link`, `GET /remote/link/qr`, `GET /remote/sessions`,
  `POST /remote/sessions/revoke`, `POST /remote/sessions/revoke-all`) are loopback-only. An
  authenticated remote session calling them gets HTTP 403 with error code `LOCAL_ONLY`.
- The Remote tab is rendered only when the initial status response says the request is local. A
  remote session hides it and shows a header Sign Out button instead. Sign Out asks for confirmation
  before calling sign-out; the sign-out endpoint revokes the current session and clears the cookie.
- QR rendering uses a third-party QR encoder library (server renders SVG for the current active link;
  no hand-written encoder). The Remote tab displays the SVG, the link URL and a Copy action.
- Remote tab lifecycle follows the frontend conventions: it fetches status and sessions when it
  becomes active; starting a link refreshes the QR automatically before/at expiry while the tab is
  active; leaving the tab stops the timer and in-flight requests. Refresh issues a new link and
  invalidates the old one. Revoke, Revoke All and Sign Out confirm before firing; after each mutation
  the affected data is refetched.
- Mobile work is verification-led: use the existing narrow layout, test it through a real remote
  session at phone viewports, and fix concrete blockers (overflow, unreachable controls, malformed
  dialogs, unusable touch targets) found there. No standalone mobile redesign.
- Session revocation and expiry take effect on the next request, returning HTTP 401. An already-open
  authenticated remote page that gets HTTP 401 or signs out shows an in-page signed-out notice and
  closes its event stream; a fresh unauthenticated request or new navigation still receives the bare
  HTTP 401 response, and no custom unauthenticated HTML is served. An already-open event stream also
  ends when its session is no longer valid.
- Remote state-changing requests require same-origin: when an `Origin` header is present for a
  non-loopback session on a mutating method, its host must match the request Host, else HTTP 403.
- Remote access domain owns orchestration: the link store is guarded by a mutex; link validation,
  session insert and link consumption happen under that lock in that order (link is marked consumed
  only after the session row is written); session validation reads the DB by token hash, checks
  fixed expiry, and records last-seen time; no cache sits in front of session validation.

## Contracts

### Data

New table `remote_session` (AutoMigrate, SQLite):

| Column | Type | Null | Default | Key / index intent |
|---|---|---|---|---|
| `id` | text | no | — | primary key; random non-secret identifier shown in the Remote tab |
| `token_hash` | text | no | — | unique index; SHA-256 hex of the cookie token |
| `created_at` | integer (ms) | no | — | login time |
| `expires_at` | integer (ms) | no | — | `created_at + 24h`; fixed |
| `last_seen_at` | integer (ms) | no | — | updated on each authenticated request |
| `user_agent` | text | no | `""` | captured from the exchange request |
| `remote_addr` | text | no | `""` | peer IP captured at exchange |

Cardinality and uniqueness: one row per Remote Session; many rows may exist; `id` and `token_hash`
each identify at most one row (DB uniqueness enforced). One-time Links are not persisted: at most
one active link exists in server memory, holding the raw token to rebuild the QR URL and its token
hash for validation; multiple is invalid.

### Interfaces

All error responses use the existing Ticket box envelope (`errorCode`, `msg`, `error`). The unauthenticated
gate is the exception: HTTP 401 with an empty body.

| Endpoint | Access | Request / Response | Failures |
|---|---|---|---|
| `GET /remote/status` | Loopback, or valid remote session | Response `{local: bool, remoteListening: bool, baseUrl: string, candidates: string[]}`. `local` is true for loopback peer. `remoteListening` is true when the bound host is not a loopback host. `candidates` is `[configured base URL]` when set, else every detected LAN IPv4 origin with the actual port, in deterministic interface order. `baseUrl` is `candidates[0]` or `""`. | None |
| `POST /remote/link` | Loopback only | Body `{baseUrl?: string}`. Response `{url: string, expiresAt: number}`. `url` is `<origin>/remote/connect?token=<token>`. `baseUrl` may be omitted; when provided it must equal `candidates[0]` or a candidate, else validation failure. Issues a new link and invalidates any active link. | `LOCAL_ONLY`, `VALIDATION_FAILED`, `REMOTE_UNAVAILABLE` (`remoteListening` is false or candidates are empty) |
| `GET /remote/link/qr` | Loopback only | Current active unexpired link's QR as `image/svg+xml`. | `LOCAL_ONLY`, `REMOTE_LINK_NOT_FOUND` |
| `GET /remote/connect?token=<token>` | Public (no session) | Valid token: create session, set cookie, HTTP 302 to `/static/index.htm`. Invalid/expired/used/missing: HTTP 401 empty body. | 401 |
| `POST /remote/session/sign-out` | Valid remote session (loopback call is a no-op success) | Revokes the current session from the cookie if present, clears the cookie. Response `{}`. | None for valid session; 401 from gate otherwise |
| `GET /remote/sessions` | Loopback only | Response `{sessions: [{id, createdAt, lastSeenAt, userAgent, remoteAddr}]}` for unexpired sessions, newest `createdAt` first. Expired rows are pruned/omitted. | `LOCAL_ONLY` |
| `POST /remote/sessions/revoke` | Loopback only | Body `{id: string}`. Deletes that session. Response `{}`. | `LOCAL_ONLY`, `VALIDATION_FAILED`, `REMOTE_SESSION_NOT_FOUND` |
| `POST /remote/sessions/revoke-all` | Loopback only | Deletes every remote session. Response `{}`. | `LOCAL_ONLY` |

Existing endpoints keep their paths, payloads and failure codes; they gain the authentication gate
only. `LOCAL_ONLY` uses HTTP 403. `REMOTE_UNAVAILABLE`/`REMOTE_LINK_NOT_FOUND`/
`REMOTE_SESSION_NOT_FOUND`/`VALIDATION_FAILED` use the repo's existing error response convention.

### Config

| Key | Type | Domain | Default | Owner / effect |
|---|---|---|---|---|
| `server.host` | string | hostname or IP | `127.0.0.1` | Existing miso setting. Non-loopback value (e.g. `0.0.0.0`) exposes the listener on the LAN; restart applies. Loopback literals stay local-only (`remoteListening` false, link issue returns `REMOTE_UNAVAILABLE`, Remote tab shows the disabled hint naming `server.host`). |
| `server.port` | integer | 0–65535 | `7788` | Existing setting; actual port is used in detected QR origins. |
| `ticketbox.remote.base-url` | string | empty, or absolute `http://`/`https://` origin with host and no path other than `/`, no query/fragment | `""` | New; env override `MISO_TICKETBOX_REMOTE_BASE_URL` accepted like `ticketbox.open-url`. When set it is the only QR origin candidate (trailing `/` stripped). Invalid value logged as a warning at startup and ignored (auto-detect used). |

## Invariants

- Loopback peers never need a session; all non-loopback requests without a valid session get HTTP 401
  empty body, except the One-time Link exchange.
- Forwarded headers never affect local/remote classification.
- At most one active One-time Link exists; it expires in two minutes, works once and is invalidated
  by a newer link.
- Every Remote Session expires exactly 24 hours after creation; activity never extends expiry; for
  Remote Sessions only the token hash is stored server-side, while the active One-time Link's raw
  token lives in memory only and is never persisted.
- A remote session gets the full existing app surface except the Remote tab, link issuance and
  session management; loopback-only endpoints return `LOCAL_ONLY` to it.
- Revoked or expired sessions fail the next request and end their open event streams.
- The embedded frontend remains the only UI; local and remote share the same page and API.
- The QR code is generated by a third-party encoder from the exact One-time Link URL; the shown URL
  and QR encode the same value.
- No custom unauthenticated HTML page is ever served to remote peers.

## States and failure

One-time Link states: absent → active → consumed (terminal) or expired (terminal) or invalidated by a
newer link (terminal). Issuing a link while one is active moves the old one to invalidated. Exchange
of an active link creates the session before marking the link consumed.

Remote Session states: active → revoked (terminal) or expired (terminal). Expired rows are rejected
when encountered and removed. Revoke and Revoke All delete rows; existing cookies become invalid.

Failure handling: missing token/expired/used link → 401 empty body; unauthenticated remote → 401
empty body; remote calling management endpoint → 403 `LOCAL_ONLY`; link issue when `remoteListening`
is false or candidates are empty → `REMOTE_UNAVAILABLE`; QR with no active link →
`REMOTE_LINK_NOT_FOUND`; revoke unknown id → `REMOTE_SESSION_NOT_FOUND`; malformed base URL or id →
`VALIDATION_FAILED`; database write failure during exchange → HTTP 500, no session and no cookie
created, link stays active until expiry; cross-origin mutating request with remote session → HTTP
403. If the server has no LAN address and no base URL, the Remote tab shows the disabled hint; no
partial success paths.

## Boundaries

- Phone and remote computer are HTTP clients only; they hold no direct database access. The Ticket
  box backend is the sole owner of `remote_session` and of link state.
- No external system is involved; no upstream tables are read. Loopback peer is the trust boundary.
- Ordering guarantee: link validation, session insert and link consumption are serialized by the
  in-memory link lock; the session cookie is set only after the insert succeeds.
- If the database write fails during exchange, the exchange returns HTTP 500, no session is created
  and no cookie is issued; the link is not consumed and remains valid until its expiry.

## Testing Decisions

- Tests verify external behavior, not internals; no assertions on unexported functions or on the
  exact token value.
- Seam 1 — Remote access HTTP seam: requests through the real miso router with loopback and
  non-loopback peer addresses. Covers auth gate on HTML/API/image/SSE, 401 empty body, link
  issue/single-active/single-use/expiry/rotation, exchange cookie creation and redirect, 24-hour fixed
  expiry, last-seen updates, session list/revoke/revoke-all, sign-out, `LOCAL_ONLY` 403, same-origin
  rejection and SSE ending on revocation. Time is controlled through an injectable clock.
- Seam 2 — Frontend remote logic seam: pure logic functions in the existing node test harness cover
  local/remote view state, QR auto-refresh scheduling, address candidate selection, session row
  formatting and revoke/sign-out actions. Browser verification covers desktop wide and phone narrow
  viewports (390×844 and 360px), the real QR scan/exchange flow, light/dark, session expiry/revoke
  and dialogs fitting the viewport.
- Prior art: existing Go HTTP handler tests through the miso router, existing domain table tests
  with time injection, existing node frontend logic tests and scripted browser verification.
- QR encoder correctness is tested through the third-party library's behavior: the QR endpoint returns
  valid `image/svg+xml` for the active URL and the browser verification scans it with a real phone
  camera or decodes it.

## Required Skills

- `miso` — required by `AGENTS.md` for all implementation work: web handlers/middleware,
  configuration props, SQLite AutoMigrate and testing conventions. No additional technical skill.

## Acceptance Criteria

- [x] With default `server.host=127.0.0.1`, loopback access is unauthenticated and LAN clients cannot
      connect.
- [x] With `server.host=0.0.0.0`, loopback access stays unauthenticated and every non-loopback
      request without a session — `/`, static files, API, images and event stream — returns HTTP 401
      with an empty body.
- [x] Local Remote tab issues a two-minute single-use One-time Link, renders its QR and copyable URL,
      auto-refreshes while active, rotates on Refresh, and shows the disabled hint naming
      `server.host` when bound to loopback.
- [x] Scanning or opening the One-time Link creates a Remote Session in cookie
      `ticketbox_remote_session` (HttpOnly, SameSite=Strict, 24-hour Max-Age) and redirects to the
      web page; reused, expired or invalid links return 401.
- [x] Remote sessions use the full existing app (tickets, comments, images, edits, spawn, live event
      stream) at the same paths.
- [x] Remote Session expiry is fixed at 24 hours from login and is not extended by activity.
- [x] The local Remote tab lists active sessions (created, last seen, device, address) and revokes one
      or all after confirmation; sign-out on a remote device revokes its own session and clears its
      cookie.
- [x] Revoked or expired sessions fail the next request with 401 and their open event streams end.
- [x] Remote sessions cannot see the Remote tab or call link/session management endpoints (403
      `LOCAL_ONLY`).
- [x] QR origins use `ticketbox.remote.base-url` when set, otherwise auto-detected LAN IPv4 origins
      with the actual port, and offer a selector when several candidates exist.
- [x] Cross-origin mutating requests with a remote session are rejected; forwarded headers do not
      bypass the loopback check.
- [x] Phone verification through a real remote session at 390×844 and 360px passes for tickets,
      deleted, homes, comments, images, dialogs, sign-out and light/dark, with concrete blockers
      fixed; no horizontal overflow.
- [x] Tests at both agreed seams pass, `./scripts/check.sh` passes, and the existing embedded
      frontend remains the only UI.

## Out of Scope

- Internet exposure, port forwarding, tunnels (Tailscale/ngrok) or public DNS setup.
- HTTPS/TLS or self-signed certificates; plain HTTP is assumed on a trusted LAN.
- Username/password login, persistent remote keys, multi-user accounts or roles.
- Native macOS mobile UI or replacing the WebView; a second frontend.
- Standalone mobile redesign beyond concrete blockers found in verification.
- IPv6 LAN address auto-detection (an explicit base URL may still name an IPv6 host).
- Session persistence across server restarts beyond the DB rows themselves (sessions survive by row;
  One-time Links do not).

## Further Notes

- Domain glossary terms Local access, Remote access, One-time Link and Remote Session and ADR 0002
  record this design.
- The Ticket box status remark/session rules are unchanged; this spec only changes access to the
  server.
