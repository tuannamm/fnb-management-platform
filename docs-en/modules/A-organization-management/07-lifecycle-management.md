# A.7 — Lifecycle management

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.7 decides how units, organizations and data end or come back. It does not reopen deletion of unused drafts (BR-26, BR-44, BR-58, BR-78), resolving balances before archiving a warehouse (BR-78), ending employment (BR-267) or short pauses (BR-580). Moving a branch to another brand (BR-41) and transferring ownership (A1-Q11) remain Enhance.

| Topic | Question | Status |
|---|---|---|
| A7-Q01 | How do branches and brands close, get archived and reopen? | Confirmed · BR-589–BR-595 |
| A7-Q02 | How is an organization suspended, closed or restored? | Confirmed · BR-596–BR-602 |
| A7-Q03 | How long is data kept, and when is it deleted? | Confirmed · BR-603–BR-609 |

## A7-Q01 — Closing and archiving units · **V1 + Enhance**

### A7-Q01.1 — What state suits a long closure?

**B.** Use a long pause with an expected reopening date. Staff, roles, settings and stock stay in place. Do not send the reminder in BR-583 before the expected date. Archive only a branch that stops doing business.

> **V1**

### A7-Q01.2 — What must be settled before a branch is archived?

**B.** Block archiving until the work below is settled, and show each remaining entry with its responsible role. For closing only, V1 allows the branch to transfer stock out to the warehouse that supplies it, or to another warehouse of the same organization when none does. This amends BR-75. BR-761 limits it to warehouses of the same legal entity. Archive the branch's own warehouse under BR-78 once it is empty.

| Remaining work | How it is settled |
|---|---|
| Unpaid orders | Collect payment or cancel with approval |
| Open shifts | Count the cash and close |
| Differences, refunds and other pending approvals | Approve or refuse |
| Branch stock | Transfer it out or record an approved loss |
| Transfers in transit | Receive or return |

> **V1**

### A7-Q01.3 — Who may archive a branch?

**B.** Only Organization Admin archives a branch, with separate verification and a reason. Brand Admin and Branch Manager may request it and settle remaining work within their rights. Notify all administrators of the organization.

> **V1** · One branch at a time · **Enhance** · scheduled and bulk archiving

### A7-Q01.4 — What happens to staff rights at that branch?

**B.** End roles and options scoped only to that branch on the archive date. Keep other assignments, wider roles and employment. Remind HR about employees left without an assignment.

> **V1**

### A7-Q01.5 — Who sees data from an archived branch?

**B.** Roles with brand or organization scope may view it read-only within their existing rights. Reports for earlier periods still include the branch. New orders, stock movements and settings are refused. A correction to an earlier record follows the rules of its own module.

> **V1**

### A7-Q01.6 — How does an archived branch reopen?

**B.** Organization Admin returns it to draft with the same code and history. It must pass the setup checklist, receive new role grants and be activated again. Never restore former roles or options automatically (BR-496).

> **V1**

### A7-Q01.7 — How is a brand archived?

**B.** Organization Admin archives a brand only after all its branches are archived. The brand's menu, items and prices become read-only. End roles scoped only to that brand.

> **V1** · After all branches are archived · **Enhance** · moving branches to another brand (BR-41)

## A7-Q02 — Suspending and closing an organization · **V1 + Enhance**

### A7-Q02.1 — When may the platform suspend an organization?

**B.** Only at the organization's request, for overdue service fees, for a breach of the service terms or for a security incident. Record the reason, the person and the scope. Notify Organization Admins and the verified owner contact. The organization can see the reason and how to resolve it. BR-796 adds the end of a trial without a service agreement.

> **V1**

### A7-Q02.2 — How does suspension for overdue fees proceed?

**B.** Give 7 days of notice, then switch the organization to read-only. Each branch switches after its own business-day cutoff and never during selling hours. In read-only, refuse new orders and records. Still allow viewing, payment of open orders, closing of open shifts and a full export under BR-538. Restore normal use once the fee is settled. Never withhold data to collect a fee. BR-612 covers an organization that never pays.

> **V1** · Notice, then read-only · **Enhance** · automatic reminders by plan

### A7-Q02.3 — What happens in a security incident?

**B.** Block the affected account or scope at once, without prior notice. Block the whole organization only when the incident cannot be contained more narrowly, and record why. Notify Organization Admins and the owner contact immediately. Restoration follows BR-496 and BR-468.

> **V1**

### A7-Q02.4 — Who may close an organization?

**B.** Organization Admin requests closing with separate verification. The verified owner contact confirms as described in BR-541. When both are the same person, that person verifies separately and the waiting period in BR-601 gives time to cancel. Notify all administrators. The platform closes an organization only under BR-612. BR-807 covers an organization that is restricted.

> **V1**

### A7-Q02.5 — What must be done before closing?

**B.** Archive every branch under BR-590 and offer a full export. The organization may decline the export, and that choice is recorded. Explain that it must keep its own legally required records after closing. Unpaid service fees are handled under the contract and do not block closing or export.

> **V1** · Export files · **Enhance** · direct transfer to another provider

### A7-Q02.6 — Is there a waiting period?

**B.** After confirmation, keep the organization read-only for 30 days. Only Organization Admins have access, and they may view, export or cancel the request. Cancelling returns the organization to use, and each archived branch still reopens under BR-594. After 30 days the organization is closed and nobody in it has access. BR-607 decides what happens to its data. BR-804 pauses the wait during a dispute freeze.

> **V1**

### A7-Q02.7 — What happens to staff accounts?

**B.** End every membership in the closed organization. Personal accounts and memberships in other organizations stay valid (BR-267). Remove the closed organization from the user's selection list and refuse old links to it.

> **V1**

## A7-Q03 — Data retention and deletion · **V1 + Enhance**

Legal points to verify with counsel:

- Decree 174/2016/ND-CP is reported to set three levels for accounting records: at least 5 years, at least 10 years and permanent. Confirm that it is still current ([Ministry of Finance answer](https://portal.mof.gov.vn/hoidapcstc/home/cthoidap/162984)).
- Law 91/2025/QH15 is reported to require employers to delete employees' personal data when the contract ends, unless an agreement or another law says otherwise ([Vietnam Lawyer Journal](https://lsvn.vn/doanh-nghiep-phai-xoa-du-lieu-ca-nhan-nguoi-lao-dong-sau-khi-cham-dut-hop-dong-a160294.html)).

### A7-Q03.1 — Who decides how long data is kept?

**B.** The platform sets one period for each record type and applies it to every organization, starting with the values below. These values are provisional until legal review before launch, and the platform may change them afterwards. Each module states the period for its new record types.

| Record type | Period |
|---|---|
| Financial records, orders, payments, shifts, stock movements | 10 years from the end of the financial year |
| Former employees' personal contact details | 30 days after employment ends |
| Customer contacts on an order | 90 days after the order is completed, then anonymized |
| Invitations never activated | 30 days after expiry |
| Unused draft branches | Until the organization deletes them |

> **V1** · Fixed periods by record type · **Enhance** · longer periods chosen by the organization

### A7-Q03.2 — How long are financial records kept while the organization is active?

**B.** Keep them for 10 years from the end of their financial year, without separating shorter classes. The organization keeps any record that the law requires permanently outside the system. Archiving a branch does not shorten the period.

> **V1**

### A7-Q03.3 — What happens to a former employee's data?

**B.** Thirty days after employment ends, delete personal details that are no longer needed, such as private contacts and home address. Keep the name, employee code, employment dates, actions on records and documents the law requires, each for its own period. Rejoining within 30 days reuses the existing details. The personal account on the platform is separate (BR-267).

> **V1**

### A7-Q03.4 — Who handles a person's deletion request?

**B.** Each holder handles its own data, as listed below, after verifying the requester. The answer states what was deleted, what is kept and why. One holder never deletes or reveals the data of another. Legal review sets the response deadline.

| Requester | Data | Handled by |
|---|---|---|
| Employee | Employee record in an organization | That organization |
| Account holder | Personal account on the platform | The platform |
| Customer | Contact recorded on an order | The organization that took the order |

> **V1** · Requests handled by staff · **Enhance** · self-service privacy portal

### A7-Q03.5 — What happens to a closed organization's data?

**B.** Lock the data for 90 days after closing. Nobody in the organization has access. During that time the verified owner contact may obtain one full export through the confirmation in BR-541. Send a final notice before deletion, then delete the organization's data. Keep only what the platform needs to prove the contract, the closing and the deletion.

> **V1**

### A7-Q03.6 — What about backups?

**B.** Do not edit backups. Each backup expires after 30 days. After restoring a backup, apply every deletion made since that backup before users can access the system.

> **V1**

### A7-Q03.7 — How does deletion run?

**B.** Run deletion automatically on schedule. Organization Admin may place a hold on specific records because of a dispute or a request from a competent authority, with a reason. Held records are not deleted, and BR-611 limits how long a hold lasts. Log the record type, number and time of each deletion without the deleted content.

> **V1** · Scheduled deletion with holds · **Enhance** · deletion certificates

## A.7 review decisions · **V1**

These decisions close the cases found in the [A.7 review](../../A7-review.md).

### A7-R01 — What happens to a personal account nobody uses?

**B.** A person may close their account when no membership is active. An account with no active membership and no sign-in for 24 months receives a notice and is deleted 30 days later. Signing in during that time keeps it. Records in organizations keep their own names and codes for their own periods. The 24 months await legal review with BR-603.

> **V1**

### A7-R02 — How long can a hold last?

**B.** Review each hold every 180 days. Organization Admin renews it with a reason. After two unanswered reminders the hold ends and normal deletion resumes. A hold requested by a competent authority ends only when that request ends.

> **V1**

### A7-R03 — What happens to an organization that never pays?

**B.** After 90 days read-only under BR-597, send a 30-day closing notice to Organization Admins and the owner contact. If the fee is still unpaid, the platform closes the organization and BR-607 applies. Payment before that day restores normal use. Export stays available until the closing day. The service terms must state this rule before launch. BR-802 applies the same periods to a trial without an agreement. BR-805 pauses these periods during a dispute freeze.

> **V1**
