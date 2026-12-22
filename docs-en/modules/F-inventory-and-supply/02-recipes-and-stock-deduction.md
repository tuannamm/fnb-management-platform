# F.2 — Recipes and stock deduction

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [F.1](01-materials.md) · [B.2](../B-products-and-menus/02-variants-and-options.md)

F.2 covers M26 and the sales side of M27. It does not reopen one warehouse per dish (BR-71–BR-72), ready-made items linked to stock (BR-643), combo parts (BR-656), who sees costs (BR-505, BR-516) or optional tracking for each branch (BR-65). F2-Q01.5 amends BR-73 for sales.

| Topic | Question | Status |
|---|---|---|
| F2-Q01 | How does selling an item change stock? | Confirmed · BR-736–BR-743 |

## F2-Q01 — Recipes and stock deduction · **V1 + Enhance**

This work belongs to build stage 2.

### F2-Q01.1 — What has a recipe?

**B.** Each size of an item, or the item itself when it has no sizes, may have a recipe. An option that uses goods may have its own quantities, which are added to the recipe. An option such as less ice needs none. A combo deducts through its components (BR-656). A ready-made item uses its link (BR-643) and needs no recipe.

> **V1** · Sizes and options · **Enhance** · recipes in several levels, waste rates and substitute goods

### F2-Q01.2 — Must every item have a recipe?

**B.** No. An item without a recipe can be sold and deducts nothing. List such items for Product Manager, and show their number next to stock figures so that nobody takes the figures as complete. A branch that does not track inventory (BR-65) deducts nothing even when recipes exist.

> **V1**

### F2-Q01.3 — When is stock deducted?

**B.** Deduct a prepared item when it is sent to preparation. With payment before, that is when payment is confirmed (BR-567). Deduct a ready-made item when staff send the order, or when payment is confirmed if it was not sent before. Each item is deducted once from the branch's stock source (BR-61, BR-71). The done mark deducts nothing.

> **V1**

### F2-Q01.4 — What happens to stock when a sent item is cancelled?

**B.** The person who requests the cancellation states whether the item was made, and the approver sees that answer (BR-570). For a ready-made item, the question is whether it can still be sold. An item marked done always counts as made. Stock changes only when the cancellation is approved. The table shows each situation.

| Situation | Stock |
|---|---|
| Cancelled, not made | The goods return |
| Cancelled, already made | Recorded as a loss |
| Changed from M to L, not made | M returns and L is deducted |
| Item given away | Stays deducted, recorded as given away |
| Guest leaves without paying, item already made | Recorded as a loss |
| Money refunded | No change by itself |
| Item made again | Deducted once more |

> **V1**

### F2-Q01.5 — What if records show too little stock during a sale?

**B.** Continue the sale and warn the staff member with the name of the good, without its quantity. The balance may become negative. List negative goods for Branch Manager and Warehouse Manager until a missing receipt or a count corrects them. While the balance is not positive, use the last known cost. Issues and transfers stay blocked when stock is insufficient. When goods have really run out, Branch Manager pauses the item (BR-502). This amends BR-73.

> **V1**

### F2-Q01.6 — What if a recipe changes?

**B.** A changed recipe applies to items sent after it is saved. Earlier sales keep the quantities they used. The history shows who changed it, when, and the values before and after. Product Manager maintains recipes within scope. Only Product Manager in scope and people with cost visibility see the quantities. Warehouse roles see sales deductions as one daily total for each good, so that the history does not reveal a recipe.

> **V1** · One recipe for the whole brand · **Enhance** · recipes by branch

### F2-Q01.7 — Does V1 show the cost of an item?

**B.** Show the estimated cost and its share of the selling price, only to people with cost visibility (BR-516). Use the average costs at the chosen branch's stock source (BR-732), as in the example. State clearly that wages, rent and electricity are not included. When a good has no cost yet, mark the result as incomplete instead of counting it as zero.

| Milk coffee M, takeaway | Quantity | Cost |
|---|---:|---:|
| Coffee beans | 25 g | 5,000 VND |
| Condensed milk | 30 ml | 1,800 VND |
| Ice | 150 g | 300 VND |
| Cup, lid, straw | 1 set | 1,200 VND |
| Estimated cost | | 8,300 VND |
| Share of the 30,000 VND price | | about 28% |

> **V1** · Estimated cost · **Enhance** · full cost with shared expenses, and warnings when an item becomes unprofitable

### F2-Q01.8 — How are takeaway cups handled?

**B.** Each recipe line applies to dine-in, takeaway or both, with both as the default. The order's service mode when the item is sent decides which lines are deducted.

> **V1**
