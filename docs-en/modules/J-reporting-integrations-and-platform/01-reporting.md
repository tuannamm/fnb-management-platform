# J.1 — Operational reporting (M46)

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [I.1](../I-workforce-and-chains/01-workforce-and-chain-operations.md) · [J.2](02-notifications-integrations-and-devices.md)

J.1 does not reopen data scope (BR-488, BR-530), on-screen viewing for Report Viewer (BR-507) or the fixed CSV files (BR-727).

| Topic | Question | Status |
|---|---|---|
| J1-Q01 | Which operational reports does V1 need? | Confirmed · BR-782–BR-788 |

## J1-Q01 — Operational reporting · **V1 + Enhance**

### J1-Q01.1 — What does the owner see each day?

**B.** Show the figures below for the business day (BR-37), during the day and in the daily summary, with sales also split by payment method. Show unpaid orders and uncollected amounts (BR-705) separately and never subtract them from sales. This replaces the single revenue figure in BR-585. Only people allowed to see revenue see these figures (BR-566).

| CN01 in one day | Amount |
|---|---:|
| Original price of 125 paid orders, with platform price differences | 5,300,000 VND |
| Discounts and free items | − 300,000 VND |
| Sales after discounts | 5,000,000 VND |
| Refunds recorded that day | − 100,000 VND |
| Sales after refunds | 4,900,000 VND |
| Shown separately · 2 unpaid orders | 180,000 VND |
| Shown separately · uncollected | 65,000 VND |

> **V1** · Fixed daily figures · **Enhance** · custom dashboards and comparison with earlier periods

### J1-Q01.2 — How do platform orders count?

**B.** Count the total the guest paid on the platform as sales. Record the platform fee and the amount received separately at settlement (BR-725), without adding to sales or drawer cash (BR-770). This work belongs to build stage 2.

> **V1**

### J1-Q01.3 — On which day does a refund count?

**B.** Count a refund on the business day on which it is recorded and link it to the original order. Sales of the original day stay unchanged. A day with few sales may show a negative figure.

> **V1**

### J1-Q01.4 — How are branches compared?

**B.** Show branches side by side in one table for the same period, by branch and sales channel. Restrict data to the user's scope before adding totals (BR-488), and require a role with brand or organization scope (BR-530). Open an original order only with the right to view it. This work belongs to build stage 2. BR-800 extends this to managers of several branches.

> **V1** · One comparison table · **Enhance** · rankings, custom filters and scheduled reports

### J1-Q01.5 — Is there a report by item?

**B.** Show quantity and sales by item, size, option and category. Use amounts after discounts and before refunds, with order discounts divided under BR-675 and combos divided under BR-654. Show platform price differences as a separate line, so the report adds up to sales after discounts (BR-782). Combos and platform orders join in build stage 2.

> **V1** · Fixed item report · **Enhance** · menu suggestions

### J1-Q01.6 — How are discounts, cancellations and refunds monitored?

**B.** Show the number and value of discounts, free items, cancelled items, refunds and walkouts, grouped by reason. Keep the groups separate and never add them into one loss total. Never rank people (BR-778). Names stay in the order history, and the daily summary keeps the names required by BR-677. Open an original order only with the right to view it.

> **V1** · Totals by reason · **Enhance** · automatic alerts for unusual figures

### J1-Q01.7 — Does V1 show profit or loss?

**B.** Show sales after refunds and approved expenses (BR-715) as two separate figures for the same period, with a clear note that the difference is not profit. Require the right to view both. V1 calculates no profit, because some items have no recipe (BR-737) and some receipts have no price yet (BR-745). Estimated cost for each item stays under BR-742. This work belongs to build stage 2.

> **V1** · Two separate figures · **Enhance** · profit and loss
