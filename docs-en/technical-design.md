# Technical design · Build stage 1

[Reading map](README.md) · [BRD](BRD.md) · [Release scope](release-scope.md) · [Applications](product-architecture.md)

This document records technical choices. It adds no business requirement, and the BRD always takes precedence. Decisions here carry T identifiers and are not counted among the BR decisions. Nothing has been built or tested.

| Topic | Question | Status |
|---|---|---|
| T1-Q01 | Which technology does build stage 1 use? | Confirmed |
| T1-Q02 | How does the architecture protect data and permissions? | Confirmed |
| T1-Q03 | How is the data for selling organized? | Confirmed |
| T1-Q04 | How is stage 1 built? | Confirmed |
| T1-Q05 | [How is the source code organized?](code-structure.md) | Confirmed |
| T1-Q06 | [How is the database organized?](database-design.md) | Confirmed |
| T1-Q07 | [How is the code tested?](tests/README.md) | Confirmed |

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

## T1-Q03 — Data model for selling (confirmed)

### T1-Q03.1 — Order lines (BR-552, BR-650, BR-675)

A line stores the item name, size, chosen options, prices and its share of a discount at the time of adding, with links to the item, size and options for reports. A later change of name or price never changes the line. A line never stores a cost price.

### T1-Q03.2 — Changes to an order (BR-671, BR-674, BR-691)

The order table holds the current order with a version number that rises with every change. A separate history receives one entry for each change, with the person, time, reason and approver, and entries are never changed. A change or payment names the version that the person saw, and the server refuses it when a newer version exists.

### T1-Q03.3 — Money (BR-700, BR-704–BR-706, BR-728)

Each payment, payment part, refund and correction is its own row with a positive whole amount and a kind. A refund or correction links to the earlier row. Nothing is edited or deleted. The state of the order, such as partly refunded, is calculated from these rows. This is not an accounting ledger. Formal books stay in accounting software through the CSV files (BR-727).

### T1-Q03.4 — Shift cash (BR-574, BR-577, BR-586)

Calculate the expected cash from the opening cash, cash payments, cash refunds and cash movements of the shift. Closing stores the counted amount, the expected amount and the difference. A late entry or a corrected payment method adds a new calculation and keeps the earlier one, and the difference is reviewed again.

### T1-Q03.5 — Prices (BR-545–BR-555, BR-647)

Brand prices and own branch prices are separate rows for each size or option, with the proposer, approver, state and start time. An approved row is never changed. A new price ends the earlier row, and removing an own price returns the branch to the brand price. An approver sees when the current price has changed since the proposal (BR-554).

### T1-Q03.6 — Identifiers (BR-639, BR-672)

Every row has an internal random identifier that is ordered by time (UUID version 7). People see the permanent order code, which is unique in the organization, and the short daily number. The daily number is given out by one counter for each branch and business day, inside the transaction that creates the order, so two orders never share a number.

### T1-Q03.7 — Time (BR-37, BR-556, BR-582)

Store the exact time in UTC. Store the business day as a date on each order, payment, refund and shift, calculated once from the cutoff in force. A late entry stores both the actual time and the entry time. Reports read the stored business day and never calculate it again.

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

## T1-Q04 — Building stage 1 (confirmed)

| Code | Topic | Decision |
|---|---|---|
| T1-Q04.1 | Order of work | Ten parts in the order below. Each part runs from the screen to the database |
| T1-Q04.2 | Done | Every BR of the part has an automated test, the isolation and permission tests pass, the screens work at 390, 1024 and 1440 px, and the product owner has tried the part and agrees |
| T1-Q04.3 | Agents | A coordinating agent splits a part into small tasks. Each task has its own branch, and another agent reviews it before it is merged. At most three tasks run at the same time |
| T1-Q04.4 | Screens | The product owner approves a mockup before each part with new screens. The existing Platform and sales mockups are the starting point. Part 0 needs no mockup |
| T1-Q04.5 | E-invoices (BR-707–BR-712) | Built last among the functions, behind a clear boundary. Questions to the tax adviser and the provider are sent before coding reaches part 8, as early as possible |
| T1-Q04.6 | Detailed requirements | A common SRS first, then one SRS for each build part, approved before coding that part. The BRs of a part are cleaned at the same time ([SRS](srs/00-common.md)) |
| T1-Q04.7 | Tests first | TDD for all code. The test cases of a part are written with its SRS, and tests exist and fail before the code (T1-Q07) |

A part starts only after the product owner has accepted the parts that it needs. Work on a part uses invented data only. Real customer data waits for part 9 and the launch conditions in the [BRD](BRD.md).

| Part | Content | What can be tried afterwards |
|---|---|---|
| 0 | Repository, automated checks, database with isolation, permission check, logs, frame of both applications | An empty application runs and every check passes |
| 1a | Platform staff, organization, first administrator, sign-in, MFA, recovery | Platform Admin creates a café and its administrator signs in |
| 1b | Members, employee records, staff invitations, roles, options | The administrator invites staff with roles |
| 2 | Brand, branch, opening hours, tables, setup checklist | A branch goes from draft to active |
| 3 | Items, sizes, options, prices with approval | A menu with approved prices |
| 4 | Orders and preparation list | Staff order at a table and the kitchen marks items done |
| 5 | Shifts, payments, QR code, receipts | A cashier opens a shift, collects money and closes |
| 6 | Cancellations, discounts, refunds, shift differences, late entries, notifications | A manager approves from the notification list |
| 7 | Daily, item and reason reports, daily summary | The owner sees the figures of the day |
| 8 | Legal entity, tax settings, e-invoices | A paid order creates one invoice |
| 9 | Backups, test restore, security review, load test, incident duties | The system is ready for a real café |
