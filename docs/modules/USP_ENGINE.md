# USP ENGINE

Native TR-369 USP Controller, MQTT TLS private broker. Tenant-specific broker endpoint/credentials dan topic ACL; endpoint ID scoped, authenticated auto enrollment, quota. Protobuf USP Record/Message, Get/Set/GetSupportedDM, Add/Delete, Operate, Notify/Subscription sesuai agent capabilities. Correlate message ID, timeout, duplicate handling, reconnect, subscription lifecycle; implement mandatory protocol behavior per selected spec revision (TBD). Tidak menggunakan CWMP periodic Inform untuk USP. Gate: simulator dan physical USP agent registration, get/set/operate/notify, TLS, cross-tenant topic denial.

See PRD, SECURITY and ACCEPTANCE_CRITERIA for cross-cutting requirements.
