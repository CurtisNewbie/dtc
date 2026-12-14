# 02: Remarks on entering followed and done

**What to build:** A status move into followed or done may carry one optional remark — what the agent is doing, what it finished. The remark is stored in its own column, trimmed, and returned on every ticket entry. Leaving followed for ready or closed keeps the note; entering followed again replaces it; a remark sent with any other target is rejected. The ticket dialog asks for the note when the chosen target is followed or done, and shows a read-only row for each remark that exists, in any status including deleted. Deletion and restore never clear a remark.

**Blocked by:** 01 (the followed status and the lifecycle it changes).

**Repo:** dtc

**Status:** done

- [x] A move into followed stores the trimmed remark in `followed_remark`; a move into done stores it in `done_remark`.
- [x] A move without a remark into followed or done succeeds and leaves the column empty.
- [x] A non-empty remark with a target other than followed or done is rejected with `VALIDATION_FAILED` and changes nothing.
- [x] Leaving followed for ready or closed keeps `followed_remark`; entering followed again replaces it.
- [x] Deleting and restoring a ticket never change status or either remark.
- [x] The ticket entry carries `followedRemark` and `doneRemark`, empty when unset, on both the list and the single-ticket responses.
- [x] Existing rows survive `AutoMigrate` with empty remarks; a done ticket written before the change shows no done remark.
- [x] A move to followed or done confirms with an optional Remark box in the confirmation; a move to ready or closed confirms without it; confirming sends the remark, cancelling reverts the select.
- [x] The dialog shows a read-only remark row only when the matching remark is non-empty, in any status including deleted.
