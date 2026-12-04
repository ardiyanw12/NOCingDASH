# Phase-based roadmap
Each phase requires review, automated tests, documented evidence, no unresolved critical blockers. No calendar estimate assumed.
| Phase | Deliverable | Gate |
|---|---|---|
| 0 | Monorepo, CI, Compose, design system | build/test reproducible |
| 1 | Auth, setup, tenant, RLS, site, quota, audit | isolation tests |
| 2 | VPN, RouterOS compatibility/onboarding | CHR v6/v7 |
| 3 | PPPoE/static CRUD, bulk/import/export | verified router changes |
| 4 | Bidirectional sync, durable jobs | conflict/restart/offline tests |
| 5 | Monitoring, retention, alerts | metrics and grouped outages |
| 6 | WinBox/web proxy | overlapping IP and cleanup |
| 7 | Native TR-069 CWMP | protocol simulators + real devices |
| 8 | Adapter/provisioning/firmware | idempotent tasks, diagnostics |
| 9 | Telegram, backup/restore, webhook, expiry | permission/recovery tests |
| 10 | Production readiness | full acceptance, load, recovery |
Protocol feasibility spikes may occur in Phase 0 without changing scope. All phases required for MVP release.

Dependency gate per phase: verify only required libraries, record ADR and license evidence, pin versions and run integration tests. Phase 0 validates Gin/Refine integration and CWMP feasibility; Phase 4 validates Asynq/Valkey or selects a compatible delivery alternative without weakening PostgreSQL durability. See LIBRARIES.md.
