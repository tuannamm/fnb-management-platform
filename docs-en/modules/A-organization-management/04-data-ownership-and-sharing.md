# A.4 — Data ownership and sharing

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.4 covers data inside one organization. Sharing between organizations is settled in A1-Q12 (BR-208–BR-243) and remains Enhance. A.4 does not reopen tenant isolation (BR-04, BR-07), brand separation (BR-21), scope filtering (BR-488) or handover of outstanding work when someone leaves (BR-370).

| Topic | Question | Status |
|---|---|---|
| A4-Q01 | Who owns data and which unit manages each record? | Confirmed · BR-521–BR-526 |
| A4-Q02 | What can brands and branches share inside one organization? | Confirmed · BR-527–BR-533 |
| A4-Q03 | When may the platform access organization data, and how does an organization export it? | Open |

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

## A4-Q02 — Sharing between brands and branches · **V1 + Enhance**

### A4-Q02.1 — How does someone gain access to another unit's data?

**B.** Access to another unit's data comes only from a role assignment with a suitable scope. Managers cannot share data with each other directly. BR-528, BR-529, BR-531 and the shared document in BR-525 define the only built-in exceptions.

> **V1** · Role assignments only · **Enhance** · sharing settings by data type (BR-21)

### A4-Q02.2 — What does one branch see about another?

**B.** Members with an active role assignment can see a basic directory of the organization's branches: name, address, work phone, opening hours and open or closed status. The directory contains no staff list, stock, revenue or orders. The employee directory in BR-300 remains Enhance.

> **V1**

### A4-Q02.3 — What does a branch see of the supplying warehouse's stock?

**B.** When preparing a supply request, a branch sees available or unavailable for each ingredient that warehouse supplies to it. Available means the available quantity is above zero and does not guarantee the requested amount. The warehouse confirms when it processes the request. Exact quantities stay hidden (BR-485).

> **V1** · Available or unavailable · **Enhance** · stock lookup between branches

### A4-Q02.4 — May a branch compare its results with others?

**A.** A user with branch scope sees only that branch's results. Comparing branches requires a role with brand or organization scope. V1 shows no averages or rankings to branch users because a small group reveals the others' results.

> **V1** · Own results · **Enhance** · anonymous comparisons with enough branches

### A4-Q02.5 — What does one unit see about an employee who also works elsewhere?

**B.** Within the same organization, a manager sees the assignment at their own unit and an indicator that another assignment exists. The unit, role and schedule of the other assignment stay hidden unless the viewer's scope covers it. Never show an indicator for work at another organization (BR-375).

> **V1**

### A4-Q02.6 — Who may use customer contacts recorded on an order?

**B.** Only the brand and the branches handling that order may use the contact, and only to complete, support and reconcile it. Role and field permissions still apply. Do not use it for marketing or share it with another brand. Customer profiles and marketing consent belong to the customer group.

> **V1** · Per order · **Enhance** · customer profiles shared with consent (BR-271, BR-276)

### A4-Q02.7 — How does changing a shared catalog entry affect units that use it?

**B.** Show how many places use the entry before saving. Block archiving while it is in use. Lock an ingredient's base unit after its first transaction and require a new entry for a different base unit. Renaming is allowed, and earlier documents keep the recorded name. Log every change.

> **V1**

## A4-Q03 — Platform access and data export · Open

The options below are proposals. Nothing here is a confirmed requirement. Closing an organization and retention belong to A.7. Log readers belong to A.8.

| Code | Question | A | B | C |
|---|---|---|---|---|
| A4-Q03.1 | What does Platform Admin see by default? | All organization data | Organization name, status, administrator contacts and technical usage | Nothing at all |
| A4-Q03.2 | How does platform support view business data? | Freely when needed | Organization Admin grants read-only access with a scope and time limit | Never, screenshots only |
| A4-Q03.3 | May the platform access data without consent in an emergency? | Never | Two platform staff approve, with a reason, a time limit and notice to the organization | Any Platform Admin |
| A4-Q03.4 | May support change data for the organization? | Yes, when support access is open | No, the organization makes the change | Yes, after a confirmation |
| A4-Q03.5 | Who may export all organization data? | Organization Admin alone | Organization Admin requests and the verified owner contact confirms | The platform on request by email |
| A4-Q03.6 | What does the full export contain? | PDF reports | CSV files by record type with codes and a guide | A raw database copy |
| A4-Q03.7 | May the platform use organization data for its own purposes? | Freely | Service operation and anonymous totals only, other uses need consent | Not even for operation |

**Enhance** · Scheduled exports, export through an API, support access by ticket and a dashboard of support sessions.
