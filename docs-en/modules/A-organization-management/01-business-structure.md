# A.1 — Business structure and ownership

## A1-Q01 — Accounts and organizations (confirmed)

### A1-Q01.1 — Can one account own and join multiple independent organizations?

**B. Yes.** Each organization assigns roles independently. A role in one organization grants no access to another.

### A1-Q01.2 — Who creates business accounts?

Business users cannot self-register. Platform Admin creates only Organization Admin accounts for businesses. Each Organization Admin creates staff accounts for their own organization.

Creating an organization is covered by A1-Q02.3. Whether the Organization Admin and Owner roles coincide remains open. Customer membership enrollment is a separate process.

### A1-Q01.3 — Can an owner of one organization work as an employee of another?

**A. Yes.** The same account can hold both roles independently.

For example, Nam owns Mây Coffee, co-owns Bếp Nhà with Minh and works at Lá Tea. One login lets Nam work across all three. Minh’s access to Bếp Nhà gives him no access to Mây Coffee. Nam has only his assigned staff permissions at Lá Tea.

## A1-Q02 — Tenant and organization (confirmed)

### A1-Q02.1 — How many organizations belong to a tenant?

**A.** One tenant corresponds to exactly one organization and vice versa. The organization defines the data boundary and may manage multiple brands and branches.

### A1-Q02.2 — Does an organization have to be an incorporated company?

**B. No.** The platform supports individual operators, household businesses, companies and other business organizations.

### A1-Q02.3 — Must the first brand and branch be created during setup?

**C.** Platform Admin can create an empty organization or set up its first brand and branch at the same time.

### A1-Q02.4 — Do organizations with the same owner share data automatically?

**B. No.** Data stays separate by default. Sharing requires explicit permission. For example, owning both Mây Coffee and Bếp Nhà does not give staff at one business access to the other’s sales.

## A1-Q03 — Organizations and legal entities (confirmed)

[Glossary](../../glossary.md) · [BRD](../../BRD.md)

### A1-Q03.1 — How many legal entities can an organization manage?

**B.** An organization may manage multiple legal entities. A branch has at most one primary legal entity at any given time.

### A1-Q03.2 — Is a legal entity required at setup?

**B.** Setup can proceed without a legal entity. Require missing information when an operation depends on it.

### A1-Q03.3 — Who can create and manage legal entities?

**B.** Only the Organization Admin of the relevant organization can create and manage these records. Platform Admin, Owner or reporting permissions alone do not grant this authority.

### A1-Q03.4 — How does a branch select its primary legal entity?

**D.** The organization provides the default. A brand may override it. An authorized branch override takes precedence over both. Selecting an existing entity is distinct from editing its record.

### A1-Q03.5 — Can an operating branch change its primary legal entity?

**C.** Changes require approval, support scheduled activation and preserve historical transactions and invoices under their original entity.

### A1-Q03.6 — Can access and reporting be scoped by legal entity?

**B.** Support both entity-scoped permissions and reports. Report access follows the viewer’s authorized scope.

### A1-Q03.7 — How are supporting documents and permits managed?

**C.** Manage documents, validity periods, version history and expiry alerts for each legal entity.
