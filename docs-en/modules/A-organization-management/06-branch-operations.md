# A.6 — Branch operations

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.6 defines how one branch runs a working day with the V1 sales scope in BR-564. Order, payment and shift details belong to M13, M20 and M22. A.6 does not reopen the business-day cutoff (BR-37), local hours (BR-499) or pausing an item (BR-502).

| Topic | Question | Status |
|---|---|---|
| A6-Q01 | Who takes orders and payments, and how does an order move through the branch? | Confirmed · BR-565–BR-571 |
| A6-Q02 | How do sales shifts open, close and account for cash? | Confirmed · BR-572–BR-578 |
| A6-Q03 | What happens when a branch pauses, closes early or loses its connection? | Open |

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

**B.** Confirming payment for a sales order at the assigned branch is an ordinary permission. Cashier uses the regular staff limits of 30 minutes idle and 12 hours in total, and MFA is optional. Refunds, cancelling a paid order and receipts or expenses outside an order remain sensitive. BR-577 covers cash moved during a shift. This amends BR-508.

> **V1**

## A6-Q02 — Sales shifts and cash · **V1 + Enhance**

### A6-Q02.1 — Who does a shift belong to?

**B.** A shift belongs to one cashier at one branch with one cash drawer. A cashier has at most one open shift at a time. Two cashiers working together have two shifts and keep their cash apart.

> **V1** · One cashier per drawer · **Enhance** · shared drawers

### A6-Q02.2 — When must a shift be open?

**B.** A cashier must have an open shift before confirming any payment, including bank transfers. Opening requires the opening cash, which may be zero. Creating orders needs no shift. Every payment and refund records its shift.

> **V1**

### A6-Q02.3 — How is cash counted at closing?

**B.** The cashier enters the counted cash before the system shows the expected cash and the difference. The submitted count cannot be edited. List bank transfers separately for comparison with the bank account. They are not part of the cash count. The table shows the calculation.

| Entry | Example |
|---|---:|
| Opening cash | 500,000 VND |
| Cash received for orders | + 2,000,000 VND |
| Cash refunded | − 0 VND |
| Cash added or taken out | − 50,000 VND |
| Expected cash | 2,450,000 VND |
| Counted cash | 2,400,000 VND |
| Difference | − 50,000 VND |

> **V1** · Count before comparison · **Enhance** · count by banknote, printed reports and bank matching

### A6-Q02.4 — What happens to a difference?

**B.** Record every surplus or shortage with a reason. The shift closes so the cashier can leave. A holder of the shift difference option under BR-516 reviews it later. Cashiers cannot review their own shift, except under BR-517. The system never deducts pay.

> **V1** · Review every difference · **Enhance** · difference thresholds

### A6-Q02.5 — What about unpaid orders at closing?

**B.** Unpaid orders stay open at the branch and do not block closing. The payment counts in the shift of the cashier who collects it. Show the number of open orders when closing.

> **V1**

### A6-Q02.6 — May cash leave or enter the drawer during a shift?

**B.** Yes. The cashier records the amount, direction and reason. It changes the expected cash at once and goes to a holder of the expense approval option for review, even after the shift closes. If refused, the amount becomes part of the shift difference. This record is a shift statement, not an expense document. Someone with the matching permission creates the expense after approval.

> **V1**

### A6-Q02.7 — What if a cashier forgets to close?

**B.** The shift stays open. Remind the cashier and Branch Manager after the business-day cutoff. Branch Manager may count the cash and close it on the cashier's behalf, and the log names both people. A cashier cannot open a new shift while the old one is open. Revenue follows the payment time and the cutoff in BR-37, not the closing time.

> **V1**

## A6-Q03 — Branch status and interruptions · Open

The options below are proposals. Nothing here is a confirmed requirement. Permanent closure belongs to A.7.

| Code | Question | A | B | C |
|---|---|---|---|---|
| A6-Q03.1 | Which operating states does V1 need? | Open and closed | Open, paused and closed, separate from draft or active | A state for each channel |
| A6-Q03.2 | Does the state follow opening hours? | No, always changed by hand | Yes, and Branch Manager can open, pause or close early with a reason | Hours are information only |
| A6-Q03.3 | What still works while a branch is paused or closed? | Everything | No new orders or items, but existing orders, payments, shifts and stock work continue | Nothing |
| A6-Q03.4 | What happens when the connection is lost? | Submissions stop, and paper orders cannot be entered later | Submissions stop, and paper orders can be entered later with a clear mark | Orders are saved on the device and sent later |
| A6-Q03.5 | Who learns about an unplanned pause? | Nobody | Brand Admin and Organization Admin, with the reason and expected reopening | Customers by message |
| A6-Q03.6 | Who approves when Branch Manager is absent? | Work waits | Another person who already holds the needed role or option | The most senior cashier automatically |
| A6-Q03.7 | How does the business day end? | Nothing happens | An automatic summary lists sales and unfinished work without locking data | The manager must close the day before the next one starts |

**Enhance** · A state per channel, holiday schedules, temporary substitutes with an end date, notices to customers and locking a closed day.
