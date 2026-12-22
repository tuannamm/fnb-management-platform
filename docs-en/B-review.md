# Group B review · Products, menus and prices

[Reading map](README.md) · [BRD](BRD.md) · [Release scope](release-scope.md) · [Group A summary](A-summary.md)

All five parts are recorded. The review found two gaps, B5-R01 and B5-R02. Both are confirmed as option B in BR-669–BR-670. All 34 decisions include V1 work. This is a specification review. No software tests have run.

| Part | BRD | V1 only | Enhance only | Split | Removed | Total |
|---|---|---:|---:|---:|---:|---:|
| [B.1](modules/B-products-and-menus/01-products.md) · Items and categories | BR-637–BR-643 | 4 | 0 | 3 | 0 | 7 |
| [B.2](modules/B-products-and-menus/02-variants-and-options.md) · Sizes and options | BR-644–BR-650 | 4 | 0 | 3 | 0 | 7 |
| [B.3](modules/B-products-and-menus/03-combos.md) · Combos | BR-651–BR-656 | 4 | 0 | 2 | 0 | 6 |
| [B.4](modules/B-products-and-menus/04-menus.md) · Showing the menu | BR-657–BR-662 | 4 | 0 | 2 | 0 | 6 |
| [B.5](modules/B-products-and-menus/05-prices.md) · Price rules | BR-663–BR-668 | 3 | 0 | 3 | 0 | 6 |
| B5-R01–R02 · Review decisions | BR-669–BR-670 | 2 | 0 | 0 | 0 | 2 |
| Total | BR-637–BR-670 | 21 | 0 | 13 | 0 | 34 |

## Build stages

| Stage | Group B work |
|---|---|
| 1 | Items, categories, sizes, options, allergens, ordering screen, prices and warnings |
| 2 | Stock link for ready-made items (BR-643), combos (BR-651–BR-656), guest menu page (BR-662), bulk price changes (BR-666), outdated combo warnings (BR-670) |
| 3 | None |

## Consistency checks

| Rules compared | Result |
|---|---|
| BR-502, BR-549, BR-641, BR-648, BR-655, BR-660 | Consistent. Items, sizes, options and combos follow one rule for what can be ordered, and the server checks it again. |
| BR-547, BR-661 | Consistent. A new branch sells the shared menu from the start. |
| BR-548, BR-553, BR-647, BR-653, BR-665 | Consistent. Every price needs approval, and an unusual change needs a separate confirmation. |
| BR-552, BR-650, BR-654 | Consistent. An order keeps names, prices and the divided combo revenue. |
| BR-587, BR-656 | Consistent. A missing combo part is refunded at its recorded share. |
| BR-510, BR-642, BR-662 | Consistent. The guest page holds public data only and shows "not declared" for unknown allergens. |

## Confirmed review decisions

Each case keeps the options that were considered. The exact rules are in the BRD.

### B5-R01 · How is a wrong first price caught? (BR-638, BR-665)

BR-665 compares a new price with the current one. A new item has no current price, so 3,500 instead of 35,000 VND passes without a warning.

- **A.** Rely on the approver.
- **B.** For a first price, show the lowest and highest prices in the same category. Warn when the new price is below half the lowest or above twice the highest, with the same separate confirmation.
- **C.** Require a second approver for every first price.

Confirmed: **B** (BR-669). When the category has no other price, show that there is nothing to compare.

### B5-R02 · How are outdated combo prices found? (BR-653, BR-666)

Raising milk coffee does not change the breakfast combo. Lowering single prices could even make the combo cost more than buying its parts.

- **A.** Product Manager remembers to check.
- **B.** When a component price changes, list the affected combos and notify Product Manager. Warn when a combo costs the same as or more than its cheapest allowed parts bought singly.
- **C.** Change combo prices automatically.

Confirmed: **B** (BR-670). This belongs to build stage 2 together with combos.

## Carry forward to later topics

| Topic | Decision needed |
|---|---|
| M13 | Discounts, free items and changes after sending. |
| M21 | Tax rates, taxable items and invoice wording. |
| M26 | Ingredients for each size, option and combo part. |
| M46 | Reports by item, size, option and category. |

## Proposed acceptance cases

| Requirements | Scenario and expected outcome |
|---|---|
| BR-641, BR-660 | An item is paused while Nam is writing an order. Sending is refused and names the item. |
| BR-646 | An order sent through the API contains two sizes for one cup. The server refuses it. |
| BR-654 | Combo shares are added for 1,000 random orders. Each sum equals its combo price. |
| BR-661 | A new branch is created. It offers every item except those that Product Manager later excludes. |
