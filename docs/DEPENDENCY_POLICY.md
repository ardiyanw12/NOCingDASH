# Dependency policy

Policy applies across all phases; candidate selections remain proposals until evidence and approval are recorded.

1. Reuse standard library and framework features first; then maintained libraries or existing software; custom code only with ADR justification.
2. Before adoption record upstream repository, exact version, release/maintenance status, transitive dependencies, license, security scan, compatibility and resource cost.
3. Pin Go modules, frontend lockfile and container image versions/digests; CI checks reproducibility and vulnerabilities. Avoid duplicate libraries and unused modules.
4. Install by phase. Optional libraries are not scope additions. No silent substitution that changes confirmed requirements.
5. Verify Asynq against Valkey including restart, retry, duplicate delivery and outage; PostgreSQL jobs/outbox remain durable. If incompatible propose alternative and obtain approval.
6. Verify CWMP XML/Digest candidates with real devices; reject unsafe parsing and unbounded payloads. Native ACS must not depend on GenieACS.
7. Record dependency decisions in ADRs; benchmark critical paths on approved hardware. No versions verified yet.

TR-369/USP and MQTT infrastructure are excluded from current product scope; no dependency or service may reintroduce them without a product-scope change approval.
