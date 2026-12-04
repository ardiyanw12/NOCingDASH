# AGENTS — NOCingDASH
## Kontrak kerja
Baca PRD, architecture, security, database, API, roadmap, acceptance dan modul terkait sebelum coding. Keputusan pengguna mengalahkan usulan teknis; jangan mengubah scope tanpa persetujuan. Catat keputusan teknis dalam ADR. Kerjakan phase berurutan berdasarkan dependency; jangan lanjut sebelum gate lulus atau blocker dilaporkan.
## Implementasi
- Go modular monolith, workers dapat dipisah; React TypeScript Vite; PostgreSQL/TimescaleDB, Valkey; Docker Compose.
- Tidak ada mock pada production path, placeholder yang diklaim selesai, hardcoded secret atau data tenant. Simulator hanya untuk pengujian.
- Semua operasi tenant-scoped, RBAC dan RLS; uji akses lintas tenant dan site termasuk job, cache, file, Telegram dan proxy.
- Migrasi database wajib; perubahan API memperbarui OpenAPI dan generated TypeScript client. Validasi input server-side.
- Job durable, idempotent, bounded concurrency, retry dengan jitter, verifikasi hasil perangkat. Jangan overwrite konflik otomatis.
- Jangan menjalankan perubahan router/ONT nyata tanpa otorisasi lingkungan uji; gunakan simulator/CHR terlebih dahulu. Jangan log credential.
- Library harus diverifikasi lisensi, versi, kompatibilitas dan maintenance; pin dependency dan image. Proprietary tidak berarti dependency bebas kewajiban lisensi.
## Gate
Unit, integration, E2E dan security tests relevan; lint/typecheck/build; review migration dan rollback; bukti test dan daftar blocker. Update dokumentasi dan status phase. Jangan menyatakan production-ready sebelum pengujian perangkat fisik, recovery dan load test lulus.

## Framework-first / library-first (v1.1)
Read docs/FRAMEWORKS.md, LIBRARIES.md, DEPENDENCY_POLICY.md and LICENSE_COMPLIANCE.md before choosing dependencies. Reuse standard library, framework capabilities, maintained libraries and existing infrastructure before custom implementation. Prefer Gin + Refine + shadcn/ui subject to compatibility and license gate. Record alternatives and justification for custom code; install only dependencies required by current phase. Keep native TR-069 engine without GenieACS; no additional ACS protocol or broker in scope. Preserve all other requirements. Never bypass server-side RBAC/RLS using frontend framework controls. PostgreSQL is authoritative for durable jobs. Do not claim dependency verification until evidence is recorded.
