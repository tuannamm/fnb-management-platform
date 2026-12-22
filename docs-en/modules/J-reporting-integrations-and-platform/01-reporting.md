# J.1 — Operational reporting (M46)

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [I.1](../I-workforce-and-chains/01-workforce-and-chain-operations.md)

## J1-Q01 — Operational reporting · Open

Proposals only. Stage 1 covers the daily report and refunds. Stage 2 adds delivery platforms and branch comparisons.

| Code | Question | A | B | C |
|---|---|---|---|---|
| J1-Q01.1 | Daily view? | End-of-day summary only | Business day, paid order count, sales after discounts before refunds, refunds and sales after refunds. Separate unpaid orders and uncollected amounts | Custom dashboard |
| J1-Q01.2 | Platform sales? | Café price | Amount paid on platform, separate fees and settlement | Settlement proceeds only |
| J1-Q01.3 | Refund date? | Original date if period open | Refund date with link to original order | Order details only |
| J1-Q01.4 | Compare branches? | Open each branch | Same period by branch and channel, open authorized orders only. Filter before aggregation (BR-488, BR-530) | Rankings, custom filters and scheduled reports |

**Proposed B examples** · A GrabFood order priced at 40,000 VND in the café counts as 50,000 VND in sales when the guest pays that amount. Settlement records the 12,500 VND fee and 37,500 VND received separately, without adding sales or drawer cash (BR-770, BR-725). A 100,000 VND Monday sale refunded by 30,000 VND on Tuesday leaves Monday unchanged. With no other sales, Tuesday shows −30,000 VND and both days total 70,000 VND.

**Enhance** · Proposed custom dashboards, advanced analytics and scheduled reports.
