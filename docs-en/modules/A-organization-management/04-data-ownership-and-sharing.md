# A.4 — Data ownership and sharing

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.4 covers data inside one organization. Sharing between organizations is settled in A1-Q12 (BR-208–BR-243) and remains Enhance. A.4 does not reopen tenant isolation (BR-04, BR-07), brand separation (BR-21), scope filtering (BR-488) or handover of outstanding work when someone leaves (BR-370).

| Topic | Question | Status |
|---|---|---|
| A4-Q01 | Who owns data and which unit manages each record? | Confirmed · BR-521–BR-526 |
| A4-Q02 | What can brands and branches share inside one organization? | Open |
| A4-Q03 | When may the platform access organization data, and how does an organization export it? | Planned |

## A4-Q01 — Data ownership and management level · **V1 + Enhance**

### A4-Q01.1 — Who owns business data?

**B.** The organization owns its business data. Each record has exactly one managing unit: the organization, a brand, a branch or a warehouse. The creator is kept only for traceability and gains no ownership or continuing access. Data stays with its managing unit when the creator moves or leaves. Personal profiles on the platform follow A2-Q02.

> **V1**

### A4-Q01.2 — How is the managing unit chosen?

**B.** The platform fixes the level for each record type as shown below. The creator selects only a specific unit within their scope. Employee records are managed at organization level, while assignments decide which HR users and managers see them. Head office expenses are visible only to assignments with organization scope. Other modules must state the level of each new record type.

| Level | Records |
|---|---|
| Organization | Legal entities, brands, employee records, ingredients, units, suppliers, head office expenses |
| Brand | Products, variants, menus |
| Branch | Opening hours, item availability, supply requests, branch receipts and expenses |
| Warehouse | Stock balances, receipts, issues, counts |

> **V1**

### A4-Q01.3 — Where are ingredients, units and suppliers kept?

**B.** Keep one catalog of ingredients, units and suppliers for the whole organization. Products and menus remain separate by brand. This is a deliberate exception to BR-21 for these three catalogs only. Using a shared entry reveals no other brand's products, recipes, purchase prices or stock.

> **V1** · One shared catalog · **Enhance** · catalogs that differ by brand

### A4-Q01.4 — Who maintains the shared catalog?

**B.** Product Manager with organization scope manages ingredients and units. Managing suppliers is a predefined option granted by Organization Admin on a specific role assignment, using the BR-516 mechanism. Other users may find and use existing entries when their role needs them. Product Manager limited to a brand or branch cannot edit shared entries. Supplier bank details and purchase prices remain protected fields.

> **V1** · Controlled editing · **Enhance** · requests for new entries and merging duplicates

### A4-Q01.5 — Who manages a document between two units?

**B.** Use one shared document. The sending unit is its managing unit and the receiving unit is recorded as a participant. Each side updates only its own part and can view the other part of that document. Send discrepancies to a holder of the approval option in BR-516. Sharing the document does not reveal the other unit's stock balance (BR-485).

> **V1**

### A4-Q01.6 — Is the business owner recorded in V1?

**B.** Record one owner or authorized representative verified by the platform. Use the record only for contact and exceptional recovery under BR-468. It grants no access (BR-464). A change requires separate verification, notice to the previous person and platform confirmation before it takes effect. A.8 defines acceptable evidence and how disputes are handled.

> **V1** · One verified contact · **Enhance** · multiple owners and contributions (BR-144–BR-147)

## A4-Q02 — Sharing between brands and branches · Open

The options below are proposals. Nothing here is a confirmed requirement. Price and menu inheritance belong to A.5.

| Code | Question | A | B | C |
|---|---|---|---|---|
| A4-Q02.1 | How does someone gain access to another unit's data? | Managers share with each other | Only through a role assignment with a suitable scope | A sharing switch per data type |
| A4-Q02.2 | What does one branch see about another? | Nothing | Name, address, work phone, hours and open or closed status | All operating data |
| A4-Q02.3 | What does a branch see of the supplying warehouse's stock? | Nothing | Available or unavailable per ingredient | Exact quantities |
| A4-Q02.4 | May a branch compare its results with others? | Its own results only | An anonymous average | Every branch by name |
| A4-Q02.5 | What does one unit see about an employee who also works elsewhere? | The whole record and all assignments | Its own assignment and that another assignment exists | Only its own assignment |
| A4-Q02.6 | Who may use customer contacts recorded on an order? | Every brand in the organization | Only the brand and branches handling that order | Every branch of the brand |
| A4-Q02.7 | How does changing a shared catalog entry affect units that use it? | Apply immediately | Show the impact, block archiving while in use and lock the base unit after transactions | Every brand must approve |

**Enhance** · Sharing settings by data type (BR-21), stock lookup between branches, anonymous comparisons and shared customer profiles (BR-271, BR-276).
