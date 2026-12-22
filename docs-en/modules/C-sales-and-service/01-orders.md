# C.1 — Orders

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [A.6](../A-organization-management/06-branch-operations.md) · [Group B review](../../B-review.md)

C.1 covers M13 within the V1 sales scope (BR-564). It does not reopen who creates orders and takes payment (BR-565), payment timing (BR-567), the preparation list (BR-568), cancelling a sent item (BR-570), refunds (BR-587), late entries (BR-582) or prices kept on ordered items (BR-552).

| Topic | Question | Status |
|---|---|---|
| C1-Q01 | How does an order start, change and end? | Open |

## C1-Q01 — Order lifecycle · Open

The options below are proposals. Nothing here is a confirmed requirement. All V1 work in this topic belongs to build stage 1.

| Code | Question | A | B | C |
|---|---|---|---|---|
| C1-Q01.1 | How is the state of an order shown? | One state for everything | Open, closed or cancelled, with payment and preparation tracked separately | States chosen by each café |
| C1-Q01.2 | How are orders numbered? | One long code | A short number that restarts each business day, plus a permanent code | No number |
| C1-Q01.3 | Can guests move to another table? | Not in V1 | Yes, the open order moves to a free table | Tables can also be merged and bills split |
| C1-Q01.4 | How is an item changed after sending? | Edited freely | Allowed before it is done when the amount does not fall, otherwise with approval | Never |
| C1-Q01.5 | How are discounts and free items handled? | Not in V1 | An amount, percentage or free item with a fixed reason and approval | The cashier decides alone |
| C1-Q01.6 | What if an order is sent twice? | Two orders are created | The same submission creates only one order | Staff check by hand |
| C1-Q01.7 | What if guests leave without paying? | The order stays open | It is cancelled with approval and counted as a walkout | It is deleted |

**Enhance** · Merging tables, splitting bills, moving items between orders, scheduled preparation, promotion codes and automatic promotions.
