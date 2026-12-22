# C.1 — Orders

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [A.6](../A-organization-management/06-branch-operations.md) · [Group B review](../../B-review.md)

C.1 covers M13 within the V1 sales scope (BR-564). It does not reopen who creates orders and takes payment (BR-565), payment timing (BR-567), the preparation list (BR-568), cancelling a sent item (BR-570), refunds (BR-587), late entries (BR-582) or prices kept on ordered items (BR-552).

| Topic | Question | Status |
|---|---|---|
| C1-Q01 | How does an order start, change and end? | Confirmed · BR-671–BR-677 |

## C1-Q01 — Order lifecycle · **V1 + Enhance**

This work belongs to build stage 1.

### C1-Q01.1 — How is the state of an order shown?

**B.** Track the order, its payment and each item separately, as listed below. A ready-made item counts as done when it is sent. An order closes when it is paid and every item is done or cancelled. A closed order never reopens, and later mistakes are handled by refund (BR-587). BR-690 covers items that nobody marked.

| Aspect | Values |
|---|---|
| Order | Open, closed, cancelled |
| Payment | Unpaid, paid, partly refunded, fully refunded |
| Each item | Waiting to be sent, in preparation, done, cancelled |

> **V1** · Three separate states · **Enhance** · scheduled preparation

### C1-Q01.2 — How are orders numbered?

**B.** Give each order a short number that restarts at 1 every business day at each branch, for calling guests. Also give it a permanent code that is unique in the organization, for lookup. Numbers of cancelled orders are not reused that day.

> **V1**

### C1-Q01.3 — Can guests move to another table?

**B.** Yes. Service Staff or Cashier moves an open order to a free table at the same branch. Items, states and history stay, and the preparation list shows the new table. This amends BR-569.

> **V1** · Move to a free table · **Enhance** · merging tables, splitting bills and moving items between orders

### C1-Q01.4 — How is an item changed after sending?

**B.** Decide by risk, as shown below. Approval comes from a holder of the item cancellation option (BR-570). Mark a changed item clearly on the preparation list and keep both versions in the history. An item on a paid order cannot be changed, except for a combo replacement under BR-656.

| Change | Item not done | Item done |
|---|---|---|
| Amount rises or stays the same | Staff may change it | Approval needed |
| Amount falls | Approval needed | Approval needed |
| Note only, such as less ice | Staff may change it | Not possible, order a new item |

> **V1**

### C1-Q01.5 — How are discounts and free items handled?

**B.** Reduce an order by an amount or percentage, or give an item away. Choose a reason from a fixed list, such as slow service, faulty item, regular guest or staff. A holder of the discount option under BR-516 approves it, and requesters cannot approve their own request except under BR-517. For reports, divide an order discount between its items in proportion to their amounts. The table shows the other rules. Log every discount. BR-765 covers promotions approved in advance.

| Rule | Content |
|---|---|
| Original price | Stays on the order, and reports show the reduction separately |
| Number | At most one discount per order, plus free single items |
| Limit | Never more than the order total, and a full reduction counts as a free order |
| After payment | No discount, use a refund (BR-587) |

> **V1** · Approved discounts by reason · **Enhance** · promotion codes and automatic promotions

### C1-Q01.6 — What if an order is sent twice?

**B.** Every submission carries its own identifier. When the server receives the same one again, it returns the earlier result and creates nothing new. Apply this to new orders, added items, payments, discounts and refunds. This is how sales meet BR-462. BR-691 covers an order that changes during payment.

> **V1**

### C1-Q01.7 — What if guests leave without paying?

**B.** Cancel the unpaid order with the reason "guest left" and the approval in BR-570. Items already made count as a loss and not as revenue. The daily summary shows the number and value of walkouts, with the staff who served and requested them.

> **V1**
