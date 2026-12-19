# 01: Remote gate, One-time Link QR and Remote Session connection

**What to build:** Keep loopback as unauthenticated Local access and gate every non-loopback request
behind a Remote Session. Add the `server.host` exposure behavior, the `remote_session` table, the
local-only Remote tab with status, disabled hint, One-time Link QR + copyable URL, two-minute
single-use/rotation/auto-refresh, configured base URL or auto-detected LAN IPv4 origins with a
multi-address selector, the One-time Link exchange that creates a fixed 24-hour HttpOnly
SameSite=Strict cookie session, bare HTTP 401 for unauthenticated remote requests, and the local-only
rejection of the link endpoints from remote sessions (403 `LOCAL_ONLY`). Keep the single embedded
frontend; remote sessions see the full existing app including images and live event stream, with the
Remote tab hidden. Fix tests at the agreed HTTP and frontend logic seams plus browser verification.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] Default `server.host=127.0.0.1`: loopback works without auth; LAN cannot connect. `server.host=0.0.0.0`: loopback still needs no auth; every non-loopback request without a session (`/`, static, API, images, SSE) gets HTTP 401 with an empty body; forwarded headers never bypass the loopback check.
- [x] Local Remote tab visible locally and hidden on remote sessions: disabled state names `server.host` when bound to loopback; when listening it shows QR, copyable One-time Link URL, Copy action, expiry countdown, Refresh rotation and auto-refresh while active, stopping timers/in-flight work on leaving the tab.
- [x] One-time Link is at least 128-bit URL-safe token, expires after two minutes, single use, only one active at a time (new issue invalidates previous), in-memory only; QR SVG comes from a third-party encoder and encodes the exact shown URL.
- [x] QR origins: `ticketbox.remote.base-url` (env override, invalid value warned and ignored) when set, else auto-detected LAN IPv4 origins with the actual port; multiple candidates show a selector; no candidates gives `REMOTE_UNAVAILABLE`; malformed `baseUrl` or empty status gives `VALIDATION_FAILED` / disabled hint.
- [x] `GET /remote/connect?token=...` creates a Remote Session stored hashed in `remote_session` (id, token_hash, created_at, expires_at fixed `created_at+24h`, last_seen_at, user_agent, remote_addr), sets `ticketbox_remote_session` (Path=/, HttpOnly, SameSite=Strict, no Secure, Max-Age 24h) and redirects to the web page; invalid/used/expired/missing token returns 401 empty body; concurrent exchange creates at most one session; session survives backend restart within 24h; expiry is not extended by activity.
- [x] Remote sessions use the full existing app at existing paths (tickets, comments, images, edits, spawn, event stream); `POST /remote/link` and `GET /remote/link/qr` from a remote session return HTTP 403 `LOCAL_ONLY`; remote state-changing requests with a mismatched `Origin` host return HTTP 403.
- [x] Tests at the remote HTTP seam (including link single-use/expiry/rotation, cookie attributes, redirect, local/remote gate, `LOCAL_ONLY`, origin check) and frontend logic seam pass; desktop browser verification confirms QR issue/refresh/copy and real scan/exchange; `./scripts/check.sh` passes.
