# A.4 — Data ownership and sharing

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.4 covers data inside one organization. Sharing between organizations is settled in A1-Q12 (BR-208–BR-243) and remains Enhance. A.4 does not reopen tenant isolation (BR-04, BR-07), brand separation (BR-21), scope filtering (BR-488) or handover of outstanding work when someone leaves (BR-370).

| Topic | Question | Status |
|---|---|---|
| A4-Q01 | Who owns data and which unit manages each record? | Open |
| A4-Q02 | What can brands and branches share inside one organization? | Planned |
| A4-Q03 | When may the platform access organization data, and how does an organization export it? | Planned |

## A4-Q01 — Data ownership and management level · Open

The options below are proposals. Nothing here is a confirmed requirement.

| Code | Question | A | B | C |
|---|---|---|---|---|
| A4-Q01.1 | Who owns business data? | The person who created it | The organization, with one managing unit per record | The branch where it was created |
| A4-Q01.2 | How is the managing unit chosen? | The creator chooses freely | Fixed by record type | Everything at organization level |
| A4-Q01.3 | Where are ingredients, units and suppliers kept? | Separately in each branch | Once for the organization | Separately in each brand |
| A4-Q01.4 | Who maintains the shared catalog? | Organization Admin | Organization-scope Product Manager for ingredients and units, a granted option for suppliers | Anyone who records stock |
| A4-Q01.5 | Who manages a document between two units? | The sending unit only | One shared document where each side updates its own part | Two separate documents |
| A4-Q01.6 | Is the business owner recorded in V1? | No record | One verified owner or representative, for contact and recovery | All owners with percentages |

Proposed level for A4-Q01.2:

| Level | Records |
|---|---|
| Organization | Legal entities, brands, employee records, ingredients, units, suppliers, head office expenses |
| Brand | Products, variants, menus |
| Branch | Opening hours, item availability, supply requests, branch receipts and expenses |
| Warehouse | Stock balances, receipts, issues, counts |

**Enhance** · Catalogs that differ by brand, supplier rules by ingredient (BR-81), multiple owners and contributions (BR-144–BR-147).
