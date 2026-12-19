# Local loopback access is unauthenticated; remote access uses one-time link sessions

The Ticket box keeps one web frontend for the macOS app and phones. Local access stays
unauthenticated because it reaches the server over TCP loopback; remote access on the LAN requires a
Remote Session created by a two-minute single-use One-time Link rendered as a QR code in the local
Remote tab, with the server still exposed by setting `server.host` to a non-loopback address and
plain HTTP on a trusted LAN.

Considered options: username/password login, rejected because local access must never prompt and a
single-user box gains little from storing a password; a persistent remote key in the QR URL, rejected
because a long-lived secret sits in URL history; always binding `0.0.0.0`, rejected so LAN exposure
stays an explicit config choice; HTTPS with a self-signed certificate, rejected because phones do not
trust it without manual setup — untrusted networks need a TLS-terminating proxy or tunnel.

Consequences: anyone on the LAN can reach the port but gets 401 without a session; a one-time link
carries its credential for at most two minutes; sessions last a fixed 24 hours and are stored hashed
in SQLite so the local Remote tab can list and revoke them; remote sessions get the full app except
the local-only Remote tab and session management. No rate limiter is used on the public `GET
/remote/connect` exchange: exposure is LAN-only under this decision, at most one active 256-bit
random token exists with a two-minute TTL, and a failed exchange is one constant-time in-memory hash
compare with no database work and no guessable password.
