# 01: Home Option API and Homes tab

**What to build:** A Home Option table and HTTP API let the owner list, search, add, rename and logically delete curated Home values, and a new Homes tab after Deleted in the web UI exposes the full lifecycle. Home Options start empty, keep active names unique ignoring case, order newest first, hide deleted options permanently with no restore, and never modify Tickets or constrain the free-text Ticket Home field.

**Blocked by:** None (can start immediately).

**Repo:** dtc

**Status:** done

- [x] The Home Option table is added by `AutoMigrate` with the spec's columns and index, starts empty, and leaves the Ticket table and ticket-only audit hooks unchanged.
- [x] `GET /home-option/list` returns active entries newest first with paging defaults/limits, literal case-insensitive substring search, `maxNameLen` 512 and empty arrays; invalid paging returns `VALIDATION_FAILED`.
- [x] `POST /home-option/create` trims, validates, preserves casing, rejects blank/over-length/duplicate active names case-insensitively with `VALIDATION_FAILED`, and returns the created entry.
- [x] `POST /home-option/update` renames only an active option under the same validation and uniqueness rules (allowing its own case change), leaves Tickets unchanged, and returns `HOME_OPTION_NOT_FOUND` for unknown or deleted ids.
- [x] `POST /home-option/delete` logically hides the option, is idempotent, returns `HOME_OPTION_NOT_FOUND` for unknown ids, excludes deleted rows from listing, and allows re-adding the same name as a new active id; no restore endpoint exists.
- [x] The Homes tab sits after Deleted, lists Name/Created At/Updated At/Actions newest first with pagination, keyword search on settled any-non-empty trimmed input (300ms debounce, literal substring), Reset, Refresh, and existing dark-mode/dialog/confirmation/Title Case conventions.
- [x] Add Home creates and refreshes; Edit renames through confirmation and refreshes; Delete confirms target/consequence and refreshes; pending writes disable triggers and failures stay in the dialog.
- [x] Generated API documentation includes the Home Option endpoints; domain and HTTP handler tests cover the agreed seams; frontend logic/UI is verified per the frontend-verification reference and the repository check script passes.
