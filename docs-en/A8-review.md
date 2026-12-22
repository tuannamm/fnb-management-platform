# A.8 review · Audit, security and platform governance

[Reading map](README.md) · [Decisions](modules/A-organization-management/08-audit-security-and-platform.md) · [BRD](BRD.md) · [Release scope](release-scope.md) · [Group A summary](A-summary.md)

All three topics are recorded. The review found three gaps, A8-R01–A8-R03, confirmed as option B in BR-634–BR-636. The Platform mockup showed six more, A8-R04–A8-R09, confirmed as option B in BR-803–BR-808. All 30 decisions include V1 work. This is a specification review. No software tests have run.

| Topic | BRD | V1 only | Enhance only | Split | Removed | Total |
|---|---|---:|---:|---:|---:|---:|
| A8-Q01 · Audit logs | BR-613–BR-619 | 4 | 0 | 3 | 0 | 7 |
| A8-Q02 · Platform staff, recovery and disputes | BR-620–BR-626 | 3 | 0 | 4 | 0 | 7 |
| A8-Q03 · Incidents, backup and recovery | BR-627–BR-633 | 4 | 0 | 3 | 0 | 7 |
| A8-R01–R03 · Review decisions | BR-634–BR-636 | 3 | 0 | 0 | 0 | 3 |
| A8-R04–R09 · Decisions from the Platform mockup | BR-803–BR-808 | 6 | 0 | 0 | 0 | 6 |
| Total | BR-613–BR-636, BR-803–BR-808 | 20 | 0 | 10 | 0 | 30 |

## Consistency checks

| Rules compared | Result |
|---|---|
| BR-473, BR-613 | Consistent. Reading a log entry opens neither the full record nor its reports. |
| BR-515, BR-617 | Consistent. Logs never hold a full personal or restricted value. |
| BR-535–BR-537, BR-620, BR-625 | Consistent. Support views, a Reviewer approves and the platform corrects only damage caused by the software. |
| BR-453, BR-626 | Consistent. Organization Admin confirms the person and never resets a personal account. |
| BR-517, BR-620 | Different by design. A one-person organization may self-confirm. The platform always needs two people. |
| BR-582, BR-628–BR-629 | Amended. A long platform outage extends the late-entry limit. |
| BR-608, BR-630 | Consistent. Tested restores also apply later deletions again. |

## Confirmed review decisions

Each case keeps the options that were considered. The exact rules are in the BRD.

### A8-R01 · How long is an invitation valid? (BR-322, BR-326)

BR-322 requires an expiry but gives no value. An old link sent to a number that later changes owner remains a risk.

- **A.** 24 hours for everyone.
- **B.** 7 days for ordinary roles, and 24 hours for Organization Admin and sensitive roles under BR-508. A resend starts a new period and cancels the old link.
- **C.** Until somebody uses it.

Confirmed: **B** (BR-634).

### A8-R02 · Can a dispute freeze be abused? (BR-624)

Anyone could claim ownership to stop Mây Coffee from exporting data or changing administrators, with no end date.

- **A.** Freeze on every claim.
- **B.** Freeze only when the claimant provides initial evidence under BR-622. The freeze ends after 30 days unless a party shows that an agreement, a lawsuit or an authority's review is in progress. Ending it follows the two-person rule.
- **C.** Never freeze without a court decision.

Confirmed: **B** (BR-635).

### A8-R03 · In what order is V1 built? (all V1 decisions)

Group A alone has 385 decisions with V1 work. Building everything before the first café uses it takes long and delays feedback.

- **A.** Release V1 only when everything is finished.
- **B.** Build V1 in three stages. V1 is complete only after stage 3, and nothing moves to Enhance.
- **C.** Cut V1 to stage 1 and move the rest to Enhance.

| Stage | Goal | Main content |
|---|---|---|
| 1 | One café sells for a full day | Setup, accounts, MFA, roles, menu, prices, orders, payments, shifts, encryption, logs, backups |
| 2 | A chain runs several branches | Warehouses, supply requests, several brands, delegation, transfers between branches, archiving |
| 3 | The platform serves many organizations | Support access, full export, suspension, closing, automatic retention, status page |

Confirmed: **B** (BR-636). Safeguards needed for real customer data stay in stage 1. Until stage 3, platform staff handle export, deletion and closing requests by a written two-person procedure.

## Confirmed cases from the Platform mockup

The Platform mockup showed six further gaps. All are confirmed as option B. The exact rules are in BR-803–BR-808.

| Code | Question | A | B | C |
|---|---|---|---|---|
| A8-R04 | Which platform role handles incidents, maintenance and restore tests? (BR-620, BR-627–BR-633) | Any platform role | The on-call person of any role takes an incident and updates it. Platform Admin publishes status and plans maintenance. Platform Admin records a restore test and a Reviewer who is another person confirms it | A new Operations role |
| A8-R05 | A freeze starts during the 30-day wait before closing. What happens to the wait? (BR-601, BR-624, BR-635) | It keeps running and closing waits for the end of the freeze | It pauses and continues with the days left after the freeze | The closing request is cancelled |
| A8-R06 | Does a freeze delay closing for an unpaid fee? (BR-612, BR-624) | No | Yes. The organization stays read-only, the periods in BR-612 pause and continue after the freeze | The debt is cancelled |
| A8-R07 | A freeze starts during the 24-hour wait of an administrator recovery. What happens to the request? (BR-622, BR-624) | It continues | It stops. After the dispute a new request with a new confirmation is needed | It pauses |
| A8-R08 | Can a restricted organization request closing? (BR-596, BR-598–BR-600) | No, the restriction must be lifted first | Yes when it is read-only because of a fee or a finished trial, including the remaining work in BR-590. No during a freeze or while the whole organization is blocked for security | Yes, always |
| A8-R09 | Does emergency access replace support access that the organization granted? (BR-535–BR-536) | Yes, the new one replaces the old one | No. Each keeps its own person, scope, end time and log, and ending one does not end the other | Emergency access is refused while support access exists |

## Proposed acceptance cases

| Requirements | Scenario and expected outcome |
|---|---|
| BR-614 | A platform account tries to edit a log entry. The server refuses it. |
| BR-620–BR-622 | One person holds all three platform roles and tries to complete a recovery alone. It is refused. |
| BR-624 | During a freeze, a role is assigned to a new cashier. It succeeds, while adding an Organization Admin is refused. |
| BR-628–BR-630 | A test restore records the recovered point and the time taken. Both are compared with the 15-minute and 4-hour targets. |
| BR-631 | The main system is stopped in a test. The status page still opens. |
