# A.5 review · Configuration and inheritance

[Reading map](README.md) · [Decisions](modules/A-organization-management/05-configuration-and-inheritance.md) · [BRD](BRD.md) · [Release scope](release-scope.md)

All three topics are recorded, along with the V1 sales scope in A5-R01. All 22 decisions include V1 work. The review found no open case inside A.5. This is a specification review. No software tests have run.

| Topic | BRD | V1 only | Enhance only | Split | Removed | Total |
|---|---|---:|---:|---:|---:|---:|
| A5-Q01 · Inheritance and overrides | BR-543–BR-549 | 3 | 0 | 4 | 0 | 7 |
| A5-Q02 · Changing settings | BR-550–BR-556 | 4 | 0 | 3 | 0 | 7 |
| A5-Q03 · V1 settings and setup checklist | BR-557–BR-563 | 4 | 0 | 3 | 0 | 7 |
| A5-R01 · V1 sales scope | BR-564 | 0 | 0 | 1 | 0 | 1 |
| Total | BR-543–BR-564 | 11 | 0 | 11 | 0 | 22 |

## Consistency checks

| Rules compared | Result |
|---|---|
| BR-11, BR-544 | Consistent. V1 uses the organization's legal entity. Brand and branch overrides stay in Enhance. |
| BR-502, BR-549 | Consistent. Product Manager decides where an item is sold. Branch Manager pauses it. |
| BR-516, BR-548, BR-553 | Consistent. Proposing a price does not approve it. BR-517 covers a one-person organization. |
| BR-545, BR-551–BR-552 | Consistent. A new shared price applies at once, keeps own prices and leaves items already ordered unchanged. |
| BR-37, BR-556 | Consistent. A new cutoff never moves earlier transactions to another business day. |
| BR-44, BR-561 | Consistent. A draft branch holds no transactions, so an unused draft can still be deleted. |
| BR-537, BR-557 | Consistent. The platform guides setup and does not enter data for the organization. |
| POS removal, BR-564 | Consistent. Browser orders need a connection. No dedicated POS app or offline processing returns. |

## Carry forward to later topics

| Topic | Decision needed |
|---|---|
| A.6 | Rights of Service Staff and Cashier, shifts and branch interruptions. |
| BR-508 | Recording receipts is sensitive. Decide whether a cashier taking payment falls under it (A6-Q01.7). |
| M10 | An item without an approved price must not be orderable. |
| M13, M20, M22 | Order, payment, refund and shift details within the BR-564 scope. |
| M21 | Taxes and invoices for V1 sales. Verify current Vietnamese rules. |

## Proposed acceptance cases

| Requirements | Scenario and expected outcome |
|---|---|
| BR-545, BR-546 | CN07 has an own price equal to the shared price. The shared price changes and CN07 keeps its value until it chooses the shared one. |
| BR-553–BR-554 | A proposal starts from 30,000 VND. Another change to 33,000 is approved first. The approver must review again before accepting the older proposal. |
| BR-552 | An order opened before a price change is paid after it. Items keep the prices recorded when they were added. |
| BR-558–BR-560 | Every required entry is complete. The branch stays in draft until an authorized person activates it. |
| BR-561, BR-564 | An order is sent to a draft branch through the API. The server refuses it. |
