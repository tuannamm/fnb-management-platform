# A.3 — Roles and permissions

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

## A3-Q01 — Role and permission model · **V1 + Enhance**

### A3-Q01.1 — Does ownership imply administration?

**B.** Owner and Organization Admin are independent. A person may hold both. Ownership alone grants no access.

> **V1**

### A3-Q01.2 — How many administrators can an organization have?

**B.** Platform Admin provisions the first Organization Admin. The organization may appoint more. A backup is recommended but optional.

> **V1**

### A3-Q01.3 — Who may appoint another administrator?

**B.** Any active Organization Admin may appoint a member of the same organization after reauthentication. Check required MFA and eligibility before activation. Notify and log the change.

> **V1** · Reauthentication · **Enhance** · two-person approval

### A3-Q01.4 — When may the last administrator voluntarily step down?

**A.** Block ordinary departure or removal until an eligible replacement is active. A pending invitation is insufficient.

> **V1**

### A3-Q01.5 — What if the only administrator is compromised or locked out?

**C.** Allow immediate emergency suspension even for the last administrator. Support exceptional recovery through the platform with verification of authority and an audit trail. This does not authorize Platform Admin to create regular staff accounts.

> **V1**

### A3-Q01.6 — How are permissions granted?

**B.** Assign platform-defined roles with explicit scope to organization memberships. Use standard permissions. Defer custom roles, cloning, direct individual exceptions, complex inheritance, automated rules, industry templates and copying across organizations.

> **V1** · Predefined scoped roles · **Enhance** · custom roles and individual overrides

### A3-Q01.7 — Does changing a job title grant privileges?

**B.** Assign roles separately from job titles. Changing a title grants no additional permissions. Reevaluate rights dependent on former assignments.

> **V1** · Separate role assignment · **Enhance** · title-based suggestions

### A3-Q01.8 — How do concurrent roles interact?

**B.** Evaluate each active assignment with its own scope in the selected organization. Combine only valid grants for the requested action and resource. Never combine one role’s permissions with another role’s scope.

> **V1** · Scoped concurrent roles · **Enhance** · effective access preview

### A3-Q01.9 — What makes an app accessible?

**B.** Show and allow an app when at least one function is usable in the current context. Validate the action and data scope on every request, including direct links and API calls.

> **V1**

```text
Hà · Mây Coffee
├── HR · CN01
└── Warehouse Manager · K02 (CN02)
```

## A3-Q02 — Default role catalog · **V1 + Enhance**

Platform Admin uses a separate privileged account. Owner describes ownership. Neither is an organization role. One member can hold several assignments. Each retains its scope (BR-471).

| Role | Scope options |
|---|---|
| Organization Admin | Organization |
| Brand Admin | Brand |
| Branch Manager | Branch |
| HR | Organization, Brand, Branch |
| Product Manager | Organization, Brand, Branch |
| Warehouse Manager | Warehouse |
| Inventory Staff | Warehouse |
| Accountant | Organization, Brand, Branch |
| Report Viewer | Organization, Brand, Branch, Warehouse |

### A3-Q02.1 — Does Organization Admin have all business permissions?

**B.** Organization Admin manages settings, structure, accounts, role assignments and security. Other business functions require additional roles. Do not automatically grant payroll, full citizen ID or all reports.

> **V1**

### A3-Q02.2 — How are brands and branches managed?

**B.** Separate Brand Admin and Branch Manager. Brand Admin manages assigned brands and needs explicit delegation for branch creation and location management. Branch Manager operates assigned branches and can request supplies. Only Organization Admin creates new brands after initial setup.

> **V1** · Brand and branch roles · **Enhance** · Regional Manager

### A3-Q02.3 — Can HR invite employees by default?

**B.** HR manages employee records and assignments. Account provisioning, invitations and resends require explicit delegation within scope. HR cannot grant itself administrative privileges.

> **V1** · HR with scoped delegation · **Enhance** · HR Manager and Payroll Officer

### A3-Q02.4 — Who manages warehouses and records movements?

**B.** Separate Warehouse Manager and Inventory Staff. Managers handle supply requests and warehouse operations within assigned warehouses. Staff record receipts, issues and counts there. Recording a discrepancy does not authorize its approval.

> **V1** · Warehouse manager and staff · **Enhance** · purchasing, audit and dedicated approval roles

### A3-Q02.5 — Who manages products and menus?

**B.** Assign Product Manager separately for product categories, products, variants, modifiers, combos and menus. Price approval, costs and recipes require separate decisions in the relevant modules.

> **V1** · Product Manager · **Enhance** · separate pricing, menu and recipe roles

### A3-Q02.6 — Who handles accounting and reporting?

**B.** Separate Accountant for receipts, expenses, balances and reconciliation from Report Viewer for permitted aggregate reports. Viewing does not grant export or detailed personal data access. Creating an expense does not grant approval.

> **V1** · Accounting and reporting · **Enhance** · Finance Manager and specialized report roles

### A3-Q02.7 — Is an Employee role required for personal functions?

**B.** Provide limited self-service for an active membership with a valid employee relationship. Restrict access to the employee’s own eligible data without a separate Employee role. Attendance, payroll and leave remain subject to workforce scope decisions.

> **V1**

### A3-Q02.8 — When can a predefined role be assigned?

**B.** Only allow assignment when at least one usable function is available in the intended scope. A catalog entry does not activate an unavailable module.

> **V1**

```text
Mây Coffee
├── Nam · Organization Admin + Branch Manager (CN01) + Report Viewer
├── Hà · Inventory Staff (K01)
└── Lan · Branch Manager (CN02)
```

**Enhance** · Marketing Manager, Production Manager, Franchise Manager and Auditor depend on separate workflows.

## A3-Q03 — Permissions and data scope · **V1 + Enhance**

### A3-Q03.1 — What defines a permission?

**B.** Define permissions by resource and action, reusable across apps, screens and APIs. Technical identifiers are illustrative.

> **V1**

### A3-Q03.2 — Are create, update and delete independent?

**B.** Check each separately and enforce lifecycle and business constraints even when permission exists.

> **V1**

### A3-Q03.3 — Which actions require separate permissions?

**C.** Define only applicable actions. Separate view, create, update, delete, archive, approve, reject, cancel and export. Define specialized actions in the relevant module.

> **V1** · Separate actions · **Enhance** · configurable approval thresholds and levels

### A3-Q03.4 — Does brand scope include new branches?

**A.** Apply a brand assignment to relevant data of current and future branches in that brand within the role’s permissions. Use branch assignments for a fixed subset. Never infer warehouse operations from branch or brand scope.

> **V1** · Brand inheritance · **Enhance** · custom scope exceptions

### A3-Q03.5 — What can a supplied branch see?

**B.** A branch sees its own supply requests and status. Warehouse operations require the appropriate warehouse scope. Supply links alone grant neither full stock visibility nor authority to dispatch.

> **V1**

### A3-Q03.6 — Does viewing a profile expose every field?

**B.** Use predefined groups for basic, contact, identity, banking and compensation data. Hide, mask or reveal fields according to permission and scope. Check full access separately, including applicable step-up and audit rules. BR-427 still applies.

> **V1** · Fixed field groups · **Enhance** · custom groups and masking

### A3-Q03.7 — How is delegation represented?

**B.** Only Organization Admin may grant or revoke predefined options on a specific role assignment. HR may be delegated staff account creation and invitations including resends. Brand Admin has separate options for branch creation and location management. Limit to assignment scope. Forbid self-delegation and onward delegation. Revoke dependent options with their assignment. Log actor, recipient, scope and time.

> **V1** · Assignment-bound delegation · **Enhance** · temporary delegation and automatic expiry

### A3-Q03.8 — When is data scope applied?

**A.** Restrict records before counting, aggregation and pagination in lists, search, filters, dashboards, reports, exports and APIs.

> **V1**

### A3-Q03.9 — Who authorizes transfers between scopes?

**B.** Check authority to transfer at the source and receive at the destination at the relevant steps. Different people may perform them. Each module decides whether one authorized person may perform both.

> **V1**

```text
Hà · Mây Coffee
├── HR · CN01 · Invitations delegated
└── HR · CN02 · No invitation delegation
```

**Enhance** · Bulk assignment simulation and complex conditional policies.

## A3-Q04 — Role assignment, revocation and conflicts · Open

Who grants roles, how should sensitive self-assignment work, and what takes precedence during suspension and restoration?
