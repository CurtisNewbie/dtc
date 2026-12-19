# 03: Phone verification and mobile blocker fixes

**What to build:** Connect to the Ticket box as a real remote session on a phone-width viewport and
verify the same embedded page across all existing views and flows. Fix concrete mobile blockers
found — overflow, unreachable controls, dialogs that do not fit the viewport, unusable touch targets,
sign-out placement — without redesigning the narrow layout or adding a second frontend.

**Blocked by:** 01 Remote gate, One-time Link QR and Remote Session connection; 02 Remote Session management, revocation and sign-out

**Repo:** ticketbox

**Status:** done

- [x] Authenticated remote session verified at 390×844 and 360px across Tickets, Deleted, Homes, comments, images, ticket dialogs, unsaved-edit flows and Sign Out in light and dark themes; no horizontal overflow; all controls reachable with touch; dialogs fit viewport with scrolling body.
- [x] Every concrete blocker found is fixed in the existing frontend; Remote tab remains hidden remotely; local desktop view remains unchanged.
- [x] Frontend logic tests and browser verification cover the fixes; `./scripts/check.sh` passes.
