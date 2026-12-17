---
name: ticketbox
description: Read and move tickets in the local ticketbox over HTTP — list the ready ones, take one into followed, finish it into done, hand a bad one back to ready, or append comments at key stages. Use this whenever the user mentions ticketbox or the ticket box, talks about ready/draft/followed/done tickets, asks what is ready to pick up, asks you to start, take, follow or finish a ticket, asks you to comment on a ticket, or gives a ticket record id, even when they never name the API. Not for remote trackers such as Jira or GitHub issues.
---

# Ticket box

ticketbox is a local ticket box. One ticket records an idea together with the approach already decided for
working on it: `title`, `home` (the repo it belongs to), `description` (the approach) and `status`.
Agents read tickets here, move them along and append comments; the user creates them.

Base URL is `http://127.0.0.1:7788` unless `conf.yml` sets another port. There is no auth. Every
response is `{errorCode, msg, error, data}`, and `error: true` means the call failed. A refused
connection means the box is not running — ask the user to start it (`go run .` in the ticketbox repo)
instead of starting a server yourself.

Lifecycle:

- `draft → ready → followed → done` is the forward path. Work passes through `followed`: a move
  straight from `ready` to `done` is refused.
- from `followed` a ticket may also go back to `ready`.
- `closed` can be entered from draft, ready or followed, and only reopens to `draft`.
- `done` is terminal and read-only.

## 1. See what is ready

```sh
curl -s 'http://127.0.0.1:7788/ticket/list?status=ready&page=1&size=50' \
  | jq '.data.tickets[] | {id, home, title}'
```

`size` defaults to 15; a request above 200 is rejected rather than trimmed, so 200 is the ceiling.
`page` starts at 1 and `page=0` means the first page. `status` is optional — leave it out and you get
every status, drafts included — so always pass `status=ready` for this queue.

## 2. Narrow to one repo

`home` is a case-insensitive substring filter over the home column only, so it also finds a home
stored as `curtisnewbie/miso`:

```sh
curl -s 'http://127.0.0.1:7788/ticket/list?status=ready&home=miso&page=1&size=50' \
  | jq '.data.tickets[] | {id, title, description}'
```

`q` is the other filter. On its own it searches title, home and description together; next to a
`home` filter it searches title and description only, because the repo is already fixed and a home
match would just re-match whatever the filter caught. Use `home` when the user names a repo, `q`
when they name a word.

## 3. Take a ticket into followed

The `id` in the response is the record id. There is no get-by-id call, so when the user hands you an
id, find it through `/ticket/list`: fetch without `status` and page until the entry with that id
shows up. List entries exclude comments. Before you write code, read the ticket's `description` — it
holds the approach already chosen — and read its comments newest first with
`GET /ticket/comments?id=<recordId>` (step 6), because they may carry clarifications and
constraints. Then move the ticket to `followed`:

```sh
curl -s -X POST 'http://127.0.0.1:7788/ticket/status' \
  -H 'Content-Type: application/json' \
  -d '{"id":"201M9SR9ZX1ACCWSRVHM6RW6PY0","status":"followed","remark":"session=ses_2fQ9xRk1"}'
```

The remark is required by this workflow even though the API accepts it empty. It holds only your
agent session id — `$OPENCODE_SESSION_ID` under opencode — in the form `session=<id>`. When no
session id exists, put the agent and model name there instead; keep the key. Nothing else belongs in
the remark.

While a ticket is `followed`, its title, home and description are frozen — `/ticket/update` answers
`TICKET_READ_ONLY`. The text is the user's, so do not rewrite it even where it is editable: say what
needs correcting and hand the ticket back to ready (step 5).

Every entry also carries `status`, `nextStatuses` and `editable`. Read them instead of guessing which
move is legal.

## 4. Finish it into done

```sh
curl -s -X POST 'http://127.0.0.1:7788/ticket/status' \
  -H 'Content-Type: application/json' \
  -d '{"id":"201M9SR9ZX1ACCWSRVHM6RW6PY0","status":"done","remark":"Dialog closes after save and list refreshes"}'
```

The remark is a short summary of what was done and verified. Do not include the repo or session
id. A remark is written only by the move that enters
followed or done, and there is no way to edit it afterwards — `done` is terminal — so say the true
thing the first time.

## 5. Hand it back to ready

A ticket that is wrong, unclear, already solved, not worth doing, or blocked does not belong in
followed. Confirm with the user first — one sentence on why, since they wrote the ticket — and only
then move it back:

```sh
curl -s -X POST 'http://127.0.0.1:7788/ticket/status' \
  -H 'Content-Type: application/json' \
  -d '{"id":"201M9SR9ZX1ACCWSRVHM6RW6PY0","status":"ready","remark":""}'
```

The remark must be empty for any target other than followed or done, or the call fails with
`VALIDATION_FAILED`. The followed remark is kept as history and is replaced if the ticket is taken
again.

## 6. Append and read comments

Comments are append-only notes an agent attaches to a ticket beyond the status remark. They give the
user two things: a short view of where work stands without reading the terminal, and durable context
from the user that the ticket should remember.

Append a stage comment at each key point so the ticket alone shows the work's progress:

- **Plan confirmed** — the plan, spec, or tickets are written and confirmed with the user (for example,
  `Plan confirmed: .scratch/20261217-1200-ticketbox-comments/spec.md`).
- **Implementation done** — the code changes are complete (for example,
  `Implementation done: branch ticketbox-comments`).
- **Review started** — review of the change begins (for example,
  `Review started: branch ticketbox-comments`).
- **Handover ready** — the change is ready for user review (for example,
  `Handover ready: branch ticketbox-comments, worktree ../ticketbox-ticketbox-comments`).
- **Merged** — the change lands (for example, `Merged: ticketbox-comments into main`).

Write the stage and the most useful reference — a spec or plan path, branch, worktree, or merge
target — in one short factual line. Leave running detail and reasoning in the terminal; the comment
is a signpost, not a log.

Use comments also for durable context the user gives you while working on the ticket — a
clarification, new constraint, scope change, or user decision that the ticket should remember beyond
the original description. Add one when that happens, in the user's terms, and keep it short and
factual.

Append one in any status except deleted — draft, ready, followed, done and closed all accept it:

```sh
curl -s -X POST 'http://127.0.0.1:7788/ticket/comment' \
  -H 'Content-Type: application/json' \
  -d '{"id":"201M9SR9ZX1ACCWSRVHM6RW6PY0","content":"User clarified: the home filter must stay case-insensitive."}'
```

The response data is the created comment `{content, time}`. Content is trimmed and must not be
empty; there is no length cap. Appending leaves the ticket's `updatedAt` and other fields unchanged.
Comments cannot be edited or deleted, and they are not included in ticket entries.

Read a ticket's comments newest first, including for a deleted ticket:

```sh
curl -s 'http://127.0.0.1:7788/ticket/comments?id=201M9SR9ZX1ACCWSRVHM6RW6PY0' \
  | jq '.data.comments[]'
```

Each comment carries `content` and `time` (the server time it was added, serialized like the
ticket's `createdAt`/`updatedAt`). A ticket with no comments returns an empty `comments` array.

## Core endpoints

| Call | Purpose |
|---|---|
| `GET /ticket/list?status=ready&home=<repo>&q=<word>&page=1&size=50` | list tickets, filtered and paged |
| `POST /ticket/status` `{id, status, remark}` | move one ticket along |
| `POST /ticket/comment` `{id, content}` | append a comment to a ticket |
| `GET /ticket/comments?id=<recordId>` | read a ticket's comments, newest first |
| `GET /ticket/image?id=<imageId>` | download a Ticket Image's raw bytes |

## Ticket Images

Every ticket entry carries an `images` array ordered by the ticket's intended image sequence. A ticket
with no images returns `"images": []`. Each item has the shape:

```json
{
  "id": "201M...",
  "filename": "diagram.png",
  "contentType": "image/png",
  "size": 12345,
  "url": "/ticket/image?id=201M..."
}
```

`url` is relative to the box's base URL. To read a ticket's images, download each one into your own
temporary folder in array order; the server does not materialize files for you. For example, with the
ticket entry in hand:

```sh
tmp=$(mktemp -d)
curl -s 'http://127.0.0.1:7788/ticket/list?page=1&size=50' \
  | jq -r '.data.tickets[] | select(.id=="201M9SR9ZX1ACCWSRVHM6RW6PY0") | .images[] | "\(.url)\t\(.filename)"' \
  | while IFS=$'\t' read -r url name; do
      curl -s "http://127.0.0.1:7788${url}" -o "${tmp}/${name}"
    done
ls "${tmp}"
```

The download returns the exact uploaded bytes with the stored `Content-Type`. Images also remain
downloadable for deleted tickets returned by `/ticket/deleted`, and survive status changes, delete and
restore. Ticket Image bytes and metadata are immutable after upload; comments stay text-only.

`/ticket/create`, `/ticket/update`, `/ticket/delete` and `/ticket/restore` exist but belong to the
user's side of the box; reach for them only when the user asks for that specific change.
`doc/api.md` in the ticketbox repo documents them and the Ticket Image endpoints.

## Failures

Print `errorCode` and `msg` as they come back rather than guessing at a cause.

- `VALIDATION_FAILED` — `/ticket/list`: negative `page` or `size`, `size` above 200, a `status` that is
  not one of the five. `/ticket/status`: an unknown target status, or a remark on a move that takes
  none. `/ticket/comment`: empty or whitespace-only content.
- `INVALID_TRANSITION` — the target is not in the ticket's `nextStatuses`, most often `ready → done`.
- `TICKET_READ_ONLY` — `/ticket/update` on a followed, done, closed or deleted ticket; any status move
  on a `done` or deleted ticket; on a `closed` ticket anything but reopening to draft;
  `/ticket/comment` on a deleted ticket.
- `TICKET_NOT_FOUND` — the record id is wrong (or missing on `/ticket/comments`); list again rather
  than retrying.
- `TICKET_IMAGE_NOT_FOUND` — `/ticket/image` was asked for an image id that does not exist.
  `/ticket/image` also returns `VALIDATION_FAILED` for a missing id.

## Rules

- Work on one ticket at a time. An explicit batch handed to you in one first message — for example a
  multi-ticket Spawn naming several ticket ids — is worked in the same session: first move every
  listed ticket to followed, then work the tickets one at a time in the listed order, or combine
  related tickets into a single spec or change when they belong together, moving each ticket to done
  with a remark when its work is verified. When the user names several tickets without an explicit
  batch, ask which one to start with.
- Never rewrite a ticket's own text. It is the user's statement of the idea; correcting it is their
  call, not yours.
- Do not touch drafts: a draft is not ready for work, even when its title matches. Close the loop
  with the user if a draft looks like the thing they meant.
- Do not move a ticket to `closed`; that is the user's judgement.
- Do not mark a ticket `done` before the work is verified. A false `done` is unrecoverable, because
  `done` is terminal.
