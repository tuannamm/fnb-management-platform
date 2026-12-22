# A.1 review · Business structure and ownership

> [Release scope](release-scope.md) · POS and offline processing are excluded. Business actions require connectivity. Priorities through J3-R04, A8-R09, A1-R12 and A3-R08 are confirmed. Enhance is optional. Removed items are historical only.

[Decision record](modules/A-organization-management/01-business-structure.md) · [BRD](BRD.md) · [Reading map](README.md)

All 12 topics have decisions. The 243 identifiers reconcile. No confirmed rule needs to be reversed on the evidence reviewed. The open cases below are proposals for discussion, not additional requirements.

## Coverage

| Topic | Requirements | Count | Priority |
|---|---|---:|---|
| A1-Q01 | BR-01–BR-03 | 3 | **V1** |
| A1-Q02 | BR-04–BR-07 | 4 | **V1** |
| A1-Q03 | BR-08–BR-14 | 7 | **V1 + Enhance** |
| A1-Q04 | BR-15–BR-26 | 12 | **V1 + Enhance** |
| A1-Q05 | BR-27–BR-44 | 18 | **V1 + Enhance** |
| A1-Q06 | BR-45–BR-58 | 14 | **V1 + Enhance** |
| A1-Q07 | BR-59–BR-88 | 30 | **V1 + Enhance** |
| A1-Q08 | BR-89–BR-110 | 22 | **Enhance** |
| A1-Q09 | BR-111–BR-143 | 33 | **Enhance** |
| A1-Q10 | BR-144–BR-173 | 30 | **Enhance** |
| A1-Q11 | BR-174–BR-207 | 34 | **Enhance** |
| A1-Q12 | BR-208–BR-243 | 36 | **Enhance** |
| A1-R10–R12 | BR-809–BR-811 | 3 | **V1 + Enhance** |

## 1. Resolve first when discussing identity and access

### R01 · A.2 · Existing login (BR-01, BR-02, BR-226)

**Linking, invitations and membership confirmed.** [A2-Q01.14–21, A2-Q03–04](modules/A-organization-management/02-users-and-identity.md) (BR-257–BR-264, BR-310–BR-377). See [A.2 review](A2-review.md) for recovery and the original case below.

B adds Hà as staff while Hà already works for A. The rules require admin provisioning and allow a single login but do not specify identity matching. Proposal: B creates its employment record, Hà confirms the link through her existing account, and B learns nothing about A. Test a mistyped or reassigned phone number and a declined invitation.

### R02 · A.2/A.3 · Last administrator (BR-02, BR-10, BR-164, BR-185, BR-198)

Resolved in BR-464–BR-468. Ordinary handover requires an active successor. Emergency locking remains possible. BR-622 defines recovery through the platform.

### R03 · A.3/A.4 · Emergency suspension (BR-234–BR-237, BR-239, BR-242)

BR-494–BR-495 distinguish revoking F01 from blocking all sources in a suspended scope. Test scheduled exports and active sessions when partner sharing is implemented.

## 2. Resolve before the relevant workflow is implemented

### R04 · A.5 · Franchise legal entity (BR-08–BR-12, BR-16, BR-120, BR-124)

A owns the brand, B operates CN03. The brand default could select A’s entity when B has no branch override. Proposal: limit eligible defaults to the operator’s authorized entities. If none qualifies, block only operations requiring an entity. Test a scheduled change and a prior invoice.

### R05 · A.6/C/E · Split order and handover (BR-37, BR-39, BR-57, BR-186, BR-193, BR-199)

CN03 takes payment before handover. CN04 fulfills after midnight because a site closed. Which business date and party own the refund? Proposal: retain the original seller and payment reference, record the actual fulfillment site and assign refund responsibility before handover. Test a partial refund after closing the sales period.

### R06 · F · Conflicting sources (BR-71–BR-73, BR-101, BR-103)

Flour is only in W01 and butter only in W02. A sale requires one source per dish. A production order may use several. Decide whether to transfer, suggest another eligible warehouse or stop the sale. Test an item permitting negative stock alongside one that forbids it.

### R07 · F/M29 · Customer-owned inputs (BR-67, BR-135, BR-219, BR-221, BR-223–BR-225)

B sends 20 kg to A. A uses 17 kg, loses 1 kg and returns 2 kg. Decide who records custody, consumption and loss. Proposal: link each movement to the owner and lot. Verify that the 20 kg never appear as available stock of both parties.

### R08 · M44/A.4 · Dependent rights (BR-116, BR-141–BR-143, BR-217, BR-236, BR-240–BR-241)

A authorizes B to grant C a menu. If B is suspended, determine when C stops syncing and whether it may use an existing copy for prepaid orders. Test reactivation after the underlying agreement expires. A platform cannot guarantee deletion of an external file.

### R09 · Finance · Competing changes (BR-151, BR-163, BR-171, BR-179, BR-184, BR-204–BR-206)

Lan reserves 25 of 35 percentage points for transfer. A scheduled capital change reduces her holding to 20 before execution. Revalidation catches the shortfall but the next step is open. Proposal: pause for adjustment and renewed approval. Test that no automatic partial transfer occurs and closed periods stay intact.

## 3. Distinctions that resolve apparent conflicts

- BR-16 was amended by A1-Q09.1. One owner may grant limited use. The previous exclusive-use answer is historical.

- BR-41 changes a branch’s brand inside one organization. BR-186 creates a successor record when the operator changes organizations.

- BR-47 and BR-62 permit shared records inside one organization. BR-219 allows common premises across organizations with separate balances. BR-223 permits ordering from a provider without transferring control of its kitchen.

## 4. Confirmed V1 cases about legal entities

A check of the open list before design found one contradiction and two missing rules. All are confirmed as option B. The exact rules are in BR-809–BR-811.

| Code | Question | A | B | C |
|---|---|---|---|---|
| A1-R10 | How many legal entities may an organization have in V1? BR-08 and BR-11 allow one, while BR-726 and BR-761 describe two companies in one organization | Several, chosen for each branch | One. A business with two companies uses two organizations. The refusal in BR-761 stays as protection for Enhance | One for each brand |
| A1-R11 | Who approves a change of legal entity? (BR-10, BR-12) | One Organization Admin alone | Organization Admin proposes and another Organization Admin approves, except under BR-517. The new entity applies from the first day of a month, and earlier records keep the old one | The platform approves |
| A1-R12 | Which work needs a legal entity? (BR-09, BR-67) | All sales | Only e-invoices (BR-707), tax settings (BR-710) and closing a month (BR-726). Selling, shifts and stock work without it | Nothing |
