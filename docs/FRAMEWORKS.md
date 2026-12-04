# Framework integration candidates

| Layer | Preferred candidate | Responsibility |
|---|---|---|
| HTTP | Gin + oapi-codegen | Routing, middleware, typed API contract |
| UI | Refine + React/Vite | Resource CRUD, data provider, auth provider, routing, pagination |
| UI components | shadcn/ui + Tailwind | UniFi-inspired reusable design |
| Authorization | Casbin + PostgreSQL RLS | Server permissions and tenant boundary |
| Persistence | sqlc + pgx + Goose | Explicit SQL, migrations |
| Jobs | Asynq + Valkey + PostgreSQL | Delivery, durable state/outbox |
| ACS | net/http + encoding/xml | Native CWMP sessions and RPC |

All candidates require verification and are not selected versions. Refine access controls are UX only; Gin/domain authorization and RLS enforce access. Use one query cache and one routing system. Avoid duplicate validation or ORM stacks. Custom code remains necessary for reconciliation, device adapters, provisioning, CWMP lifecycle and scoped proxy orchestration. Prefer existing VPN and backup software instead of reimplementing protocols. Phase 0 must demonstrate a typed API-to-Refine resource flow and reproducible build.

No USP Controller or MQTT broker/infrastructure is included in current product scope.

See [dependency policy](DEPENDENCY_POLICY.md), [library catalog](LIBRARIES.md), and [technology standards](TECH_STACK.md).
