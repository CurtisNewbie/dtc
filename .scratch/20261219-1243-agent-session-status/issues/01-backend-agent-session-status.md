# 01: Backend agent session status detection and API

**What to build:** Poll the local OpenCode v2 service every 2 seconds for running attached agents (stored Spawn session ids and followed-remark session ids), derive each agent's session status (waiting, working, idle, error) with descendant and precedence rules, expose the status on Agent Attachments, add a whole-box distinct-agent summary endpoint, emit the existing agent-attachments-changed event on status changes, and degrade to unknown gracefully when OpenCode or a session is unavailable. No schema change.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] 2-second checker with immediate startup check, skip when no running attachments, clean shutdown.
- [x] Running attached sessions mapped to waiting/working/idle/error per precedence and descendant rules; non-running and unknown get empty status.
- [x] Waiting from forms and permission requests; working from active sessions; error from failed outcome; idle otherwise.
- [x] Missing/unhealthy service, failed required requests, or missing session degrade to unknown without breaking lists.
- [x] `GET /ticket/agent-summary` returns `{attached, states:[{value,label,count}]}` for whole non-deleted box, distinct by session id, four ordered states, zeros when none.
- [x] Attachment responses in list/attachment include additive `sessionStatus` and `sessionStatusLabel`.
- [x] Status changes emit existing agent-attachments-changed event for affected ticket ids.
- [x] Go boundary/domain tests with fake OpenCode service and fake launcher, web handler tests, misoapi/API docs regenerated, full check passes.
