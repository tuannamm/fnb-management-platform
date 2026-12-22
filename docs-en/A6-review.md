# A.6 review · Branch operations

[Reading map](README.md) · [Decisions](modules/A-organization-management/06-branch-operations.md) · [BRD](BRD.md) · [Release scope](release-scope.md)

All three topics are recorded. The review found three gaps, A6-R01–A6-R03. All are confirmed as option B in BR-586–BR-588. All 24 decisions include V1 work. This is a specification review. No software tests have run.

| Topic | BRD | V1 only | Enhance only | Split | Removed | Total |
|---|---|---:|---:|---:|---:|---:|
| A6-Q01 · Sales roles and service flow | BR-565–BR-571 | 5 | 0 | 2 | 0 | 7 |
| A6-Q02 · Sales shifts and cash | BR-572–BR-578 | 4 | 0 | 3 | 0 | 7 |
| A6-Q03 · Branch status and interruptions | BR-579–BR-585 | 2 | 0 | 5 | 0 | 7 |
| A6-R01–R03 · Review decisions | BR-586–BR-588 | 3 | 0 | 0 | 0 | 3 |
| Total | BR-565–BR-588 | 14 | 0 | 10 | 0 | 24 |

## A working day in V1

```text
Branch opens by its hours → cashier opens a shift
    → staff create orders → items are prepared → cashier confirms payment
    → cashier counts cash and closes the shift → approver reviews any difference
    → cutoff → daily summary
```

## Consistency checks

| Rules compared | Result |
|---|---|
| BR-508, BR-571, BR-577 | Consistent. Taking payment is ordinary. Money outside an order still goes through an approver. |
| BR-458, BR-513, BR-516 | Consistent. A Branch Manager who holds approval options needs MFA. The 15-minute and 8-hour limits apply when using those options, not to other work. |
| BR-552, BR-582 | Consistent. A late entry uses the price in force when the guest ordered. |
| BR-37, BR-578, BR-582 | Consistent. Revenue follows the actual payment time and never the time a shift closes. |
| BR-567, BR-581 | Consistent. A paused branch refuses new items but still accepts payment for existing orders. |
| Offline removal, BR-582 | Consistent. Paper replaces the device while the connection is down. Nothing is stored for later sending. |

## Confirmed review decisions

Each case keeps the options that were considered. The exact rules are in the BRD.

### A6-R01 · Which shift receives a late cash payment? (BR-574, BR-582)

Nam takes 60,000 VND in cash at 19:20 during an outage. Hà enters the order at 20:15 in Hà's own shift. Nam's drawer shows 60,000 too much and Hà's shows 60,000 too little.

- **A.** Accept both differences and explain them in the reason.
- **B.** The late entry names the cashier who took the money and counts in that person's shift. If the shift is already closed, recalculate its difference and send it for review again.
- **C.** Only the cashier who took the money may enter it.

Confirmed: **B** (BR-586). It amends the shift row of BR-582.

### A6-R02 · Who refunds an order already paid? (BR-567, BR-570–BR-571)

Takeaway guests pay first, so a wrong drink often needs a refund. BR-571 makes refunds sensitive, but no role or option covers them.

- **A.** Any cashier refunds alone.
- **B.** The cashier requests a refund with a reason and a holder of a new refund approval option approves it. Cash leaves the requester's open shift. The original payment stays in the history.
- **C.** Only Accountant refunds.

Confirmed: **B** (BR-587). M20 defines partial refunds and transfers back to the guest.

### A6-R03 · How does a new branch get its approvers? (BR-516, BR-558, BR-584)

Assigning Branch Manager grants no approval option. A new branch can open with nobody able to approve a cancellation, a shift difference or a refund.

- **A.** Leave it to the warning in BR-584.
- **B.** When assigning Branch Manager, suggest a set of options for item cancellation, shift differences and refunds. Organization Admin confirms or removes each one. The setup checklist also shows a branch without an approver.
- **C.** Include these options in Branch Manager automatically.

Confirmed: **B** (BR-588). Granting stays deliberate, as BR-516 requires.

## Carry forward to later topics

| Topic | Decision needed |
|---|---|
| M13 | Discounts, free items and changing an item after it is sent. |
| M20 | Partial refunds, wrong payment method and transfers not received. |
| M22 | Printed or exported shift reports. |
| M25–M27 | Stock effect of an item cancelled after preparation. |
| Finance | Accounting period locks and turning approved cash movements into expenses. |

## Proposed acceptance cases

| Requirements | Scenario and expected outcome |
|---|---|
| BR-567, BR-570 | A takeaway order is unpaid. Its items never reach the preparation list. |
| BR-572–BR-573 | Nam opens a second shift while the first is open. The request is refused. |
| BR-574 | The expected amount is requested through the API before the count is submitted. The server does not return it. |
| BR-581 | An added item is sent to a paused branch by a direct API call. The server refuses it. |
| BR-582 | A late entry is dated three days ago. It is refused. |
