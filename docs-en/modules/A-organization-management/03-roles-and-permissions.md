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

## A3-Q04 — Role assignment, revocation and conflicts · **V1 + Enhance**

### A3-Q04.1 — Who grants business roles to others?

**A.** Only Organization Admin assigns or revokes business roles in the organization. Inviting staff under BR-487 does not grant role administration.

> **V1** · Admin only · **Enhance** · delegated role management

### A3-Q04.2 — May Organization Admin self-assign?

**C.** Reauthenticate for ordinary roles and log the change. Sensitive roles require another eligible administrator’s approval. Only a sole administrator may use the exception with MFA, a reason, audit and a security notification. Removing or suspending peers to bypass review is prohibited. Neither self-delegation nor bypassing transaction approvals is permitted.

> **V1**

### A3-Q04.3 — What if the same active assignment already exists?

**B.** Keep it and its delegations, report the duplicate and create no new assignment. Allow distinct overlapping scopes with a warning. Regranting a revoked role creates a new historical entry.

> **V1**

### A3-Q04.4 — How does a transfer affect scope?

**C.** End the old assignment and activate the new one at the same effective time. Preserve history and revoke old dependent delegations. Review any new delegation separately. Concurrent work requires an additional assignment.

> **V1**

### A3-Q04.5 — What if rights remain after revocation?

**B.** Show which assignment ended and which rights remain, identifying independent sources only within the operator’s visibility. Do not remove other grants automatically.

> **V1** · Remaining grants · **Enhance** · bulk impact preview

### A3-Q04.6 — What takes precedence in an emergency?

**B.** A suspension blocks every grant within its target. Check platform account lock, organization membership suspension, scoped suspension and assignment suspension before remaining grants. Suspending one assignment only blocks that source. Preserve unaffected scopes and organizations.

> **V1**

### A3-Q04.7 — How is a suspension lifted?

**B.** Remove only that restriction. Recheck membership, employment, assignments, delegations, validity and all remaining suspensions. Never revive revoked or ended grants. Audit grants, changes, revocations, suspensions and restoration.

> **V1**

### A3-Q04.8 — Can a creator approve their own transaction?

**B.** Use fixed rules per workflow. Where independent review is required, block self-approval across roles and require another eligible approver before completion. Each module specifies the affected transactions.

> **V1** · Fixed rules · **Enhance** · configurable approval chains

```text
Active → Suspended → Recheck → Active if eligible
Active → Revoked or Ended → New assignment required
```

**Enhance** · Temporary substitutes, automated expiry of temporary grants, periodic reviews and customized conflicts. Existing assignment validity checks remain V1.

## A3-Q05 — Default permission matrix · **V1 + Enhance**

### A3-Q05.1 — Which employee details may Organization Admin see for account management?

**A.** Show name, employee code if present, unit, account and activation status, roles, scopes and masked login identifiers. No automatic access to detailed HR, home address, full citizen ID, bank or salary data.

> **V1**

### A3-Q05.2 — Who manages individual branch hours?

**B.** Branch Manager edits hours and can pause service locally. Brand Admin can view hours and operating status within scope. Managing location records is separate under BR-487.

> **V1** · Local hours · **Enhance** · bulk schedules

### A3-Q05.3 — What staff details does Branch Manager see?

**B.** Show the local roster, employee codes, job titles and work contacts. Never substitute private contacts for missing work contacts. No HR record edits or payroll changes by default.

> **V1**

### A3-Q05.4 — Which contacts may HR see?

**B.** Show full work contacts and mask private contacts. No default full citizen ID, bank or salary access. Entering invitation details grants no right to read them back in full.

> **V1** · Masked private contacts · **Enhance** · purpose-specific full access

### A3-Q05.5 — Who handles an unavailable item at one branch?

**B.** Branch Manager may pause and resume local availability without changing the shared menu or overriding a higher-level discontinuation. Product Manager manages the menu within scope.

> **V1**

### A3-Q05.6 — What may Product Manager do with discontinued items?

**B.** Create, edit and archive products within scope. No permanent deletion, cost visibility or automatic price approval. Resolve pricing and recipes in the relevant modules.

> **V1** · Archive · **Enhance** · draft deletion and versioning

### A3-Q05.7 — May Warehouse Manager record movements directly?

**B.** Allow receipts, issues and counts at assigned warehouses without also assigning Inventory Staff. Discrepancy approval remains a separate action.

> **V1**

### A3-Q05.8 — What can Inventory Staff look up?

**B.** Allow stock quantities and movement history within assigned warehouses. Exclude cost and purchase prices. Quantity visibility does not grant inventory valuation access.

> **V1**

### A3-Q05.9 — What may Accountant export?

**B.** Allow scoped reconciliation files for receipts, expenses, balances and reconciliation using permitted fields. Check export separately from viewing. Exclude employee profiles, citizen IDs, logins and full customer lists. Payroll is pending.

> **V1**

### A3-Q05.10 — What may Report Viewer do?

**A.** Filter and view permitted aggregates on screen only. No default file export or access to source documents. Other role permissions retain their own scopes.

> **V1** · On-screen totals · **Enhance** · approved export templates

### V1 · Default access by role

| Role | Default | Additional condition or exclusion |
|---|---|---|
| Organization Admin | Structure, legal entities, accounts, roles, security | Separate business roles for operations |
| Brand Admin | Manage assigned brands, view branch hours and products | Branch creation and location management need BR-487 delegation |
| Branch Manager | Local hours, roster, item availability, supply requests | No role assignment or warehouse access by inference |
| HR | Staff records and assignments | Invitations require delegation |
| Product Manager | Products, variants and menus | No permanent deletion or automatic price approval |
| Warehouse Manager | Supply requests and stock operations | Approval is separate |
| Inventory Staff | Quantities, movements and counts | No costs or self-approval of discrepancies |
| Accountant | Financial entries, reconciliation and scoped exports | No blanket personal data export |
| Report Viewer | Filtered aggregates | No export or source documents |

Self-service under BR-479 remains separate. Apply BR-481–BR-489 on every request. **Enhance** · Custom role and field templates, permission comparison, previews and bulk assignment.

## A3-Q06 — Sensitive data access and step-up authentication · Open

Which actions require fresh verification? Define masking, context changes and expiry without widening access.
