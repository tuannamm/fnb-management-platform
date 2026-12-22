# F.4 — Counts and losses

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [F.1](01-materials.md) · [F.2](02-recipes-and-stock-deduction.md) · [F.3](03-purchases-and-replenishment.md)

F.4 covers the counting side of M27. It does not reopen who may count (BR-504), the option to approve stock discrepancies (BR-516), losses from cancelled items (BR-739), negative stock during sales (BR-740) or transfer differences (BR-750).

| Topic | Question | Status |
|---|---|---|
| F4-Q01 | How does the café find and explain missing goods? | Confirmed · BR-752–BR-759 |

## F4-Q01 — Counts and losses · **V1 + Enhance**

This work belongs to build stage 2.

### F4-Q01.1 — What is counted, and when?

**B.** Inventory Staff or Warehouse Manager starts a count of all goods or selected goods in one warehouse at any time. Suggest goods that are negative, below their minimum or not counted for a long time, and show the date of the last count.

> **V1** · Full and partial counts · **Enhance** · schedules, barcode scanning and counting by storage area

### F4-Q01.2 — Does the counter see the system quantity?

**B.** Only after submitting. While a person has an open count, hide the quantities of the goods being counted from that person on every screen. A submitted count cannot be edited. Counting again creates a new count, and both stay in the history.

> **V1**

### F4-Q01.3 — Can sales continue during a count?

**B.** Yes. Compare each good with its recorded balance at the moment its counted quantity is entered. Later sales and receipts do not affect that comparison. Goods kept in several places are entered as one total.

> **V1**

### F4-Q01.4 — When does a difference change stock?

**B.** After a holder of the stock discrepancy approval option approves it. The person who counted cannot approve, except under BR-517. The approver may accept, or refuse and ask for a new count, for each good. Approval adds or subtracts the difference and never overwrites sales or receipts recorded after the count. A refused difference changes nothing. The value of the difference is shown only with cost visibility.

> **V1** · Approval for every difference · **Enhance** · approval by value

### F4-Q01.5 — How are spoiled or spilled goods recorded?

**B.** Inventory Staff, Warehouse Manager or Branch Manager creates a loss record with the good, quantity and one reason from the list below. A note and photo are optional. An expiry reminder (BR-733) can open a loss record directly. Losses from cancelled items follow BR-739 and need no second record.

| Reason | Example |
|---|---|
| Expired | 3 cartons of milk past their date |
| Damaged or broken | 2 broken bottles of syrup |
| Spilled or made wrongly | A spilled jug of coffee |
| Tasting or training | A new employee practices 5 cups |
| Internal use | Drinks for staff |

> **V1**

### F4-Q01.6 — Does a loss record need approval?

**B.** Stock falls at once, and a holder of the stock discrepancy approval option reviews the record later. The creator cannot review it, except under BR-517. If it is refused, stock stays lowered and the quantity counts as an unexplained difference. The creator may withdraw a mistaken record before the review, and the stock returns. A loss may make stock negative, because the goods are already gone. Show the number of unreviewed losses to approvers and before a month is closed.

> **V1**

### F4-Q01.7 — How is the use of goods without a recipe found, such as napkins?

**B.** Product Manager with organization scope may mark a good as "used by count". A lower count of such a good is normal use and not an unexplained loss. It still needs the approval in BR-755. A good used in a recipe cannot carry this mark.

> **V1**

### F4-Q01.8 — What does the usage report show?

**B.** For each good and warehouse, show the figures below between two counts, with the unexplained difference as a quantity and as a share of the use by recipes. Show values only with cost visibility. Show the number of items without a recipe (BR-737) and receipts without a price (BR-745) next to the report. The system shows the difference and never names a cause or a person.

| Fresh milk at CN01, 1st to 8th | Quantity |
|---|---:|
| Counted on the 1st | 20 L |
| Received | + 60 L |
| Used by recipes | − 55 L |
| Recorded losses | − 2 L |
| Expected | 23 L |
| Counted on the 8th | 20 L |
| Unexplained | − 3 L |

> **V1** · Report between two counts · **Enhance** · automatic alerts for unusual losses

## Group F review

All parts are recorded. See the [group F review](../../F-review.md) for three open cases, F4-R01–F4-R03.
