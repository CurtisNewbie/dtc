# dtc

desktop trash can — a local ticket box.

A ticket records an idea together with the approach already decided for working on it, so the idea
is not lost. Tickets are stored in a local SQLite database (`~/.dtc/dtc.db`); the service listens on
`127.0.0.1:7788` only. An agent can read tickets, update them and append comments on request.

The web UI manages saved Home Options that autocomplete the free-text Home field on Tickets, alongside
the Tickets and Deleted tabs.

Built with Go, [miso](https://github.com/curtisnewbie/miso) and an embedded JavaScript frontend.

## Desktop app

Build the backend, desktop app, app bundle, and control script into gitignored `bin/`:

```
./scripts/build-app.sh
```

Start, check, and stop the dtc backend with `appctl`:

```
bin/appctl start
bin/appctl status
bin/appctl stop
```

Launch the desktop app with:

```
open bin/Dtc.app
```

`Dtc.app` is built and ad-hoc signed for local use only; there is no Developer ID signing,
notarization, or DMG packaging. The app loads `http://127.0.0.1:7788` by default. To load another URL,
run the bundle executable directly because `open` does not inherit shell environment:

```
DTC_URL=http://127.0.0.1:7789 bin/Dtc.app/Contents/MacOS/dtc-app
```

Closing the app window does not stop the backend. If dtc is unreachable at launch, the app shows a
local error page with a Retry link.

## Agent skill

`skills/ticketbox/SKILL.md` tells an agent how to work the box over HTTP: list ready tickets, narrow
them to one repo, take a ticket into followed with a remark, then finish it into done or hand it back
to ready. It is not installed anywhere; it ships with the repo.
