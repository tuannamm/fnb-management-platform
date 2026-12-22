# A.6 — Branch operations

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.6 defines how one branch runs a working day with the V1 sales scope in BR-564. Order, payment and shift details belong to M13, M20 and M22. A.6 does not reopen the business-day cutoff (BR-37), local hours (BR-499) or pausing an item (BR-502).

| Topic | Question | Status |
|---|---|---|
| A6-Q01 | Who takes orders and payments, and how does an order move through the branch? | Confirmed · BR-565–BR-571 |
| A6-Q02 | How do sales shifts open, close and account for cash? | Confirmed · BR-572–BR-578 |
| A6-Q03 | What happens when a branch pauses, closes early or loses its connection? | Confirmed · BR-579–BR-585 |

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

**B.** Show one shared web list per branch of items to make, oldest first, with quantity, options, notes and table. Service Staff and Cashier may mark an item done or undo a mistake. Preparation staff use one of these two roles in V1. BR-693 adds a filter by preparation area.

> **V1** · Shared preparation list · **Enhance** · kitchen display, stations and printing

### A6-Q01.5 — How are tables handled in V1?

**B.** Branch Manager keeps a simple table list for the branch. Each table has at most one open order, except as allowed by BR-692, and shows as free or in use. A dine-in order must have a table when the branch has a table list. A branch without tables needs no list.

> **V1** · Table list, moving to a free table (BR-673) · **Enhance** · floor plan, reservations and merging tables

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

**B.** The cashier enters the counted cash before the system shows the expected cash and the difference. The submitted count cannot be edited. BR-717 covers cash that goes to the branch safe. List bank transfers separately for comparison with the bank account. They are not part of the cash count. The table shows the calculation.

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

## A6-Q03 — Branch status and interruptions · **V1 + Enhance**

### A6-Q03.1 — Which operating states does V1 need?

**B.** An active branch is open, paused or closed. Keep these states separate from its lifecycle, as shown below. Dine-in and takeaway share one state in V1.

| Group | Question answered | Values |
|---|---|---|
| Lifecycle | Does this branch exist to do business? | Draft, active, archived |
| Operation | Is it serving guests now? | Open, paused, closed |

> **V1** · Three operating states · **Enhance** · a state per channel

### A6-Q03.2 — Does the state follow opening hours?

**B.** The branch opens and closes by its opening hours. Branch Manager may open longer, close early or pause with a reason. Opening longer or closing early lasts until the next scheduled change. A pause lasts until someone with the right reopens the branch.

> **V1** · Weekly hours with manual changes · **Enhance** · holiday schedules

### A6-Q03.3 — What still works while a branch is paused or closed?

**B.** Refuse new orders and added items. Continue preparing items already sent, taking payment, approved cancellation, closing shifts, stock work and settings. The server applies this rule to every channel and API request.

> **V1**

### A6-Q03.4 — What happens when the connection is lost?

**B.** Show that the connection is lost and stop submissions. Never save orders on the device for later sending. The branch may write orders on paper. After reconnection, a cashier first checks whether the order already exists, then enters it as a late entry with a reason. Allow late entries only for the current or previous business day, unless BR-629 extends the limit after a platform outage, and always mark them. Record them as shown below.

| Late entry | How it is recorded |
|---|---|
| Actual time | Entered by the cashier |
| Entry time | Recorded by the system |
| Price | The price in force at the actual time |
| Business day | Based on the actual time |
| Shift | The shift of the cashier who took the money (BR-586) |

> **V1**

### A6-Q03.5 — Who learns about an unplanned pause?

**B.** Pausing requires a reason and an expected reopening time. Show both to Brand Admin and Organization Admin and notify them. Remind Branch Manager when the expected time passes and the branch is still paused.

> **V1** · Internal notices · **Enhance** · notices to customers

### A6-Q03.6 — Who approves when Branch Manager is absent?

**B.** Only a person who already holds the needed role or approval option may act. Organization Admin may assign several Branch Managers to one branch or grant one approval option to a shift lead. Never pass rights automatically by seniority. Warn Organization Admin when a branch has nobody, or only one person, able to approve item cancellation.

> **V1** · Permanent grants in advance · **Enhance** · temporary substitutes

### A6-Q03.7 — How does the business day end?

**B.** After the cutoff, create a summary for Branch Manager with collected revenue, open shifts, unpaid orders, shift differences awaiting review and late entries. Update it when later entries change the day. Do not lock the data or stop the next day from starting. Finance decides accounting period locks.

> **V1** · Daily summary · **Enhance** · locking a closed day

## A.6 review decisions · **V1**

These decisions close the cases found in the [A.6 review](../../A6-review.md).

### A6-R01 — Which shift receives a late cash payment?

**B.** A late entry names the cashier who took the money and counts in that person's shift. If that shift is already closed, recalculate its difference and send it for review again. Record who entered it separately. This amends the shift row of BR-582.

> **V1**

### A6-R02 — Who refunds an order already paid?

**B.** The cashier requests a refund with a reason. A holder of the refund approval option under BR-516 approves it. The requester cannot approve it, except under BR-517. A cash refund leaves the requester's open shift. Keep the original payment and link the refund to it. BR-706 defines partial refunds and refunds by bank transfer.

> **V1**

### A6-R03 — How does a new branch get its approvers?

**B.** When Organization Admin assigns Branch Manager, suggest the options for item cancellation, shift differences and refunds. Organization Admin confirms or removes each one, and nothing is granted without that confirmation. The setup checklist in BR-557 shows a branch without an approver but does not block activation.

> **V1**
