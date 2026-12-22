# E.3 — Income and expenses

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [E.1](01-payments.md) · [A.6](../A-organization-management/06-branch-operations.md)

E.3 covers M23. It does not reopen sales payments (BR-699–BR-706), cash moved during a shift (BR-577), the expense approval option (BR-516), the unit that manages each document (BR-522) or how long documents are kept (BR-604). Amounts owed to suppliers belong to E.4.

| Topic | Question | Status |
|---|---|---|
| E3-Q01 | How does the café record money spent and received outside sales? | Confirmed · BR-714–BR-720 |

## E3-Q01 — Income and expenses · **V1 + Enhance**

This work belongs to build stage 2. In stage 1, cash taken from a drawer is recorded and reviewed under BR-577.

### E3-Q01.1 — Which funds does V1 track?

**B.** Track one safe for each branch and the bank accounts of the organization. The balance of a fund is calculated from its recorded entries, as in the example below. A transfer between funds is its own document and counts as neither income nor expense. A bank balance in the system is a calculated figure and is compared with the statement under BR-724.

| CN01 safe in one day | Amount |
|---|---:|
| Start of day | 1,200,000 VND |
| From closed shifts | + 6,000,000 VND |
| Vegetables and fruit | − 700,000 VND |
| Moved to the bank account | − 1,500,000 VND |
| End of day | 5,000,000 VND |

> **V1** · Branch safes and bank accounts · **Enhance** · several safes in one branch and links to accounting software

### E3-Q01.2 — Who creates and approves an expense?

**B.** Accountant or Branch Manager creates expenses, other income and fund transfers within scope. Another person with the expense approval option approves them (BR-516), except under BR-517. A fund balance changes only after approval. A document names the fund, category, amount, date, recipient and reason.

> **V1** · One approval · **Enhance** · approval by amount

### E3-Q01.3 — How are expenses grouped?

**B.** Start with the categories below. Accountant with organization scope may add, rename or stop using one. Earlier documents keep the recorded category name. The wages category shows totals only, and pay details of one person are L4 data (BR-510).

| Starting expense categories | Starting categories for other income |
|---|---|
| Small ingredient purchases | Scrap sales |
| Rent | Supplier refunds |
| Electricity, water, internet | Added capital |
| Wages and allowances | Other |
| Repairs and tools | |
| Marketing | |
| Other | |

> **V1** · Editable categories · **Enhance** · budgets by category

### E3-Q01.4 — Where does cash go after a shift closes?

**B.** When closing a shift, the cashier states how much stays for the next shift. The rest of the counted cash moves to the branch safe, using the counted amount and not the expected amount (BR-574). Branch Manager or another person who keeps the safe confirms the amount received. A different amount is recorded as a handover difference and reviewed like a shift difference (BR-575). When one person does both, mark the handover as not independently confirmed.

> **V1**

### E3-Q01.5 — Are supporting documents required?

**B.** Allow photos and PDF files on every document. Show "document missing" to the approver and in the Accountant's list when nothing is attached. The approver decides whether to accept that. Treat attachments as L3 data and keep them as long as the document (BR-604).

> **V1** · Attachments by hand · **Enhance** · reading invoices from photos

### E3-Q01.6 — How is a wrong document corrected?

**B.** Change or delete a document freely before approval. After approval, correct it with a reversal that needs its own approval, then create a new document. Link all three. A reversal takes the date on which it is made.

> **V1**

### E3-Q01.7 — Does V1 support recurring expenses such as rent?

**A.** No. Accountant enters each expense and may copy an earlier document as a new draft. The copy takes no attachments and needs its own approval.

> **V1** · Copy an earlier document · **Enhance** · scheduled drafts
