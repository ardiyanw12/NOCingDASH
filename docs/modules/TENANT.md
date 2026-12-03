# TENANT

Tenant → site → router → customer → devices. Router hanya satu site; site satu tenant. Super Admin mengelola tenant dan quota, bukan akses rutin data pelanggan. Nama site unik per tenant; router per site. IP/username boleh berulang lintas routing domain. Semua lookup menggunakan tenant dan site context. Gate: dua tenant dengan data identik tidak saling melihat, termasuk export dan background jobs.

See PRD, SECURITY and ACCEPTANCE_CRITERIA for cross-cutting requirements.
