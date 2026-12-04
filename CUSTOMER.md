# MONITORING

Batch router polling resource CPU/RAM/storage/temp if available, uptime, interfaces, WAN, PPP active, queue traffic, VPN/API latency. Static online detection combines ping/ARP/traffic; positive evidence online, stale ARP alone unknown, repeated negatives offline, router offline unknown. Multi-IP aggregate status policy usulan any positive online. Polling defaults usulan VPN 10s, resource/PPP/interface 30s, queue 60s, ping 120s, config 300s; configurable with bounded concurrency/jitter. Timescale raw 7d, 5min 30d, hourly 365d, configurable. Counter reset handling, timestamps, stale markers, aggregation. Gate: 10k customers/100 routers, no per-customer browser polling, retention verified.

See PRD, SECURITY and ACCEPTANCE_CRITERIA for cross-cutting requirements.
