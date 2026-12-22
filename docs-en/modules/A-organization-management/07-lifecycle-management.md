# A.7 — Lifecycle management

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.7 decides how units, organizations and data end or come back. It does not reopen deletion of unused drafts (BR-26, BR-44, BR-58, BR-78), resolving balances before archiving a warehouse (BR-78), ending employment (BR-267) or short pauses (BR-580). Moving a branch to another brand (BR-41) and transferring ownership (A1-Q11) remain Enhance.

| Topic | Question | Status |
|---|---|---|
| A7-Q01 | How do branches and brands close, get archived and reopen? | Open |
| A7-Q02 | How is an organization suspended, closed or restored? | Planned |
| A7-Q03 | How long is data kept, and when is it deleted? | Planned |

## A7-Q01 — Closing and archiving units · Open

The options below are proposals. Nothing here is a confirmed requirement.

| Code | Question | A | B | C |
|---|---|---|---|---|
| A7-Q01.1 | What state suits a two-month renovation? | Archive it and create a new branch later | A long pause with an expected date, keeping staff and settings | Change opening hours to none |
| A7-Q01.2 | What must be settled before a branch is archived? | Nothing | Orders, shifts, approvals, stock and deliveries in transit | A warning only |
| A7-Q01.3 | Who may archive a branch? | Branch Manager | Organization Admin, with separate verification and a reason | The platform |
| A7-Q01.4 | What happens to staff rights at that branch? | They stay | Roles scoped only to it end, other assignments and employment stay | Employment ends |
| A7-Q01.5 | Who sees data from an archived branch? | Nobody | Roles with brand or organization scope, read-only | Everyone who saw it before |
| A7-Q01.6 | How does an archived branch reopen? | Only as a new branch | It returns as a draft with its history, then passes setup and new role grants | It returns with all former roles |
| A7-Q01.7 | How is a brand archived? | All its branches are archived with it | Only after all its branches are archived | Its branches move to another brand |

**Enhance** · Scheduled archiving, closing several branches together, moving staff and stock in one step and transferring a branch between brands.
