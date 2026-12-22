# Group F review · Inventory and supply

[Reading map](README.md) · [BRD](BRD.md) · [Release scope](release-scope.md) · [Groups D and E review](E-review.md)

All parts of group F are recorded. The review found three gaps, F4-R01–F4-R03. All are confirmed as option B in BR-760–BR-762. All 33 decisions include V1 work. This is a specification review. No software tests have run.

| Part | BRD | V1 only | Enhance only | Split | Removed | Total |
|---|---|---:|---:|---:|---:|---:|
| [F.1](modules/F-inventory-and-supply/01-materials.md) · Materials | BR-730–BR-735 | 2 | 0 | 4 | 0 | 6 |
| [F.2](modules/F-inventory-and-supply/02-recipes-and-stock-deduction.md) · Recipes and stock deduction | BR-736–BR-743 | 5 | 0 | 3 | 0 | 8 |
| [F.3](modules/F-inventory-and-supply/03-purchases-and-replenishment.md) · Purchases and replenishment | BR-744–BR-751 | 5 | 0 | 3 | 0 | 8 |
| [F.4](modules/F-inventory-and-supply/04-counts-and-losses.md) · Counts and losses | BR-752–BR-759 | 5 | 0 | 3 | 0 | 8 |
| F4-R01–R03 · Review decisions | BR-760–BR-762 | 2 | 0 | 1 | 0 | 3 |
| Total | BR-730–BR-762 | 19 | 0 | 14 | 0 | 33 |

M29, production and central kitchens, stays Enhance (A1-Q08, BR-89–BR-110). All V1 work of group F belongs to build stage 2.

## What changes a balance

```text
Goods receipt ──────────┐            ┌── Item sent to preparation
Transfer received ──────┤            ├── Transfer dispatched
Cancelled, not made ────┼─▶ STOCK ───┼── Loss record
Count, more than record ┘            ├── Supplier return
                                     └── Count, less than record
```

## Who does what

| Work | Performs | Approves or reviews |
|---|---|---|
| Goods receipt | Inventory Staff, Warehouse Manager | None, corrections need approval |
| Purchase price | Accountant or a person with cost visibility | None |
| Supply request | Branch Manager, Warehouse Manager | Warehouse Manager of the supplying warehouse |
| Transfer difference | Receiver counts | Stock discrepancy approver |
| Count difference | Inventory Staff, Warehouse Manager | Stock discrepancy approver |
| Loss record | Inventory Staff, Warehouse Manager, Branch Manager | Stock discrepancy approver, afterwards |
| Recipe | Product Manager | None |

## Consistency checks

| Rules compared | Result |
|---|---|
| BR-73, BR-740 | Consistent. Sales continue with a warning, while issues and transfers stay blocked. |
| BR-505, BR-741, BR-745, BR-753 | Consistent. Warehouse roles see quantities, but neither prices nor recipes, and no system figure while counting. |
| BR-677, BR-739 | Consistent. Items made for a guest who leaves are losses in both rules. |
| BR-715, BR-722, BR-747 | Consistent. A purchase creates one expense or one debt, never both for the same amount. |
| BR-726, BR-745, BR-751, BR-757 | Consistent. Missing prices and unreviewed losses are listed before a month closes, and later corrections take a current date. |
| BR-732, BR-740, BR-745 | Consistent. The last known cost is used until a price or a positive balance exists. |
| BR-739, BR-757 | Consistent. A loss from a cancelled item was already approved and is not reviewed twice. |

## Confirmed review decisions

Each case keeps the options that were considered. The exact rules are in the BRD.

### F4-R01 · How does a warehouse get its first balance? (BR-65, BR-740, BR-752)

CN01 has sold for three months without tracking stock. When tracking is turned on, every good starts at zero and becomes negative after the first cup.

- **A.** Start at zero and enter the existing goods as purchases.
- **B.** A first count sets the opening balance. A person with cost visibility enters the opening cost. It creates no purchase, no debt and no unexplained difference. Deduction starts when that count is approved.
- **C.** Import the opening balance from a file.

Confirmed: **B** (BR-760). Option A creates false purchases and false supplier debts.

### F4-R02 · Can goods move between warehouses of different legal entities? (BR-67, BR-75, BR-590)

K01 belongs to company A and CN03 to company B. Both are in the same organization. BR-75 asks for separate controls but V1 defines none.

- **A.** Treat it like any other transfer.
- **B.** V1 refuses it, also when linking a supplying warehouse and when closing a branch, and explains why. Company B records goods from company A as a purchase from a supplier. An internal sale with its own invoice is Enhance.
- **C.** Build the internal sale with an invoice in V1.

Confirmed: **B** (BR-761). Goods passing from one company to another are normally a sale that needs an invoice, and a tax adviser should confirm this.

### F4-R03 · What if a document is entered after a count? (BR-744, BR-755)

24 L of milk arrive on the 7th, but nobody records them. The count on the 8th finds 24 L too many and the difference is approved. The receipt dated the 7th is entered on the 9th, and stock rises by 24 L a second time.

- **A.** Record it normally and find the error at the next count.
- **B.** Warn and ask whether the goods were on the shelf at the count. If yes, the document keeps its debt and price, and it explains the earlier difference instead of changing stock again. If no, stock changes as usual.
- **C.** Refuse documents dated before the last count.

Confirmed: **B** (BR-762). Option C leaves the supplier debt unrecorded.

## Checks to add before launch

| Topic | Question for the accountant or tax adviser |
|---|---|
| Average cost (BR-732, BR-745) | Does the method, with prices entered later, suit the organization's books? |
| Losses and internal use (BR-756) | Which documents are needed to count them as expenses? |
| Market purchases without a bill (BR-747) | Which list or proof must be kept? |

## Carry forward to later topics

| Topic | Decision needed |
|---|---|
| M46 | Profit by item and branch using cost at the time of sale. |
| M43 | How a central office watches counts and losses of all branches. |

## Proposed acceptance cases

| Requirements | Scenario and expected outcome |
|---|---|
| BR-738, BR-739 | An order is sent, cancelled as not made and approved. The balance equals the balance before sending. |
| BR-749, BR-750 | 10 kg requested, 6 kg sent, 5 kg counted. The branch gains 5 kg and 1 kg waits for a conclusion. |
| BR-745, BR-505 | Inventory Staff calls the API for a receipt. The response holds no price. |
| BR-753 | The counter opens the stock screen during a count. The quantities of the counted goods are hidden. |
