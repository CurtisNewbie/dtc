# 02: Remote Session management, revocation and sign-out

**What to build:** Add the local-only session management surface and remote sign-out. The local
Remote tab lists active unexpired Remote Sessions (created time, last seen time, device/user agent,
address), refreshes on tab activation and after mutations, and revokes one session or all after
confirmation. A remote session shows a header Sign Out button that confirms, revokes its own session
and clears the cookie. Revoked or expired sessions fail the next request with HTTP 401 and any open
event stream for that session ends; expired rows are pruned/omitted; last-seen time updates on
authenticated activity.

**Blocked by:** 01 Remote gate, One-time Link QR and Remote Session connection

**Repo:** ticketbox

**Status:** done

- [x] `GET /remote/sessions` (loopback only) returns unexpired sessions newest `createdAt` first with id, createdAt, lastSeenAt, userAgent, remoteAddr; expired rows are omitted/pruned; `POST /remote/sessions/revoke`, `POST /remote/sessions/revoke-all` and session sign-out work with validation/failure codes (`LOCAL_ONLY`, `VALIDATION_FAILED`, `REMOTE_SESSION_NOT_FOUND`); loopback-only management endpoints return 403 `LOCAL_ONLY` to remote sessions.
- [x] Local Remote tab sessions section shows rows with created, last seen, device and address; per-row Revoke and Revoke All require confirmation naming the target/consequence; list refetches after revoke and when the tab activates; tab leaving stops pending work.
- [x] Remote sessions show header Sign Out (local sessions do not); Sign Out confirms, calls `POST /remote/session/sign-out`, clears the cookie and ends access; loopback sign-out is a harmless no-op success.
- [x] Revoked or expired sessions get HTTP 401 on the next request and their open event streams close; last-seen time updates on authenticated requests; fixed 24-hour expiry still holds.
- [x] Tests at the remote HTTP seam cover list/revoke/revoke-all/sign-out, revocation/expiry immediate 401, SSE termination, last-seen updates, loopback-only 403 and own-session-only sign-out; frontend logic tests cover session view state and actions; browser verification covers revoke, revoke-all, sign-out and confirmation dialogs; `./scripts/check.sh` passes.
