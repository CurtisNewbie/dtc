# Issue tracker: Local Markdown

**Feature** tickets and specs for this repo live as markdown files in `.scratch/`.

## Conventions

- One feature per directory, prefixed with the day and time it was created:
  `.scratch/<YYYYMMDD-HHMM>-<feature-slug>/` (e.g. `.scratch/20261104-1030-dir-zip-download/`)
- The spec is `.scratch/<YYYYMMDD-HHMM>-<feature-slug>/spec.md`
- Implementation tickets are one file each at
  `.scratch/<YYYYMMDD-HHMM>-<feature-slug>/issues/<NN>-<slug>.md`, numbered from `01`, never a
  single combined tickets file
- Triage state is a `Status:` line near the top of each ticket file (`triage-labels.md` holds the
  role strings)
- Comments and conversation history append to the bottom of the file under a `## Comments` heading

## When a skill says "publish to the issue tracker"

Create a new file under the feature's directory in `.scratch/`. A feature without one gets a new
directory stamped `<YYYYMMDD-HHMM>-<feature-slug>`; an existing date-only directory keeps its name.
The stamp is today's date and time, set once when the directory is created and never revisited.

## When a skill says "fetch the relevant ticket"

Read the file at the referenced path. The user will normally pass the path or the ticket number
directly.

## Wayfinding operations

The wayfinding lane keeps its decisions outside `.scratch/`, in a topic folder beside the code.

- **Topic folder**: `doc(s)/discussions/[<repo>/]<topic>/`, built on first use with at least
  `README.md`, `map.md` and `tickets/`; `research/`, the design doc, `decisions.md` and the
  relationship maps are added as the topic's axes call for them.
- **Map**: `<topic>/map.md`, with a `Status:` line above `## Destination` — `exploring`,
  `decided-yes`, `decided-no` or `parked`.
- **Decision ticket**: `<topic>/tickets/NN-<slug>.md`, numbered from `01`, with `Type:`,
  `Blocked by:`, `Status:` and `Owner:` lines. `Type:` is `research`, `prototype`, `grilling` or
  `task`; `Status:` is `open` or `closed`; `Owner:` is the claimer.
- **Blocking**: `Blocked by: NN, NN` lists ticket numbers. A ticket is unblocked when every file it
  lists is `closed`.
- **Frontier**: scan `<topic>/tickets/` for files that are `open`, unblocked and unowned; first by
  number wins.
- **Claim**: set `Owner:` and save before any work.
- **Resolve**: write the answer in the ticket, set `Status: closed`, and append one line to the
  map's decisions so far.

Feature tickets are not decision tickets: they stay in `.scratch/`, under `issues/`, and the two
kinds never collide.