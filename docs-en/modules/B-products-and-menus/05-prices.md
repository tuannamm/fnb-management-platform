# B.5 — Prices

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [B.1](01-products.md) · [B.2](02-variants-and-options.md) · [B.3](03-combos.md)

B.5 covers M10. It does not reopen brand and branch prices (BR-548), price approval (BR-553), changes that apply at once (BR-551), prices kept on ordered items (BR-552) or prices of sizes, options and combos (BR-647, BR-653). Price lists by time, channel or holiday remain Enhance. Discounts belong to M13 and M32, and tax calculation to M21.

| Topic | Question | Status |
|---|---|---|
| B5-Q01 | What does a price mean, and how are mistakes prevented? | Confirmed · BR-663–BR-668 |

## B5-Q01 — Price rules · **V1 + Enhance**

This work belongs to build stage 1, except the bulk change in BR-666, which belongs to stage 2.

### B5-Q01.1 — Does the displayed price include tax?

**B.** Yes. The price on the menu is the amount the guest pays. BR-707–BR-712 separate the tax for invoices and reports. Verify rates, taxable items and invoice wording against current rules before launch.

> **V1**

### B5-Q01.2 — Which amounts are valid?

**B.** Prices of items, sizes and combos are whole dong above zero. Option surcharges and extra amounts in combos may be zero. Warn when an amount is not a multiple of 500 VND and still allow saving. Never use a zero price to give an item away. BR-675 defines free items.

> **V1**

### B5-Q01.3 — How are unusual changes caught?

**B.** When a new price differs from the current one by more than 50%, warn both the proposer and the approver with the old price, new price and percentage. The approver must confirm that warning separately. The rule covers items, sizes, surcharges, combos and own prices at a branch. BR-669 covers first prices.

> **V1**

### B5-Q01.4 — How are many prices changed together?

**B.** Product Manager chooses the items, raises or lowers them by an amount or percentage and picks the rounding. The preview shows every result as in the table and lists own branch prices and combos that will not change. Send it for one approval, where the approver may remove single items. This work belongs to build stage 2.

| Item | Old price | Raised 10% | Rounded to 1,000 VND |
|---|---:|---:|---:|
| Milk coffee | 30,000 | 33,000 | 33,000 |
| Bạc xỉu | 32,000 | 35,200 | 35,000 |
| Peach tea | 38,000 | 41,800 | 42,000 |

> **V1** · Bulk change with preview · **Enhance** · spreadsheet import and scheduled changes

### B5-Q01.5 — Can dine-in and takeaway have different prices?

**A.** V1 uses one price for both service modes. A café that charges for packaging may create an option with a surcharge under BR-647.

> **V1** · One price · **Enhance** · prices by service mode

### B5-Q01.6 — Does V1 support market prices?

**A.** No. When a cost changes, the branch uses its own price under BR-548 and waits for approval. Nobody types a price while taking an order. BR-770 allows the total of a platform order.

> **V1** · Approved prices only · **Enhance** · market prices with sale by weight

## Group B review decisions · **V1**

These decisions close the cases found in the [group B review](../../B-review.md).

### B5-R01 — How is a wrong first price caught?

**B.** For a first price, show the lowest and highest prices in the same category. When the new price is below half the lowest or above twice the highest, warn the proposer and the approver, who must confirm the warning separately as in BR-665. When the category has no other price, state that there is nothing to compare.

> **V1**

### B5-R02 — How are outdated combo prices found?

**B.** When the price of a component changes, list the affected combos and notify Product Manager. Warn when a combo costs the same as or more than its cheapest allowed components bought singly at that branch. Never change a combo price automatically. This work belongs to build stage 2.

> **V1**
