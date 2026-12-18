# 01: Agent Attachment

**What to build:** A Ticket remembers the agent created for it by its latest Spawn as an Agent
Attachment. A Spawn batch creates one shared agent spawn record linked from every Ticket in the
batch; a later Spawn replaces a Ticket's link and removes orphaned agent spawn records. Attachments
clear when a Ticket moves to Done, returns to Ready, is Closed or is Deleted, and survive Ready to
Followed; recording or clearing an attachment does not change Ticket fields or Updated At. A
backend checker runs one batched tmux query at startup and every 3 seconds, keeps Running or Not
Running in memory, and emits `agent-attachments-changed` over SSE with affected Ticket ids when
state changes. Ticket list entries carry `agentAttachment` with agent, tmux session, window name
and running state. The View dialog shows agent name, tmux session, window name, Running or Not
Running and a Show Agent button only while Running; it updates from the SSE event. Show Agent
selects the tmux window for attached clients, opens macOS Terminal attached to the session and
window when no client is attached, and rejects missing or stopped agents with the specified error
codes.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] Spawn records one shared Agent Attachment for all Tickets in its batch, replacing each
      Ticket's previous attachment; orphaned agent spawn records are deleted.
- [x] A failed attachment persistence after tmux window creation kills the new window best-effort
      and leaves no attachment.
- [x] Attachments clear on Done, Ready, Closed and Delete, survive Ready to Followed, and restore
      leaves no attachment.
- [x] Recording or clearing an attachment does not change Ticket Title, Home, Description, Status
      or Updated At.
- [x] Startup and 3-second background checks derive Running or Not Running from one batched tmux
      query, cache it in memory, skip tmux when no attachments exist, treat tmux failure as Not
      Running, and emit `agent-attachments-changed` with affected Ticket ids on change.
- [x] Ticket list entries include `agentAttachment` or null with agent, tmux session, window name
      and running state.
- [x] Show Agent returns `tmux` or `terminal`, rejects no attachment, not running and command
      failures with the spec error codes, and flips cached state on a missing or dead window.
- [x] The View dialog shows the attachment details and Show Agent only while Running, and updates
      from SSE without manual refresh; the ticket table row is unchanged.
