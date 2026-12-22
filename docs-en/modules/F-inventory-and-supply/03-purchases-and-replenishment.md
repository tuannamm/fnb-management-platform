# F.3 — Purchases and replenishment

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [F.1](01-materials.md) · [F.2](02-recipes-and-stock-deduction.md) · [E.4](../E-payments-and-finance/04-payables-and-reconciliation.md)

F.3 covers M28 and the supply side of M27. It does not reopen manual supply requests (BR-82), one shared transfer document (BR-525), hidden quantities of the supplying warehouse (BR-529), protected purchase prices (BR-505, BR-524), supplier debts (BR-721–BR-722), provisional goods (BR-735) or the transfer directions in V1 (BR-75). Supply rules by ingredient, schedules and automatic orders remain Enhance (BR-81–BR-83).

| Topic | Question | Status |
|---|---|---|
| F3-Q01 | How do goods arrive from suppliers and from the central warehouse? | Open |

## F3-Q01 — Purchases and replenishment · Open

The options below are proposals. Nothing here is a confirmed requirement. The proposal places this work in build stage 2.

| Code | Question | A | B | C |
|---|---|---|---|---|
| F3-Q01.1 | How is a purchase recorded? | As an expense only, without goods | A goods receipt on delivery, without a prior order | A purchase order with approval before every delivery |
| F3-Q01.2 | Who enters purchase prices? | Warehouse staff enter everything | Warehouse staff enter quantities, and a person allowed to see prices adds them later | Stock rises only after prices are entered |
| F3-Q01.3 | What if the bill differs from the goods? | Follow the bill | Stock and debt follow the goods accepted, and the difference is listed until settled | Refuse the whole delivery |
| F3-Q01.4 | How are cash purchases at the market recorded? | A receipt and an expense entered separately | One receipt that also creates a linked expense awaiting approval | Expense only |
| F3-Q01.5 | Does a supply request need approval at the branch? | Yes, before it reaches the central warehouse | No, the supplying warehouse decides how much to send | Approval steps set by each organization |
| F3-Q01.6 | What if the central warehouse has too little? | Refuse the whole request | Send what is available, show the shortage and close the request | Keep the rest open and send it later or from another warehouse |
| F3-Q01.7 | What if a branch receives less than was sent? | The branch accepts the sent quantity | Add only what was counted, and an approver settles the rest | Reject the whole delivery |
| F3-Q01.8 | How are supplier returns and wrong receipts handled? | Edit the old receipt | A linked document with a reason and approval, while the old receipt stays | Not supported in V1 |

**Enhance** · Purchase orders with approval, price lists and comparisons, supplier ratings, delivery schedules, several deliveries for one request and returns from a branch to the central warehouse.
