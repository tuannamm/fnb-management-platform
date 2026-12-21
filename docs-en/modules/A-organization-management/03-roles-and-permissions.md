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

## A3-Q02 — Default role catalog · Open

Which predefined roles are needed in V1? Role names in examples do not approve a catalog or permission matrix.
