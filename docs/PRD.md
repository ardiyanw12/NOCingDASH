# PRD v1.1 — NOCingDASH
Status: baseline requirement final berdasarkan Tahap 1–7. Detail teknis yang belum dipilih ditandai sebagai usulan atau TBD. Target pengguna ISP/RT-RW Net/operator (segmentasi usulan). Riwayat v1.0 dipertahankan; revisi v1.1 dan rekonsiliasi scope tercatat di bagian revisi.
## Tujuan
Satu dashboard mengelola pelanggan PPPoE/static, router, CPE, monitoring dan remote access lintas site dan perusahaan. Kurangi konfigurasi manual dan duplikasi, pertahankan konsistensi DB/router, isolasi tenant. Tidak ada portal pelanggan pada MVP.
## Requirement terkonfirmasi (90 keputusan)
### Tahap 1 (6)
1. Source of truth bidirectional dengan conflict resolution.
2. Static IP: Simple Queue dan Address List.
3. VPN terintegrasi di server.
4. Site wajib melalui VPN.
5. Multi-tenant ISP saling terisolasi.
6. Satu pelanggan satu koneksi.
### Tahap 2 (10)
1. Setiap MikroTik memiliki VPN sendiri.
2. Role router menentukan fitur secara tetap: core gateway, distribusi, all-in-one.
3. Queue dan address list static pada router yang sama.
4. Suspend static melalui address list khusus.
5. Bandwidth mengikuti profile existing MikroTik.
6. Import seluruh PPP Secret dan Simple Queue.
7. Konflik diselesaikan manual oleh Admin.
8. Offline provisioning pending hingga online.
9. Super Admin terpisah dari Admin ISP.
10. Self-hosted dan SaaS.
### Tahap 3 (12)
1. Identitas pelanggan username PPPoE/nama Simple Queue.
2. PPPoE satu IP; static multiple IP.
3. Static bandwidth template dan manual.
4. Static online detection kombinasi ping, ARP, traffic.
5. Soft delete DB, hapus konfigurasi MikroTik.
6. Password PPPoE terenkripsi; Admin dan teknisi berizin dapat melihat.
7. Teknisi hanya site yang ditugaskan.
8. Generate script firewall suspend dan Admin konfirmasi pemasangan.
9. Import semua konfigurasi, klasifikasi otomatis, review ambigu.
10. Remote WinBox dan web proxy CPE.
11. Monitoring realtime/histori retention configurable.
12. Notifikasi in-app dan Telegram.
### Tahap 4 (14)
1. Temporary TCP proxy WinBox dengan pembatasan akses.
2. Remote CPE otomatis, manual dan port discovery.
3. Multiple perangkat per pelanggan.
4. Overlapping IP: dynamic port forwarding MikroTik.
5. Satu Telegram bot global.
6. Bot notifikasi, monitoring, customer management.
7. Alert threshold per tenant/site/router.
8. Login username/password.
9. RouterOS v6/v7.
10. Docker Compose.
11. Single server dengan opsi pemisahan komponen.
12. API/webhook untuk integrasi masa depan.
13. Quota router, site, pelanggan, user.
14. Scheduled/manual MikroTik backup.
Tambahan scope: Custom ACS.
### Tahap 5 (16)
1. Native TR-069 ACS tanpa GenieACS.
2. TR-069 sejak awal; TR-369/USP di luar scope MVP sesuai Master Development Instruction.
3. ACS VPN-only.
4. URL dan credentials unik per tenant.
5. Auto enrollment perangkat terautentikasi.
6. Auto association PPPoE username dengan manual override.
7. Adapter dinamis melalui dashboard.
8. Manual dan automatic provisioning.
9. Rules per tenant/site/vendor/model/event.
10. Parameter penting disimpan, lainnya on-demand.
11. CWMP connection request melalui VPN, fallback periodic Inform.
12. Manual firmware upgrade dan repository.
13. Optical, connected clients, ping/traceroute dan diagnostics yang didukung.
14. ACS basic masuk MVP.
15. Quota ACS terpisah.
16. L2TP dan L2TP/IPsec dengan kebijakan keamanan.
### Tahap 6 (16)
1. Go.
2. React TypeScript Vite.
3. PostgreSQL + TimescaleDB.
4. Valkey + durable job state PostgreSQL.
5. Modular monolith + separable workers.
6. REST + SSE/WebSocket.
7. USP Controller and MQTT infrastructure are excluded from current product scope; do not build them in MVP.
8. Local filesystem dengan opsi S3-compatible.
9. 4 vCPU/8 GB RAM.
10. 10.000 pelanggan/100 MikroTik.
11. UniFi-inspired minimal dashboard.
12. Light/dark/system.
13. Indonesia/English i18n.
14. Shared schema + tenant_id + RLS.
15. Manual subscription Super Admin.
16. Monorepo.
### Tahap 7 (16)
1. Library rekomendasi dengan verifikasi kompatibilitas.
2. Semua modul utama dengan fitur dasar.
3. Phase-based acceptance gate.
4. 10.000 ACS devices.
5. 50 concurrent users.
6. Simulator, CHR dan perangkat fisik.
7. OpenAPI + generated TS client.
8. Raw 7 hari, 5 menit 30 hari, hourly 365 hari.
9. Scheduled/manual system backup dan restore.
10. Bulk create/edit/suspend/unsuspend/delete.
11. CSV dan Excel import/export.
12. Web initial setup wizard.
13. Subscription expired: read-only, monitoring tetap berjalan.
14. Desktop/tablet/mobile responsive.
15. Proprietary.
16. Modular Markdown + AGENTS.md.
## Scope dan batasan
MVP mencakup semua modul pada docs/modules. Billing pelanggan ISP, OLT management, GenieACS, LibreQoS, payment gateway, mass firmware upgrade, automated router restore dan SSO bukan scope wajib. API/webhook menyediakan jalur integrasi masa depan. Username/password adalah metode login yang disetujui; 2FA bukan syarat MVP.
## Sukses
Lulus seluruh acceptance gate, isolasi tenant, operasi router terverifikasi, recovery dan benchmark pada target kapasitas. Tidak ada klaim kompatibilitas universal CPE. Lihat [acceptance criteria](ACCEPTANCE_CRITERIA.md).

## Revision v1.1 and current scope reconciliation
Framework-first and library-first are required development policies. Gin, Refine and shadcn/ui are preferred candidates pending verification; see [dependency policy](DEPENDENCY_POLICY.md) and [framework candidates](FRAMEWORKS.md). Candidate versions, compatibility, maintenance and licenses remain subject to verification.

The v1.1 revision changed native ACS scope to TR-069 only and excluded additional device-management protocols and an MQTT broker. Current product scope further explicitly excludes TR-369, USP Controller, and MQTT infrastructure per the user's Master Development Instruction. This current scope statement supersedes any earlier conflicting protocol requirement. All other capacity, feature, security and deployment requirements remain unchanged. The numbered baseline retains the 90 original decision slots; excluded protocol slots remain explicit out-of-scope entries, not implementation requirements.
