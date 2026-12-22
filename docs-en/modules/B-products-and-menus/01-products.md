# B.1 — Products

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [Group A summary](../../A-summary.md)

B.1 covers M06. It does not reopen products kept separate by brand and one shared ingredient catalog (BR-523), who manages items (BR-477, BR-503), items chosen by branch (BR-549), local pauses (BR-502) or prices that need approval (BR-548, BR-553). Sizes and toppings belong to B.2, and recipes to M26.

| Topic | Question | Status |
|---|---|---|
| B1-Q01 | What is an item, what must it contain and how is it organized? | Confirmed · BR-637–BR-643 |

## B1-Q01 — Items and categories · **V1 + Enhance**

This work belongs to build stage 1, except the stock link in BR-643, which belongs to stage 2.

### B1-Q01.1 — Which kinds of item does V1 support?

**B.** Support prepared items and ready-made items. A prepared item goes to the preparation list in BR-568. A ready-made item is handed over directly and never enters that list. The kind cannot change after the first sale.

> **V1** · Prepared and ready-made items · **Enhance** · sale by weight or time

### B1-Q01.2 — What must an item contain?

**B.** Require a name, kind, category and sales unit to save an item. Require an approved price before it can be sold (BR-548, BR-553). A photo and description are optional. Warn about a duplicate name in the same brand and still allow saving.

> **V1** · Core details, photo and description · **Enhance** · languages, video, file import and copying between brands

### B1-Q01.3 — How are items coded?

**B.** The system gives each item a code that is unique in the organization, never changes and is never reused. A separate optional field holds the café's own earlier code, which must be unique within the brand when used.

> **V1** · Automatic code · **Enhance** · barcode scanning

### B1-Q01.4 — How are categories organized?

**B.** Each brand has its own categories with at most two levels. An item belongs to exactly one category, so category totals never count a sale twice. A category that still contains items cannot be deleted. Moving an item to another category affects later sales only, and earlier sales keep the recorded category.

> **V1**

### B1-Q01.5 — Which states can an item have?

**B.** Keep the item's own state apart from its state at each branch, as shown below. Staff can order it only when it is on sale, sold at that branch, not paused and has an approved price. A discontinued item stays on earlier orders and reports and can return to sale.

| Level | State | Changed by |
|---|---|---|
| Item | Draft, on sale, discontinued | Product Manager |
| Branch | Sold here or not sold here | Product Manager (BR-549) |
| Branch | Paused or resumed | Branch Manager (BR-502) |

> **V1**

### B1-Q01.6 — How are allergens handled?

**B.** Product Manager may choose allergens from a common list. Record one of three results: contains the listed allergens, checked and contains none of them, or not declared. An empty entry always shows "not declared" and never "none". Show this to staff when they take an order. The platform does not verify what the organization declares.

> **V1**

### B1-Q01.7 — How does a ready-made item relate to stock?

**B.** Link a ready-made item to one entry in the shared catalog (BR-523) with the same unit. Selling one deducts one from the branch's stock source when the branch tracks inventory (BR-65). An item without a link can still be sold and shows as not tracked. Group F decides when stock is deducted. This work belongs to build stage 2.

> **V1**
