# F&B PRO — Business Requirements Document (BRD)
**Draft 0.1.** [Reading map](README.md) · [Decision record](modules/A-organization-management/01-business-structure.md) · [A.2](modules/A-organization-management/02-users-and-identity.md)

## 1. Business need
Independent venues, chains and franchise operators need to manage different brands on a shared platform. A person may manage one business and work for another. Access must reflect the organization in use. Businesses need to manage their own staff without asking the platform team to create each account.

## 2. Scope and stakeholders
The [PRO scope](product-scope.md) proposes 8 interfaces and [50 modules](modules/README.md). Only the decisions in section 3 are confirmed here. Pricing and package allocation are deferred.
- A–B. Platform and organization administrators set up businesses, access, products and menus.
- C–E. Guests, servers, cashiers, kitchen teams and accountants follow orders through preparation, payment and reconciliation.
- F. Purchasing, warehouse and production teams track supplies, recipes, stock and waste.
- G–H. Guests and marketing teams use loyalty programs, QR ordering and branded storefronts.
- I–J. Owners, managers and platform operators monitor staffing, branches, reporting, integrations and devices.

## 3. Confirmed requirements and proposed acceptance scenarios
The scenarios illustrate the intended outcome. They have not been executed against software.

### BR-01 · A1-Q01.1
One account can own and join several independent organizations. Verify that Nam can use the same account for Mây Coffee and Bếp Nhà without receiving duplicate accounts.

### BR-02 · A1-Q01.2
Business users cannot self-register. Platform Admin provisions the first Organization Admin. The organization manages subsequent administrators. Organization Admins and their explicitly authorized delegates can create staff accounts within scope. (A2-Q03.1–2)
Verify that Platform Admin can provision the Mây Coffee administrator but cannot directly create a cashier. The administrator can create a cashier at Mây Coffee and cannot do so at Bếp Nhà without separate authority.

### BR-03 · A1-Q01.3
Roles are independent. Verify that Nam, an owner at Mây Coffee and a cashier at Lá Tea, has only cashier permissions at Lá Tea.

### BR-04 · A1-Q02.1
A tenant and an organization correspond one-to-one. Verify that a second independent organization has a distinct tenant even if the administrator is the same person.

### BR-05 · A1-Q02.2
Support individuals, household businesses, companies and other business organizations. Verify that creating an organization for a household business does not require selecting a company as its business type.

### BR-06 · A1-Q02.3
Platform Admin chooses either an empty organization or one with its first brand and branch. Verify that the two paths produce respectively zero brands and branches, or one brand with one branch.

### BR-07 · A1-Q02.4
Cross-organization sharing requires explicit permission. Verify that a shared owner alone does not let Mây Coffee staff view Bếp Nhà sales.

### BR-08 · A1-Q03.1
An organization may manage multiple legal entities. A branch has at most one primary legal entity at any given time.

Proposed acceptance scenario — Two branches can use different entities. Reject overlapping primary assignments for the same branch.

### BR-09 · A1-Q03.2
Setup can proceed without a legal entity. Require missing information when an operation depends on it.

Proposed acceptance scenario — Create an empty organization. Verify that an operation requiring a legal entity asks for it before completion.

### BR-10 · A1-Q03.3
Only the Organization Admin of the relevant organization can create and manage these records. Platform Admin, Owner or reporting permissions alone do not grant this authority.

Proposed acceptance scenario — Verify that the Organization Admin can edit a record and that a report viewer cannot edit it.

### BR-11 · A1-Q03.4
The organization provides the default. A brand may override it. An authorized branch override takes precedence over both. Selecting an existing entity is distinct from editing its record.

Proposed acceptance scenario — With organization A, brand B and branch C as respective values, verify that C applies first, then B without C, then A without either override.

### BR-12 · A1-Q03.5
Changes require approval, support scheduled activation and preserve historical transactions and invoices under their original entity.

Proposed acceptance scenario — For an approved July 1 change, verify that June 30 sales retain the old entity and new sales from July 1 use the new one. An unapproved change must not activate.

### BR-13 · A1-Q03.6
Support both entity-scoped permissions and reports. Report access follows the viewer’s authorized scope.

Proposed acceptance scenario — A viewer authorized only for A sees A’s sales and cannot see B’s sales through totals or drill-downs.

### BR-14 · A1-Q03.7
Manage documents, validity periods, version history and expiry alerts for each legal entity.

Proposed acceptance scenario — Replace a permit, verify the previous version remains available and check the expiry alert for the current version.

### BR-15 · A1-Q04.1
An organization can own multiple brands without a business-level cap.

Proposed acceptance scenario — Add a second brand without creating another organization.

### BR-16 · A1-Q04.2
Exactly one organization owns each brand. Other organizations may use it only within the scope and term of a franchise grant. (A1-Q09.1)

Proposed acceptance scenario — Allow B to use M01 under F01 at CN03. Reject use outside F01 even with a common owner.

### BR-17 · A1-Q04.3
Brands are independent peers. There is no parent brand, sub-brand or brand group.

Proposed acceptance scenario — Creating a brand requires neither a parent nor a group.

### BR-18 · A1-Q04.4
Every branch must belong to a brand, including the only branch of a business.

Proposed acceptance scenario — Reject a branch linked only to the organization.

### BR-19 · A1-Q04.5
Only Organization Admin can create brands after setup. Initial provisioning by Platform Admin follows A1-Q02.3.

Proposed acceptance scenario — After setup, allow Organization Admin to add a brand and deny Brand Admin acting alone.

### BR-20 · A1-Q04.6
Yes. Brand Admin manages one or more assigned brands within the organization.

Proposed acceptance scenario — Assign A and B. Verify that this assignment grants no management rights over C.

### BR-21 · A1-Q04.7
Within one organization, brand data is separate by default. Sharing is configurable by data type.

Proposed acceptance scenario — Sharing a menu does not automatically share customer profiles.

### BR-22 · A1-Q04.8
Support creation from scratch, copying, templates and data import.

Proposed acceptance scenario — Verify that the authorized administrator can start each of the four flows.

### BR-23 · A1-Q04.9
Each brand can configure POS, management, staff, website and customer interfaces separately.

Proposed acceptance scenario — Change the website theme independently of the POS theme.

### BR-24 · A1-Q04.10
Support version history, preview, scheduled activation and restoration of previous names and identities.

Proposed acceptance scenario — Preview a new identity, schedule its activation and restore the previous version after publication.

### BR-25 · A1-Q04.11
Yes. A brand can remain in Draft with zero branches. This supports preparation for online sales before a physical outlet opens.

Proposed acceptance scenario — Save a draft without a branch. See BR-29 and BR-30 for online activation.

### BR-26 · A1-Q04.12
Only a draft with no business data may be permanently deleted. All other brands may only be archived.

Proposed acceptance scenario — Allow deletion of an empty draft. Block deletion of a draft with business data and of any active brand, even without sales.

### BR-27 · A1-Q05.1
A brand may have multiple branches without a business cap.

Proposed acceptance scenario — Add a second branch.

### BR-28 · A1-Q05.2
Each branch belongs to exactly one brand at a time.

Proposed acceptance scenario — Reject concurrent assignments.

### BR-29 · A1-Q05.3
Support physical and virtual branches with each sale assigned to a branch.

Proposed acceptance scenario — Take an online order without a storefront.

### BR-30 · A1-Q05.4
Offer automatic or manual virtual branch setup on activation.

Proposed acceptance scenario — Test both paths starting without branches.

### BR-31 · A1-Q05.5
Enable multiple service modes independently.

Proposed acceptance scenario — Disable delivery while retaining dine-in.

### BR-32 · A1-Q05.6
Support multiple channels with separate settings and status.

Proposed acceptance scenario — Pause website orders while POS stays open.

### BR-33 · A1-Q05.7
Allow membership in multiple optional groups.

Proposed acceptance scenario — Remove Kiosk while retaining South.

### BR-34 · A1-Q05.8
Organization Admin and explicitly authorized Brand Admins.

Proposed acceptance scenario — Deny an unauthorized Brand Admin.

### BR-35 · A1-Q05.9
Manage assigned branches across brands in one organization.

Proposed acceptance scenario — Deny access to unassigned branches.

### BR-36 · A1-Q05.10
Configure days, intervals, channels, service modes, holidays, overnight hours and advance orders.

Proposed acceptance scenario — Check a holiday delivery cutoff while pickup stays open.

### BR-37 · A1-Q05.11
Set a business-day cutoff per branch.

Proposed acceptance scenario — At a 02:00 cutoff assign 00:30 to the previous business day while retaining actual timestamps.

### BR-38 · A1-Q05.12
Configure customer choice, automated routing and staff assignment.

Proposed acceptance scenario — Exercise all three paths.

### BR-39 · A1-Q05.13
Default to the same branch but allow separate selling and fulfillment branches by configured workflow.

Proposed acceptance scenario — Verify one consolidated sale for an online order prepared elsewhere.

### BR-40 · A1-Q05.14
Allow physical and virtual conversion both ways with eligibility checks, approval and preserved history.

Proposed acceptance scenario — Block unapproved conversion.

### BR-41 · A1-Q05.15
Allow within one organization with approval, scheduling, dependency checks and historical preservation.

Proposed acceptance scenario — Keep old sales under the original brand.

### BR-42 · A1-Q05.16
Track lifecycle, operations and each channel separately.

Proposed acceptance scenario — Keep the branch active and open while one channel pauses.

### BR-43 · A1-Q05.17
Create from scratch, copy, use a template or import data.

Proposed acceptance scenario — Test all four methods.

### BR-44 · A1-Q05.18
Permanently delete only drafts without business data and archive all others.

Proposed acceptance scenario — Reject deletion after an order.

### BR-45 · A1-Q06.1
A location is an independent, reusable record.

Proposed acceptance scenario — Link a second branch without duplicating the location.

### BR-46 · A1-Q06.2
The organization manages its location directory.

Proposed acceptance scenario — Verify the directory is scoped to the current organization.

### BR-47 · A1-Q06.3
Multiple branches across brands within the same organization can share a location.

Proposed acceptance scenario — Link M01 and T01 to L01 and reject a link from another organization.

### BR-48 · A1-Q06.4
A physical branch can link to multiple equal locations without primary or secondary designations.

Proposed acceptance scenario — Link L01 and L02 to M01 without choosing a primary location.

### BR-49 · A1-Q06.5
A virtual branch can be created without a location. Require a physical site only for operations that need one.

Proposed acceptance scenario — Create a virtual branch without a site and require a valid pickup location before confirming collection.

### BR-50 · A1-Q06.6
Configure multiple simultaneous functions per branch–location link.

Proposed acceptance scenario — Enable pickup at L01 for M01 without enabling it for T01.

### BR-51 · A1-Q06.7
Use the common location address only. Do not manage separate handoff points within the site.

Proposed acceptance scenario — Verify that pickup uses the location address without requiring a counter or entrance record.

### BR-52 · A1-Q06.8
Allow matching addresses. Warn and suggest reusing an existing location before creating another.

Proposed acceptance scenario — For two units at the same street address, show the match and allow separate records.

### BR-53 · A1-Q06.9
Configure visibility by audience and channel for customers, staff, drivers, suppliers and internal systems.

Proposed acceptance scenario — Allow an assigned driver to see a kitchen address hidden from the public store map.

### BR-54 · A1-Q06.10
Organization Admin and explicitly authorized Brand Admins can create and manage locations.

Proposed acceptance scenario — Deny edits by a Brand Admin without location management permission.

### BR-55 · A1-Q06.11
Support approved, scheduled relocation with checks on affected orders and preservation of historical records.

Proposed acceptance scenario — For a July 1 move, flag a July 2 pickup booked in June and preserve the original location on completed June sales.

### BR-56 · A1-Q06.12
Only location information is shared. Resources require separate management and authorization.

Proposed acceptance scenario — Verify that T01 cannot access M01 stock or orders solely because both use L01.

### BR-57 · A1-Q06.13
Each location has its own schedule and status. Suspend only dependent operations. Channels that can serve from other sites remain available.

Proposed acceptance scenario — Close L01 for maintenance. Block pickup there while delivery from an eligible L02 stays available.

### BR-58 · A1-Q06.14
Only never-used locations with no business data may be deleted. Otherwise resolve active links before archiving.

Proposed acceptance scenario — Allow deletion of an unused empty location. Reject deletion of a previously used location even after unlinking.

### BR-59 · A1-Q07.1
The organization manages warehouses and grants operating units access.

Proposed acceptance scenario — Create a central warehouse without creating a sales branch.

### BR-60 · A1-Q07.2
Multiple central warehouses may serve different regions or operating needs.

Proposed acceptance scenario — Set up separate northern and southern hubs.

### BR-61 · A1-Q07.3
A branch can use multiple peer warehouses. Operational settings determine the stock source.

Proposed acceptance scenario — Configure separate kitchen and bar warehouses without requiring a default.

### BR-62 · A1-Q07.4
Authorized branches across brands within one organization can share a warehouse.

Proposed acceptance scenario — A shared balance of 20 L counts once in the consolidated report.

### BR-63 · A1-Q07.5
Each physical warehouse belongs to one location. A location can contain multiple warehouses.

Proposed acceptance scenario — Keep two warehouses at the same address distinct.

### BR-64 · A1-Q07.6
Storage areas within a warehouse are optional.

Proposed acceptance scenario — Operate a small warehouse without defining shelves.

### BR-65 · A1-Q07.7
No. A branch may operate without inventory tracking. When enabled it may use dedicated or authorized shared warehouses.

Proposed acceptance scenario — Create a branch without a warehouse and operate with tracking disabled.

### BR-66 · A1-Q07.8
A virtual branch may use its own warehouse, a shared warehouse or the fulfillment unit’s warehouse.

Proposed acceptance scenario — Verify an online order can use the fulfilling store’s warehouse.

### BR-67 · A1-Q07.9
Each warehouse manages stock for only one legal entity at a time.

Proposed acceptance scenario — Use separate warehouses for two entities at the same location.

### BR-68 · A1-Q07.10
Organization Admin and users with the corresponding warehouse management permission.

Proposed acceptance scenario — Deny warehouse creation to a user with view access only.

### BR-69 · A1-Q07.11
A Warehouse Manager can manage multiple assigned warehouses.

Proposed acceptance scenario — Assign two warehouses and deny management of a third unassigned warehouse.

### BR-70 · A1-Q07.12
Control access separately for each warehouse action.

Proposed acceptance scenario — Allow a branch to request supplies without granting permission to issue stock from the hub.

### BR-71 · A1-Q07.13
No. All ingredients for a given dish must be deducted from one warehouse.

Proposed acceptance scenario — Do not deduct coffee from W01 and milk from W03 for the same drink. Transfer the milk first if needed.

### BR-72 · A1-Q07.14
Default to the fulfillment branch. Allow alternative sourcing based on ingredients and actual operations, subject to the single-warehouse rule per dish.

Proposed acceptance scenario — For a sale by M02 fulfilled by M01, record consumption once at the selected source.

### BR-73 · A1-Q07.15
Configure blocking, warnings or permission-controlled negative stock by warehouse and ingredient.

Proposed acceptance scenario — Reject an unauthorized negative issue without drawing from another warehouse.

### BR-74 · A1-Q07.16
Reserve ingredients and finished goods according to the workflow.

Proposed acceptance scenario — Reserve goods for a future bakery order and verify availability reflects the reservation.

### BR-75 · A1-Q07.17
Allow transfers among authorized warehouses within an organization, including peers, with separate controls across legal entities.

Proposed acceptance scenario — Check both branch-to-hub returns and branch-to-branch transfers.

### BR-76 · A1-Q07.18
Support requests, configurable approval, dispatch, transit, partial receipt, discrepancy handling and completion.

Proposed acceptance scenario — A request for 10 kg does not increase destination stock. After dispatch and receipt of 8 kg, add only 8 kg and track the remaining 2 kg.

### BR-77 · A1-Q07.19
Track on-hand, available, reserved, in-transit, quarantine, damaged and expired quantities.

Proposed acceptance scenario — Exclude in-transit goods from destination availability before receipt.

### BR-78 · A1-Q07.20
Only warehouses without business data may be permanently deleted. Otherwise resolve balances, documents and links before archiving.

Proposed acceptance scenario — Block permanent deletion of a previously used warehouse even when its balance is zero.

### BR-79 · A1-Q07.21
Choose automatic creation of a new warehouse or link an existing authorized warehouse.

Proposed acceptance scenario — Verify that linking an existing warehouse creates no duplicate stock.

### BR-80 · A1-Q07.22
Configure multiple central warehouses per branch with priorities and ingredient coverage.

Proposed acceptance scenario — Exclude a higher-priority warehouse that does not supply the requested ingredient.

### BR-81 · A1-Q07.23
Configure direct purchasing by branch and ingredient.

Proposed acceptance scenario — Allow local fruit purchases while restricting coffee to internal replenishment at the same branch.

### BR-82 · A1-Q07.24
Support manual entry, suggested quantities, automatic drafts and automatic submission.

Proposed acceptance scenario — An automatic draft stays unsent. Automatic submission still follows approval rules and does not itself move stock.

### BR-83 · A1-Q07.25
Schedule requests daily, weekly, monthly or on selected weekdays.

Proposed acceptance scenario — For a Monday and Thursday schedule, check that Tuesday triggers no scheduled request.

### BR-84 · A1-Q07.26
Allow partial fulfillment and keep the balance open for later supply or routing to another eligible central warehouse.

Proposed acceptance scenario — For 25 L requested and 15 L supplied, only 10 L remain to be sourced. Distinguish this from a shortage during delivery.

### BR-85 · A1-Q07.27
Configure limits by branch, ingredient and period. Exceeding the limit requires approval.

Proposed acceptance scenario — An automatically submitted request exceeding the limit must wait for approval.

### BR-86 · A1-Q07.28
Allow returns with a reason, item condition, quality inspection and receipt confirmation.

Proposed acceptance scenario — Verify that a return records the condition at dispatch and inspection outcome at receipt.

### BR-87 · A1-Q07.29
All warehouses are peers. Capabilities and supply relationships determine which warehouses act as central warehouses.

Proposed acceptance scenario — A single shop with permission to buy directly can receive stock without creating a parent warehouse.

### BR-88 · A1-Q07.30
Allow multiple independently configurable capabilities per warehouse.

Proposed acceptance scenario — Disable distribution to other warehouses at W01. W01 can still issue ingredients for local sales if that capability remains enabled.

### BR-89 · A1-Q08.1
Production units are optional.

Proposed acceptance scenario — A café tracks inventory without creating a production unit.

### BR-90 · A1-Q08.2
The organization manages it and links it to the brands and branches it may serve.

Proposed acceptance scenario — Link two branches to a unit managed by their organization.

### BR-91 · A1-Q08.3
Use one Production Unit model. Functions and service scope distinguish central kitchens from other units.

Proposed acceptance scenario — Represent a central kitchen with one production unit record.

### BR-92 · A1-Q08.4
Allow multiple units according to operational needs.

Proposed acceptance scenario — Create a bakery and a sauce kitchen in one organization.

### BR-93 · A1-Q08.5
Support independent central kitchens and production units at branches.

Proposed acceptance scenario — A shop makes bread on site for its own sales.

### BR-94 · A1-Q08.6
Allow authorized brands within the same organization.

Proposed acceptance scenario — A unit serving brands A and B receives no automatic access to brand C.

### BR-95 · A1-Q08.7
One location at a time.

Proposed acceptance scenario — Use separate units for two simultaneously operating sites.

### BR-96 · A1-Q08.8
Yes. Manage each unit independently.

Proposed acceptance scenario — Manage a bakery and a prep kitchen separately at L01.

### BR-97 · A1-Q08.9
Assign one responsible legal entity at a time and retain the history of changes.

Proposed acceptance scenario — After a change from LE01 to LE02, the prior assignment remains visible.

### BR-98 · A1-Q08.10
Sales go through a linked branch even at the same location.

Proposed acceptance scenario — Record a bakery counter sale under the linked branch.

### BR-99 · A1-Q08.11
Create a dedicated warehouse or use an authorized existing warehouse.

Proposed acceptance scenario — A kitchen uses an existing warehouse without creating a duplicate.

### BR-100 · A1-Q08.12
Allow multiple warehouses configured by purpose.

Proposed acceptance scenario — Link cold, dry and packaging stores to the same bakery.

### BR-101 · A1-Q08.13
Allow multiple authorized warehouses and record the source for each ingredient.

Proposed acceptance scenario — Trace flour to dry storage and butter to cold storage on one order.

### BR-102 · A1-Q08.14
Configure the receiving warehouse by product and production order. It may also supply inputs.

Proposed acceptance scenario — Record both input issues and output receipts in W01.

### BR-103 · A1-Q08.15
Transfer the goods and confirm receipt before using them in production.

Proposed acceptance scenario — Goods in transit cannot be consumed at the destination.

### BR-104 · A1-Q08.16
Support prepared ingredients, intermediate goods, finished goods and packaged products.

Proposed acceptance scenario — Record trimmed meat, sauce, cakes and packaged cookies.

### BR-105 · A1-Q08.17
Units may supply branches and other production units through warehouses.

Proposed acceptance scenario — A prep unit supplies a filling kitchen through a warehouse.

### BR-106 · A1-Q08.18
Configure multiple sources by product, service scope and priority.

Proposed acceptance scenario — A branch lists two eligible sauce kitchens in priority order.

### BR-107 · A1-Q08.19
Support manual entry, replenishment requests, recurring plans, stock levels and demand forecasts.

Proposed acceptance scenario — Record a forecast as a demand source without assuming an approval policy.

### BR-108 · A1-Q08.20
Allow multiple assignments with permissions by unit and operation.

Proposed acceptance scenario — An employee can issue inputs at PU01 but only view PU02.

### BR-109 · A1-Q08.21
Stop releasing new orders there, handle active orders individually and allow reassignment to eligible units.

Proposed acceptance scenario — Suspend PU01 without blocking sales of available goods at linked branches.

### BR-110 · A1-Q08.22
Only drafts without business data may be deleted. Otherwise deactivate or archive the unit and preserve its history.

Proposed acceptance scenario — A unit with a recorded batch retains its history after archiving.

### BR-111 · A1-Q09.1
Keep one original brand and grant other organizations scoped rights to use it.

Proposed acceptance scenario — B uses A’s M01 through F01 without copying M01.

### BR-112 · A1-Q09.2
Franchising is optional.

Proposed acceptance scenario — A chain can operate only its own branches.

### BR-113 · A1-Q09.3
Allow both roles by brand and agreement.

Proposed acceptance scenario — B licenses M01 from A and grants rights to B01.

### BR-114 · A1-Q09.4
Allow brands from multiple organizations.

Proposed acceptance scenario — B can hold separate grants from A and C.

### BR-115 · A1-Q09.5
Track the operating model per branch under the same brand.

Proposed acceptance scenario — M01 includes company-operated CN01 and franchised CN03.

### BR-116 · A1-Q09.6
Require express authorization and limit subfranchising by scope, term and depth within the original grant.

Proposed acceptance scenario — Reject a downstream term extending beyond the original grant.

### BR-117 · A1-Q09.7
Require a valid agreement before enabling franchise rights.

Proposed acceptance scenario — A draft grants no rights.

### BR-118 · A1-Q09.8
A framework agreement can have separate terms for each brand.

Proposed acceptance scenario — Changing M01 terms leaves M02 unchanged.

### BR-119 · A1-Q09.9
Allow one or more branches and additions during the term subject to configured conditions.

Proposed acceptance scenario — Allow a second branch under a two-branch limit.

### BR-120 · A1-Q09.10
Record each organization and its signing legal entity, representatives, attachments, versions and change history.

Proposed acceptance scenario — Distinguish the signatory from the branch’s responsible entity.

### BR-121 · A1-Q09.11
Configure brand, territory, branch count, business format, sales channel and term.

Proposed acceptance scenario — A physical-only grant excludes a virtual branch.

### BR-122 · A1-Q09.12
Configure overlap warnings, blocking or exception approval according to the terms.

Proposed acceptance scenario — An overlap requiring approval cannot bypass review.

### BR-123 · A1-Q09.13
Allow self-activation within scope or require approval according to the agreement. Always check limits.

Proposed acceptance scenario — Reject a third branch under a two-branch limit even with self-activation.

### BR-124 · A1-Q09.14
The franchisee runs operations. The franchisor may monitor or intervene only as specifically authorized.

Proposed acceptance scenario — Report access alone cannot edit an order.

### BR-125 · A1-Q09.15
The franchisee creates and manages staff. The franchisor may be authorized to check training, certifications and compliance.

Proposed acceptance scenario — Certification review alone cannot create staff accounts.

### BR-126 · A1-Q09.16
Configure controls independently by operational area.

Proposed acceptance scenario — Enforce recipes while leaving shifts to the operator.

### BR-127 · A1-Q09.17
Each standard can be mandatory, adjustable within limits, subject to approval, recommended or locally managed.

Proposed acceptance scenario — A price outside the permitted range goes through the configured exception process.

### BR-128 · A1-Q09.18
Track versions, effective dates, scope, deployment confirmations and approved exceptions.

Proposed acceptance scenario — An exception for CN03 does not affect CN04.

### BR-129 · A1-Q09.19
The agreement can prohibit, permit or require approval of local products.

Proposed acceptance scenario — An item requiring approval remains off sale until approved.

### BR-130 · A1-Q09.20
Default to no sharing. Grant access by brand, branch, data type, action and time.

Proposed acceptance scenario — Access to CN03 and CN04 excludes CN05.

### BR-131 · A1-Q09.21
Reporting grants default to aggregates. Identifying data requires separate permission and applicable processing conditions.

Proposed acceptance scenario — An aggregate report omits customer phone numbers.

### BR-132 · A1-Q09.22
Support local programs, brand-wide programs or both.

Proposed acceptance scenario — Operate a local program alongside a network program.

### BR-133 · A1-Q09.23
Provide authorized separate and combined views for company-operated branches, franchises and the network without double counting.

Proposed acceptance scenario — CN03 and CN04 contribute VND 12m and 8m once each, totaling VND 20m.

### BR-134 · A1-Q09.24
Configure sourcing obligations by ingredient, ingredient group, product and agreement.

Proposed acceptance scenario — Require branded beans and permit local ice.

### BR-135 · A1-Q09.25
Support sales, consignment and other configured arrangements under established relationships. Track each party’s documents and inventory separately.

Proposed acceptance scenario — Ordering 20 kg of coffee grants no direct issue rights at the supplier warehouse.

### BR-136 · A1-Q09.26
Allow their own central warehouses and kitchens within brand standards and agreement scope.

Proposed acceptance scenario — A franchisee may prepare only authorized products for the brand.

### BR-137 · A1-Q09.27
Support multiple fee types, formulas and billing cycles.

Proposed acceptance scenario — Configure a one-time fee alongside a recurring royalty.

### BR-138 · A1-Q09.28
Support reconciliation periods, confirmation by both parties, adjustments, disputes, outstanding balances and payment history.

Proposed acceptance scenario — Trace a disputed amount through adjustment and payment.

### BR-139 · A1-Q09.29
Support Draft, Pending Approval, Approved, Scheduled, Active, Suspended with reactivation, Expired, Terminated, Rejected and Cancelled before activation.

Proposed acceptance scenario — Cancel a scheduled agreement before it takes effect.

### BR-140 · A1-Q09.30
Support amendments, versions, renewals, effective dates and full history.

Proposed acceptance scenario — Retrieve the terms valid before renewal.

### BR-141 · A1-Q09.31
Limit suspension to authorized branches, functions, brands or agreements.

Proposed acceptance scenario — Suspending CN03 alone leaves CN04 operational.

### BR-142 · A1-Q09.32
Revoke brand use, handle pending operations, preserve history and allow a switch to another authorized brand.

Proposed acceptance scenario — Stop new M01 orders while handling prepaid orders under transition terms.

### BR-143 · A1-Q09.33
Retain history per policy, revoke operational access and restrict lookups to reconciliation, review or outstanding obligations.

Proposed acceptance scenario — Retaining old sales does not restore partner access to live operations.

### BR-144 · A1-Q10.1
Contribution management is optional and can be enabled when needed.

Proposed acceptance scenario — A single shop can operate without entering contributions.

### BR-145 · A1-Q10.2
Allow multiple owners per organization.

Proposed acceptance scenario — Record two owners for An Phú.

### BR-146 · A1-Q10.3
Keep ownership records separate from contribution agreements with independently defined scopes.

Proposed acceptance scenario — An investment in CN03 does not imply ownership of An Phú.

### BR-147 · A1-Q10.4
Support individuals, household businesses, companies and other participants, including those without accounts.

Proposed acceptance scenario — Record an external household business as a contributor.

### BR-148 · A1-Q10.5
No. Link an account later if access is needed.

Proposed acceptance scenario — Link a login without duplicating the existing contributor.

### BR-149 · A1-Q10.6
Support independent scopes for organizations, legal entities, brands, branches, branch groups, warehouses, production units and projects.

Proposed acceptance scenario — Investing in brand operations leaves BR-16 ownership unchanged.

### BR-150 · A1-Q10.7
Allow multiple objects with distinct scopes and allocation rules.

Proposed acceptance scenario — Include two stores and their shared warehouse in one agreement.

### BR-151 · A1-Q10.8
Allow concurrent agreements with checks on scope, allocation order and overlapping entitlements.

Proposed acceptance scenario — After allocating 35 of 100 million VND to Lan, carry only the remaining 65 million into the operator’s allocation.

### BR-152 · A1-Q10.9
Allow a new organization or a cooperation agreement naming the operator.

Proposed acceptance scenario — A joint project need not merge the participants’ data.

### BR-153 · A1-Q10.10
Classify money, equipment, goods, asset use rights, intellectual property, work and other contributions by nature and agreement.

Proposed acceptance scenario — Recording management work does not automatically create an ownership stake.

### BR-154 · A1-Q10.11
Track proposed and approved values, method, evidence and adjustment history.

Proposed acceptance scenario — Keep the original proposal after a revised valuation is approved.

### BR-155 · A1-Q10.12
Support installments, schedules, due dates, outstanding amounts, reminders and overdue status.

Proposed acceptance scenario — A 400 million VND commitment with 200 million received leaves 200 million outstanding.

### BR-156 · A1-Q10.13
Configure entitlement rules and activation conditions per agreement.

Proposed acceptance scenario — A benefit conditional on full payment stays inactive after a partial payment.

### BR-157 · A1-Q10.14
Support single or multi-party confirmation, evidence, reconciliation and approval history.

Proposed acceptance scenario — A transaction requiring two confirmations remains pending after one.

### BR-158 · A1-Q10.15
Use paid-in capital, committed capital or independently recorded ownership percentages.

Proposed acceptance scenario — Distinguish 40% of commitments from 25% of paid-in capital.

### BR-159 · A1-Q10.16
Configure profit shares independently of ownership.

Proposed acceptance scenario — An operator with no ownership may receive an agreed 15% profit share.

### BR-160 · A1-Q10.17
Validate by right, scope and effective period. Allow unallocated or retained portions where applicable.

Proposed acceptance scenario — Record 80% distributed and 20% retained for reinvestment.

### BR-161 · A1-Q10.18
Support multiple allocation methods and their order of application.

Proposed acceptance scenario — Apply agreed capital recovery before dividing the remainder.

### BR-162 · A1-Q10.19
Configure loss allocation, limits, conditions and accumulated losses independently under the agreement.

Proposed acceptance scenario — A loss allocation alone does not create a capital call.

### BR-163 · A1-Q10.20
Support daily weighting, actual results by interval, period-end rates or another approved rule.

Proposed acceptance scenario — For 20 and 80 million VND at 35% and 40%, interval results yield 39 million.

### BR-164 · A1-Q10.21
No. Grant access and administration rights separately.

Proposed acceptance scenario — Recording an investor does not make them Organization Admin.

### BR-165 · A1-Q10.22
Provide a dedicated investor area that may be integrated into the Owner App or Management Portal.

Proposed acceptance scenario — An authorized investor sees their commitments and distributions.

### BR-166 · A1-Q10.23
Configure access by investment scope, data type, detail, action and time.

Proposed acceptance scenario — Access to approved CN03 reports excludes CN04 and individual payroll records.

### BR-167 · A1-Q10.24
Support multiple voting mechanisms per agreement.

Proposed acceptance scenario — Voting weights can differ from ownership percentages.

### BR-168 · A1-Q10.25
Configure approvals by operation, scope, transaction amount and conditions.

Proposed acceptance scenario — An equipment purchase over the agreed threshold requires approval.

### BR-169 · A1-Q10.26
Require an agreement or ownership record as the basis for entitlements.

Proposed acceptance scenario — Trace a benefit to the relevant agreement or ownership record.

### BR-170 · A1-Q10.27
Support Draft, Pending Approval, Approved, Scheduled, Active, Suspended with reactivation, Expired, Terminated, Completed, Rejected and Cancelled before activation.

Proposed acceptance scenario — Distinguish early termination from completion.

### BR-171 · A1-Q10.28
Support increases, reductions, percentage changes, new participants, versions, approvals and effective dates. Preserve closed periods.

Proposed acceptance scenario — A new percentage does not rewrite a closed period.

### BR-172 · A1-Q10.29
Track withdrawal requests, approval, valuation, outstanding obligations, payment schedules and completion.

Proposed acceptance scenario — Distinguish approval from final settlement.

### BR-173 · A1-Q10.30
End entitlements on the effective date, revoke related access, retain history and limit lookups to reconciliation.

Proposed acceptance scenario — Removing investor access leaves an independent staff assignment intact.

### BR-174 · A1-Q11.1
Optionally manage proposals, approvals, confirmations, handover and completion.

### BR-175 · A1-Q11.2
Support organization and legal entity interests, brands, branches, warehouse and production operations and assets, capital interests, profit rights, voting rights, franchise rights and project participation, subject to eligibility.

### BR-176 · A1-Q11.3
Allow full transfers and partial transfers of divisible rights.

### BR-177 · A1-Q11.4
Support sales, gifts, inheritance, restructuring, internal transfers and other permitted forms.

### BR-178 · A1-Q11.5
Allow multiple transferors and recipients with an explicit allocation for each.

Proposed acceptance scenario — Three sellers allocate their holdings to two buyers.

### BR-179 · A1-Q11.6
Identify transferred and retained rights and associated obligations separately.

### BR-180 · A1-Q11.7
Accept capital value, ownership units, percentage points of total rights or a percentage of the current holding. Show before and after values for confirmation.

### BR-181 · A1-Q11.8
Apply agreement conditions, identify the responsible party and obtain required approvals.

### BR-182 · A1-Q11.9
Track original capital, valuation, transfer price and actual payments independently.

### BR-183 · A1-Q11.10
Configure eligible members, response deadlines and exercise conditions under the agreement.

### BR-184 · A1-Q11.11
Reserve rights on submission for approval and recheck before execution. Drafts reserve nothing. Release reservations on cancellation, rejection or expiry.

Proposed acceptance scenario — Reserve 25 of Lan’s 35 points. Reject another 15. Cancelling the first request releases 25.

### BR-185 · A1-Q11.12
Keep the organization when only its owners change. Use a new or existing receiving organization when operations move to another business.

### BR-186 · A1-Q11.13
Close the original operating record. Create a successor branch in the receiving organization and link both through the handover record.

### BR-187 · A1-Q11.14
Require ownership or valid brand usage rights.

### BR-188 · A1-Q11.15
Inventory dependencies and resolve each branch, agreement, usage right and related dataset before transfer. Maintain one owner at a time.

### BR-189 · A1-Q11.16
Check transfer clauses, required approvals and valid recipient rights before continued operation under the brand.

Proposed acceptance scenario — Block sales under M01 until the successor has valid rights.

### BR-190 · A1-Q11.17
Support transaction-specific checklists, additional items, assignees, evidence, status and confirmation by both parties.

### BR-191 · A1-Q11.18
Capture book balances, physical counts and discrepancies. Confirm transferred quantities, values, lots and expiry dates.

### BR-192 · A1-Q11.19
Transfer only specified items and quantities within scope.

### BR-193 · A1-Q11.20
Define fulfillment, financial responsibility and reconciliation by order group.

### BR-194 · A1-Q11.21
Classify each balance and confirm responsibility, transfer conditions, amount and evidence.

### BR-195 · A1-Q11.22
Preserve employment history, end affected assignments and establish confirmed new employment and access. Keep independent assignments.

Proposed acceptance scenario — Record 18 kg received against 20 kg on the books and preserve CN04 assignments.

### BR-196 · A1-Q11.23
Separate data by default. Transfer only permitted summaries or approved detail.

### BR-197 · A1-Q11.24
Apply program ownership, data permissions, relevant conditions and responsibility for customer benefits.

### BR-198 · A1-Q11.25
Recipients use their own accounts with new grants. Revoke affected old grants and reconfigure integration access. Never hand over personal passwords.

### BR-199 · A1-Q11.26
Preserve original entities and transaction dates. Allow continuous outlet reporting only with adequate access.

Proposed acceptance scenario — CN03 handover grants no access to CN04 or personal passwords.

### BR-200 · A1-Q11.27
Require the right holder or authorized representative and check ownership, scope and transaction conditions.

### BR-201 · A1-Q11.28
Configure approvals by transaction type, transferors, recipients, co-owners, franchisors and other authorized parties.

### BR-202 · A1-Q11.29
Support immediate, scheduled and conditional execution. Recheck prerequisites before execution.

### BR-203 · A1-Q11.30
Support deposits, installments, outstanding balances, payment conditions, evidence and confirmation of completion.

### BR-204 · A1-Q11.31
Support Draft, Pending Confirmation, Pending Approval, Approved, Pending Conditions, Scheduled, Processing, Effective, Completed, Rejected, Cancelled, Expired, Suspended and Failed. Skip inapplicable steps.

### BR-205 · A1-Q11.32
Keep core ownership changes consistent. Record failures, recover or compensate related steps and allow controlled resumption.

### BR-206 · A1-Q11.33
Allow conditional cancellation before effectiveness. Afterward require an approved correction or reverse transaction with history.

### BR-207 · A1-Q11.34
Only delete drafts without approvals, documents, payments or business data. Preserve all other history.

Proposed acceptance scenario — After effectiveness, correct via an approved reversal and retain the original transfer.

### BR-208 · A1-Q12.1
Require a valid cooperation relationship and explicit grants.

### BR-209 · A1-Q12.2
Create a relationship record before sharing resources.

### BR-210 · A1-Q12.3
Support independent franchise, supplier, customer, distribution, manufacturing, warehousing, logistics, investment, management, business partnership and other configured relationships.

### BR-211 · A1-Q12.4
Manage concurrent relationships independently.

### BR-212 · A1-Q12.5
Organization Admins or delegates acting within scope can establish relationships with approval workflows on both sides.

### BR-213 · A1-Q12.6
Require both confirmations before activation. Reuse applicable confirmations from an approved agreement.

Proposed acceptance scenario — A unilateral invitation grants no access.

### BR-214 · A1-Q12.7
Apply separate policies to brand usage, menus, products, recipes, ingredients, pricing, warehouse and production services, location information, equipment, suppliers, customer data, loyalty, promotions, procedures, training, reports, documents and orders. Share nothing by default.

### BR-215 · A1-Q12.8
Support viewing, referencing, copying, synchronizing, requesting services, authorized execution and exporting as appropriate to each resource.

### BR-216 · A1-Q12.9
Scope by organization, brand, branch, branch group, resource, field, action and time.

### BR-217 · A1-Q12.10
Deny onward sharing by default. Require explicit permission within the original grant.

### BR-218 · A1-Q12.11
Configure automatic or scheduled synchronization, confirmation or retention of the current version per resource. Track versions and application times.

Proposed acceptance scenario — A recipe grant shows quantities but hides costs and suppliers.

### BR-219 · A1-Q12.12
Allow shared services and premises with separate goods ownership, stock balances and documents per organization.

### BR-220 · A1-Q12.13
Sellers configure disclosure per partner, from hidden stock to availability, order limits, quantities available to promise or authorized detail.

### BR-221 · A1-Q12.14
Link each party’s separate documents through a cross-organization transaction.

### BR-222 · A1-Q12.15
Support multiple price lists by partner, product, volume, region, time and cooperation terms.

### BR-223 · A1-Q12.16
Allow production orders, contract manufacturing or purchases of finished goods through established supply relationships. The provider manages its kitchen.

### BR-224 · A1-Q12.17
Allow either party or both to supply materials. Track ownership, usage, waste, output and remaining materials separately.

### BR-225 · A1-Q12.18
Link lots and documents and share necessary information for tracing, quality checks and recalls.

Proposed acceptance scenario — For 20 kg requested, 15 confirmed and shipped, 14 received, distinguish 5 kg unconfirmed from a 1 kg delivery shortage.

### BR-226 · A1-Q12.19
Link one account to multiple organizations with independent employment records, roles and permissions.

### BR-227 · A1-Q12.20
Delegate management by contract, operation, branch and time.

### BR-228 · A1-Q12.21
Track equipment owner, user, period, condition, maintenance responsibility and handover.

Proposed acceptance scenario — A manager in B cannot use accounting rights from A.

### BR-229 · A1-Q12.22
Require authorization at each organization and permission to use its data for the report.

### BR-230 · A1-Q12.23
Configure metrics, sources, scope, period and detail. Distinguish end-customer sales from transactions within the reporting group to avoid double counting.

### BR-231 · A1-Q12.24
Default to no sharing. Require an authorized purpose, scope, fields, time and applicable processing conditions.

### BR-232 · A1-Q12.25
Manage viewing, downloading, copying, printing, synchronization and export independently.

### BR-233 · A1-Q12.26
Support field restrictions, partial masking, anonymization and aggregate-only access.

Proposed acceptance scenario — A report viewer without export rights cannot download details.

### BR-234 · A1-Q12.27
Require personal permission, the partner grant, resource scope and applicable conditions together.

### BR-235 · A1-Q12.28
Use the active organization and role. Never pool permissions across organizations.

### BR-236 · A1-Q12.29
Support fixed, indefinite, scheduled or agreement-bound grants. Dependent rights cannot exceed the parent term.

### BR-237 · A1-Q12.30
Evaluate each source independently and check mandatory limits and valid authorization for each action.

Proposed acceptance scenario — Ending one agreement leaves an independent valid grant intact.

### BR-238 · A1-Q12.31
Support Draft, Pending Acceptance, Pending Approval, Scheduled, Active, Suspended with reactivation, Expired, Terminated, Rejected and Cancelled before activation. Track individual grants separately.

### BR-239 · A1-Q12.32
Revoke by resource, group, action, branch or grantee.

### BR-240 · A1-Q12.33
Stop new operations. Retain limited rights to settle pending transactions, reconciliation, returns and related obligations.

### BR-241 · A1-Q12.34
Apply resource policy to stop updates or use, request deletion, restrict retention or permit continued use of an allowed version. Distinguish platform copies from external exports.

### BR-242 · A1-Q12.35
Authorized parties can suspend a defined scope immediately, record the reason and review afterward.

### BR-243 · A1-Q12.36
Log grants, changes, usage, denials, exports, onward sharing, suspension and revocation with actor, active and owning organizations, resource, grant source, action, time, result and relevant reasons.

Proposed acceptance scenario — After ordering expires, permit receipt of a shipment already sent under a valid settlement grant, but reject a new order.

### BR-244 · A2-Q01.1
Manage accounts centrally on the platform and link them to organizations.

### BR-245 · A2-Q01.2
Use one personal business account per person platform-wide and handle duplicates through a controlled process.

### BR-246 · A2-Q01.3
Manage accounts and employee records independently and allow linking.

### BR-247 · A2-Q01.4
Manage every account–organization relationship independently.

### BR-248 · A2-Q01.5
Keep one current membership per account and organization with multiple roles, scopes and participation history.

### BR-249 · A2-Q01.6
An employee link is optional depending on the relationship.

Proposed acceptance scenario — An investor may have a membership without an employee record.

### BR-250 · A2-Q01.7
Generate a unique account ID that stays fixed throughout the account’s lifetime.

### BR-251 · A2-Q01.8
Support phone, email, username and links to external identity providers.

### BR-252 · A2-Q01.9
Every business user must have a personal phone number.

### BR-253 · A2-Q01.10
Allow multiple emails and phone numbers per account, with primary or secondary designation, verification status and purpose.

### BR-254 · A2-Q01.11
Each verified login email or phone belongs to one business account at a time.

### BR-255 · A2-Q01.12
Usernames must be unique across the entire platform. Employee codes remain organization-scoped under BR-256.

### BR-256 · A2-Q01.13
Allow configured organization-scoped codes with appropriate authentication.

Proposed acceptance scenario — Two organizations use NV001. Resolve it only in the selected organization.

### BR-257 · A2-Q01.14
Create the local employee record and invite the person to confirm the link.

### BR-258 · A2-Q01.15
Show local invitation delivery and processing status without revealing global account existence.

### BR-259 · A2-Q01.16
Show organization, brand, branch, position, intended scope and inviter.

### BR-260 · A2-Q01.17
Allow acceptance, refusal, wrong-recipient reports and requests for further verification.

### BR-261 · A2-Q01.18
Keep the local employee record without activating the link or granting access.

### BR-262 · A2-Q01.19
Stop automatic linking and verify the identity conflict.

### BR-263 · A2-Q01.20
Verify and release identifiers through a controlled process that protects the old account and enables eligible reuse.

### BR-264 · A2-Q01.21
Verify ownership, resolve conflicts and preserve history through a controlled merge.

Proposed acceptance scenario — If email and phone point to different accounts, do not link either automatically or reveal the other employer.

### BR-265 · A2-Q01.22
Allow HR records, assignments and applicable internal processes before account provisioning.

### BR-266 · A2-Q01.23
Use one primary employee record per organization with multiple assignments, positions, contracts and employment periods.

### BR-267 · A2-Q01.24
End employment and revoke related rights locally. Retain the account and other valid independent relationships.

### BR-268 · A2-Q01.25
Verify the prior record, record a new employment period, relink if needed and grant access for the current job.

### BR-269 · A2-Q01.26
Keep records independent. Support field-specific update requests with appropriate confirmation.

Proposed acceptance scenario — Editing the phone in LT-042 leaves U01 sign-in unchanged.

### BR-270 · A2-Q01.27
Separate business and customer accounts by purpose, permissions and data. Permit verified identity links when needed.

### BR-271 · A2-Q01.28
Allow shared sign-in identity where permitted. Separate profiles, data and benefits by brand or loyalty program.

Proposed acceptance scenario — Shared sign-in does not reveal another brand’s purchase history.

### BR-272 · A2-Q01.29
Separate privileged platform administration accounts from personal business accounts.

### BR-273 · A2-Q01.30
Prohibit shared personal accounts. Support shared devices with individual staff identification.

### BR-274 · A2-Q01.31
Devices have no separate login accounts. Staff authenticate to operate terminals or open restricted modes. Displays may link to an authenticated session. Screenless peripherals receive authorized commands. (A2-Q05.32–37)

### BR-275 · A2-Q01.32
Support service accounts for systems, applications and integration partners with independent permissions and lifecycles.

Proposed acceptance scenario — Two cashiers share a POS terminal. Attribute each refund to its individual operator.

### BR-276 · A2-Q02.1
Maintain a platform personal profile and independent membership, employee and customer profiles.

### BR-277 · A2-Q02.2
Provide one Membership Profile per membership, including for non-employees.

### BR-278 · A2-Q02.3
Support basic and personal details, contacts, addresses, localization, preferences, privacy and verification status. Distinguish mandatory, optional and sensitive fields.

### BR-279 · A2-Q02.4
Require a display name, the mandatory personal phone number under BR-252 and only other information needed for login, authentication and recovery.

### BR-280 · A2-Q02.5
Evaluate completeness separately for each purpose and business process.

Proposed acceptance scenario — A missing phone prevents activation. Incomplete payroll data alone does not block POS work.

### BR-281 · A2-Q02.6
Support full, preferred, internal, employment, customer-facing and customer profile names by purpose and scope. A username identifies a login.

### BR-282 · A2-Q02.7
Support a full name and optional components with locale- and purpose-specific display.

### BR-283 · A2-Q02.8
Allow duplicates, warn when needed and disambiguate using employee codes or suitable details.

### BR-284 · A2-Q02.9
Separate personal, work and public photos.

### BR-285 · A2-Q02.10
Organizations may allow self-editing, require approval or restrict editing to administrators within their scope.

### BR-286 · A2-Q02.11
Use defaults, initials, role icons or organization branding without borrowing unauthorized photos.

Proposed acceptance scenario — Distinguish two employees named Nam using NV001 and NV028.

### BR-287 · A2-Q02.12
Track purpose, scope, verification status and permissions independently per contact.

### BR-288 · A2-Q02.13
Support multiple addresses by type and purpose.

### BR-289 · A2-Q02.14
Collect only when needed and use separate protected records with appropriate access and retention.

### BR-290 · A2-Q02.15
Use separate payment profiles by purpose including payroll, profit distributions, reimbursements and other payments.

### BR-291 · A2-Q02.16
Manage emergency contacts within each organization’s employee record.

Proposed acceptance scenario — Changing a work contact does not change the login phone.

### BR-292 · A2-Q02.17
The account holder edits it. Special fields require verification or controlled support.

### BR-293 · A2-Q02.18
Limit administrators to local profiles and allow requests for updates.

### BR-294 · A2-Q02.19
Allow selection, preview and confirmation of permitted fields before copying them locally.

### BR-295 · A2-Q02.20
Allow field-specific requests to selected organizations under their approval policies.

### BR-296 · A2-Q02.21
Configure approval by field, sensitivity, editor role and organization policy.

### BR-297 · A2-Q02.22
Detect version conflicts, show changes and require reconfirmation where needed.

### BR-298 · A2-Q02.23
Support effective dates and history for eligible business fields.

Proposed acceptance scenario — A pending change from A to B detects an intervening change to C before approval.

### BR-299 · A2-Q02.24
Configure visibility by field, audience, purpose and authorized scope.

### BR-300 · A2-Q02.25
Scope the directory by organization, brand, branch, department and permission.

### BR-301 · A2-Q02.26
Configure customer-facing staff details by brand, branch, channel and interface.

### BR-302 · A2-Q02.27
Use a configured safe fallback or hide the field.

Proposed acceptance scenario — Hide a missing public name instead of exposing a login email.

### BR-303 · A2-Q02.28
Support platform-wide preferences and overrides per organization, app or device where appropriate.

### BR-304 · A2-Q02.29
Distinguish mandatory organization settings, permitted personalization and defaults.

### BR-305 · A2-Q02.30
Synchronize by preference type and distinguish account, application and device settings.

Proposed acceptance scenario — A shared POS does not carry the previous cashier’s personal settings into the next session.

### BR-306 · A2-Q02.31
Track actor, time, source, approval and appropriate before and after values per field and sensitivity.

### BR-307 · A2-Q02.32
Preserve original details on documents and traceable transactions. Show current names on appropriate interfaces.

### BR-308 · A2-Q02.33
Stop sharing and updates based on that relationship. Retain necessary business records under applicable retention policies and remaining permissions.

### BR-309 · A2-Q02.34
Verify requests, classify data, process within responsibility and retention rules, and communicate the outcome.

Proposed acceptance scenario — After a rename, the original receipt retains the recorded name.

### BR-310 · A2-Q03.1
Platform Admin provisions the first Organization Admin. The organization manages additional administrators.

### BR-311 · A2-Q03.2
Organization Admins and people they explicitly authorize may create staff accounts within the delegated scope.

### BR-312 · A2-Q03.3
Allow requests, but require approval by an authorized party before granting those privileges.

### BR-313 · A2-Q03.4
Require one for staff. Owners, investors and other authorized participants can use their relevant relationship record.

### BR-314 · A2-Q03.5
Allow early preparation and verification with scheduled access.

Proposed acceptance scenario — A delegate limited to CN01 cannot provision a CN02 cashier.

### BR-315 · A2-Q03.6
Support manual and bulk creation, Excel/CSV import, existing employee records, HR integrations and authorized APIs under the same authorization and verification rules.

### BR-316 · A2-Q03.7
Collect the minimum for the purpose. Require a name, organization context, applicable relationship record and a phone or email for remote delivery.

### BR-317 · A2-Q03.8
Require it before completing business account activation.

### BR-318 · A2-Q03.9
Allow system suggestions, administrator assignment or user choice at activation. Enforce platform-wide uniqueness.

### BR-319 · A2-Q03.10
Preview row-level validation, allow correction and let the operator process the complete valid batch or just valid rows without revealing other organizations.

Proposed acceptance scenario — Allow an email invitation before phone entry, but block activation until personal phone verification.

### BR-320 · A2-Q03.11
Support configurable SMS, email, Zalo where integrated, in-app invitations for existing users, personal QR codes and single-use links.

### BR-321 · A2-Q03.12
Allow in-store activation with recipient verification.

### BR-322 · A2-Q03.13
Configure validity by invitation type, privilege level and platform policy.

### BR-323 · A2-Q03.14
Limit resends, invalidate previous activation credentials and retain history.

### BR-324 · A2-Q03.15
Authorized revocation takes immediate effect.

### BR-325 · A2-Q03.16
Invalidate the old invitation, recheck details and reissue. If accepted, follow the incorrect-link procedure.

### BR-326 · A2-Q03.17
Bind each invitation to a specific recipient or record.

Proposed acceptance scenario — A replaced invitation cannot be used after correcting the recipient.

### BR-327 · A2-Q03.18
Users set their own authentication methods after verification during activation.

### BR-328 · A2-Q03.19
Verify the personal phone before completing activation.

### BR-329 · A2-Q03.20
Verify email for login, recovery and operations requiring verified email.

### BR-330 · A2-Q03.21
Apply the steps appropriate to the account type, including invitation validation, scope review, verification, acceptance, minimum profile, authentication setup, applicable terms, activation and access checks.

### BR-331 · A2-Q03.22
No. Sign in, confirm the link and meet any additional organization requirements.

### BR-332 · A2-Q03.23
Save eligible progress and repeat expired verification steps.

### BR-333 · A2-Q03.24
Require an effective membership, role, scope and applicable conditions.

Proposed acceptance scenario — Friday activation does not enable POS before Monday’s assignment starts.

### BR-334 · A2-Q03.25
Configure approval by initiator, account type, proposed role, scope and privilege level.

### BR-335 · A2-Q03.26
Track invitation status separately from account status.

### BR-336 · A2-Q03.27
Support Draft, Pending Approval, Ready, Sent, Pending Verification, Accepted, Declined, Expired, Revoked, Delivery Failed and Verification Required for additional checks.

### BR-337 · A2-Q03.28
Invalidate the invitation, retain necessary records and history, allow reissue and apply retention policy to unactivated records.

Proposed acceptance scenario — An expired invitation at B leaves the active account at A intact.

### BR-338 · A2-Q03.29
Immediately suspend affected access, verify the incident, revoke the incorrect link, review activity and relink under control. Preserve unrelated valid relationships.

### BR-339 · A2-Q03.30
Cancel the invitation or revoke local access, update recruitment status and preserve necessary history.

### BR-340 · A2-Q03.31
Recheck the grant basis and approval authority. Allow reassignment to an eligible manager.

### BR-341 · A2-Q03.32
Record creation, approvals, delivery, resends, verification, refusals, revocation, activation and exceptions. Exclude passwords, OTPs and activation secrets from business logs.

Proposed acceptance scenario — Record a verification event without its OTP.

### BR-342 · A2-Q04.1
Manage concurrent relationships independently within one membership.

### BR-343 · A2-Q04.2
Separate ownership, investment, employment, administration, representation, independent contracting, advisory and other configured relationships from authorization roles.

### BR-344 · A2-Q04.3
Assign a unique, independent ID stable throughout the membership lifecycle.

### BR-345 · A2-Q04.4
Allow pending assignment or access only to permitted personal functions.

### BR-346 · A2-Q04.5
Set no fixed business cap. Support controls for unusual activity.

Proposed acceptance scenario — One membership holds employment and investment independently.

### BR-347 · A2-Q04.6
Identify the account first. Establish membership upon confirmed participation or completion of a valid relationship process.

### BR-348 · A2-Q04.7
Reuse current membership and review additional relationships, assignments or rights separately.

### BR-349 · A2-Q04.8
Detect duplicate requests and reuse or update the existing request under control.

### BR-350 · A2-Q04.9
When enabled, an existing business account may request access through an organization-issued code or link. Require approval and individual confirmation. A QR code alone grants no access.

### BR-351 · A2-Q04.10
Verify and link the record, preserving prior employment history.

### BR-352 · A2-Q04.11
Warn and allow authorized review, primary record selection or controlled merging.

Proposed acceptance scenario — Accept CN03 and decline CN04 without duplicating membership or disclosing another employer.

### BR-353 · A2-Q04.12
Allow multiple units within the organization according to each assignment and scope.

### BR-354 · A2-Q04.13
Allow an optional primary work unit for operational purposes without granting additional rights.

### BR-355 · A2-Q04.14
Support individual start and end times, schedules and open-ended assignments.

### BR-356 · A2-Q04.15
Support requests, duration, work scope, approval and automatic expiry.

### BR-357 · A2-Q04.16
End the old assignment on the effective date, create the new one, adjust rights and preserve history.

### BR-358 · A2-Q04.17
Allow concurrent positions by scope and time with checks for conflicting responsibilities.

Proposed acceptance scenario — A three-day posting expires without ending the permanent assignment.

### BR-359 · A2-Q04.18
Track multiple grant sources with individual basis, scope and effective period.

### BR-360 · A2-Q04.19
Revoke rights derived from it and reevaluate independent sources still in force.

### BR-361 · A2-Q04.20
Create or activate access only when needed, authorized and appropriately confirmed.

### BR-362 · A2-Q04.21
Distinguish A1-Q12 partner access from direct membership. Create direct membership only on independent grounds or for an approved need.

Proposed acceptance scenario — Ending management duties leaves independently granted investor reports available.

### BR-363 · A2-Q04.22
Track Pending Approval, Scheduled, Active, Suspended with reactivation, Expired, Terminated, Rejected and Cancelled before effectiveness separately from account, invitation, employment and assignment states.

### BR-364 · A2-Q04.23
Support fixed, indefinite and relationship-dependent terms.

### BR-365 · A2-Q04.24
Detect conflicts before expiry and resolve valid scope and timing without automatically extending rights beyond their basis.

### BR-366 · A2-Q04.25
Allow suspension by relationship, assignment, role, unit or authorized operational scope.

### BR-367 · A2-Q04.26
Limit suspension to the affected organization and retain valid relationships elsewhere.

### BR-368 · A2-Q04.27
Configure by reason and recovery conditions. Recheck grant sources before reactivation and exclude expired rights.

Proposed acceptance scenario — Restore CN01 after suspension only if the assignment is still valid.

### BR-369 · A2-Q04.28
Allow exit requests, confirmation, responsibility review and handover according to relationship type.

### BR-370 · A2-Q04.29
Check operational dependencies by role and responsibility. Reassign outstanding work without requiring continued access by a departed user.

### BR-371 · A2-Q04.30
Revoke rights and invalidate affected sessions or organization contexts while preserving independent valid sessions.

### BR-372 · A2-Q04.31
Delete only erroneous records never effective and without access or business data. Otherwise end membership and retain history per policy.

### BR-373 · A2-Q04.32
Reuse the applicable membership ID, record a new participation period, reconfirm and grant rights under current conditions.

### BR-374 · A2-Q04.33
Reuse the current membership and add confirmed employment and new assignments.

Proposed acceptance scenario — A returning cashier does not regain former management rights.

### BR-375 · A2-Q04.34
Users see their own list. Organizations see only their own scope. Exceptional support or review requires authorization and logging.

### BR-376 · A2-Q04.35
Show relationships, assignments, effective permissions, sources, terms and reasons within the viewer’s scope.

### BR-377 · A2-Q04.36
Record establishment, confirmation, assignments, scope changes, grants, suspension, restoration, handover, exit and rejoining.

Proposed acceptance scenario — An authorized reviewer can trace a report grant to G01.

### BR-378 · A2-Q05.1
Centralize authentication on the platform and support single sign-on (SSO) across authorized applications. Check access separately for each app.

### BR-379 · A2-Q05.2
Support a shared portal, application-specific entry points and white-label sign-in pages.

### BR-380 · A2-Q05.3
Resolve the organization before or after authentication according to entry point and method.

### BR-381 · A2-Q05.4
Use centralized business identity with controlled SSO and policy-based reauthentication. Keep customer identity separate.

### BR-382 · A2-Q05.5
Use a separate portal, privileged accounts, authentication policies and sessions.

Proposed acceptance scenario — A valid business session does not open the privileged portal.

### BR-383 · A2-Q05.6
Allow methods by account type, app and policy, including password login, OTP, email links, employee code with personal PIN, passkeys, QR confirmation, linked providers and enterprise SSO.

### BR-384 · A2-Q05.7
Only verified identifiers enabled for login qualify.

### BR-385 · A2-Q05.8
Use one field for username, email or phone with deterministic format handling.

### BR-386 · A2-Q05.9
Disallow formats easily confused with login emails or phone numbers.

### BR-387 · A2-Q05.10
Allow OTP, passkeys, magic links and other permitted passwordless methods according to policy.

### BR-388 · A2-Q05.11
Allow alternatives when both authentication and recovery satisfy policy. The personal phone requirement remains.

### BR-389 · A2-Q05.12
Support device and operating system biometrics with an appropriate authenticator.

Proposed acceptance scenario — A verified contact email without login permission cannot sign in.

### BR-390 · A2-Q05.13
Support approved providers with verified account links.

### BR-391 · A2-Q05.14
Continue activation only with a valid invitation. Do not create an account otherwise.

### BR-392 · A2-Q05.15
Require login or proof of control of the existing account before linking.

### BR-393 · A2-Q05.16
Support enterprise SSO with configured providers, scope and policies.

### BR-394 · A2-Q05.17
End the dependent login method and rights. Preserve valid independent relationships and methods.

Proposed acceptance scenario — Ending SSO at A preserves independent access at B.

### BR-395 · A2-Q05.18
Enter it automatically if eligible and check access before opening an app.

### BR-396 · A2-Q05.19
Support selection, last-used organization or a configured default according to context and policy.

### BR-397 · A2-Q05.20
Allow limited personal profile, security and eligible join-request functions.

### BR-398 · A2-Q05.21
Retain the valid destination and check authentication, organization, permissions and resource state before opening it.

### BR-399 · A2-Q05.22
Deny entry with an appropriate notice and offer other authorized apps or organizations.

### BR-400 · A2-Q05.23
Determine selection by app, task, device, permissions and eligible branch count.

Proposed acceptance scenario — Deny a stale shift approval link without redirecting to another employer.

### BR-401 · A2-Q05.24
Support multiple POS authentication methods under device and organization policy.

### BR-402 · A2-Q05.25
Resolve the organization first and require appropriate authentication.

### BR-403 · A2-Q05.26
Authenticate the incoming person and verify assignment, permissions and working status before switching.

### BR-404 · A2-Q05.27
Configure by order type, takeover rights, shift and handover process. Retain creator and subsequent operator history.

### BR-405 · A2-Q05.28
Keep sign-in and shift opening separate. Allow configured prompts to open a shift after login.

### BR-406 · A2-Q05.29
Support quick lock, policy-based automatic lock, authenticated unlock and switching to another authorized operator.

### BR-407 · A2-Q05.30
The manager authenticates personally and approves only the specified action. The POS operator remains unchanged.

### BR-408 · A2-Q05.31
Invalidate prior approval and require confirmation again.

Proposed acceptance scenario — Lan approves VND 150,000 for DH-1024. Changing to VND 250,000 requires new approval. Nam remains the operator.

### BR-409 · A2-Q05.32
Authorized staff sign in and open a restricted customer mode. Require staff reauthentication to return to administration.

### BR-410 · A2-Q05.33
Distinguish the staff member opening the kiosk, receiving device, ordering customer and any order handler.

### BR-411 · A2-Q05.34
Authorized staff open a restricted kitchen display mode. Identify individual operators for actions requiring attribution.

### BR-412 · A2-Q05.35
Open or link them from authenticated staff sessions. Limit displayed data and exclude administrative controls.

### BR-413 · A2-Q05.36
Accept commands from authorized apps or connectors within authenticated operations without separate user accounts.

### BR-414 · A2-Q05.37
Allow handover to authorized staff with a bounded transition. Stop the mode when authorization lapses.

Proposed acceptance scenario — A kiosk customer cannot access staff controls. A printer requires no employee login of its own.

### BR-415 · A2-Q05.38
Support controlled offline operation only for eligible apps and activities.

### BR-416 · A2-Q05.39
Limit continued operation to eligible devices and the time and scope allowed by offline policy.

### BR-417 · A2-Q05.40
Require previous online authentication, an authorized device and unexpired offline authorization.

### BR-418 · A2-Q05.41
Allow only approved employees with valid offline authentication eligibility for that device.

### BR-419 · A2-Q05.42
Define an allowlist by app, role, device and risk.

### BR-420 · A2-Q05.43
Bound offline grants, revalidate immediately on reconnect, terminate invalid access and review offline transactions.

Proposed acceptance scenario — Deny offline restart after the grant expires. Recheck suspended assignments on reconnect.

### BR-421 · A2-Q05.44
Use generic responses before identity verification to avoid revealing whether an account exists.

### BR-422 · A2-Q05.45
Use risk-based attempt limits, delays, additional verification or temporary suspension.

### BR-423 · A2-Q05.46
Evaluate risk and notify, request additional verification, restrict access or temporarily suspend as appropriate.

### BR-424 · A2-Q05.47
Configure additional verification by operation, transaction value, role and risk.

### BR-425 · A2-Q05.48
Apply notification policies by account type and risk. Mandatory notifications cannot be disabled by users.

### BR-426 · A2-Q05.49
Record events needed for review and incident handling, including outcomes, offline access and POS operator switches. Exclude passwords, PINs, OTPs and authentication secrets from business logs.

Proposed acceptance scenario — Log a failed PIN attempt without the PIN.

### BR-427 · A2-Q02.35
Encrypt all user information stored in databases across all apps and user types, including administrators, employees and customers. This includes phone numbers, email addresses, citizen ID (CCCD) numbers and any stored copies of ID documents. Apply the same protection to historical and replicated data.

Proposed acceptance scenario — Verify that a database dump and backup contain no plaintext test profile values, including phone, email and CCCD. Authorized lookup, login and duplicate detection still work. Unauthorized users cannot retrieve the values.

### BR-428 · A2-Q06.1
The platform sets minimum requirements. Organizations may impose stricter conditions.

### BR-429 · A2-Q06.2
One shared platform account password when password authentication is used. The privileged Platform Admin account remains separate.

### BR-430 · A2-Q06.3
Require 15 characters for single-factor passwords. Allow a minimum of 8 only when MFA always applies. Support lengths of at least 64 characters, spaces and Unicode.

### BR-431 · A2-Q06.4
No. Prioritize length and check for weak, common or compromised passwords.

### BR-432 · A2-Q06.5
Require changes on suspected exposure, security incidents or valid remediation requests. Do not enforce periodic rotation.

### BR-433 · A2-Q06.6
Allow both with safeguards for shared devices.

### BR-434 · A2-Q06.7
Admins may only initiate authorized resets. Users set their own passwords.

### BR-435 · A2-Q06.8
Offer revocation of other sessions on voluntary change. Revoke old sessions after a forgotten password reset. Revoke all sessions and require reauthentication on suspected takeover. Apply offline limits to POS and recheck on reconnect.

### BR-436 · A2-Q06.9
Support eligible business apps and devices such as POS, KDS, inventory and tableside terminals.

### BR-437 · A2-Q06.10
One personal PIN per organization, usable at branches with valid assignments.

### BR-438 · A2-Q06.11
Require at least six digits, support longer policies and reject easily guessed PINs.

### BR-439 · A2-Q06.12
Allow matches only after separately identifying the employee before PIN verification.

### BR-440 · A2-Q06.13
Allow eligible business login, unlock, operator switching and action confirmation under policy. Sensitive actions may require stronger authentication.

### BR-441 · A2-Q06.14
Managers may only request a reset or revoke the PIN. Employees set their new PIN.

### BR-442 · A2-Q06.15
Limit attempts, increase delays, temporarily suspend PIN access and require stronger authentication as needed. Assess scope before affecting other organizations.

### BR-443 · A2-Q06.16
Only on authorized offline devices for previously authenticated staff with valid grants. Maintain retry limits offline and across restarts.

Proposed acceptance scenario — Restarting an offline POS preserves failed PIN attempts.

### BR-444 · A2-Q06.17
Require MFA for Platform Admins, Organization Admins, permission administrators and sensitive financial access. Apply policies based on HR data access, managerial duties, cashier device and risk, and service and bar staff operations. Customers may opt in or be required by risk.

### BR-445 · A2-Q06.18
Classify by strength and eligibility. Support TOTP, user-verified passkeys, security keys, transaction-confirming push and risk-limited SMS OTP. Count only independent factors as MFA. Recovery codes restore access.

### BR-446 · A2-Q06.19
Require phishing-resistant authentication such as a user-verified passkey or suitable security key.

### BR-447 · A2-Q06.20
Support primary and backup methods with policy limits.

### BR-448 · A2-Q06.21
Allow stricter organization policies while enforcing platform minimums.

### BR-449 · A2-Q06.22
Evaluate current assurance and step up if the destination policy is unmet.

Proposed acceptance scenario — Hà must meet Lá Tea admin MFA requirements after using the Mây Coffee POS.

### BR-450 · A2-Q06.23
Configure by operation, permission, transaction value and risk. Cover login identifier, MFA and admin access changes, full CCCD display, personal data exports, payout account changes, large refunds, revenue, stock and debt adjustments, security settings and high-impact administration.

### BR-451 · A2-Q06.24
Use a backup method, recovery code or controlled identity verification.

### BR-452 · A2-Q06.25
Issue multiple single-use codes, display them at issuance and invalidate previous codes on regeneration.

Proposed acceptance scenario — Reject used codes and unused codes from a replaced set.

### BR-453 · A2-Q06.26
Allow only authorized recovery assistance. Admins cannot directly disable platform-wide personal factors.

### BR-454 · A2-Q06.27
Require sufficiently strong reauthentication or completed recovery, send notifications and record history.

### BR-455 · A2-Q06.28
Record successes, failures, recovery, revocation and policy changes. Exclude passwords, PINs, OTPs, recovery codes and authentication secrets. Encrypt personal information under BR-427.

## 4. Open decisions and risks
- A2-Q07 · Define device eligibility, session limits, handover timeouts and offline validity. Confirm allowed offline operations per module.
- A1-Q08. Define rules for creating, approving and releasing automated production orders in M29.
- A1-Q07. Define source selection when ingredient settings conflict, approval thresholds, controls across legal entities and the exact time of consumption in group F.
- A1-Q05. Define approval roles and how split fulfillment handles revenue attribution, inventory, refunds, reconciliation and legal entities.
- A1-Q06. Selection among multiple eligible sites and handling of affected preorders require further detail. No primary location is assumed.
- M44. Define fee calculations, dispute procedures, compliance checks and suspension effects on downstream grants. A1-Q12 covers cross-organization supply permissions.
- A1-Q03. Who approves changes, which operations require a legal entity and how should inherited changes affect active branches? See the [glossary](glossary.md).
- A1-Q10. Define detailed formulas and accounting in finance.
- A.3. Define whether Organization Admin and Owner coincide and who grants ownership. Treating these roles as equivalent prematurely could grant unintended access.
- [A.1 review](A1-review.md) records unresolved cases separately from the 243 decisions.
