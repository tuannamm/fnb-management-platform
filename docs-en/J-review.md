# Groups G–J review · Customers, digital sales, chains, reports and platform

[Reading map](README.md) · [BRD](BRD.md) · [Release scope](release-scope.md) · [Group F review](F-review.md)

All topics of groups G to J are recorded. The review found four gaps, J3-R01–J3-R04. All are confirmed as option B in BR-799–BR-802. Of 40 decisions, 30 include V1 work. This is a specification review. No software tests have run.

| Part | BRD | V1 only | Enhance only | Split | Removed | Total |
|---|---|---:|---:|---:|---:|---:|
| [G.1](modules/G-customers-and-marketing/01-customers-and-promotions.md) · Customers and promotions | BR-763–BR-768 | 0 | 4 | 2 | 0 | 6 |
| [H.1](modules/H-digital-sales/01-digital-channels.md) · Digital channels | BR-769–BR-774 | 0 | 3 | 3 | 0 | 6 |
| [I.1](modules/I-workforce-and-chains/01-workforce-and-chain-operations.md) · Workforce and chains | BR-775–BR-781 | 1 | 2 | 4 | 0 | 7 |
| [J.1](modules/J-reporting-integrations-and-platform/01-reporting.md) · Operational reporting | BR-782–BR-788 | 2 | 0 | 5 | 0 | 7 |
| [J.2](modules/J-reporting-integrations-and-platform/02-notifications-integrations-and-devices.md) · Notifications, integrations and devices | BR-789–BR-793 | 0 | 1 | 4 | 0 | 5 |
| [J.3](modules/J-reporting-integrations-and-platform/03-service-plans-and-fees.md) · Service plans and fees | BR-794–BR-798 | 2 | 0 | 3 | 0 | 5 |
| J3-R01–R04 · Review decisions | BR-799–BR-802 | 4 | 0 | 0 | 0 | 4 |
| Total | BR-763–BR-802 | 9 | 10 | 21 | 0 | 40 |

## Consistency checks

| Rules compared | Result |
|---|---|
| BR-582, BR-585, BR-784 | Consistent. A late entry updates the day of the sale, while a refund counts on its own day. |
| BR-726, BR-784 | Consistent. A refund after a month is closed counts in the current month. |
| BR-728, BR-784, BR-787 | Consistent. Returning money a guest sent in excess is not a refund of a sale and stays out of refund figures. |
| BR-573, BR-770 | Consistent. A platform order also needs an open shift and never enters the drawer. |
| BR-779, BR-790 | Consistent. Notifications belong to stage 1 and one branch, and the list across branches to stage 2. |
| BR-583, BR-589, BR-798 | Consistent. A long pause keeps the branch active, so it still counts for the fee. |
| BR-596, BR-597, BR-796 | Amended. The end of a trial without an agreement is a further reason for read-only. |
| BR-600, BR-797 | Consistent. An unpaid fee blocks neither export nor closing. |

## Confirmed review decisions

Each case keeps the options that were considered. The exact rules are in the BRD.

### J3-R01 · What if the platform cancels or refunds an order? (BR-706, BR-770)

Nam entered a GrabFood order of 50,000 VND, and it counts as paid. GrabFood then cancels it and returns the money to the guest. A refund today leaves the drawer or the bank account, although the café never held this money.

- **A.** Do nothing and find the difference at settlement.
- **B.** Record a refund with the platform as method, a reason and the approval in BR-587. Sales fall on the day of the refund, the drawer and bank account do not change, and the amount expected at settlement falls. The cashier states whether the items were made, so stock follows BR-739.
- **C.** Delete the order.

Confirmed: **B** (BR-799).

### J3-R02 · Can a manager of two branches compare them? (BR-530, BR-785)

Lan manages CN01 and CN02 through two branch assignments. Lan may open the figures of each branch, but the comparison table needs a role with brand or organization scope.

- **A.** Keep the rule. Lan opens each branch.
- **B.** Show the table to anyone who may see revenue at two or more branches, with exactly those branches. The total covers only them and is labelled so. No average or ranking appears.
- **C.** Give Lan a brand role.

Confirmed: **B** (BR-800).

### J3-R03 · Does the sales file match the sales report? (BR-727, BR-782, BR-783)

The sales file has orders, items, discounts, tax and branch. It has no sales channel, platform order code or price difference. The Accountant cannot rebuild the report total from the file.

- **A.** Keep the file and explain the difference.
- **B.** Add the sales channel, platform order code and platform price difference to the sales file, and the refund date to the payments file. Totals of a period then equal the report.
- **C.** Provide a separate file for platform orders.

Confirmed: **B** (BR-801).

### J3-R04 · What happens to a trial that never becomes a service? (BR-612, BR-796)

A café tries the product for 30 days, signs nothing and never returns. It becomes read-only, but BR-612 closes only organizations with an unpaid fee.

- **A.** Keep it read-only without a time limit.
- **B.** Follow the periods in BR-612: 90 days read-only, a 30-day closing notice, then closing under BR-607. Export stays available until the closing day, and signing an agreement before then restores normal use.
- **C.** Delete the data when the trial ends.

Confirmed: **B** (BR-802).

## Conditions before launch

| Topic | Who must confirm |
|---|---|
| Invoices for platform orders (BR-770) | Tax adviser |
| Invoice from the platform operator for the service fee (BR-797) | Accountant of the platform operator |
| Service terms with trial, fee, notice and closing (BR-597, BR-612, BR-796, BR-802) | Counsel |
| Amount of the service fee (BR-794) | Product owner |

## Proposed acceptance cases

| Requirements | Scenario and expected outcome |
|---|---|
| BR-782, BR-786 | On a day with a combo, a discount and a refund, the item report adds up to sales after discounts. |
| BR-488, BR-785 | Lan at CN01 calls the comparison API for CN02. The server refuses and reveals no total. |
| BR-789, BR-790 | A holder of the refund option loses the role. The notification can no longer open the order. |
| BR-597, BR-797 | A fee is overdue and no notice was sent. No branch becomes read-only. |
