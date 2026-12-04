# VPN ENGINE

Setiap router dedicated peer/IP unik; WG v7, L2TP v6/v7, optional IPsec. VPN server terintegrasi, generate RouterOS config, enable/revoke/rotate, monitor uptime/traffic/last seen. Isolasi peer dan tenant, hanya service yang diizinkan. L2TP tanpa IPsec tidak terenkripsi: kebijakan usulan default deny pada internet publik, explicit admin exception hanya jaringan tepercaya. API TLS jika tersedia. VPN-only ACS melalui router, bukan VPN agent pada CPE. Gate: revoke, reconnect, duplicate allocation, peer isolation, v6/v7 onboarding.

See PRD, SECURITY and ACCEPTANCE_CRITERIA for cross-cutting requirements.
