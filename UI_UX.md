# REMOTE ACCESS

WinBox native via temporary TCP proxy, bukan browser WinBox; source restriction, TTL, permission, revoke dan audit. Web HTTP/HTTPS proxy untuk registered CPE, automatic target dari customer IP dengan manual override, bounded port discovery. Multiple devices. Dynamic MikroTik forwarding menggunakan unique VPN IP + allocated port untuk overlapping IP. NAT hanya jalur VPN dan source proxy; return path/SNAT terkontrol jika diperlukan. Session lifecycle requested/authorized/allocated/provisioning/active/expired/cleanup/closed. Durable cleanup dan reconcile orphan rule; server-side revoke segera, router cleanup saat reconnect. Isolated browser origin, cookie/redirect rewriting, HTTP Basic, self-signed cert policy, SSRF prevention, no arbitrary destinations. Gate: dua site IP sama, TTL/restart/offline cleanup, access denied lintas tenant.

See PRD, SECURITY and ACCEPTANCE_CRITERIA for cross-cutting requirements.
