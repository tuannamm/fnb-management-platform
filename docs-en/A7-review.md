# A.7 review · Lifecycle management

[Reading map](README.md) · [Decisions](modules/A-organization-management/07-lifecycle-management.md) · [BRD](BRD.md) · [Release scope](release-scope.md)

All three topics are recorded. The review found three gaps, A7-R01–A7-R03. All are confirmed as option B in BR-610–BR-612. All 24 decisions include V1 work. Retention periods also need legal review before launch. This is a specification review. No software tests have run.

| Topic | BRD | V1 only | Enhance only | Split | Removed | Total |
|---|---|---:|---:|---:|---:|---:|
| A7-Q01 · Closing and archiving units | BR-589–BR-595 | 5 | 0 | 2 | 0 | 7 |
| A7-Q02 · Suspending and closing an organization | BR-596–BR-602 | 5 | 0 | 2 | 0 | 7 |
| A7-Q03 · Data retention and deletion | BR-603–BR-609 | 4 | 0 | 3 | 0 | 7 |
| A7-R01–R03 · Review decisions | BR-610–BR-612 | 3 | 0 | 0 | 0 | 3 |
| Total | BR-589–BR-612 | 17 | 0 | 7 | 0 | 24 |

## Closing timeline

```text
Branches archived → export offered → Organization Admin requests → owner contact confirms
    → 30 days read-only, can be cancelled → closed
    → 90 days locked, owner contact may obtain one export → final notice → deleted
    → backups expire within 30 more days
```

## Consistency checks

| Rules compared | Result |
|---|---|
| BR-267, BR-592, BR-602 | Consistent. Closing a branch or organization ends rights there and never the personal account. |
| BR-496, BR-594 | Consistent. Reopening never restores former rights. |
| BR-521, BR-597, BR-600 | Consistent. The organization owns its data, so unpaid fees never block an export. |
| BR-552, BR-604–BR-605 | Consistent. Past records keep prices and the name of the person who acted. |
| BR-532, BR-603 | Consistent. Customer contacts serve one order and are anonymized after 90 days. |
| BR-604, BR-607 | Different by design. The 10-year period applies while an organization is a customer. After closing, the organization keeps its own records. |

## Confirmed review decisions

Each case keeps the options that were considered. The exact rules are in the BRD.

### A7-R01 · What happens to a personal account nobody uses? (BR-267, BR-602, BR-606)

Hà leaves every organization and never signs in again. The account keeps a phone number and email with no purpose or end date.

- **A.** Keep it forever.
- **B.** The person may close the account at any time when no membership is active. An account with no membership and no sign-in for 24 months receives a notice and is deleted 30 days later. Past records in organizations keep their own names and codes.
- **C.** Delete it as soon as the last membership ends.

Confirmed: **B** (BR-610).

### A7-R02 · How long can a hold last? (BR-609)

A hold stops deletion without an end date. A forgotten hold would keep personal data forever.

- **A.** No limit.
- **B.** Review each hold every 180 days. Organization Admin renews it with a reason. If nobody answers after two reminders, the hold ends and normal deletion resumes.
- **C.** A fixed limit of 90 days without renewal.

Confirmed: **B** (BR-611). A hold requested by a competent authority ends only when that request ends.

### A7-R03 · What happens to an organization that never pays? (BR-597, BR-601, BR-607)

An overdue organization becomes read-only but never closes. The platform would keep its data indefinitely.

- **A.** Leave it read-only.
- **B.** After 90 days read-only, send a 30-day closing notice to Organization Admins and the owner contact. If the fee is still unpaid, the platform closes the organization and BR-607 applies. Export stays available until the closing day.
- **C.** Delete the data 30 days after the fee is due.

Confirmed: **B** (BR-612). The service terms must state this before launch.

## Carry forward to later topics

| Topic | Decision needed |
|---|---|
| A.8 | Log readers and log retention. Who on the platform may close an organization under A7-R03. |
| M25–M27 | Stock documents for closing a branch. |
| M50 | Service plans, fees, due dates and reminders. |
| Legal review | All periods in BR-603, the response deadline in BR-606 and contract terms for BR-597, BR-600 and BR-607. |

## Proposed acceptance cases

| Requirements | Scenario and expected outcome |
|---|---|
| BR-590, BR-591 | Archiving CN02 is sent through the API while a shift is open. The server refuses it and lists the shift. |
| BR-597 | A new order is sent to a read-only organization. It is refused, while payment of an open order succeeds. |
| BR-601–BR-602 | An old link is opened after closing. No data or organization name is shown. |
| BR-605, BR-608 | A backup taken before a deletion is restored. The deleted home address does not reappear. |
| BR-609 | A shift is on hold when its period ends. It stays, and other shifts of the same age are deleted. |
