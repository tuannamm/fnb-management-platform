# F.2 — Recipes and stock deduction

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [F.1](01-materials.md) · [B.2](../B-products-and-menus/02-variants-and-options.md)

F.2 covers M26 and the sales side of M27. It does not reopen one warehouse per dish (BR-71–BR-72), ready-made items linked to stock (BR-643), combo parts (BR-656), who sees costs (BR-505, BR-516) or optional tracking for each branch (BR-65). BR-73 currently blocks insufficient stock in V1, and F2-Q01.5 proposes an exception for sales.

| Topic | Question | Status |
|---|---|---|
| F2-Q01 | How does selling an item change stock? | Open |

## F2-Q01 — Recipes and stock deduction · Open

The options below are proposals. Nothing here is a confirmed requirement. The proposal places this work in build stage 2.

| Code | Question | A | B | C |
|---|---|---|---|---|
| F2-Q01.1 | What has a recipe? | Each item only | Each size, and each option that uses goods | Several levels with goods made in advance |
| F2-Q01.2 | Must every item have a recipe? | Yes, before it is sold | No, but items without one are listed and deduct nothing | Recipes are not used in V1 |
| F2-Q01.3 | When is stock deducted? | When the order is paid | When the item is sent to preparation | Once at the end of the day |
| F2-Q01.4 | What happens to stock when a sent item is cancelled? | It always returns | Staff state whether it was made: not made returns, made counts as a loss | It never returns |
| F2-Q01.5 | What if records show too little stock during a sale? | The sale is blocked | The sale continues with a warning, and negative stock is listed for checking | Nothing is shown |
| F2-Q01.6 | What if a recipe changes? | Earlier sales are recalculated | It applies to later sales, and earlier ones keep their recipe | Recipes cannot change |
| F2-Q01.7 | Does V1 show the cost of an item? | No | Estimated cost and share of the price, for people with cost visibility | Exact cost with wages and rent |
| F2-Q01.8 | How are takeaway cups handled? | Always deducted | A recipe line may apply to dine-in, takeaway or both | Counted at month end only |

**Enhance** · Recipes in several levels, waste rates, substitute ingredients, recipes by branch and warnings when an item becomes unprofitable.
