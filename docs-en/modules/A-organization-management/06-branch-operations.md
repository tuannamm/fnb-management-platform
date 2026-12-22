# A.6 — Branch operations

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.6 defines how one branch runs a working day with the V1 sales scope in BR-564. Order, payment and shift details belong to M13, M20 and M22. A.6 does not reopen the business-day cutoff (BR-37), local hours (BR-499) or pausing an item (BR-502).

| Topic | Question | Status |
|---|---|---|
| A6-Q01 | Who takes orders and payments, and how does an order move through the branch? | Confirmed · BR-565–BR-571 |
| A6-Q02 | How do sales shifts open, close and account for cash? | Open |
| A6-Q03 | What happens when a branch pauses, closes early or loses its connection? | Planned |

## A6-Q01 — Sales roles and service flow · **V1 + Enhance**

### A6-Q01.1 — May Cashier create orders?

**B.** Yes. Cashier creates orders and confirms payment. Service Staff create orders and add items but cannot confirm payment. Both roles have branch scope and one person may hold both. Neither role includes the rights marked with a dash below.

| Action | Service Staff | Cashier |
|---|:---:|:---:|
| Create an order, add items | ✅ | ✅ |
| Confirm payment received | — | ✅ |
| Approve cancelling a sent item | — | — |
| Change a price | — | — |

> **V1**

### A6-Q01.2 — Which orders do Service Staff see?

**B.** Service Staff and Cashier see all open orders at their branch and may continue an order someone else created. Record who performed each action. Service Staff see no revenue totals and no orders from other branches.

> **V1**

### A6-Q01.3 — When does the guest pay?

**B.** Set payment timing by service mode. The default is payment after for dine-in and before for takeaway. Branch Manager may change it for the branch. With payment before, items go to preparation only after payment is confirmed. With payment after, an order cannot close until it is paid or cancelled.

> **V1**

### A6-Q01.4 — How does the preparation area know what to make?

**B.** Show one shared web list per branch of items to make, oldest first, with quantity, options, notes and table. Service Staff and Cashier may mark an item done or undo a mistake. Preparation staff use one of these two roles in V1.

> **V1** · Shared preparation list · **Enhance** · kitchen display, stations and printing

### A6-Q01.5 — How are tables handled in V1?

**B.** Branch Manager keeps a simple table list for the branch. Each table has at most one open order and shows as free or in use. A dine-in order must have a table when the branch has a table list. A branch without tables needs no list.

> **V1** · Table list · **Enhance** · floor plan, reservations, moving and merging tables

### A6-Q01.6 — Who may cancel an item?

**B.** Staff may remove an item before it is sent to preparation. After it is sent, cancellation needs a reason and approval from a holder of the item cancellation option under BR-516. The requester cannot approve their own request, except under BR-517. Keep the cancelled item, reason, requester and approver in the order history.

> **V1**

### A6-Q01.7 — Is taking payment a sensitive permission under BR-508?

**B.** Confirming payment for a sales order at the assigned branch is an ordinary permission. Cashier uses the regular staff limits of 30 minutes idle and 12 hours in total, and MFA is optional. Refunds, cancelling a paid order and receipts or expenses outside an order remain sensitive. This amends BR-508.

> **V1**

## A6-Q02 — Sales shifts and cash · Open

The options below are proposals. Nothing here is a confirmed requirement.

| Code | Question | A | B | C |
|---|---|---|---|---|
| A6-Q02.1 | Who does a shift belong to? | The whole branch | One cashier with one cash drawer | V1 has no shifts |
| A6-Q02.2 | When must a shift be open? | Never required | Before confirming any payment, with the opening cash entered | Only for cash |
| A6-Q02.3 | How is cash counted at closing? | The expected amount is shown first | The cashier enters the count before seeing the expected amount | No count |
| A6-Q02.4 | What happens to a difference? | The cashier corrects the count until it matches | It is recorded with a reason and reviewed by an approver | It is deducted from pay automatically |
| A6-Q02.5 | What about unpaid orders at closing? | The shift cannot close | They stay open at the branch and count in the shift that collects the money | They are cancelled |
| A6-Q02.6 | May cash leave or enter the drawer during a shift? | Yes, without a record | Yes, recorded with a reason and sent for review | Never |
| A6-Q02.7 | What if a cashier forgets to close? | The system closes it with no difference | It stays open with reminders and a manager closes it with a count | A new shift simply replaces it |

**Enhance** · Shared drawers with several cashiers, difference thresholds, counts by banknote, printed closing reports and automatic bank matching.
