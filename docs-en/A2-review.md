# A.2 review · Users and identity

[Reading map](README.md) · [Decisions](modules/A-organization-management/02-users-and-identity.md) · [BRD](BRD.md) · [Release scope](release-scope.md)

All seven topics are recorded. SRS work found one more gap, A2-R01, confirmed as option C in BR-815. The 221 decisions include 150 with V1 work. The cases below are a specification review. No production tests have run.

| Topic | BRD | V1 only | Enhance only | Split | Removed | Total |
|---|---|---:|---:|---:|---:|---:|
| A2-Q01 · Identity | BR-244–BR-275 | 21 | 5 | 6 | 0 | 32 |
| A2-Q02 · Profiles | BR-276–BR-309, BR-427 | 12 | 16 | 7 | 0 | 35 |
| A2-Q03 · Activation | BR-310–BR-341 | 21 | 4 | 7 | 0 | 32 |
| A2-Q04 · Membership | BR-342–BR-377 | 24 | 7 | 5 | 0 | 36 |
| A2-Q05 · Login | BR-378–BR-426 | 14 | 19 | 6 | 10 | 49 |
| A2-Q06 · Passwords, PINs and MFA | BR-428–BR-455 | 13 | 9 | 5 | 1 | 28 |
| A2-Q07 · Online sessions | BR-456–BR-463 | 1 | 0 | 7 | 0 | 8 |
| A2-R01 · Phone and email verification | BR-815 | 0 | 0 | 1 | 0 | 1 |
| Total | BR-244–BR-463, BR-815 | 106 | 60 | 44 | 11 | 221 |

## V1 workflow

```text
Platform Admin → first Organization Admin → staff invitation
    → enter phone and email and confirm the account link
    → check active membership, role, scope and required MFA
    → online session → check access on each request
    → suspend or revoke affected rights → retain audit history
```

## Consistency checks and proposed acceptance cases

| Topic | Scenario and expected outcome |
|---|---|
| A2-Q01 · BR-245, BR-257–BR-263 | An invitation matches an existing employee at another company. Confirm the link without exposing that company. Conflicting identifiers halt automatic linking. |
| A2-Q02 · BR-269, BR-289, BR-427 | A local phone edit leaves login unchanged. Document collection can wait. Encrypt all stored user information, including contact data, history, copies and any CCCD. |
| A2-Q03 · BR-310–BR-311, BR-320, BR-328, BR-333 | A delegate invites a staff member within scope. Phone and email are required but not verified in V1 (BR-815). An activated account without an effective role cannot access the app. |
| A2-Q04 · BR-359–BR-360, BR-367, BR-371, BR-461 | End one assignment. Remove its rights on all sessions and preserve valid independent access. Ending membership at A leaves B intact. |
| A2-Q05 · BR-378, BR-382, BR-398 | A direct link cannot bypass app permissions or open the privileged portal with a business session. Central login is V1. Cross-app SSO is optional. |
| A2-Q06 · BR-383, BR-435, BR-444–BR-446, BR-449, BR-460 | A voluntary password change may revoke other sessions. Global sign-out also ends the current one. Enforce stronger verification on privileged access even when additional login methods are deferred. |
| A2-Q07 · BR-456–BR-463 | While Hà edits a record for A, another tab switches to B. Block stale writes. After a lost response check the original request under the correct organization before retry. No offline transaction is stored. |

## Open issues before production

These are questions for the next reviews. They do not change approved requirements.

| Priority | Decision needed | Failure to prevent |
|---|---|---|
| Resolved · BR-468, BR-622 | BR-622 defines who verifies authority and which evidence is required. | Unauthorized takeover of the organization. |
| Resolved · BR-491, BR-508 | Sensitive permissions are listed in BR-508. BR-519 keeps the reviewer independent. | Unreviewed self-assignment. |
| Resolved · BR-444, BR-449, BR-458, BR-513, BR-520 | Elapsed session time is settled in BR-513. BR-520 applies the BR-508 list to MFA and session limits. | A long-lived staff session bypasses the stricter limit. |
| Resolved · BR-263, BR-322, BR-328, BR-451–BR-453, BR-626, BR-634 | BR-626 settles recovery and BR-634 the invitation lifetime. | A reassigned number gives another person access. |
| Resolved, legal review pending · BR-309, BR-427, BR-463, BR-603, BR-613, BR-616 | Retention and log readers are set. Counsel confirms the periods. | Logs expose protected data or are kept indefinitely. |
| Transaction modules · BR-462 | Specify how each operation identifies an earlier submission and handles an unresolved result. | Duplicate stock requests or payments. |

The two-minute warning in the brainstorming example is illustrative. Only a warning before expiry was confirmed. No per-device administration, POS or offline operations are required for these scenarios.
