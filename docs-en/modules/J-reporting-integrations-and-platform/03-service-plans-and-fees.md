# J.3 — Service plans and fees (M50)

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [J.2](02-notifications-integrations-and-devices.md) · [A.7](../A-organization-management/07-lifecycle-management.md)

J.3 does not reopen who creates an organization (BR-620), read-only access for overdue fees (BR-597) or closing an organization that never pays (BR-612). The fee amount is a commercial decision outside this document.

| Topic | Question | Status |
|---|---|---|
| J3-Q01 | How does the platform charge its customers in V1? | Confirmed · BR-794–BR-798 |

## J3-Q01 — Service plans and fees in V1 · **V1 + Enhance**

### J3-Q01.1 — What is the fee based on?

**B.** Charge the service fee for each branch counted under BR-798, once a month. Never base the fee on sales, because platform staff do not see revenue by default (BR-534). The amount of the fee is a commercial decision outside this document. This work belongs to build stage 3.

> **V1**

### J3-Q01.2 — How many plans does V1 have?

**B.** Offer one plan with every V1 function. No function is locked by plan. This work belongs to build stage 3.

> **V1** · One plan · **Enhance** · several plans and commitments by plan

### J3-Q01.3 — Is there a trial?

**B.** Give a new organization a trial of 30 days from its creation, with every V1 function. Send the notice in BR-597 at least 7 days before the trial ends. Without a service agreement by then, the organization becomes read-only as described in BR-597. This adds a reason to BR-596. With an agreement, the first fee covers the first full month after the trial. This work belongs to build stage 3.

> **V1**

### J3-Q01.4 — How is the fee collected?

**B.** The organization pays by bank transfer outside the system. A Platform Admin records each monthly fee as paid or unpaid, with the number of branches, the amount and the payment date. Organization Admin sees these records for the own organization. Log every change with its actor. An overdue fee follows BR-597, and nothing becomes read-only without that notice. This work belongs to build stage 3.

> **V1** · Recorded by hand · **Enhance** · automatic collection

### J3-Q01.5 — Which branches count?

**B.** Count the branches whose lifecycle is active (BR-579) on the first day of the month, including paused branches. Leave out drafts and archived branches. A branch activated later in the month counts from the next month, and one archived during the month still counts for that month. This work belongs to build stage 3.

| Mây Coffee on the 1st | Counted |
|---|---:|
| CN01 and CN02, open for business | 2 |
| CN03, paused for renovation | 1 |
| CN04, draft | 0 |
| CN05, archived | 0 |
| Total for the month | 3 |

> **V1** · Count on the first day · **Enhance** · fees by day

## Groups G–J review decisions · **V1**

These decisions close the cases found in the [groups G–J review](../../J-review.md).

### J3-R01 — What if the platform cancels or refunds an order?

**B.** When a delivery platform cancels an order or returns money to the guest, record a refund with that platform as the method, a reason and the approval in BR-587. It may cover the whole order or part of it, up to the amount paid. Sales fall on the day of the refund (BR-784), and the amount expected at settlement falls with it (BR-725). The drawer and the bank fund do not change. The cashier states whether the items were made, and stock follows BR-739. This extends BR-706 and belongs to build stage 2.

> **V1**

### J3-R02 — Can a manager of two branches compare them?

**B.** Show the comparison table in BR-785 to anyone who may see revenue at two or more branches, with exactly those branches. The total covers only them and is labelled with their number. Show no average, no ranking and no sign of other branches. This amends BR-530 and BR-785 and belongs to build stage 2.

> **V1**

### J3-R03 — Does the sales file match the sales report?

**B.** Add the sales channel, platform order code and platform price difference to the sales file, and the business day of each refund to the payments file. For the same period and scope, the files then add up to sales after discounts and refunds in BR-782. This amends BR-727 and belongs to build stage 2.

> **V1**

### J3-R04 — What happens to a trial that never becomes a service?

**B.** A trial that ends without a service agreement follows the periods in BR-612: 90 days read-only, a 30-day closing notice, then closing under BR-607. Export stays available until the closing day. Signing an agreement before that day restores normal use. The service terms must state this rule before launch. This extends BR-612 and belongs to build stage 3.

> **V1**
