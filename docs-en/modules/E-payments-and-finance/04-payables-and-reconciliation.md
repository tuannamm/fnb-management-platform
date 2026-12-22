# E.4 — Payables and reconciliation

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [E.1](01-payments.md) · [E.3](03-income-and-expenses.md)

E.4 covers M24. It does not reopen funds and expense approval (BR-714–BR-715), transfers that never arrived (BR-705), the shared supplier catalog (BR-523–BR-524) or what Accountant may export (BR-506). How goods are ordered and received belongs to M27–M28.

| Topic | Question | Status |
|---|---|---|
| E4-Q01 | How does the café track debts and check its figures against real money? | Confirmed · BR-721–BR-727 |

## E4-Q01 — Payables and reconciliation · **V1 + Enhance**

This work belongs to build stage 2.

### E4-Q01.1 — Does V1 track supplier debts?

**B.** Yes. Record a debt when goods are received or a bill is entered without full payment, with the supplier, amount and due date. List debts by due date and show overdue ones clearly. Amounts and purchase prices are protected fields (BR-524), so a person with only a warehouse role does not see them. BR-746 sets the amount when a bill differs from the goods.

> **V1** · Debts with due dates · **Enhance** · credit limits and automatic reminders

### E4-Q01.2 — How is a supplier paid?

**B.** One payment may settle part of a bill or several bills of the same supplier, as in the example. It is an expense document that names a fund and needs approval (BR-715). Refuse an amount above the debt unless it is marked as an advance, which reduces later bills. Paying a debt does not count the expense a second time.

| Bills from the milk supplier | Still owed | Payment of 25,000,000 VND |
|---|---:|---:|
| 5th | 18,000,000 | 18,000,000 |
| 20th | 22,000,000 | 7,000,000 |
| Left to pay | | 15,000,000 |

> **V1**

### E4-Q01.3 — May guests buy on credit?

**A.** No. Every order is paid in full or cancelled (BR-567, BR-700).

> **V1** · Full payment · **Enhance** · credit for named guests

### E4-Q01.4 — How are transfers compared with the bank?

**B.** Accountant compares the recorded transfers of a period with the bank statement and ticks each match. Mark a recorded transfer that is missing from the statement as not received (BR-705). Add a statement entry that is missing from the system to a list for follow-up with its amount, date and note. Show how much of a period has been compared.

> **V1** · Comparison by hand · **Enhance** · statement import and automatic matching

### E4-Q01.5 — How are card and wallet fees handled?

**B.** Accountant records a settlement for a payment method and period with the total, the fee and the amount received, as in the example. The fee becomes an expense and the amount received enters the bank fund. Show the difference when the total does not equal the recorded payments.

| Card terminal settlement | Amount |
|---|---:|
| Total paid by guests | 10,000,000 VND |
| Bank fee, recorded as an expense | − 150,000 VND |
| Received in the account | 9,850,000 VND |

> **V1** · Settlements by hand, also for delivery platforms (BR-770) · **Enhance** · settlements imported from platforms

### E4-Q01.6 — Can a month be closed?

**B.** Accountant with a scope that covers the legal entity closes a month for that entity. Before closing, list open shifts, documents awaiting approval, transfers not compared, invoices not issued, goods receipts without a price (BR-745) and losses not reviewed (BR-757). A month can close only after the late-entry period in BR-582 has passed. Afterwards nothing dated in that month can be created, changed or reversed, and corrections take a current date. Reopening needs a reason and approval by another person, except under BR-517. Closing never stops selling.

> **V1**

### E4-Q01.7 — Which files does V1 provide for accounting?

**B.** Provide the fixed CSV files below for a chosen period, within the scope of the person who exports. Exporting follows BR-506 and the verification in BR-511. The files hold no guest contact details. BR-801 adds fields to the sales and payments files.

| File | Contents | Left out |
|---|---|---|
| Sales | Orders, items, discounts, tax, branch | Notes and allergy marks |
| Payments | Orders, methods, amounts, shifts, refunds | Guests' account numbers |
| Invoices | Invoice number, lookup code, state, amount | Buyers' email |
| Income and expenses | Fund, category, amount, state | Attachments |
| Debts | Supplier, bill, amount owed, due date | Suppliers' bank accounts |

> **V1** · Fixed CSV files · **Enhance** · direct accounting links

## Groups D and E review decisions · **V1**

These decisions close the cases found in the [groups D and E review](../../E-review.md).

### E4-R01 — What if a guest transfers the wrong amount?

**B.** Record the amount that arrived. When it is too little, collect the rest with any method in the same confirmation (BR-700). When it is too much, record the order total as sales and the excess as guest money to return. Returning it needs the approval in BR-587, never lowers sales and changes no invoice. Show unreturned guest money in the daily summary. This work belongs to build stage 1.

> **V1**

### E4-R02 — How are many approval options granted without mistakes?

**B.** Offer the suggested sets below when Organization Admin grants approval options. Suggest "Branch approval" when assigning Branch Manager, which extends BR-588. Organization Admin may untick any option before confirming. A set only helps with granting. Each option is still stored, checked, logged and revoked separately, and a later change to a set grants nothing by itself. This work belongs to build stage 1.

| Suggested set | Options |
|---|---|
| Branch approval | Item cancellation, discounts, refunds, shift differences, stock discrepancies |
| Finance approval | Expenses, tax settings, invoice corrections, reopening a month |
| Outside both sets | Price approval, cost visibility |

> **V1**
