# F.3 — Purchases and replenishment

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [F.1](01-materials.md) · [F.2](02-recipes-and-stock-deduction.md) · [E.4](../E-payments-and-finance/04-payables-and-reconciliation.md)

F.3 covers M28 and the supply side of M27. It does not reopen manual supply requests (BR-82), one shared transfer document (BR-525), hidden quantities of the supplying warehouse (BR-529), protected purchase prices (BR-505, BR-524), supplier debts (BR-721–BR-722), provisional goods (BR-735) or the transfer directions in V1 (BR-75). Supply rules by ingredient, schedules and automatic orders remain Enhance (BR-81–BR-83).

| Topic | Question | Status |
|---|---|---|
| F3-Q01 | How do goods arrive from suppliers and from the central warehouse? | Confirmed · BR-744–BR-751 |

## F3-Q01 — Purchases and replenishment · **V1 + Enhance**

This work belongs to build stage 2.

### F3-Q01.1 — How is a purchase recorded?

**B.** Inventory Staff or Warehouse Manager records a goods receipt when goods arrive, with the supplier, goods, quantities, warehouse and date. No prior order is needed. Expiry dates (BR-733) and photos of the bill (BR-718) are optional. Stock rises when the receipt is confirmed, and a confirmed receipt cannot be edited (BR-751). A market purchase needs no named supplier.

> **V1** · Goods receipts · **Enhance** · purchase orders with approval, price lists, supplier ratings and delivery schedules

### F3-Q01.2 — Who enters purchase prices?

**B.** Warehouse roles enter quantities, and stock rises at once. Accountant, or another person with cost visibility (BR-516), enters the prices from the bill later. A person who holds both rights enters everything in one step. Until then, use the last known cost and mark it as provisional. When the price is entered, recalculate the average for the quantity still in stock and show the effect on the quantity already used as a separate price difference. Earlier sales do not change. List receipts without a price, also before a month is closed.

| Time | Work | Milk in stock | Cost per liter |
|---|---|---:|---:|
| Before | 6 L in the warehouse | 6 L | 30,000 VND |
| 8:00 | 24 L received, no price yet | 30 L | 30,000 VND, provisional |
| 17:00 | Price of 32,000 VND entered, nothing used yet | 30 L | 31,600 VND |

> **V1**

### F3-Q01.3 — What if the bill differs from the goods?

**B.** Stock and debt follow the quantity actually accepted. The person who enters the bill records its quantity, and the difference goes to a list for that supplier. It is settled when the supplier delivers the rest, which is a new receipt, or corrects the bill. The same rule applies when more goods arrive than billed. Unordered or damaged goods that staff refuse are not recorded as received.

> **V1**

### F3-Q01.4 — How are cash purchases at the market recorded?

**B.** Mark a receipt as already paid with its amount and fund. The system creates one linked expense that waits for approval (BR-715). Only a person who may create expenses can mark a receipt as paid. When the money came from an open drawer, link the cashier's record (BR-577) instead of counting it again. Goods enter stock at once, and money leaves the fund only after approval. If the expense is refused, the goods stay in stock and the receipt returns to unpaid.

> **V1**

### F3-Q01.5 — Does a supply request need approval at the branch?

**B.** No. Branch Manager, or Warehouse Manager of the branch warehouse, sends the request directly. Warehouse Manager of the supplying warehouse decides how much to send and may refuse with a reason. The branch may withdraw a request until goods are dispatched.

> **V1** · Decision by the supplying warehouse · **Enhance** · approval steps set by each organization

### F3-Q01.6 — What if the central warehouse has too little?

**B.** Send what is available in one dispatch, show the shortage for each good and close the request. The branch sees the shortage and may start a new request from it with one action. The warehouse never promises the rest.

> **V1** · One dispatch, visible shortage · **Enhance** · several dispatches and other warehouses (BR-84)

### F3-Q01.7 — What if a branch receives less than was sent?

**B.** Add only the counted quantity to the branch. The rest stays in transit until a holder of the stock discrepancy approval option chooses a conclusion, as in the example of 6 kg sent and 5 kg counted. Neither the sender nor the receiver of that transfer may conclude it, except under BR-517. When more arrives than was sent, add the sent quantity and let the approver settle the excess.

| Conclusion | Stock |
|---|---|
| The sender sent too little | 1 kg returns to the sending warehouse |
| Lost or damaged on the way | 1 kg is recorded as a loss of the sending warehouse |
| The receiver counted wrongly | 1 kg is added at the receiving warehouse |

> **V1**

### F3-Q01.8 — How are supplier returns and wrong receipts handled?

**B.** Create a linked document with a reason, approved by a holder of the stock discrepancy approval option. The original receipt stays unchanged. Stock and debt fall at the price of that receipt. When the debt is already paid, the amount becomes a credit for later bills or a supplier refund (BR-716). A return needs enough stock. A correction of a wrong receipt may make stock negative and then follows the list in BR-740. In a closed month, the document takes a current date (BR-726).

> **V1**
