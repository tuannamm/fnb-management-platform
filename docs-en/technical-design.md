# Technical design · Build stage 1

[Reading map](README.md) · [BRD](BRD.md) · [Release scope](release-scope.md) · [Applications](product-architecture.md)

This document records technical choices. It adds no business requirement, and the BRD always takes precedence. Decisions here carry T identifiers and are not counted among the BR decisions. Nothing has been built or tested.

| Topic | Question | Status |
|---|---|---|
| T1-Q01 | Which technology does build stage 1 use? | Confirmed |
| T1-Q02 | How does the architecture protect data and permissions? | Confirmed |
| T1-Q03 | How is the data for selling organized? | Open |

## Assumptions

The product owner builds the product mainly with AI agents. The points below are not known yet.

| Unknown | Assumption | Needed by |
|---|---|---|
| Server location | In Vietnam | Before real customer data |
| Budget | The lowest cost that still meets the limits of 15 minutes of data loss and 4 hours of recovery (BR-628–BR-629) | Choosing a provider |
| Trial date and first café | No date. The trial starts when stage 1 passes all checks | When a café agrees |

## T1-Q01 — Technology for stage 1 (confirmed)

| Code | Topic | Decision |
|---|---|---|
| T1-Q01.1 | Language and framework | Go with Gin for the server. React and TypeScript for the two web applications (PA-Q02) |
| T1-Q01.2 | Server structure | One modular monolith, not microservices |
| T1-Q01.3 | Database | One shared PostgreSQL. Organizations are isolated both in code and in the database (BR-04) |
| T1-Q01.4 | Sign-in and MFA | Specialized Go libraries for password hashing, TOTP and passkeys. Sessions live in PostgreSQL. Invitation, activation and recovery are written for the BR rules and need a separate security review before real users |
| T1-Q01.5 | Hosting | A provider in Vietnam, packaged with Docker so that it can move. Counsel confirms the rules on personal data. Providers and prices have not been compared |
| T1-Q01.6 | Source code | In the same repository as this documentation |
| T1-Q01.7 | Database queries | SQL files with sqlc and pgx |
| T1-Q01.8 | API contract | One OpenAPI file that generates code for Go and TypeScript |
| T1-Q01.9 | Background work | River on PostgreSQL. Work such as sending an invoice is saved in the same transaction as the payment |
| T1-Q01.10 | Growth | The path and load test below |

### Rules checked automatically

- Each module has three fixed layers: request handling, business rules and data. A module owns its tables, and other modules use its public functions and never its tables.
- Dependencies between modules follow a declared direction. Payments may call orders, but orders never call payments.
- Every API route declares the permission that it needs. A route without one fails the tests.
- Money is stored as whole dong and never as a decimal number.
- Every business test names the BR that it checks.
- Calls to outside services run in the background and never delay a sale.

### Growth path

| Step | Sign | Action |
|---|---|---|
| 1 | Start | One application server and one PostgreSQL |
| 2 | The application server runs short of CPU, or one failed server must not stop sales | Two or three copies behind a load balancer |
| 3 | Queries become slow | Better indexes and SQL, then a larger database server |
| 4 | Reports slow down sales | A read-only copy for reports |
| 5 | Order tables become too large | Partition tables by time |
| 6 | One part still slows down sales | Separate that part as a service |

Four rules apply from the first day: the server keeps no state of its own, every business table and its indexes start with the organization, the server pushes changes to the preparation list (BR-695), and lists use pages while reports have a limited period.

Before opening to many cafés, the system must pass a load test with 3,000 simulated users at the same time. 95% of requests are answered within 0.5 seconds, and no order is lost or duplicated.

## T1-Q02 — Data protection and permissions (confirmed)

### T1-Q02.1 — Isolation between organizations (BR-04)

Every business table carries the organization. Each transaction states its organization before the first query, and PostgreSQL row-level security rejects rows of any other one. Without a stated organization, a query returns nothing. The application account neither owns the tables nor may bypass these rules. Personal accounts and sign-in sessions belong to the platform and have their own rules, because one person may work for several organizations. Platform staff use a separate connection with its own rights (BR-534–BR-536).

Check: automated tests try to read and change data of another organization through every API route and directly in the database.

### T1-Q02.2 — Permission checks (BR-471–BR-472)

One shared check runs before every route. It reads the session, roles, scopes and options from the database on each request, so a revoked right stops working at the next request. Queries then return only rows in scope, before counting or adding totals (BR-488). The interface hides functions without rights, but only the server decides.

### T1-Q02.3 — Encryption of user information (BR-427, BR-510)

Encrypt the disk and also each personal field before it is stored. The keys stay outside the database and its backups. Each value records which key version encrypted it, so that keys can change without stopping the system. Phone, email and username also have a keyed fingerprint for sign-in, exact lookup and duplicate detection. Searching for part of a name decrypts only the staff list of one organization on the server.

Losing the keys means losing the personal data. Keep a separate copy of the keys, with access for at least two people, before real customer data is stored.

### T1-Q02.4 — Logs (BR-515, BR-613–BR-617)

Save the log entry in the same transaction as the change, so neither exists without the other. Save a refused attempt on its own. The application account can only add and read entries. A separate account, used only by the scheduled deletion, removes entries whose period has ended (BR-609, BR-616).

### T1-Q02.5 — Repeated submissions (BR-462, BR-676)

The client creates one identifier for each action and keeps it when it sends the action again. The database keeps the identifier unique within the organization and stores it with the result in the same transaction. A repeat returns the first result. The same identifier with different content is refused.

### T1-Q02.6 — Backups (BR-608, BR-628–BR-630)

Copy database changes continuously and make a full copy each day. Encrypt the copies and keep them with another provider or at another location, with separate access. Delete them after 30 days. Every 90 days, restore one as a test, apply later deletions again and record the time taken and the data recovered. Raise an alert when the latest copied change is older than 5 minutes.

## T1-Q03 — Data model for selling · Open

The options below are proposals and are not confirmed.

| Code | Question | A | B | C |
|---|---|---|---|---|
| T1-Q03.1 | What does an order line store? (BR-552, BR-650) | Only a link to the item | The name, size, options, price and discount share at the time of adding, plus a link to the item | A copy of the whole menu |
| T1-Q03.2 | How are changes to an order kept? (BR-674, BR-691) | Overwrite the order | The current order with a version number, plus a history to which entries are only added | Only a list of events, from which the order is rebuilt |
| T1-Q03.3 | How is money recorded? (BR-700, BR-704–BR-706) | A paid amount on the order | Each payment, refund and correction is its own row linked to the earlier one. Amounts are never edited or deleted | A full double-entry ledger |
| T1-Q03.4 | How is the expected cash of a shift known? (BR-574, BR-586) | A running balance changed by every sale | Calculated from the entries of the shift. Closing stores the counted and expected amounts, and a late entry adds a new calculation | Entered by the cashier |
| T1-Q03.5 | How are prices stored? (BR-545–BR-555) | One price on the item | Brand price and own branch price as separate rows with proposer, approver and start time. An old row is never changed | One complete price list for each branch |
| T1-Q03.6 | How are records and orders numbered? (BR-672) | One increasing number for everything | An internal random identifier ordered by time, a permanent order code for people, and a daily number for each branch | The daily number only |
| T1-Q03.7 | How is time stored? (BR-37, BR-556, BR-582) | Local time | The exact time in UTC, plus the business day calculated once and stored on each sale, payment and refund | The business day is calculated again for each report |

```text
Item ── Size ── Price (brand or branch)
  │
  └─ Option group ── Option

Table ── Order ── Order line ── Chosen options
           │
           ├── Order history
           ├── Payment ── Payment part (cash, transfer) ── Refund
           │                      │
           │                    Shift ── Cash movement, count
           └── E-invoice
```
