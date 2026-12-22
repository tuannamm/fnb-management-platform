# A.6 — Branch operations

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.6 defines how one branch runs a working day with the V1 sales scope in BR-564. Order, payment and shift details belong to M13, M20 and M22. A.6 does not reopen the business-day cutoff (BR-37), local hours (BR-499) or pausing an item (BR-502).

| Topic | Question | Status |
|---|---|---|
| A6-Q01 | Who takes orders and payments, and how does an order move through the branch? | Open |
| A6-Q02 | How do sales shifts open, close and account for cash? | Planned |
| A6-Q03 | What happens when a branch pauses, closes early or loses its connection? | Planned |

## A6-Q01 — Sales roles and service flow · Open

The options below are proposals. Nothing here is a confirmed requirement.

| Code | Question | A | B | C |
|---|---|---|---|---|
| A6-Q01.1 | May Cashier create orders? | No, payment only | Yes, creates orders and takes payment | Yes, and approves cancellations |
| A6-Q01.2 | Which orders do Service Staff see? | Only their own | All open orders at the branch | All orders and branch revenue |
| A6-Q01.3 | When does the guest pay? | Always before preparation | By service mode: after for dine-in, before for takeaway | Staff decide per order |
| A6-Q01.4 | How does the preparation area know what to make? | By voice or paper | A shared list of items to make on a web screen | Kitchen display with stations and printing |
| A6-Q01.5 | How are tables handled in V1? | A note on the order | A simple table list per branch | A floor plan with reservations |
| A6-Q01.6 | Who may cancel an item? | Anyone, at any time | The creator before it is sent, then a holder of the cancellation approval option with a reason | Nobody after it is sent |
| A6-Q01.7 | Is taking payment a sensitive permission under BR-508? | Yes, in full | No for normal payment, yes for refunds and cancelling a paid order | No control at all |

**Enhance** · Kitchen display and printing, floor plan and reservations, splitting and merging orders, and fast switching between staff on one device.
