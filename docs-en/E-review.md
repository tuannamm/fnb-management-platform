# Groups D and E review · Preparation, payments and finance

[Reading map](README.md) · [BRD](BRD.md) · [Release scope](release-scope.md) · [Group C review](C-review.md)

All parts of groups D and E are recorded. The review found two gaps, E4-R01 and E4-R02. Both are confirmed as option B in BR-728–BR-729. All 37 decisions include V1 work. This is a specification review. No software tests have run.

| Part | BRD | V1 only | Enhance only | Split | Removed | Total |
|---|---|---:|---:|---:|---:|---:|
| [D.1](modules/D-kitchen-and-printing/01-preparation-and-printing.md) · Preparation and printing | BR-693–BR-698 | 4 | 0 | 2 | 0 | 6 |
| [E.1](modules/E-payments-and-finance/01-payments.md) · Payments | BR-699–BR-706 | 4 | 0 | 4 | 0 | 8 |
| [E.2](modules/E-payments-and-finance/02-taxes-and-invoices.md) · Taxes and invoices | BR-707–BR-713 | 3 | 0 | 4 | 0 | 7 |
| [E.3](modules/E-payments-and-finance/03-income-and-expenses.md) · Income and expenses | BR-714–BR-720 | 2 | 0 | 5 | 0 | 7 |
| [E.4](modules/E-payments-and-finance/04-payables-and-reconciliation.md) · Payables and reconciliation | BR-721–BR-727 | 2 | 0 | 5 | 0 | 7 |
| E4-R01–R02 · Review decisions | BR-728–BR-729 | 2 | 0 | 0 | 0 | 2 |
| Total | BR-693–BR-729 | 17 | 0 | 20 | 0 | 37 |

## Build stages

| Stage | Work in groups D and E |
|---|---|
| 1 | Preparation list, receipts, payments, refunds, transfer QR codes, e-invoices, tax settings, shifts (A6-Q02) |
| 2 | Branch safes, expenses, supplier debts, bank comparison, settlements, closing a month, accounting files |
| 3 | None |

## Where one payment goes

```text
Guest pays → shift → e-invoice
    ├── Cash     → drawer → branch safe → bank account
    ├── Transfer → bank account → compared with the statement
    └── Card     → settlement with a fee → bank account
```

## Consistency checks

| Rules compared | Result |
|---|---|
| BR-574, BR-717, BR-575 | Consistent. Counted cash moves to the safe, and each handover keeps its own difference. |
| BR-699, BR-725 | Consistent. Sales keep the full amount and the fee is a separate expense. |
| BR-705, BR-724 | Consistent. Bank comparison is where a transfer that never arrived is found. |
| BR-706, BR-712, BR-726 | Consistent. A refund and its invoice adjustment take the current date and never reopen a closed month. |
| BR-582, BR-726 | Consistent. A month closes only after late entries are no longer allowed. |
| BR-702, BR-714 | Consistent. A receiving account is also a bank fund, so one record serves both. |
| BR-721–BR-722 | Consistent. A purchase counts once, whether it is paid at once or later. |

## Confirmed review decisions

Each case keeps the options that were considered. The exact rules are in the BRD.

### E4-R01 · What if a guest transfers the wrong amount? (BR-700, BR-703, BR-724)

The order is 65,000 VND. One guest sends 56,000 and another sends 650,000 by typing the amount by hand.

- **A.** Confirm the order as paid and settle it privately.
- **B.** Record what arrived. When it is too little, collect the rest with any method in the same confirmation. When it is too much, record 65,000 VND as sales and 585,000 VND as guest money to return. Returning it needs the refund approval in BR-587 and never lowers sales.
- **C.** Refuse the transfer and ask the guest to send it again.

Confirmed: **B** (BR-728). The QR code in BR-702 prevents most of these cases.

### E4-R02 · How are many approval options granted without mistakes? (BR-516, BR-588)

Approval options now cover stock discrepancies, expenses, prices, cost visibility, item cancellation, shift differences, refunds, discounts and tax settings. Discounts were added after BR-588, so a new Branch Manager is not offered that option.

- **A.** Grant each one separately.
- **B.** Offer two sets. "Branch approval" suggests item cancellation, discounts, refunds, shift differences and stock discrepancies. "Finance approval" suggests expenses, tax settings, invoice corrections and reopening a month. Organization Admin may untick any option before confirming. Price approval and cost visibility stay outside both sets.
- **C.** Combine all approvals into one right.

Confirmed: **B** (BR-729). It extends BR-588. Sets only help with granting, and each right is still stored and checked separately.

## Legal checks to add before launch

| Topic | Question for the tax adviser |
|---|---|
| Free items (BR-675) | Must an invoice be issued for an item given away? |
| Walkouts (BR-677) | Is tax due on items made but never paid for? |
| Prepaid orders (BR-708) | Is payment or service the correct time of issue? |
| Company invoice after payment (BR-709) | Which correction applies when the buyer asks later? |

## Carry forward to later topics

| Topic | Decision needed |
|---|---|
| M26–M27 | Stock effect of cancelled, free, unpaid and replaced items. |
| M28 | When goods received create a supplier debt, and differences between bill and goods. |
| M46 | Profit view that separates sales, cost, expenses and cash. |

## Proposed acceptance cases

| Requirements | Scenario and expected outcome |
|---|---|
| BR-702 | A receiving account change waits for approval. New QR codes still show the old account. |
| BR-707, BR-711 | One order is sent to the provider twice after a timeout. One invoice exists. |
| BR-714, BR-717 | The safe balance is recalculated from all entries. It equals the balance on screen. |
| BR-726 | An expense dated in a closed month is sent through the API. The server refuses it. |
