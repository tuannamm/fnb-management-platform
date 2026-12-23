# A.5 — Configuration and inheritance

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.5 decides how a value set once applies to many branches. It does not reopen the legal entity default (BR-11), the business-day cutoff per branch (BR-37), local hours (BR-499) or local item availability (BR-502). Detailed pricing belongs to M10 and menus to M09.

| Topic | Question | Status |
|---|---|---|
| A5-Q01 | How do lower levels follow or replace a shared value? | Confirmed · BR-543–BR-549 |
| A5-Q02 | Who may change a setting, when does it apply and how is it restored? | Confirmed · BR-550–BR-556 |
| A5-Q03 | Which settings does V1 need and what must be ready before opening? | Confirmed · BR-557–BR-563 |

## A5-Q01 — Inheritance and overrides · **V1 + Enhance**

### A5-Q01.1 — Which levels does V1 support?

**B.** Support organization, brand and branch. A setting uses only the levels listed for it in BR-544. A business with one branch enters a shared value once.

> **V1** · Three levels · **Enhance** · devices and branch groups

### A5-Q01.2 — Which settings may have an own value at a lower level?

**B.** The platform fixes the list below. A setting that does not allow an own value cannot be replaced at a lower level, including through the API. Each module adds its settings to this list. BR-809 allows one legal entity in V1.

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

**B.** Set a brand price and allow an own branch price where needed. Creating, changing or removing either price requires the price approval option in BR-516 with a scope that covers the affected places. BR-553 defines the approval. M10 defines detailed pricing.

> **V1** · Brand and branch prices · **Enhance** · price lists by time, channel or holiday

### A5-Q01.7 — How are items on sale chosen by branch?

**B.** Use one menu per brand. Product Manager chooses which branches sell each item within their scope. BR-661 sets the default. Branch Manager may only pause and resume an item its branch sells (BR-502). Show "not sold here" separately from "paused".

> **V1**

## A5-Q02 — Changing settings · **V1 + Enhance**

### A5-Q02.1 — Who may change a setting?

**B.** The role responsible for each group of settings changes it within its assigned scope, as listed below. Other roles may view a setting when their work needs it. Each module names the responsible role for its own settings.

| Group | Responsible |
|---|---|
| Currency, time zone, legal entity | Organization Admin |
| Name, logo | Brand Admin |
| Items, items on sale | Product Manager |
| Prices | Product Manager proposes, a price approver approves (BR-516) |
| Opening hours, business-day cutoff, service modes | Branch Manager |

> **V1**

### A5-Q02.2 — When does a change apply?

**A.** Apply a change as soon as it is saved, or as soon as it is approved when approval is required. Exceptions are the time zone and business-day cutoff in BR-556.

> **V1** · Immediate · **Enhance** · scheduled changes

### A5-Q02.3 — What happens to an open order when a price changes?

**B.** Items already added keep the price recorded when they were added. Items added later use the new price. Never recalculate closed orders. BR-674 defines order edits and BR-570 cancellations.

> **V1**

### A5-Q02.4 — Which changes need approval?

**B.** Only prices, the legal entity, receiving accounts (BR-702) and tax settings (BR-710) need approval in V1. A holder of the price approval option approves prices and another Organization Admin approves the legal entity. The requester cannot approve their own change, except under BR-517. The old value stays in force until approval. Other changes are logged without approval.

> **V1** · Fixed list · **Enhance** · configurable approval

### A5-Q02.5 — What if two people edit the same setting?

**B.** Block the later save when the value has changed since that person opened it. Show the current value, who changed it and when, then require a new review before saving. The same check applies when an approver opens a proposal whose original value has changed.

> **V1**

### A5-Q02.6 — How is an earlier value restored?

**B.** Keep a history of each setting with the actor, time, old value and new value. Restoring an earlier value creates a new change that follows the same rights and approval. It never erases later history.

> **V1** · Restore one setting · **Enhance** · restore a full set

### A5-Q02.7 — Which settings are locked once transactions exist?

**B.** Lock the currency after the organization's first transaction. A new time zone or business-day cutoff applies from the next business day. Earlier transactions keep their recorded business day, time and amount.

> **V1**

## A5-Q03 — V1 settings and setup checklist · **V1 + Enhance**

### A5-Q03.1 — How is a new organization set up?

**B.** Provide a guided checklist that saves progress and can be completed in any order. Each entry opens the normal settings screen. Show each user the entries they may complete and who is responsible for the rest.

> **V1** · Guided checklist · **Enhance** · business templates and file import

### A5-Q03.2 — What must exist before a branch is activated?

**B.** Require only the data below. Modules may add a requirement only when their function cannot work without it.

| Level | Required | Can wait |
|---|---|---|
| Organization | Name, active Organization Admin, currency, time zone | Legal entity until an operation needs it (BR-09) |
| Brand | Name, one item with an approved price | Logo |
| Branch | Name, address, opening hours, business-day cutoff, one service mode, one item on sale, one person with an active role | Warehouse (BR-65), own prices |

> **V1**

### A5-Q03.3 — What happens when required data is missing?

**B.** Block activation of that branch only. Show each missing entry and the responsible role. Other branches keep working.

> **V1**

### A5-Q03.4 — Who activates a branch?

**B.** Organization Admin or a Brand Admin authorized to create branches under BR-34 activates it by a deliberate action. A complete checklist never activates a branch automatically. Log who activated it and when.

> **V1**

### A5-Q03.5 — How does the team practise before opening?

**B.** A draft branch accepts settings and lets staff view its menu, prices and their own rights. It refuses orders, payments and stock movements. Draft data never appears in business reports.

> **V1** · Draft branch · **Enhance** · separate practice environment

### A5-Q03.6 — What if required data is later removed?

**B.** On an active branch, block the removal of required data and allow only a replacement. If it becomes missing for another reason, stop only the affected operation and notify the responsible role. Do not suspend the branch automatically.

> **V1**

### A5-Q03.7 — Which defaults does V1 suggest?

**B.** Suggest VND, the Asia/Ho_Chi_Minh time zone, a 00:00 business-day cutoff and both dine-in and takeaway. The user confirms or changes them. When opening hours pass midnight, ask whether the cutoff should move.

> **V1** · Vietnam defaults · **Enhance** · defaults by country

## V1 sales scope · **V1 + Enhance**

This decision came up while preparing the setup checklist. See also the [A.5 review](../../A5-review.md).

### A5-R01 — Does V1 record sales?

**B.** Yes. V1 records orders in a browser and staff confirm payment by hand, as listed below. This needs a connection. It does not bring back the dedicated POS app (APP-03, M11) or offline processing. The two new roles extend the catalog in A3-Q02. A.6 defines how a branch works with them, while M13, M20 and M22 define order, payment and shift details.

| V1 | Enhance |
|---|---|
| Staff create orders in a browser for dine-in and takeaway | Customers order by QR, website or app |
| Staff mark cash or bank transfer as received | Payment gateway, cards and wallets with automatic confirmation |
| Order and item cancellation with a reason, sales shifts and cash counts | Delivery and connected partner channels. BR-770 covers platform orders typed in by staff |
| Service Staff and Cashier roles with branch scope | Kitchen display, station routing and kitchen printing |
| E-invoices through one provider (BR-707) | Several e-invoice providers |

> **V1** · Browser orders and manual payment confirmation · **Enhance** · self-ordering, payment gateway and delivery
