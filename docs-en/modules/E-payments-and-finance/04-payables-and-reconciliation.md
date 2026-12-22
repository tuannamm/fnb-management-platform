# E.4 — Payables and reconciliation

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [E.1](01-payments.md) · [E.3](03-income-and-expenses.md)

E.4 covers M24. It does not reopen funds and expense approval (BR-714–BR-715), transfers that never arrived (BR-705), the shared supplier catalog (BR-523–BR-524) or what Accountant may export (BR-506). How goods are ordered and received belongs to M27–M28.

| Topic | Question | Status |
|---|---|---|
| E4-Q01 | How does the café track debts and check its figures against real money? | Open |

## E4-Q01 — Payables and reconciliation · Open

The options below are proposals. Nothing here is a confirmed requirement. The proposal places this work in build stage 2.

| Code | Question | A | B | C |
|---|---|---|---|---|
| E4-Q01.1 | Does V1 track supplier debts? | No | Yes, from goods received and unpaid bills, with a due date | Also with credit limits and automatic reminders |
| E4-Q01.2 | How is a supplier paid? | Each bill in full | One payment may cover part of a bill or several bills, with approval | Automatically from the bank |
| E4-Q01.3 | May guests buy on credit? | No, every order is paid in full | Yes, for named guests | Yes, with limits and interest |
| E4-Q01.4 | How are transfers compared with the bank? | They are not | Accountant ticks each recorded transfer against the statement, and the rest is listed | The statement is imported and matched automatically |
| E4-Q01.5 | How are card and wallet fees handled? | Ignored | A settlement records the total, the fee as an expense and the amount received | Calculated from the contract |
| E4-Q01.6 | Can a month be closed? | Never | Accountant closes it, and later corrections fall in the current month | It locks by itself |
| E4-Q01.7 | Which files does V1 provide for accounting? | None | Fixed CSV files for sales, payments, invoices, expenses and debts | A direct link to accounting software |

**Enhance** · Credit limits, reminders, statement import and matching, guest credit, delivery platform settlements and accounting links.
