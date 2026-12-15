# 01: Colored status labels

**What to build:** Ticket status labels get soft tinted color treatment across the three requested surfaces: the active table Status column badge, every option in the status filter menu as a small pill beside its checkbox, and the read-only Status field in the View dialog. Mapping is draft gray, ready green, followed blue, done purple, closed red; unknown or missing values fall back to gray. Every tone is readable in light and dark themes, label text still comes from server status metadata, and edit/create selects, status summary text and generic badges stay neutral. A pure frontend status-tone helper maps values to tones and is covered by frontend logic tests.

**Blocked by:** None (can start immediately).

**Repo:** dtc

**Status:** done

- [x] Table Status column badges render soft tinted pills for draft gray, ready green, followed blue, done purple and closed red.
- [x] Status filter menu options render the same tinted pill beside each checkbox while preserving order, selection, filtering and menu reuse behavior.
- [x] View dialog applies the status tint to its disabled Status field for the viewed ticket.
- [x] Light and dark theme tokens keep every tone readable; color supplements the visible server label.
- [x] Unknown or missing status values fall back to neutral gray.
- [x] Edit/Create status selects, native options, status summary text and generic Deleted/Unsaved badges remain unchanged.
- [x] Frontend logic tests cover all five mappings and unknown fallback; `scripts/check.sh` passes; frontend verification follows the reference.
