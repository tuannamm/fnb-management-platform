# Group C review · Sales and service

[Reading map](README.md) · [BRD](BRD.md) · [Release scope](release-scope.md) · [Group B review](B-review.md)

All three parts are recorded. The review found three gaps, C3-R01–C3-R03. All are confirmed as option B in BR-690–BR-692. Of 22 decisions, 17 include V1 work and all of that belongs to build stage 1. This is a specification review. No software tests have run.

| Part | BRD | V1 only | Enhance only | Split | Removed | Total |
|---|---|---:|---:|---:|---:|---:|
| [C.1](modules/C-sales-and-service/01-orders.md) · Order lifecycle | BR-671–BR-677 | 4 | 0 | 3 | 0 | 7 |
| [C.2](modules/C-sales-and-service/02-tables-and-floor-service.md) · Tables and floor service | BR-678–BR-684 | 3 | 0 | 4 | 0 | 7 |
| [C.3](modules/C-sales-and-service/03-reservations-and-specialized-sales.md) · Reservations and specialized sales | BR-685–BR-689 | 0 | 5 | 0 | 0 | 5 |
| C3-R01–R03 · Review decisions | BR-690–BR-692 | 3 | 0 | 0 | 0 | 3 |
| Total | BR-671–BR-692 | 10 | 5 | 7 | 0 | 22 |

## Consistency checks

| Rules compared | Result |
|---|---|
| BR-566, BR-679, BR-681 | Consistent. Everyone serves every table and sees single order amounts, never the branch total. |
| BR-570, BR-674, BR-677 | Consistent. Anything that lowers the amount after sending needs approval. |
| BR-575, BR-675, BR-677 | Consistent. Discounts and walkouts are recorded separately, so they never appear as missing cash. |
| BR-587, BR-671, BR-675 | Consistent. After payment, only a refund changes the money received. |
| BR-462, BR-676 | Consistent. A repeated submission returns the first result. |
| BR-569, BR-673, BR-682 | Consistent. One order can move, and side tables keep separate groups apart. |

## Confirmed review decisions

Each case keeps the options that were considered. The exact rules are in the BRD.

### C3-R01 · What if staff forget to mark items done? (BR-568–BR-569, BR-671)

An order closes only when every item is done. Table 3 has eaten, paid and left, but one item was never marked. The order stays open and the table cannot take new guests.

- **A.** Wait until somebody marks it.
- **B.** When a dine-in order is paid, ask the cashier whether everything was served. A yes marks the remaining items done and closes the order. Record this as confirmed at payment, so that it does not distort preparation times. Takeaway orders keep waiting for the real mark.
- **C.** Close every order at payment.

Confirmed: **B** (BR-690).

### C3-R02 · What if an order changes while it is being paid? (BR-676, BR-684)

Nam tells table 9 the total is 65,000 VND. While Nam counts the cash, Hà adds a 25,000 VND cake. Nam then confirms payment.

- **A.** The whole order becomes paid, and the cake is lost.
- **B.** A payment confirms one exact version and amount. If the order has changed since the amount was shown, refuse the confirmation and show the new total and the changed items.
- **C.** Lock the order as soon as the bill is opened.

Confirmed: **B** (BR-691). A lock would block the table when somebody leaves the bill open.

### C3-R03 · How do guests order more at a prepaid table? (BR-567, BR-569, BR-673)

Some cafés take payment first even for dine-in. Table 4 has paid for two coffees that are still being made and now wants a cake. One table may have only one open order, so the cake is refused.

- **A.** Wait until the coffee is done.
- **B.** Allow a new order at the table when every open order there is already paid. The table becomes free when all of them are closed.
- **C.** Allow several payments on one order.

Confirmed: **B** (BR-692). It amends BR-569 and keeps one payment for each order.

## Carry forward to later topics

| Topic | Decision needed |
|---|---|
| M17–M19 | Preparation areas, receipts and printing. |
| M20 | Paying one order with cash and transfer together, partial refunds and transfers not received. |
| M26–M27 | Stock effect of cancelled, free and unpaid items. |
| M46 | Reports on discounts, free items and walkouts by staff. |

## Proposed acceptance cases

| Requirements | Scenario and expected outcome |
|---|---|
| BR-671 | A closed order is reopened through the API. The server refuses it. |
| BR-673 | Two employees move two orders to table 9 at the same time. One succeeds and the other is refused. |
| BR-675 | A discount of 120% is sent through the API. The server refuses it. |
| BR-676 | The same payment is submitted five times. One payment exists. |
