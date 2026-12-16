# 02: Remove and renumber image placeholders

**What to build:** Removing an image in New Ticket or Edit Ticket removes every occurrence of its
`[imagek]` Image Placeholder, renumbers every later placeholder and thumbnail label to stay
consecutive with image order, and leaves all other description text and spacing unchanged. Restored
unsaved drafts keep tokens and labels consistent.

**Blocked by:** 01 (Add image placeholders when attaching images)

**Repo:** dtc

**Status:** done

- [x] Removing an image removes every occurrence of its `[imagek]` placeholder from the description.
- [x] Removing an image renumbers every later `[imageM]` occurrence exactly once and updates
      remaining thumbnail labels.
- [x] Removing or renumbering placeholders leaves all other description text and spacing unchanged.
- [x] Unsaved draft restore keeps placeholder tokens, labels, and image order consistent.
- [x] Pure frontend logic tests cover removal, one-pass renumbering, repeated tokens, and label
      updates; check script passes.
