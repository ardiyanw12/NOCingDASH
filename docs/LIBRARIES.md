# Library catalog — candidates

Candidates are not verified versions or approved installations. Verify exact package/module path, version, maintenance, transitive dependencies, compatibility, security, license, and resource cost before adopting. Install only in the phase that needs them; optional entries do not expand MVP scope.

| Module | Candidate libraries / software | Purpose |
|---|---|---|
| Backend | gin-gonic/gin; oapi-codegen/oapi-codegen; jackc/pgx/v5; sqlc-dev/sqlc; pressly/goose | HTTP, contracts, SQL, migrations |
| Identity | casbin/casbin; alexedwards/scs; golang.org/x/crypto/argon2; go-playground/validator | RBAC, sessions, password hashing, validation |
| Core utilities | knadh/koanf; joho/godotenv (development); log/slog; google/uuid; golang.org/x/time/rate; golang.org/x/sync; spf13/cobra | config, logging, IDs, rate limits, concurrency, CLI |
| HTTP | coder/websocket; net/http; hashicorp/go-retryablehttp (only safe retry operations) | realtime, HTTP transport |
| Frontend | @refinedev/core; React Router integration; Vite; TypeScript; shadcn/ui; Radix UI; Tailwind CSS | application framework and design |
| Frontend data | @tanstack/react-query; @tanstack/react-table; @tanstack/react-virtual; Zustand; React Hook Form; Zod; Orval | cache, tables, forms, generated client |
| Frontend UX | ECharts; lucide-react; i18next; react-i18next; date-fns; Sonner; cmdk; react-dropzone | charts, icons, translations, dates, alerts, search, uploads |
| Optional UI | dnd-kit; Monaco Editor; @xyflow/react; MapLibre GL JS; Motion; Storybook | only when justified by approved feature |
| MikroTik | go-routeros/routeros; golang.org/x/crypto/ssh; pkg/sftp; net/netip; go4.org/netipx; miekg/dns; net | API, SSH, IP management, DNS, port discovery |
| VPN | golang.zx2c4.com/wireguard/wgctrl; vishvananda/netlink; google/nftables; strongswan/govici; WireGuard; xl2tpd; pppd; strongSwan | management layer and existing VPN implementations |
| Sync/jobs | hibiken/asynq; valkey-io/valkey-go; robfig/cron/v3; cenkalti/backoff; golang.org/x/sync/errgroup and singleflight; wI2L/jsondiff | delivery, scheduling, retry, diff; PostgreSQL durable state |
| CWMP | net/http; encoding/xml; antchfx/xmlquery; crypto/tls; PostgreSQL JSONB; official Broadband Forum CWMP schemas | native TR-069 SOAP/RPC, parameter storage, firmware and connection request |
| CWMP candidates TBD | maintained HTTP Digest server/client and XSD validation library | verify interoperability and parser safety before adoption |
| Remote | net; io; net/http/httputil; net/url; golang.org/x/net/html; PuerkitoBio/goquery; coder/websocket; go-routeros | TCP and web proxy, rewriting, dynamic NAT |
| Monitoring | TimescaleDB; prometheus/client_golang; shirou/gopsutil/v4; prometheus-community/pro-bing; pgx CopyFrom; OpenTelemetry Go (optional); gosnmp/gosnmp (future integration) | metrics, ping, batch ingestion, observability |
| Telegram | gopkg.in/telebot.v3; text/template; Casbin; PostgreSQL; Valkey | bot, account linking, scoped commands |
| Storage/backup | AWS SDK for Go v2; os; io/fs; pgBackRest; pg_dump/pg_restore; klauspost/compress; archive/zip; archive/tar; crypto/sha256; crypto/aes; crypto/cipher; gofrs/flock | local/S3, backup, integrity, authenticated encryption, locking |
| Import/export | encoding/csv; qax-os/excelize/v2; gabriel-vasile/mimetype | CSV/XLSX and file validation |
| Tests | testing; stretchr/testify; testcontainers/testcontainers-go; net/http/httptest; uber-go/mock; Vitest; Testing Library; Playwright; MSW; k6; Schemathesis | unit, integration, contract, browser and load tests |
| Tooling | golangci-lint; govulncheck; Trivy; ESLint; Prettier; gofmt; Lefthook; Renovate; GitHub Actions | quality, security, CI |
| Infrastructure | Caddy; PostgreSQL; TimescaleDB; Valkey; Prometheus; optional Grafana | deployment and internal observability |

## Adoption order

Phase 0: Gin, Refine, shadcn/ui, pgx, sqlc, Goose, OpenAPI generators. Phase 1: identity and validation. Phase 2: RouterOS and VPN. Phase 3: CSV/XLSX and tables. Phase 4: job delivery and diff. Phase 5: metrics and charts. Phase 6: proxy. Phase 7: CWMP. Phase 8: adapters and provisioning. Phase 9: Telegram and backup/storage. Phase 10: full load and recovery gates. Testing tools are introduced from Phase 0 as needed.

Use official CWMP data models at https://cwmp-data-models.broadband-forum.org/. GenieACS and FreeACS may be studied as interoperability references, not runtime dependencies or unreviewed source reuse. No custom implementation of VPN or database protocols. Verify package paths, exact versions, licenses and compatibility before adoption.

TR-369/USP and MQTT infrastructure are excluded from current product scope; this catalog intentionally contains no USP Controller or MQTT broker candidates.

See [dependency policy](DEPENDENCY_POLICY.md) and [framework candidates](FRAMEWORKS.md).
