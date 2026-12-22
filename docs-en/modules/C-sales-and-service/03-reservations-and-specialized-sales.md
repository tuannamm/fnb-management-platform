# C.3 — Reservations and specialized sales

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [C.1](01-orders.md) · [C.2](02-tables-and-floor-service.md)

C.3 covers M14 and M16. It decides which of these functions V1 needs. It does not reopen the V1 sales scope (BR-564), items sold by weight or time (BR-637, already Enhance), scheduled preparation (BR-671, already Enhance) or short order numbers (BR-672).

| Topic | Question | Status |
|---|---|---|
| C3-Q01 | Which reservations and specialized sales does V1 include? | Confirmed · BR-685–BR-689 |

## C3-Q01 — Reservations and specialized sales · **Enhance**

None of these functions belongs to V1. Plan one only when a real customer needs it and the workaround costs money or guests.

### C3-Q01.1 — Does V1 include reservations and waitlists?

**A.** No. The café keeps its own reservation book. Reservations by staff, waitlists and online booking are Enhance.

> **Enhance**

### C3-Q01.2 — Does V1 include advance orders for pickup?

**A.** No. Staff enter the order when it should be made. Orders held until a pickup time and online advance orders are Enhance.

> **Enhance**

### C3-Q01.3 — Does V1 include a pickup display?

**A.** No. Staff call the short order number in BR-672. A public page or dedicated screen with order numbers is Enhance.

> **Enhance**

### C3-Q01.4 — Does V1 include buffet and room fees by the hour?

**A.** No. A café may sell a buffet ticket as an ordinary item. Items taken by the guest are then not recorded, so stock is not deducted for them. Prices by guest or time are Enhance.

> **Enhance**

### C3-Q01.5 — Does V1 include bar tabs with a deposit and stored bottles?

**A.** No. An open dine-in order already lets a guest pay when leaving (BR-567). Deposits, card holds and stored bottles are Enhance.

> **Enhance**

## Group C review decisions · **V1**

These decisions close the cases found in the [group C review](../../C-review.md). They belong to build stage 1.

### C3-R01 — What if staff forget to mark items done?

**B.** When a dine-in order is paid, ask the cashier whether everything was served. A yes marks the remaining items done and closes the order. Record these marks as confirmed at payment and leave them out of preparation-time reports. A no keeps the order open. A takeaway order always waits for the real done mark.

> **V1**

### C3-R02 — What if an order changes while it is being paid?

**B.** A payment confirms one exact version and amount of the order. If the order has changed since the amount was shown, refuse the confirmation and show the new total with the changed items. The cashier then collects the correct amount and confirms again.

> **V1**

### C3-R03 — How do guests order more at a prepaid table?

**B.** Allow a new order at a table when every open order there is already paid. The table becomes free when all of its orders are closed. Moving to another table under BR-673 moves all of them together. This amends BR-569.

> **V1**
