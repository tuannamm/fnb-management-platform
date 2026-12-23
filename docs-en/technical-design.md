# Technical design · Build stage 1

[Reading map](README.md) · [BRD](BRD.md) · [Release scope](release-scope.md) · [Applications](product-architecture.md)

This document records technical choices. It adds no business requirement, and the BRD always takes precedence. Decisions here carry T identifiers and are not counted among the BR decisions. Nothing has been built or tested.

| Topic | Question | Status |
|---|---|---|
| T1-Q01 | Which technology does build stage 1 use? | Confirmed |
| T1-Q02 | How does the architecture protect data and permissions? | Open |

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

## T1-Q02 — Data protection and permissions · Open

The options below are proposals and are not confirmed.

| Code | Question | A | B | C |
|---|---|---|---|---|
| T1-Q02.1 | How are organizations isolated? (BR-04) | A filter in code only | Each transaction states its organization, and PostgreSQL row-level security rejects other rows. The application account cannot bypass it. Platform staff use a separate connection | A separate schema for each organization |
| T1-Q02.2 | Where are permissions checked? (BR-471–BR-472) | In each function | One shared check reads the current roles and scopes from the database on every request, then queries return only rows in scope | Permissions are stored in the sign-in token |
| T1-Q02.3 | How is user information encrypted? (BR-427) | Disk encryption only | Disk encryption plus encryption of each personal field. Keys stay outside the database and its backups. Phone, email and username have a keyed fingerprint for exact lookup | Encrypt every field in every table |
| T1-Q02.4 | How are logs protected? (BR-614–BR-615) | A normal log table | The entry is saved in the same transaction as the change. The application account can only add and read entries. A separate account deletes them when their period ends | A separate log service |
| T1-Q02.5 | How are repeated submissions handled? (BR-462, BR-676) | Disable the button | The client sends one identifier for each action. The database keeps it unique and returns the first result | Compare the content of recent requests |
| T1-Q02.6 | How are backups made? (BR-608, BR-628–BR-630) | One copy each night | Continuous copies of database changes plus a full copy each day, encrypted at another provider or location, kept for 30 days and restored as a test every 90 days | A standby server only |
