# 03: View dialog Spawn control

**What to build:** On the View Ticket dialog of a Ready, non-deleted ticket, the footer shows an
agent dropdown (only `opencode`, selected by default) and a `Spawn` button. Clicking Spawn calls
the spawn endpoint, disables view actions while pending, shows failures inline in the view dialog,
and closes the dialog on success. Draft, followed, done, closed and deleted tickets show no Spawn
control. No client-side path or Home validation is added.

**Blocked by:** 02: Spawn endpoint

**Repo:** dtc

**Status:** done

- [x] Spawn button and agent dropdown appear only for ready non-deleted tickets; dropdown sends
      `agent: "opencode"`.
- [x] Pending disables view actions; error message from the endpoint appears inline; success
      closes the view dialog.
- [x] Frontend logic tests cover spawn visibility, agent default/payload, pending/error state;
      browser verification of the flow passes; embedded frontend checks and check script pass.
