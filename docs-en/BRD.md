# F&B PRO — Business Requirements Document (BRD)

> [Release scope](release-scope.md) · POS and offline processing are excluded. Business actions require connectivity. Priorities through J3-R04, A8-R09, A1-R12 and A3-R08 are confirmed. Enhance is optional. Removed items are historical only.

**Draft 0.1.** [Reading map](README.md) · [Decision record](modules/A-organization-management/01-business-structure.md) · [A.2](modules/A-organization-management/02-users-and-identity.md)

## 1. Business need
Independent venues, chains and franchise operators need to manage different brands on a shared platform. A person may manage one business and work for another. Access must reflect the organization in use. Businesses need to manage their own staff without asking the platform team to create each account.

## 2. Scope and stakeholders
The [catalog](product-scope.md) lists [49 modules](modules/README.md). V1 has two web applications and the guest menu page ([PA-Q02](product-architecture.md)). BR-794–BR-798 settle the service plan, and only the amount of the fee remains open. The [SRS](srs/00-common.md) describes how each function works, and the [requirement map](srs/traceability.md) assigns every V1 rule to a build part.
- A–B. Platform and organization administrators set up businesses, access, products and menus.
- C–E. Guests, servers, cashiers, kitchen teams and accountants follow orders through preparation, payment and reconciliation.
- F. Purchasing, warehouse and production teams track supplies, recipes, stock and waste.
- G–H. Guests and marketing teams use loyalty programs, QR ordering and branded storefronts. These belong to Enhance, except the read-only menu page (BR-662).
- I–J. Owners, managers and platform operators monitor staffing, branches, reporting, integrations and devices.

## 3. Confirmed requirements and proposed acceptance scenarios
The scenarios illustrate the intended outcome. They have not been executed against software.

### BR-01 · A1-Q01.1
One account can own and join several independent organizations. Verify that Nam can use the same account for Mây Coffee and Bếp Nhà without receiving duplicate accounts.

> **V1**

### BR-02 · A1-Q01.2
Business users cannot self-register. Platform Admin provisions the first Organization Admin. The organization manages subsequent administrators. Organization Admins and their explicitly authorized delegates can create staff accounts within scope. (A2-Q03.1–2)

> **V1**
Verify that Platform Admin can provision the Mây Coffee administrator but cannot directly create a cashier. The administrator can create a cashier at Mây Coffee and cannot do so at Bếp Nhà without separate authority.

### BR-03 · A1-Q01.3
Roles are independent. Verify that Nam, an owner at Mây Coffee and a cashier at Lá Tea, has only cashier permissions at Lá Tea.

> **V1**

### BR-04 · A1-Q02.1
A tenant and an organization correspond one-to-one. Verify that a second independent organization has a distinct tenant even if the administrator is the same person.

> **V1**

### BR-05 · A1-Q02.2
Support individuals, household businesses, companies and other business organizations. Verify that creating an organization for a household business does not require selecting a company as its business type.

> **V1**

### BR-06 · A1-Q02.3
Platform Admin chooses either an empty organization or one with its first brand and branch. Verify that the two paths produce respectively zero brands and branches, or one brand with one branch.

> **V1**

### BR-07 · A1-Q02.4
Cross-organization sharing requires explicit permission. Verify that a shared owner alone does not let Mây Coffee staff view Bếp Nhà sales.

> **V1**

### BR-08 · A1-Q03.1
An organization may manage multiple legal entities. A branch has at most one primary legal entity at any given time. BR-809 allows one in V1.

> **V1** · One legal entity if needed · **Enhance** · several entities

Proposed acceptance scenario — Two branches can use different entities. Reject overlapping primary assignments for the same branch.

### BR-09 · A1-Q03.2
Setup can proceed without a legal entity. Require missing information when an operation depends on it. BR-811 lists that work.

> **V1**

Proposed acceptance scenario — Create an empty organization. Verify that an operation requiring a legal entity asks for it before completion.

### BR-10 · A1-Q03.3
Only the Organization Admin of the relevant organization can create and manage these records. Platform Admin, Owner or reporting permissions alone do not grant this authority.

> **V1**

Proposed acceptance scenario — Verify that the Organization Admin can edit a record and that a report viewer cannot edit it.

### BR-11 · A1-Q03.4
The organization provides the default. A brand may override it. An authorized branch override takes precedence over both. Selecting an existing entity is distinct from editing its record. BR-809 allows only the organization default in V1.

> **V1** · Use the organization default · **Enhance** · brand and branch overrides

Proposed acceptance scenario — With organization A, brand B and branch C as respective values, verify that C applies first, then B without C, then A without either override.

### BR-12 · A1-Q03.5
Changes require approval, support scheduled activation and preserve historical transactions and invoices under their original entity. BR-810 sets the approval and the start date.

> **V1** · Protect history and block unapproved changes · **Enhance** · schedule changes

Proposed acceptance scenario — For an approved July 1 change, verify that June 30 sales retain the old entity and new sales from July 1 use the new one. An unapproved change must not activate.

### BR-13 · A1-Q03.6
Support both entity-scoped permissions and reports. Report access follows the viewer’s authorized scope.

> **V1** · Restrict access and reports · **Enhance** · reporting by multiple entities

Proposed acceptance scenario — A viewer authorized only for A sees A’s sales and cannot see B’s sales through totals or drill-downs.

### BR-14 · A1-Q03.7
Manage documents, validity periods, version history and expiry alerts for each legal entity.

> **Enhance**

Proposed acceptance scenario — Replace a permit, verify the previous version remains available and check the expiry alert for the current version.

### BR-15 · A1-Q04.1
An organization can own multiple brands without a business-level cap.

> **V1**

Proposed acceptance scenario — Add a second brand without creating another organization.

### BR-16 · A1-Q04.2
Exactly one organization owns each brand. Other organizations may use it only within the scope and term of a franchise grant. (A1-Q09.1)

> **V1** · Single owner · **Enhance** · franchise grants

Proposed acceptance scenario — Allow B to use M01 under F01 at CN03. Reject use outside F01 even with a common owner.

### BR-17 · A1-Q04.3
Brands are independent peers. There is no parent brand, sub-brand or brand group.

> **V1**

Proposed acceptance scenario — Creating a brand requires neither a parent nor a group.

### BR-18 · A1-Q04.4
Every branch must belong to a brand, including the only branch of a business.

> **V1**

Proposed acceptance scenario — Reject a branch linked only to the organization.

### BR-19 · A1-Q04.5
Only Organization Admin can create brands after setup. Initial provisioning by Platform Admin follows A1-Q02.3.

> **V1**

Proposed acceptance scenario — After setup, allow Organization Admin to add a brand and deny Brand Admin acting alone.

### BR-20 · A1-Q04.6
Yes. Brand Admin manages one or more assigned brands within the organization.

> **V1**

Proposed acceptance scenario — Assign A and B. Verify that this assignment grants no management rights over C.

### BR-21 · A1-Q04.7
Within one organization, brand data is separate by default. Sharing is configurable by data type. BR-523 keeps ingredients, units and suppliers in one organization catalog.

> **V1** · Isolate brands · **Enhance** · configurable sharing

Proposed acceptance scenario — Sharing a menu does not automatically share customer profiles.

### BR-22 · A1-Q04.8
Support creation from scratch, copying, templates and data import.

> **V1** · Manual creation · **Enhance** · copy, templates and imports

Proposed acceptance scenario — Verify that the authorized administrator can start each of the four flows.

### BR-23 · A1-Q04.9
Each brand can configure management, staff, website and customer interfaces separately.

> **V1** · Brand name and logo · **Enhance** · separate themes per interface

### BR-24 · A1-Q04.10
Support version history, preview, scheduled activation and restoration of previous names and identities.

> **Enhance**

Proposed acceptance scenario — Preview a new identity, schedule its activation and restore the previous version after publication.

### BR-25 · A1-Q04.11
Yes. A brand can remain in Draft with zero branches. This supports preparation for online sales before a physical outlet opens.

> **V1**

Proposed acceptance scenario — Save a draft without a branch. See BR-29 and BR-30 for online activation.

### BR-26 · A1-Q04.12
Only a draft with no business data may be permanently deleted. All other brands may only be archived.

> **V1**

Proposed acceptance scenario — Allow deletion of an empty draft. Block deletion of a draft with business data and of any active brand, even without sales.

### BR-27 · A1-Q05.1
A brand may have multiple branches without a business cap.

> **V1**

Proposed acceptance scenario — Add a second branch.

### BR-28 · A1-Q05.2
Each branch belongs to exactly one brand at a time.

> **V1**

Proposed acceptance scenario — Reject concurrent assignments.

### BR-29 · A1-Q05.3
Support physical and virtual branches with each sale assigned to a branch.

> **V1** · Physical branch per sale · **Enhance** · virtual branches

Proposed acceptance scenario — Take an online order without a storefront.

### BR-30 · A1-Q05.4
Offer automatic or manual virtual branch setup on activation.

> **Enhance**

Proposed acceptance scenario — Test both paths starting without branches.

### BR-31 · A1-Q05.5
Enable multiple service modes independently.

> **V1** · Dine-in and takeaway · **Enhance** · extra modes

Proposed acceptance scenario — Disable delivery while retaining dine-in.

### BR-32 · A1-Q05.6
Support multiple channels with separate settings and status.

> **Enhance**

### BR-33 · A1-Q05.7
Allow membership in multiple optional groups.

> **Enhance**

Proposed acceptance scenario — Remove Kiosk while retaining South.

### BR-34 · A1-Q05.8
Organization Admin and explicitly authorized Brand Admins.

> **V1**

Proposed acceptance scenario — Deny an unauthorized Brand Admin.

### BR-35 · A1-Q05.9
Manage assigned branches across brands in one organization.

> **V1**

Proposed acceptance scenario — Deny access to unassigned branches.

### BR-36 · A1-Q05.10
Configure days, intervals, channels, service modes, holidays, overnight hours and advance orders.

> **V1** · Weekly opening hours · **Enhance** · channel schedules, special days and preorders

Proposed acceptance scenario — Check a holiday delivery cutoff while pickup stays open.

### BR-37 · A1-Q05.11
Set a business-day cutoff per branch. A new cutoff applies from the next business day (BR-556).

> **V1**

Proposed acceptance scenario — At a 02:00 cutoff assign 00:30 to the previous business day while retaining actual timestamps.

### BR-38 · A1-Q05.12
Configure customer choice, automated routing and staff assignment.

> **Enhance**

Proposed acceptance scenario — Exercise all three paths.

### BR-39 · A1-Q05.13
Default to the same branch but allow separate selling and fulfillment branches by configured workflow.

> **V1** · Same branch fulfills · **Enhance** · cross-branch fulfillment

Proposed acceptance scenario — Verify one consolidated sale for an online order prepared elsewhere.

### BR-40 · A1-Q05.14
Allow physical and virtual conversion both ways with eligibility checks, approval and preserved history.

> **Enhance**

Proposed acceptance scenario — Block unapproved conversion.

### BR-41 · A1-Q05.15
Allow within one organization with approval, scheduling, dependency checks and historical preservation.

> **Enhance**

Proposed acceptance scenario — Keep old sales under the original brand.

### BR-42 · A1-Q05.16
Track lifecycle, operations and each channel separately.

> **V1** · Branch status · **Enhance** · separate channel states

Proposed acceptance scenario — Keep the branch active and open while one channel pauses.

### BR-43 · A1-Q05.17
Create from scratch, copy, use a template or import data.

> **V1** · Manual creation · **Enhance** · copies, templates and imports

Proposed acceptance scenario — Test all four methods.

### BR-44 · A1-Q05.18
Permanently delete only drafts without business data and archive all others.

> **V1**

Proposed acceptance scenario — Reject deletion after an order.

### BR-45 · A1-Q06.1
A location is an independent, reusable record.

> **V1**

Proposed acceptance scenario — Link a second branch without duplicating the location.

### BR-46 · A1-Q06.2
The organization manages its location directory.

> **V1**

Proposed acceptance scenario — Verify the directory is scoped to the current organization.

### BR-47 · A1-Q06.3
Multiple branches across brands within the same organization can share a location.

> **Enhance**

Proposed acceptance scenario — Link M01 and T01 to L01 and reject a link from another organization.

### BR-48 · A1-Q06.4
A physical branch can link to multiple equal locations without primary or secondary designations.

> **V1** · One location per physical branch · **Enhance** · multiple locations

Proposed acceptance scenario — Link L01 and L02 to M01 without choosing a primary location.

### BR-49 · A1-Q06.5
A virtual branch can be created without a location. Require a physical site only for operations that need one.

> **Enhance**

Proposed acceptance scenario — Create a virtual branch without a site and require a valid pickup location before confirming collection.

### BR-50 · A1-Q06.6
Configure multiple simultaneous functions per branch–location link.

> **Enhance**

Proposed acceptance scenario — Enable pickup at L01 for M01 without enabling it for T01.

### BR-51 · A1-Q06.7
Use the common location address only. Do not manage separate handoff points within the site.

> **V1**

Proposed acceptance scenario — Verify that pickup uses the location address without requiring a counter or entrance record.

### BR-52 · A1-Q06.8
Allow matching addresses. Warn and suggest reusing an existing location before creating another.

> **V1** · Allow matching addresses · **Enhance** · reuse suggestions

Proposed acceptance scenario — For two units at the same street address, show the match and allow separate records.

### BR-53 · A1-Q06.9
Configure visibility by audience and channel for customers, staff, drivers, suppliers and internal systems.

> **V1** · Limit address visibility · **Enhance** · detailed channel rules

Proposed acceptance scenario — Allow an assigned driver to see a kitchen address hidden from the public store map.

### BR-54 · A1-Q06.10
Organization Admin and explicitly authorized Brand Admins can create and manage locations.

> **V1**

Proposed acceptance scenario — Deny edits by a Brand Admin without location management permission.

### BR-55 · A1-Q06.11
Support approved, scheduled relocation with checks on affected orders and preservation of historical records.

> **Enhance**

Proposed acceptance scenario — For a July 1 move, flag a July 2 pickup booked in June and preserve the original location on completed June sales.

### BR-56 · A1-Q06.12
Only location information is shared. Resources require separate management and authorization.

> **V1**

Proposed acceptance scenario — Verify that T01 cannot access M01 stock or orders solely because both use L01.

### BR-57 · A1-Q06.13
Each location has its own schedule and status. Suspend only dependent operations. Channels that can serve from other sites remain available.

> **V1** · Stop affected operations · **Enhance** · alternative sites

Proposed acceptance scenario — Close L01 for maintenance. Block pickup there while delivery from an eligible L02 stays available.

### BR-58 · A1-Q06.14
Only never-used locations with no business data may be deleted. Otherwise resolve active links before archiving.

> **V1**

Proposed acceptance scenario — Allow deletion of an unused empty location. Reject deletion of a previously used location even after unlinking.

### BR-59 · A1-Q07.1
The organization manages warehouses and grants operating units access.

> **V1**

Proposed acceptance scenario — Create a central warehouse without creating a sales branch.

### BR-60 · A1-Q07.2
Multiple central warehouses may serve different regions or operating needs.

> **Enhance**

Proposed acceptance scenario — Set up separate northern and southern hubs.

### BR-61 · A1-Q07.3
A branch can use multiple peer warehouses. Operational settings determine the stock source.

> **V1** · One stock source per branch · **Enhance** · multiple sources

Proposed acceptance scenario — Configure separate kitchen and bar warehouses without requiring a default.

### BR-62 · A1-Q07.4
Authorized branches across brands within one organization can share a warehouse.

> **Enhance**

Proposed acceptance scenario — A shared balance of 20 L counts once in the consolidated report.

### BR-63 · A1-Q07.5
Each physical warehouse belongs to one location. A location can contain multiple warehouses.

> **V1**

Proposed acceptance scenario — Keep two warehouses at the same address distinct.

### BR-64 · A1-Q07.6
Storage areas within a warehouse are optional.

> **Enhance**

Proposed acceptance scenario — Operate a small warehouse without defining shelves.

### BR-65 · A1-Q07.7
No. A branch may operate without inventory tracking. When enabled it may use dedicated or authorized shared warehouses.

> **V1** · Optional branch stock tracking · **Enhance** · shared stock

Proposed acceptance scenario — Create a branch without a warehouse and operate with tracking disabled.

### BR-66 · A1-Q07.8
A virtual branch may use its own warehouse, a shared warehouse or the fulfillment unit’s warehouse.

> **Enhance**

Proposed acceptance scenario — Verify an online order can use the fulfilling store’s warehouse.

### BR-67 · A1-Q07.9
Each warehouse manages stock for only one legal entity at a time.

> **V1**

Proposed acceptance scenario — Use separate warehouses for two entities at the same location.

### BR-68 · A1-Q07.10
Organization Admin and users with the corresponding warehouse management permission.

> **V1**

Proposed acceptance scenario — Deny warehouse creation to a user with view access only.

### BR-69 · A1-Q07.11
A Warehouse Manager can manage multiple assigned warehouses.

> **V1**

Proposed acceptance scenario — Assign two warehouses and deny management of a third unassigned warehouse.

### BR-70 · A1-Q07.12
Control access separately for each warehouse action.

> **V1**

Proposed acceptance scenario — Allow a branch to request supplies without granting permission to issue stock from the hub.

### BR-71 · A1-Q07.13
No. All ingredients for a given dish must be deducted from one warehouse.

> **V1**

Proposed acceptance scenario — Do not deduct coffee from W01 and milk from W03 for the same drink. Transfer the milk first if needed.

### BR-72 · A1-Q07.14
Default to the fulfillment branch. Allow alternative sourcing based on ingredients and actual operations, subject to the single-warehouse rule per dish.

> **V1** · Deduct from the branch warehouse · **Enhance** · source selection rules

Proposed acceptance scenario — For a sale by M02 fulfilled by M01, record consumption once at the selected source.

### BR-73 · A1-Q07.15
Configure blocking, warnings or permission-controlled negative stock by warehouse and ingredient.

> **V1** · Block issues and transfers, warn during sales (BR-740) · **Enhance** · configurable negative stock

Proposed acceptance scenario — Reject an unauthorized negative issue without drawing from another warehouse.

### BR-74 · A1-Q07.16
Reserve ingredients and finished goods according to the workflow.

> **Enhance**

Proposed acceptance scenario — Reserve goods for a future bakery order and verify availability reflects the reservation.

### BR-75 · A1-Q07.17
Allow transfers among authorized warehouses within an organization, including peers, with separate controls across legal entities.

> **V1** · Central to branch transfers, and stock leaving a branch that closes (BR-590), inside one legal entity (BR-761) · **Enhance** · other routes

Proposed acceptance scenario — Check both branch-to-hub returns and branch-to-branch transfers.

### BR-76 · A1-Q07.18
Support requests, configurable approval, dispatch, transit, partial receipt, discrepancy handling and completion.

> **V1** · Request, dispatch, receipt and discrepancy check · **Enhance** · custom approvals and partial receipts

Proposed acceptance scenario — A request for 10 kg does not increase destination stock. After dispatch and receipt of 8 kg, add only 8 kg and track the remaining 2 kg.

### BR-77 · A1-Q07.19
Track on-hand, available, reserved, in-transit, quarantine, damaged and expired quantities.

> **V1** · On hand, available and in transit · **Enhance** · other stock states

Proposed acceptance scenario — Exclude in-transit goods from destination availability before receipt.

### BR-78 · A1-Q07.20
Only warehouses without business data may be permanently deleted. Otherwise resolve balances, documents and links before archiving.

> **V1**

Proposed acceptance scenario — Block permanent deletion of a previously used warehouse even when its balance is zero.

### BR-79 · A1-Q07.21
Choose automatic creation of a new warehouse or link an existing authorized warehouse.

> **V1** · Link an existing warehouse · **Enhance** · automatic creation

Proposed acceptance scenario — Verify that linking an existing warehouse creates no duplicate stock.

### BR-80 · A1-Q07.22
Configure multiple central warehouses per branch with priorities and ingredient coverage.

> **Enhance**

Proposed acceptance scenario — Exclude a higher-priority warehouse that does not supply the requested ingredient.

### BR-81 · A1-Q07.23
Configure direct purchasing by branch and ingredient.

> **V1** · Record purchases · **Enhance** · supplier rules by ingredient

Proposed acceptance scenario — Allow local fruit purchases while restricting coffee to internal replenishment at the same branch.

### BR-82 · A1-Q07.24
Support manual entry, suggested quantities, automatic drafts and automatic submission.

> **V1** · Manual replenishment · **Enhance** · suggestions and automation

Proposed acceptance scenario — An automatic draft stays unsent. Automatic submission still follows approval rules and does not itself move stock.

### BR-83 · A1-Q07.25
Schedule requests daily, weekly, monthly or on selected weekdays.

> **Enhance**

Proposed acceptance scenario — For a Monday and Thursday schedule, check that Tuesday triggers no scheduled request.

### BR-84 · A1-Q07.26
Allow partial fulfillment and keep the balance open for later supply or routing to another eligible central warehouse.

> **V1** · Keep shortages visible · **Enhance** · split fulfillment or rerouting

Proposed acceptance scenario — For 25 L requested and 15 L supplied, only 10 L remain to be sourced. Distinguish this from a shortage during delivery.

### BR-85 · A1-Q07.27
Configure limits by branch, ingredient and period. Exceeding the limit requires approval.

> **Enhance**

Proposed acceptance scenario — An automatically submitted request exceeding the limit must wait for approval.

### BR-86 · A1-Q07.28
Allow returns with a reason, item condition, quality inspection and receipt confirmation.

> **Enhance**

Proposed acceptance scenario — Verify that a return records the condition at dispatch and inspection outcome at receipt.

### BR-87 · A1-Q07.29
All warehouses are peers. Capabilities and supply relationships determine which warehouses act as central warehouses.

> **V1**

Proposed acceptance scenario — A single shop with permission to buy directly can receive stock without creating a parent warehouse.

### BR-88 · A1-Q07.30
Allow multiple independently configurable capabilities per warehouse.

> **Enhance**

Proposed acceptance scenario — Disable distribution to other warehouses at W01. W01 can still issue ingredients for local sales if that capability remains enabled.

### BR-89 · A1-Q08.1
Production units are optional.

> **Enhance**

Proposed acceptance scenario — A café tracks inventory without creating a production unit.

### BR-90 · A1-Q08.2
The organization manages it and links it to the brands and branches it may serve.

> **Enhance**

Proposed acceptance scenario — Link two branches to a unit managed by their organization.

### BR-91 · A1-Q08.3
Use one Production Unit model. Functions and service scope distinguish central kitchens from other units.

> **Enhance**

Proposed acceptance scenario — Represent a central kitchen with one production unit record.

### BR-92 · A1-Q08.4
Allow multiple units according to operational needs.

> **Enhance**

Proposed acceptance scenario — Create a bakery and a sauce kitchen in one organization.

### BR-93 · A1-Q08.5
Support independent central kitchens and production units at branches.

> **Enhance**

Proposed acceptance scenario — A shop makes bread on site for its own sales.

### BR-94 · A1-Q08.6
Allow authorized brands within the same organization.

> **Enhance**

Proposed acceptance scenario — A unit serving brands A and B receives no automatic access to brand C.

### BR-95 · A1-Q08.7
One location at a time.

> **Enhance**

Proposed acceptance scenario — Use separate units for two simultaneously operating sites.

### BR-96 · A1-Q08.8
Yes. Manage each unit independently.

> **Enhance**

Proposed acceptance scenario — Manage a bakery and a prep kitchen separately at L01.

### BR-97 · A1-Q08.9
Assign one responsible legal entity at a time and retain the history of changes.

> **Enhance**

Proposed acceptance scenario — After a change from LE01 to LE02, the prior assignment remains visible.

### BR-98 · A1-Q08.10
Sales go through a linked branch even at the same location.

> **Enhance**

Proposed acceptance scenario — Record a bakery counter sale under the linked branch.

### BR-99 · A1-Q08.11
Create a dedicated warehouse or use an authorized existing warehouse.

> **Enhance**

Proposed acceptance scenario — A kitchen uses an existing warehouse without creating a duplicate.

### BR-100 · A1-Q08.12
Allow multiple warehouses configured by purpose.

> **Enhance**

Proposed acceptance scenario — Link cold, dry and packaging stores to the same bakery.

### BR-101 · A1-Q08.13
Allow multiple authorized warehouses and record the source for each ingredient.

> **Enhance**

Proposed acceptance scenario — Trace flour to dry storage and butter to cold storage on one order.

### BR-102 · A1-Q08.14
Configure the receiving warehouse by product and production order. It may also supply inputs.

> **Enhance**

Proposed acceptance scenario — Record both input issues and output receipts in W01.

### BR-103 · A1-Q08.15
Transfer the goods and confirm receipt before using them in production.

> **Enhance**

Proposed acceptance scenario — Goods in transit cannot be consumed at the destination.

### BR-104 · A1-Q08.16
Support prepared ingredients, intermediate goods, finished goods and packaged products.

> **Enhance**

Proposed acceptance scenario — Record trimmed meat, sauce, cakes and packaged cookies.

### BR-105 · A1-Q08.17
Units may supply branches and other production units through warehouses.

> **Enhance**

Proposed acceptance scenario — A prep unit supplies a filling kitchen through a warehouse.

### BR-106 · A1-Q08.18
Configure multiple sources by product, service scope and priority.

> **Enhance**

Proposed acceptance scenario — A branch lists two eligible sauce kitchens in priority order.

### BR-107 · A1-Q08.19
Support manual entry, replenishment requests, recurring plans, stock levels and demand forecasts.

> **Enhance**

Proposed acceptance scenario — Record a forecast as a demand source without assuming an approval policy.

### BR-108 · A1-Q08.20
Allow multiple assignments with permissions by unit and operation.

> **Enhance**

Proposed acceptance scenario — An employee can issue inputs at PU01 but only view PU02.

### BR-109 · A1-Q08.21
Stop releasing new orders there, handle active orders individually and allow reassignment to eligible units.

> **Enhance**

Proposed acceptance scenario — Suspend PU01 without blocking sales of available goods at linked branches.

### BR-110 · A1-Q08.22
Only drafts without business data may be deleted. Otherwise deactivate or archive the unit and preserve its history.

> **Enhance**

Proposed acceptance scenario — A unit with a recorded batch retains its history after archiving.

### BR-111 · A1-Q09.1
Keep one original brand and grant other organizations scoped rights to use it.

> **Enhance**

Proposed acceptance scenario — B uses A’s M01 through F01 without copying M01.

### BR-112 · A1-Q09.2
Franchising is optional.

> **Enhance**

Proposed acceptance scenario — A chain can operate only its own branches.

### BR-113 · A1-Q09.3
Allow both roles by brand and agreement.

> **Enhance**

Proposed acceptance scenario — B licenses M01 from A and grants rights to B01.

### BR-114 · A1-Q09.4
Allow brands from multiple organizations.

> **Enhance**

Proposed acceptance scenario — B can hold separate grants from A and C.

### BR-115 · A1-Q09.5
Track the operating model per branch under the same brand.

> **Enhance**

Proposed acceptance scenario — M01 includes company-operated CN01 and franchised CN03.

### BR-116 · A1-Q09.6
Require express authorization and limit subfranchising by scope, term and depth within the original grant.

> **Enhance**

Proposed acceptance scenario — Reject a downstream term extending beyond the original grant.

### BR-117 · A1-Q09.7
Require a valid agreement before enabling franchise rights.

> **Enhance**

Proposed acceptance scenario — A draft grants no rights.

### BR-118 · A1-Q09.8
A framework agreement can have separate terms for each brand.

> **Enhance**

Proposed acceptance scenario — Changing M01 terms leaves M02 unchanged.

### BR-119 · A1-Q09.9
Allow one or more branches and additions during the term subject to configured conditions.

> **Enhance**

Proposed acceptance scenario — Allow a second branch under a two-branch limit.

### BR-120 · A1-Q09.10
Record each organization and its signing legal entity, representatives, attachments, versions and change history.

> **Enhance**

Proposed acceptance scenario — Distinguish the signatory from the branch’s responsible entity.

### BR-121 · A1-Q09.11
Configure brand, territory, branch count, business format, sales channel and term.

> **Enhance**

Proposed acceptance scenario — A physical-only grant excludes a virtual branch.

### BR-122 · A1-Q09.12
Configure overlap warnings, blocking or exception approval according to the terms.

> **Enhance**

Proposed acceptance scenario — An overlap requiring approval cannot bypass review.

### BR-123 · A1-Q09.13
Allow self-activation within scope or require approval according to the agreement. Always check limits.

> **Enhance**

Proposed acceptance scenario — Reject a third branch under a two-branch limit even with self-activation.

### BR-124 · A1-Q09.14
The franchisee runs operations. The franchisor may monitor or intervene only as specifically authorized.

> **Enhance**

Proposed acceptance scenario — Report access alone cannot edit an order.

### BR-125 · A1-Q09.15
The franchisee creates and manages staff. The franchisor may be authorized to check training, certifications and compliance.

> **Enhance**

Proposed acceptance scenario — Certification review alone cannot create staff accounts.

### BR-126 · A1-Q09.16
Configure controls independently by operational area.

> **Enhance**

Proposed acceptance scenario — Enforce recipes while leaving shifts to the operator.

### BR-127 · A1-Q09.17
Each standard can be mandatory, adjustable within limits, subject to approval, recommended or locally managed.

> **Enhance**

Proposed acceptance scenario — A price outside the permitted range goes through the configured exception process.

### BR-128 · A1-Q09.18
Track versions, effective dates, scope, deployment confirmations and approved exceptions.

> **Enhance**

Proposed acceptance scenario — An exception for CN03 does not affect CN04.

### BR-129 · A1-Q09.19
The agreement can prohibit, permit or require approval of local products.

> **Enhance**

Proposed acceptance scenario — An item requiring approval remains off sale until approved.

### BR-130 · A1-Q09.20
Default to no sharing. Grant access by brand, branch, data type, action and time.

> **Enhance**

Proposed acceptance scenario — Access to CN03 and CN04 excludes CN05.

### BR-131 · A1-Q09.21
Reporting grants default to aggregates. Identifying data requires separate permission and applicable processing conditions.

> **Enhance**

Proposed acceptance scenario — An aggregate report omits customer phone numbers.

### BR-132 · A1-Q09.22
Support local programs, brand-wide programs or both.

> **Enhance**

Proposed acceptance scenario — Operate a local program alongside a network program.

### BR-133 · A1-Q09.23
Provide authorized separate and combined views for company-operated branches, franchises and the network without double counting.

> **Enhance**

Proposed acceptance scenario — CN03 and CN04 contribute VND 12m and 8m once each, totaling VND 20m.

### BR-134 · A1-Q09.24
Configure sourcing obligations by ingredient, ingredient group, product and agreement.

> **Enhance**

Proposed acceptance scenario — Require branded beans and permit local ice.

### BR-135 · A1-Q09.25
Support sales, consignment and other configured arrangements under established relationships. Track each party’s documents and inventory separately.

> **Enhance**

Proposed acceptance scenario — Ordering 20 kg of coffee grants no direct issue rights at the supplier warehouse.

### BR-136 · A1-Q09.26
Allow their own central warehouses and kitchens within brand standards and agreement scope.

> **Enhance**

Proposed acceptance scenario — A franchisee may prepare only authorized products for the brand.

### BR-137 · A1-Q09.27
Support multiple fee types, formulas and billing cycles.

> **Enhance**

Proposed acceptance scenario — Configure a one-time fee alongside a recurring royalty.

### BR-138 · A1-Q09.28
Support reconciliation periods, confirmation by both parties, adjustments, disputes, outstanding balances and payment history.

> **Enhance**

Proposed acceptance scenario — Trace a disputed amount through adjustment and payment.

### BR-139 · A1-Q09.29
Support Draft, Pending Approval, Approved, Scheduled, Active, Suspended with reactivation, Expired, Terminated, Rejected and Cancelled before activation.

> **Enhance**

Proposed acceptance scenario — Cancel a scheduled agreement before it takes effect.

### BR-140 · A1-Q09.30
Support amendments, versions, renewals, effective dates and full history.

> **Enhance**

Proposed acceptance scenario — Retrieve the terms valid before renewal.

### BR-141 · A1-Q09.31
Limit suspension to authorized branches, functions, brands or agreements.

> **Enhance**

Proposed acceptance scenario — Suspending CN03 alone leaves CN04 operational.

### BR-142 · A1-Q09.32
Revoke brand use, handle pending operations, preserve history and allow a switch to another authorized brand.

> **Enhance**

Proposed acceptance scenario — Stop new M01 orders while handling prepaid orders under transition terms.

### BR-143 · A1-Q09.33
Retain history per policy, revoke operational access and restrict lookups to reconciliation, review or outstanding obligations.

> **Enhance**

Proposed acceptance scenario — Retaining old sales does not restore partner access to live operations.

### BR-144 · A1-Q10.1
Contribution management is optional and can be enabled when needed.

> **Enhance**

Proposed acceptance scenario — A single shop can operate without entering contributions.

### BR-145 · A1-Q10.2
Allow multiple owners per organization.

> **Enhance**

Proposed acceptance scenario — Record two owners for An Phú.

### BR-146 · A1-Q10.3
Keep ownership records separate from contribution agreements with independently defined scopes.

> **Enhance**

Proposed acceptance scenario — An investment in CN03 does not imply ownership of An Phú.

### BR-147 · A1-Q10.4
Support individuals, household businesses, companies and other participants, including those without accounts.

> **Enhance**

Proposed acceptance scenario — Record an external household business as a contributor.

### BR-148 · A1-Q10.5
No. Link an account later if access is needed.

> **Enhance**

Proposed acceptance scenario — Link a login without duplicating the existing contributor.

### BR-149 · A1-Q10.6
Support independent scopes for organizations, legal entities, brands, branches, branch groups, warehouses, production units and projects.

> **Enhance**

Proposed acceptance scenario — Investing in brand operations leaves BR-16 ownership unchanged.

### BR-150 · A1-Q10.7
Allow multiple objects with distinct scopes and allocation rules.

> **Enhance**

Proposed acceptance scenario — Include two stores and their shared warehouse in one agreement.

### BR-151 · A1-Q10.8
Allow concurrent agreements with checks on scope, allocation order and overlapping entitlements.

> **Enhance**

Proposed acceptance scenario — After allocating 35 of 100 million VND to Lan, carry only the remaining 65 million into the operator’s allocation.

### BR-152 · A1-Q10.9
Allow a new organization or a cooperation agreement naming the operator.

> **Enhance**

Proposed acceptance scenario — A joint project need not merge the participants’ data.

### BR-153 · A1-Q10.10
Classify money, equipment, goods, asset use rights, intellectual property, work and other contributions by nature and agreement.

> **Enhance**

Proposed acceptance scenario — Recording management work does not automatically create an ownership stake.

### BR-154 · A1-Q10.11
Track proposed and approved values, method, evidence and adjustment history.

> **Enhance**

Proposed acceptance scenario — Keep the original proposal after a revised valuation is approved.

### BR-155 · A1-Q10.12
Support installments, schedules, due dates, outstanding amounts, reminders and overdue status.

> **Enhance**

Proposed acceptance scenario — A 400 million VND commitment with 200 million received leaves 200 million outstanding.

### BR-156 · A1-Q10.13
Configure entitlement rules and activation conditions per agreement.

> **Enhance**

Proposed acceptance scenario — A benefit conditional on full payment stays inactive after a partial payment.

### BR-157 · A1-Q10.14
Support single or multi-party confirmation, evidence, reconciliation and approval history.

> **Enhance**

Proposed acceptance scenario — A transaction requiring two confirmations remains pending after one.

### BR-158 · A1-Q10.15
Use paid-in capital, committed capital or independently recorded ownership percentages.

> **Enhance**

Proposed acceptance scenario — Distinguish 40% of commitments from 25% of paid-in capital.

### BR-159 · A1-Q10.16
Configure profit shares independently of ownership.

> **Enhance**

Proposed acceptance scenario — An operator with no ownership may receive an agreed 15% profit share.

### BR-160 · A1-Q10.17
Validate by right, scope and effective period. Allow unallocated or retained portions where applicable.

> **Enhance**

Proposed acceptance scenario — Record 80% distributed and 20% retained for reinvestment.

### BR-161 · A1-Q10.18
Support multiple allocation methods and their order of application.

> **Enhance**

Proposed acceptance scenario — Apply agreed capital recovery before dividing the remainder.

### BR-162 · A1-Q10.19
Configure loss allocation, limits, conditions and accumulated losses independently under the agreement.

> **Enhance**

Proposed acceptance scenario — A loss allocation alone does not create a capital call.

### BR-163 · A1-Q10.20
Support daily weighting, actual results by interval, period-end rates or another approved rule.

> **Enhance**

Proposed acceptance scenario — For 20 and 80 million VND at 35% and 40%, interval results yield 39 million.

### BR-164 · A1-Q10.21
No. Grant access and administration rights separately.

> **Enhance**

Proposed acceptance scenario — Recording an investor does not make them Organization Admin.

### BR-165 · A1-Q10.22
Provide a dedicated investor area that may be integrated into the Owner App or Management Portal.

> **Enhance**

Proposed acceptance scenario — An authorized investor sees their commitments and distributions.

### BR-166 · A1-Q10.23
Configure access by investment scope, data type, detail, action and time.

> **Enhance**

Proposed acceptance scenario — Access to approved CN03 reports excludes CN04 and individual payroll records.

### BR-167 · A1-Q10.24
Support multiple voting mechanisms per agreement.

> **Enhance**

Proposed acceptance scenario — Voting weights can differ from ownership percentages.

### BR-168 · A1-Q10.25
Configure approvals by operation, scope, transaction amount and conditions.

> **Enhance**

Proposed acceptance scenario — An equipment purchase over the agreed threshold requires approval.

### BR-169 · A1-Q10.26
Require an agreement or ownership record as the basis for entitlements.

> **Enhance**

Proposed acceptance scenario — Trace a benefit to the relevant agreement or ownership record.

### BR-170 · A1-Q10.27
Support Draft, Pending Approval, Approved, Scheduled, Active, Suspended with reactivation, Expired, Terminated, Completed, Rejected and Cancelled before activation.

> **Enhance**

Proposed acceptance scenario — Distinguish early termination from completion.

### BR-171 · A1-Q10.28
Support increases, reductions, percentage changes, new participants, versions, approvals and effective dates. Preserve closed periods.

> **Enhance**

Proposed acceptance scenario — A new percentage does not rewrite a closed period.

### BR-172 · A1-Q10.29
Track withdrawal requests, approval, valuation, outstanding obligations, payment schedules and completion.

> **Enhance**

Proposed acceptance scenario — Distinguish approval from final settlement.

### BR-173 · A1-Q10.30
End entitlements on the effective date, revoke related access, retain history and limit lookups to reconciliation.

> **Enhance**

Proposed acceptance scenario — Removing investor access leaves an independent staff assignment intact.

### BR-174 · A1-Q11.1
Optionally manage proposals, approvals, confirmations, handover and completion.

> **Enhance**

### BR-175 · A1-Q11.2
Support organization and legal entity interests, brands, branches, warehouse and production operations and assets, capital interests, profit rights, voting rights, franchise rights and project participation, subject to eligibility.

> **Enhance**

### BR-176 · A1-Q11.3
Allow full transfers and partial transfers of divisible rights.

> **Enhance**

### BR-177 · A1-Q11.4
Support sales, gifts, inheritance, restructuring, internal transfers and other permitted forms.

> **Enhance**

### BR-178 · A1-Q11.5
Allow multiple transferors and recipients with an explicit allocation for each.

> **Enhance**

Proposed acceptance scenario — Three sellers allocate their holdings to two buyers.

### BR-179 · A1-Q11.6
Identify transferred and retained rights and associated obligations separately.

> **Enhance**

### BR-180 · A1-Q11.7
Accept capital value, ownership units, percentage points of total rights or a percentage of the current holding. Show before and after values for confirmation.

> **Enhance**

### BR-181 · A1-Q11.8
Apply agreement conditions, identify the responsible party and obtain required approvals.

> **Enhance**

### BR-182 · A1-Q11.9
Track original capital, valuation, transfer price and actual payments independently.

> **Enhance**

### BR-183 · A1-Q11.10
Configure eligible members, response deadlines and exercise conditions under the agreement.

> **Enhance**

### BR-184 · A1-Q11.11
Reserve rights on submission for approval and recheck before execution. Drafts reserve nothing. Release reservations on cancellation, rejection or expiry.

> **Enhance**

Proposed acceptance scenario — Reserve 25 of Lan’s 35 points. Reject another 15. Cancelling the first request releases 25.

### BR-185 · A1-Q11.12
Keep the organization when only its owners change. Use a new or existing receiving organization when operations move to another business.

> **Enhance**

### BR-186 · A1-Q11.13
Close the original operating record. Create a successor branch in the receiving organization and link both through the handover record.

> **Enhance**

### BR-187 · A1-Q11.14
Require ownership or valid brand usage rights.

> **Enhance**

### BR-188 · A1-Q11.15
Inventory dependencies and resolve each branch, agreement, usage right and related dataset before transfer. Maintain one owner at a time.

> **Enhance**

### BR-189 · A1-Q11.16
Check transfer clauses, required approvals and valid recipient rights before continued operation under the brand.

> **Enhance**

Proposed acceptance scenario — Block sales under M01 until the successor has valid rights.

### BR-190 · A1-Q11.17
Support transaction-specific checklists, additional items, assignees, evidence, status and confirmation by both parties.

> **Enhance**

### BR-191 · A1-Q11.18
Capture book balances, physical counts and discrepancies. Confirm transferred quantities, values, lots and expiry dates.

> **Enhance**

### BR-192 · A1-Q11.19
Transfer only specified items and quantities within scope.

> **Enhance**

### BR-193 · A1-Q11.20
Define fulfillment, financial responsibility and reconciliation by order group.

> **Enhance**

### BR-194 · A1-Q11.21
Classify each balance and confirm responsibility, transfer conditions, amount and evidence.

> **Enhance**

### BR-195 · A1-Q11.22
Preserve employment history, end affected assignments and establish confirmed new employment and access. Keep independent assignments.

> **Enhance**

Proposed acceptance scenario — Record 18 kg received against 20 kg on the books and preserve CN04 assignments.

### BR-196 · A1-Q11.23
Separate data by default. Transfer only permitted summaries or approved detail.

> **Enhance**

### BR-197 · A1-Q11.24
Apply program ownership, data permissions, relevant conditions and responsibility for customer benefits.

> **Enhance**

### BR-198 · A1-Q11.25
Recipients use their own accounts with new grants. Revoke affected old grants and reconfigure integration access. Never hand over personal passwords.

> **Enhance**

### BR-199 · A1-Q11.26
Preserve original entities and transaction dates. Allow continuous outlet reporting only with adequate access.

> **Enhance**

Proposed acceptance scenario — CN03 handover grants no access to CN04 or personal passwords.

### BR-200 · A1-Q11.27
Require the right holder or authorized representative and check ownership, scope and transaction conditions.

> **Enhance**

### BR-201 · A1-Q11.28
Configure approvals by transaction type, transferors, recipients, co-owners, franchisors and other authorized parties.

> **Enhance**

### BR-202 · A1-Q11.29
Support immediate, scheduled and conditional execution. Recheck prerequisites before execution.

> **Enhance**

### BR-203 · A1-Q11.30
Support deposits, installments, outstanding balances, payment conditions, evidence and confirmation of completion.

> **Enhance**

### BR-204 · A1-Q11.31
Support Draft, Pending Confirmation, Pending Approval, Approved, Pending Conditions, Scheduled, Processing, Effective, Completed, Rejected, Cancelled, Expired, Suspended and Failed. Skip inapplicable steps.

> **Enhance**

### BR-205 · A1-Q11.32
Keep core ownership changes consistent. Record failures, recover or compensate related steps and allow controlled resumption.

> **Enhance**

### BR-206 · A1-Q11.33
Allow conditional cancellation before effectiveness. Afterward require an approved correction or reverse transaction with history.

> **Enhance**

### BR-207 · A1-Q11.34
Only delete drafts without approvals, documents, payments or business data. Preserve all other history.

> **Enhance**

Proposed acceptance scenario — After effectiveness, correct via an approved reversal and retain the original transfer.

### BR-208 · A1-Q12.1
Require a valid cooperation relationship and explicit grants.

> **Enhance**

### BR-209 · A1-Q12.2
Create a relationship record before sharing resources.

> **Enhance**

### BR-210 · A1-Q12.3
Support independent franchise, supplier, customer, distribution, manufacturing, warehousing, logistics, investment, management, business partnership and other configured relationships.

> **Enhance**

### BR-211 · A1-Q12.4
Manage concurrent relationships independently.

> **Enhance**

### BR-212 · A1-Q12.5
Organization Admins or delegates acting within scope can establish relationships with approval workflows on both sides.

> **Enhance**

### BR-213 · A1-Q12.6
Require both confirmations before activation. Reuse applicable confirmations from an approved agreement.

> **Enhance**

Proposed acceptance scenario — A unilateral invitation grants no access.

### BR-214 · A1-Q12.7
Apply separate policies to brand usage, menus, products, recipes, ingredients, pricing, warehouse and production services, location information, equipment, suppliers, customer data, loyalty, promotions, procedures, training, reports, documents and orders. Share nothing by default.

> **Enhance**

### BR-215 · A1-Q12.8
Support viewing, referencing, copying, synchronizing, requesting services, authorized execution and exporting as appropriate to each resource.

> **Enhance**

### BR-216 · A1-Q12.9
Scope by organization, brand, branch, branch group, resource, field, action and time.

> **Enhance**

### BR-217 · A1-Q12.10
Deny onward sharing by default. Require explicit permission within the original grant.

> **Enhance**

### BR-218 · A1-Q12.11
Configure automatic or scheduled synchronization, confirmation or retention of the current version per resource. Track versions and application times.

> **Enhance**

Proposed acceptance scenario — A recipe grant shows quantities but hides costs and suppliers.

### BR-219 · A1-Q12.12
Allow shared services and premises with separate goods ownership, stock balances and documents per organization.

> **Enhance**

### BR-220 · A1-Q12.13
Sellers configure disclosure per partner, from hidden stock to availability, order limits, quantities available to promise or authorized detail.

> **Enhance**

### BR-221 · A1-Q12.14
Link each party’s separate documents through a cross-organization transaction.

> **Enhance**

### BR-222 · A1-Q12.15
Support multiple price lists by partner, product, volume, region, time and cooperation terms.

> **Enhance**

### BR-223 · A1-Q12.16
Allow production orders, contract manufacturing or purchases of finished goods through established supply relationships. The provider manages its kitchen.

> **Enhance**

### BR-224 · A1-Q12.17
Allow either party or both to supply materials. Track ownership, usage, waste, output and remaining materials separately.

> **Enhance**

### BR-225 · A1-Q12.18
Link lots and documents and share necessary information for tracing, quality checks and recalls.

> **Enhance**

Proposed acceptance scenario — For 20 kg requested, 15 confirmed and shipped, 14 received, distinguish 5 kg unconfirmed from a 1 kg delivery shortage.

### BR-226 · A1-Q12.19
Link one account to multiple organizations with independent employment records, roles and permissions.

> **Enhance**

### BR-227 · A1-Q12.20
Delegate management by contract, operation, branch and time.

> **Enhance**

### BR-228 · A1-Q12.21
Track equipment owner, user, period, condition, maintenance responsibility and handover.

> **Enhance**

Proposed acceptance scenario — A manager in B cannot use accounting rights from A.

### BR-229 · A1-Q12.22
Require authorization at each organization and permission to use its data for the report.

> **Enhance**

### BR-230 · A1-Q12.23
Configure metrics, sources, scope, period and detail. Distinguish end-customer sales from transactions within the reporting group to avoid double counting.

> **Enhance**

### BR-231 · A1-Q12.24
Default to no sharing. Require an authorized purpose, scope, fields, time and applicable processing conditions.

> **Enhance**

### BR-232 · A1-Q12.25
Manage viewing, downloading, copying, printing, synchronization and export independently.

> **Enhance**

### BR-233 · A1-Q12.26
Support field restrictions, partial masking, anonymization and aggregate-only access.

> **Enhance**

Proposed acceptance scenario — A report viewer without export rights cannot download details.

### BR-234 · A1-Q12.27
Require personal permission, the partner grant, resource scope and applicable conditions together.

> **Enhance**

### BR-235 · A1-Q12.28
Use the active organization and role. Never pool permissions across organizations.

> **Enhance**

### BR-236 · A1-Q12.29
Support fixed, indefinite, scheduled or agreement-bound grants. Dependent rights cannot exceed the parent term.

> **Enhance**

### BR-237 · A1-Q12.30
Evaluate each source independently and check mandatory limits and valid authorization for each action.

> **Enhance**

Proposed acceptance scenario — Ending one agreement leaves an independent valid grant intact.

### BR-238 · A1-Q12.31
Support Draft, Pending Acceptance, Pending Approval, Scheduled, Active, Suspended with reactivation, Expired, Terminated, Rejected and Cancelled before activation. Track individual grants separately.

> **Enhance**

### BR-239 · A1-Q12.32
Revoke by resource, group, action, branch or grantee.

> **Enhance**

### BR-240 · A1-Q12.33
Stop new operations. Retain limited rights to settle pending transactions, reconciliation, returns and related obligations.

> **Enhance**

### BR-241 · A1-Q12.34
Apply resource policy to stop updates or use, request deletion, restrict retention or permit continued use of an allowed version. Distinguish platform copies from external exports.

> **Enhance**

### BR-242 · A1-Q12.35
Authorized parties can suspend a defined scope immediately, record the reason and review afterward.

> **Enhance**

### BR-243 · A1-Q12.36
Log grants, changes, usage, denials, exports, onward sharing, suspension and revocation with actor, active and owning organizations, resource, grant source, action, time, result and relevant reasons.

> **Enhance**

Proposed acceptance scenario — After ordering expires, permit receipt of a shipment already sent under a valid settlement grant, but reject a new order.

### BR-244 · A2-Q01.1
Manage accounts centrally on the platform and link them to organizations.

> **V1**

Proposed acceptance scenario — An account created for Mây Coffee is the same account when the person later joins Lá Tea.

### BR-245 · A2-Q01.2
Use one personal business account per person platform-wide and handle duplicates through a controlled process.

> **V1**

Proposed acceptance scenario — A second account with Hà's email is refused, and the case goes to identity review.

### BR-246 · A2-Q01.3
Manage accounts and employee records independently and allow linking.

> **V1**

### BR-247 · A2-Q01.4
Manage every account–organization relationship independently.

> **V1**

### BR-248 · A2-Q01.5
Keep one current membership per account and organization with multiple roles, scopes and participation history.

> **V1**

### BR-249 · A2-Q01.6
An employee link is optional depending on the relationship.

> **V1**

Proposed acceptance scenario — An authorized administrator can hold membership without an employment record.

### BR-250 · A2-Q01.7
Generate a unique account ID that stays fixed throughout the account’s lifetime.

> **V1**

Proposed acceptance scenario — Hà changes phone, email and username. The account ID stays the same in every record.

### BR-251 · A2-Q01.8
Support phone, email, username and links to external identity providers. BR-815 allows only the username in V1.

> **V1** · Username (BR-815) · **Enhance** · phone, email and external providers

V1 rule — The username is the only sign-in identifier (BR-815). No external provider is offered.

Proposed acceptance scenario — The sign-in page shows no Google or Facebook button.

### BR-252 · A2-Q01.9
Every business user must have a personal phone number.

> **V1**

Proposed acceptance scenario — Activation without a personal phone is refused.

### BR-253 · A2-Q01.10
Allow multiple emails and phone numbers per account, with primary or secondary designation, verification status and purpose.

> **Enhance**

### BR-254 · A2-Q01.11
Each verified login email or phone belongs to one business account at a time. BR-815 applies this to the unverified email in V1.

> **V1**

Proposed acceptance scenario — Nam cannot save the email of Hà's account as the own email.

### BR-255 · A2-Q01.12
Usernames must be unique across the entire platform. Employee codes remain organization-scoped under BR-256.

> **V1**

Proposed acceptance scenario — "ha.nguyen" exists at Lá Tea. Mây Coffee cannot assign it again, but both may use employee code NV01.

### BR-256 · A2-Q01.13
Allow configured organization-scoped codes with appropriate authentication.

> **Enhance**

Proposed acceptance scenario — Two organizations use NV001. Resolve it only in the selected organization.

### BR-257 · A2-Q01.14
Create the local employee record and invite the person to confirm the link.

> **V1**

### BR-258 · A2-Q01.15
Show local invitation delivery and processing status without revealing global account existence.

> **V1**

### BR-259 · A2-Q01.16
Show organization, brand, branch, position, intended scope and inviter.

> **V1**

### BR-260 · A2-Q01.17
Allow acceptance, refusal, wrong-recipient reports and requests for further verification.

> **V1**

### BR-261 · A2-Q01.18
Keep the local employee record without activating the link or granting access.

> **V1**

### BR-262 · A2-Q01.19
Stop automatic linking and verify the identity conflict.

> **V1**

Proposed acceptance scenario — If email and phone point to different accounts, do not link either automatically or reveal the other employer.

### BR-263 · A2-Q01.20
Verify and release identifiers through a controlled process that protects the old account and enables eligible reuse.

> **V1**

Proposed acceptance scenario — Nam receives a company email address that once belonged to Hà. It is released only after Hà's account has been checked and notified, and Nam gains nothing from Hà's account.

### BR-264 · A2-Q01.21
Verify ownership, resolve conflicts and preserve history through a controlled merge.

> **Enhance**

### BR-265 · A2-Q01.22
Allow HR records, assignments and applicable internal processes before account provisioning.

> **V1**

### BR-266 · A2-Q01.23
Use one primary employee record per organization with multiple assignments, positions, contracts and employment periods.

> **V1** · One staff record with assignments · **Enhance** · multiple contracts

### BR-267 · A2-Q01.24
End employment and revoke related rights locally. Retain the account and other valid independent relationships.

> **V1**

### BR-268 · A2-Q01.25
Verify the prior record, record a new employment period, relink if needed and grant access for the current job.

> **V1**

### BR-269 · A2-Q01.26
Keep records independent. Support field-specific update requests with appropriate confirmation.

> **V1** · Keep local edits separate · **Enhance** · field update requests

Proposed acceptance scenario — Changing a work contact does not change the login phone.

Proposed acceptance scenario — Editing the phone in LT-042 leaves U01 sign-in unchanged.

### BR-270 · A2-Q01.27
Separate business and customer accounts by purpose, permissions and data. Permit verified identity links when needed.

> **V1** · Separate customer and business identities · **Enhance** · verified links

V1 rule — V1 has business and platform accounts only. Customers have no account.

Proposed acceptance scenario — A guest finds no way to create an account.

### BR-271 · A2-Q01.28
Allow shared sign-in identity where permitted. Separate profiles, data and benefits by brand or loyalty program.

> **Enhance**

Proposed acceptance scenario — Shared sign-in does not reveal another brand’s purchase history.

### BR-272 · A2-Q01.29
Separate privileged platform administration accounts from personal business accounts.

> **V1**

Proposed acceptance scenario — A Platform Admin account cannot open the business application, and a business account cannot open Platform Admin.

### BR-273 · A2-Q01.30
Prohibit shared personal accounts. Support shared devices with individual staff identification.

> **V1** · Individual logins · **Enhance** · fast handover on shared devices

V1 rule — Each person signs in with their own account. A shared device needs signing out and in again.

Proposed acceptance scenario — Two people use one tablet. Each action names the person who was signed in.

### BR-274 · A2-Q01.31
Devices have no separate login accounts. Staff authenticate to operate terminals or open restricted modes. Displays may link to an authenticated session. Screenless peripherals receive authorized commands. (A2-Q05.32–37)

> **V1** · No device accounts · **Enhance** · restricted displays and peripherals

V1 rule — No device has an account. The preparation screen uses the session of a signed-in person.

Proposed acceptance scenario — A kitchen tablet shows no list until somebody signs in.

### BR-275 · A2-Q01.32
Support service accounts for systems, applications and integration partners with independent permissions and lifecycles.

> **Enhance**

### BR-276 · A2-Q02.1
Maintain a platform personal profile and independent membership, employee and customer profiles.

> **V1** · Personal, membership and employee records · **Enhance** · customer profiles

V1 rule — Keep three separate records: personal, membership and employee.

Proposed acceptance scenario — HR at Mây Coffee edits the employee record. The personal profile does not change.

### BR-277 · A2-Q02.2
Provide one Membership Profile per membership, including for non-employees.

> **V1**

### BR-278 · A2-Q02.3
Support basic and personal details, contacts, addresses, localization, preferences, privacy and verification status. Distinguish mandatory, optional and sensitive fields.

> **V1** · Minimum identity and contact fields · **Enhance** · extended profiles

V1 rule — The personal profile holds full name, display name, phone, email and username.

Proposed acceptance scenario — The profile form has no field for address or citizen ID.

### BR-279 · A2-Q02.4
Require a display name, the mandatory personal phone number under BR-252 and only other information needed for login, authentication and recovery.

> **V1**

Proposed acceptance scenario — A profile with only a display name, a phone and an email can be activated.

### BR-280 · A2-Q02.5
Evaluate completeness separately for each purpose and business process.

> **Enhance**

### BR-281 · A2-Q02.6
Support full, preferred, internal, employment, customer-facing and customer profile names by purpose and scope. A username identifies a login.

> **V1** · Full and display names · **Enhance** · other naming contexts

V1 rule — V1 has a full name and a display name.

Proposed acceptance scenario — The preparation list shows "Hà", while the employee record shows "Nguyễn Thu Hà".

### BR-282 · A2-Q02.7
Support a full name and optional components with locale- and purpose-specific display.

> **V1** · Full name · **Enhance** · locale formatting

V1 rule — The full name is one field.

Proposed acceptance scenario — "Nguyễn Thu Hà" is saved exactly as entered.

### BR-283 · A2-Q02.8
Allow duplicates, warn when needed and disambiguate using employee codes or suitable details.

> **V1**

Proposed acceptance scenario — Distinguish two employees named Nam using NV001 and NV028.

### BR-284 · A2-Q02.9
Separate personal, work and public photos.

> **Enhance**

### BR-285 · A2-Q02.10
Organizations may allow self-editing, require approval or restrict editing to administrators within their scope.

> **V1** · Admin edits within scope · **Enhance** · custom workflows

### BR-286 · A2-Q02.11
Use defaults, initials, role icons or organization branding without borrowing unauthorized photos.

> **V1** · Default initials · **Enhance** · branded icons

V1 rule — Without a photo, show the initials of the display name.

Proposed acceptance scenario — An account without a photo shows "H".

### BR-287 · A2-Q02.12
Track purpose, scope, verification status and permissions independently per contact.

> **V1**

Proposed acceptance scenario — Hà's email is verified for contact but not for sign-in. It cannot be used to sign in.

### BR-288 · A2-Q02.13
Support multiple addresses by type and purpose.

> **Enhance**

### BR-289 · A2-Q02.14
Collect only when needed and use separate protected records with appropriate access and retention.

> **Enhance**

### BR-290 · A2-Q02.15
Use separate payment profiles by purpose including payroll, profit distributions, reimbursements and other payments.

> **Enhance**

### BR-291 · A2-Q02.16
Manage emergency contacts within each organization’s employee record.

> **Enhance**

### BR-292 · A2-Q02.17
The account holder edits it. Special fields require verification or controlled support.

> **V1**

Proposed acceptance scenario — Hà changes the display name at once. Changing the sign-in email needs verification.

### BR-293 · A2-Q02.18
Limit administrators to local profiles and allow requests for updates.

> **V1**

### BR-294 · A2-Q02.19
Allow selection, preview and confirmation of permitted fields before copying them locally.

> **Enhance**

### BR-295 · A2-Q02.20
Allow field-specific requests to selected organizations under their approval policies.

> **Enhance**

### BR-296 · A2-Q02.21
Configure approval by field, sensitivity, editor role and organization policy.

> **Enhance**

### BR-297 · A2-Q02.22
Detect version conflicts, show changes and require reconfirmation where needed.

> **V1**

Proposed acceptance scenario — A pending change from A to B detects an intervening change to C before approval.

### BR-298 · A2-Q02.23
Support effective dates and history for eligible business fields.

> **Enhance**

### BR-299 · A2-Q02.24
Configure visibility by field, audience, purpose and authorized scope.

> **V1** · Enforce field visibility by role · **Enhance** · custom audience controls

### BR-300 · A2-Q02.25
Scope the directory by organization, brand, branch, department and permission.

> **Enhance**

### BR-301 · A2-Q02.26
Configure customer-facing staff details by brand, branch, channel and interface.

> **Enhance**

### BR-302 · A2-Q02.27
Use a configured safe fallback or hide the field.

> **Enhance**

Proposed acceptance scenario — Hide a missing public name instead of exposing a login email.

### BR-303 · A2-Q02.28
Support platform-wide preferences and overrides per organization, app or device where appropriate.

> **Enhance**

### BR-304 · A2-Q02.29
Distinguish mandatory organization settings, permitted personalization and defaults.

> **Enhance**

### BR-305 · A2-Q02.30
Synchronize by preference type and distinguish account, application and device settings.

> **Enhance**

### BR-306 · A2-Q02.31
Track actor, time, source, approval and appropriate before and after values per field and sensitivity.

> **V1**

Proposed acceptance scenario — The history shows who changed the phone, when and from which screen, with both numbers masked.

### BR-307 · A2-Q02.32
Preserve original details on documents and traceable transactions. Show current names on appropriate interfaces.

> **V1**

Proposed acceptance scenario — After a rename, the original receipt retains the recorded name.

### BR-308 · A2-Q02.33
Stop sharing and updates based on that relationship. Retain necessary business records under applicable retention policies and remaining permissions.

> **V1**

### BR-309 · A2-Q02.34
Verify requests, classify data, process within responsibility and retention rules, and communicate the outcome.

> **V1**

### BR-310 · A2-Q03.1
Platform Admin provisions the first Organization Admin. The organization manages additional administrators.

> **V1**

Proposed acceptance scenario — Platform Admin creates Lan as the first administrator. Only Lan can invite Nam as the second.

### BR-311 · A2-Q03.2
Organization Admins and people they explicitly authorize may create staff accounts within the delegated scope.

> **V1**

Proposed acceptance scenario — A delegate limited to CN01 cannot provision a CN02 cashier.

### BR-312 · A2-Q03.3
Allow requests, but require approval by an authorized party before granting those privileges.

> **V1**

### BR-313 · A2-Q03.4
Require one for staff. Owners, investors and other authorized participants can use their relevant relationship record.

> **V1** · Require staff records · **Enhance** · additional participation types

### BR-314 · A2-Q03.5
Allow early preparation and verification with scheduled access.

> **Enhance**

### BR-315 · A2-Q03.6
Support manual and bulk creation, Excel/CSV import, existing employee records, HR integrations and authorized APIs under the same authorization and verification rules.

> **V1** · Manual setup and existing records · **Enhance** · bulk import, HR and API

### BR-316 · A2-Q03.7
Collect the minimum for the purpose. Require a name, organization context, applicable relationship record and a phone or email for remote delivery. BR-815 requires an email in V1.

> **V1**

Proposed acceptance scenario — An invitation without an email is refused (BR-815).

### BR-317 · A2-Q03.8
Require it before completing business account activation.

> **V1**

Proposed acceptance scenario — Lan opens the invitation but has not entered a phone. Activation stays blocked.

### BR-318 · A2-Q03.9
Allow system suggestions, administrator assignment or user choice at activation. Enforce platform-wide uniqueness.

> **V1** · Assign a unique username · **Enhance** · suggestions and self-selection

V1 rule — The person who creates the account assigns the username. The user cannot choose it in V1.

Proposed acceptance scenario — "lan.mc" is taken. The administrator must enter another one before sending.

### BR-319 · A2-Q03.10
Preview row-level validation, allow correction and let the operator process the complete valid batch or just valid rows without revealing other organizations.

> **Enhance**

### BR-320 · A2-Q03.11
Support configurable SMS, email, Zalo where integrated, in-app invitations for existing users, personal QR codes and single-use links.

> **V1** · Individual single-use invitation link · **Enhance** · additional delivery channels

V1 rule — Each invitation is one link that works once.

Proposed acceptance scenario — Nam opens a link that has already been used. It is refused.

### BR-321 · A2-Q03.12
Allow in-store activation with recipient verification.

> **Enhance**

### BR-322 · A2-Q03.13
Configure validity by invitation type, privilege level and platform policy. BR-634 sets the defaults.

> **V1** · Enforce invitation expiry · **Enhance** · custom validity rules

V1 rule — Use the fixed periods in BR-634.

Proposed acceptance scenario — An administrator invitation is opened after 25 hours. It is refused.

### BR-323 · A2-Q03.14
Limit resends, invalidate previous activation credentials and retain history.

> **V1**

Proposed acceptance scenario — A resend makes the first link useless, and the history shows both.

### BR-324 · A2-Q03.15
Authorized revocation takes immediate effect.

> **V1**

Proposed acceptance scenario — Lan withdraws an invitation. A minute later its link is refused.

### BR-325 · A2-Q03.16
Invalidate the old invitation, recheck details and reissue. If accepted, follow the incorrect-link procedure. BR-812 covers an invitation that carries a role.

> **V1**

Proposed acceptance scenario — A replaced invitation cannot be used after correcting the recipient.

### BR-326 · A2-Q03.17
Bind each invitation to a specific recipient or record.

> **V1**

Proposed acceptance scenario — Lan's link was used by somebody else. Lan's own attempt is refused, the inviter sees who accepted and revokes the access.

### BR-327 · A2-Q03.18
Users set their own authentication methods after verification during activation.

> **V1**

Proposed acceptance scenario — Lan enters a password during activation. Neither Platform Admin nor another administrator sees it.

### BR-328 · A2-Q03.19
Verify the personal phone before completing activation. BR-815 replaces this rule in V1.

> **V1**

Proposed acceptance scenario — In V1, a person enters a phone and activates without a code. The phone shows as not verified (BR-815).

### BR-329 · A2-Q03.20
Verify email for login, recovery and operations requiring verified email. BR-815 replaces this rule in V1.

> **V1**

Proposed acceptance scenario — In V1, the email is not verified. It receives the code for a forgotten password but cannot be used to sign in (BR-815).

### BR-330 · A2-Q03.21
Apply the steps appropriate to the account type, including invitation validation, scope review, verification, acceptance, minimum profile, authentication setup, applicable terms, activation and access checks.

> **V1**

Proposed acceptance scenario — Leaving halfway through activation gives no access. Opening the valid link again continues the process.

### BR-331 · A2-Q03.22
No. Sign in, confirm the link and meet any additional organization requirements.

> **V1**

Proposed acceptance scenario — Hà already has an account and is invited by Lá Tea. Hà signs in and accepts without a second password.

### BR-332 · A2-Q03.23
Save eligible progress and repeat expired verification steps.

> **Enhance**

### BR-333 · A2-Q03.24
Require an effective membership, role, scope and applicable conditions.

> **V1**

### BR-334 · A2-Q03.25
Configure approval by initiator, account type, proposed role, scope and privilege level.

> **V1** · Enforce required approval · **Enhance** · configurable approval routing

### BR-335 · A2-Q03.26
Track invitation status separately from account status.

> **V1**

Proposed acceptance scenario — An invitation expires while the account stays active for another organization.

### BR-336 · A2-Q03.27
Support Draft, Pending Approval, Ready, Sent, Pending Verification, Accepted, Declined, Expired, Revoked, Delivery Failed and Verification Required for additional checks.

> **V1** · Track delivery, acceptance, rejection, expiry and revocation · **Enhance** · advanced workflow states

V1 rule — V1 has the states sent, accepted, declined, expired and revoked, and notes a failed delivery.

Proposed acceptance scenario — Lan sees that Nam's invitation has expired and can send it again.

### BR-337 · A2-Q03.28
Invalidate the invitation, retain necessary records and history, allow reissue and apply retention policy to unactivated records.

> **V1**

Proposed acceptance scenario — An expired invitation at B leaves the active account at A intact.

### BR-338 · A2-Q03.29
Immediately suspend affected access, verify the incident, revoke the incorrect link, review activity and relink under control. Preserve unrelated valid relationships.

> **V1**

### BR-339 · A2-Q03.30
Cancel the invitation or revoke local access, update recruitment status and preserve necessary history.

> **V1**

### BR-340 · A2-Q03.31
Recheck the grant basis and approval authority. Allow reassignment to an eligible manager.

> **V1**

### BR-341 · A2-Q03.32
Record creation, approvals, delivery, resends, verification, refusals, revocation, activation and exceptions. Exclude passwords, OTPs and activation secrets from business logs.

> **V1**

Proposed acceptance scenario — Record a verification event without its OTP.

### BR-342 · A2-Q04.1
Manage concurrent relationships independently within one membership.

> **V1**

Proposed acceptance scenario — One membership holds employee and administrative relationships independently.

### BR-343 · A2-Q04.2
Separate ownership, investment, employment, administration, representation, independent contracting, advisory and other configured relationships from authorization roles.

> **V1** · Staff and administrators · **Enhance** · partner and advisory relationships

### BR-344 · A2-Q04.3
Assign a unique, independent ID stable throughout the membership lifecycle.

> **V1**

### BR-345 · A2-Q04.4
Allow pending assignment or access only to permitted personal functions.

> **V1**

### BR-346 · A2-Q04.5
Set no fixed business cap. Support controls for unusual activity.

> **V1**

### BR-347 · A2-Q04.6
Identify the account first. Establish membership upon confirmed participation or completion of a valid relationship process.

> **V1**

### BR-348 · A2-Q04.7
Reuse current membership and review additional relationships, assignments or rights separately.

> **V1**

Proposed acceptance scenario — Accept CN03 and decline CN04 without duplicating membership or disclosing another employer.

### BR-349 · A2-Q04.8
Detect duplicate requests and reuse or update the existing request under control.

> **V1**

### BR-350 · A2-Q04.9
When enabled, an existing business account may request access through an organization-issued code or link. Require approval and individual confirmation. A QR code alone grants no access.

> **Enhance**

### BR-351 · A2-Q04.10
Verify and link the record, preserving prior employment history.

> **V1**

### BR-352 · A2-Q04.11
Warn and allow authorized review, primary record selection or controlled merging.

> **V1** · Detect and review duplicates · **Enhance** · record merging

### BR-353 · A2-Q04.12
Allow multiple units within the organization according to each assignment and scope.

> **V1**

### BR-354 · A2-Q04.13
Allow an optional primary work unit for operational purposes without granting additional rights.

> **Enhance**

### BR-355 · A2-Q04.14
Support individual start and end times, schedules and open-ended assignments.

> **V1** · Effective dates · **Enhance** · custom schedules

### BR-356 · A2-Q04.15
Support requests, duration, work scope, approval and automatic expiry.

> **Enhance**

Proposed acceptance scenario — A three-day posting expires without ending the permanent assignment.

### BR-357 · A2-Q04.16
End the old assignment on the effective date, create the new one, adjust rights and preserve history.

> **V1**

### BR-358 · A2-Q04.17
Allow concurrent positions by scope and time with checks for conflicting responsibilities.

> **V1**

### BR-359 · A2-Q04.18
Track multiple grant sources with individual basis, scope and effective period.

> **V1**

### BR-360 · A2-Q04.19
Revoke rights derived from it and reevaluate independent sources still in force.

> **V1**

Proposed acceptance scenario — Ending a management assignment leaves independently granted warehouse access intact.

### BR-361 · A2-Q04.20
Create or activate access only when needed, authorized and appropriately confirmed.

> **V1**

### BR-362 · A2-Q04.21
Distinguish A1-Q12 partner access from direct membership. Create direct membership only on independent grounds or for an approved need.

> **Enhance**

### BR-363 · A2-Q04.22
Track Pending Approval, Scheduled, Active, Suspended with reactivation, Expired, Terminated, Rejected and Cancelled before effectiveness separately from account, invitation, employment and assignment states.

> **V1** · Active, pending, suspended and ended access including expiry · **Enhance** · scheduled transitions

### BR-364 · A2-Q04.23
Support fixed, indefinite and relationship-dependent terms.

> **V1**

### BR-365 · A2-Q04.24
Detect conflicts before expiry and resolve valid scope and timing without automatically extending rights beyond their basis.

> **V1**

### BR-366 · A2-Q04.25
Allow suspension by relationship, assignment, role, unit or authorized operational scope.

> **V1**

### BR-367 · A2-Q04.26
Limit suspension to the affected organization and retain valid relationships elsewhere.

> **V1**

### BR-368 · A2-Q04.27
Configure by reason and recovery conditions. Recheck grant sources before reactivation and exclude expired rights.

> **V1** · Recheck rights before reactivation · **Enhance** · automatic restoration

Proposed acceptance scenario — Restore CN01 after suspension only if the assignment is still valid.

### BR-369 · A2-Q04.28
Allow exit requests, confirmation, responsibility review and handover according to relationship type.

> **Enhance**

### BR-370 · A2-Q04.29
Check operational dependencies by role and responsibility. Reassign outstanding work without requiring continued access by a departed user.

> **V1**

### BR-371 · A2-Q04.30
Revoke rights and invalidate affected sessions or organization contexts while preserving independent valid sessions.

> **V1**

### BR-372 · A2-Q04.31
Delete only erroneous records never effective and without access or business data. Otherwise end membership and retain history per policy.

> **V1**

### BR-373 · A2-Q04.32
Reuse the applicable membership ID, record a new participation period, reconfirm and grant rights under current conditions.

> **V1**

Proposed acceptance scenario — A returning cashier does not regain former management rights.

### BR-374 · A2-Q04.33
Reuse the current membership and add confirmed employment and new assignments.

> **Enhance**

### BR-375 · A2-Q04.34
Users see their own list. Organizations see only their own scope. Exceptional support or review requires authorization and logging.

> **V1**

### BR-376 · A2-Q04.35
Show relationships, assignments, effective permissions, sources, terms and reasons within the viewer’s scope.

> **Enhance**

Proposed acceptance scenario — An authorized reviewer can trace a report grant to G01.

### BR-377 · A2-Q04.36
Record establishment, confirmation, assignments, scope changes, grants, suspension, restoration, handover, exit and rejoining.

> **V1**

### BR-378 · A2-Q05.1
Centralize authentication on the platform and support single sign-on (SSO) across authorized applications. Check access separately for each app.

> **V1** · Central login and app access checks · **Enhance** · cross-app SSO

V1 rule — One sign-in page serves the business application. Platform Admin signs in separately.

Proposed acceptance scenario — One sign-in opens every work area the user has rights to.

### BR-379 · A2-Q05.2
Support a shared portal, application-specific entry points and white-label sign-in pages.

> **V1** · Shared portal · **Enhance** · separate branded entry points

V1 rule — V1 has one shared sign-in page with the product name.

Proposed acceptance scenario — Staff of two organizations use the same address.

### BR-380 · A2-Q05.3
Resolve the organization before or after authentication according to entry point and method.

> **V1**

Proposed acceptance scenario — Hà signs in first and then chooses between Mây Coffee and Lá Tea.

### BR-381 · A2-Q05.4
Use centralized business identity with controlled SSO and policy-based reauthentication. Keep customer identity separate.

> **Enhance**

### BR-382 · A2-Q05.5
Use a separate portal, privileged accounts, authentication policies and sessions.

> **V1**

Proposed acceptance scenario — A valid business session does not open the privileged portal.

### BR-383 · A2-Q05.6
Allow methods by account type, app and policy, including password login, OTP, email links, employee code with personal PIN, passkeys, QR confirmation, linked providers and enterprise SSO.

> **V1** · Password and required MFA · **Enhance** · additional sign-in methods

V1 rule — V1 has password sign-in, with MFA when rights require it.

Proposed acceptance scenario — The sign-in page offers no email link and no PIN.

### BR-384 · A2-Q05.7
Only verified identifiers enabled for login qualify.

> **V1**

Proposed acceptance scenario — A verified contact email without login permission cannot sign in.

### BR-385 · A2-Q05.8
Use one field for username, email or phone with deterministic format handling.

> **V1**

Proposed acceptance scenario — "Ha.Nguyen" and "ha.nguyen" find the same account.

### BR-386 · A2-Q05.9
Disallow formats easily confused with login emails or phone numbers.

> **V1**

Proposed acceptance scenario — The username "0912345678" is refused, and so is "ha@moc".

### BR-387 · A2-Q05.10
Allow OTP, passkeys, magic links and other permitted passwordless methods according to policy.

> **Enhance**

### BR-388 · A2-Q05.11
Allow alternatives when both authentication and recovery satisfy policy. The personal phone requirement remains.

> **Enhance**

### BR-389 · A2-Q05.12
Support device and operating system biometrics with an appropriate authenticator.

> **Enhance**

### BR-390 · A2-Q05.13
Support approved providers with verified account links.

> **Enhance**

### BR-391 · A2-Q05.14
Continue activation only with a valid invitation. Do not create an account otherwise.

> **Enhance**

### BR-392 · A2-Q05.15
Require login or proof of control of the existing account before linking.

> **Enhance**

### BR-393 · A2-Q05.16
Support enterprise SSO with configured providers, scope and policies.

> **Enhance**

### BR-394 · A2-Q05.17
End the dependent login method and rights. Preserve valid independent relationships and methods.

> **Enhance**

Proposed acceptance scenario — Ending SSO at A preserves independent access at B.

### BR-395 · A2-Q05.18
Enter it automatically if eligible and check access before opening an app.

> **V1**

Proposed acceptance scenario — Nam belongs only to Mây Coffee and never sees the choice of organizations.

### BR-396 · A2-Q05.19
Support selection, last-used organization or a configured default according to context and policy.

> **V1**

Proposed acceptance scenario — Hà last worked in Lá Tea. The next sign-in opens Lá Tea, and Hà can switch.

### BR-397 · A2-Q05.20
Allow limited personal profile, security and eligible join-request functions.

> **V1**

Proposed acceptance scenario — Hà's last membership has ended. Hà can still sign in, change the password and see no business data.

### BR-398 · A2-Q05.21
Retain the valid destination and check authentication, organization, permissions and resource state before opening it.

> **V1**

Proposed acceptance scenario — Deny a stale shift approval link without redirecting to another employer.

### BR-399 · A2-Q05.22
Deny entry with an appropriate notice and offer other authorized apps or organizations.

> **V1**

Proposed acceptance scenario — Hà opens a link to the finance area without rights. A notice appears with a way back to the sales area.

### BR-400 · A2-Q05.23
Determine selection by app, task, device, permissions and eligible branch count.

> **V1**

### BR-401 · A2-Q05.24
Removed from scope. The former decision is retained in the historical archive.

> **Removed**

### BR-402 · A2-Q05.25
Resolve the organization first and require appropriate authentication.

> **Enhance**

### BR-403 · A2-Q05.26
Removed from scope. The former decision is retained in the historical archive.

> **Removed**

### BR-404 · A2-Q05.27
Configure by order type, takeover rights, shift and handover process. Retain creator and subsequent operator history.

> **Enhance**

### BR-405 · A2-Q05.28
Keep sign-in and shift opening separate. Allow configured prompts to open a shift after login.

> **Enhance**

### BR-406 · A2-Q05.29
Removed from scope. The former decision is retained in the historical archive.

> **Removed**

### BR-407 · A2-Q05.30
Removed from scope. The former decision is retained in the historical archive.

> **Removed**

### BR-408 · A2-Q05.31
Invalidate prior approval and require confirmation again.

> **Enhance**

Proposed acceptance scenario — Lan approves VND 150,000 for DH-1024. Changing to VND 250,000 requires new approval. Nam remains the operator.

### BR-409 · A2-Q05.32
Authorized staff sign in and open a restricted customer mode. Require staff reauthentication to return to administration.

> **Enhance**

### BR-410 · A2-Q05.33
Distinguish the staff member opening the kiosk, receiving device, ordering customer and any order handler.

> **Enhance**

### BR-411 · A2-Q05.34
Authorized staff open a restricted kitchen display mode. Identify individual operators for actions requiring attribution.

> **Enhance**

### BR-412 · A2-Q05.35
Open or link them from authenticated staff sessions. Limit displayed data and exclude administrative controls.

> **Enhance**

### BR-413 · A2-Q05.36
Accept commands from authorized apps or connectors within authenticated operations without separate user accounts.

> **Enhance**

### BR-414 · A2-Q05.37
Allow handover to authorized staff with a bounded transition. Stop the mode when authorization lapses.

> **Enhance**

Proposed acceptance scenario — A kiosk customer cannot access staff controls. A printer requires no employee login of its own.

### BR-415 · A2-Q05.38
Removed from scope. The former decision is retained in the historical archive.

> **Removed**

### BR-416 · A2-Q05.39
Removed from scope. The former decision is retained in the historical archive.

> **Removed**

### BR-417 · A2-Q05.40
Removed from scope. The former decision is retained in the historical archive.

> **Removed**

### BR-418 · A2-Q05.41
Removed from scope. The former decision is retained in the historical archive.

> **Removed**

### BR-419 · A2-Q05.42
Removed from scope. The former decision is retained in the historical archive.

> **Removed**

### BR-420 · A2-Q05.43
Removed from scope. The former decision is retained in the historical archive.

> **Removed**

### BR-421 · A2-Q05.44
Use generic responses before identity verification to avoid revealing whether an account exists.

> **V1**

Proposed acceptance scenario — An unknown username and a wrong password give the same message in about the same time.

### BR-422 · A2-Q05.45
Use risk-based attempt limits, delays, additional verification or temporary suspension.

> **V1**

Proposed acceptance scenario — Many wrong passwords for one account slow down further attempts. The real owner can still recover it.

### BR-423 · A2-Q05.46
Evaluate risk and notify, request additional verification, restrict access or temporarily suspend as appropriate.

> **V1** · Notify and require verification on suspicious access · **Enhance** · adaptive risk assessment

V1 rule — V1 notifies the person about a sign-in from a new device. Repeated failures require a wait.

Proposed acceptance scenario — Hà signs in on a new phone and receives a notice.

### BR-424 · A2-Q05.47
Configure additional verification by operation, transaction value, role and risk.

> **V1** · Verify sensitive actions · **Enhance** · configurable thresholds

V1 rule — V1 uses the fixed list in BR-512 and BR-813.

Proposed acceptance scenario — Changing the sign-in email asks for verification, while changing the display name does not.

### BR-425 · A2-Q05.48
Apply notification policies by account type and risk. Mandatory notifications cannot be disabled by users.

> **V1** · Mandatory security alerts · **Enhance** · custom notifications

V1 rule — V1 sends the fixed security notices. Nobody can turn them off.

Proposed acceptance scenario — The settings have no switch for the notice about a changed password.

### BR-426 · A2-Q05.49
Record authentication outcomes for review and incident handling. Exclude passwords, PINs, OTPs and authentication secrets from logs.

> **V1**

Proposed acceptance scenario — Record a failed password attempt without the submitted password.

### BR-427 · A2-Q02.35
Encrypt all user information stored in databases across all apps and user types, including administrators, employees and customers. This includes phone numbers, email addresses, citizen ID (CCCD) numbers and any stored copies of ID documents. Apply the same protection to historical and replicated data.

> **V1**

Proposed acceptance scenario — Verify that a database dump and backup contain no plaintext test profile values, including phone, email and CCCD. Authorized lookup, login and duplicate detection still work. Unauthorized users cannot retrieve the values.

### BR-428 · A2-Q06.1
The platform sets minimum requirements. Organizations may impose stricter conditions.

> **V1** · Enforce platform policy · **Enhance** · organization customization

V1 rule — The rules of the platform are the same for every organization.

Proposed acceptance scenario — Mây Coffee has no setting that weakens or tightens the password rule.

### BR-429 · A2-Q06.2
One shared platform account password when password authentication is used. The privileged Platform Admin account remains separate.

> **V1**

Proposed acceptance scenario — Hà uses one password for Mây Coffee and Lá Tea.

### BR-430 · A2-Q06.3
Require 15 characters for single-factor passwords. Allow a minimum of 8 only when MFA always applies. Support lengths of at least 64 characters, spaces and Unicode.

> **V1**

Proposed acceptance scenario — Without MFA, a password of 14 characters is refused and "ba con meo uong tra" is accepted.

### BR-431 · A2-Q06.4
No. Prioritize length and check for weak, common or compromised passwords.

> **V1**

Proposed acceptance scenario — "123456789012345" is refused as too common. No symbol or capital letter is demanded.

### BR-432 · A2-Q06.5
Require changes on suspected exposure, security incidents or valid remediation requests. Do not enforce periodic rotation.

> **V1**

Proposed acceptance scenario — A password is one year old and still works. After a suspected leak, the next sign-in demands a new one.

### BR-433 · A2-Q06.6
Allow both with safeguards for shared devices.

> **V1**

Proposed acceptance scenario — A password can be pasted and shown. Leaving the page hides and clears it.

### BR-434 · A2-Q06.7
Admins may only initiate authorized resets. Users set their own passwords.

> **V1**

Proposed acceptance scenario — Lan starts a reset for Hà. Hà receives the code and sets the password, and Lan never sees either.

### BR-435 · A2-Q06.8
Offer revocation of other sessions on voluntary change. Revoke old sessions after a forgotten password reset. Revoke all sessions and require reauthentication on suspected takeover.

> **V1**

Proposed acceptance scenario — Hà resets a forgotten password on the phone. The laptop session ends.

### BR-436 · A2-Q06.9
Support personal PINs on eligible online inventory, kitchen and tableside apps.

> **Enhance**

### BR-437 · A2-Q06.10
One personal PIN per organization, usable at branches with valid assignments.

> **Enhance**

### BR-438 · A2-Q06.11
Require at least six digits, support longer policies and reject easily guessed PINs.

> **Enhance**

### BR-439 · A2-Q06.12
Allow matches only after separately identifying the employee before PIN verification.

> **Enhance**

### BR-440 · A2-Q06.13
Allow eligible business login, unlock, operator switching and action confirmation under policy. Sensitive actions may require stronger authentication.

> **Enhance**

### BR-441 · A2-Q06.14
Managers may only request a reset or revoke the PIN. Employees set their new PIN.

> **Enhance**

### BR-442 · A2-Q06.15
Limit attempts, increase delays, temporarily suspend PIN access and require stronger authentication as needed. Assess scope before affecting other organizations.

> **Enhance**

### BR-443 · A2-Q06.16
Removed from scope. The former decision is retained in the historical archive.

> **Removed**

### BR-444 · A2-Q06.17
Require MFA for Platform Admins, Organization Admins, permission administrators and sensitive financial access. Apply policies based on HR data access, managerial duties, cashier device and risk, and service and bar staff operations. Customers may opt in or be required by risk. BR-508 defines sensitive permissions (BR-520).

> **V1** · Enforce MFA for privileged and sensitive access · **Enhance** · extra role-specific settings

V1 rule — V1 requires MFA for Platform Admin, Organization Admin and every sensitive permission in BR-508.

Proposed acceptance scenario — Lan receives a refund approval option and must set up MFA before using it.

### BR-445 · A2-Q06.18
Classify by strength and eligibility. Support TOTP, user-verified passkeys, security keys, transaction-confirming push and risk-limited SMS OTP. Count only independent factors as MFA. Recovery codes restore access.

> **V1** · Verified passkey or security key for platform admins, TOTP with password for eligible users · **Enhance** · push and SMS options

V1 rule — Platform staff use a passkey or security key. Business users use a password with a TOTP application. V1 has no push or SMS as a second factor.

Proposed acceptance scenario — A business user cannot choose SMS as the second factor.

### BR-446 · A2-Q06.19
Require phishing-resistant authentication such as a user-verified passkey or suitable security key.

> **V1**

Proposed acceptance scenario — A Platform Admin with only a password and a TOTP code is refused.

### BR-447 · A2-Q06.20
Support primary and backup methods with policy limits.

> **Enhance**

### BR-448 · A2-Q06.21
Allow stricter organization policies while enforcing platform minimums.

> **Enhance**

### BR-449 · A2-Q06.22
Evaluate current assurance and step up if the destination policy is unmet.

> **V1**

Proposed acceptance scenario — A session without MFA opens the management of roles. The user must verify before the page opens.

### BR-450 · A2-Q06.23
Configure by operation, permission, transaction value and risk. Cover login identifier, MFA and admin access changes, full CCCD display, personal data exports, payout account changes, large refunds, revenue, stock and debt adjustments, security settings and high-impact administration. BR-813 lists the approvals that need no separate verification.

> **V1** · Require step-up for sensitive actions · **Enhance** · custom thresholds

V1 rule — V1 uses the fixed list in BR-512, BR-702 and BR-813.

Proposed acceptance scenario — No screen offers a threshold for verification.

### BR-451 · A2-Q06.24
Use a backup method, recovery code or controlled identity verification (BR-626).

> **V1** · One-time recovery codes and controlled recovery · **Enhance** · extra backup methods

V1 rule — V1 offers recovery codes and assisted recovery (BR-626).

Proposed acceptance scenario — Hà loses the phone and signs in with a recovery code.

### BR-452 · A2-Q06.25
Issue multiple single-use codes, display them at issuance and invalidate previous codes on regeneration.

> **V1**

Proposed acceptance scenario — Reject used codes and unused codes from a replaced set.

### BR-453 · A2-Q06.26
Allow only authorized recovery assistance. Admins cannot directly disable platform-wide personal factors.

> **V1**

Proposed acceptance scenario — Lan can ask for help for Hà but finds no button to remove Hà's MFA.

### BR-454 · A2-Q06.27
Require sufficiently strong reauthentication or completed recovery, send notifications and record history.

> **V1**

Proposed acceptance scenario — Hà replaces the TOTP application after verification. Hà is notified by email.

### BR-455 · A2-Q06.28
Record successes, failures, recovery, revocation and policy changes. Exclude passwords, PINs, OTPs, recovery codes and authentication secrets. Encrypt personal information under BR-427.

> **V1**

Proposed acceptance scenario — The log shows that a recovery code was used, but not the code.

### BR-456 · A2-Q07.1
Allow multiple concurrent sessions without an organization-configured cap.

> **V1** · Multiple sessions · **Enhance** · Configurable session limits

Proposed acceptance scenario — Signing in on a phone preserves the laptop session.

### BR-457 · A2-Q07.2
Switch all tabs sharing the browser session. Warn about unfinished edits. Require stale tabs to reload and recheck permissions before acting. The server checks organization scope on every request and blocks cross-organization submissions.

> **V1** · One organization across tabs in a session · **Enhance** · Independent organizations by tab

Proposed acceptance scenario — Hà edits a Mây Coffee employee. Switching to Lá Tea in another tab cannot redirect that edit to Lá Tea.

### BR-458 · A2-Q07.3
Apply idle and absolute limits based on active privileges. Background refresh does not count as user activity. Require additional authentication when entering a more sensitive scope if needed. BR-508 defines sensitive HR and finance (BR-520).

> **V1** · Platform defaults by effective privilege · **Enhance** · Organization-specific timeouts

| Active privilege | Idle | Absolute |
|---|---:|---:|
| Platform Admin | 5 min | 4 h |
| Organization Admin | 15 min | 8 h |
| Sensitive HR or finance | 15 min | 8 h |
| Branch manager | 30 min | 12 h |
| Regular staff | 30 min | 12 h |

Proposed acceptance scenario — A background refresh cannot extend an idle session. Continuous use cannot bypass the absolute limit.

### BR-459 · A2-Q07.4
Warn before expiry. Activity can extend only the idle deadline. At expiry require reauthentication and check access before returning to the previous screen. Preserve unsaved fields in screen memory only when safe. Restore them only for the same user, organization and valid permissions.

> **V1** · Warning and safe return after reauthentication · **Enhance** · Automatic draft recovery across devices

Proposed acceptance scenario — A second user signing in after expiry cannot see the prior user's form.

### BR-460 · A2-Q07.5
End the current session or revoke all sessions of the account including the current one. Keep the password-change and recovery rules in BR-435.

> **V1** · Current session or all sessions · **Enhance** · Device list and remote revocation of one session

Proposed acceptance scenario — Signing out on the laptop preserves the phone session. Signing out everywhere ends both.

### BR-461 · A2-Q07.6
Immediately revoke affected rights across sessions. Reject the next unauthorized request on the server. Preserve independent grants. Recheck branch scope and conditions before using new privileges. A platform-wide account lock revokes all sessions of that account.

> **V1** · Server enforcement from the next request · **Enhance** · Live screen updates and revocation notifications

Proposed acceptance scenario — Leaving Mây Coffee removes employment-based access there. Independently granted access at Lá Tea remains.

### BR-462 · A2-Q07.7
Show connection loss and block server-dependent actions. On reconnect check the session, permissions and server outcome before retrying an uncertain submission. Display the existing record if created. Allow safe retry only after confirming it was not created. Do not queue offline work. BR-676 applies this to sales.

> **V1**

Proposed acceptance scenario — After a lost response to a 10 kg coffee request, retrieve the existing request without creating a duplicate.

### BR-463 · A2-Q07.8
Log successful and failed sign-ins, session creation, reauthentication, local and global sign-out, expiry, revocation of sessions or rights, organization changes and security anomalies. Encrypt user information under BR-427. Exclude passwords, PINs, OTPs and reusable session secrets.

> **V1** · Security event history · **Enhance** · Behavioral analysis, location alerts and advanced device risk scoring

Proposed acceptance scenario — An auditor can trace global sign-out without obtaining a reusable session credential.

### BR-464 · A3-Q01.1
Owner and Organization Admin are independent. A person may hold both. Ownership alone grants no access.

> **V1**

Proposed acceptance scenario — An owner without an administrative assignment cannot edit legal entities.

### BR-465 · A3-Q01.2
Platform Admin provisions the first Organization Admin. The organization may appoint more. A backup is recommended but optional.

> **V1**

Proposed acceptance scenario — A small café can start with one active administrator.

### BR-466 · A3-Q01.3
Any active Organization Admin may appoint a member of the same organization after reauthentication. Check required MFA and eligibility before activation. Notify and log the change.

> **V1** · Reauthentication · **Enhance** · two-person approval

Proposed acceptance scenario — An invited successor who has not met MFA requirements cannot administer the organization.

### BR-467 · A3-Q01.4
Block ordinary departure or removal until an eligible replacement is active. A pending invitation is insufficient.

> **V1**

Proposed acceptance scenario — Lan can hand over only once Nam has activated and meets the security conditions.

### BR-468 · A3-Q01.5
Allow immediate emergency suspension even for the last administrator. Support exceptional recovery through the platform with verification of authority and an audit trail. This does not authorize Platform Admin to create regular staff accounts. BR-526 records whom to verify and BR-622 defines the steps.

> **V1**

Proposed acceptance scenario — Block a compromised account before a replacement is available and verify the successor separately.

### BR-469 · A3-Q01.6
Assign platform-defined roles with explicit scope to organization memberships. Use standard permissions. Defer custom roles, cloning, direct individual exceptions, complex inheritance, automated rules, industry templates and copying across organizations.

> **V1** · Predefined scoped roles · **Enhance** · custom roles and individual overrides

Proposed acceptance scenario — Two HR assignments can use the same role with different branch scopes.

### BR-470 · A3-Q01.7
Assign roles separately from job titles. Changing a title grants no additional permissions. Reevaluate rights dependent on former assignments.

> **V1** · Separate role assignment · **Enhance** · title-based suggestions

Proposed acceptance scenario — Changing an employee title to manager does not grant management access.

### BR-471 · A3-Q01.8
Evaluate each active assignment with its own scope in the selected organization. Combine only valid grants for the requested action and resource. Never combine one role’s permissions with another role’s scope.

> **V1** · Scoped concurrent roles · **Enhance** · effective access preview

Proposed acceptance scenario — HR at CN01 plus warehouse management at K02 in CN02 does not provide HR access at CN02.

### BR-472 · A3-Q01.9
Show and allow an app when at least one function is usable in the current context. Validate the action and data scope on every request, including direct links and API calls.

> **V1**

Proposed acceptance scenario — HR access alone does not permit exporting staff data or viewing full citizen IDs.

### BR-473 · A3-Q02.1
Organization Admin manages settings, structure, accounts, role assignments and security. Other business functions require additional roles. Do not automatically grant payroll, full citizen ID or all reports.

> **V1**

Proposed acceptance scenario — An administrator without a reporting grant cannot open every report.

### BR-474 · A3-Q02.2
Separate Brand Admin and Branch Manager. Brand Admin manages assigned brands and needs explicit delegation for branch creation and location management. Branch Manager operates assigned branches and can request supplies. Only Organization Admin creates new brands after initial setup.

> **V1** · Brand and branch roles · **Enhance** · Regional Manager

Proposed acceptance scenario — A manager assigned to CN01 and CN02 cannot manage CN05.

### BR-475 · A3-Q02.3
HR manages employee records and assignments. BR-542 decides who edits an employee working in several units. Account provisioning, invitations and resends require explicit delegation within scope. HR cannot grant itself administrative privileges.

> **V1** · HR with scoped delegation · **Enhance** · HR Manager and Payroll Officer

Proposed acceptance scenario — An HR user delegated only for CN01 cannot invite staff for CN02.

### BR-476 · A3-Q02.4
Separate Warehouse Manager and Inventory Staff. Managers handle supply requests and warehouse operations within assigned warehouses. Staff record receipts, issues and counts there. Recording a discrepancy does not authorize its approval.

> **V1** · Warehouse manager and staff · **Enhance** · purchasing, audit and dedicated approval roles

Proposed acceptance scenario — For 10 kg dispatched and 9 kg received, the receiver records 9 kg and reports a 1 kg shortage without approving the adjustment.

### BR-477 · A3-Q02.5
Assign Product Manager separately for product categories, products, variants, modifiers, combos and menus. BR-524 adds shared ingredients and units at organization scope. Price approval, costs and recipes require separate decisions in the relevant modules. BR-741 covers recipes.

> **V1** · Product Manager · **Enhance** · separate pricing, menu and recipe roles

Proposed acceptance scenario — Updating a menu does not automatically expose ingredient purchase costs.

### BR-478 · A3-Q02.6
Separate Accountant for receipts, expenses, balances and reconciliation from Report Viewer for permitted aggregate reports. Viewing does not grant export or detailed personal data access. Creating an expense does not grant approval.

> **V1** · Accounting and reporting · **Enhance** · Finance Manager and specialized report roles

Proposed acceptance scenario — A report-only owner cannot post an expense.

### BR-479 · A3-Q02.7
Provide limited self-service for an active membership with a valid employee relationship. Restrict access to the employee’s own eligible data without a separate Employee role. Attendance, payroll and leave remain subject to workforce scope decisions.

> **V1**

Proposed acceptance scenario — An eligible employee sees their own enabled personal functions without gaining HR access.

### BR-480 · A3-Q02.8
Only allow assignment when at least one usable function is available in the intended scope. A catalog entry does not activate an unavailable module.

> **V1**

Proposed acceptance scenario — Block assignment of Accountant when no accounting function is available.

### BR-481 · A3-Q03.1
Define permissions by resource and action, reusable across apps, screens and APIs. Technical identifiers are illustrative.

> **V1**

Proposed acceptance scenario — An employee.view grant does not authorize employee.update through an API.

### BR-482 · A3-Q03.2
Check each separately and enforce lifecycle and business constraints even when permission exists.

> **V1**

Proposed acceptance scenario — A brand with transactions must be archived instead of permanently deleted.

### BR-483 · A3-Q03.3
Define only applicable actions. Separate view, create, update, delete, archive, approve, reject, cancel and export. Define specialized actions in the relevant module.

> **V1** · Separate actions · **Enhance** · configurable approval thresholds and levels

Proposed acceptance scenario — Viewing a report does not permit export. Editing a request does not permit approval.

### BR-484 · A3-Q03.4
Apply a brand assignment to relevant data of current and future branches in that brand within the role’s permissions. Use branch assignments for a fixed subset. Never infer warehouse operations from branch or brand scope.

> **V1** · Brand inheritance · **Enhance** · custom scope exceptions

Proposed acceptance scenario — Brand A HR covers new CN04. HR assigned only to CN01 and CN02 cannot access CN04.

### BR-485 · A3-Q03.5
A branch sees its own supply requests and status. Warehouse operations require the appropriate warehouse scope. Supply links alone grant neither full stock visibility nor authority to dispatch. BR-529 shows only available or unavailable.

> **V1**

Proposed acceptance scenario — CN01 cannot see CN02 requests or change central stock merely because both use the same supplier warehouse.

### BR-486 · A3-Q03.6
Use predefined groups for basic, contact, identity, banking and compensation data. Hide, mask or reveal fields according to permission and scope. Check full access separately, including applicable step-up and audit rules. BR-427 still applies.

> **V1** · Fixed field groups · **Enhance** · custom groups and masking

Proposed acceptance scenario — An HR user with basic access cannot retrieve full citizen IDs through the API.

### BR-487 · A3-Q03.7
Only Organization Admin may grant or revoke predefined options on a specific role assignment. HR may be delegated staff account creation and invitations including resends. Brand Admin has separate options for branch creation and location management. Limit to assignment scope. Forbid self-delegation and onward delegation. Revoke dependent options with their assignment. Log actor, recipient, scope and time. BR-812 covers a changed recipient of an invitation with a role.

> **V1** · Assignment-bound delegation · **Enhance** · temporary delegation and automatic expiry

Proposed acceptance scenario — HR at CN01 and CN02 with invitation delegation at CN01 only cannot invite for CN02.

### BR-488 · A3-Q03.8
Restrict records before counting, aggregation and pagination in lists, search, filters, dashboards, reports, exports and APIs.

> **V1**

Proposed acceptance scenario — For CN01 revenue of VND 12 million and CN02 revenue of VND 8 million, a CN01-only report totals VND 12 million.

### BR-489 · A3-Q03.9
Check authority to transfer at the source and receive at the destination at the relevant steps. Different people may perform them. Each module decides whether one authorized person may perform both.

> **V1**

Proposed acceptance scenario — Receiving 9 of 10 kg records a shortage of 1 kg without changing the source dispatch or approving the discrepancy.

### BR-490 · A3-Q04.1
Only Organization Admin assigns or revokes business roles in the organization. Inviting staff under BR-487 does not grant role administration.

> **V1** · Admin only · **Enhance** · delegated role management

### BR-491 · A3-Q04.2
Reauthenticate for ordinary roles and log the change. Sensitive roles require another eligible administrator’s approval. Only a sole administrator may use the exception with MFA, a reason, audit and a security notification. Removing or suspending peers to bypass review is prohibited. Self-delegation is prohibited. Transaction approvals cannot be bypassed except under BR-517. BR-519 limits who may review and when the exception is available.

> **V1**

Proposed acceptance scenario — A sole admin assigning Accountant still needs BR-517 to confirm a transaction that requires independent review.

### BR-492 · A3-Q04.3
Keep it and its delegations, report the duplicate and create no new assignment. Allow distinct overlapping scopes with a warning. Regranting a revoked role creates a new historical entry.

> **V1**

### BR-493 · A3-Q04.4
End the old assignment and activate the new one at the same effective time. Preserve history and revoke old dependent delegations. Review any new delegation separately. Concurrent work requires an additional assignment. BR-518 covers transfers started by HR.

> **V1**

### BR-494 · A3-Q04.5
Show which assignment ended and which rights remain, identifying independent sources only within the operator’s visibility. Do not remove other grants automatically.

> **V1** · Remaining grants · **Enhance** · bulk impact preview

### BR-495 · A3-Q04.6
A suspension blocks every grant within its target. Check platform account lock, organization membership suspension, scoped suspension and assignment suspension before remaining grants. Suspending one assignment only blocks that source. Preserve unaffected scopes and organizations.

> **V1**

Proposed acceptance scenario — Lan loses CN01 access through both direct and Brand A grants during CN01 suspension. CN02 remains available.

### BR-496 · A3-Q04.7
Remove only that restriction. Recheck membership, employment, assignments, delegations, validity and all remaining suspensions. Never revive revoked or ended grants. Audit grants, changes, revocations, suspensions and restoration.

> **V1**

### BR-497 · A3-Q04.8
Use fixed rules per workflow. Where independent review is required, block self-approval across roles and require another eligible approver before completion, except under BR-517. Each module specifies the affected transactions.

> **V1** · Fixed rules · **Enhance** · configurable approval chains

### BR-498 · A3-Q05.1
Show name, employee code if present, unit, account and activation status, roles, scopes and masked login identifiers. No automatic access to detailed HR, home address, full citizen ID, bank or salary data.

> **V1**

### BR-499 · A3-Q05.2
Branch Manager edits hours and can pause service locally. Brand Admin can view hours and operating status within scope. Managing location records is separate under BR-487.

> **V1** · Local hours · **Enhance** · bulk schedules

### BR-500 · A3-Q05.3
Show the local roster, employee codes, job titles and work contacts. Never substitute private contacts for missing work contacts. No HR record edits or payroll changes by default.

> **V1**

### BR-501 · A3-Q05.4
Show full work contacts and mask private contacts. No default full citizen ID, bank or salary access. Entering invitation details grants no right to read them back in full.

> **V1** · Masked private contacts · **Enhance** · purpose-specific full access

### BR-502 · A3-Q05.5
Branch Manager may pause and resume local availability without changing the shared menu or overriding a higher-level discontinuation. BR-549 decides which branches sell an item. Product Manager manages the menu within scope.

> **V1**

Proposed acceptance scenario — Pausing milk coffee at CN01 leaves CN02 unchanged.

### BR-503 · A3-Q05.6
Create, edit and archive products within scope. No permanent deletion, cost visibility or automatic price approval. Resolve pricing and recipes in the relevant modules.

> **V1** · Archive · **Enhance** · draft deletion and versioning

### BR-504 · A3-Q05.7
Allow receipts, issues and counts at assigned warehouses without also assigning Inventory Staff. Discrepancy approval remains a separate action.

> **V1**

### BR-505 · A3-Q05.8
Allow stock quantities and movement history within assigned warehouses. Exclude cost and purchase prices. Quantity visibility does not grant inventory valuation access. BR-741 shows sales deductions as daily totals. BR-753 hides quantities from a person during a count.

> **V1**

### BR-506 · A3-Q05.9
Allow scoped reconciliation files for receipts, expenses, balances and reconciliation using permitted fields. Check export separately from viewing. Exclude employee profiles, citizen IDs, logins and full customer lists. Payroll is pending. BR-727 lists the files.

> **V1**

### BR-507 · A3-Q05.10
Filter and view permitted aggregates on screen only. No default file export or access to source documents. Other role permissions retain their own scopes.

> **V1** · On-screen totals · **Enhance** · approved export templates

Proposed acceptance scenario — Hà may export reconciliation at CN01 as Accountant. Brand A Report Viewer cannot extend that export to CN02.

### BR-508 · A3-Q06.1
Classify an assignment by the sensitive permissions it actually carries in its scope. Sensitive permissions are full personal details, payroll, cost prices, organization-wide financial reports, recording receipts and expenses, financial exports, account management and granting or revoking rights. Confirming payment for a sales order at the assigned branch is not sensitive (BR-571). Organization Admin and Accountant are always sensitive. Inventory Staff is ordinary. Product Manager is ordinary without cost or price approval rights. Classify Brand Admin, Branch Manager, HR, Warehouse Manager and Report Viewer by their granted rights, data and scope. Apply BR-491 to sensitive self-assignment and BR-520 to MFA, session limits and grants.

> **V1** · Platform-defined sensitive permissions · **Enhance** · stricter organization rules

Proposed acceptance scenario — A Report Viewer limited to stock quantities in one warehouse is ordinary. One covering organization-wide revenue is sensitive.

### BR-509 · A3-Q06.2
Keep the contact masked. An HR user delegated under BR-487 may use the built-in invitation resend, and the system delivers it without revealing the full value. Permission to send and permission to read are checked separately. V1 includes no internal calling or messaging feature.

> **V1** · Masked contacts and invitation resend · **Enhance** · approved full access by purpose

Proposed acceptance scenario — HR delegated at CN01 resends an invitation and still sees only `******6789`.

### BR-510 · A3-Q06.3
The server returns only values the user may see. Use the four platform-defined classes L1–L4 below. Apply the same rule to web, mobile, APIs, search, reports, exports, notifications and logs. Search results, filters and error messages must not reveal hidden fields. BR-427 encryption applies to all stored user information regardless of class. Passwords, PINs, OTPs and authentication secrets follow A2-Q06.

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

Proposed acceptance scenario — An API response for basic HR access contains no citizen ID or bank field. Searching by a citizen ID does not reveal a match.

### BR-511 · A3-Q06.4
Require MFA and allow reuse for at most 5 minutes from successful verification. Reuse requires the same account, session, organization, data scope and operation group, no higher data class and no related rights change or security event. Further exports do not extend the window. Sign-in at the start of the session does not count. Any future L4 operation requires verification each time.

> **V1**

Proposed acceptance scenario — After MFA at 09:00, an Accountant exports CN01 files at 09:02 and 09:04. The export at 09:06 requires verification again. Switching to CN02 at 09:03 also requires a permission check and new verification.

### BR-512 · A3-Q06.5
Verify each change separately and bind the result to its exact content. This covers password, login phone and login email changes, adding or removing MFA, appointing an Organization Admin, revoking administrative rights, sensitive self-assignment under BR-491, granting a sensitive role or option to anyone (BR-520), security settings and any permitted full citizen ID view. Modules define refunds, revenue adjustments, payout accounts and stock adjustments under BR-450. BR-702 covers accounts that receive guest transfers.

> **V1** · Fixed list · **Enhance** · policies by organization, value and risk

Proposed acceptance scenario — Lan verifies the appointment of Nam and then changes the appointee to Hà. The earlier verification is rejected.

### BR-513 · A3-Q06.6
Keep the original sign-in time, apply the stricter limits in BR-458 and require reauthentication into a new session if they are exceeded. Verifying one transaction does not reset the absolute limit. When moving to a less sensitive scope, recheck access to data already opened under the previous scope.

> **V1**

Proposed acceptance scenario — Nam signs in at 08:00 as staff and opens Organization Admin at 17:00. The session is 9 hours old against an 8-hour limit, so Nam must reauthenticate.

### BR-514 · A3-Q06.7
Recheck current rights after verification and before execution. Refuse if membership is suspended, the session is revoked, the account is locked, the scope or delegation has changed or important transaction content has changed. Recheck again before downloading a generated file.

> **V1**

Proposed acceptance scenario — Hà requests an export at 09:00:00, loses the Accountant role at 09:00:10 and enters a correct MFA code at 09:00:15. The export is refused.

### BR-515 · A3-Q06.8
Record allowed, denied and failed-verification attempts. Include actor, organization, scope, role used, resource, action, data class, time, verification result, business result, refusal reason and request reference. Never record passwords, PINs, OTPs, recovery codes, reusable session values, full citizen ID or bank numbers, payroll content, exported file content or unnecessary plaintext personal data. BR-613 and BR-616 decide who reads logs and how long they are kept.

> **V1** · Access history without sensitive values · **Enhance** · access dashboard and anomaly detection

Proposed acceptance scenario — A log entry shows that a citizen ID field was requested and refused without containing the number.

### BR-516 · A3-R01
Organization Admin may grant predefined approval and cost-view options on a specific role assignment. Limit each option to the assignment scope and end it with the assignment. Each module lists the options and eligible roles, covering at least stock discrepancies, expenses, prices and cost visibility. BR-570 adds item cancellation and BR-575 adds shift differences. BR-587 adds refunds and BR-588 suggests options for Branch Manager. BR-675 adds discounts. BR-729 offers suggested sets. Treat these options as sensitive under BR-508. Granting one to oneself follows the sensitive self-assignment rule in BR-491, not the delegation ban in BR-487. Dedicated approval roles remain Enhance.

> **V1**

Proposed acceptance scenario — The CN01 Branch Manager holds the stock discrepancy approval option. The manager may approve a 1 kg shortage recorded by someone else at CN01, but none at CN02.

### BR-517 · A3-R02
When no other eligible approver exists, a user who holds the approval right may confirm their own transaction with MFA and a reason. Mark the transaction and its log entry as not independently reviewed. A module may exclude specific transactions. The exception ends once another eligible approver exists. This amends BR-491 and BR-497.

> **V1**

Proposed acceptance scenario — Nam runs a café alone and confirms an expense with MFA and a reason. After Lan receives the approval option, Nam can no longer confirm Nam's own expenses.

### BR-518 · A3-R03
HR schedules the transfer within its scope and the system sends a role request to Organization Admin. The role tied to the old placement ends on the effective date. The new role starts only when approved and not before that date. Warn HR and Organization Admin while the request is pending. HR gains no right to grant roles. This completes BR-493 for transfers started by HR.

> **V1**

Proposed acceptance scenario — HR moves Lan from CN01 to CN02 on the 1st. CN01 access ends on the 1st. CN02 access starts on the 2nd, when Organization Admin approves.

### BR-519 · A3-R04
An administrator appointed by the requester within the last 24 hours cannot approve that requester's sensitive self-assignment. Lock the sole-administrator exception in BR-491 for 24 hours after the requester suspends or removes another administrator. Notify all administrators of the organization in both cases, including the one suspended or removed. Emergency suspension itself remains immediate under BR-468.

> **V1**

Proposed acceptance scenario — Lan appoints Hà at 09:00. Hà cannot approve Lan's Accountant role before 09:00 the next day, while Nam can.

### BR-520 · A3-R05
Use the BR-508 list for required MFA under BR-444, the 15-minute idle and 8-hour absolute limits in BR-458, and separate verification under BR-512 each time a sensitive role or option is granted to anyone. HR without sensitive permissions keeps the regular staff limits. HR delegated to manage accounts uses the sensitive limits. Platform Admin keeps its stricter limits. BR-813 sets the limits for approvals at a branch.

> **V1**

Proposed acceptance scenario — HR at CN01 receives the invitation option. MFA becomes required and the sensitive session limits apply from the next request.

### BR-521 · A4-Q01.1
The organization owns its business data. Each record has exactly one managing unit: the organization, a brand, a branch or a warehouse. The creator is kept only for traceability and gains no ownership or continuing access. Data stays with its managing unit when the creator moves or leaves. Personal profiles on the platform follow A2-Q02.

> **V1**

Proposed acceptance scenario — Lan records an expense at CN01 and later leaves. The expense still belongs to Mây Coffee and is managed by CN01.

### BR-522 · A4-Q01.2
The platform fixes the level for each record type as shown below. The creator selects only a specific unit within their scope. Employee records are managed at organization level, while assignments decide which HR users and managers see them. Head office expenses are visible only to assignments with organization scope. Other modules must state the level of each new record type.

| Level | Records |
|---|---|
| Organization | Legal entities, brands, employee records, ingredients, units, suppliers, head office expenses |
| Brand | Products, variants, menus |
| Branch | Opening hours, item availability, supply requests, branch receipts and expenses |
| Warehouse | Stock balances, receipts, issues, counts |

> **V1**

Proposed acceptance scenario — An Accountant limited to CN01 cannot see head office rent. HR at CN01 sees only employees assigned to CN01.

### BR-523 · A4-Q01.3
Keep one catalog of ingredients, units and suppliers for the whole organization. Products and menus remain separate by brand. This is a deliberate exception to BR-21 for these three catalogs only. Using a shared entry reveals no other brand's products, recipes, purchase prices or stock.

> **V1** · One shared catalog · **Enhance** · catalogs that differ by brand

Proposed acceptance scenario — Brands A and B both use the same fresh milk entry. A Brand A user cannot see which Brand B products use it.

### BR-524 · A4-Q01.4
Product Manager with organization scope manages ingredients and units. Managing suppliers is a predefined option granted by Organization Admin on a specific role assignment, using the BR-516 mechanism. Other users may find and use existing entries when their role needs them. Product Manager limited to a brand or branch cannot edit shared entries. Supplier bank details and purchase prices remain protected fields.

> **V1** · Controlled editing, provisional entries and merging (BR-735) · **Enhance** · requests from other roles

Proposed acceptance scenario — A Product Manager for Brand A can use fresh milk but cannot rename it.

### BR-525 · A4-Q01.5
Use one shared document. The sending unit is its managing unit and the receiving unit is recorded as a participant. Each side updates only its own part and can view the other part of that document. Send discrepancies to a holder of the approval option in BR-516. Sharing the document does not reveal the other unit's stock balance (BR-485).

> **V1**

Proposed acceptance scenario — K01 records 10 kg dispatched and CN01 records 9 kg received on the same document. CN01 cannot change the 10 kg or see K01's balance.

### BR-526 · A4-Q01.6
Record one owner or authorized representative verified by the platform. Use the record only for contact, exceptional recovery under BR-468, confirming a full export under BR-538 and confirming that the organization closes under BR-599. It grants no access (BR-464). A change requires separate verification, notice to the previous person and platform confirmation before it takes effect. BR-622 defines the evidence and BR-624 covers disputes. In V1 the platform checks the contact by hand and uses the email (BR-815).

> **V1** · One verified contact · **Enhance** · multiple owners and contributions (BR-144–BR-147)

Proposed acceptance scenario — Someone takes over the only Organization Admin account and submits a new owner. The previous person is notified and the change stays inactive until the platform confirms it.

### BR-527 · A4-Q02.1
Access to another unit's data comes only from a role assignment with a suitable scope. Managers cannot share data with each other directly. BR-528, BR-529, BR-531 and the shared document in BR-525 define the only built-in exceptions between units. BR-535 and BR-536 govern platform access.

> **V1** · Role assignments only · **Enhance** · sharing settings by data type (BR-21)

Proposed acceptance scenario — Lan at CN01 needs Brand A reports. Organization Admin assigns Report Viewer for Brand A. The CN02 manager cannot grant this.

### BR-528 · A4-Q02.2
Members with an active role assignment can see a basic directory of the organization's branches: name, address, work phone, opening hours and open or closed status. The directory contains no staff list, stock, revenue or orders. The employee directory in BR-300 remains Enhance.

> **V1**

Proposed acceptance scenario — Lan finds CN02's work phone but cannot open its staff list or revenue.

### BR-529 · A4-Q02.3
When preparing a supply request, a branch sees available or unavailable for each ingredient that warehouse supplies to it. Available means the available quantity is above zero and does not guarantee the requested amount. The warehouse confirms when it processes the request. Exact quantities stay hidden (BR-485).

> **V1** · Available or unavailable · **Enhance** · stock lookup between branches

Proposed acceptance scenario — K01 has 120 L of milk. CN01 sees only that milk is available, including through the API.

### BR-530 · A4-Q02.4
A user with branch scope sees only that branch's results. Comparing branches requires a role with brand or organization scope. V1 shows no averages or rankings to branch users because a small group reveals the others' results. BR-800 allows a comparison of a user's own branches.

> **V1** · Own results · **Enhance** · anonymous comparisons with enough branches

Proposed acceptance scenario — Brand A has two branches. Lan sees CN01 revenue but no brand average from which CN02 could be calculated.

### BR-531 · A4-Q02.5
Within the same organization, a manager sees the assignment at their own unit and an indicator that another assignment exists. The unit, role and schedule of the other assignment stay hidden unless the viewer's scope covers it. Never show an indicator for work at another organization (BR-375).

> **V1**

Proposed acceptance scenario — Hà works at CN01 and CN03. Lan at CN01 sees that another assignment exists, without CN03's name.

### BR-532 · A4-Q02.6
Only the brand and the branches handling that order may use the contact, and only to complete, support and reconcile it. Role and field permissions still apply. Do not use it for marketing or share it with another brand. Customer profiles and marketing consent belong to the customer group.

> **V1** · Per order · **Enhance** · customer profiles shared with consent (BR-271, BR-276)

Proposed acceptance scenario — A customer orders from Brand A at CN01. Brand B staff cannot find that phone number.

### BR-533 · A4-Q02.7
Show how many places use the entry before saving. Block archiving while it is in use. Lock an ingredient's base unit after its first transaction and require a new entry for a different base unit. Renaming is allowed, and earlier documents keep the recorded name. Log every change.

> **V1**

Proposed acceptance scenario — Milk has 120 L in stock. Changing its base unit from liter to bottle is refused.

### BR-534 · A4-Q03.1
Platform Admin sees the organization name and status, administrator contacts and technical usage such as account and branch counts, storage and system errors. Revenue, stock, employee and customer data are not visible by default.

> **V1**

Proposed acceptance scenario — A Platform Admin opens Mây Coffee and sees four branches and an active status, but no revenue.

### BR-535 · A4-Q03.2
Organization Admin grants a named support person read-only access with a chosen scope for at most 24 hours. Access ends automatically and can be revoked at any time. L4 data always stays hidden. Log every view and let the organization see that history.

> **V1** · Time-limited read-only access · **Enhance** · access linked to tickets and a session dashboard

Proposed acceptance scenario — Lan grants S01 access to K01 for 4 hours. S01 cannot open CN01 revenue, and access ends after 4 hours.

### BR-536 · A4-Q03.3
Two different platform staff must approve, with a reason, a scope and a time limit. Notify the organization as soon as access opens and log every view. The limits in BR-535 also apply. There is no exception for one person. When the platform has only one eligible person, wait for the organization's consent. BR-808 covers support access that exists at the same time.

> **V1**

Proposed acceptance scenario — A fault is corrupting stock at K01 and no administrator answers. Two platform staff approve 2 hours of access and Mây Coffee is notified at once.

### BR-537 · A4-Q03.4
No. Support gives guidance and an authorized user of the organization makes the change. Correct faults caused by the software through a separate technical procedure with approval, a log and notice to the organization. BR-625 defines that procedure.

> **V1**

Proposed acceptance scenario — S01 finds a wrong amount on an expense while viewing it. S01 cannot edit it and guides the CN01 Accountant instead.

### BR-538 · A4-Q03.5
Organization Admin requests the export with separate verification and the verified owner contact in BR-526 confirms it as described in BR-541. When both are the same person, that person verifies separately, all administrators are notified and the download opens after 24 hours. Encrypt the file and expire the download link. Exclude L4 data by default.

> **V1**

Proposed acceptance scenario — Lan requests a full export. Nothing can be downloaded until Nam, the verified owner contact, confirms.

### BR-539 · A4-Q03.6
Provide CSV files by record type with stable codes that link the files and a guide that explains each file and column. Do not deliver a raw database copy.

> **V1** · CSV on request · **Enhance** · scheduled and API exports

Proposed acceptance scenario — The expense file refers to branch code CN01, which appears in the branch file.

### BR-540 · A4-Q03.7
Use organization data only to operate the service and to produce anonymous totals that cannot identify an organization. Selling data, marketing and AI training require separate consent from the organization. Do not publish a total from a group too small to stay anonymous. Legal review of the service terms is required before launch.

> **V1**

Proposed acceptance scenario — A ward has one café on the platform. No average café revenue is shown for that ward.

### BR-541 · A4-R01
Send a one-time confirmation to the contact's verified phone or email. The contact may confirm or refuse and sees no business data. The request expires after 72 hours. During the 24-hour wait in BR-538, any notified administrator can also stop the export. Record every answer. BR-815 limits this to the email in V1.

> **V1**

Proposed acceptance scenario — Nam has no account and refuses the request through the link in the email. The export is cancelled and Lan is notified.

### BR-542 · A4-R02
Each employee has exactly one primary unit. HR covering that unit edits the shared details. Other HR users edit only the assignment in their own unit. HR with organization scope may edit every record. The first assignment sets the primary unit. If the primary assignment ends while others remain, the oldest active assignment becomes primary until HR with organization scope changes it.

> **V1**

Proposed acceptance scenario — Hà's primary unit is CN01. HR at CN03 can change Hà's CN03 assignment but not Hà's phone.

### BR-543 · A5-Q01.1
Support organization, brand and branch. A setting uses only the levels listed for it in BR-544. A business with one branch enters a shared value once.

> **V1** · Three levels · **Enhance** · devices and branch groups

Proposed acceptance scenario — A single café enters each price once at brand level and its branch uses it.

### BR-544 · A5-Q01.2
The platform fixes the list below. A setting that does not allow an own value cannot be replaced at a lower level, including through the API. Each module adds its settings to this list. BR-809 allows one legal entity in V1.

| Setting | Shared value | Own value allowed |
|---|---|---|
| Currency, time zone | Organization | No |
| Default legal entity | Organization | No in V1 (BR-11) |
| Name, logo | Brand | No in V1 (BR-23) |
| Item price | Brand | Branch |
| Items on sale | Brand | Branch |
| Opening hours, business-day cutoff, service modes | None | Set per branch (BR-31, BR-36–BR-37) |
| MFA, session limits | Platform | No (BR-458, BR-508) |

> **V1** · Fixed list · **Enhance** · locks chosen by the organization

Proposed acceptance scenario — CN07 can have its own milk coffee price but cannot set another currency.

### BR-545 · A5-Q01.3
Keep own values. Places that follow the shared value change with it. Before saving, list which places will change and which keep an own value.

> **V1**

Proposed acceptance scenario — The brand price rises from 30,000 to 35,000 VND. Nine branches change and CN07 keeps 45,000.

### BR-546 · A5-Q01.4
Provide a "use shared value" action that removes the own value and follows later changes. An own value equal to the shared value is still an own value. Always show where the current value comes from.

> **V1**

Proposed acceptance scenario — CN07 chooses the shared price of 35,000. When the brand price later becomes 38,000, CN07 follows.

### BR-547 · A5-Q01.5
A new branch follows the shared values from the start and enters only settings that belong to the branch. Do not copy shared values into the branch.

> **V1** · Follow shared values · **Enhance** · branch templates

Proposed acceptance scenario — CN11 is created and shows brand prices at once. Its opening hours are empty and must be entered.

### BR-548 · A5-Q01.6
Set a brand price and allow an own branch price where needed. Creating, changing or removing either price requires the price approval option in BR-516 with a scope that covers the affected places. BR-553 defines the approval. M10 defines detailed pricing.

> **V1** · Brand and branch prices · **Enhance** · price lists by time, channel or holiday

Proposed acceptance scenario — A user with price approval only for CN07 can approve its own price but not the brand price.

### BR-549 · A5-Q01.7
Use one menu per brand. Product Manager chooses which branches sell each item within their scope. BR-661 sets the default. Branch Manager may only pause and resume an item its branch sells (BR-502). Show "not sold here" separately from "paused".

> **V1**

Proposed acceptance scenario — CN02 has no oven, so Product Manager removes croissants there. The CN02 manager cannot switch them back on.

### BR-550 · A5-Q02.1
The role responsible for each group of settings changes it within its assigned scope, as listed below. Other roles may view a setting when their work needs it. Each module names the responsible role for its own settings.

| Group | Responsible |
|---|---|
| Currency, time zone, legal entity | Organization Admin |
| Name, logo | Brand Admin |
| Items, items on sale | Product Manager |
| Prices | Product Manager proposes, a price approver approves (BR-516) |
| Opening hours, business-day cutoff, service modes | Branch Manager |

> **V1**

Proposed acceptance scenario — The CN01 manager changes CN01 opening hours. The same manager cannot change CN02 hours or the currency.

### BR-551 · A5-Q02.2
Apply a change as soon as it is saved, or as soon as it is approved when approval is required. Exceptions are the time zone and business-day cutoff in BR-556.

> **V1** · Immediate · **Enhance** · scheduled changes

Proposed acceptance scenario — A price approved at 22:30 after closing is the price used when CN01 opens the next morning.

### BR-552 · A5-Q02.3
Items already added keep the price recorded when they were added. Items added later use the new price. Never recalculate closed orders. BR-674 defines order edits and BR-570 cancellations.

> **V1**

Proposed acceptance scenario — Table 4 orders two milk coffees at 30,000 VND and one more after the price becomes 35,000. The total is 95,000 VND.

### BR-553 · A5-Q02.4
Only prices, the legal entity, receiving accounts (BR-702) and tax settings (BR-710) need approval in V1. A holder of the price approval option approves prices and another Organization Admin approves the legal entity. The requester cannot approve their own change, except under BR-517. The old value stays in force until approval. Other changes are logged without approval.

> **V1** · Fixed list · **Enhance** · configurable approval

Proposed acceptance scenario — Product Manager proposes 35,000 VND. Orders keep using 30,000 VND until an approver accepts it.

### BR-554 · A5-Q02.5
Block the later save when the value has changed since that person opened it. Show the current value, who changed it and when, then require a new review before saving. The same check applies when an approver opens a proposal whose original value has changed.

> **V1**

Proposed acceptance scenario — Lan saves 35,000 VND. Nam, who still sees 30,000, tries to save 32,000. The save is blocked and Lan's value is shown.

### BR-555 · A5-Q02.6
Keep a history of each setting with the actor, time, old value and new value. Restoring an earlier value creates a new change that follows the same rights and approval. It never erases later history.

> **V1** · Restore one setting · **Enhance** · restore a full set

Proposed acceptance scenario — Restoring the 30,000 VND price waits for approval like any other price change.

### BR-556 · A5-Q02.7
Lock the currency after the organization's first transaction. A new time zone or business-day cutoff applies from the next business day. Earlier transactions keep their recorded business day, time and amount.

> **V1**

Proposed acceptance scenario — CN01 moves its cutoff from 00:00 to 02:00 on the 5th. A sale at 00:30 on the 5th keeps its original business day.

### BR-557 · A5-Q03.1
Provide a guided checklist that saves progress and can be completed in any order. Each entry opens the normal settings screen. Show each user the entries they may complete and who is responsible for the rest.

> **V1** · Guided checklist · **Enhance** · business templates and file import

Proposed acceptance scenario — Lan completes the branch address, leaves and returns the next day. The checklist still shows opening hours as missing.

### BR-558 · A5-Q03.2
Require only the data below. Modules may add a requirement only when their function cannot work without it.

| Level | Required | Can wait |
|---|---|---|
| Organization | Name, active Organization Admin, currency, time zone | Legal entity until an operation needs it (BR-09) |
| Brand | Name, one item with an approved price | Logo |
| Branch | Name, address, opening hours, business-day cutoff, one service mode, one item on sale, one person with an active role | Warehouse (BR-65), own prices |

> **V1**

Proposed acceptance scenario — A café with no warehouse and no logo can activate CN01 once the required data exists.

### BR-559 · A5-Q03.3
Block activation of that branch only. Show each missing entry and the responsible role. Other branches keep working.

> **V1**

Proposed acceptance scenario — CN02 has no opening hours. Its activation is refused with the missing entry shown, and CN01 is unaffected.

### BR-560 · A5-Q03.4
Organization Admin or a Brand Admin authorized to create branches under BR-34 activates it by a deliberate action. A complete checklist never activates a branch automatically. Log who activated it and when.

> **V1**

Proposed acceptance scenario — CN02 is complete a week before opening. It stays in draft until Lan activates it.

### BR-561 · A5-Q03.5
A draft branch accepts settings and lets staff view its menu, prices and their own rights. It refuses orders, payments and stock movements. Draft data never appears in business reports.

> **V1** · Draft branch · **Enhance** · separate practice environment

Proposed acceptance scenario — A cashier at draft CN02 sees the menu but cannot submit an order.

### BR-562 · A5-Q03.6
On an active branch, block the removal of required data and allow only a replacement. If it becomes missing for another reason, stop only the affected operation and notify the responsible role. Do not suspend the branch automatically.

> **V1**

Proposed acceptance scenario — The only person with a role at CN01 leaves. CN01 stays active and Organization Admin is asked to assign someone.

### BR-563 · A5-Q03.7
Suggest VND, the Asia/Ho_Chi_Minh time zone, a 00:00 business-day cutoff and both dine-in and takeaway. The user confirms or changes them. When opening hours pass midnight, ask whether the cutoff should move.

> **V1** · Vietnam defaults · **Enhance** · defaults by country

Proposed acceptance scenario — CN01 enters hours of 18:00 to 02:00 and is asked to review the 00:00 cutoff.

### BR-564 · A5-R01
Yes. V1 records orders in a browser and staff confirm payment by hand, as listed below. This needs a connection. It does not bring back the dedicated POS app (APP-03, M11) or offline processing. The two new roles extend the catalog in A3-Q02. A.6 defines how a branch works with them, while M13, M20 and M22 define order, payment and shift details.

| V1 | Enhance |
|---|---|
| Staff create orders in a browser for dine-in and takeaway | Customers order by QR, website or app |
| Staff mark cash or bank transfer as received | Payment gateway, cards and wallets with automatic confirmation |
| Order and item cancellation with a reason, sales shifts and cash counts | Delivery and connected partner channels. BR-770 covers platform orders typed in by staff |
| Service Staff and Cashier roles with branch scope | Kitchen display, station routing and kitchen printing |
| E-invoices through one provider (BR-707) | Several e-invoice providers |

> **V1** · Browser orders and manual payment confirmation · **Enhance** · self-ordering, payment gateway and delivery

Proposed acceptance scenario — A guest at CN01 orders two milk coffees and pays by transfer. Staff record the order and mark 60,000 VND as received.

### BR-565 · A6-Q01.1
Yes. Cashier creates orders and confirms payment. Service Staff create orders and add items but cannot confirm payment. Both roles have branch scope and one person may hold both. Neither role includes the rights marked with a dash below.

| Action | Service Staff | Cashier |
|---|:---:|:---:|
| Create an order, add items | ✅ | ✅ |
| Confirm payment received | — | ✅ |
| Approve cancelling a sent item | — | — |
| Change a price | — | — |

> **V1**

Proposed acceptance scenario — Hà takes the order at table 4 but cannot mark it paid. Nam, the cashier, can.

### BR-566 · A6-Q01.2
Service Staff and Cashier see all open orders at their branch and may continue an order someone else created. Record who performed each action. Service Staff see no revenue totals and no orders from other branches.

> **V1**

Proposed acceptance scenario — Hà goes on a break. Another staff member adds an item to table 4, recorded under that person's name.

### BR-567 · A6-Q01.3
Set payment timing by service mode. The default is payment after for dine-in and before for takeaway. Branch Manager may change it for the branch. With payment before, items go to preparation only after payment is confirmed. With payment after, an order cannot close until it is paid or cancelled.

> **V1**

Proposed acceptance scenario — A takeaway order at CN01 stays off the preparation list until Nam confirms payment.

### BR-568 · A6-Q01.4
Show one shared web list per branch of items to make, oldest first, with quantity, options, notes and table. Service Staff and Cashier may mark an item done or undo a mistake. Preparation staff use one of these two roles in V1. BR-693 adds a filter by preparation area.

> **V1** · Shared preparation list · **Enhance** · kitchen display, stations and printing

Proposed acceptance scenario — Two milk coffees for table 4 appear once on the list and leave it when marked done.

### BR-569 · A6-Q01.5
Branch Manager keeps a simple table list for the branch. Each table has at most one open order, except as allowed by BR-692, and shows as free or in use. A dine-in order must have a table when the branch has a table list. A branch without tables needs no list.

> **V1** · Table list, moving to a free table (BR-673) · **Enhance** · floor plan, reservations and merging tables

Proposed acceptance scenario — Table 4 has an open order. A second order for table 4 is refused and the open one is offered instead.

### BR-570 · A6-Q01.6
Staff may remove an item before it is sent to preparation. After it is sent, cancellation needs a reason and approval from a holder of the item cancellation option under BR-516. The requester cannot approve their own request, except under BR-517. Keep the cancelled item, reason, requester and approver in the order history.

> **V1**

Proposed acceptance scenario — Nam asks to cancel a coffee already being made. It stays on the bill until Lan approves.

### BR-571 · A6-Q01.7
Confirming payment for a sales order at the assigned branch is an ordinary permission. Cashier uses the regular staff limits of 30 minutes idle and 12 hours in total, and MFA is optional. Refunds, cancelling a paid order and receipts or expenses outside an order remain sensitive. BR-577 covers cash moved during a shift. This amends BR-508.

> **V1**

Proposed acceptance scenario — Nam is idle for 20 minutes and can still confirm a payment. A refund by Nam is refused without the matching permission and MFA.

### BR-572 · A6-Q02.1
A shift belongs to one cashier at one branch with one cash drawer. A cashier has at most one open shift at a time. Two cashiers working together have two shifts and keep their cash apart.

> **V1** · One cashier per drawer · **Enhance** · shared drawers

Proposed acceptance scenario — Nam and Hà both collect money at noon. A shortage in Nam's shift does not appear in Hà's.

### BR-573 · A6-Q02.2
A cashier must have an open shift before confirming any payment, including bank transfers. Opening requires the opening cash, which may be zero. Creating orders needs no shift. Every payment and refund records its shift.

> **V1**

Proposed acceptance scenario — Nam has not opened a shift. Nam can create an order but the payment confirmation is refused.

### BR-574 · A6-Q02.3
The cashier enters the counted cash before the system shows the expected cash and the difference. The submitted count cannot be edited. BR-717 covers cash that goes to the branch safe. List bank transfers separately for comparison with the bank account. They are not part of the cash count. The table shows the calculation.

| Entry | Example |
|---|---:|
| Opening cash | 500,000 VND |
| Cash received for orders | + 2,000,000 VND |
| Cash refunded | − 0 VND |
| Cash added or taken out | − 50,000 VND |
| Expected cash | 2,450,000 VND |
| Counted cash | 2,400,000 VND |
| Difference | − 50,000 VND |

> **V1** · Count before comparison · **Enhance** · count by banknote, printed reports and bank matching

Proposed acceptance scenario — Nam submits 2,400,000 VND and only then sees the expected 2,450,000 VND.

### BR-575 · A6-Q02.4
Record every surplus or shortage with a reason. The shift closes so the cashier can leave. A holder of the shift difference option under BR-516 reviews it later. Cashiers cannot review their own shift, except under BR-517. The system never deducts pay.

> **V1** · Review every difference · **Enhance** · difference thresholds

Proposed acceptance scenario — Nam closes with a 50,000 VND shortage and goes home. Lan reviews it the next morning.

### BR-576 · A6-Q02.5
Unpaid orders stay open at the branch and do not block closing. The payment counts in the shift of the cashier who collects it. Show the number of open orders when closing.

> **V1**

Proposed acceptance scenario — Table 4 stays after Nam closes at 15:00. Hà collects 95,000 VND at 15:30 in Hà's shift.

### BR-577 · A6-Q02.6
Yes. The cashier records the amount, direction and reason. It changes the expected cash at once and goes to a holder of the expense approval option for review, even after the shift closes. If refused, the amount becomes part of the shift difference. This record is a shift statement, not an expense document. Someone with the matching permission creates the expense after approval.

> **V1**

Proposed acceptance scenario — Nam takes 50,000 VND to buy ice. Lan refuses it because there is no receipt, and the shift shows a further 50,000 VND shortage.

### BR-578 · A6-Q02.7
The shift stays open. Remind the cashier and Branch Manager after the business-day cutoff. Branch Manager may count the cash and close it on the cashier's behalf, and the log names both people. A cashier cannot open a new shift while the old one is open. Revenue follows the payment time and the cutoff in BR-37, not the closing time.

> **V1**

Proposed acceptance scenario — Nam forgets to close on the 5th. Lan counts and closes it on the 6th. Sales stay on the 5th.

### BR-579 · A6-Q03.1
An active branch is open, paused or closed. Keep these states separate from its lifecycle, as shown below. Dine-in and takeaway share one state in V1.

| Group | Question answered | Values |
|---|---|---|
| Lifecycle | Does this branch exist to do business? | Draft, active, archived |
| Operation | Is it serving guests now? | Open, paused, closed |

> **V1** · Three operating states · **Enhance** · a state per channel

Proposed acceptance scenario — CN01 loses power. It becomes paused and stays an active branch.

### BR-580 · A6-Q03.2
The branch opens and closes by its opening hours. Branch Manager may open longer, close early or pause with a reason. Opening longer or closing early lasts until the next scheduled change. A pause lasts until someone with the right reopens the branch.

> **V1** · Weekly hours with manual changes · **Enhance** · holiday schedules

Proposed acceptance scenario — Lan extends CN01 to 23:00 tonight. Tomorrow it closes at 22:00 as usual.

### BR-581 · A6-Q03.3
Refuse new orders and added items. Continue preparing items already sent, taking payment, approved cancellation, closing shifts, stock work and settings. The server applies this rule to every channel and API request.

> **V1**

Proposed acceptance scenario — CN01 is paused with three tables seated. All three can pay, but none can add a drink.

### BR-582 · A6-Q03.4
Show that the connection is lost and stop submissions. Never save orders on the device for later sending. The branch may write orders on paper. After reconnection, a cashier first checks whether the order already exists, then enters it as a late entry with a reason. Allow late entries only for the current or previous business day, unless BR-629 extends the limit after a platform outage, and always mark them. Record them as shown below.

| Late entry | How it is recorded |
|---|---|
| Actual time | Entered by the cashier |
| Entry time | Recorded by the system |
| Price | The price in force at the actual time |
| Business day | Based on the actual time |
| Shift | The shift of the cashier who took the money (BR-586) |

> **V1**

Proposed acceptance scenario — An order taken on paper at 19:20 is entered at 20:15. It uses the 19:20 price and shows as a late entry.

### BR-583 · A6-Q03.5
Pausing requires a reason and an expected reopening time. Show both to Brand Admin and Organization Admin and notify them. Remind Branch Manager when the expected time passes and the branch is still paused.

> **V1** · Internal notices · **Enhance** · notices to customers

Proposed acceptance scenario — CN01 expects to reopen at 20:00. At 20:01 Lan is reminded that it is still paused.

### BR-584 · A6-Q03.6
Only a person who already holds the needed role or approval option may act. Organization Admin may assign several Branch Managers to one branch or grant one approval option to a shift lead. Never pass rights automatically by seniority. Warn Organization Admin when a branch has nobody, or only one person, able to approve item cancellation.

> **V1** · Permanent grants in advance · **Enhance** · temporary substitutes

Proposed acceptance scenario — Lan is away. Hà, a shift lead with the item cancellation option, approves Nam's request.

### BR-585 · A6-Q03.7
After the cutoff, create a summary for Branch Manager with the sales and refund figures in BR-782, open shifts, unpaid orders, shift differences awaiting review and late entries. Update it when later entries change the day. Do not lock the data or stop the next day from starting. BR-726 closes a month separately.

> **V1** · Daily summary · **Enhance** · locking a closed day

Proposed acceptance scenario — Lan is ill. CN01 still opens the next morning and the summary shows one open shift.

### BR-586 · A6-R01
A late entry names the cashier who took the money and counts in that person's shift. If that shift is already closed, recalculate its difference and send it for review again. Record who entered it separately. This amends the shift row of BR-582.

> **V1**

Proposed acceptance scenario — Hà enters an order for which Nam took 60,000 VND. It counts in Nam's shift and Hà's shift does not change.

### BR-587 · A6-R02
The cashier requests a refund with a reason. A holder of the refund approval option under BR-516 approves it. The requester cannot approve it, except under BR-517. A cash refund leaves the requester's open shift. Keep the original payment and link the refund to it. BR-706 defines partial refunds and refunds by bank transfer.

> **V1**

Proposed acceptance scenario — A takeaway guest receives the wrong drink. Nam requests a 30,000 VND refund and returns the cash only after Lan approves.

### BR-588 · A6-R03
When Organization Admin assigns Branch Manager, suggest the "Branch approval" set in BR-729. Organization Admin confirms or removes each one, and nothing is granted without that confirmation. The setup checklist in BR-557 shows a branch without an approver but does not block activation.

> **V1**

Proposed acceptance scenario — Lan becomes Branch Manager of CN02. The administrator keeps two suggested options and removes refunds.

### BR-589 · A7-Q01.1
Use a long pause with an expected reopening date. Staff, roles, settings and stock stay in place. Do not send the reminder in BR-583 before the expected date. Archive only a branch that stops doing business.

> **V1**

Proposed acceptance scenario — CN02 closes for two months of renovation and reopens with the same code, staff and reports.

### BR-590 · A7-Q01.2
Block archiving until the work below is settled, and show each remaining entry with its responsible role. For closing only, V1 allows the branch to transfer stock out to the warehouse that supplies it, or to another warehouse of the same organization when none does. This amends BR-75. BR-761 limits it to warehouses of the same legal entity. Archive the branch's own warehouse under BR-78 once it is empty.

| Remaining work | How it is settled |
|---|---|
| Unpaid orders | Collect payment or cancel with approval |
| Open shifts | Count the cash and close |
| Differences, refunds and other pending approvals | Approve or refuse |
| Branch stock | Transfer it out or record an approved loss |
| Transfers in transit | Receive or return |

> **V1**

Proposed acceptance scenario — CN02 has 20 kg of coffee. Archiving is refused until the coffee is received at K01 or an approved loss is recorded.

### BR-591 · A7-Q01.3
Only Organization Admin archives a branch, with separate verification and a reason. Brand Admin and Branch Manager may request it and settle remaining work within their rights. Notify all administrators of the organization.

> **V1** · One branch at a time · **Enhance** · scheduled and bulk archiving

Proposed acceptance scenario — Lan, Branch Manager of CN02, requests archiving. Nothing changes until Organization Admin verifies and confirms.

### BR-592 · A7-Q01.4
End roles and options scoped only to that branch on the archive date. Keep other assignments, wider roles and employment. Remind HR about employees left without an assignment.

> **V1**

Proposed acceptance scenario — Hà works at CN01 and CN02. After CN02 is archived, Hà keeps the CN01 role.

### BR-593 · A7-Q01.5
Roles with brand or organization scope may view it read-only within their existing rights. Reports for earlier periods still include the branch. New orders, stock movements and settings are refused. A correction to an earlier record follows the rules of its own module.

> **V1**

Proposed acceptance scenario — The brand report for last year still includes CN02 revenue. The former CN02 cashier can no longer open it.

### BR-594 · A7-Q01.6
Organization Admin returns it to draft with the same code and history. It must pass the setup checklist, receive new role grants and be activated again. Never restore former roles or options automatically (BR-496).

> **V1**

Proposed acceptance scenario — CN02 reopens after a year. A former manager who has left the company regains no access.

### BR-595 · A7-Q01.7
Organization Admin archives a brand only after all its branches are archived. The brand's menu, items and prices become read-only. End roles scoped only to that brand.

> **V1** · After all branches are archived · **Enhance** · moving branches to another brand (BR-41)

Proposed acceptance scenario — Brand B still has CN04 active. Archiving Brand B is refused and CN04 is shown.

### BR-596 · A7-Q02.1
Only at the organization's request, for overdue service fees, for a breach of the service terms or for a security incident. Record the reason, the person and the scope. Notify Organization Admins and the verified owner contact. The organization can see the reason and how to resolve it. BR-796 adds the end of a trial without a service agreement.

> **V1**

Proposed acceptance scenario — A Platform Admin tries to suspend Mây Coffee without a reason. The action is refused.

### BR-597 · A7-Q02.2
Give 7 days of notice, then switch the organization to read-only. Each branch switches after its own business-day cutoff and never during selling hours. In read-only, refuse new orders and records. Still allow viewing, payment of open orders, closing of open shifts and a full export under BR-538. Restore normal use once the fee is settled. Never withhold data to collect a fee. BR-612 covers an organization that never pays.

> **V1** · Notice, then read-only · **Enhance** · automatic reminders by plan

Proposed acceptance scenario — Notice ends on the 10th at noon. CN01 keeps selling and becomes read-only after its cutoff that night.

### BR-598 · A7-Q02.3
Block the affected account or scope at once, without prior notice. Block the whole organization only when the incident cannot be contained more narrowly, and record why. Notify Organization Admins and the owner contact immediately. Restoration follows BR-496 and BR-468.

> **V1**

Proposed acceptance scenario — Lan's account is taken over. It is blocked and all sessions end, while every branch keeps selling.

### BR-599 · A7-Q02.4
Organization Admin requests closing with separate verification. The verified owner contact confirms as described in BR-541. When both are the same person, that person verifies separately and the waiting period in BR-601 gives time to cancel. Notify all administrators. The platform closes an organization only under BR-612. BR-807 covers an organization that is restricted.

> **V1**

Proposed acceptance scenario — A closing request is sent from a stolen account. Nam, the owner contact, refuses and nothing changes.

### BR-600 · A7-Q02.5
Archive every branch under BR-590 and offer a full export. The organization may decline the export, and that choice is recorded. Explain that it must keep its own legally required records after closing. Unpaid service fees are handled under the contract and do not block closing or export.

> **V1** · Export files · **Enhance** · direct transfer to another provider

Proposed acceptance scenario — Mây Coffee owes one month of fees. It can still export its data and request closing.

### BR-601 · A7-Q02.6
After confirmation, keep the organization read-only for 30 days. Only Organization Admins have access, and they may view, export or cancel the request. Cancelling returns the organization to use, and each archived branch still reopens under BR-594. After 30 days the organization is closed and nobody in it has access. BR-607 decides what happens to its data. BR-804 pauses the wait during a dispute freeze.

> **V1**

Proposed acceptance scenario — On day 20 an administrator cancels the request. Mây Coffee becomes usable and CN01 returns as a draft when reopened.

### BR-602 · A7-Q02.7
End every membership in the closed organization. Personal accounts and memberships in other organizations stay valid (BR-267). Remove the closed organization from the user's selection list and refuse old links to it.

> **V1**

Proposed acceptance scenario — Hà also works at Lá Tea. After Mây Coffee closes, Hà signs in and sees only Lá Tea.

### BR-603 · A7-Q03.1
The platform sets one period for each record type and applies it to every organization, starting with the values below. These values are provisional until legal review before launch, and the platform may change them afterwards. Each module states the period for its new record types.

| Record type | Period |
|---|---|
| Financial records, orders, payments, shifts, stock movements | 10 years from the end of the financial year |
| Former employees' personal contact details | 30 days after employment ends |
| Customer contacts on an order | 90 days after the order is completed, then anonymized |
| Invitations never activated | 30 days after expiry |
| Unused draft branches | Until the organization deletes them |

> **V1** · Fixed periods by record type · **Enhance** · longer periods chosen by the organization

Proposed acceptance scenario — Ninety days after an order is completed, its phone number is gone while its items and amount remain.

### BR-604 · A7-Q03.2
Keep them for 10 years from the end of their financial year, without separating shorter classes. The organization keeps any record that the law requires permanently outside the system. Archiving a branch does not shorten the period.

> **V1**

Proposed acceptance scenario — CN02 is archived in 2027. Its 2026 payments stay available until the end of 2036.

### BR-605 · A7-Q03.3
Thirty days after employment ends, delete personal details that are no longer needed, such as private contacts and home address. Keep the name, employee code, employment dates, actions on records and documents the law requires, each for its own period. Rejoining within 30 days reuses the existing details. The personal account on the platform is separate (BR-267).

> **V1**

Proposed acceptance scenario — Hà left two months ago. The home address is gone and past payments still show who confirmed them.

### BR-606 · A7-Q03.4
Each holder handles its own data, as listed below, after verifying the requester. The answer states what was deleted, what is kept and why. One holder never deletes or reveals the data of another. Legal review sets the response deadline.

| Requester | Data | Handled by |
|---|---|---|
| Employee | Employee record in an organization | That organization |
| Account holder | Personal account on the platform | The platform |
| Customer | Contact recorded on an order | The organization that took the order |

> **V1** · Requests handled by staff · **Enhance** · self-service privacy portal

Proposed acceptance scenario — Hà asks Mây Coffee to delete everything. The answer explains that payment records stay and Hà's work at Lá Tea is not mentioned.

### BR-607 · A7-Q03.5
Lock the data for 90 days after closing. Nobody in the organization has access. During that time the verified owner contact may obtain one full export through the confirmation in BR-541. Send a final notice before deletion, then delete the organization's data. Keep only what the platform needs to prove the contract, the closing and the deletion.

> **V1**

Proposed acceptance scenario — On day 60 Nam asks for the export. It is delivered, and the data is still deleted after day 90.

### BR-608 · A7-Q03.6
Do not edit backups. Each backup expires after 30 days. After restoring a backup, apply every deletion made since that backup before users can access the system.

> **V1**

Proposed acceptance scenario — A backup from ten days ago is restored. An address deleted five days ago does not reappear.

### BR-609 · A7-Q03.7
Run deletion automatically on schedule. Organization Admin may place a hold on specific records because of a dispute or a request from a competent authority, with a reason. Held records are not deleted, and BR-611 limits how long a hold lasts. Log the record type, number and time of each deletion without the deleted content.

> **V1** · Scheduled deletion with holds · **Enhance** · deletion certificates

Proposed acceptance scenario — A shortage in Nam's shift is disputed. A hold keeps that shift's records past their period.

### BR-610 · A7-R01
A person may close their account when no membership is active. An account with no active membership and no sign-in for 24 months receives a notice and is deleted 30 days later. Signing in during that time keeps it. Records in organizations keep their own names and codes for their own periods. The 24 months await legal review with BR-603.

> **V1**

Proposed acceptance scenario — Hà has worked nowhere for 24 months. A notice is sent, nobody signs in and the account is deleted 30 days later.

### BR-611 · A7-R02
Review each hold every 180 days. Organization Admin renews it with a reason. After two unanswered reminders the hold ends and normal deletion resumes. A hold requested by a competent authority ends only when that request ends.

> **V1**

Proposed acceptance scenario — A dispute over a shift is settled and nobody renews the hold. After two reminders the shift follows its normal period.

### BR-612 · A7-R03
After 90 days read-only under BR-597, send a 30-day closing notice to Organization Admins and the owner contact. If the fee is still unpaid, the platform closes the organization and BR-607 applies. Payment before that day restores normal use. Export stays available until the closing day. The service terms must state this rule before launch. BR-802 applies the same periods to a trial without an agreement. BR-805 pauses these periods during a dispute freeze.

> **V1**

Proposed acceptance scenario — Mây Coffee pays on day 25 of the notice. It returns to normal use and no data is lost.

### BR-613 · A8-Q01.1
Show log entries by role and scope, as listed below. Reading an entry about a transaction grants no right to open the full record or its reports. Platform staff read an organization's log only through BR-535 or BR-536.

| Reader | Content |
|---|---|
| Organization Admin | Sign-ins, rights, security, organization settings, exports, platform access |
| Brand Admin | Brand, menu and price changes in scope |
| Branch Manager | Item cancellations, refunds, shifts and pauses at the branch |
| Accountant | Changes to financial records in scope |
| Every user | Their own sign-in activity |

> **V1** · Existing roles by scope · **Enhance** · a dedicated auditor role

Proposed acceptance scenario — Lan at CN01 sees CN01 cancellations and no entry about a suspended employee at CN03.

### BR-614 · A8-Q01.2
Nobody can change a log entry or delete it early, including Organization Admin and platform staff. Add a correction as a new entry. Entries are deleted only automatically at the end of their period, subject to holds.

> **V1**

Proposed acceptance scenario — An administrator tries to remove the entry about their own role grant through the API. The server refuses it.

### BR-615 · A8-Q01.3
Log a fixed list of important events, as shown below. Each entry follows BR-515 and names the person, time, scope and result. Each module adds its own important events to this list.

| Group | Events |
|---|---|
| Access | Sign-in, failure, password change, MFA added or removed |
| Rights | Grant, revocation, suspension, sole-administrator exception |
| Settings | Prices, items on sale, opening hours, currency |
| Money | Item cancellation, refund, shift difference, drawer movement, self-confirmation |
| Stock | Adjustment, receipt discrepancy, loss |
| Data | Sensitive field view, export, scheduled deletion, hold |
| Platform | Support access, emergency access, suspension, closing |

> **V1**

Proposed acceptance scenario — A milk coffee price changes from 30,000 to 3,000 VND. The log shows who proposed it, who approved it and when.

### BR-616 · A8-Q01.4
Keep access and security logs for 2 years. Keep the change history of a business record for as long as the record itself under BR-603. These periods await the same legal review. After an organization closes, BR-607 applies to its logs.

> **V1**

Proposed acceptance scenario — An expense changed in 2026 still shows its history in 2035. A sign-in from 2026 is no longer listed.

### BR-617 · A8-Q01.5
Show the old and new values, with personal data masked and L4 data replaced by a note that it changed. The examples below apply to every reader. The full value is never stored in the log.

| Change | Display |
|---|---|
| Item price | 30,000 → 3,000 VND |
| Personal phone | `******6789` → `******1234` |
| Citizen ID | Changed |

> **V1**

Proposed acceptance scenario — HR corrects an employee's phone. The log shows only the last four digits before and after.

### BR-618 · A8-Q01.6
Only Organization Admin exports the log, for a chosen period and with separate verification. The export uses the same masking as the screen and is itself logged. Other readers view and filter on screen.

> **V1** · File export · **Enhance** · sending logs to external systems

Proposed acceptance scenario — Lan, a Branch Manager, filters CN01 refunds on screen but has no export action.

### BR-619 · A8-Q01.7
Send the fixed alerts below to every Organization Admin. When an organization has only one administrator, also send them to the owner contact, because that account may be the one taken over. An alert contains no business data. Nobody in the organization can turn these alerts off. Alerts go to the email on file (BR-815).

| Alert | Example |
|---|---|
| Administrators | Organization Admin added or removed |
| Sign-in security | MFA removed or a new device on an administrator account |
| Exceptions | Sole-administrator exception used |
| Large actions | Full export or closing requested |
| Platform | Emergency access opened |

> **V1** · Fixed alerts · **Enhance** · alerts chosen by the organization and anomaly detection

Proposed acceptance scenario — Mây Coffee has one administrator. MFA is removed from that account and Nam, the owner contact, is alerted.

### BR-620 · A8-Q02.1
Use three platform roles, as listed below, on accounts separate from business accounts (BR-272). One person may hold several roles, but every action that needs approval needs two different people. The platform must have at least two eligible people before launch. BR-803 assigns incidents, maintenance and restore tests.

| Role | May do | May not do |
|---|---|---|
| Platform Admin | Create, suspend and close organizations under the rules, propose staff | View business data by default or approve their own request |
| Support | Guide users, use granted support access | Change business data or open emergency access |
| Reviewer | Approve emergency access, recovery, data correction and staff appointments | Approve their own request |

> **V1** · Three roles · **Enhance** · regional support teams

Proposed acceptance scenario — A Support user tries to close an organization through the API. The server refuses it.

### BR-621 · A8-Q02.2
A Platform Admin proposes a role change and a Reviewer who is another person approves it. Every platform account uses phishing-resistant MFA (BR-446). Revoke the access of a departing person on the same day. Create the first two accounts during deployment and record who approved them.

> **V1** · Two-person appointment · **Enhance** · temporary staff rights

Proposed acceptance scenario — A Platform Admin proposes a Support role for a new colleague. Access starts only after another person approves.

### BR-622 · A8-Q02.3
The owner contact confirms through the verified phone or email. The platform matches the evidence below. A Platform Admin and a Reviewer who are two different people approve. Notify the former administrator and wait 24 hours, then grant the new administrator and revoke the former one. If the old account may be taken over, block it first under BR-598. If the owner contact cannot be reached or somebody objects, treat the case as a dispute under BR-624. BR-806 covers a dispute freeze during the wait. BR-815 limits the contact to the email in V1.

| Business type | Evidence to match |
|---|---|
| Company | Business registration and the representative's identity document |
| Household business | Household business registration and the owner's identity document |
| Individual | Identity document and details of earlier service payments |

> **V1** · Manual verified process · **Enhance** · case management tool

Proposed acceptance scenario — Someone calls at 21:00 claiming to own Mây Coffee. Nothing changes because the owner contact has not confirmed.

### BR-623 · A8-Q02.4
Use a copy only to check one case. Encrypt it as L4 data and limit it to the people handling that case. Delete it 30 days after the case closes. Keep only the document type, who checked it, the date and the result.

> **V1**

Proposed acceptance scenario — A recovery case closed 40 days ago. The case shows that an identity document was checked, and the copy is gone.

### BR-624 · A8-Q02.5
Freeze only the high-impact actions below and keep daily business running. The platform does not decide who owns the organization. Lift the freeze when the parties agree in writing or a competent authority decides. Opening or lifting a freeze needs two platform staff and is notified to every known party. BR-635 sets the evidence and time limit.

| Frozen | Still working |
|---|---|
| Changing the owner contact | Orders and payments |
| Full export | Stock work |
| Closing the organization | Staff assignments and ordinary role grants |
| Adding or removing an Organization Admin | Reports within existing rights |

> **V1**

Proposed acceptance scenario — Two partners dispute Mây Coffee. CN01 keeps selling and a full export request is refused.

### BR-625 · A8-Q02.6
Write the correction and its reason, have a Reviewer who is another person approve it, test it on a copy and back up before running it. Record the number of records and the values before and after under BR-617. Notify each affected organization. Correct issued financial records with an adjusting entry and keep the original numbers.

> **V1**

Proposed acceptance scenario — A fault doubled one stock receipt. The correction adds an adjusting entry, and K01 can see why its balance changed.

### BR-626 · A8-Q02.7
Organization Admin confirms only that the person works there. Platform support verifies the identity, a Reviewer approves, and the system notifies the old phone and email. After 24 hours without an objection, reset the sign-in methods and end all earlier sessions. Organization Admin never resets a personal account directly (BR-453). A person without any organization goes through identity verification alone. BR-815 limits the notice to the email in V1.

> **V1** · Assisted recovery · **Enhance** · electronic identity verification

Proposed acceptance scenario — Someone pretends to be Hà. The real Hà sees the notice on the old email and objects, so the reset stops.

### BR-627 · A8-Q03.1
Rank each incident at one of the three levels below. A first response means that a named person has taken the incident and reported its status, not that it is fixed. The critical level needs an on-call rota before launch.

| Level | Example | First response |
|---|---|---|
| Critical | Data leak, data loss or no branch can sell | 1 hour, day and night |
| Major | One main function fails, such as closing shifts | 4 hours, 07:00–22:00 |
| Minor | A report column is misaligned | Next working day |

> **V1** · Three levels · **Enhance** · service commitments by plan

Proposed acceptance scenario — At 02:30 no branch can sign in. The on-call person takes the incident before 03:30.

### BR-628 · A8-Q03.2
At most 15 minutes. Tell each affected organization which period was lost so that branches can add late entries under BR-582. Technical design must confirm this target before it appears in the service terms.

> **V1**

Proposed acceptance scenario — The server fails at 12:15. Data is restored to 12:00 or later and branches re-enter the missing orders.

### BR-629 · A8-Q03.3
Restore orders, payments and shifts within 4 hours. Reports and exports may return later. Branches use paper meanwhile. When an outage passes a business day, the platform extends the late-entry limit in BR-582 for the affected branches. Technical design must confirm this target before it appears in the service terms.

> **V1** · Restore within 4 hours · **Enhance** · standby system in another region

Proposed acceptance scenario — An outage starts at 12:15. Cashiers can confirm payments again by 16:15, while reports return in the evening.

### BR-630 · A8-Q03.4
Encrypt backups and keep them in a separate place, with access separate from the main system. Restore one as a test every 90 days and record the time it took and the data recovered. Backups expire under BR-608.

> **V1** · Separate tested backups · **Enhance** · independent security test programme

Proposed acceptance scenario — An attacker gains the main server account. That account cannot delete the backups.

### BR-631 · A8-Q03.5
Publish status on a page hosted outside the main system. Message Organization Admins when a critical or major outage starts and ends. After a critical incident, share its cause and the prevention steps within 5 working days.

> **V1**

Proposed acceptance scenario — The main system is down. The status page still opens and shows the latest update.

### BR-632 · A8-Q03.6
Within 24 hours of confirming a leak, tell each affected organization which data and period are involved, what has been done and what it should do. Notify authorities and individuals within the legal deadline. Counsel confirms the deadline and who must notify before launch. Give the organization the information it needs to inform its employees and customers.

> **V1**

Proposed acceptance scenario — A leak affects Mây Coffee only. Lá Tea receives no message about Mây Coffee's data.

### BR-633 · A8-Q03.7
Announce it 3 days ahead and run it between 02:00 and 05:00 Vietnam time. Tell branches that sell during that window separately so they can prepare paper orders. Urgent security fixes may run earlier, with notice as soon as possible.

> **V1**

Proposed acceptance scenario — Maintenance is planned for Friday at 02:00. Organization Admins are told by Tuesday at 02:00.

### BR-634 · A8-R01
An invitation for ordinary roles is valid for 7 days. An invitation for Organization Admin or a role that is sensitive under BR-508 is valid for 24 hours. When one invitation carries both kinds, use 24 hours. A resend starts a new period and cancels the old link.

> **V1**

Proposed acceptance scenario — Hà opens a Service Staff invitation on day 8. It is refused and Hà asks for a new one.

### BR-635 · A8-R02
Freeze under BR-624 only when the claimant provides initial evidence of the kinds listed in BR-622. The freeze ends after 30 days unless a party shows that an agreement, a lawsuit or an authority's review is in progress. Each extension lasts at most 30 days and needs the same proof. Starting, extending and ending a freeze need two platform staff.

> **V1**

Proposed acceptance scenario — A former employee claims Mây Coffee without any document. No freeze starts and the full export continues.

### BR-636 · A8-R03
Build V1 in the three stages below. V1 is complete only after stage 3, and no V1 decision moves to Enhance because of its stage. Safeguards needed for real customer data belong to stage 1: tenant isolation, encryption, MFA, scoped permissions, logs and tested backups. Until stage 3, platform staff handle export, deletion and closing requests by a written two-person procedure. Each later module assigns its V1 work to a stage.

| Stage | Goal | Main content |
|---|---|---|
| 1 | One café sells for a full day | Setup, accounts, MFA, roles, menu, prices, orders, payments, shifts, encryption, logs, backups |
| 2 | A chain runs several branches | Warehouses, supply requests, several brands, delegation, transfers between branches, archiving |
| 3 | The platform serves many organizations | Support access, full export, suspension, closing, automatic retention, status page |

> **V1**

Proposed acceptance scenario — The first café starts using stage 1. Its data is encrypted and backed up, although central warehouse supply is not available yet.

### BR-637 · B1-Q01.1
Support prepared items and ready-made items. A prepared item goes to the preparation list in BR-568. A ready-made item is handed over directly and never enters that list. The kind cannot change after the first sale.

> **V1** · Prepared and ready-made items · **Enhance** · sale by weight or time

Proposed acceptance scenario — Table 4 orders a milk coffee and a bottle of water. Only the coffee appears on the preparation list.

### BR-638 · B1-Q01.2
Require a name, kind, category and sales unit to save an item. Require an approved price before it can be sold (BR-548, BR-553). A photo and description are optional. Warn about a duplicate name in the same brand and still allow saving.

> **V1** · Core details, photo and description · **Enhance** · languages, video, file import and copying between brands

Proposed acceptance scenario — An item is saved without a price. Staff cannot order it, and the API refuses it too.

### BR-639 · B1-Q01.3
The system gives each item a code that is unique in the organization, never changes and is never reused. A separate optional field holds the café's own earlier code, which must be unique within the brand when used.

> **V1** · Automatic code · **Enhance** · barcode scanning

Proposed acceptance scenario — An item is discontinued. A new item with the same name receives another code.

### BR-640 · B1-Q01.4
Each brand has its own categories with at most two levels. An item belongs to exactly one category, so category totals never count a sale twice. A category that still contains items cannot be deleted. Moving an item to another category affects later sales only, and earlier sales keep the recorded category.

> **V1**

Proposed acceptance scenario — Bạc xỉu moves from Coffee to Milk drinks in June. The May report still counts it under Coffee.

### BR-641 · B1-Q01.5
Keep the item's own state apart from its state at each branch, as shown below. Staff can order it only when it is on sale, sold at that branch, not paused and has an approved price. A discontinued item stays on earlier orders and reports and can return to sale.

| Level | State | Changed by |
|---|---|---|
| Item | Draft, on sale, discontinued | Product Manager |
| Branch | Sold here or not sold here | Product Manager (BR-549) |
| Branch | Paused or resumed | Branch Manager (BR-502) |

> **V1**

Proposed acceptance scenario — Milk coffee is discontinued. The CN01 manager cannot resume it, and last month's report still shows its sales.

### BR-642 · B1-Q01.6
Product Manager may choose allergens from a common list. Record one of three results: contains the listed allergens, checked and contains none of them, or not declared. An empty entry always shows "not declared" and never "none". Show this to staff when they take an order. The platform does not verify what the organization declares.

> **V1**

Proposed acceptance scenario — A guest with a peanut allergy asks about an item with no entry. Staff see "not declared" and ask the kitchen.

### BR-643 · B1-Q01.7
Link a ready-made item to one entry in the shared catalog (BR-523) with the same unit. Selling one deducts one from the branch's stock source when the branch tracks inventory (BR-65). An item without a link can still be sold and shows as not tracked. BR-738 sets when stock is deducted. This work belongs to build stage 2.

> **V1**

Proposed acceptance scenario — CN01 tracks stock and sells one bottle of water. Its balance falls from 24 to 23.

### BR-644 · B2-Q01.1
A size belongs to one item and has its own price. An item without sizes has one price. An option changes how the item is made. Reports count sizes and options separately under the item.

> **V1**

Proposed acceptance scenario — CN01 sells 30 M and 20 L milk teas. The report shows one item with 50 cups and both size counts.

### BR-645 · B2-Q01.2
Option groups belong to a brand and can be attached to many items. An item may leave out specific options of a group. Options and their amounts are never shared between brands (BR-523).

> **V1** · Shared groups per brand · **Enhance** · photos for options

Proposed acceptance scenario — Pudding is added to the topping group. All 20 milk teas using the group offer it, except one that leaves it out.

### BR-646 · B2-Q01.3
Each group has a minimum, a maximum and optional defaults. Staff cannot send an item until every required group is complete, and the server checks the same limits. The same option may be chosen more than once only when the group allows it.

> **V1** · Limits per group · **Enhance** · choices that depend on other choices

Proposed acceptance scenario — A milk tea is sent without a size. It is refused, and the size group is highlighted.

### BR-647 · B2-Q01.4
Each size has its own price. An option may add a fixed amount of zero or more, the same for every item and size that uses it. Size prices and surcharges need the approval in BR-553 and may have an own value at a branch (BR-548). The table shows one cup.

| Choice | Amount |
|---|---:|
| Size L | 40,000 VND |
| 50% sugar, less ice | 0 VND |
| Pearls | 5,000 VND |
| Cheese foam | 10,000 VND |
| Total | 55,000 VND |

> **V1** · Fixed surcharge · **Enhance** · surcharges by size and free toppings

Proposed acceptance scenario — A pearl surcharge changes from 5,000 to 6,000 VND. New orders keep 5,000 VND until an approver accepts it.

### BR-648 · B2-Q01.5
Branch Manager may pause and resume one option or one size at the branch, as with an item in BR-502. When a required group no longer has enough choices, the item cannot be ordered there until one returns. A paused default is not selected automatically, and staff must choose another.

> **V1**

Proposed acceptance scenario — CN01 pauses pearls. Milk tea still sells there with other toppings, and CN02 still offers pearls.

### BR-649 · B2-Q01.6
Allow a short note on each item, shown on the preparation list. A note never changes the price. A separate allergy mark stands out on the list and on the item. Options also declare allergens under BR-642, and staff see the result for the item together with its chosen options. Notes follow the same retention as order contacts in BR-603.

> **V1**

Proposed acceptance scenario — A guest with a milk allergy orders fruit tea with cheese foam. The order screen shows that the chosen foam contains milk.

### BR-650 · B2-Q01.7
Earlier orders keep the recorded option names and amounts (BR-552). Before saving, show how many items use the group. An option or size that has been sold can only be discontinued and never deleted.

> **V1**

Proposed acceptance scenario — Pudding is discontinued. Yesterday's receipt still shows pudding at 7,000 VND.

### BR-651 · B3-Q01.1
Support fixed combos and combos with a choice in each slot. A combo belongs to one brand, has a category, states and branches like an item (BR-640, BR-641, BR-549), and needs at least two slots.

> **V1** · Fixed and slot combos · **Enhance** · combos by group or time, buffets and suggestions from an order

Proposed acceptance scenario — Mây Coffee creates a breakfast combo with a drink slot and a food slot, sold only at CN01.

### BR-652 · B3-Q01.2
Each slot lists the allowed items with their size, an optional default and an optional extra amount. The guest chooses exactly one item for each slot. Options of the chosen item still follow their own groups and limits (BR-646). A combo cannot contain another combo.

> **V1** · One item per slot · **Enhance** · combos inside combos

Proposed acceptance scenario — The drink slot allows milk coffee M, peach tea M and milk tea M with 5,000 VND extra. Size L is refused.

### BR-653 · B3-Q01.3
A combo has one price, plus the extra amounts of chosen items and the surcharges of chosen options. The combo price and extra amounts need approval and may have an own value at a branch, like other prices (BR-548, BR-553). Changing the single price of a component does not change the combo price. BR-670 finds outdated combos.

| Choice | Amount |
|---|---:|
| Breakfast combo | 45,000 VND |
| Change to milk tea M | + 5,000 VND |
| Add pearls | + 5,000 VND |
| Total | 55,000 VND |

> **V1**

Proposed acceptance scenario — Milk coffee rises to 35,000 VND. The breakfast combo stays at 45,000 VND until somebody changes it.

### BR-654 · B3-Q01.4
Divide the combo price in proportion to the single prices in force at that branch when ordered. Round each share to the nearest dong and add any remaining difference to the component with the highest single price, so the shares always equal the combo price. Extra amounts and surcharges go to their own component and are not divided. Store the result on the order and never recalculate it.

| Component | Single price | Allocated revenue |
|---|---:|---:|
| Milk coffee M | 30,000 VND | 24,545 VND |
| Egg sandwich | 25,000 VND | 20,455 VND |
| Total | 55,000 VND | 45,000 VND |

> **V1**

Proposed acceptance scenario — The coffee report counts one milk coffee with 24,545 VND from the combo.

### BR-655 · B3-Q01.5
Offer only items that can be ordered at that branch under BR-641. When a slot has no such item left, the combo cannot be ordered there until one returns. If only the default is unavailable, staff choose another allowed item.

> **V1**

Proposed acceptance scenario — CN01 pauses both foods in the slot. The breakfast combo stops there and CN02 keeps selling it.

### BR-656 · B3-Q01.6
Each component is a separate line that names its combo. Prepared items go to the preparation list and ready-made items do not (BR-637). A replacement keeps the combo price and only changes the extra amount. Handle changes as shown below, and use BR-587 when the order is already paid.

| Situation | Handling |
|---|---|
| Whole combo cancelled before sending | Staff may remove it |
| Whole combo cancelled after sending | Approval under BR-570 |
| A component runs out after sending | Replace it with another allowed item in the slot |
| No replacement is possible | Remove that component with approval, and reduce or refund its allocated amount |

> **V1**

Proposed acceptance scenario — The sandwich runs out after sending and nothing can replace it. Lan approves, and 20,455 VND is taken off the bill.

### BR-657 · B4-Q01.1
Staff browse by category or search by name or code. Search ignores accents and letter case. It covers items and combos sold at the branch, including paused ones.

> **V1**

Proposed acceptance scenario — Nam types "ca phe sua" and finds "Cà phê sữa".

### BR-658 · B4-Q01.2
Product Manager with brand scope sets the order of categories and items once for the brand. Every branch shows the same order. A new item appears last in its category until somebody moves it.

> **V1**

Proposed acceptance scenario — Hà moves from CN01 to CN02 and finds milk coffee in the same position.

### BR-659 · B4-Q01.3
V1 has no selling hours for items. Branch Manager pauses and resumes an item by hand under BR-502. A paused item stays paused until somebody resumes it, including on the next day.

> **V1** · Pausing by hand · **Enhance** · weekly selling hours for each item

Proposed acceptance scenario — Lan pauses the sandwich at 10:00. It is still paused at 07:00 the next day until Lan resumes it.

### BR-660 · B4-Q01.4
Show or hide each item as listed below. Branch Manager may give a short reason when pausing. The server applies the same rule when an order is sent, so an item paused in the meantime is refused with its name.

| Situation | Ordering screen |
|---|---|
| Can be ordered | Normal |
| Paused at the branch | Greyed, with the reason if given |
| No approved price | Hidden from staff and reported to Product Manager |
| Not sold at the branch | Hidden |
| Draft or discontinued | Hidden |

> **V1**

Proposed acceptance scenario — Egg coffee is paused with the reason "no eggs". Staff see it greyed and can tell the guest why.

### BR-661 · B4-Q01.5
By default an item or combo is sold at every branch of its brand, including branches created later. Product Manager records the branches that do not sell it. Changing this list applies at once under BR-551. This follows the shared-value rule in BR-547.

> **V1**

Proposed acceptance scenario — Croissants are not sold at CN02. A new CN05 sells them from the start.

### BR-662 · B4-Q01.6
Offer a read-only page for each branch, opened by a link or QR code without sign-in. It shows names, photos, descriptions, prices at that branch, paused items and declared allergens. BR-772 adds branch details. It takes no orders and contains only L1 data (BR-510). The page is off until Product Manager turns it on for a branch. This work belongs to build stage 2.

> **V1** · Read-only branch menu · **Enhance** · menus by channel or area, several languages, printed designs and self-ordering

Proposed acceptance scenario — A price is approved at CN07. The CN07 page shows the new price and other branch pages do not change.

### BR-663 · B5-Q01.1
Yes. The price on the menu is the amount the guest pays. BR-707–BR-712 separate the tax for invoices and reports. Verify rates, taxable items and invoice wording against current rules before launch.

> **V1**

Proposed acceptance scenario — Milk coffee shows 30,000 VND. The guest pays 30,000 VND whatever tax applies.

### BR-664 · B5-Q01.2
Prices of items, sizes and combos are whole dong above zero. Option surcharges and extra amounts in combos may be zero. Warn when an amount is not a multiple of 500 VND and still allow saving. Never use a zero price to give an item away. BR-675 defines free items.

> **V1**

Proposed acceptance scenario — A price of 30,300 VND shows a warning and can be saved. A price of 0 VND is refused.

### BR-665 · B5-Q01.3
When a new price differs from the current one by more than 50%, warn both the proposer and the approver with the old price, new price and percentage. The approver must confirm that warning separately. The rule covers items, sizes, surcharges, combos and own prices at a branch. BR-669 covers first prices.

> **V1**

Proposed acceptance scenario — Hà proposes 3,500 instead of 35,000 VND. Nam sees an 88% drop from 30,000 VND and must confirm it separately.

### BR-666 · B5-Q01.4
Product Manager chooses the items, raises or lowers them by an amount or percentage and picks the rounding. The preview shows every result as in the table and lists own branch prices and combos that will not change. Send it for one approval, where the approver may remove single items. This work belongs to build stage 2.

| Item | Old price | Raised 10% | Rounded to 1,000 VND |
|---|---:|---:|---:|
| Milk coffee | 30,000 | 33,000 | 33,000 |
| Bạc xỉu | 32,000 | 35,200 | 35,000 |
| Peach tea | 38,000 | 41,800 | 42,000 |

> **V1** · Bulk change with preview · **Enhance** · spreadsheet import and scheduled changes

Proposed acceptance scenario — Twenty-five items rise by 10%. Nam removes one and approves the other 24 in one step.

### BR-667 · B5-Q01.5
V1 uses one price for both service modes. A café that charges for packaging may create an option with a surcharge under BR-647.

> **V1** · One price · **Enhance** · prices by service mode

Proposed acceptance scenario — Milk coffee costs 30,000 VND at a table and to take away.

### BR-668 · B5-Q01.6
No. When a cost changes, the branch uses its own price under BR-548 and waits for approval. Nobody types a price while taking an order. BR-770 allows the total of a platform order.

> **V1** · Approved prices only · **Enhance** · market prices with sale by weight

Proposed acceptance scenario — Nam sends an order with a price of 20,000 VND through the API. The server ignores it and uses the approved price.

### BR-669 · B5-R01
For a first price, show the lowest and highest prices in the same category. When the new price is below half the lowest or above twice the highest, warn the proposer and the approver, who must confirm the warning separately as in BR-665. When the category has no other price, state that there is nothing to compare.

> **V1**

Proposed acceptance scenario — Coffee prices run from 25,000 to 45,000 VND. A new coffee at 3,500 VND shows a warning.

### BR-670 · B5-R02
When the price of a component changes, list the affected combos and notify Product Manager. Warn when a combo costs the same as or more than its cheapest allowed components bought singly at that branch. Never change a combo price automatically. This work belongs to build stage 2.

> **V1**

Proposed acceptance scenario — Single prices fall to a total of 44,000 VND while the combo stays at 45,000 VND. Product Manager is warned.

### BR-671 · C1-Q01.1
Track the order, its payment and each item separately, as listed below. A ready-made item counts as done when it is sent. An order closes when it is paid and every item is done or cancelled. A closed order never reopens, and later mistakes are handled by refund (BR-587). BR-690 covers items that nobody marked.

| Aspect | Values |
|---|---|
| Order | Open, closed, cancelled |
| Payment | Unpaid, paid, partly refunded, fully refunded |
| Each item | Waiting to be sent, in preparation, done, cancelled |

> **V1** · Three separate states · **Enhance** · scheduled preparation

Proposed acceptance scenario — A takeaway order is paid while one drink is still being made. It stays open until the drink is done.

### BR-672 · C1-Q01.2
Give each order a short number that restarts at 1 every business day at each branch, for calling guests. Also give it a permanent code that is unique in the organization, for lookup. Numbers of cancelled orders are not reused that day.

> **V1**

Proposed acceptance scenario — CN01 calls order 27 today and had another order 27 yesterday. Their permanent codes differ.

### BR-673 · C1-Q01.3
Yes. Service Staff or Cashier moves an open order to a free table at the same branch. Items, states and history stay, and the preparation list shows the new table. This amends BR-569.

> **V1** · Move to a free table · **Enhance** · merging tables, splitting bills and moving items between orders

Proposed acceptance scenario — Order 27 moves from table 4 to table 9. Table 4 becomes free and staff bring the coffee to table 9.

### BR-674 · C1-Q01.4
Decide by risk, as shown below. Approval comes from a holder of the item cancellation option (BR-570). Mark a changed item clearly on the preparation list and keep both versions in the history. An item on a paid order cannot be changed, except for a combo replacement under BR-656.

| Change | Item not done | Item done |
|---|---|---|
| Amount rises or stays the same | Staff may change it | Approval needed |
| Amount falls | Approval needed | Approval needed |
| Note only, such as less ice | Staff may change it | Not possible, order a new item |

> **V1**

Proposed acceptance scenario — Hà changes a cup from M to L before it is made. No approval is needed. Changing L to M waits for Lan.

### BR-675 · C1-Q01.5
Reduce an order by an amount or percentage, or give an item away. Choose a reason from a fixed list, such as slow service, faulty item, regular guest or staff. A holder of the discount option under BR-516 approves it, and requesters cannot approve their own request except under BR-517. For reports, divide an order discount between its items in proportion to their amounts. The table shows the other rules. Log every discount. BR-765 covers promotions approved in advance.

| Rule | Content |
|---|---|
| Original price | Stays on the order, and reports show the reduction separately |
| Number | At most one discount per order, plus free single items |
| Limit | Never more than the order total, and a full reduction counts as a free order |
| After payment | No discount, use a refund (BR-587) |

> **V1** · Approved discounts by reason · **Enhance** · promotion codes and automatic promotions

Proposed acceptance scenario — Lan gives table 9 a cake worth 25,000 VND for slow service. The bill does not rise and the report shows 25,000 VND given away.

### BR-676 · C1-Q01.6
Every submission carries its own identifier. When the server receives the same one again, it returns the earlier result and creates nothing new. Apply this to new orders, added items, payments, discounts and refunds. This is how sales meet BR-462. BR-691 covers an order that changes during payment.

> **V1**

Proposed acceptance scenario — The network is slow and Nam presses send twice. One order exists and two cups are made, not four.

### BR-677 · C1-Q01.7
Cancel the unpaid order with the reason "guest left" and the approval in BR-570. Items already made count as a loss and not as revenue. The daily summary shows the number and value of walkouts, with the staff who served and requested them.

> **V1**

Proposed acceptance scenario — Table 9 leaves a 65,000 VND bill. Lan approves the cancellation, the table becomes free and the summary shows one walkout.

### BR-678 · C2-Q01.1
A table has a name that is unique in the branch, an optional area, an optional number of seats and a display order. The number of seats is information only and never blocks an order. Branch Manager maintains the list (BR-569).

> **V1** · Table list with areas · **Enhance** · drawn floor plan

Proposed acceptance scenario — Lan adds table 7 in the garden with 4 seats. Staff may still open an order there for 5 guests.

### BR-679 · C2-Q01.2
For each table in use, show the time since its order opened, the number of items not done, the longest waiting time of those items and the unpaid amount. Staff may sort the list by waiting time. All figures come from orders, so nobody enters anything extra. Service Staff see the amount of an open order but no branch total (BR-566).

> **V1** · Waiting times on the table list · **Enhance** · alarms and time targets

Proposed acceptance scenario — Table 7 has two items not done, the oldest sent 25 minutes ago. It appears first when sorted by waiting time.

### BR-680 · C2-Q01.3
Not in V1. The done mark on the preparation list (BR-568) is the last step for an item. Reports show time until done and never call it time until served.

> **V1** · Done mark only · **Enhance** · served mark

Proposed acceptance scenario — A coffee is marked done at 19:08. The order needs no further mark before it can close.

### BR-681 · C2-Q01.4
Not in V1. Everyone with a sales role at the branch serves every table (BR-566), and each action records who did it.

> **V1** · Shared tables · **Enhance** · areas for each person, handover and guest calls to staff

Proposed acceptance scenario — Hà opens table 4 and another employee adds an item. The history names both.

### BR-682 · C2-Q01.5
Branch Manager may add side tables such as 4A and 4B, and each has its own order. A group using several tables has one order at one table with a note on the order naming the others. Those other tables still show as free in V1, so the table list shows the order note next to the table in use.

> **V1**

Proposed acceptance scenario — A group of 12 sits at tables 5 and 6. The list shows table 5 in use with the note "also table 6".

### BR-683 · C2-Q01.6
Branch Manager may rename a table at any time, and earlier orders keep the recorded name. A table can stop being used only when it has no open order. Delete only a table that was never used.

> **V1**

Proposed acceptance scenario — Table 4 becomes G4 today. Yesterday's order still says table 4.

### BR-684 · C2-Q01.7
Show a provisional bill for one order with its items, options, discounts and total, clearly marked "Provisional, not paid". The screen shows nothing from other orders. A provisional bill is neither proof of payment nor a tax invoice.

> **V1**

Proposed acceptance scenario — Hà shows table 3 its bill of 185,000 VND. The guest cannot see table 4 on that screen.

### BR-685 · C3-Q01.1
No. The café keeps its own reservation book. Reservations by staff, waitlists and online booking are Enhance.

> **Enhance**

Proposed acceptance scenario — A guest calls to book table 7 for 19:00. Staff write it down, and the table list in V1 does not hold the table.

### BR-686 · C3-Q01.2
No. Staff enter the order when it should be made. Orders held until a pickup time and online advance orders are Enhance.

> **Enhance**

Proposed acceptance scenario — Ten coffees are ordered by phone for 14:00. Staff enter the order at 13:45.

### BR-687 · C3-Q01.3
No. Staff call the short order number in BR-672. A public page or dedicated screen with order numbers is Enhance.

> **Enhance**

Proposed acceptance scenario — Order 27 is done. Nam calls number 27 at the counter.

### BR-688 · C3-Q01.4
No. A café may sell a buffet ticket as an ordinary item. Items taken by the guest are then not recorded, so stock is not deducted for them. Prices by guest or time are Enhance.

> **Enhance**

Proposed acceptance scenario — Two adult buffet tickets are sold as two items. The dishes taken do not appear on the order.

### BR-689 · C3-Q01.5
No. An open dine-in order already lets a guest pay when leaving (BR-567). Deposits, card holds and stored bottles are Enhance.

> **Enhance**

Proposed acceptance scenario — A guest orders four rounds on one open order and pays once at 23:00.

### BR-690 · C3-R01
When a dine-in order is paid, ask the cashier whether everything was served. A yes marks the remaining items done and closes the order. Record these marks as confirmed at payment and leave them out of preparation-time reports. A no keeps the order open. A takeaway order always waits for the real done mark.

> **V1**

Proposed acceptance scenario — Table 3 pays with one item unmarked. Nam confirms that everything was served, and the table becomes free.

### BR-691 · C3-R02
A payment confirms one exact version and amount of the order. If the order has changed since the amount was shown, refuse the confirmation and show the new total with the changed items. The cashier then collects the correct amount and confirms again.

> **V1**

Proposed acceptance scenario — Nam shows 65,000 VND and Hà adds a 25,000 VND cake. The confirmation is refused and 90,000 VND is shown.

### BR-692 · C3-R03
Allow a new order at a table when every open order there is already paid. The table becomes free when all of its orders are closed. Moving to another table under BR-673 moves all of them together. This amends BR-569.

> **V1**

Proposed acceptance scenario — Table 4 has paid for two coffees that are being made. Hà opens a second order for a cake.

### BR-693 · D1-Q01.1
Branch Manager may create preparation areas and assign categories to them. The branch still has one list, and each device shows one area or all of them. Items whose category has no area appear in every view. A branch without areas works as before (BR-568).

> **V1** · Filter by area · **Enhance** · stations with routing and several steps

Proposed acceptance scenario — The kitchen device shows only food. A new category without an area still appears there until somebody assigns it.

### BR-694 · D1-Q01.2
Offer two views: by order, or added up by identical item, size and options. An item with a note or allergy mark always stands alone. In the added-up view, marking some units done completes the oldest orders first.

> **V1**

Proposed acceptance scenario — Six identical milk coffees show as one line. Marking four done completes the four oldest cups.

### BR-695 · D1-Q01.3
New and changed items appear by themselves within 5 seconds under a normal connection, with a sound that each device can turn off. When the connection is lost, show a large warning and the time of the last update.

> **V1**

Proposed acceptance scenario — The kitchen loses its connection at 08:05. The screen warns that the list was last updated at 08:05.

### BR-696 · D1-Q01.4
Anyone using the list may mark an item "cannot be made" with a reason. Sales staff at the branch are alerted to offer another item (BR-674) or request cancellation (BR-570). The mark changes neither the bill nor the item's availability. Suggest that Branch Manager pauses the item.

> **V1**

Proposed acceptance scenario — The kitchen runs out of eggs. Hà is alerted, the guest chooses another item and the bill changes only then.

### BR-697 · D1-Q01.5
After payment, staff may print a receipt from the browser on 58 mm, 80 mm or A4 paper. V1 prints nothing by itself. The receipt follows the table below and uses the names and prices recorded on the order.

| On the receipt | Not on the receipt |
|---|---|
| Branch name, address, order number, order code, time | Cost prices |
| Items, sizes, options, quantities, prices | Allergy marks and notes |
| Discounts, total, payment method | Guest phone number |
| The line "Not a tax invoice" | Data from other orders |

> **V1** · Receipt from the browser · **Enhance** · preparation tickets, cup labels, automatic printing and custom designs

Proposed acceptance scenario — A guest asks for a receipt for order 27. It shows 65,000 VND and the line "Not a tax invoice".

### BR-698 · D1-Q01.6
Mark every further print as a copy with its print time, and log who printed it. A receipt of a refunded order shows the refund. The system records that printing was requested and cannot confirm that paper came out.

> **V1**

Proposed acceptance scenario — The printer jams and Nam prints again. The second paper says that it is a copy.

### BR-699 · E1-Q01.1
Record cash, bank transfer and further methods that the organization names, such as a bank card terminal or an e-wallet. The cashier confirms every method by hand. Only cash counts in the drawer, and the shift lists the other methods separately (BR-574). V1 is not connected to card terminals or wallets.

> **V1** · Methods confirmed by hand · **Enhance** · payment gateways, points and gift cards

Proposed acceptance scenario — A guest pays 185,000 VND on the bank's card terminal. Nam records "Card terminal" and the drawer amount does not change.

### BR-700 · E1-Q01.2
Yes, in one confirmation. The parts must add up exactly to the order total, and the order is either fully paid or unpaid. BR-728 covers a transfer of the wrong amount.

> **V1** · Several methods in one confirmation · **Enhance** · splitting bills by guest and deposits

Proposed acceptance scenario — An order of 185,000 VND is paid with 100,000 in cash and 80,000 by transfer. The confirmation is refused because 5,000 VND is missing.

### BR-701 · E1-Q01.3
The cashier may enter the cash received, or choose a common amount, and sees the change. The entry is optional. Only the amount kept counts in the drawer. Refuse an amount below the cash due.

> **V1**

Proposed acceptance scenario — A guest hands over 200,000 VND for 65,000 VND. The screen shows 135,000 VND change and the drawer rises by 65,000 VND.

### BR-702 · E1-Q01.4
Show a QR code on screen with the receiving account, exact amount and order code. The code does not confirm payment. Adding or changing a receiving account needs separate verification (BR-512), approval by another Organization Admin except under BR-517, and a notice to all administrators. The previous account stays in use until approval. A receiving account belongs to the organization and may be set for each branch. Technical design confirms the QR standard and bank support.

> **V1** · QR with amount, confirmed by hand · **Enhance** · automatic confirmation

Proposed acceptance scenario — Someone uses a stolen administrator account to change the receiving account. The old account stays in use and the other administrators are notified.

### BR-703 · E1-Q01.5
The cashier confirms a transfer only after seeing it in the café's own bank account or bank notice. The confirmation screen says so and never treats a guest's screenshot as proof. The organization arranges a way to view incoming transfers without the right to send money. The daily summary lists transfers by amount and order code for later comparison.

> **V1** · Checked by the cashier · **Enhance** · automatic matching with the bank

Proposed acceptance scenario — A guest shows a successful transfer screen. No money has arrived, so Nam does not confirm.

### BR-704 · E1-Q01.6
The cashier requests a correction with a reason, and a holder of the shift difference option approves it (BR-575). Recalculate the expected cash of the shift. For a closed shift, send the difference for review again as in BR-586. Keep both methods in the history. The amount and the recorded time cannot be changed.

> **V1**

Proposed acceptance scenario — Nam records 65,000 VND as cash instead of a transfer. After approval, the expected cash falls by 65,000 VND.

### BR-705 · E1-Q01.7
Accountant or Branch Manager marks the payment as not received, with a reason. The order stays closed, and the amount appears as uncollected with its shift and cashier. If the money arrives later, mark it as received. The system never deducts pay. This applies to every method other than cash.

> **V1**

Proposed acceptance scenario — The bank statement has no 65,000 VND for order 27. The report shows 65,000 VND uncollected instead of received.

### BR-706 · E1-Q01.8
Refund chosen items or an amount, with the approval in BR-587. An item is refunded at the amount actually paid for it after discounts. All refunds of one order together never exceed what was paid, and the order shows as partly or fully refunded. Record the refund method. Cash leaves the open shift of the requester. For a transfer, someone with the right to send money does so at the bank and records the bank reference. BR-799 covers refunds made by a delivery platform.

> **V1**

Proposed acceptance scenario — One of five drinks was wrong and cost 27,000 VND after a discount. The refund is 27,000 VND, not the menu price of 30,000 VND.

### BR-707 · E2-Q01.1
Connect to one e-invoice provider. The organization signs its own contract with the provider and registers its legal entity (BR-08–BR-09), and the platform sends sales data on its behalf. Organization Admin turns the function on for each legal entity after checking the obligation with a tax adviser. When it is off, show clearly that no invoice is issued. Before launch, confirm with the provider and a tax adviser that a browser-based system qualifies under current rules.

> **V1** · One provider · **Enhance** · several providers

Proposed acceptance scenario — Mây Coffee turns invoices on for its company. Its sales go to the provider under that company's tax code.

### BR-708 · E2-Q01.2
Create the invoice automatically when payment is confirmed, once for each paid order. Use the items, discounts and amounts recorded on the order. The receipt (BR-697) then also shows the lookup code of the invoice when it is available. A tax adviser confirms the exact time of issue, especially for guests who pay before being served.

> **V1**

Proposed acceptance scenario — Nam confirms 65,000 VND for order 27. One invoice of 65,000 VND is created without any further action.

### BR-709 · E2-Q01.3
By default, issue the invoice as a sale to a consumer, with the wording the rules require. When a guest asks for a company invoice, the cashier enters the tax code, name, address and email before confirming payment. Collect only the fields the invoice needs, use them for nothing else and keep them with the invoice (BR-604).

> **V1** · Entered by the cashier · **Enhance** · buyers enter their own details

Proposed acceptance scenario — A guest asks for a company invoice after paying. Staff correct the invoice under BR-712 instead of issuing a second one.

### BR-710 · E2-Q01.4
Keep tax settings for each legal entity: the calculation method, the rate of each tax group and the start date. Assign each item, option and combo part to a tax group. Accountant proposes a setting and another person with the matching approval option approves it, except under BR-517. A new rate applies from its start date and never changes earlier invoices. The menu price stays the same when a rate changes, because it already includes tax (BR-663).

| From | Group "Food and drink" | Note |
|---|---:|---|
| 2025-07-01 | 8% | Illustration, to be verified |
| 2027-01-01 | 10% | If the reduction is not extended |

> **V1** · Dated tax settings · **Enhance** · automatic tax declarations

Proposed acceptance scenario — The rate changes on 2027-01-01. A guest still pays 30,000 VND, and the tax inside that amount is larger from that day.

### BR-711 · E2-Q01.5
Selling continues. Invoices wait on the server and are sent again automatically without creating duplicates (BR-676). Accountant sees a list of invoices that are waiting or refused, with the reason. Alert Accountant and Organization Admin when an invoice approaches the legal deadline. This queue is on the server and is not offline processing.

> **V1**

Proposed acceptance scenario — The provider is down for 40 minutes. CN01 keeps selling and its 30 waiting invoices are sent once the provider returns.

### BR-712 · E2-Q01.6
Never delete an issued invoice. Create an adjustment or replacement through the provider, linked to the original invoice and to the refund or reason. An approved refund prepares the document automatically. Other corrections are requested by Accountant and approved by another person, except under BR-517. A tax adviser confirms which document each case needs.

> **V1**

Proposed acceptance scenario — A refund of 27,000 VND is approved for order 27. An adjustment linked to its invoice is prepared.

### BR-713 · E2-Q01.7
No. The guest pays the menu prices minus any discount. A café that charges more on a holiday changes its prices in advance, for example with BR-666.

> **V1** · Menu prices only · **Enhance** · service charges and surcharges

Proposed acceptance scenario — Two items cost 65,000 VND on the menu. The bill is 65,000 VND on an ordinary day and on a holiday.

### BR-714 · E3-Q01.1
Track one safe for each branch and the bank accounts of the organization. The balance of a fund is calculated from its recorded entries, as in the example below. A transfer between funds is its own document and counts as neither income nor expense. A bank balance in the system is a calculated figure and is compared with the statement under BR-724.

| CN01 safe in one day | Amount |
|---|---:|
| Start of day | 1,200,000 VND |
| From closed shifts | + 6,000,000 VND |
| Vegetables and fruit | − 700,000 VND |
| Moved to the bank account | − 1,500,000 VND |
| End of day | 5,000,000 VND |

> **V1** · Branch safes and bank accounts · **Enhance** · several safes in one branch and links to accounting software

Proposed acceptance scenario — Moving 1,500,000 VND to the bank lowers the safe and raises the account. Expenses for the day do not change.

### BR-715 · E3-Q01.2
Accountant or Branch Manager creates expenses, other income and fund transfers within scope. Another person with the expense approval option approves them (BR-516), except under BR-517. A fund balance changes only after approval. A document names the fund, category, amount, date, recipient and reason.

> **V1** · One approval · **Enhance** · approval by amount

Proposed acceptance scenario — Lan creates a repair expense of 800,000 VND. The safe balance changes only when the Accountant approves it.

### BR-716 · E3-Q01.3
Start with the categories below. Accountant with organization scope may add, rename or stop using one. Earlier documents keep the recorded category name. The wages category shows totals only, and pay details of one person are L4 data (BR-510).

| Starting expense categories | Starting categories for other income |
|---|---|
| Small ingredient purchases | Scrap sales |
| Rent | Supplier refunds |
| Electricity, water, internet | Added capital |
| Wages and allowances | Other |
| Repairs and tools | |
| Marketing | |
| Other | |

> **V1** · Editable categories · **Enhance** · budgets by category

Proposed acceptance scenario — "Marketing" becomes "Advertising" in June. May documents still say "Marketing".

### BR-717 · E3-Q01.4
When closing a shift, the cashier states how much stays for the next shift. The rest of the counted cash moves to the branch safe, using the counted amount and not the expected amount (BR-574). Branch Manager or another person who keeps the safe confirms the amount received. A different amount is recorded as a handover difference and reviewed like a shift difference (BR-575). When one person does both, mark the handover as not independently confirmed.

> **V1**

Proposed acceptance scenario — Nam counts 3,700,000 VND, leaves 200,000 and hands over 3,500,000. Lan confirms 3,450,000 and a difference of 50,000 VND is recorded.

### BR-718 · E3-Q01.5
Allow photos and PDF files on every document. Show "document missing" to the approver and in the Accountant's list when nothing is attached. The approver decides whether to accept that. Treat attachments as L3 data and keep them as long as the document (BR-604).

> **V1** · Attachments by hand · **Enhance** · reading invoices from photos

Proposed acceptance scenario — Vegetables from the market cost 700,000 VND without a receipt. The approver sees that the document is missing and may still approve.

### BR-719 · E3-Q01.6
Change or delete a document freely before approval. After approval, correct it with a reversal that needs its own approval, then create a new document. Link all three. A reversal takes the date on which it is made.

> **V1**

Proposed acceptance scenario — An approved expense of 8,000,000 VND should be 800,000 VND. A reversal and a new document leave the correct balance and the full history.

### BR-720 · E3-Q01.7
No. Accountant enters each expense and may copy an earlier document as a new draft. The copy takes no attachments and needs its own approval.

> **V1** · Copy an earlier document · **Enhance** · scheduled drafts

Proposed acceptance scenario — The Accountant copies the May rent and changes the date to June. Nothing is paid or approved automatically.

### BR-721 · E4-Q01.1
Yes. Record a debt when goods are received or a bill is entered without full payment, with the supplier, amount and due date. List debts by due date and show overdue ones clearly. Amounts and purchase prices are protected fields (BR-524), so a person with only a warehouse role does not see them. BR-746 sets the amount when a bill differs from the goods.

> **V1** · Debts with due dates · **Enhance** · credit limits and automatic reminders

Proposed acceptance scenario — K01 receives milk worth 18,000,000 VND without paying. The Accountant sees the debt and the warehouse staff see only the quantity.

### BR-722 · E4-Q01.2
One payment may settle part of a bill or several bills of the same supplier, as in the example. It is an expense document that names a fund and needs approval (BR-715). Refuse an amount above the debt unless it is marked as an advance, which reduces later bills. Paying a debt does not count the expense a second time.

| Bills from the milk supplier | Still owed | Payment of 25,000,000 VND |
|---|---:|---:|
| 5th | 18,000,000 | 18,000,000 |
| 20th | 22,000,000 | 7,000,000 |
| Left to pay | | 15,000,000 |

> **V1**

Proposed acceptance scenario — After a payment of 25,000,000 VND, the debt to the milk supplier is 15,000,000 VND.

### BR-723 · E4-Q01.3
No. Every order is paid in full or cancelled (BR-567, BR-700).

> **V1** · Full payment · **Enhance** · credit for named guests

Proposed acceptance scenario — A regular guest asks to pay at the end of the month. V1 cannot close the order without payment.

### BR-724 · E4-Q01.4
Accountant compares the recorded transfers of a period with the bank statement and ticks each match. Mark a recorded transfer that is missing from the statement as not received (BR-705). Add a statement entry that is missing from the system to a list for follow-up with its amount, date and note. Show how much of a period has been compared.

> **V1** · Comparison by hand · **Enhance** · statement import and automatic matching

Proposed acceptance scenario — Of 80 transfers on the 5th, 79 match. The last one is marked as not received and appears with its shift.

### BR-725 · E4-Q01.5
Accountant records a settlement for a payment method and period with the total, the fee and the amount received, as in the example. The fee becomes an expense and the amount received enters the bank fund. Show the difference when the total does not equal the recorded payments.

| Card terminal settlement | Amount |
|---|---:|
| Total paid by guests | 10,000,000 VND |
| Bank fee, recorded as an expense | − 150,000 VND |
| Received in the account | 9,850,000 VND |

> **V1** · Settlements by hand, also for delivery platforms (BR-770) · **Enhance** · settlements imported from platforms

Proposed acceptance scenario — Sales stay at 10,000,000 VND, the expense is 150,000 VND and the account rises by 9,850,000 VND.

### BR-726 · E4-Q01.6
Accountant with a scope that covers the legal entity closes a month for that entity. Before closing, list open shifts, documents awaiting approval, transfers not compared, invoices not issued, goods receipts without a price (BR-745) and losses not reviewed (BR-757). A month can close only after the late-entry period in BR-582 has passed. Afterwards nothing dated in that month can be created, changed or reversed, and corrections take a current date. Reopening needs a reason and approval by another person, except under BR-517. Closing never stops selling.

> **V1**

Proposed acceptance scenario — May is closed. An error in a May expense is corrected in June, and the May totals stay as reported.

### BR-727 · E4-Q01.7
Provide the fixed CSV files below for a chosen period, within the scope of the person who exports. Exporting follows BR-506 and the verification in BR-511. The files hold no guest contact details. BR-801 adds fields to the sales and payments files.

| File | Contents | Left out |
|---|---|---|
| Sales | Orders, items, discounts, tax, branch | Notes and allergy marks |
| Payments | Orders, methods, amounts, shifts, refunds | Guests' account numbers |
| Invoices | Invoice number, lookup code, state, amount | Buyers' email |
| Income and expenses | Fund, category, amount, state | Attachments |
| Debts | Supplier, bill, amount owed, due date | Suppliers' bank accounts |

> **V1** · Fixed CSV files · **Enhance** · direct accounting links

Proposed acceptance scenario — An Accountant for CN01 exports May payments. The file contains no CN02 payment.

### BR-728 · E4-R01
Record the amount that arrived. When it is too little, collect the rest with any method in the same confirmation (BR-700). When it is too much, record the order total as sales and the excess as guest money to return. Returning it needs the approval in BR-587, never lowers sales and changes no invoice. Show unreturned guest money in the daily summary. This work belongs to build stage 1.

> **V1**

Proposed acceptance scenario — A guest sends 650,000 VND for a 65,000 VND order. Sales are 65,000 VND and 585,000 VND waits to be returned.

### BR-729 · E4-R02
Offer the suggested sets below when Organization Admin grants approval options. Suggest "Branch approval" when assigning Branch Manager, which extends BR-588. Organization Admin may untick any option before confirming. A set only helps with granting. Each option is still stored, checked, logged and revoked separately, and a later change to a set grants nothing by itself. This work belongs to build stage 1.

| Suggested set | Options |
|---|---|
| Branch approval | Item cancellation, discounts, refunds, shift differences, stock discrepancies |
| Finance approval | Expenses, tax settings, invoice corrections, reopening a month |
| Outside both sets | Price approval, cost visibility |

> **V1**

Proposed acceptance scenario — Lan becomes Branch Manager. Five options are suggested, the administrator unticks refunds and four are granted.

### BR-730 · F1-Q01.1
Track the three kinds below. V1 does not track goods prepared in advance. Recipes use raw ingredients, and leftovers of a prepared batch are recorded as a loss.

| Kind | Examples |
|---|---|
| Ingredients | Coffee beans, fresh milk, sugar |
| Packaging and consumables | Cups, lids, straws, napkins |
| Ready-made goods | Bottled water, packaged cakes |

> **V1** · Three kinds · **Enhance** · semi-finished goods and preparation batches

Proposed acceptance scenario — Cups and lids appear under packaging and do not add to the ingredient total.

### BR-731 · F1-Q01.2
Each good has one base unit and may have conversions, such as 1 case = 12 cartons = 12 L. Staff enter the purchase unit and see the base quantity before saving. A changed conversion applies to later receipts only, and earlier documents keep the conversion they used.

> **V1**

Proposed acceptance scenario — Hà enters 2 cases of milk and sees 24 L before saving.

### BR-732 · F1-Q01.3
Use the average cost of each good in each warehouse and recalculate it on every receipt, as in the example. Goods transferred between warehouses carry the cost of the sending warehouse. An issued quantity keeps the cost in force at that moment. When a warehouse has no positive balance, the next receipt sets the cost. BR-745 covers a price that is entered later. Only people with cost visibility see these figures (BR-505, BR-516). An accountant confirms that the method suits the organization's books.

| | Quantity | Cost per liter | Value |
|---|---:|---:|---:|
| In the warehouse | 6 L | 30,000 VND | 180,000 VND |
| Just received | 24 L | 32,000 VND | 768,000 VND |
| Afterwards | 30 L | 31,600 VND | 948,000 VND |

> **V1** · Average cost per warehouse · **Enhance** · cost by batch

Proposed acceptance scenario — After the receipt, one liter of milk used at K01 costs 31,600 VND.

### BR-733 · F1-Q01.4
Staff may enter an expiry date on receipt. List goods close to expiry, by default 3 days ahead and adjustable for each good, so that staff check the shelf and mark the reminder as handled. BR-756 records goods that are thrown away. The system does not know which carton was used, so this is a reminder and not a balance by date.

> **V1** · Expiry reminders · **Enhance** · batch tracking and recalls

Proposed acceptance scenario — Milk received on the 1st expires on the 10th. It appears on the list from the 7th.

### BR-734 · F1-Q01.5
Warehouse Manager may set a minimum for each good in a warehouse. List goods whose available quantity is below it, and show the same list when a branch prepares a supply request for its own warehouse (BR-529 still hides the supplier's quantities).

> **V1** · Minimum and list · **Enhance** · maximum stock and automatic orders

Proposed acceptance scenario — The minimum for milk at CN01 is 10 L and 8 L are available. Milk appears on the list.

### BR-735 · F1-Q01.6
Warehouse Manager may create a provisional entry with a name, kind and base unit and receive the goods at once. The system shows similar names first. Product Manager with organization scope confirms the entry or merges it into an existing one with the same base unit, and stock and history move with it. Recipes cannot use a provisional entry. This amends BR-524.

> **V1**

Proposed acceptance scenario — "Sua tuoi 1L" is created at the dock. Product Manager merges it into "Fresh milk", and the balance becomes one figure.

### BR-736 · F2-Q01.1
Each size of an item, or the item itself when it has no sizes, may have a recipe. An option that uses goods may have its own quantities, which are added to the recipe. An option such as less ice needs none. A combo deducts through its components (BR-656). A ready-made item uses its link (BR-643) and needs no recipe.

> **V1** · Sizes and options · **Enhance** · recipes in several levels, waste rates and substitute goods

Proposed acceptance scenario — A milk tea L with pearls deducts the L recipe plus 20 g of pearls.

### BR-737 · F2-Q01.2
No. An item without a recipe can be sold and deducts nothing. List such items for Product Manager, and show their number next to stock figures so that nobody takes the figures as complete. A branch that does not track inventory (BR-65) deducts nothing even when recipes exist.

> **V1**

Proposed acceptance scenario — CN01 has recipes for 25 of 40 items. All 40 can be sold, and the stock screen shows "15 items without a recipe".

### BR-738 · F2-Q01.3
Deduct a prepared item when it is sent to preparation. With payment before, that is when payment is confirmed (BR-567). Deduct a ready-made item when staff send the order, or when payment is confirmed if it was not sent before. Each item is deducted once from the branch's stock source (BR-61, BR-71). The done mark deducts nothing.

> **V1**

Proposed acceptance scenario — Table 5 sends two coffees at 9:00 and pays at 11:00. Stock falls at 9:00 and does not change at 11:00.

### BR-739 · F2-Q01.4
The person who requests the cancellation states whether the item was made, and the approver sees that answer (BR-570). For a ready-made item, the question is whether it can still be sold. An item marked done always counts as made. Stock changes only when the cancellation is approved. The table shows each situation.

| Situation | Stock |
|---|---|
| Cancelled, not made | The goods return |
| Cancelled, already made | Recorded as a loss |
| Changed from M to L, not made | M returns and L is deducted |
| Item given away | Stays deducted, recorded as given away |
| Guest leaves without paying, item already made | Recorded as a loss |
| Money refunded | No change by itself |
| Item made again | Deducted once more |

> **V1**

Proposed acceptance scenario — A sent coffee is cancelled before it is made. After approval, 25 g of coffee returns to stock.

### BR-740 · F2-Q01.5
Continue the sale and warn the staff member with the name of the good, without its quantity. The balance may become negative. List negative goods for Branch Manager and Warehouse Manager until a missing receipt or a count corrects them. While the balance is not positive, use the last known cost. Issues and transfers stay blocked when stock is insufficient. When goods have really run out, Branch Manager pauses the item (BR-502). This amends BR-73.

> **V1**

Proposed acceptance scenario — Records show 0 ml of milk while 10 cartons are in the fridge. The drink is sold, milk shows −30 ml and appears on the list. A transfer of milk from the same warehouse is refused.

### BR-741 · F2-Q01.6
A changed recipe applies to items sent after it is saved. Earlier sales keep the quantities they used. The history shows who changed it, when, and the values before and after. Product Manager maintains recipes within scope. Only Product Manager in scope and people with cost visibility see the quantities. Warehouse roles see sales deductions as one daily total for each good, so that the history does not reveal a recipe.

> **V1** · One recipe for the whole brand · **Enhance** · recipes by branch

Proposed acceptance scenario — Coffee rises from 25 g to 27 g at 14:00. Drinks sent in the morning keep 25 g.

### BR-742 · F2-Q01.7
Show the estimated cost and its share of the selling price, only to people with cost visibility (BR-516). Use the average costs at the chosen branch's stock source (BR-732), as in the example. State clearly that wages, rent and electricity are not included. When a good has no cost yet, mark the result as incomplete instead of counting it as zero.

| Milk coffee M, takeaway | Quantity | Cost |
|---|---:|---:|
| Coffee beans | 25 g | 5,000 VND |
| Condensed milk | 30 ml | 1,800 VND |
| Ice | 150 g | 300 VND |
| Cup, lid, straw | 1 set | 1,200 VND |
| Estimated cost | | 8,300 VND |
| Share of the 30,000 VND price | | about 28% |

> **V1** · Estimated cost · **Enhance** · full cost with shared expenses, and warnings when an item becomes unprofitable

Proposed acceptance scenario — The owner sees 8,300 VND and about 28%. Product Manager without cost visibility sees the quantities only.

### BR-743 · F2-Q01.8
Each recipe line applies to dine-in, takeaway or both, with both as the default. The order's service mode when the item is sent decides which lines are deducted.

> **V1**

Proposed acceptance scenario — The same coffee deducts a paper cup, lid and straw for takeaway and none of them for dine-in.

### BR-744 · F3-Q01.1
Inventory Staff or Warehouse Manager records a goods receipt when goods arrive, with the supplier, goods, quantities, warehouse and date. No prior order is needed. Expiry dates (BR-733) and photos of the bill (BR-718) are optional. Stock rises when the receipt is confirmed, and a confirmed receipt cannot be edited (BR-751). A market purchase needs no named supplier.

> **V1** · Goods receipts · **Enhance** · purchase orders with approval, price lists, supplier ratings and delivery schedules

Proposed acceptance scenario — Hà confirms a receipt of 2 cases of milk at K01. Stock rises by 24 L without any purchase order.

### BR-745 · F3-Q01.2
Warehouse roles enter quantities, and stock rises at once. Accountant, or another person with cost visibility (BR-516), enters the prices from the bill later. A person who holds both rights enters everything in one step. Until then, use the last known cost and mark it as provisional. When the price is entered, recalculate the average for the quantity still in stock and show the effect on the quantity already used as a separate price difference. Earlier sales do not change. List receipts without a price, also before a month is closed.

| Time | Work | Milk in stock | Cost per liter |
|---|---|---:|---:|
| Before | 6 L in the warehouse | 6 L | 30,000 VND |
| 8:00 | 24 L received, no price yet | 30 L | 30,000 VND, provisional |
| 17:00 | Price of 32,000 VND entered, nothing used yet | 30 L | 31,600 VND |

> **V1**

Proposed acceptance scenario — Hà records 24 L without seeing any price. Accountant enters 32,000 VND at 17:00 and the average becomes 31,600 VND.

### BR-746 · F3-Q01.3
Stock and debt follow the quantity actually accepted. The person who enters the bill records its quantity, and the difference goes to a list for that supplier. It is settled when the supplier delivers the rest, which is a new receipt, or corrects the bill. The same rule applies when more goods arrive than billed. Unordered or damaged goods that staff refuse are not recorded as received.

> **V1**

Proposed acceptance scenario — The bill shows 10 cartons and 9 arrive. Stock and debt cover 9 cartons, and 1 carton waits on the supplier's list.

### BR-747 · F3-Q01.4
Mark a receipt as already paid with its amount and fund. The system creates one linked expense that waits for approval (BR-715). Only a person who may create expenses can mark a receipt as paid. When the money came from an open drawer, link the cashier's record (BR-577) instead of counting it again. Goods enter stock at once, and money leaves the fund only after approval. If the expense is refused, the goods stay in stock and the receipt returns to unpaid.

> **V1**

Proposed acceptance scenario — 10 kg of oranges cost 300,000 VND from the safe. Stock rises by 10 kg now, and the safe falls by 300,000 VND once after approval.

### BR-748 · F3-Q01.5
No. Branch Manager, or Warehouse Manager of the branch warehouse, sends the request directly. Warehouse Manager of the supplying warehouse decides how much to send and may refuse with a reason. The branch may withdraw a request until goods are dispatched.

> **V1** · Decision by the supplying warehouse · **Enhance** · approval steps set by each organization

Proposed acceptance scenario — CN01 requests 10 kg of coffee at 21:00. K01 sees it at once, without waiting for anyone at CN01.

### BR-749 · F3-Q01.6
Send what is available in one dispatch, show the shortage for each good and close the request. The branch sees the shortage and may start a new request from it with one action. The warehouse never promises the rest.

> **V1** · One dispatch, visible shortage · **Enhance** · several dispatches and other warehouses (BR-84)

Proposed acceptance scenario — CN01 requests 10 kg and K01 sends 6 kg. The closed request shows 4 kg short.

### BR-750 · F3-Q01.7
Add only the counted quantity to the branch. The rest stays in transit until a holder of the stock discrepancy approval option chooses a conclusion, as in the example of 6 kg sent and 5 kg counted. Neither the sender nor the receiver of that transfer may conclude it, except under BR-517. When more arrives than was sent, add the sent quantity and let the approver settle the excess.

| Conclusion | Stock |
|---|---|
| The sender sent too little | 1 kg returns to the sending warehouse |
| Lost or damaged on the way | 1 kg is recorded as a loss of the sending warehouse |
| The receiver counted wrongly | 1 kg is added at the receiving warehouse |

> **V1**

Proposed acceptance scenario — CN01 counts 5 kg of the 6 kg sent. CN01 gains 5 kg and 1 kg stays in transit until it is concluded.

### BR-751 · F3-Q01.8
Create a linked document with a reason, approved by a holder of the stock discrepancy approval option. The original receipt stays unchanged. Stock and debt fall at the price of that receipt. When the debt is already paid, the amount becomes a credit for later bills or a supplier refund (BR-716). A return needs enough stock. A correction of a wrong receipt may make stock negative and then follows the list in BR-740. In a closed month, the document takes a current date (BR-726).

> **V1**

Proposed acceptance scenario — 2 spoiled cartons at 32,000 VND go back. After approval, stock falls by 2 cartons and the debt falls by 64,000 VND.

### BR-752 · F4-Q01.1
Inventory Staff or Warehouse Manager starts a count of all goods or selected goods in one warehouse at any time. Suggest goods that are negative, below their minimum or not counted for a long time, and show the date of the last count.

> **V1** · Full and partial counts · **Enhance** · schedules, barcode scanning and counting by storage area

Proposed acceptance scenario — Hà counts coffee and milk every Monday and napkins once a month.

### BR-753 · F4-Q01.2
Only after submitting. While a person has an open count, hide the quantities of the goods being counted from that person on every screen. A submitted count cannot be edited. Counting again creates a new count, and both stay in the history.

> **V1**

Proposed acceptance scenario — Hà enters 20 L of milk. Only after submitting does the screen show the recorded 23 L and the difference of −3 L.

### BR-754 · F4-Q01.3
Yes. Compare each good with its recorded balance at the moment its counted quantity is entered. Later sales and receipts do not affect that comparison. Goods kept in several places are entered as one total.

> **V1**

Proposed acceptance scenario — Milk is counted at 9:10 and a coffee is sent at 9:15. The coffee does not change the difference of the count.

### BR-755 · F4-Q01.4
After a holder of the stock discrepancy approval option approves it. The person who counted cannot approve, except under BR-517. The approver may accept, or refuse and ask for a new count, for each good. Approval adds or subtracts the difference and never overwrites sales or receipts recorded after the count. A refused difference changes nothing. The value of the difference is shown only with cost visibility.

> **V1** · Approval for every difference · **Enhance** · approval by value

Proposed acceptance scenario — The count shows −3 L. 1 L is sold before approval, so stock goes from 22 L to 19 L.

### BR-756 · F4-Q01.5
Inventory Staff, Warehouse Manager or Branch Manager creates a loss record with the good, quantity and one reason from the list below. A note and photo are optional. An expiry reminder (BR-733) can open a loss record directly. Losses from cancelled items follow BR-739 and need no second record. BR-761 adds a reason for goods that go to another company.

| Reason | Example |
|---|---|
| Expired | 3 cartons of milk past their date |
| Damaged or broken | 2 broken bottles of syrup |
| Spilled or made wrongly | A spilled jug of coffee |
| Tasting or training | A new employee practices 5 cups |
| Internal use | Drinks for staff |

> **V1**

Proposed acceptance scenario — 3 cartons of milk pass their date. Hà opens the reminder and records them as expired.

### BR-757 · F4-Q01.6
Stock falls at once, and a holder of the stock discrepancy approval option reviews the record later. The creator cannot review it, except under BR-517. If it is refused, stock stays lowered and the quantity counts as an unexplained difference. The creator may withdraw a mistaken record before the review, and the stock returns. A loss may make stock negative, because the goods are already gone. Show the number of unreviewed losses to approvers and before a month is closed.

> **V1**

Proposed acceptance scenario — Hà records 2 L of spilled milk. Stock falls at once. Lan refuses the reason, and the 2 L move to unexplained differences.

### BR-758 · F4-Q01.7
Product Manager with organization scope may mark a good as "used by count". A lower count of such a good is normal use and not an unexplained loss. It still needs the approval in BR-755. A good used in a recipe cannot carry this mark.

> **V1**

Proposed acceptance scenario — Napkins go from 20 to 8 packs in a month. The report shows 12 packs used and no missing goods.

### BR-759 · F4-Q01.8
For each good and warehouse, show the figures below between two counts, with the unexplained difference as a quantity and as a share of the use by recipes. Show values only with cost visibility. Show the number of items without a recipe (BR-737) and receipts without a price (BR-745) next to the report. The system shows the difference and never names a cause or a person.

| Fresh milk at CN01, 1st to 8th | Quantity |
|---|---:|
| Counted on the 1st | 20 L |
| Received | + 60 L |
| Used by recipes | − 55 L |
| Recorded losses | − 2 L |
| Expected | 23 L |
| Counted on the 8th | 20 L |
| Unexplained | − 3 L |

> **V1** · Report between two counts · **Enhance** · automatic alerts for unusual losses

Proposed acceptance scenario — The report shows 3 L unexplained, about 5% of the 55 L used by recipes.

### BR-760 · F4-R01
The first count of a warehouse sets its opening balance. A person with cost visibility enters the opening cost, and a missing cost is marked as incomplete (BR-742). This count creates no purchase, no debt and no unexplained difference, and goods left out of it start at zero. Deduction starts when the count is approved under BR-755. Sales between counting and approval are not deducted, so advise counting after closing and approving before the next opening. This work belongs to build stage 2.

> **V1**

Proposed acceptance scenario — CN01 counts 20 L of milk after closing and the count is approved. Stock starts at 20 L, and supplier debts do not change.

### BR-761 · F4-R02
Not as a transfer in V1. Refuse it with an explanation, also when linking a supplying warehouse and when closing a branch. The receiving company records a goods receipt with the other company as supplier (BR-744). The sending company records the goods leaving under a separate reason that names the receiving company, reviewed under BR-757, and issues its invoice outside the system. This amends BR-75 and BR-590. A tax adviser confirms the documents before launch. This work belongs to build stage 2. BR-809 allows one legal entity in V1, so this case arises only in Enhance.

> **V1** · Transfers inside one legal entity · **Enhance** · internal sales with their own invoice

Proposed acceptance scenario — K01 belongs to company A and CN03 to company B. A transfer between them is refused, and the screen explains how to record the goods.

### BR-762 · F4-R03
When a stock document carries a time before the last approved count of the same good and warehouse, warn and ask whether that count already reflects the movement. If yes, keep the document with its debt and price, leave stock unchanged and correct the expected quantity and unexplained difference of that count. If no, change stock as usual. Record the answer and the person. This work belongs to build stage 2.

> **V1**

Proposed acceptance scenario — 24 L received on the 7th are entered on the 9th, after the count on the 8th. Hà answers yes. The debt is recorded, stock stays the same and the surplus of 24 L is explained.

### BR-763 · G1-Q01.1
No. A guest's name and phone number stay on one order (BR-532) and are removed under BR-603. V1 does not link orders of the same guest. Customer profiles come first in Enhance, together with consent, access and deletion for the guest.

> **Enhance**

Proposed acceptance scenario — The same phone number appears on two orders. No screen in V1 shows them as one guest.

### BR-764 · G1-Q01.2
No. Points and stamps follow customer profiles in Enhance. Until then a café may use paper stamp cards and record the free cup under BR-675 with the reason "regular guest".

> **Enhance**

Proposed acceptance scenario — A guest hands in a full paper card. The free coffee is approved and reported as given away to a regular guest.

### BR-765 · G1-Q01.3
Product Manager prepares a simple promotion with the parts below, and a holder of the price approval option approves it once (BR-516, BR-553). Staff then apply it to an order without further approval, and only while it is valid at that branch. Changing a promotion needs a new approval, and stopping it does not. An item takes at most one promotion. The reduction applies to the item or size price, not to option surcharges, and must leave an amount above zero. A discount under BR-675 may follow on the remaining amount with its own approval. Orders, invoices and reports show the original price and the reduction. This work belongs to build stage 2.

| Part | Example |
|---|---|
| Name | Milk tea happy hour |
| Reduction | 20%, or a fixed amount |
| Items | Milk tea category |
| Branches | CN01, CN02 |
| Time | 1 to 31 March, 14:00–16:00 |
| Result | A 40,000 VND milk tea costs 32,000 VND |

> **V1** · Simple promotions approved once · **Enhance** · voucher codes, automatic and combined offers, budgets

Proposed acceptance scenario — At 15:00 Nam applies the promotion to a milk tea and the price becomes 32,000 VND. At 16:05 the server refuses it for a new item.

### BR-766 · G1-Q01.4
No. Gift cards and prepaid money are Enhance and need a legal and accounting review first. Money paid in advance is owed to the guest and is not sales until it is used.

> **Enhance**

Proposed acceptance scenario — V1 has no screen that takes money without an order.

### BR-767 · G1-Q01.5
No. Marketing messages are Enhance and require separate consent and a way to opt out. A phone number on an order is never used for them (BR-532).

> **Enhance**

Proposed acceptance scenario — No file or list in V1 exports the phone numbers of guests for advertising.

### BR-768 · G1-Q01.6
V1 handles a complaint with the existing actions: cancel or remake an item (BR-570, BR-739), give something away (BR-675) or refund (BR-587), each with its reason in the order history. The reasons can be counted by branch and item. V1 publishes no reviews.

> **V1** · Reasons on existing actions · **Enhance** · surveys, reviews and complaint tracking

Proposed acceptance scenario — CN01 made 6 refunds in a week, 4 of them for wrongly made drinks. The order history gives both numbers.

### BR-769 · H1-Q01.1
Not in V1. Guests scan a code to read the menu (BR-662) and staff enter the order. QR ordering is the first part of group H in Enhance. Its design must stop orders from guests who have left the table.

> **Enhance**

Proposed acceptance scenario — A guest scans the code at table 5. The page shows the menu and has no order button.

### BR-770 · H1-Q01.2
Cashier enters the order as takeaway with the platform, its order code and the total the platform shows. Item prices stay as approved, and the rest is one price difference, which may be negative. This is the only amount typed by hand on an order (BR-668). The order counts as paid with the platform as payment method, goes to preparation at once and never counts in the drawer (BR-699). Refuse a platform code already used at that branch on the same business day. Accountant records the fee and the amount received by period (BR-725). Keep no guest contact from the platform. A tax adviser confirms who issues the invoice and for which amount before launch, so invoices for these orders stay off until then. This amends BR-564 and belongs to build stage 2.

| GrabFood order | Amount |
|---|---:|
| Price at the café | 40,000 VND |
| Price difference on the platform | + 10,000 VND |
| Total paid by the guest | 50,000 VND |
| Platform fee, recorded at settlement | − 12,500 VND |
| Received by the café | 37,500 VND |

> **V1** · Entered by hand · **Enhance** · automatic connection with each platform

Proposed acceptance scenario — Nam enters GrabFood order GF-123 with 50,000 VND. Sales are 50,000 VND, the drawer does not change, and entering GF-123 again that day is refused.

### BR-771 · H1-Q01.3
No. Staff enter a phone order as takeaway with a name and phone number (BR-532). The café arranges the delivery itself, and V1 stores no address, area, fee or driver.

> **Enhance**

Proposed acceptance scenario — A phone order is entered as takeaway. No field in V1 asks for an address.

### BR-772 · H1-Q01.4
No. The guest menu page (BR-662) also shows the branch address, work phone, opening hours and whether it is open now. Its link can be shared on social pages and maps. This work belongs to build stage 2.

> **V1** · Branch details on the menu page · **Enhance** · website with pages, content management and own domain

Proposed acceptance scenario — CN01 is paused. Its page shows "Temporarily closed" with the normal opening hours.

### BR-773 · H1-Q01.5
No. A customer app follows customer profiles (BR-763) in Enhance and starts in the browser, so guests install nothing.

> **Enhance**

Proposed acceptance scenario — V1 has no guest sign-in on any screen.

### BR-774 · H1-Q01.6
Show the brand name and logo on the guest menu page and on receipts. When a brand has no logo, show its name. Staff screens share one readable design for every brand and show which brand and branch is in use.

> **V1** · Name and logo · **Enhance** · colors, fonts, layouts and own domains (BR-23)

Proposed acceptance scenario — Two brands use the same ordering screen. Their receipts carry different names and logos.

### BR-775 · I1-Q01.1
The café keeps its own schedule. Scheduling is the first workforce feature in Enhance.

> **Enhance**

Proposed acceptance scenario — A café uses a spreadsheet without having to enter shifts again.

### BR-776 · I1-Q01.2
V1 does not record attendance. Never use a sales shift (BR-572) to calculate hours worked.

> **Enhance** · Attendance

Proposed acceptance scenario — Closing a drawer late adds no working hours. Kitchen staff can work without opening a sales shift.

### BR-777 · I1-Q01.3
Accountant records only the monthly wage total as an expense (BR-716). Individual payroll follows in Enhance.

> **V1** · Total wage expense · **Enhance** · individual payroll

Proposed acceptance scenario — CN01 records 45,000,000 VND for March without entering individual wages.

### BR-778 · I1-Q01.4
Keep the actor in each action’s history. V1 has no sales rankings or commissions.

> **V1** · Action history · **Enhance** · performance and commissions

Proposed acceptance scenario — A manager can trace a cancellation without ranking staff by sales.

### BR-779 · I1-Q01.5
In stage 2, show one pending work list across branches. Include only branches and actions the user is authorized to handle. Put items keeping guests waiting first. Open the original transaction directly and retain its approval, MFA and audit rules.

> **V1** · Stage 2

Proposed acceptance scenario — Lan sees a cancellation holding up a guest at CN01 before yesterday’s 50,000 VND shortage at CN02. She sees nothing from CN03 outside her scope.

### BR-780 · I1-Q01.6
Use the daily summary (BR-585) for open shifts, unpaid orders and shift differences awaiting review. Opening, closing, cleaning and equipment checklists can wait.

> **V1** · Daily summary · **Enhance** · detailed checklists

Proposed acceptance scenario — The manager sees an unpaid order without completing a cleaning checklist.

### BR-781 · I1-Q01.7
Record repairs as expenses (BR-716). Equipment records and maintenance schedules follow in Enhance.

> **V1** · Repair expenses · **Enhance** · equipment and maintenance

Proposed acceptance scenario — Record a coffee machine repair without registering the machine.

### BR-782 · J1-Q01.1
Show the figures below for the business day (BR-37), during the day and in the daily summary, with sales also split by payment method. Show unpaid orders and uncollected amounts (BR-705) separately and never subtract them from sales. This replaces the single revenue figure in BR-585. Only people allowed to see revenue see these figures (BR-566).

| CN01 in one day | Amount |
|---|---:|
| Original price of 125 paid orders, with platform price differences | 5,300,000 VND |
| Discounts and free items | − 300,000 VND |
| Sales after discounts | 5,000,000 VND |
| Refunds recorded that day | − 100,000 VND |
| Sales after refunds | 4,900,000 VND |
| Shown separately · 2 unpaid orders | 180,000 VND |
| Shown separately · uncollected | 65,000 VND |

> **V1** · Fixed daily figures · **Enhance** · custom dashboards and comparison with earlier periods

Proposed acceptance scenario — A transfer of 65,000 VND never arrives. Sales after refunds stay at 4,900,000 VND and 65,000 VND shows as uncollected.

### BR-783 · J1-Q01.2
Count the total the guest paid on the platform as sales. Record the platform fee and the amount received separately at settlement (BR-725), without adding to sales or drawer cash (BR-770). This work belongs to build stage 2.

> **V1**

Proposed acceptance scenario — A GrabFood order costs 40,000 VND at the café and the guest pays 50,000 VND. Sales are 50,000 VND. Settlement later records a fee of 12,500 VND and 37,500 VND received.

### BR-784 · J1-Q01.3
Count a refund on the business day on which it is recorded and link it to the original order. Sales of the original day stay unchanged. A day with few sales may show a negative figure.

> **V1**

Proposed acceptance scenario — An order of 100,000 VND on Monday is refunded by 30,000 VND on Tuesday. Monday stays at 100,000 VND, Tuesday without other sales shows −30,000 VND, and both days together show 70,000 VND.

### BR-785 · J1-Q01.4
Show branches side by side in one table for the same period, by branch and sales channel. Restrict data to the user's scope before adding totals (BR-488), and require a role with brand or organization scope (BR-530). Open an original order only with the right to view it. This work belongs to build stage 2. BR-800 extends this to managers of several branches.

> **V1** · One comparison table · **Enhance** · rankings, custom filters and scheduled reports

Proposed acceptance scenario — Lan has rights at CN01 only. She sees no chain total and no CN02 figure.

### BR-786 · J1-Q01.5
Show quantity and sales by item, size, option and category. Use amounts after discounts and before refunds, with order discounts divided under BR-675 and combos divided under BR-654. Show platform price differences as a separate line, so the report adds up to sales after discounts (BR-782). Combos and platform orders join in build stage 2.

> **V1** · Fixed item report · **Enhance** · menu suggestions

Proposed acceptance scenario — One milk coffee sold in a combo adds one cup and 24,545 VND to the coffee line, and the combo price is not counted again.

### BR-787 · J1-Q01.6
Show the number and value of discounts, free items, cancelled items, refunds and walkouts, grouped by reason. Keep the groups separate and never add them into one loss total. Never rank people (BR-778). Names stay in the order history, and the daily summary keeps the names required by BR-677. Open an original order only with the right to view it.

> **V1** · Totals by reason · **Enhance** · automatic alerts for unusual figures

Proposed acceptance scenario — CN01 made 6 refunds in a week, 4 of them for wrongly made drinks. The report shows both numbers without a list of staff.

### BR-788 · J1-Q01.7
Show sales after refunds and approved expenses (BR-715) as two separate figures for the same period, with a clear note that the difference is not profit. Require the right to view both. V1 calculates no profit, because some items have no recipe (BR-737) and some receipts have no price yet (BR-745). Estimated cost for each item stays under BR-742. This work belongs to build stage 2.

> **V1** · Two separate figures · **Enhance** · profit and loss

Proposed acceptance scenario — The owner sees sales of 150,000,000 VND and approved expenses of 60,000,000 VND. No screen shows 90,000,000 VND as profit.

### BR-789 · J2-Q01.1
Show business notifications in one list inside the application, limited to the user's rights and scope. Opening a notification leads to the original transaction and grants no extra right. Account, security and service messages keep the channels already confirmed, such as BR-541, BR-619 and BR-631. V1 sends no business notification by email, SMS, Zalo or push.

> **V1** · List inside the application · **Enhance** · browser push first, then SMS and Zalo

Proposed acceptance scenario — Nam requests a refund. Lan sees it in the list and opens the order, and no email or SMS is sent.

### BR-790 · J2-Q01.2
Send the fixed notifications below only to people who can act on the event at that branch. Notices already set by other rules stay. Remove the notification from the pending ones when somebody has handled the event.

| Event | Recipient |
|---|---|
| A cancellation, discount or refund waits for approval | Holders of that approval option at the branch (BR-516) |
| The kitchen cannot make an item (BR-696) | Sales staff at the branch |
| The branch is still paused after the expected reopening time (BR-583) | Branch Manager |
| A shift is still open after the business-day cutoff | Cashier of the shift and Branch Manager |
| A shift difference waits for review (BR-575) | Holders of the shift difference option at the branch |

> **V1** · Fixed list · **Enhance** · events and recipients chosen by the organization

Proposed acceptance scenario — Lan and Hà may both approve refunds at CN01. Lan approves one, and it no longer waits in Hà's list. Nobody at CN02 is notified.

### BR-791 · J2-Q01.3
Connect to the e-invoice provider only (BR-707). Payments, delivery platforms and accounting stay manual or use CSV files (BR-699, BR-770, BR-727). BR-815 adds an email sending service for account, security and service messages.

> **V1** · E-invoice provider · **Enhance** · payment, delivery and accounting connections

Proposed acceptance scenario — A bank or delivery platform is unavailable. Orders, manual payment confirmation and shifts in the system keep working.

### BR-792 · J2-Q01.4
No. V1 offers no public API or webhook. Other software uses the CSV files in BR-727.

> **Enhance**

Proposed acceptance scenario — An Accountant exports the May sales file and imports it into the accounting software. No screen issues an API key.

### BR-793 · J2-Q01.5
No. Any device with a supported browser works after sign-in, with the session rules in A2-Q07. V1 keeps no device list and does not monitor printers. Technical design lists the supported browsers.

> **V1** · Any supported browser · **Enhance** · device registration and monitoring

Proposed acceptance scenario — A tablet breaks during the day. Nam signs in on another one and continues without registering it.

### BR-794 · J3-Q01.1
Charge the service fee for each branch counted under BR-798, once a month. Never base the fee on sales, because platform staff do not see revenue by default (BR-534). The amount of the fee is a commercial decision outside this document. This work belongs to build stage 3.

> **V1**

Proposed acceptance scenario — Mây Coffee has 3 counted branches in May. The fee for May is 3 times the fee of one branch, whatever the branches sold.

### BR-795 · J3-Q01.2
Offer one plan with every V1 function. No function is locked by plan. This work belongs to build stage 3.

> **V1** · One plan · **Enhance** · several plans and commitments by plan

Proposed acceptance scenario — A café with one branch and a chain with ten branches see the same functions, limited only by the rights of each user.

### BR-796 · J3-Q01.3
Give a new organization a trial of 30 days from its creation, with every V1 function. Send the notice in BR-597 at least 7 days before the trial ends. Without a service agreement by then, the organization becomes read-only as described in BR-597. This adds a reason to BR-596. With an agreement, the first fee covers the first full month after the trial. This work belongs to build stage 3.

> **V1**

Proposed acceptance scenario — The trial of Mây Coffee ends on 12 May and an agreement is signed on 10 May. Nothing stops, and the first fee is for June.

### BR-797 · J3-Q01.4
The organization pays by bank transfer outside the system. A Platform Admin records each monthly fee as paid or unpaid, with the number of branches, the amount and the payment date. Organization Admin sees these records for the own organization. Log every change with its actor. An overdue fee follows BR-597, and nothing becomes read-only without that notice. This work belongs to build stage 3.

> **V1** · Recorded by hand · **Enhance** · automatic collection

Proposed acceptance scenario — A payment is recorded as unpaid by mistake. Lan sees it during the 7 days of notice, Platform Admin corrects it and no branch becomes read-only.

### BR-798 · J3-Q01.5
Count the branches whose lifecycle is active (BR-579) on the first day of the month, including paused branches. Leave out drafts and archived branches. A branch activated later in the month counts from the next month, and one archived during the month still counts for that month. This work belongs to build stage 3.

| Mây Coffee on the 1st | Counted |
|---|---:|
| CN01 and CN02, open for business | 2 |
| CN03, paused for renovation | 1 |
| CN04, draft | 0 |
| CN05, archived | 0 |
| Total for the month | 3 |

> **V1** · Count on the first day · **Enhance** · fees by day

Proposed acceptance scenario — CN04 is activated on the 10th. It adds nothing this month and counts from the next month.

### BR-799 · J3-R01
When a delivery platform cancels an order or returns money to the guest, record a refund with that platform as the method, a reason and the approval in BR-587. It may cover the whole order or part of it, up to the amount paid. Sales fall on the day of the refund (BR-784), and the amount expected at settlement falls with it (BR-725). The drawer and the bank fund do not change. The cashier states whether the items were made, and stock follows BR-739. This extends BR-706 and belongs to build stage 2.

> **V1**

Proposed acceptance scenario — GrabFood cancels an order of 50,000 VND after the coffee was made. Sales after refunds fall by 50,000 VND, the drawer does not change and the coffee is recorded as a loss.

### BR-800 · J3-R02
Show the comparison table in BR-785 to anyone who may see revenue at two or more branches, with exactly those branches. The total covers only them and is labelled with their number. Show no average, no ranking and no sign of other branches. This amends BR-530 and BR-785 and belongs to build stage 2.

> **V1**

Proposed acceptance scenario — Lan manages CN01 and CN02 in a brand with four branches. The table shows CN01, CN02 and "Total of 2 branches", and nothing about the other two.

### BR-801 · J3-R03
Add the sales channel, platform order code and platform price difference to the sales file, and the business day of each refund to the payments file. For the same period and scope, the files then add up to sales after discounts and refunds in BR-782. This amends BR-727 and belongs to build stage 2.

> **V1**

Proposed acceptance scenario — The Accountant exports May for CN01. The sales file and the refunds in the payments file give the same sales after refunds as the May report.

### BR-802 · J3-R04
A trial that ends without a service agreement follows the periods in BR-612: 90 days read-only, a 30-day closing notice, then closing under BR-607. Export stays available until the closing day. Signing an agreement before that day restores normal use. The service terms must state this rule before launch. This extends BR-612 and belongs to build stage 3.

> **V1**

Proposed acceptance scenario — A café signs an agreement on day 100 after its trial ended. It returns to normal use with all of its data.

### BR-803 · A8-R04
The on-call person, who may hold any platform role, takes an incident and updates it (BR-627). Platform Admin publishes the status and plans maintenance (BR-631, BR-633). When no Platform Admin is available during an incident, the on-call person may publish the status, and the log shows it. Platform Admin records each restore test, and a Reviewer who is another person confirms the result (BR-630). This extends BR-620.

> **V1**

Proposed acceptance scenario — A Support user on call takes an incident at 02:40. A restore test recorded by Platform Admin stays unconfirmed until another person with the Reviewer role checks it.

### BR-804 · A8-R05
When a dispute freeze starts during the 30-day wait in BR-601, the wait pauses. After the freeze ends, it continues with the days that were left. The organization stays read-only meanwhile, and the notice of the freeze tells every known party the days left. This amends BR-601 and belongs to build stage 3.

> **V1**

Proposed acceptance scenario — A freeze starts on day 20 and lasts 30 days. The organization closes 10 days after the freeze ends, not on the day it ends.

### BR-805 · A8-R06
A dispute freeze delays closing for an unpaid fee or an ended trial. The organization stays read-only, the periods in BR-612 and BR-802 pause, and they continue after the freeze. The debt remains, and paying it restores normal use even during the freeze. This amends BR-612 and belongs to build stage 3.

> **V1**

Proposed acceptance scenario — A freeze starts on day 15 of the 30-day closing notice. After it ends, 15 days of notice remain before closing.

### BR-806 · A8-R07
A dispute freeze that starts during the 24-hour wait in BR-622 stops the recovery request. No administrator is added or removed. After the dispute, a new request needs a new confirmation by the owner contact and a new approval by two people. A security block of a stolen account under BR-598 stays in force. This amends BR-622 and belongs to build stage 3.

> **V1**

Proposed acceptance scenario — A freeze starts 10 hours into the wait. The old request never completes, even after the freeze ends.

### BR-807 · A8-R08
An organization that is read-only because of an overdue fee or an ended trial may request closing under BR-599. It may also complete the remaining work in BR-590, but no new sale. Refuse the request during a dispute freeze (BR-624) or while the whole organization is blocked for security (BR-598), and show the reason. This keeps BR-600, under which an unpaid fee does not block closing, and belongs to build stage 3.

> **V1**

Proposed acceptance scenario — Mây Coffee owes one month and is read-only. It moves the last stock of CN02 out, archives the branch and requests closing, while a new order is refused.

### BR-808 · A8-R09
Emergency access (BR-536) and support access granted by the organization (BR-535) exist side by side. Each keeps its own person, scope, end time and log, and ending one does not end the other. A person with both sees which access applies to each view. The organization sees both and may revoke only the access that it granted. This work belongs to build stage 3.

> **V1**

Proposed acceptance scenario — S01 has granted access to K01 until 18:00, and S02 opens emergency access to CN01 until 16:00. At 16:00 only the access of S02 ends.

### BR-809 · A1-R10
An organization has at most one legal entity in V1, and every branch uses it. A business that sells through two companies uses two organizations, each with its own menu, stock, staff access and reports. The refusal of transfers between legal entities in BR-761 takes effect only when Enhance allows several entities. This settles BR-08, BR-11 and BR-544 for V1.

> **V1** · One legal entity · **Enhance** · several legal entities, chosen for each brand or branch

Proposed acceptance scenario — Mây Coffee already has company A and tries to add company B for CN03. V1 refuses and explains that company B needs its own organization.

### BR-810 · A1-R11
The first legal entity applies as soon as Organization Admin enters it. For a later change, one Organization Admin proposes and another approves, except under BR-517. The new entity applies from the first day of a chosen later month. Orders, invoices and closed months keep the old one. A different tax code always means a new legal entity and never a correction of the old one. Before approval, show the stock, supplier debts and waiting invoices that remain, because an accountant decides outside the system how they pass to the new entity. This extends BR-12.

> **V1**

Proposed acceptance scenario — Lan proposes a new company on 10 June and Nam approves it for 1 July. Sales on 30 June stay with the old company and sales on 1 July belong to the new one.

### BR-811 · A1-R12
Require a legal entity only for e-invoices (BR-707), tax settings (BR-710) and closing a month (BR-726). Orders, payments, shifts, stock and daily reports work without it. When it is missing, the affected function names what is needed and who can enter it. A legal entity entered later does not create invoices for earlier orders. A tax adviser confirms how the café handles those earlier sales. This settles BR-09.

> **V1**

Proposed acceptance scenario — A new café sells for a week without a legal entity. Its orders and shifts work, while closing the month is refused with a request to enter the entity.

### BR-812 · A3-R06
A person allowed to invite may correct the recipient of an invitation that nobody has accepted. The old link ends at once. When a role is attached, the new invitation may be sent, but the role takes effect only after Organization Admin confirms the new recipient. Show Organization Admin the old and new contact in masked form and the person who changed it. An accepted invitation follows the incorrect-link procedure in BR-325. This extends BR-325 and BR-487 and belongs to build stage 1.

> **V1**

Proposed acceptance scenario — HR changes the email on Lan's Branch Manager invitation to another address. The new recipient activates an account but has no role until Organization Admin confirms.

### BR-813 · A3-R07
A session signed in with MFA is enough to approve item cancellations, discounts, refunds, shift differences and stock discrepancies at a branch. A person whose only sensitive permissions are these options keeps the limits of 30 minutes idle and 12 hours in total. A person who also holds other sensitive permissions keeps the stricter limits in BR-458. Require separate verification for approving one's own request (BR-517), exports (BR-511), receiving accounts (BR-702) and granting roles or options (BR-512). The other cases in BR-512 stay the same. This settles BR-450 and amends BR-520, and belongs to build stage 1.

> **V1** · Fixed list · **Enhance** · thresholds by amount

Proposed acceptance scenario — Lan signs in with MFA at 07:00 and approves 20 cancellations by noon without another code. Changing the receiving account at noon asks for a new verification.

### BR-814 · A3-R08
Place staff records, accounts and roles, menu and prices, tables, branch settings and brand settings in the management area of the business application (PA-Q02). Show each person only the functions of their roles, and refuse the others on the server (BR-472). HR sees staff records and assignments in scope, and no sales. Product Manager sees menu and prices. Notifications, personal account settings and the switch between organizations are outside the areas and available to everyone. This work belongs to build stage 1.

> **V1**

Proposed acceptance scenario — An HR user for CN01 opens the management area and sees staff records of CN01. The daily sales report is not shown, and its direct link is refused.

### BR-815 · A2-R01
V1 verifies neither the personal phone nor the email. Both are required fields (BR-252), are checked only for their form and are marked "not verified". People sign in with the username only, because BR-384 allows only verified identifiers. The invitation link goes to the email, and the inviter may also copy it. Codes for a forgotten password and security notices go to the email on file. An email belongs to one business account at a time, while two accounts may carry the same phone. A person who activates with an email that is already in use is asked to sign in with the existing account. When an invitation is accepted, the inviter sees the name and time and can revoke access at once (BR-338). An email sending service belongs to account, security and service messages (BR-789) and is not a business integration under BR-791. This replaces BR-328 and BR-329 for V1 and amends BR-251, BR-254, BR-316, BR-526, BR-541, BR-619, BR-622 and BR-626. This work belongs to build stage 1.

> **V1** · Phone and email required, not verified · **Enhance** · verification, and sign-in by phone or email

Proposed acceptance scenario — Lan enters a phone and an email and activates the account without any code. Both show as not verified, and Lan signs in with the username.

## 4. Open decisions and risks
- [A.2 review](A2-review.md) · BR-622, BR-626 and BR-634 settle recovery and invitation lifetime. Each transaction module still defines how it handles repeated submissions (BR-462).
- A1-Q08. Define rules for creating, approving and releasing automated production orders in M29. **Enhance**
- A1-Q07. BR-738, BR-740 and BR-761 settle deduction, negative stock and transfers in V1. Source selection when settings conflict remains open. **Enhance**
- A1-Q05. Define approval roles and how split fulfillment handles revenue attribution, inventory, refunds, reconciliation and legal entities. **Enhance**
- A1-Q06. Selection among multiple eligible sites and handling of affected preorders require further detail. No primary location is assumed. **Enhance**
- M44. Define fee calculations, dispute procedures, compliance checks and suspension effects on downstream grants. A1-Q12 covers cross-organization supply permissions. **Enhance**
- A1-Q03. [A.1 review](A1-review.md) · BR-809–BR-811 settle A1-R10–A1-R12. Several legal entities in one organization remain **Enhance**. A tax adviser must confirm how sales made before a legal entity was entered are handled.
- A1-Q10. Define detailed formulas and accounting in finance. **Enhance**
- [A.3 review](A3-review.md) · BR-516–BR-520 and BR-812–BR-814 settle A3-R01–A3-R08.
- [A.4 review](A4-review.md) · BR-541–BR-542 settle A4-R01–A4-R02. Platform support roles, evidence and disputes move to A.8.
- [A.5 review](A5-review.md) · No open case. Items without an approved price move to M10.
- [A.6 review](A6-review.md) · BR-586–BR-588 settle A6-R01–A6-R03. Discounts, partial refunds and the stock effect of cancelled items move to M13, M20 and M25–M27.
- [A.7 review](A7-review.md) · BR-610–BR-612 settle A7-R01–A7-R03. Every retention period in BR-603, BR-610 and BR-616 needs legal review before launch, and the service terms must cover BR-597, BR-600, BR-607 and BR-612.
- [Group B review](B-review.md) · BR-669–BR-670 settle B5-R01–B5-R02. Tax, recipes and reports move to M21, M26 and M46.
- [Group C review](C-review.md) · BR-690–BR-692 settle C3-R01–C3-R03. Stock effects and reports move to M26–M27 and M46.
- Launch condition · A tax adviser and the e-invoice provider must confirm BR-707–BR-712 under Decree 254/2026, above all whether a browser-based system counts as a cash register. See [E.2](modules/E-payments-and-finance/02-taxes-and-invoices.md).
- [Groups D and E review](E-review.md) · BR-728–BR-729 settle E4-R01–E4-R02. A tax adviser must answer the four invoice questions listed there before launch.
- [Group F review](F-review.md) · BR-760–BR-762 settle F4-R01–F4-R03. An accountant or tax adviser must answer the questions listed there before launch, including the documents for goods sent to another company.
- Launch condition · A tax adviser must confirm who issues the invoice for an order from a delivery platform and for which amount (BR-770). See [H.1](modules/H-digital-sales/01-digital-channels.md).
- [Groups G–J review](J-review.md) · BR-799–BR-802 settle J3-R01–J3-R04. The conditions listed there must be met before launch.
- [A.8 review](A8-review.md) · BR-634–BR-636 and BR-803–BR-808 settle A8-R01–A8-R09.
- [Group A summary](A-summary.md) collects launch conditions, legal checks and questions passed to other groups.
- Launch condition · BR-536, BR-620–BR-622 and BR-625 need at least two platform staff.
- M50. BR-794–BR-798 settle how the service fee is counted and recorded. The amount of the fee is a commercial decision that is still needed before stage 3.
- [Technical design](technical-design.md) · T1-Q01–T1-Q04 are settled. Before real customer data is stored, counsel must confirm the rules on hosting personal data, and at least two people must be able to reach the separate copy of the encryption keys.
- [SRS part 1a](srs/01a-accounts-and-sign-in.md) is approved. An email sending service must be chosen before part 1a is built (BR-815). T1-Q05–T1-Q06 are settled in [code structure](code-structure.md) and [database design](database-design.md).
- [A.1 review](A1-review.md) records unresolved cases separately from the 243 decisions.
