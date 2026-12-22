# E.1 — Payments

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [A.6](../A-organization-management/06-branch-operations.md) · [C.1](../C-sales-and-service/01-orders.md)

E.1 covers M20 within the V1 sales scope (BR-564). It does not reopen who confirms payment (BR-565), payment timing (BR-567), shifts and cash counts (BR-572–BR-578), refund approval (BR-587) or paying one exact version of an order (BR-691). Payment gateways, points, gift cards and prepaid balances remain Enhance.

| Topic | Question | Status |
|---|---|---|
| E1-Q01 | How does a guest pay, and how are payment mistakes corrected? | Open |

## E1-Q01 — Payments · Open

The options below are proposals. Nothing here is a confirmed requirement. All V1 work in this topic belongs to build stage 1.

| Code | Question | A | B | C |
|---|---|---|---|---|
| E1-Q01.1 | Which payment methods does V1 record? | Cash only | Cash, bank transfer and other methods named by the organization, all confirmed by hand | A payment gateway |
| E1-Q01.2 | Can one order use several methods? | No | Yes, when the parts add up exactly to the total | Each guest pays for their own items |
| E1-Q01.3 | Does the system help with change? | No | The cashier may enter the cash received and sees the change | It must always be entered |
| E1-Q01.4 | Does V1 show a QR code for transfers? | A printed code without an amount | A code on screen with the amount and order code, still confirmed by hand | A code confirmed automatically |
| E1-Q01.5 | How is a transfer checked? | The guest's screenshot is enough | The cashier checks the café's bank account before confirming | No check until month end |
| E1-Q01.6 | How is a wrong method corrected? | Edited freely | Corrected with a reason and approval, and the shift is recalculated | Never |
| E1-Q01.7 | What if a confirmed transfer never arrived? | Nothing is recorded | It is marked as not received, reported as uncollected and linked to the shift | The order is deleted |
| E1-Q01.8 | How do partial refunds work? | Full refunds only | By item or amount, never more than was paid, with the method recorded | Any amount the cashier chooses |

**Enhance** · Payment gateways, automatic matching with the bank, splitting bills by guest, tips, deposits, points and gift cards.
