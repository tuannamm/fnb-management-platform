# A.8 — Audit, security and platform governance

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.8 collects the questions other topics left to platform governance. It does not reopen what a log must exclude (BR-463, BR-515), support access (BR-535), emergency access (BR-536) or security blocks (BR-598).

| Topic | Question | Status |
|---|---|---|
| A8-Q01 | What is logged, who reads it and how long is it kept? | Confirmed · BR-613–BR-619 |
| A8-Q02 | Which roles run the platform, and how are recovery and ownership disputes handled? | Open |
| A8-Q03 | How are incidents, backups and service recovery handled? | Planned |

## A8-Q01 — Audit logs · **V1 + Enhance**

### A8-Q01.1 — Who reads an organization's log?

**B.** Show log entries by role and scope, as listed below. Reading an entry about a transaction grants no right to open the full record or its reports. Platform staff read an organization's log only through BR-535 or BR-536.

| Reader | Content |
|---|---|
| Organization Admin | Sign-ins, rights, security, organization settings, exports, platform access |
| Brand Admin | Brand, menu and price changes in scope |
| Branch Manager | Item cancellations, refunds, shifts and pauses at the branch |
| Accountant | Changes to financial records in scope |
| Every user | Their own sign-in activity |

> **V1** · Existing roles by scope · **Enhance** · a dedicated auditor role

### A8-Q01.2 — Can a log entry be changed or deleted?

**B.** Nobody can change a log entry or delete it early, including Organization Admin and platform staff. Add a correction as a new entry. Entries are deleted only automatically at the end of their period, subject to holds.

> **V1**

### A8-Q01.3 — Which events are logged in V1?

**B.** Log a fixed list of important events, as shown below. Each entry follows BR-515 and names the person, time, scope and result. Each module adds its own important events to this list.

| Group | Events |
|---|---|
| Access | Sign-in, failure, password change, MFA added or removed |
| Rights | Grant, revocation, suspension, sole-administrator exception |
| Settings | Prices, items on sale, opening hours, currency |
| Money | Item cancellation, refund, shift difference, drawer movement, self-confirmation |
| Stock | Adjustment, receipt discrepancy, loss |
| Data | Sensitive field view, export, scheduled deletion, hold |
| Platform | Support access, emergency access, suspension, closing |

> **V1**

### A8-Q01.4 — How long are logs kept?

**B.** Keep access and security logs for 2 years. Keep the change history of a business record for as long as the record itself under BR-603. These periods await the same legal review. After an organization closes, BR-607 applies to its logs.

> **V1**

### A8-Q01.5 — What does an entry show about a change?

**B.** Show the old and new values, with personal data masked and L4 data replaced by a note that it changed. The examples below apply to every reader. The full value is never stored in the log.

| Change | Display |
|---|---|
| Item price | 30,000 → 3,000 VND |
| Personal phone | `******6789` → `******1234` |
| Citizen ID | Changed |

> **V1**

### A8-Q01.6 — Can a log be exported?

**B.** Only Organization Admin exports the log, for a chosen period and with separate verification. The export uses the same masking as the screen and is itself logged. Other readers view and filter on screen.

> **V1** · File export · **Enhance** · sending logs to external systems

### A8-Q01.7 — Which events send an alert?

**B.** Send the fixed alerts below to every Organization Admin. When an organization has only one administrator, also send them to the owner contact, because that account may be the one taken over. An alert contains no business data. Nobody in the organization can turn these alerts off.

| Alert | Example |
|---|---|
| Administrators | Organization Admin added or removed |
| Sign-in security | MFA removed or a new device on an administrator account |
| Exceptions | Sole-administrator exception used |
| Large actions | Full export or closing requested |
| Platform | Emergency access opened |

> **V1** · Fixed alerts · **Enhance** · alerts chosen by the organization and anomaly detection

## A8-Q02 — Platform staff, recovery and disputes · Open

The options below are proposals. Nothing here is a confirmed requirement.

| Code | Question | A | B | C |
|---|---|---|---|---|
| A8-Q02.1 | Which platform roles does V1 need? | One Platform Admin role | Platform Admin, Support and Reviewer | A detailed role for every task |
| A8-Q02.2 | Who appoints platform staff? | Any Platform Admin alone | A Platform Admin proposes and another person approves | Directly in the database |
| A8-Q02.3 | How is an organization recovered when its only administrator is lost? | A phone call is enough | Owner contact confirmation, matching evidence, two platform staff and a 24-hour wait | An email request |
| A8-Q02.4 | Are copies of identity documents kept? | Kept permanently | Used for checking, deleted 30 days after the case closes, with only the result kept | Documents are never requested |
| A8-Q02.5 | What if two people claim to own the organization? | The first request wins | Freeze high-impact actions, keep daily business running and wait for legal evidence | Suspend the whole organization |
| A8-Q02.6 | How is data damaged by a software fault corrected? | A developer edits the database | A written correction, approved by another person, tested on a copy, logged and reported | It is never corrected |
| A8-Q02.7 | What if a user loses both phone and recovery codes? | Organization Admin resets it | The organization confirms the person, platform support verifies, then a 24-hour wait and a reset | The user creates a new account |

Proposed platform roles for A8-Q02.1:

| Role | May do | May not do |
|---|---|---|
| Platform Admin | Create, suspend and close organizations under the rules, propose staff | View business data by default or approve their own request |
| Support | Guide users, use granted support access | Change business data, open emergency access |
| Reviewer | Approve emergency access, recovery, data correction and staff appointments | Approve their own request |

One person may hold several roles, but every action that needs approval needs two different people.

**Enhance** · Separate regional support teams, temporary staff rights, electronic identity verification and a case management tool.
