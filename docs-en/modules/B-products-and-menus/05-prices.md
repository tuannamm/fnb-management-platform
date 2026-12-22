# B.5 — Prices

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [B.1](01-products.md) · [B.2](02-variants-and-options.md) · [B.3](03-combos.md)

B.5 covers M10. It does not reopen brand and branch prices (BR-548), price approval (BR-553), changes that apply at once (BR-551), prices kept on ordered items (BR-552) or prices of sizes, options and combos (BR-647, BR-653). Price lists by time, channel or holiday remain Enhance. Discounts belong to M13 and M32, and tax calculation to M21.

| Topic | Question | Status |
|---|---|---|
| B5-Q01 | What does a price mean, and how are mistakes prevented? | Open |

## B5-Q01 — Price rules · Open

The options below are proposals. Nothing here is a confirmed requirement. The proposal places the bulk change in B5-Q01.4 in build stage 2 and the rest in stage 1.

| Code | Question | A | B | C |
|---|---|---|---|---|
| B5-Q01.1 | Does the displayed price include tax? | No, tax is added to the bill | Yes, it is what the guest pays, and M21 separates the tax | Each organization chooses |
| B5-Q01.2 | Which amounts are valid? | Any number | Whole dong above zero, with a warning for amounts not rounded to 500 | Only round thousands |
| B5-Q01.3 | How are unusual changes caught? | They are not | A clear warning to the proposer and approver when a price changes by more than 50% | Such changes are blocked |
| B5-Q01.4 | How are many prices changed together? | One at a time | Choose items, raise or lower them by an amount or percentage, preview and approve once | Spreadsheet import |
| B5-Q01.5 | Can dine-in and takeaway have different prices? | Not in V1, one price for both | A separate price for each service mode | A packaging fee added by staff |
| B5-Q01.6 | Does V1 support market prices? | No, change the branch price under BR-548 when needed | The cashier types the price for each order | A daily price list |

**Enhance** · Prices by service mode, time, channel or holiday, market prices, spreadsheet import and scheduled price changes.
