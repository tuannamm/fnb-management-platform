# A.4 review · Data ownership and sharing

[Reading map](README.md) · [Decisions](modules/A-organization-management/04-data-ownership-and-sharing.md) · [BRD](BRD.md) · [Release scope](release-scope.md)

All three topics are recorded. The review found two gaps, A4-R01 and A4-R02. Both are confirmed as option B in BR-541–BR-542. All 22 decisions include V1 work. This is a specification review. No software tests have run.

| Topic | BRD | V1 only | Enhance only | Split | Removed | Total |
|---|---|---:|---:|---:|---:|---:|
| A4-Q01 · Data ownership and management level | BR-521–BR-526 | 3 | 0 | 3 | 0 | 6 |
| A4-Q02 · Sharing between brands and branches | BR-527–BR-533 | 3 | 0 | 4 | 0 | 7 |
| A4-Q03 · Platform access and data export | BR-534–BR-540 | 5 | 0 | 2 | 0 | 7 |
| A4-R01–R02 · Review decisions | BR-541–BR-542 | 2 | 0 | 0 | 0 | 2 |
| Total | BR-521–BR-542 | 13 | 0 | 9 | 0 | 22 |

## Consistency checks

| Rules compared | Result |
|---|---|
| BR-21, BR-523 | Consistent. Three shared catalogs are a stated exception. Products and menus stay separate by brand. |
| BR-485, BR-525, BR-529 | Consistent. A branch sees its document and an availability indicator, never the balance. |
| BR-526, BR-538 | Amended. BR-526 now also lets the owner contact confirm a full export. |
| BR-527, BR-535–BR-536 | Amended. BR-527 now separates sharing between units from platform access. |
| BR-473, BR-506, BR-538 | Consistent. A full export can exceed the requester's own rights, so another party confirms it. Reconciliation exports keep their own rules. |
| BR-517, BR-536 | Different by design. A one-person organization may self-confirm its own work. The platform may not self-approve access to someone else's data. |

## Confirmed review decisions

Each case keeps the options that were considered. The exact rules are in the BRD.

### A4-R01 · How does the owner contact confirm without an account? (BR-464, BR-526, BR-538)

The contact has no access and may have no account, yet must confirm a full export.

- **A.** Require the contact to have an account in the organization.
- **B.** Send a one-time confirmation to the verified phone or email. The contact can confirm or refuse, sees no business data, and the request expires after 72 hours. In the 24-hour wait under BR-538, any notified administrator can also stop the export.
- **C.** Platform staff call the contact.

Confirmed: **B** (BR-541).

### A4-R02 · Who edits the record of an employee working in several units? (BR-475, BR-522, BR-531)

Hà works at CN01 and CN03, each with its own HR user. The employee record is shared, so a change at CN01 also affects CN03.

- **A.** Any HR user covering one of the assignments may edit everything.
- **B.** Each employee has one primary unit. HR covering that unit edits the shared details. Other HR users edit only the assignment in their own unit.
- **C.** Only HR with organization scope may edit.

Confirmed: **B** (BR-542). HR with organization scope may still edit every record.

## Carry forward to later topics

| Topic | Decision needed |
|---|---|
| A.7 | Retention and export when an organization closes. |
| A.8 | Platform support role, approver list, evidence and disputes for the owner contact, technical data correction and log readers. |
| M25 | How stock staff request a missing ingredient when the Product Manager is absent. |
| Legal review | Service terms, personal data duties and consent before launch (BR-540). |

## Proposed acceptance cases

| Requirements | Scenario and expected outcome |
|---|---|
| BR-522, BR-527 | An Accountant with CN01 scope searches for head office rent. Nothing is returned, and the total excludes it. |
| BR-525, BR-529 | CN01 opens a transfer from K01. It sees the 10 kg dispatched on that document and no K01 balance in the page or the API response. |
| BR-535 | Support access for 4 hours is revoked after 1 hour. The next request is refused. |
| BR-536 | One platform staff member approves emergency access twice from two sessions. It is refused because both approvals come from one person. |
| BR-538 | The administrator and owner contact are the same person. The download is refused before 24 hours pass. |
