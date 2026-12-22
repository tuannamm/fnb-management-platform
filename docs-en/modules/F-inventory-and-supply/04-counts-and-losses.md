# F.4 — Counts and losses

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [F.1](01-materials.md) · [F.2](02-recipes-and-stock-deduction.md) · [F.3](03-purchases-and-replenishment.md)

F.4 covers the counting side of M27. It does not reopen who may count (BR-504), the option to approve stock discrepancies (BR-516), losses from cancelled items (BR-739), negative stock during sales (BR-740) or transfer differences (BR-750).

| Topic | Question | Status |
|---|---|---|
| F4-Q01 | How does the café find and explain missing goods? | Open |

## F4-Q01 — Counts and losses · Open

The options below are proposals. Nothing here is a confirmed requirement. The proposal places this work in build stage 2.

| Code | Question | A | B | C |
|---|---|---|---|---|
| F4-Q01.1 | What is counted, and when? | Everything, once a month | All or selected goods at any time, with suggested goods | A schedule that creates counts automatically |
| F4-Q01.2 | Does the counter see the system quantity? | Yes, while counting | Only after submitting the count | Each warehouse chooses |
| F4-Q01.3 | Can sales continue during a count? | No, selling stops | Yes, each good is compared with the record at the moment it was counted | Counting is allowed only after closing |
| F4-Q01.4 | When does a difference change stock? | At once, without approval | After another person approves it | At once below a limit, with approval above it |
| F4-Q01.5 | How are spoiled or spilled goods recorded? | They are only found by counting | A loss record with a reason from a fixed list | Not recorded |
| F4-Q01.6 | Does a loss record need approval? | Yes, before stock changes | Stock falls at once and an approver reviews it later | No review |
| F4-Q01.7 | How is the use of goods without a recipe found, such as napkins? | An issue document for every use | Marked goods treat the difference at a count as normal use | They are not tracked |
| F4-Q01.8 | What does the usage report show? | The current balance only | Expected and counted quantities between two counts, with the unexplained difference | The cause of each difference, found automatically |

**Enhance** · Scheduled counts, approval by value, barcode scanning, counting by storage area and automatic alerts for unusual losses.
