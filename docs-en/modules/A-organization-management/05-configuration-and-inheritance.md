# A.5 — Configuration and inheritance

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.5 decides how a value set once applies to many branches. It does not reopen the legal entity default (BR-11), the business-day cutoff per branch (BR-37), local hours (BR-499) or local item availability (BR-502). Detailed pricing belongs to M10 and menus to M09.

| Topic | Question | Status |
|---|---|---|
| A5-Q01 | How do lower levels follow or replace a shared value? | Confirmed · BR-543–BR-549 |
| A5-Q02 | Who may change a setting, when does it apply and how is it restored? | Open |
| A5-Q03 | Which settings does V1 need and what must be ready before opening? | Planned |

## A5-Q01 — Inheritance and overrides · **V1 + Enhance**

### A5-Q01.1 — Which levels does V1 support?

**B.** Support organization, brand and branch. A setting uses only the levels listed for it in BR-544. A business with one branch enters a shared value once.

> **V1** · Three levels · **Enhance** · devices and branch groups

### A5-Q01.2 — Which settings may have an own value at a lower level?

**B.** The platform fixes the list below. A setting that does not allow an own value cannot be replaced at a lower level, including through the API. Each module adds its settings to this list.

| Setting | Shared value | Own value allowed |
|---|---|---|
| Currency, time zone | Organization | No |
| Default legal entity | Organization | No in V1 (BR-11) |
| Name, logo | Brand | No in V1 (BR-23) |
| Item price | Brand | Branch |
| Items on sale | Brand | Branch |
| Opening hours, business-day cutoff, service modes | None | Set per branch (BR-31, BR-36–BR-37) |
| MFA, session limits | Platform | No (BR-458, BR-508) |

> **V1** · Fixed list · **Enhance** · locks chosen by the organization

### A5-Q01.3 — What happens to own values when the shared value changes?

**B.** Keep own values. Places that follow the shared value change with it. Before saving, list which places will change and which keep an own value.

> **V1**

### A5-Q01.4 — How does a branch return to the shared value?

**B.** Provide a "use shared value" action that removes the own value and follows later changes. An own value equal to the shared value is still an own value. Always show where the current value comes from.

> **V1**

### A5-Q01.5 — What values does a new branch receive?

**B.** A new branch follows the shared values from the start and enters only settings that belong to the branch. Do not copy shared values into the branch.

> **V1** · Follow shared values · **Enhance** · branch templates

### A5-Q01.6 — How are prices set by branch?

**B.** Set a brand price and allow an own branch price where needed. Creating, changing or removing either price requires the price approval option in BR-516 with a scope that covers the affected places. M10 defines detailed pricing.

> **V1** · Brand and branch prices · **Enhance** · price lists by time, channel or holiday

### A5-Q01.7 — How are items on sale chosen by branch?

**B.** Use one menu per brand. Product Manager chooses which branches sell each item within their scope. Branch Manager may only pause and resume an item its branch sells (BR-502). Show "not sold here" separately from "paused".

> **V1**

## A5-Q02 — Changing settings · Open

The options below are proposals. Nothing here is a confirmed requirement.

| Code | Question | A | B | C |
|---|---|---|---|---|
| A5-Q02.1 | Who may change a setting? | Organization Admin for everything | The role responsible for each group of settings | Anyone with a matching scope |
| A5-Q02.2 | When does a change apply? | As soon as it is saved or approved | At a scheduled date and time | At the start of the next business day |
| A5-Q02.3 | What happens to an open order when a price changes? | The whole order is recalculated | Items already added keep their price and new items use the new price | The whole order keeps the old prices |
| A5-Q02.4 | Which changes need approval? | All of them | Prices and the legal entity only | None |
| A5-Q02.5 | What if two people edit the same setting? | The last save wins | The later save is blocked until the new value is reviewed | The first person locks the screen |
| A5-Q02.6 | How is an earlier value restored? | Retype it from memory | Choose it from history as a new change | Roll back all settings to a date |
| A5-Q02.7 | Which settings are locked once transactions exist? | None | Currency is locked, and a new time zone or cutoff applies from the next business day | All organization settings |

Proposed responsibility for A5-Q02.1:

| Group | Responsible |
|---|---|
| Currency, time zone, legal entity | Organization Admin |
| Name, logo | Brand Admin |
| Items, items on sale | Product Manager |
| Prices | Product Manager proposes, a price approver approves (BR-516) |
| Opening hours, business-day cutoff, service modes | Branch Manager |

**Enhance** · Scheduled changes, bulk changes across chosen branches, configurable approval and restoring a full set of settings.
