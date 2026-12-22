# E.1 — Payments

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [A.6](../A-organization-management/06-branch-operations.md) · [C.1](../C-sales-and-service/01-orders.md)

E.1 covers M20 within the V1 sales scope (BR-564). It does not reopen who confirms payment (BR-565), payment timing (BR-567), shifts and cash counts (BR-572–BR-578), refund approval (BR-587) or paying one exact version of an order (BR-691). Payment gateways, points, gift cards and prepaid balances remain Enhance.

| Topic | Question | Status |
|---|---|---|
| E1-Q01 | How does a guest pay, and how are payment mistakes corrected? | Confirmed · BR-699–BR-706 |

## E1-Q01 — Payments · **V1 + Enhance**

This work belongs to build stage 1.

### E1-Q01.1 — Which payment methods does V1 record?

**B.** Record cash, bank transfer and further methods that the organization names, such as a bank card terminal or an e-wallet. The cashier confirms every method by hand. Only cash counts in the drawer, and the shift lists the other methods separately (BR-574). V1 is not connected to card terminals or wallets.

> **V1** · Methods confirmed by hand · **Enhance** · payment gateways, points and gift cards

### E1-Q01.2 — Can one order use several methods?

**B.** Yes, in one confirmation. The parts must add up exactly to the order total, and the order is either fully paid or unpaid. BR-728 covers a transfer of the wrong amount.

> **V1** · Several methods in one confirmation · **Enhance** · splitting bills by guest and deposits

### E1-Q01.3 — Does the system help with change?

**B.** The cashier may enter the cash received, or choose a common amount, and sees the change. The entry is optional. Only the amount kept counts in the drawer. Refuse an amount below the cash due.

> **V1**

### E1-Q01.4 — Does V1 show a QR code for transfers?

**B.** Show a QR code on screen with the receiving account, exact amount and order code. The code does not confirm payment. Adding or changing a receiving account needs separate verification (BR-512), approval by another Organization Admin except under BR-517, and a notice to all administrators. The previous account stays in use until approval. A receiving account belongs to the organization and may be set for each branch. Technical design confirms the QR standard and bank support.

> **V1** · QR with amount, confirmed by hand · **Enhance** · automatic confirmation

### E1-Q01.5 — How is a transfer checked?

**B.** The cashier confirms a transfer only after seeing it in the café's own bank account or bank notice. The confirmation screen says so and never treats a guest's screenshot as proof. The organization arranges a way to view incoming transfers without the right to send money. The daily summary lists transfers by amount and order code for later comparison.

> **V1** · Checked by the cashier · **Enhance** · automatic matching with the bank

### E1-Q01.6 — How is a wrong method corrected?

**B.** The cashier requests a correction with a reason, and a holder of the shift difference option approves it (BR-575). Recalculate the expected cash of the shift. For a closed shift, send the difference for review again as in BR-586. Keep both methods in the history. The amount and the recorded time cannot be changed.

> **V1**

### E1-Q01.7 — What if a confirmed transfer never arrived?

**B.** Accountant or Branch Manager marks the payment as not received, with a reason. The order stays closed, and the amount appears as uncollected with its shift and cashier. If the money arrives later, mark it as received. The system never deducts pay. This applies to every method other than cash.

> **V1**

### E1-Q01.8 — How do partial refunds work?

**B.** Refund chosen items or an amount, with the approval in BR-587. An item is refunded at the amount actually paid for it after discounts. All refunds of one order together never exceed what was paid, and the order shows as partly or fully refunded. Record the refund method. Cash leaves the open shift of the requester. For a transfer, someone with the right to send money does so at the bank and records the bank reference. BR-799 covers refunds made by a delivery platform.

> **V1**
