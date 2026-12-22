# A.3 review · Roles and permissions

[Reading map](README.md) · [Decisions](modules/A-organization-management/03-roles-and-permissions.md) · [BRD](BRD.md) · [Release scope](release-scope.md)

All six topics are recorded. The review found five gaps, A3-R01–A3-R05, confirmed as option B in BR-516–BR-520. A check before design found three more, A3-R06–A3-R08, confirmed as option B in BR-812–BR-814. The 60 decisions all include V1 work. BR-517 amends BR-491 and BR-497. This is a specification review. No software tests have run.

| Topic | BRD | V1 only | Enhance only | Split | Removed | Total |
|---|---|---:|---:|---:|---:|---:|
| A3-Q01 · Role and permission model | BR-464–BR-472 | 5 | 0 | 4 | 0 | 9 |
| A3-Q02 · Default role catalog | BR-473–BR-480 | 3 | 0 | 5 | 0 | 8 |
| A3-Q03 · Permissions and data scope | BR-481–BR-489 | 5 | 0 | 4 | 0 | 9 |
| A3-Q04 · Role assignment, revocation and conflicts | BR-490–BR-497 | 5 | 0 | 3 | 0 | 8 |
| A3-Q05 · Default permission matrix | BR-498–BR-507 | 6 | 0 | 4 | 0 | 10 |
| A3-Q06 · Sensitive data access and step-up authentication | BR-508–BR-515 | 3 | 0 | 5 | 0 | 8 |
| A3-R01–R05 · Review decisions | BR-516–BR-520 | 5 | 0 | 0 | 0 | 5 |
| A3-R06–R08 · Decisions before design | BR-812–BR-814 | 2 | 0 | 1 | 0 | 3 |
| Total | BR-464–BR-520, BR-812–BR-814 | 34 | 0 | 26 | 0 | 60 |

## V1 access check

```text
Request → valid session for the active privilege
    → active membership and no matching suspension
    → role assignment and delegation cover the action and scope
    → step-up verification if required
    → recheck current rights and business conditions
    → independent approval where the module requires it
    → return permitted fields only → record the outcome
```

## Consistency checks

| Rules compared | Result |
|---|---|
| BR-464, BR-473, BR-478 | Consistent. Ownership grants no access. An owner needs a role to administer or view reports. |
| BR-466, BR-491 | Consistent. Appointing another person needs reauthentication. Sensitive self-assignment needs another administrator. A3-R04 covers combining the two. |
| BR-467, BR-468, BR-495 | Consistent. Ordinary departure needs a successor. Emergency suspension does not wait for one. |
| BR-471, BR-484, BR-506–BR-507 | Consistent. Rights from different assignments never widen each other's scope. |
| BR-486, BR-501, BR-509–BR-510 | Consistent. MFA alone never reveals a masked value. |
| BR-458, BR-461, BR-513–BR-514 | Consistent. Limits follow the active privilege and rights are checked again before execution. |
| BR-463, BR-496, BR-515 | Consistent. Changes and access are logged without sensitive values. |

## Confirmed review decisions

Each case keeps the options that were considered. The exact rules are in the BRD.

### A3-R01 · Who holds approval rights in V1? (BR-476–BR-478, BR-503–BR-504)

Nine roles can create or record. None approves stock discrepancies, expenses or prices by default, and dedicated approval roles are Enhance. A shortage of 1 kg would remain open because nobody can approve it. No role has an explicit right to view cost prices either.

- **A.** Bring dedicated approval roles into V1.
- **B.** Let Organization Admin grant predefined approval and cost-view options on a specific role assignment, as BR-487 does for delegation. Each module lists the eligible roles.
- **C.** Give Organization Admin every approval right by default.

Confirmed: **B** (BR-516). It keeps nine roles. C contradicts BR-473.

### A3-R02 · How does a one-person organization complete independently reviewed work? (BR-465, BR-491, BR-497)

BR-465 permits one administrator. BR-497 blocks self-approval and BR-491 gives no exception for transactions. An owner who runs a café alone cannot complete a transaction that requires review.

- **A.** Block it until a second eligible person exists.
- **B.** When no other eligible approver exists, allow self-confirmation with MFA, a reason and a distinct "not independently reviewed" log entry. Each module may exclude specific transactions.
- **C.** Let the organization turn independent review off.

Confirmed: **B** (BR-517). It amends BR-491 and BR-497. The exception ends once another eligible approver exists.

### A3-R03 · What happens to roles when HR transfers an employee? (BR-475, BR-489–BR-490, BR-493)

HR changes assignments but only Organization Admin grants roles. BR-493 requires the old role to end and the new one to start together. Lan moves from CN01 to CN02 through HR and nobody has granted the CN02 role.

- **A.** HR moves the same role to the new branch.
- **B.** HR schedules the transfer and the system sends a role request to Organization Admin. The old placement-based role ends on the effective date. The new one starts only when approved, and HR is warned if it is still pending.
- **C.** Only Organization Admin may transfer employees with roles.

Confirmed: **B** (BR-518). HR gains no role administration rights.

### A3-R04 · How is the second administrator kept independent? (BR-466, BR-491)

Lan and Nam are administrators. Lan appoints Hà, who then approves Lan's Accountant role. Or Lan suspends Nam and claims the sole-administrator exception. BR-491 prohibits the second route but gives no check that detects it.

- **A.** Rely on logs and notifications.
- **B.** An administrator appointed by the requester in the last 24 hours cannot approve that requester. The sole-administrator exception stays locked for 24 hours after the requester suspends or removes another administrator. Notify all administrators in both cases.
- **C.** Require two-person approval for every administrator appointment in V1.

Confirmed: **B** (BR-519). C pulls the Enhance part of BR-466 into V1.

### A3-R05 · Does one sensitive label drive every control? (BR-444, BR-458, BR-491, BR-508, BR-512)

BR-508 defines sensitive permissions for self-assignment. BR-444 and BR-458 use the terms sensitive finance and HR without pointing to that list. BR-512 names appointing administrators but not granting Accountant to someone else.

- **A.** Define a separate list for each control.
- **B.** Use the BR-508 list for required MFA, the 15-minute idle and 8-hour absolute limits, and separate verification for each sensitive role granted to anyone.
- **C.** Treat every role as sensitive.

Confirmed: **B** (BR-520). HR without sensitive permissions keeps the regular staff limits. HR delegated to manage accounts uses the sensitive limits. Platform Admin keeps its stricter limits.

## Carry forward to later topics

| Topic | Decision needed |
|---|---|
| A.4 | Record ownership separately from access rights (BR-464). |
| A.8 | Choose log readers and retention (BR-515). Specify the platform's recovery evidence (BR-468). |
| Accounts · BR-325–BR-328 | A delegate could redirect a pending invitation to their own phone. Decide the check and notification when a recipient changes after a role is assigned. |
| Finance | Choose customer fields allowed in receivables exports (BR-506). |
| Reports | List V1 reports with their data class so that Report Viewer can be classified (BR-507–BR-508). |
| Transaction modules | Mark actions that need independent approval or step-up verification (BR-450, BR-497, BR-512). |

## Proposed acceptance cases

| Requirements | Scenario and expected outcome |
|---|---|
| BR-471, BR-506–BR-507 | Hà is Accountant at CN01 and Report Viewer for Brand A. CN01 export succeeds. CN02 export is refused, including through a direct API call. |
| BR-495–BR-496 | CN01 access is suspended while Lan also has Brand A access. CN01 is blocked and CN02 works. Lifting the suspension does not restore a role revoked meanwhile. |
| BR-509–BR-510 | HR resends an invitation. Neither the API response, search nor the log exposes the full phone. |
| BR-511, BR-514 | An export is generated at 09:04 and the role is revoked at 09:05. The download at 09:06 is refused. |
| BR-512 | A verified appointment is altered before submission. The server refuses it and records the refusal. |
| BR-513 | A 9-hour staff session opens Organization Admin. Reauthentication creates a new session. Verifying one export does not. |

## Confirmed cases before design

A check of the questions passed between groups found three that no rule answered. All are confirmed as option B. The exact rules are in BR-812–BR-814.

| Code | Question | A | B | C |
|---|---|---|---|---|
| A3-R06 | Who may change the recipient of an invitation that already carries a role? (BR-325, BR-487) | Any person allowed to invite | A person allowed to invite may correct it, but the attached roles wait until Organization Admin confirms the new recipient. The old link ends at once | Only Organization Admin |
| A3-R07 | How often does an approver verify again during service? (BR-450, BR-458, BR-520) | For each approval | Sign-in with MFA is enough for item cancellations, discounts, refunds, shift differences and stock discrepancies at the branch, with the 30-minute and 12-hour limits. Approving one's own request, exports, receiving accounts and role grants still need separate verification | Above an amount chosen by the organization |
| A3-R08 | Where are staff records, menu, accounts and settings in the business application? (PA-Q02) | One work area for each role | In the management area, where each person sees only the functions of their roles. HR sees staff records and no sales | In a separate settings application |
