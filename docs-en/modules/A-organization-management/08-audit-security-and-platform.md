# A.8 — Audit, security and platform governance

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.8 collects the questions other topics left to platform governance. It does not reopen what a log must exclude (BR-463, BR-515), support access (BR-535), emergency access (BR-536) or security blocks (BR-598).

| Topic | Question | Status |
|---|---|---|
| A8-Q01 | What is logged, who reads it and how long is it kept? | Open |
| A8-Q02 | Which roles run the platform, and how are recovery and ownership disputes handled? | Planned |
| A8-Q03 | How are incidents, backups and service recovery handled? | Planned |

## A8-Q01 — Audit logs · Open

The options below are proposals. Nothing here is a confirmed requirement.

| Code | Question | A | B | C |
|---|---|---|---|---|
| A8-Q01.1 | Who reads an organization's log? | Every manager reads everything | By scope: Organization Admin for administration and security, Branch Manager for branch operations | The platform only |
| A8-Q01.2 | Can a log entry be changed or deleted? | Organization Admin may clean it | Nobody changes it, and it is deleted only when its period ends | The platform may edit it |
| A8-Q01.3 | Which events are logged in V1? | Every click | A fixed list of important events | Errors only |
| A8-Q01.4 | How long are logs kept? | 90 days | 2 years for access and security, and as long as the record for changes to business records | Permanently |
| A8-Q01.5 | What does an entry show about a change? | Full old and new values | Old and new values, with personal and restricted data masked | Only that something changed |
| A8-Q01.6 | Can a log be exported? | Anyone who can view it | Organization Admin, with separate verification, and the export is logged | Never |
| A8-Q01.7 | Which events send an alert? | None | A fixed list, also sent to the owner contact when there is only one administrator | Unusual behavior found automatically |

**Enhance** · A dedicated auditor role, saved searches, alerts chosen by the organization, anomaly detection and sending logs to external systems.
