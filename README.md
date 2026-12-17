# ticketbox

ticketbox — a local ticket box.

A ticket records an idea together with the approach already decided for working on it, so the idea
is not lost. Tickets are stored in a local SQLite database (`~/.ticketbox/ticketbox.db`); the service listens on
`127.0.0.1:7788` only. An agent can read tickets, update them and append comments on request.

The app manages saved Home Options that autocomplete the free-text Home field on Tickets, alongside
the Tickets and Deleted tabs.

Built with Go, [miso](https://github.com/curtisnewbie/miso) and an embedded JavaScript frontend.

## Desktop app

Build the desktop app into gitignored `bin/`. The script builds the desktop shell and the ticketbox
backend, then bundles both.

```
./scripts/build-app.sh
```

Install the desktop app into `/Applications` in one step. The installer builds the app with
`scripts/build-app.sh`, installs `Ticketbox.app` into `/Applications`, replaces an existing `Ticketbox.app`,
and prints the installed path. It does not launch the app.

```
./scripts/install.sh
```

Pass an existing destination directory to install somewhere else, such as a per-user Applications
folder. Create that folder first if needed.

```
mkdir -p ~/Applications
./scripts/install.sh ~/Applications
```

Launch the desktop app.

```
open bin/Ticketbox.app
```

`Ticketbox.app` is the desktop app and contains both the desktop shell and the ticketbox backend. You do not
start the backend separately. On launch the app checks `http://127.0.0.1:7788`. If ticketbox already
responds there, the app shows a local error page naming the URL and leaves the running backend
alone. If nothing responds, the app starts its bundled ticketbox, waits for the URL to respond, and loads
the UI. Closing the app stops the backend it started.

The backend writes its output to `~/.ticketbox/ticketbox.log`. The log rotates at 10 MiB per file, keeps at most
3 backups, and deletes backups older than 30 days. If the backend fails to start, the local error
page names that log file.

`Ticketbox.app` is built and ad-hoc signed for local use only. There is no Developer ID signing,
notarization, or DMG packaging.

## Data

Tickets live in the SQLite database `~/.ticketbox/ticketbox.db`, and the desktop app writes logs to
`~/.ticketbox/ticketbox.log`. The app does not migrate data from the legacy `dtc` paths: if the new
database does not exist, it starts a fresh one and never reads, creates, copies, or deletes
`~/.dtc/dtc.db`.

To keep existing tickets, stop the app. After reviewing and approving the text migration script
`scripts/rename-dtc-to-ticketbox.sql`, apply it to the legacy database with the `sqlite3` CLI
because the script uses the `.bail on` dot-command and runs in one transaction:

```
sqlite3 -bail ~/.dtc/dtc.db < scripts/rename-dtc-to-ticketbox.sql
```

Then move the migrated database to the new path manually before launching the renamed app:

```
mkdir -p ~/.ticketbox
mv ~/.dtc/dtc.db ~/.ticketbox/ticketbox.db
```

## Agent skill

`skills/ticketbox/SKILL.md` tells an agent how to work the box over HTTP: list ready tickets, narrow
them to one repo, take a ticket into followed with a remark, then finish it into done or hand it back
to ready. It is not installed anywhere; it ships with the repo.
