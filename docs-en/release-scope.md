# V1 production scope and optional enhancements

**Confirmed scope change.** Remove the dedicated POS app (APP-03 and M11) and offline processing across all apps. No offline sign-in, local authorization, offline transactions or deferred replay. The old IDs stay reserved. This also supersedes earlier examples and the relevant A2-Q07 proposals.

**Proposed release priorities.** V1 means required before production for the selected workflows. Enhance means reconsider only if demand warrants it. No future release is promised. For mixed decisions implement only the V1 clause now. The original business rule still defines the target if the feature is adopted. Removed items are excluded even from Enhance.

## How to use this review

Start with the group below, then read the note under each answer in [A.1](modules/A-organization-management/01-business-structure.md), [A.2](modules/A-organization-management/02-users-and-identity.md) or the [BRD](BRD.md). Each decision counts once. Scenarios inherit the same limits. This review covers confirmed decisions through A2-Q06, not approval of the remaining catalog.

- Keep tenant isolation, scoped permissions, history, required MFA, revocation and encryption of all stored user information (BR-427) from day one. Deferring document collection never defers protection for collected data.
- Start with manual branch requests to a central warehouse, dispatch, receipt and discrepancy checks. Reconsider automation when manual requests become a bottleneck.
- Revisit production units, franchising, investment, transfers and partner sharing when a real workflow requires them. Until then grant no cross-organization access through these features.
- Online order records, payment tracking and shifts remain separate discussions. No dedicated checkout terminal is implied. Connectivity loss should stop submissions and prompt a server status check before retrying an uncertain result.
- For A2-Q07 discuss online session expiry, sign-out, revocation and safe reconnect first. Consider device fleets and kiosk handover later. No previous timeout or device policy is approved.

## Decision counts

| Topic | V1 | Enhance | Split | Removed |
|---|---:|---:|---:|---:|
| A1-Q01 · Accounts | 3 | 0 | 0 | 0 |
| A1-Q02 · Tenant isolation | 4 | 0 | 0 | 0 |
| A1-Q03 · Legal entities | 2 | 1 | 4 | 0 |
| A1-Q04 · Brands | 7 | 1 | 4 | 0 |
| A1-Q05 · Branches | 6 | 6 | 6 | 0 |
| A1-Q06 · Locations | 6 | 4 | 4 | 0 |
| A1-Q07 · Warehouses | 9 | 10 | 11 | 0 |
| A1-Q08 · Production units | 0 | 22 | 0 | 0 |
| A1-Q09 · Franchises | 0 | 33 | 0 | 0 |
| A1-Q10 · Capital | 0 | 30 | 0 | 0 |
| A1-Q11 · Transfers | 0 | 34 | 0 | 0 |
| A1-Q12 · Partner sharing | 0 | 36 | 0 | 0 |
| A2-Q01 · Identity | 21 | 5 | 6 | 0 |
| A2-Q02 · Profiles | 12 | 16 | 7 | 0 |
| A2-Q03 · Activation | 21 | 4 | 7 | 0 |
| A2-Q04 · Membership | 24 | 7 | 5 | 0 |
| A2-Q05 · Login | 14 | 19 | 6 | 10 |
| A2-Q06 · Passwords, PINs and MFA | 13 | 9 | 5 | 1 |
| Total | 142 | 237 | 65 | 11 |

## Removed decisions

- POS login, operator switching, lock and approval · BR-401, BR-403, BR-406, BR-407.
- Offline access, transactions, revocation and PIN use · BR-415–BR-420, BR-443.
- BR-23, BR-426, BR-435 and BR-436 retain only their applicable online rules. Earlier POS and offline examples do not apply.
