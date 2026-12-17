# 02: Spawn endpoint

**What to build:** A `POST /ticket/spawn` API starts an agent on a Ready ticket. Given a ticket id
and agent (`opencode` only), it validates the ticket and its matching active Home Option absolute
path, resolves `tmux` and `opencode` through the user's login shell PATH, picks the most recently
active tmux session, and adds a new window named `dtc-<first 8 record id chars>` at the absolute
path. The window launches interactive opencode with a generated `ses_` base32 session id and the
first user message built from the ticket id and the Home Option extra prompt, passed literally
without shell interpolation. The endpoint leaves the ticket unchanged and returns the ticket,
agent, session, tmux session and window identifiers. Failures return the spec's failure codes and
messages; if no tmux session exists it rejects instead of creating one.

**Blocked by:** 01: Home Option spawn fields

**Repo:** dtc

**Status:** done

- [x] `POST /ticket/spawn` accepts `{id, agent}` and returns `{ticketId, agent, sessionId,
      tmuxSession, windowName}`; validates agent, ticket exists/not deleted/status ready, active
      Home Option case-insensitive match, non-empty absolute existing-directory path.
- [x] Session selection, window naming, cwd, environment-passed launch arguments, prompt template
      with placeholder substitution/omission, literal special characters, and generated session id
      format match the spec; no tmux session rejects; missing tools reject; tmux failures map to
      `SPAWN_FAILED`.
- [x] Spawn performs no database writes and changes no ticket status/fields; repeated calls work.
- [x] Go tests cover all failure codes and the successful launch through a fake launcher seam
      (no real tmux/opencode); misoapi-generated registration/docs updated; check script passes.
