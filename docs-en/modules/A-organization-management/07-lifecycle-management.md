# A.7 — Lifecycle management

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.7 decides how units, organizations and data end or come back. It does not reopen deletion of unused drafts (BR-26, BR-44, BR-58, BR-78), resolving balances before archiving a warehouse (BR-78), ending employment (BR-267) or short pauses (BR-580). Moving a branch to another brand (BR-41) and transferring ownership (A1-Q11) remain Enhance.

| Topic | Question | Status |
|---|---|---|
| A7-Q01 | How do branches and brands close, get archived and reopen? | Confirmed · BR-589–BR-595 |
| A7-Q02 | How is an organization suspended, closed or restored? | Open |
| A7-Q03 | How long is data kept, and when is it deleted? | Planned |

## A7-Q01 — Closing and archiving units · **V1 + Enhance**

### A7-Q01.1 — What state suits a long closure?

**B.** Use a long pause with an expected reopening date. Staff, roles, settings and stock stay in place. Do not send the reminder in BR-583 before the expected date. Archive only a branch that stops doing business.

> **V1**

### A7-Q01.2 — What must be settled before a branch is archived?

**B.** Block archiving until the work below is settled, and show each remaining entry with its responsible role. For closing only, V1 allows the branch to transfer stock out to the warehouse that supplies it, or to another warehouse of the same organization when none does. This amends BR-75. Archive the branch's own warehouse under BR-78 once it is empty.

| Remaining work | How it is settled |
|---|---|
| Unpaid orders | Collect payment or cancel with approval |
| Open shifts | Count the cash and close |
| Differences, refunds and other pending approvals | Approve or refuse |
| Branch stock | Transfer it out or record an approved loss |
| Transfers in transit | Receive or return |

> **V1**

### A7-Q01.3 — Who may archive a branch?

**B.** Only Organization Admin archives a branch, with separate verification and a reason. Brand Admin and Branch Manager may request it and settle remaining work within their rights. Notify all administrators of the organization.

> **V1** · One branch at a time · **Enhance** · scheduled and bulk archiving

### A7-Q01.4 — What happens to staff rights at that branch?

**B.** End roles and options scoped only to that branch on the archive date. Keep other assignments, wider roles and employment. Remind HR about employees left without an assignment.

> **V1**

### A7-Q01.5 — Who sees data from an archived branch?

**B.** Roles with brand or organization scope may view it read-only within their existing rights. Reports for earlier periods still include the branch. New orders, stock movements and settings are refused. A correction to an earlier record follows the rules of its own module.

> **V1**

### A7-Q01.6 — How does an archived branch reopen?

**B.** Organization Admin returns it to draft with the same code and history. It must pass the setup checklist, receive new role grants and be activated again. Never restore former roles or options automatically (BR-496).

> **V1**

### A7-Q01.7 — How is a brand archived?

**B.** Organization Admin archives a brand only after all its branches are archived. The brand's menu, items and prices become read-only. End roles scoped only to that brand.

> **V1** · After all branches are archived · **Enhance** · moving branches to another brand (BR-41)

## A7-Q02 — Suspending and closing an organization · Open

The options below are proposals. Nothing here is a confirmed requirement. Service plans and fees belong to M50. This topic only decides what happens to access and data.

| Code | Question | A | B | C |
|---|---|---|---|---|
| A7-Q02.1 | When may the platform suspend an organization? | Whenever a Platform Admin decides | At its own request, for overdue fees, a breach of terms or a security incident, with a recorded reason | Never |
| A7-Q02.2 | How does suspension for overdue fees proceed? | Immediate full block | Notice for 7 days, then read-only with export still available | Reminders only |
| A7-Q02.3 | What happens in a security incident? | The same 7-day notice | Immediate block of the affected accounts or scope, wider only when needed | The whole organization is always blocked |
| A7-Q02.4 | Who may close an organization? | One Organization Admin | Organization Admin requests and the owner contact confirms | The platform on request by email |
| A7-Q02.5 | What must be done before closing? | Nothing | All branches archived and a full export offered | All service fees paid first |
| A7-Q02.6 | Is there a waiting period? | No, closing is final at once | 30 days read-only, during which closing can be cancelled | One year |
| A7-Q02.7 | What happens to staff accounts? | Accounts are deleted | Membership ends, while personal accounts and work elsewhere stay | Access continues |

**Enhance** · Automatic reminders by plan, partial suspension by module, transfer of an organization to a new owner and moving data directly to another provider.
