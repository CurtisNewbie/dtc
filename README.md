# dtc

desktop trash can — a local ticket box.

A ticket records an idea together with the approach already decided for working on it, so the idea
is not lost. Tickets are stored in a local SQLite database (`~/.dtc/dtc.db`); the service listens on
`127.0.0.1:7788` only. An agent can read tickets, update them and append comments on request.

The web UI manages saved Home Options that autocomplete the free-text Home field on Tickets, alongside
the Tickets and Deleted tabs.

Built with Go, [miso](https://github.com/curtisnewbie/miso) and an embedded JavaScript frontend.

## Agent skill

`skills/ticketbox/SKILL.md` tells an agent how to work the box over HTTP: list ready tickets, narrow
them to one repo, take a ticket into followed with a remark, then finish it into done or hand it back
to ready. It is not installed anywhere; it ships with the repo.
