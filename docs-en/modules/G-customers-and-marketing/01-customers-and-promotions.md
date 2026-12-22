# G.1 — Customers and promotions

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [Group F review](../../F-review.md) · [C.1](../C-sales-and-service/01-orders.md)

G.1 covers M30–M35. It does not reopen guest contacts kept for one order only (BR-532), their deletion after 90 days (BR-603), customer profiles as Enhance (BR-276) or approved discounts for one order (BR-675).

| Topic | Question | Status |
|---|---|---|
| G1-Q01 | Which parts of group G does the first release need? | Confirmed · BR-763–BR-768 |

## G1-Q01 — Group G in V1 · **V1 + Enhance**

The V1 promotion belongs to build stage 2. The rest of the group is Enhance, starting with customer profiles.

### G1-Q01.1 — Does V1 store customer profiles?

**B.** No. A guest's name and phone number stay on one order (BR-532) and are removed under BR-603. V1 does not link orders of the same guest. Customer profiles come first in Enhance, together with consent, access and deletion for the guest.

> **Enhance**

### G1-Q01.2 — Does V1 have points or stamps?

**B.** No. Points and stamps follow customer profiles in Enhance. Until then a café may use paper stamp cards and record the free cup under BR-675 with the reason "regular guest".

> **Enhance**

### G1-Q01.3 — How are promotions such as happy hour handled?

**B.** Product Manager prepares a simple promotion with the parts below, and a holder of the price approval option approves it once (BR-516, BR-553). Staff then apply it to an order without further approval, and only while it is valid at that branch. Changing a promotion needs a new approval, and stopping it does not. An item takes at most one promotion. The reduction applies to the item or size price, not to option surcharges, and must leave an amount above zero. A discount under BR-675 may follow on the remaining amount with its own approval. Orders, invoices and reports show the original price and the reduction. This work belongs to build stage 2.

| Part | Example |
|---|---|
| Name | Milk tea happy hour |
| Reduction | 20%, or a fixed amount |
| Items | Milk tea category |
| Branches | CN01, CN02 |
| Time | 1 to 31 March, 14:00–16:00 |
| Result | A 40,000 VND milk tea costs 32,000 VND |

> **V1** · Simple promotions approved once · **Enhance** · voucher codes, automatic and combined offers, budgets

### G1-Q01.4 — Does V1 have gift cards or prepaid money?

**B.** No. Gift cards and prepaid money are Enhance and need a legal and accounting review first. Money paid in advance is owed to the guest and is not sales until it is used.

> **Enhance**

### G1-Q01.5 — Does V1 send marketing messages?

**B.** No. Marketing messages are Enhance and require separate consent and a way to opt out. A phone number on an order is never used for them (BR-532).

> **Enhance**

### G1-Q01.6 — How are reviews and complaints handled?

**B.** V1 handles a complaint with the existing actions: cancel or remake an item (BR-570, BR-739), give something away (BR-675) or refund (BR-587), each with its reason in the order history. The reasons can be counted by branch and item. V1 publishes no reviews.

> **V1** · Reasons on existing actions · **Enhance** · surveys, reviews and complaint tracking
