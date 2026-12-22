# C.2 — Tables and floor service

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [C.1](01-orders.md) · [A.6](../A-organization-management/06-branch-operations.md)

C.2 covers M12 and M15. It does not reopen one open order per table (BR-569), moving to a free table (BR-673), open orders shared by all staff at a branch (BR-566) or the preparation list (BR-568). Floor plans, merging tables and splitting bills remain Enhance.

| Topic | Question | Status |
|---|---|---|
| C2-Q01 | How do staff look after tables from seating to payment? | Confirmed · BR-678–BR-684 |

## C2-Q01 — Tables and floor service · **V1 + Enhance**

This work belongs to build stage 1.

### C2-Q01.1 — What does a table record contain?

**B.** A table has a name that is unique in the branch, an optional area, an optional number of seats and a display order. The number of seats is information only and never blocks an order. Branch Manager maintains the list (BR-569).

> **V1** · Table list with areas · **Enhance** · drawn floor plan

### C2-Q01.2 — How do staff see who has waited too long?

**B.** For each table in use, show the time since its order opened, the number of items not done, the longest waiting time of those items and the unpaid amount. Staff may sort the list by waiting time. All figures come from orders, so nobody enters anything extra. Service Staff see the amount of an open order but no branch total (BR-566).

> **V1** · Waiting times on the table list · **Enhance** · alarms and time targets

### C2-Q01.3 — Do staff confirm that an item reached the guest?

**A.** Not in V1. The done mark on the preparation list (BR-568) is the last step for an item. Reports show time until done and never call it time until served.

> **V1** · Done mark only · **Enhance** · served mark

### C2-Q01.4 — Are tables assigned to staff?

**A.** Not in V1. Everyone with a sales role at the branch serves every table (BR-566), and each action records who did it.

> **V1** · Shared tables · **Enhance** · areas for each person, handover and guest calls to staff

### C2-Q01.5 — What if two groups share a table or one group uses two?

**B.** Branch Manager may add side tables such as 4A and 4B, and each has its own order. A group using several tables has one order at one table with a note on the order naming the others. Those other tables still show as free in V1, so the table list shows the order note next to the table in use.

> **V1**

### C2-Q01.6 — How is a table renamed or removed?

**B.** Branch Manager may rename a table at any time, and earlier orders keep the recorded name. A table can stop being used only when it has no open order. Delete only a table that was never used.

> **V1**

### C2-Q01.7 — How do guests see the bill before paying?

**B.** Show a provisional bill for one order with its items, options, discounts and total, clearly marked "Provisional, not paid". The screen shows nothing from other orders. A provisional bill is neither proof of payment nor a tax invoice.

> **V1**
