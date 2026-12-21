# A.2 review · Users and identity

[Reading map](README.md) · [Decisions](modules/A-organization-management/02-users-and-identity.md) · [BRD](BRD.md) · [Release scope](release-scope.md)

All seven topics are recorded. Continue with A.3. The 220 decisions include 149 with V1 work. The cases below are a specification review. No production tests have run.

| Topic | BRD | V1 only | Enhance only | Split | Removed | Total |
|---|---|---:|---:|---:|---:|---:|
| A2-Q01 · Identity | BR-244–BR-275 | 21 | 5 | 6 | 0 | 32 |
| A2-Q02 · Profiles | BR-276–BR-309, BR-427 | 12 | 16 | 7 | 0 | 35 |
| A2-Q03 · Activation | BR-310–BR-341 | 21 | 4 | 7 | 0 | 32 |
| A2-Q04 · Membership | BR-342–BR-377 | 24 | 7 | 5 | 0 | 36 |
| A2-Q05 · Login | BR-378–BR-426 | 14 | 19 | 6 | 10 | 49 |
| A2-Q06 · Passwords, PINs and MFA | BR-428–BR-455 | 13 | 9 | 5 | 1 | 28 |
| A2-Q07 · Online sessions | BR-456–BR-463 | 1 | 0 | 7 | 0 | 8 |
| Total | BR-244–BR-463 | 106 | 60 | 43 | 11 | 220 |

## V1 workflow

```text
Platform Admin → first Organization Admin → staff invitation
    → verify personal phone and confirm the account link
    → check active membership, role, scope and required MFA
    → online session → check access on each request
    → suspend or revoke affected rights → retain audit history
```

## Consistency checks and proposed acceptance cases

| Topic | Scenario and expected outcome |
|---|---|
| A2-Q01 · BR-245, BR-257–BR-263 | An invitation matches an existing employee at another company. Confirm the link without exposing that company. Conflicting identifiers halt automatic linking. |
| A2-Q02 · BR-269, BR-289, BR-427 | A local phone edit leaves login unchanged. Document collection can wait. Encrypt all stored user information, including contact data, history, copies and any CCCD. |
| A2-Q03 · BR-310–BR-311, BR-320, BR-328, BR-333 | A delegate invites a staff member within scope. An email invitation still requires personal phone verification before activation. An activated account without an effective role cannot access the app. |
| A2-Q04 · BR-359–BR-360, BR-367, BR-371, BR-461 | End one assignment. Remove its rights on all sessions and preserve valid independent access. Ending membership at A leaves B intact. |
| A2-Q05 · BR-378, BR-382, BR-398 | A direct link cannot bypass app permissions or open the privileged portal with a business session. Central login is V1. Cross-app SSO is optional. |
| A2-Q06 · BR-383, BR-435, BR-444–BR-446, BR-449, BR-460 | A voluntary password change may revoke other sessions. Global sign-out also ends the current one. Enforce stronger verification on privileged access even when additional login methods are deferred. |
| A2-Q07 · BR-456–BR-463 | While Hà edits a record for A, another tab switches to B. Block stale writes. After a lost response check the original request under the correct organization before retry. No offline transaction is stored. |

## Open issues before production

These are questions for the next reviews. They do not change approved requirements.

| Priority | Decision needed | Failure to prevent |
|---|---|---|
| A.3 first · BR-02, BR-310–BR-312, BR-361 | How are Owner and Organization Admin distinguished? Who appoints a successor or handles loss of the last admin? | Ownership alone grants access or a business loses administration. |
| A.3 · BR-334, BR-359–BR-360, BR-366 | Who can grant or approve each role? Which restriction prevails when grants overlap or emergency suspension is required? | Self-escalation or continued access through another role. |
| A.3 · BR-444, BR-449, BR-458 | Which HR and finance permissions are sensitive? When switching to stricter privileges, how is elapsed session time counted? | A long-lived staff session bypasses the stricter limit. |
| Activation and recovery · BR-263, BR-322, BR-328, BR-451–BR-453 | Choose invitation lifetime, verification channel and accountable recovery process when phone and recovery codes are lost. | A reassigned number gives another person access. |
| Data and audit · BR-309, BR-427, BR-463 | Define retention, audit readers and authorized decryption by purpose. | Logs expose protected data or are kept indefinitely. |
| Transaction modules · BR-462 | Specify how each operation identifies an earlier submission and handles an unresolved result. | Duplicate stock requests or payments. |

The two-minute warning in the brainstorming example is illustrative. Only a warning before expiry was confirmed. No per-device administration, POS or offline operations are required for these scenarios.
