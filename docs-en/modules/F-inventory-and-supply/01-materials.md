# F.1 — Materials

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [Groups D and E review](../../E-review.md)

F.1 covers M25. It does not reopen optional stock tracking for each branch (BR-65), one shared catalog and who maintains it (BR-523–BR-524), a locked base unit (BR-533), stock figures for on hand, available and in transit (BR-77) or ready-made items linked to stock (BR-643). Production units remain Enhance (BR-89–BR-110).

| Topic | Question | Status |
|---|---|---|
| F1-Q01 | What does the café keep in stock, and how is it measured and valued? | Confirmed · BR-730–BR-735 |

## F1-Q01 — Materials · **V1 + Enhance**

This work belongs to build stage 2.

### F1-Q01.1 — Which kinds of goods does V1 track?

**B.** Track the three kinds below. V1 does not track goods prepared in advance. Recipes use raw ingredients, and leftovers of a prepared batch are recorded as a loss.

| Kind | Examples |
|---|---|
| Ingredients | Coffee beans, fresh milk, sugar |
| Packaging and consumables | Cups, lids, straws, napkins |
| Ready-made goods | Bottled water, packaged cakes |

> **V1** · Three kinds · **Enhance** · semi-finished goods and preparation batches

### F1-Q01.2 — How are purchase units converted?

**B.** Each good has one base unit and may have conversions, such as 1 case = 12 cartons = 12 L. Staff enter the purchase unit and see the base quantity before saving. A changed conversion applies to later receipts only, and earlier documents keep the conversion they used.

> **V1**

### F1-Q01.3 — How is cost calculated?

**B.** Use the average cost of each good in each warehouse and recalculate it on every receipt, as in the example. Goods transferred between warehouses carry the cost of the sending warehouse. An issued quantity keeps the cost in force at that moment. When a warehouse has no positive balance, the next receipt sets the cost. BR-745 covers a price that is entered later. Only people with cost visibility see these figures (BR-505, BR-516). An accountant confirms that the method suits the organization's books.

| | Quantity | Cost per liter | Value |
|---|---:|---:|---:|
| In the warehouse | 6 L | 30,000 VND | 180,000 VND |
| Just received | 24 L | 32,000 VND | 768,000 VND |
| Afterwards | 30 L | 31,600 VND | 948,000 VND |

> **V1** · Average cost per warehouse · **Enhance** · cost by batch

### F1-Q01.4 — Does V1 track expiry dates?

**B.** Staff may enter an expiry date on receipt. List goods close to expiry, by default 3 days ahead and adjustable for each good, so that staff check the shelf and mark the reminder as handled. BR-756 records goods that are thrown away. The system does not know which carton was used, so this is a reminder and not a balance by date.

> **V1** · Expiry reminders · **Enhance** · batch tracking and recalls

### F1-Q01.5 — How does a warehouse know it is running low?

**B.** Warehouse Manager may set a minimum for each good in a warehouse. List goods whose available quantity is below it, and show the same list when a branch prepares a supply request for its own warehouse (BR-529 still hides the supplier's quantities).

> **V1** · Minimum and list · **Enhance** · maximum stock and automatic orders

### F1-Q01.6 — What if a delivered ingredient is not in the catalog?

**B.** Warehouse Manager may create a provisional entry with a name, kind and base unit and receive the goods at once. The system shows similar names first. Product Manager with organization scope confirms the entry or merges it into an existing one with the same base unit, and stock and history move with it. Recipes cannot use a provisional entry. This amends BR-524.

> **V1**
