**Status:** done

## Problem Statement

A Ticket description is plain text. Users cannot attach Ticket Images or diagrams that explain an idea, and an agent reading tickets over the HTTP API receives no image files it can inspect.

## Solution

Add **Ticket Images**: images attached to a Ticket's description. Users paste, pick or drop images in the create and edit dialogs, see thumbnails beneath the description textarea and preview them in a dialog; the view dialog shows the same thumbnails and preview. The server stores image bytes in SQLite, returns ordered image metadata with a download URL in every ticket entry, and serves the bytes on a download endpoint. An agent reads the metadata from a ticket entry and curls each URL into a temporary folder. Unsaved edits keep staged images, discarding an unsaved edit releases them, and a sweep deletes abandoned unbound images after seven days.

## Repos

- dtc — base `main`

## User Stories

1. As a user creating a Ticket, I want to paste an image from my clipboard into the description editor, so that a visual idea is captured with the ticket.
2. As a user, I want to choose image files with a file picker in the description editor, so that an existing image or diagram can be attached.
3. As a user, I want to drag and drop image files onto the description editor, so that attaching an image does not require saving it first.
4. As a user, I want an uploaded image shown as a thumbnail beneath the description textarea, so that I can confirm what is attached without changing my description text.
5. As a user, I want to click a thumbnail in the create, edit or view dialog to preview the image in a dialog, so that I can inspect it before or after saving.
6. As a user editing a Ticket, I want to remove an attached or staged thumbnail before saving, so that mistakes can be corrected.
7. As a user creating a Ticket with images, I want the images attached in the order I added them, so that the ticket reads in my intended sequence.
8. As a user editing a Ticket, I want adding and removing images to save atomically with the field edits, so that a failed save leaves neither half-applied images nor half-applied text.
9. As a user viewing a Ticket, I want its images shown as thumbnails with the same preview, so that the description and its images are readable together.
10. As a user uploading an image that is too large, unsupported, over the per-ticket limit or otherwise refused, I want a clear error from the server, so that I know why the image was not attached without losing my text.
11. As a user composing or editing a Ticket, I want unsaved edits to keep my staged images, so that closing and reopening the dialog or reloading the browser restores the draft with its thumbnails.
12. As a user discarding an unsaved edit, I want its unbound images released, so that abandoned uploads do not stay stored.
13. As a user, I want abandoned uploads not referenced by any Ticket or unsaved edit deleted after seven days, so that the ticket box does not accumulate unreachable image data.
14. As an agent reading a Ticket entry, I want ordered image metadata with download URLs, so that I can curl each image into a temporary folder and read it alongside the ticket text.
15. As an agent reading a Ticket entry, I want existing image metadata still present when I omit image ids from an update, so that a text-only update does not silently remove images.
16. As an agent, I want image downloads to work for Tickets in any Status, including deleted Tickets listed in the deleted view, so that the metadata I read is always usable.
17. As a user deleting and restoring a Ticket, I want its images to stay with it, so that a reversible delete does not lose Ticket Images.
18. As a maintainer, I want the ticketbox agent skill and generated API documentation to explain image metadata and download, so that agents use the feature correctly.

## Implementation Decisions

- A Ticket Image is owned by one Ticket's description. Comments stay text-only, and description text gains no inline image markers or Markdown.
- Image bytes are stored in SQLite in a dedicated blob table managed by GORM AutoMigrate, alongside immutable metadata. No filesystem store is introduced.
- Allowed content types are detected from uploaded bytes: `image/png`, `image/jpeg`, `image/gif`, `image/webp`. Limits are 10 MiB per image and 20 images per Ticket. The server enforces types, size and count; the frontend does not copy these limits into client-side gates and displays the server error instead.
- The browser uploads an image immediately when it is pasted, picked or dropped, through a multipart upload endpoint that creates an unbound Ticket Image and returns its metadata. A dialog cannot save while an upload is in flight; a failed upload surfaces the server error and adds nothing; a succeeded upload adds a thumbnail beneath the description textarea.
- Create and update requests carry an ordered `imageIds` list. Create attaches those unbound images in that order. Update treats an omitted or null `imageIds` as "leave attached images unchanged" and an explicit `[]` as "remove all"; when provided, the list is the complete desired set: new ids are attached in list order, omitted previously attached images are detached and their rows deleted, and positions are contiguous from zero. No reorder UI exists; new images append in addition order.
- Ticket Image mutations are atomic with ticket field edits: validation failure or any database failure during create or update leaves the Ticket row and all Ticket Images as they were. Removed rows are deleted only after the ticket update succeeds.
- Ticket delete and restore never change Ticket Images. Downloads and metadata remain available for Tickets in every Status, including deleted Tickets.
- The description editor supports paste, file picker and drag/drop with the same upload-and-thumbnail flow. Pasted files are not filtered by type in the frontend; the server refuses unsupported types and the error is shown. Thumbnails sit beneath the textarea with a remove control; clicking one opens a preview dialog that fits the viewport and scrolls its body. The view dialog renders the same ordered thumbnails and preview dialog.
- Unsaved edits for new and existing Tickets store an ordered `imageIds` list. Draft responses resolve those ids into ordered image metadata so a restored draft can render thumbnails. Draft validation accepts only existing image ids that are unbound or already attached to that draft's Ticket, unique, at most twenty. A new-ticket draft with image ids may omit title or description; without images it keeps the existing title and description requirement. Discarding a draft removes the draft row and then deletes its unbound images that no other draft references; attached images are untouched.
- Abandoned unbound images are swept when older than seven days, both by the hourly scheduled sweep and once at startup. An unbound image referenced by any remaining unsaved edit is protected; attached images are never swept. Expired draft rows are removed before the image sweep runs.
- The domain layer owns all image lifecycle orchestration: upload validation and row insertion; create/update ticket locking, validation, transaction, attach/detach and ordering; draft save/discard release; sweep ordering. A shared image-lifecycle lock serializes ticket image changes, draft save/discard, and sweeps, with the existing per-ticket keyed lock acquired inside it; ticket image changes and draft/discard/sweep table and image changes run in SQLite transactions. Upload takes no ticket lock. Downloads are read-only queries. No cache exists. HTTP handlers only decode requests, call one domain operation and encode results.
- Generated API documentation and the ticketbox agent skill document the metadata shape, download URL form and the curl-into-a-temporary-folder workflow. Regenerated API artifacts ship in the same change that moves handlers or DTOs.

## Contracts

### Data

`ticket_image` table:

| Column | Type | Null / default | Meaning |
|---|---|---|---|
| `record_id` | text, primary key, 27 characters | not null | Application-generated Ticket Image id and public handle |
| `ticket_record_id` | text, indexed | nullable | Owning Ticket handle while attached; NULL while unbound |
| `position` | integer | not null, default 0 | Zero-based order among the owning Ticket's images; contiguous per attached Ticket, enforced in code |
| `filename` | text | not null | Sanitized basename, at most 255 runes; generated fallback when the upload provides none |
| `content_type` | text | not null | One of `image/png`, `image/jpeg`, `image/gif`, `image/webp`, detected from bytes |
| `size` | integer | not null | Byte length of `data` |
| `data` | blob | not null | Exact uploaded image bytes |
| `created_at` | timestamp | not null | Creation time; sweep age is measured from it |
| `updated_at` | timestamp | not null | Last attach/detach change |

Index intent: `(ticket_record_id, position)` serves entry assembly; an index on `(ticket_record_id, created_at)` supports unbound retention scanning.

Cardinality and uniqueness: `record_id` identifies exactly one row and is unique through the primary key. One image row belongs to zero or one Ticket; one Ticket owns zero to twenty images. An image id appears at most once on a Ticket, and attached positions are unique and contiguous from zero; uniqueness and contiguity are enforced by the domain layer when attaching.

Ticket Image JSON metadata:

| Field | Type | Meaning |
|---|---|---|
| `id` | string | Ticket Image `record_id` |
| `filename` | string | Sanitized upload filename or generated fallback |
| `contentType` | string | Stored content type |
| `size` | integer | Byte length |
| `url` | string | Relative download URL `/ticket/image?id=<id>` |

Ticket entries add `images`: always an array (empty when none), ordered by `position` ascending, each item in the metadata shape. This applies to every Entry response, including list, deleted list, create, update, status changes, delete and restore.

Create request adds optional `imageIds: string[]`; absent or empty means no images. Update request adds optional `imageIds: string[]`; absent or null means unchanged, `[]` means remove all, otherwise it is the complete ordered image set.

Unsaved edit save requests add optional `imageIds: string[]`, defaulting to empty for backward compatibility with existing drafts. Unsaved edit entries add `images: TicketImage[]`, resolved from their stored `imageIds` in order; ids that no longer resolve are omitted.

### Interfaces

| Call | Contract | Failure codes |
|---|---|---|
| `POST /ticket/image` | `multipart/form-data` with one `file` part; stores one unbound Ticket Image; returns standard JSON envelope whose data is Ticket Image metadata | `VALIDATION_FAILED`: missing/unreadable file, over 10 MiB, unsupported detected content type |
| `GET /ticket/image?id=<id>` | Success returns raw bytes with stored `Content-Type`, `Content-Length`, and an inline `Content-Disposition` using the sanitized filename; failures use the standard JSON envelope | `VALIDATION_FAILED` for missing id; `TICKET_IMAGE_NOT_FOUND` for unknown id |
| `POST /ticket/create` | Existing fields plus optional `imageIds`; creates Ticket and attaches unbound images in order atomically; returns Entry with images | Existing codes plus `VALIDATION_FAILED` for missing/duplicate/over-limit/foreign ids; `TICKET_IMAGE_NOT_FOUND` for unknown ids |
| `POST /ticket/update` | Existing fields plus optional `imageIds` with omitted-versus-empty semantics; returns Entry with images | Existing codes including `TICKET_READ_ONLY` plus image validation codes above |
| `GET /ticket/list`, `GET /ticket/deleted` | Entries include ordered `images` metadata | Existing codes |
| `POST /ticket/status`, `POST /ticket/delete`, `POST /ticket/restore` | Unchanged behavior; returned entries include current images; Ticket Images untouched | Existing codes |
| Unsaved edit save/get/list/discard calls | Save requests accept `imageIds`; get/list entries return resolved `images`; discard releases eligible unbound images | Existing codes plus `VALIDATION_FAILED` for malformed/duplicate/over-limit/foreign draft image ids; `TICKET_IMAGE_NOT_FOUND` for unknown ids |

Filename sanitization: strip directory components, remove control characters and path separators, trim, fall back to `image.<extension>` derived from the detected content type when empty, and cap at 255 runes. Image bytes and metadata are immutable after upload.

### Config

No new configuration keys. Limits and retention are fixed domain constants owned by the server: 10 MiB per image, 20 images per Ticket, 7-day unbound retention, allowed content types `image/png`, `image/jpeg`, `image/gif`, `image/webp`. Changing any requires a code change; the frontend receives refusals as server errors rather than mirroring these values.

## Invariants

- Every Ticket entry carries `images` as an array ordered by `position`; none is serialized as null.
- An image row is attached to at most one Ticket, and a Ticket reports each image id at most once with contiguous positions from zero.
- Uploaded bytes never change. Images cannot be renamed, replaced, reordered or edited after upload.
- A failed create or update changes neither the Ticket nor any Ticket Image rows.
- An update with omitted or null `imageIds` preserves every currently attached image.
- Attached images survive status changes, Ticket delete and Ticket restore; only an explicit update removal deletes an attached image row.
- An unbound image referenced as an unsaved edit image id is never sweep-deleted. An attached image is never sweep-deleted.
- Discard removes the unsaved edit row before releasing unbound unreferenced images, and never deletes an image referenced by another unsaved edit.
- Ticket field edit rules also govern Ticket Image changes: draft and ready non-deleted Tickets accept them; followed, done, closed and deleted Tickets reject them with `TICKET_READ_ONLY`.
- Browser-visible limits come from server responses, never a copied frontend allowlist or size constant.

## States and Failure

Ticket Image lifecycle:

- **Unbound**: uploaded, `ticket_record_id` NULL, not attached to any Ticket. May be referenced by one or more unsaved edits.
- **Attached**: owned by one Ticket with a position. Remains attached through Ticket delete/restore and status changes; survives until removed by an update.
- **Deleted**: an unbound image is deleted by discard release (when unreferenced) or the seven-day sweep; an attached image row is deleted by an update that omits it. Deleted rows are gone, with no restore path.

Upload has no idempotency key: each successful request creates one new image row. Creating or updating a Ticket with an image id list is atomic inside one SQLite transaction under the shared image-lifecycle lock and the Ticket's keyed lock; validation runs before writes, and any failure rolls back both ticket fields and Ticket Image changes. Discard removes the unsaved edit row first, then deletes its unreferenced unbound images in the same transaction, so a failure leaves both the draft and its images as they were for the sweep to handle later. The sweep first deletes expired unsaved edits, then deletes unbound images older than seven days not referenced by any remaining ticket or new-ticket edit payload in one transaction. No retry boundary or partial success exists inside a single upload or ticket save.

## Boundaries

No external systems are called. SQLite is the only store and is owned by this application. Two HTTP client boundaries consume the API: the embedded frontend sends multipart uploads and JSON create/update/draft requests; an agent reads ticket entries and sends GET requests for image download URLs into its own temporary folder. There is no authentication, matching the existing local-only API. Ordering across the boundary is the entry array order; download URLs are relative and resolve against the box's base URL, so an agent is responsible for writing downloaded bytes into its temporary folder. No cache exists to invalidate.

## Testing Decisions

Good tests exercise observable behavior through public seams, use independent expected values and avoid reaching into private helpers or asserting table layout directly except where the contract names a persisted guarantee.

Seams agreed for this feature:

1. **HTTP API seam** through the existing test router and a temporary SQLite database: upload multipart images (valid types, oversize, unsupported), create and update image sets including omitted-versus-empty and order, entry image metadata on list and deleted list, raw download bytes and headers, error codes, read-only rejection, and unsaved edit save/get/discard image behavior. This catches the public contract and serialization; it misses scheduled sweep timing and browser DOM behavior.
2. **Domain seam** through exported domain operations against real SQLite with an injectable clock/time parameter: Ticket Image transaction rollback, detach deletion after success, ordering, unbound retention sweep with draft protection and expired-draft-first ordering, discard release of unreferenced images, read-only precedence, image-only draft viability, locking/serialization and deleted-ticket image retention. This catches lifecycle and cleanup invariants.
3. **Frontend pure logic seam** through the existing UMD logic module and its Node test runner: normalization of ticket/draft image metadata, merging staged and existing images in order, add/remove helpers, and upload-in-flight/save eligibility predicates. It misses DOM rendering and drag/drop wiring, which are covered by the repo's frontend verification pass against a running isolated instance.

Existing prior art: SQLite-backed domain tests and router-based handler tests in Go, plus Node `node:test` tests over pure frontend helpers. The repo check script must pass, including generated API drift, inline script syntax, status-tone contrast and frontend tests.

## Required Skills

None — the repo's AGENTS.md already requires `miso` for every task. Workflow skills `tdd` and `code-review` are owned by the dev-flow lane.

## Acceptance Criteria

- [x] Ticket Image storage is created by AutoMigrate; multipart upload validates actual content type and size, stores bytes, and returns metadata; download returns exact bytes with stored content type and headers, using the documented error codes.
- [x] Creating a Ticket with image ids attaches unbound images in order atomically; updating with an explicit list replaces/adds/removes atomically; omitting image ids preserves existing images; invalid, duplicate, foreign or over-limit lists fail without side effects; read-only Tickets refuse changes.
- [x] Every Ticket entry, including list, deleted list, status, delete and restore responses, includes ordered `images` metadata with relative download URLs and an empty array when none.
- [x] Create/edit dialogs support paste, file picker and drag/drop; thumbnails render beneath the description with remove in edit; clicking a thumbnail opens a viewport-fitting preview dialog; the view dialog shows thumbnails and preview; upload failures show the server error; save is blocked while an upload is in flight.
- [x] Unsaved new and existing edits persist ordered image ids and restore metadata; discarding releases unbound images that no other draft references; attached images remain.
- [x] Hourly and startup sweeps delete unbound images older than seven days while preserving draft-referenced, attached and deleted-Ticket images.
- [x] Ticket delete and restore leave images usable, and downloads work for deleted Tickets in the deleted list.
- [x] The ticketbox agent skill and generated API documentation explain image metadata and curling download URLs into a temporary folder.
- [x] Tests at the three agreed seams pass, the repo check script passes, and frontend verification covers the create, edit and view dialogs.

## Out of Scope

- Images on comments or Home Options.
- Inline Markdown or HTML embedding, captions, alt text, reordering UI, or thumbnail generation.
- Replacing or editing image bytes after upload.
- Authentication or authorization changes.
- Permanent Ticket deletion.
- Configurable image limits or retention.
- Server-side materialization of images into temporary folders; the agent downloads the URLs itself.

## Further Notes

- The glossary defines **Ticket Image**; keep ticket, status and unsaved-edit vocabulary consistent with it.
- SQLite stores blobs directly; avoid loading image bytes when assembling ticket entry metadata. Entry assembly should fetch metadata only, and download should read the single requested row.
- The generated API documentation is checked for drift, so handler/DTO changes and the regenerated artifacts belong in the same change.
