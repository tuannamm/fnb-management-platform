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

**C.** Allow immediate emergency suspension even for the last administrator. Support exceptional recovery through the platform with verification of authority and an audit trail. This does not authorize Platform Admin to create regular staff accounts. BR-526 records whom to verify and BR-622 defines the steps.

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

BR-564 adds two sales roles with branch scope: Service Staff and Cashier. BR-565–BR-571 define their rights.

### A3-Q02.1 — Does Organization Admin have all business permissions?

**B.** Organization Admin manages settings, structure, accounts, role assignments and security. Other business functions require additional roles. Do not automatically grant payroll, full citizen ID or all reports.

> **V1**

### A3-Q02.2 — How are brands and branches managed?

**B.** Separate Brand Admin and Branch Manager. Brand Admin manages assigned brands and needs explicit delegation for branch creation and location management. Branch Manager operates assigned branches and can request supplies. Only Organization Admin creates new brands after initial setup.

> **V1** · Brand and branch roles · **Enhance** · Regional Manager

### A3-Q02.3 — Can HR invite employees by default?

**B.** HR manages employee records and assignments. BR-542 decides who edits an employee working in several units. Account provisioning, invitations and resends require explicit delegation within scope. HR cannot grant itself administrative privileges.

> **V1** · HR with scoped delegation · **Enhance** · HR Manager and Payroll Officer

### A3-Q02.4 — Who manages warehouses and records movements?

**B.** Separate Warehouse Manager and Inventory Staff. Managers handle supply requests and warehouse operations within assigned warehouses. Staff record receipts, issues and counts there. Recording a discrepancy does not authorize its approval.

> **V1** · Warehouse manager and staff · **Enhance** · purchasing, audit and dedicated approval roles

### A3-Q02.5 — Who manages products and menus?

**B.** Assign Product Manager separately for product categories, products, variants, modifiers, combos and menus. BR-524 adds shared ingredients and units at organization scope. Price approval, costs and recipes require separate decisions in the relevant modules. BR-741 covers recipes.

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

**B.** A branch sees its own supply requests and status. Warehouse operations require the appropriate warehouse scope. Supply links alone grant neither full stock visibility nor authority to dispatch. BR-529 shows only available or unavailable.

> **V1**

### A3-Q03.6 — Does viewing a profile expose every field?

**B.** Use predefined groups for basic, contact, identity, banking and compensation data. Hide, mask or reveal fields according to permission and scope. Check full access separately, including applicable step-up and audit rules. BR-427 still applies.

> **V1** · Fixed field groups · **Enhance** · custom groups and masking

### A3-Q03.7 — How is delegation represented?

**B.** Only Organization Admin may grant or revoke predefined options on a specific role assignment. HR may be delegated staff account creation and invitations including resends. Brand Admin has separate options for branch creation and location management. Limit to assignment scope. Forbid self-delegation and onward delegation. Revoke dependent options with their assignment. Log actor, recipient, scope and time. BR-812 covers a changed recipient of an invitation with a role.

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

**C.** Reauthenticate for ordinary roles and log the change. Sensitive roles require another eligible administrator’s approval. Only a sole administrator may use the exception with MFA, a reason, audit and a security notification. Removing or suspending peers to bypass review is prohibited. Self-delegation is prohibited. Transaction approvals cannot be bypassed except under BR-517. BR-519 limits who may review and when the exception is available.

> **V1**

### A3-Q04.3 — What if the same active assignment already exists?

**B.** Keep it and its delegations, report the duplicate and create no new assignment. Allow distinct overlapping scopes with a warning. Regranting a revoked role creates a new historical entry.

> **V1**

### A3-Q04.4 — How does a transfer affect scope?

**C.** End the old assignment and activate the new one at the same effective time. Preserve history and revoke old dependent delegations. Review any new delegation separately. Concurrent work requires an additional assignment. BR-518 covers transfers started by HR.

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

**B.** Use fixed rules per workflow. Where independent review is required, block self-approval across roles and require another eligible approver before completion, except under BR-517. Each module specifies the affected transactions.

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

**B.** Branch Manager may pause and resume local availability without changing the shared menu or overriding a higher-level discontinuation. BR-549 decides which branches sell an item. Product Manager manages the menu within scope.

> **V1**

### A3-Q05.6 — What may Product Manager do with discontinued items?

**B.** Create, edit and archive products within scope. No permanent deletion, cost visibility or automatic price approval. Resolve pricing and recipes in the relevant modules.

> **V1** · Archive · **Enhance** · draft deletion and versioning

### A3-Q05.7 — May Warehouse Manager record movements directly?

**B.** Allow receipts, issues and counts at assigned warehouses without also assigning Inventory Staff. Discrepancy approval remains a separate action.

> **V1**

### A3-Q05.8 — What can Inventory Staff look up?

**B.** Allow stock quantities and movement history within assigned warehouses. Exclude cost and purchase prices. Quantity visibility does not grant inventory valuation access. BR-741 shows sales deductions as daily totals. BR-753 hides quantities from a person during a count.

> **V1**

### A3-Q05.9 — What may Accountant export?

**B.** Allow scoped reconciliation files for receipts, expenses, balances and reconciliation using permitted fields. Check export separately from viewing. Exclude employee profiles, citizen IDs, logins and full customer lists. Payroll is pending. BR-727 lists the files.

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

## A3-Q06 — Sensitive data access and step-up authentication · **V1 + Enhance**

### A3-Q06.1 — Which roles are sensitive when self-assigned?

**B.** Classify an assignment by the sensitive permissions it actually carries in its scope. Sensitive permissions are full personal details, payroll, cost prices, organization-wide financial reports, recording receipts and expenses, financial exports, account management and granting or revoking rights. Confirming payment for a sales order at the assigned branch is not sensitive (BR-571). Organization Admin and Accountant are always sensitive. Inventory Staff is ordinary. Product Manager is ordinary without cost or price approval rights. Classify Brand Admin, Branch Manager, HR, Warehouse Manager and Report Viewer by their granted rights, data and scope. Apply BR-491 to sensitive self-assignment and BR-520 to MFA, session limits and grants.

> **V1** · Platform-defined sensitive permissions · **Enhance** · stricter organization rules

### A3-Q06.2 — How does HR reach an employee whose only contacts are masked?

**B.** Keep the contact masked. An HR user delegated under BR-487 may use the built-in invitation resend, and the system delivers it without revealing the full value. Permission to send and permission to read are checked separately. V1 includes no internal calling or messaging feature.

> **V1** · Masked contacts and invitation resend · **Enhance** · approved full access by purpose

### A3-Q06.3 — Where is data masked?

**A.** The server returns only values the user may see. Use the four platform-defined classes L1–L4 below. Apply the same rule to web, mobile, APIs, search, reports, exports, notifications and logs. Search results, filters and error messages must not reveal hidden fields. BR-427 encryption applies to all stored user information regardless of class. Passwords, PINs, OTPs and authentication secrets follow A2-Q06.

| Class | Meaning | Examples |
|---|---|---|
| L1 | Public | Brand name, public menu, product images |
| L2 | Internal | Employee code, job title, internal schedule, stock quantities |
| L3 | Confidential | Personal phone and email, revenue, receivables and payables, purchase prices |
| L4 | Restricted | Citizen ID, personal bank account, payroll, identity documents |

| Field | Restricted display |
|---|---|
| Phone | `******6789` |
| Email | `n***@example.com` |
| Citizen ID, bank account, salary, home address | Hidden |
| Date of birth | Hidden unless needed for the operation |

> **V1** · Fixed classes and server-side masking · **Enhance** · custom classes and masking rules

### A3-Q06.4 — How is an L3 reconciliation export verified?

**C.** Require MFA and allow reuse for at most 5 minutes from successful verification. Reuse requires the same account, session, organization, data scope and operation group, no higher data class and no related rights change or security event. Further exports do not extend the window. Sign-in at the start of the session does not count. Any future L4 operation requires verification each time.

> **V1**

### A3-Q06.5 — Can verification be reused for administrative rights or MFA changes?

**A.** Verify each change separately and bind the result to its exact content. This covers password, login phone and login email changes, adding or removing MFA, appointing an Organization Admin, revoking administrative rights, sensitive self-assignment under BR-491, granting a sensitive role or option to anyone (BR-520), security settings and any permitted full citizen ID view. Modules define refunds, revenue adjustments, payout accounts and stock adjustments under BR-450. BR-702 covers accounts that receive guest transfers.

> **V1** · Fixed list · **Enhance** · policies by organization, value and risk

### A3-Q06.6 — What happens when switching to a privilege with a shorter session limit?

**B.** Keep the original sign-in time, apply the stricter limits in BR-458 and require reauthentication into a new session if they are exceeded. Verifying one transaction does not reset the absolute limit. When moving to a less sensitive scope, recheck access to data already opened under the previous scope.

> **V1**

### A3-Q06.7 — What if a right is revoked during verification?

**B.** Recheck current rights after verification and before execution. Refuse if membership is suspended, the session is revoked, the account is locked, the scope or delegation has changed or important transaction content has changed. Recheck again before downloading a generated file.

> **V1**

### A3-Q06.8 — What is logged for sensitive access?

**B.** Record allowed, denied and failed-verification attempts. Include actor, organization, scope, role used, resource, action, data class, time, verification result, business result, refusal reason and request reference. Never record passwords, PINs, OTPs, recovery codes, reusable session values, full citizen ID or bank numbers, payroll content, exported file content or unnecessary plaintext personal data. BR-613 and BR-616 decide who reads logs and how long they are kept.

> **V1** · Access history without sensitive values · **Enhance** · access dashboard and anomaly detection

**Enhance** · Adaptive authentication, temporary access, multi-level approval and data loss prevention.

## A.3 review decisions · **V1**

These five decisions close the gaps found in the [A.3 review](../../A3-review.md).

### A3-R01 — Who holds approval rights in V1?

**B.** Organization Admin may grant predefined approval and cost-view options on a specific role assignment. Limit each option to the assignment scope and end it with the assignment. Each module lists the options and eligible roles, covering at least stock discrepancies, expenses, prices and cost visibility. BR-570 adds item cancellation and BR-575 adds shift differences. BR-587 adds refunds and BR-588 suggests options for Branch Manager. BR-675 adds discounts. BR-729 offers suggested sets. Treat these options as sensitive under BR-508. Granting one to oneself follows the sensitive self-assignment rule in BR-491, not the delegation ban in BR-487. Dedicated approval roles remain Enhance.

> **V1**

### A3-R02 — How does a one-person organization complete independently reviewed work?

**B.** When no other eligible approver exists, a user who holds the approval right may confirm their own transaction with MFA and a reason. Mark the transaction and its log entry as not independently reviewed. A module may exclude specific transactions. The exception ends once another eligible approver exists. This amends BR-491 and BR-497.

> **V1**

### A3-R03 — What happens to roles when HR transfers an employee?

**B.** HR schedules the transfer within its scope and the system sends a role request to Organization Admin. The role tied to the old placement ends on the effective date. The new role starts only when approved and not before that date. Warn HR and Organization Admin while the request is pending. HR gains no right to grant roles. This completes BR-493 for transfers started by HR.

> **V1**

### A3-R04 — How is the second administrator kept independent?

**B.** An administrator appointed by the requester within the last 24 hours cannot approve that requester's sensitive self-assignment. Lock the sole-administrator exception in BR-491 for 24 hours after the requester suspends or removes another administrator. Notify all administrators of the organization in both cases, including the one suspended or removed. Emergency suspension itself remains immediate under BR-468.

> **V1**

### A3-R05 — Does one sensitive label drive every control?

**B.** Use the BR-508 list for required MFA under BR-444, the 15-minute idle and 8-hour absolute limits in BR-458, and separate verification under BR-512 each time a sensitive role or option is granted to anyone. HR without sensitive permissions keeps the regular staff limits. HR delegated to manage accounts uses the sensitive limits. Platform Admin keeps its stricter limits. BR-813 sets the limits for approvals at a branch.

> **V1**

### A3-R06 — Who may change the recipient of an invitation with a role?

**B.** A person allowed to invite may correct the recipient of an invitation that nobody has accepted. The old link ends at once. When a role is attached, the new invitation may be sent, but the role takes effect only after Organization Admin confirms the new recipient. Show Organization Admin the old and new contact in masked form and the person who changed it. An accepted invitation follows the incorrect-link procedure in BR-325. This extends BR-325 and BR-487 and belongs to build stage 1.

> **V1**

### A3-R07 — How often does an approver verify again during service?

**B.** A session signed in with MFA is enough to approve item cancellations, discounts, refunds, shift differences and stock discrepancies at a branch. A person whose only sensitive permissions are these options keeps the limits of 30 minutes idle and 12 hours in total. A person who also holds other sensitive permissions keeps the stricter limits in BR-458. Require separate verification for approving one's own request (BR-517), exports (BR-511), receiving accounts (BR-702) and granting roles or options (BR-512). The other cases in BR-512 stay the same. This settles BR-450 and amends BR-520, and belongs to build stage 1.

> **V1** · Fixed list · **Enhance** · thresholds by amount

### A3-R08 — Where are staff records, menu, accounts and settings?

**B.** Place staff records, accounts and roles, menu and prices, tables, branch settings and brand settings in the management area of the business application (PA-Q02). Show each person only the functions of their roles, and refuse the others on the server (BR-472). HR sees staff records and assignments in scope, and no sales. Product Manager sees menu and prices. Notifications, personal account settings and the switch between organizations are outside the areas and available to everyone. This work belongs to build stage 1.

> **V1**
