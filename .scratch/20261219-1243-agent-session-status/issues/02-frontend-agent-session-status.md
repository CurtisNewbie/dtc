# 02: Frontend agent session summary bar and row indicators

**What to build:** Show prototype variant A (Summary Bar) on the Tickets tab only: total Agents Attached and the Waiting for Confirmation, Working, Idle, Error breakdown from the backend summary, refreshed live. Show each ticket row's session status pill in the wide table and narrow Status Groups layout (waiting unmistakable with text and icon), plain Agent Attached with no session pill for running-unknown, no indicator for non-running, and the state or Status Unavailable in the View dialog Agent Attachment Status row. Add pure frontend logic tests and browser verification.

**Blocked by:** 01 Backend agent session status detection and API

**Repo:** ticketbox

**Status:** done

- [x] Summary Bar above Tickets filters: total + four labeled state counts in server order, waiting highlight when non-zero, accessible labels, zero state; hidden on Deleted/Homes.
- [x] Summary refreshes live on agent-attachments-changed events, manual refresh/auto-refresh, and opening Tickets tab; summary failure hides bar without page error.
- [x] Wide table and narrow Status Groups rows show the state pill: waiting text+icon warning tone, working spinner, idle dot, error icon; replaces existing agent indicator for known states.
- [x] Unknown running shows plain Agent Attached with no session pill; non-running shows no indicator; Deleted rows show none.
- [x] View dialog Status row shows state pill for known, Status Unavailable for running unknown, Not Running for stopped.
- [x] Pure frontend logic tests at the existing node test seam; browser verification wide + narrow (390×844, 360px), live updates, light/dark, no overflow, Homes/Deleted unchanged; full check script passes.
