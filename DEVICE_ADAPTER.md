# BACKUP

MikroTik manual/scheduled binary backup and configuration export where supported; encrypted storage, retention, checksum, download Admin, failure alert. Automated router restore excluded. System manual/scheduled backup and restore: PostgreSQL including Timescale, configs, firmware/backup files, secret key recovery material via protected separate process. Consistent backup manifest and tested restore to isolated environment; preserve tenant scope. RPO 24h/RTO 4h proposed. Gate: restore DB/files/keys and verify jobs reconciled before writes resume.

See PRD, SECURITY and ACCEPTANCE_CRITERIA for cross-cutting requirements.
