# B.2 — Variants and options

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [B.1](01-products.md)

B.2 covers M07. It does not reopen price approval and own prices by branch (BR-548, BR-553), prices kept on items already ordered (BR-552) or cancellation after sending (BR-570). Ingredients used by each size and topping belong to M26.

| Topic | Question | Status |
|---|---|---|
| B2-Q01 | How do sizes, toppings and other choices work? | Confirmed · BR-644–BR-650 |

## B2-Q01 — Sizes and options · **V1 + Enhance**

This work belongs to build stage 1.

### B2-Q01.1 — How are sizes and options separated?

**B.** A size belongs to one item and has its own price. An item without sizes has one price. An option changes how the item is made. Reports count sizes and options separately under the item.

> **V1**

### B2-Q01.2 — Are option groups reused?

**B.** Option groups belong to a brand and can be attached to many items. An item may leave out specific options of a group. Options and their amounts are never shared between brands (BR-523).

> **V1** · Shared groups per brand · **Enhance** · photos for options

### B2-Q01.3 — How are choices limited?

**B.** Each group has a minimum, a maximum and optional defaults. Staff cannot send an item until every required group is complete, and the server checks the same limits. The same option may be chosen more than once only when the group allows it.

> **V1** · Limits per group · **Enhance** · choices that depend on other choices

### B2-Q01.4 — How are sizes and options priced?

**B.** Each size has its own price. An option may add a fixed amount of zero or more, the same for every item and size that uses it. Size prices and surcharges need the approval in BR-553 and may have an own value at a branch (BR-548). The table shows one cup.

| Choice | Amount |
|---|---:|
| Size L | 40,000 VND |
| 50% sugar, less ice | 0 VND |
| Pearls | 5,000 VND |
| Cheese foam | 10,000 VND |
| Total | 55,000 VND |

> **V1** · Fixed surcharge · **Enhance** · surcharges by size and free toppings

### B2-Q01.5 — What if one option runs out at a branch?

**B.** Branch Manager may pause and resume one option or one size at the branch, as with an item in BR-502. When a required group no longer has enough choices, the item cannot be ordered there until one returns. A paused default is not selected automatically, and staff must choose another.

> **V1**

### B2-Q01.6 — How are special requests recorded?

**B.** Allow a short note on each item, shown on the preparation list. A note never changes the price. A separate allergy mark stands out on the list and on the item. Options also declare allergens under BR-642, and staff see the result for the item together with its chosen options. Notes follow the same retention as order contacts in BR-603.

> **V1**

### B2-Q01.7 — What if a group changes after sales?

**B.** Earlier orders keep the recorded option names and amounts (BR-552). Before saving, show how many items use the group. An option or size that has been sold can only be discontinued and never deleted.

> **V1**
