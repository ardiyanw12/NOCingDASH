# Database design (logical proposal)
Shared schema, tenant_id and RLS confirmed. UUID internal keys proposed. Tenant-owned foreign keys include tenant_id; unique constraints scoped to actual routing domain. Use non-owner runtime roles without BYPASSRLS; transaction-local tenant context; test connection pool reuse. Global platform tables separate. Encrypt secrets with external key material, never log values.
| Entity | Key fields / relations |
|---|---|
| tenants, subscriptions | id, plan, quota, expiry |
| users, memberships, site_permissions | user, tenant, role, site, grants |
| sites, routers | tenant, site, role, version, VPN peer, credentials ref |
| vpn_peers, vpn_ip_allocations | unique VPN IP, protocol, encrypted keys |
| customers | tenant, site, router, type, display identity, deleted_at, statuses |
| pppoe_accounts | customer unique, username, encrypted password, profile, IP |
| static_accounts, static_ips | customer unique, queue name, parent, limits, address entries |
| bandwidth_templates | tenant/router scope, upload/download |
| router_inventory | observed objects, external identity, classification |
| sync_snapshots, sync_conflicts | observed/desired/base versions, resolution |
| jobs, outbox | scope, idempotency, attempts, lease, state, payload ref |
| customer_devices, acs_devices | customer optional, site, protocol, device identity, endpoint |
| adapters, provisioning_rules, acs_tasks | version, selectors, priority, state |
| acs_parameters | important normalized values, timestamps |
| remote_sessions | router, destination, allocated port, expiry, cleanup state |
| metrics | tenant, entity, timestamp, counters/gauges; hypertables |
| alerts, deliveries, telegram_links | scope, dedup key, state |
| backups, firmware_files | tenant, object key, checksum, metadata |
| audit_logs, webhook_endpoints | actor, scope, action, outcome, timestamps |
Exactly one PPPoE or static account per active customer; enforce transactional invariant. Soft delete preserves history; active uniqueness excludes deleted rows only after remote cleanup reconciled. Atomic quota checks. Metrics retention raw 7d/5min 30d/hourly 365d; aggregation before deletion. Migrations tested forward and recovery. Physical DDL and RLS policies to be implemented and reviewed in Phase 1. See [dependency policy](DEPENDENCY_POLICY.md) for dependency adoption and verification requirements.
