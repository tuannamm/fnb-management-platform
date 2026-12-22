# B.2 — Variants and options

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [B.1](01-products.md)

B.2 covers M07. It does not reopen price approval and own prices by branch (BR-548, BR-553), prices kept on items already ordered (BR-552) or cancellation after sending (BR-570). Ingredients used by each size and topping belong to M26.

| Topic | Question | Status |
|---|---|---|
| B2-Q01 | How do sizes, toppings and other choices work? | Open |

## B2-Q01 — Sizes and options · Open

The options below are proposals. Nothing here is a confirmed requirement. All V1 work in this topic belongs to build stage 1.

| Code | Question | A | B | C |
|---|---|---|---|---|
| B2-Q01.1 | How are sizes and options separated? | Each combination is its own item | Sizes sit inside an item with their own price, and options change how it is made | Everything is an option |
| B2-Q01.2 | Are option groups reused? | Entered again for each item | Shared groups per brand, attached to many items | Shared by the whole organization |
| B2-Q01.3 | How are choices limited? | No limit | A minimum, maximum and default for each group | Rules that depend on other choices |
| B2-Q01.4 | How are sizes and options priced? | Options are always free | Each size has its own price, and each option may add a fixed amount | A percentage of the item price |
| B2-Q01.5 | What if one option runs out at a branch? | The whole item stops | Only that option is paused at that branch | Staff remember it |
| B2-Q01.6 | How are special requests recorded? | Not supported | A short note per item, with a separate allergy mark | A note that can change the price |
| B2-Q01.7 | What if a group changes after sales? | Earlier orders change too | Earlier orders keep recorded names and amounts, and the number of affected items is shown before saving | Groups can never change |

**Enhance** · Choices that depend on other choices, surcharges by size, a number of free toppings, and photos for options.
