# Local loopback access is unauthenticated; remote access uses one-time link sessions

The Ticket box keeps one web frontend for the macOS app and phones. Local access stays
unauthenticated because it reaches the server over TCP loopback. The server listens on the configured
`server.host` (bundled config `0.0.0.0`), and a runtime Remote access switch stored in SQLite and
shown only in the local Remote tab gates every non-loopback request: it defaults to off and rejects
all remote traffic with 401 while loopback works. Turning it on enables Remote access on the LAN,
where a Remote Session is created by a two-minute single-use One-time Link rendered as a QR code in
the local Remote tab, over plain HTTP on a trusted LAN. Turning it off revokes all Remote Sessions
and invalidates the active One-time Link.

Considered options: a config-only `server.host` switch, rejected because the packaged macOS app has
no editable user config and would need a rebuild; binding `127.0.0.1` by default with no LAN
listener, rejected because then the runtime switch cannot enable LAN access without a second
listener or backend restart; username/password login, rejected because local access must never
prompt and a single-user box gains little from storing a password; a persistent remote key in the
QR URL, rejected because a long-lived secret sits in URL history; HTTPS with a self-signed
certificate, rejected because phones do not trust it without manual setup — untrusted networks need
a TLS-terminating proxy or tunnel.

Consequences: the port is open on the LAN, but while the switch is off every non-loopback request
gets 401; when on, anyone on the LAN gets 401 without a session; a one-time link carries its
credential for at most two minutes; sessions last a fixed 24 hours and are stored hashed in SQLite
so the local Remote tab can list and revoke them; remote sessions get the full app except the
local-only Remote tab and session management. No rate limiter is used on the public `GET
/remote/connect` exchange: exposure is LAN-only under this decision, the switch is off by default,
at most one active 256-bit random token exists with a two-minute TTL, and a failed exchange is one
constant-time in-memory hash compare with no database work and no guessable password.
