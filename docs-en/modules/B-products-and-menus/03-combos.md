# B.3 — Combos and set menus

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [B.1](01-products.md) · [B.2](02-variants-and-options.md)

B.3 covers M08. It does not reopen price approval and own prices by branch (BR-548, BR-553), items sold by branch (BR-549), prices kept on ordered items (BR-552) or approval of cancellations and refunds (BR-570, BR-587).

| Topic | Question | Status |
|---|---|---|
| B3-Q01 | How are combos built, priced, prepared and refunded? | Confirmed · BR-651–BR-656 |

## B3-Q01 — Combos · **V1 + Enhance**

This work belongs to build stage 2.

### B3-Q01.1 — Which combos does V1 support?

**B.** Support fixed combos and combos with a choice in each slot. A combo belongs to one brand, has a category, states and branches like an item (BR-640, BR-641, BR-549), and needs at least two slots.

> **V1** · Fixed and slot combos · **Enhance** · combos by group or time, buffets and suggestions from an order

### B3-Q01.2 — How is a slot defined?

**B.** Each slot lists the allowed items with their size, an optional default and an optional extra amount. The guest chooses exactly one item for each slot. Options of the chosen item still follow their own groups and limits (BR-646). A combo cannot contain another combo.

> **V1** · One item per slot · **Enhance** · combos inside combos

### B3-Q01.3 — How is a combo priced?

**B.** A combo has one price, plus the extra amounts of chosen items and the surcharges of chosen options. The combo price and extra amounts need approval and may have an own value at a branch, like other prices (BR-548, BR-553). Changing the single price of a component does not change the combo price. BR-670 finds outdated combos.

| Choice | Amount |
|---|---:|
| Breakfast combo | 45,000 VND |
| Change to milk tea M | + 5,000 VND |
| Add pearls | + 5,000 VND |
| Total | 55,000 VND |

> **V1**

### B3-Q01.4 — How is revenue divided between items?

**B.** Divide the combo price in proportion to the single prices in force at that branch when ordered. Round each share to the nearest dong and add any remaining difference to the component with the highest single price, so the shares always equal the combo price. Extra amounts and surcharges go to their own component and are not divided. Store the result on the order and never recalculate it.

| Component | Single price | Allocated revenue |
|---|---:|---:|
| Milk coffee M | 30,000 VND | 24,545 VND |
| Egg sandwich | 25,000 VND | 20,455 VND |
| Total | 55,000 VND | 45,000 VND |

> **V1**

### B3-Q01.5 — What if a component runs out?

**B.** Offer only items that can be ordered at that branch under BR-641. When a slot has no such item left, the combo cannot be ordered there until one returns. If only the default is unavailable, staff choose another allowed item.

> **V1**

### B3-Q01.6 — How are combos prepared and cancelled?

**B.** Each component is a separate line that names its combo. Prepared items go to the preparation list and ready-made items do not (BR-637). A replacement keeps the combo price and only changes the extra amount. Handle changes as shown below, and use BR-587 when the order is already paid.

| Situation | Handling |
|---|---|
| Whole combo cancelled before sending | Staff may remove it |
| Whole combo cancelled after sending | Approval under BR-570 |
| A component runs out after sending | Replace it with another allowed item in the slot |
| No replacement is possible | Remove that component with approval, and reduce or refund its allocated amount |

> **V1**
