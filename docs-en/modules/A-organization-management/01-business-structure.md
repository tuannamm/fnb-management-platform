# A.1 — Business structure and ownership

## A1-Q01 — Accounts and organizations (confirmed)

```text
Nam (User)
├── ABC F&B      ── Owner
└── Lá Tea       ── Employee

Platform Admin
└── Provisions first Organization Admin
    └── Organization Admin or scoped delegate creates staff accounts
```

### A1-Q01.1 — Can one account own and join multiple independent organizations?

**B. Yes.** Each organization assigns roles independently. A role in one organization grants no access to another.

### A1-Q01.2 — Who creates business accounts?

Business users cannot self-register. Platform Admin provisions the first Organization Admin. The organization manages subsequent administrators. Organization Admins and their explicitly authorized delegates can create staff accounts within scope. (A2-Q03.1–2)

Creating an organization is covered by A1-Q02.3. Whether the Organization Admin and Owner roles coincide remains open. Customer membership enrollment is a separate process.

### A1-Q01.3 — Can an owner of one organization work as an employee of another?

**A. Yes.** The same account can hold both roles independently.

For example, Nam owns Mây Coffee, co-owns Bếp Nhà with Minh and works at Lá Tea. One login lets Nam work across all three. Minh’s access to Bếp Nhà gives him no access to Mây Coffee. Nam has only his assigned staff permissions at Lá Tea.

## A1-Q02 — Tenant and organization (confirmed)

```text
Platform
├── Tenant 01 = Organization ABC F&B
│   ├── Mây Coffee
│   │   └── Branch 01
│   └── Bếp Nhà
└── Tenant 02 = Organization XYZ
    └── Empty at setup
```

### A1-Q02.1 — How many organizations belong to a tenant?

**A.** One tenant corresponds to exactly one organization and vice versa. The organization defines the data boundary and may manage multiple brands and branches.

### A1-Q02.2 — Does an organization have to be an incorporated company?

**B. No.** The platform supports individual operators, household businesses, companies and other business organizations.

### A1-Q02.3 — Must the first brand and branch be created during setup?

**C.** Platform Admin can create an empty organization or set up its first brand and branch at the same time.

### A1-Q02.4 — Do organizations with the same owner share data automatically?

**B. No.** Data stays separate by default. Sharing requires explicit permission. For example, owning both Mây Coffee and Bếp Nhà does not give staff at one business access to the other’s sales.

## A1-Q03 — Organizations and legal entities (confirmed)

```text
ABC F&B (default LE-01)
├── Legal Entities
│   ├── LE-01
│   ├── LE-02
│   └── LE-03
├── Mây Coffee
│   ├── Branch 01 ── LE-01 (inherited)
│   └── Branch 02 ── LE-02 (branch override)
└── Bếp Nhà (LE-03)
    └── Branch 03 ── LE-03 (brand override)
```

[Glossary](../../glossary.md) · [BRD](../../BRD.md)

### A1-Q03.1 — How many legal entities can an organization manage?

**B.** An organization may manage multiple legal entities. A branch has at most one primary legal entity at any given time.

### A1-Q03.2 — Is a legal entity required at setup?

**B.** Setup can proceed without a legal entity. Require missing information when an operation depends on it.

### A1-Q03.3 — Who can create and manage legal entities?

**B.** Only the Organization Admin of the relevant organization can create and manage these records. Platform Admin, Owner or reporting permissions alone do not grant this authority.

### A1-Q03.4 — How does a branch select its primary legal entity?

**D.** The organization provides the default. A brand may override it. An authorized branch override takes precedence over both. Selecting an existing entity is distinct from editing its record.

### A1-Q03.5 — Can an operating branch change its primary legal entity?

**C.** Changes require approval, support scheduled activation and preserve historical transactions and invoices under their original entity.

### A1-Q03.6 — Can access and reporting be scoped by legal entity?

**B.** Support both entity-scoped permissions and reports. Report access follows the viewer’s authorized scope.

### A1-Q03.7 — How are supporting documents and permits managed?

**C.** Manage documents, validity periods, version history and expiry alerts for each legal entity.

## A1-Q04 — Organizations and brands (confirmed)

```text
ABC F&B
├── Mây Coffee
│   ├── Branch 01
│   └── Branch 02
├── Bếp Nhà
│   └── Branch 03
└── Lá Online (Draft, no branches)

Brand Admin (Minh)
├── Mây Coffee
└── Bếp Nhà
```

### A1-Q04.1 — How many brands can one organization own?

**B.** An organization can own multiple brands without a business-level cap.

### A1-Q04.2 — Who may own and use a brand?

**A1-Q09.1 · C.** Exactly one organization owns each brand. Other organizations may use it only within the scope and term of a franchise grant.

> Superseded decision — **A.** Exactly one organization owns the brand. Only that organization may use it.

### A1-Q04.3 — How are brands organized?

**A.** Brands are independent peers. There is no parent brand, sub-brand or brand group.

### A1-Q04.4 — Does a single outlet need a brand?

**A.** Every branch must belong to a brand, including the only branch of a business.

### A1-Q04.5 — Who can create brands after onboarding?

**B.** Only Organization Admin can create brands after setup. Initial provisioning by Platform Admin follows A1-Q02.3.

### A1-Q04.6 — Can one Brand Admin manage multiple brands?

**C.** Yes. Brand Admin manages one or more assigned brands within the organization.

### A1-Q04.7 — How do brands share data?

**C.** Within one organization, brand data is separate by default. Sharing is configurable by data type.

### A1-Q04.8 — How can a brand be created?

**D.** Support creation from scratch, copying, templates and data import.

### A1-Q04.9 — Which interfaces support white-label branding?

**C.** Each brand can configure POS, management, staff, website and customer interfaces separately.

### A1-Q04.10 — Can a brand change its name and identity?

**C.** Support version history, preview, scheduled activation and restoration of previous names and identities.

### A1-Q04.11 — Can a brand exist before its first branch?

**A.** Yes. A brand can remain in Draft with zero branches. This supports preparation for online sales before a physical outlet opens.

### A1-Q04.12 — When can a brand be permanently deleted?

**C.** Only a draft with no business data may be permanently deleted. All other brands may only be archived.

## A1-Q05 — Brands and branches (confirmed)

```text
Mây Coffee
├── Online Store (Virtual)
│   ├── Website
│   └── Mobile App
└── Quận 1 (Physical)
    ├── POS
    └── QR Order

Order #1001
├── Sales Channel       Website
├── Selling Branch      Online Store
├── Fulfillment Branch  Quận 1
└── Service Mode        Delivery
```

Example of configured routing. A brand can start online without a physical storefront. The website is a channel. The virtual branch records the sale and a physical branch can prepare it.

### A1-Q05.1 — How many branches per brand?

**B.** A brand may have multiple branches without a business cap.

### A1-Q05.2 — How many brands per branch?

**A.** Each branch belongs to exactly one brand at a time.

### A1-Q05.3 — How do online brands sell?

**B.** Support physical and virtual branches with each sale assigned to a branch.

### A1-Q05.4 — How to activate online sales without a branch?

**C.** Offer automatic or manual virtual branch setup on activation.

### A1-Q05.5 — How many service modes?

**B.** Enable multiple service modes independently.

### A1-Q05.6 — How many sales channels?

**B.** Support multiple channels with separate settings and status.

### A1-Q05.7 — How are branches grouped?

**C.** Allow membership in multiple optional groups.

### A1-Q05.8 — Who creates branches after setup?

**B.** Organization Admin and explicitly authorized Brand Admins.

### A1-Q05.9 — What is the Branch Manager scope?

**C.** Manage assigned branches across brands in one organization.

### A1-Q05.10 — How flexible are hours?

**C.** Configure days, intervals, channels, service modes, holidays, overnight hours and advance orders.

### A1-Q05.11 — How is business date set?

**B.** Set a business-day cutoff per branch.

### A1-Q05.12 — Who routes online orders?

**C.** Configure customer choice, automated routing and staff assignment.

### A1-Q05.13 — Can selling and fulfillment differ?

**B.** Default to the same branch but allow separate selling and fulfillment branches by configured workflow.

### A1-Q05.14 — Can branch type change?

**C.** Allow physical and virtual conversion both ways with eligibility checks, approval and preserved history.

### A1-Q05.15 — Can branches transfer brands?

**C.** Allow within one organization with approval, scheduling, dependency checks and historical preservation.

### A1-Q05.16 — Which statuses are tracked?

**C.** Track lifecycle, operations and each channel separately.

### A1-Q05.17 — How to create branches?

**C.** Create from scratch, copy, use a template or import data.

### A1-Q05.18 — When can a branch be deleted?

**C.** Permanently delete only drafts without business data and archive all others.

## A1-Q06 — Physical locations and branches (confirmed)

```text
ABC F&B
├── Mây Coffee · M01
│   ├── L01 · Pickup and preparation
│   └── L02 · Preparation and delivery
└── Lá Tea · T01
    └── L01 · Preparation
```

L01 is one shared record. M01 uses L01 and L02 as peers. Each link specifies its own functions. The shared site grants no kitchen or inventory rights.

### A1-Q06.1 — Is Location a separate record?

**B.** A location is an independent, reusable record.

### A1-Q06.2 — Who manages the location directory?

**A.** The organization manages its location directory.

### A1-Q06.3 — Which branches can share a location?

**C.** Multiple branches across brands within the same organization can share a location.

### A1-Q06.4 — How many locations can a physical branch use?

**C.** A physical branch can link to multiple equal locations without primary or secondary designations.

### A1-Q06.5 — When does a virtual branch need a location?

**B.** A virtual branch can be created without a location. Require a physical site only for operations that need one.

### A1-Q06.6 — Can a location serve multiple functions?

**B.** Configure multiple simultaneous functions per branch–location link.

### A1-Q06.7 — Are handoff points tracked inside a location?

**A.** Use the common location address only. Do not manage separate handoff points within the site.

### A1-Q06.8 — Can locations share an address?

**C.** Allow matching addresses. Warn and suggest reusing an existing location before creating another.

### A1-Q06.9 — Who can see the address?

**C.** Configure visibility by audience and channel for customers, staff, drivers, suppliers and internal systems.

### A1-Q06.10 — Who can create and manage locations?

**B.** Organization Admin and explicitly authorized Brand Admins can create and manage locations.

### A1-Q06.11 — Can a branch relocate?

**C.** Support approved, scheduled relocation with checks on affected orders and preservation of historical records.

### A1-Q06.12 — Does sharing a location share resources?

**B.** Only location information is shared. Resources require separate management and authorization.

### A1-Q06.13 — What happens during a location closure?

**B.** Each location has its own schedule and status. Suspend only dependent operations. Channels that can serve from other sites remain available.

### A1-Q06.14 — When may a location be permanently deleted?

**C.** Only never-used locations with no business data may be deleted. Otherwise resolve active links before archiving.

## A1-Q07 — Central and branch warehouses (confirmed)

Example of internal replenishment within one legal entity. Branches request ingredients from central warehouses through stock transfers. A transfer request is separate from a supplier purchase order and from consumption during preparation.

```text
ABC F&B
├── W04 · Central warehouse (L02)
│   ├── Supplies W01
│   └── Supplies W02
├── M01 · Branch 01
│   └── W01 · Bar stock (L01)
└── M02 · Branch 02
    └── W02 · Bar stock (L03)
```

M01 requests 10 kg of coffee from W04. After any required approval, W04 dispatches 10 kg. W01 receives 8 kg. The remaining 2 kg stay in transit if another delivery is expected, or enter discrepancy handling if delivery is complete. W01 supplies the ingredients for drinks prepared there. W04 does not record a second issue for those drinks.

The earlier two-warehouse example for one drink was rejected under A1-Q07.13. Source configuration under A1-Q07.14 must resolve to one warehouse per dish. Different dishes in one order may use different warehouses.

### A1-Q07.1 — Who manages warehouses?

**C.** The organization manages warehouses and grants operating units access.

### A1-Q07.2 — How many central warehouses can an organization have?

**B.** Multiple central warehouses may serve different regions or operating needs.

### A1-Q07.3 — How many warehouses may a branch use?

**C.** A branch can use multiple peer warehouses. Operational settings determine the stock source.

### A1-Q07.4 — Can branches share a warehouse?

**C.** Authorized branches across brands within one organization can share a warehouse.

### A1-Q07.5 — How does a physical warehouse relate to a location?

**A.** Each physical warehouse belongs to one location. A location can contain multiple warehouses.

### A1-Q07.6 — Are internal storage areas supported?

**B.** Storage areas within a warehouse are optional.

### A1-Q07.7 — Must every branch have its own warehouse?

**C.** No. A branch may operate without inventory tracking. When enabled it may use dedicated or authorized shared warehouses.

### A1-Q07.8 — How does a virtual branch source stock?

**C.** A virtual branch may use its own warehouse, a shared warehouse or the fulfillment unit’s warehouse.

### A1-Q07.9 — Can one warehouse hold stock for several legal entities?

**A.** Each warehouse manages stock for only one legal entity at a time.

### A1-Q07.10 — Who can create and manage warehouses?

**C.** Organization Admin and users with the corresponding warehouse management permission.

### A1-Q07.11 — Can a Warehouse Manager manage several warehouses?

**C.** A Warehouse Manager can manage multiple assigned warehouses.

### A1-Q07.12 — How granular are warehouse permissions?

**B.** Control access separately for each warehouse action.

### A1-Q07.13 — Can one dish consume ingredients from multiple warehouses?

**A.** No. All ingredients for a given dish must be deducted from one warehouse.

### A1-Q07.14 — Which warehouse is used when sales and fulfillment differ?

**C.** Default to the fulfillment branch. Allow alternative sourcing based on ingredients and actual operations, subject to the single-warehouse rule per dish.

### A1-Q07.15 — How are shortages handled?

**C.** Configure blocking, warnings or permission-controlled negative stock by warehouse and ingredient.

### A1-Q07.16 — What can be reserved?

**C.** Reserve ingredients and finished goods according to the workflow.

### A1-Q07.17 — Which transfer directions are supported?

**C.** Allow transfers among authorized warehouses within an organization, including peers, with separate controls across legal entities.

### A1-Q07.18 — How are transfers controlled?

**C.** Support requests, configurable approval, dispatch, transit, partial receipt, discrepancy handling and completion.

### A1-Q07.19 — Which stock states are supported?

**C.** Track on-hand, available, reserved, in-transit, quarantine, damaged and expired quantities.

### A1-Q07.20 — When can a warehouse be deleted?

**C.** Only warehouses without business data may be permanently deleted. Otherwise resolve balances, documents and links before archiving.

### A1-Q07.21 — How is a warehouse assigned when a branch enables inventory tracking?

**C.** Choose automatic creation of a new warehouse or link an existing authorized warehouse.

### A1-Q07.22 — Can a branch configure several supply warehouses?

**C.** Configure multiple central warehouses per branch with priorities and ingredient coverage.

### A1-Q07.23 — Can a branch purchase directly from external suppliers?

**C.** Configure direct purchasing by branch and ingredient.

### A1-Q07.24 — How are internal replenishment requests created?

**C.** Support manual entry, suggested quantities, automatic drafts and automatic submission.

### A1-Q07.25 — Can requests follow a recurring schedule?

**B.** Schedule requests daily, weekly, monthly or on selected weekdays.

### A1-Q07.26 — What happens if the supplying warehouse cannot fill the request?

**C.** Allow partial fulfillment and keep the balance open for later supply or routing to another eligible central warehouse.

### A1-Q07.27 — How are replenishment limits applied?

**C.** Configure limits by branch, ingredient and period. Exceeding the limit requires approval.

### A1-Q07.28 — May a branch return ingredients to a central warehouse?

**B.** Allow returns with a reason, item condition, quality inspection and receipt confirmation.

#### Example of supply relationships

```text
W01 · Branch warehouse
├── Coffee  ── CW01 (1), CW02 (2)
└── Fruit ── Local supplier if permitted
```

The numbers indicate supply priority. Supply links determine where W01 requests replenishment. The warehouse used for each dish still follows A1-Q07.13–14.

### A1-Q07.29 — Is a separate central warehouse tier required?

**B.** No. All warehouses are peers. Capabilities and supply relationships determine which warehouses act as central warehouses.

### A1-Q07.30 — Can one warehouse perform several functions at once?

**B.** Allow multiple independently configurable capabilities per warehouse.

```text
W01 ── supplies W02
  └── serves sales at CN01
W02 ── serves sales at CN02
```

W01 and W02 are peers. Lines show functions and supply relationships.

## A1-Q08 — Central kitchens and production units

### A1-Q08.1 — Must every organization create a production unit?

**C.** Production units are optional.

### A1-Q08.2 — Who manages a production unit?

**C.** The organization manages it and links it to the brands and branches it may serve.

### A1-Q08.3 — Is a central kitchen a separate object?

**B.** Use one Production Unit model. Functions and service scope distinguish central kitchens from other units.

### A1-Q08.4 — How many units may an organization have?

**C.** Allow multiple units according to operational needs.

### A1-Q08.5 — Can production take place at a branch?

**B.** Support independent central kitchens and production units at branches.

### A1-Q08.6 — Can a unit serve several brands?

**B.** Allow authorized brands within the same organization.

### A1-Q08.7 — How many physical locations can one unit use?

**A.** One location at a time.

### A1-Q08.8 — May several units share a location?

**B.** Yes. Manage each unit independently.

### A1-Q08.9 — Which legal entity is responsible for production?

**C.** Assign one responsible legal entity at a time and retain the history of changes.

### A1-Q08.10 — Can a production unit sell directly?

**B.** Sales go through a linked branch even at the same location.

### A1-Q08.11 — Does a unit need a dedicated warehouse?

**C.** Create a dedicated warehouse or use an authorized existing warehouse.

### A1-Q08.12 — How many warehouses may a unit use?

**C.** Allow multiple warehouses configured by purpose.

### A1-Q08.13 — Can one production order draw from several warehouses?

**B.** Allow multiple authorized warehouses and record the source for each ingredient.

### A1-Q08.14 — Where does output enter stock?

**C.** Configure the receiving warehouse by product and production order. It may also supply inputs.

### A1-Q08.15 — How are inputs from another location handled?

**B.** Transfer the goods and confirm receipt before using them in production.

### A1-Q08.16 — What outputs are supported?

**C.** Support prepared ingredients, intermediate goods, finished goods and packaged products.

### A1-Q08.17 — Can production units supply each other?

**B.** Units may supply branches and other production units through warehouses.

### A1-Q08.18 — Can a branch receive goods from several units?

**C.** Configure multiple sources by product, service scope and priority.

### A1-Q08.19 — What creates production demand?

**C.** Support manual entry, replenishment requests, recurring plans, stock levels and demand forecasts.

### A1-Q08.20 — Can employees work across units?

**B.** Allow multiple assignments with permissions by unit and operation.

### A1-Q08.21 — What happens when a unit suspends operations?

**C.** Stop releasing new orders there, handle active orders individually and allow reassignment to eligible units.

### A1-Q08.22 — When can a unit be deleted?

**C.** Only drafts without business data may be deleted. Otherwise deactivate or archive the unit and preserve its history.

#### Example of material flow at L01

```text
W01 · Dry storage ─┐
                  ├── PU01 · Bakery ── W03 · Finished goods
W02 · Cold store ─┘                     ├── CN01 · Sales
                                        └── PU02 · Further processing
```

A production order may use W01 and W02. A dish sold by CN01 still uses one source warehouse under A1-Q07.13. Inputs from other locations require a confirmed transfer receipt first.

## A1-Q09 — Franchising

### A1-Q09.1 — Which franchise model applies?

**C.** Keep one original brand and grant other organizations scoped rights to use it.

### A1-Q09.2 — Is franchising mandatory?

**B.** Franchising is optional.

### A1-Q09.3 — Can one organization be both franchisor and franchisee?

**B.** Allow both roles by brand and agreement.

### A1-Q09.4 — Can a franchisee work with multiple owners?

**C.** Allow brands from multiple organizations.

### A1-Q09.5 — Can company-operated and franchised branches coexist?

**B.** Track the operating model per branch under the same brand.

### A1-Q09.6 — May a franchisee grant further rights?

**C.** Require express authorization and limit subfranchising by scope, term and depth within the original grant.

### A1-Q09.7 — Is a franchise agreement required?

**B.** Require a valid agreement before enabling franchise rights.

### A1-Q09.8 — How many brands can an agreement cover?

**C.** A framework agreement can have separate terms for each brand.

### A1-Q09.9 — How many branches can an agreement cover?

**C.** Allow one or more branches and additions during the term subject to configured conditions.

### A1-Q09.10 — Which parties and records are tracked?

**C.** Record each organization and its signing legal entity, representatives, attachments, versions and change history.

### A1-Q09.11 — How is franchise scope limited?

**C.** Configure brand, territory, branch count, business format, sales channel and term.

### A1-Q09.12 — How is territorial exclusivity handled?

**C.** Configure overlap warnings, blocking or exception approval according to the terms.

### A1-Q09.13 — Who approves a new branch?

**C.** Allow self-activation within scope or require approval according to the agreement. Always check limits.

### A1-Q09.14 — Who runs daily operations?

**C.** The franchisee runs operations. The franchisor may monitor or intervene only as specifically authorized.

### A1-Q09.15 — Who manages staff?

**C.** The franchisee creates and manages staff. The franchisor may be authorized to check training, certifications and compliance.

### A1-Q09.16 — What can the brand owner control?

**C.** Configure controls independently by operational area.

### A1-Q09.17 — How do standards apply?

**C.** Each standard can be mandatory, adjustable within limits, subject to approval, recommended or locally managed.

### A1-Q09.18 — How are standards updated?

**C.** Track versions, effective dates, scope, deployment confirmations and approved exceptions.

### A1-Q09.19 — May a branch sell local products?

**C.** The agreement can prohibit, permit or require approval of local products.

### A1-Q09.20 — What can the franchisor access?

**C.** Default to no sharing. Grant access by brand, branch, data type, action and time.

### A1-Q09.21 — Can the franchisor see customer details?

**C.** Reporting grants default to aggregates. Identifying data requires separate permission and applicable processing conditions.

### A1-Q09.22 — Where do loyalty programs apply?

**C.** Support local programs, brand-wide programs or both.

### A1-Q09.23 — How are brand sales reported?

**C.** Provide authorized separate and combined views for company-operated branches, franchises and the network without double counting.

### A1-Q09.24 — Must franchisees source from the franchisor?

**C.** Configure sourcing obligations by ingredient, ingredient group, product and agreement.

### A1-Q09.25 — How are orders from another organization supplied?

**C.** Support sales, consignment and other configured arrangements under established relationships. Track each party’s documents and inventory separately.

### A1-Q09.26 — Can franchisees run their own warehouses and kitchens?

**C.** Allow their own central warehouses and kitchens within brand standards and agreement scope.

### A1-Q09.27 — How are franchise fees managed?

**C.** Support multiple fee types, formulas and billing cycles.

### A1-Q09.28 — How are balances reconciled?

**C.** Support reconciliation periods, confirmation by both parties, adjustments, disputes, outstanding balances and payment history.

### A1-Q09.29 — Which agreement states are supported?

**C.** Support Draft, Pending Approval, Approved, Scheduled, Active, Suspended with reactivation, Expired, Terminated, Rejected and Cancelled before activation.

### A1-Q09.30 — How are terms changed or renewed?

**C.** Support amendments, versions, renewals, effective dates and full history.

### A1-Q09.31 — What can be suspended for a violation?

**C.** Limit suspension to authorized branches, functions, brands or agreements.

### A1-Q09.32 — What happens at expiry or termination?

**C.** Revoke brand use, handle pending operations, preserve history and allow a switch to another authorized brand.

### A1-Q09.33 — What data remains accessible after exit?

**C.** Retain history per policy, revoke operational access and restrict lookups to reconciliation, review or outstanding obligations.

#### Operating example

```text
A · Mây Group
├── M01 · Mây Coffee (CN01, CN02)
└── F01 · B may use M01 at CN03 and CN04

B · An Phú
├── CN03, CN04 · M01 under F01
└── CN05 · B01, owned by B
```

B operates all three branches. F01 conveys no rights over CN05. Access to sales reports does not grant warehouse access or make B a co-owner of M01.

## A1-Q10 — Co-ownership and capital contributions

### A1-Q10.1 — Must organizations track capital contributions?

**B.** Contribution management is optional and can be enabled when needed.

### A1-Q10.2 — Can an organization have multiple owners?

**B.** Allow multiple owners per organization.

### A1-Q10.3 — How are ownership and contributions modeled?

**C.** Keep ownership records separate from contribution agreements with independently defined scopes.

### A1-Q10.4 — Who can contribute?

**C.** Support individuals, household businesses, companies and other participants, including those without accounts.

### A1-Q10.5 — Must a contributor have a login?

**B.** No. Link an account later if access is needed.

### A1-Q10.6 — Which investment scopes are supported?

**C.** Support independent scopes for organizations, legal entities, brands, branches, branch groups, warehouses, production units and projects.

### A1-Q10.7 — Can one agreement cover multiple objects?

**C.** Allow multiple objects with distinct scopes and allocation rules.

### A1-Q10.8 — Can multiple agreements cover a branch concurrently?

**C.** Allow concurrent agreements with checks on scope, allocation order and overlapping entitlements.

### A1-Q10.9 — Can multiple organizations invest together?

**C.** Allow a new organization or a cooperation agreement naming the operator.

### A1-Q10.10 — What forms of contribution are supported?

**C.** Classify money, equipment, goods, asset use rights, intellectual property, work and other contributions by nature and agreement.

### A1-Q10.11 — How are contributed assets valued?

**C.** Track proposed and approved values, method, evidence and adjustment history.

### A1-Q10.12 — Can contributions be made in installments?

**C.** Support installments, schedules, due dates, outstanding amounts, reminders and overdue status.

### A1-Q10.13 — What happens before full contribution?

**C.** Configure entitlement rules and activation conditions per agreement.

### A1-Q10.14 — How are contributions confirmed?

**C.** Support single or multi-party confirmation, evidence, reconciliation and approval history.

### A1-Q10.15 — How are ownership percentages determined?

**C.** Use paid-in capital, committed capital or independently recorded ownership percentages.

### A1-Q10.16 — Must profit shares match ownership?

**B.** Configure profit shares independently of ownership.

### A1-Q10.17 — How are percentage totals checked?

**C.** Validate by right, scope and effective period. Allow unallocated or retained portions where applicable.

### A1-Q10.18 — How are profits allocated?

**C.** Support multiple allocation methods and their order of application.

### A1-Q10.19 — How are losses handled?

**C.** Configure loss allocation, limits, conditions and accumulated losses independently under the agreement.

### A1-Q10.20 — How are mid-period changes applied?

**C.** Support daily weighting, actual results by interval, period-end rates or another approved rule.

### A1-Q10.21 — Does contributing grant administration rights?

**C.** No. Grant access and administration rights separately.

### A1-Q10.22 — Is there a dedicated investor view?

**C.** Provide a dedicated investor area that may be integrated into the Owner App or Management Portal.

### A1-Q10.23 — Which data may investors see?

**C.** Configure access by investment scope, data type, detail, action and time.

### A1-Q10.24 — How are votes handled?

**C.** Support multiple voting mechanisms per agreement.

### A1-Q10.25 — Which actions require investor approval?

**C.** Configure approvals by operation, scope, transaction amount and conditions.

### A1-Q10.26 — What records substantiate multi-party entitlements?

**B.** Require an agreement or ownership record as the basis for entitlements.

### A1-Q10.27 — Which agreement states apply?

**C.** Support Draft, Pending Approval, Approved, Scheduled, Active, Suspended with reactivation, Expired, Terminated, Completed, Rejected and Cancelled before activation.

### A1-Q10.28 — Can capital and ownership change?

**C.** Support increases, reductions, percentage changes, new participants, versions, approvals and effective dates. Preserve closed periods.

### A1-Q10.29 — How are withdrawals and exit managed?

**C.** Track withdrawal requests, approval, valuation, outstanding obligations, payment schedules and completion.

### A1-Q10.30 — What happens to a departing participant’s data?

**C.** End entitlements on the effective date, revoke related access, retain history and limit lookups to reconciliation.

#### Example of investment scope

```text
An Phú
├── CN03 · G01
│   ├── An Phú · VND 600m committed and paid
│   ├── Lan · VND 400m committed, 200m paid
│   └── Minh · Branch manager
└── CN04 · Outside G01
```

Lan represents 40% of commitments and 25% of paid-in capital. An effective 35% profit share yields VND 35m from VND 100m approved for distribution. Track payment separately. G01 alone grants no access to CN04 and changes neither brand ownership nor the franchise grant.

## A1-Q11 — Ownership transfers

### A1-Q11.1 — What transfer workflow is available?

**C.** Optionally manage proposals, approvals, confirmations, handover and completion.

### A1-Q11.2 — What may be transferred?

**C.** Support organization and legal entity interests, brands, branches, warehouse and production operations and assets, capital interests, profit rights, voting rights, franchise rights and project participation, subject to eligibility.

### A1-Q11.3 — Are partial transfers supported?

**B.** Allow full transfers and partial transfers of divisible rights.

### A1-Q11.4 — Which transfer forms are supported?

**C.** Support sales, gifts, inheritance, restructuring, internal transfers and other permitted forms.

### A1-Q11.5 — Can several parties participate?

**C.** Allow multiple transferors and recipients with an explicit allocation for each.

### A1-Q11.6 — Must all rights move together?

**C.** Identify transferred and retained rights and associated obligations separately.

### A1-Q11.7 — How is the portion entered?

**C.** Accept capital value, ownership units, percentage points of total rights or a percentage of the current holding. Show before and after values for confirmation.

### A1-Q11.8 — What if committed capital is unpaid?

**C.** Apply agreement conditions, identify the responsible party and obtain required approvals.

### A1-Q11.9 — How is the transfer price recorded?

**C.** Track original capital, valuation, transfer price and actual payments independently.

### A1-Q11.10 — How are priority purchase rights handled?

**C.** Configure eligible members, response deadlines and exercise conditions under the agreement.

### A1-Q11.11 — How are overlapping transfers prevented?

**B.** Reserve rights on submission for approval and recheck before execution. Drafts reserve nothing. Release reservations on cancellation, rejection or expiry.

### A1-Q11.12 — Does a change of ownership require a new organization?

**C.** Keep the organization when only its owners change. Use a new or existing receiving organization when operations move to another business.

### A1-Q11.13 — How does a branch move across organizations?

**B.** Close the original operating record. Create a successor branch in the receiving organization and link both through the handover record.

### A1-Q11.14 — Can the recipient retain the brand?

**C.** Require ownership or valid brand usage rights.

### A1-Q11.15 — What happens when a brand changes owners?

**C.** Inventory dependencies and resolve each branch, agreement, usage right and related dataset before transfer. Maintain one owner at a time.

### A1-Q11.16 — How does a franchise outlet change hands?

**C.** Check transfer clauses, required approvals and valid recipient rights before continued operation under the brand.

### A1-Q11.17 — How is handover documented?

**C.** Support transaction-specific checklists, additional items, assignees, evidence, status and confirmation by both parties.

### A1-Q11.18 — How is stock handed over?

**C.** Capture book balances, physical counts and discrepancies. Confirm transferred quantities, values, lots and expiry dates.

### A1-Q11.19 — What if a warehouse serves multiple branches?

**C.** Transfer only specified items and quantities within scope.

### A1-Q11.20 — How are open orders handled?

**C.** Define fulfillment, financial responsibility and reconciliation by order group.

### A1-Q11.21 — How are outstanding obligations handled?

**C.** Classify each balance and confirm responsibility, transfer conditions, amount and evidence.

### A1-Q11.22 — What happens to employees?

**C.** Preserve employment history, end affected assignments and establish confirmed new employment and access. Keep independent assignments.

### A1-Q11.23 — What historical data can the recipient access?

**C.** Separate data by default. Transfer only permitted summaries or approved detail.

### A1-Q11.24 — How are customer data and loyalty benefits handled?

**C.** Apply program ownership, data permissions, relevant conditions and responsibility for customer benefits.

### A1-Q11.25 — Can personal login credentials be handed over?

**B.** Recipients use their own accounts with new grants. Revoke affected old grants and reconfigure integration access. Never hand over personal passwords.

### A1-Q11.26 — How are historical results reported?

**C.** Preserve original entities and transaction dates. Allow continuous outlet reporting only with adequate access.

### A1-Q11.27 — Who can initiate a transfer?

**C.** Require the right holder or authorized representative and check ownership, scope and transaction conditions.

### A1-Q11.28 — Who approves a transfer?

**C.** Configure approvals by transaction type, transferors, recipients, co-owners, franchisors and other authorized parties.

### A1-Q11.29 — When can a transfer take effect?

**C.** Support immediate, scheduled and conditional execution. Recheck prerequisites before execution.

### A1-Q11.30 — How are payments managed?

**C.** Support deposits, installments, outstanding balances, payment conditions, evidence and confirmation of completion.

### A1-Q11.31 — Which states apply?

**C.** Support Draft, Pending Confirmation, Pending Approval, Approved, Pending Conditions, Scheduled, Processing, Effective, Completed, Rejected, Cancelled, Expired, Suspended and Failed. Skip inapplicable steps.

### A1-Q11.32 — What if execution fails midway?

**C.** Keep core ownership changes consistent. Record failures, recover or compensate related steps and allow controlled resumption.

### A1-Q11.33 — When may a transfer be cancelled?

**C.** Allow conditional cancellation before effectiveness. Afterward require an approved correction or reverse transaction with history.

### A1-Q11.34 — Which transactions can be deleted?

**C.** Only delete drafts without approvals, documents, payments or business data. Preserve all other history.

#### Example · G01 profit rights only

```text
30/06 · An Phú 65% · Lan 35% · Hà 0%
01/07 · An Phú 65% · Lan 25% · Hà 10%
```

Lan transfers 10 percentage points. Transferring 10% of her holding would move only 3.5 points. Her June allocation and unpaid contribution remain with her in this example.

## A1-Q12 — Resource sharing across organizations

### A1-Q12.1 — When may organizations share resources?

**C.** Require a valid cooperation relationship and explicit grants.

### A1-Q12.2 — Must the relationship be recorded?

**B.** Create a relationship record before sharing resources.

### A1-Q12.3 — Which relationships are supported?

**C.** Support independent franchise, supplier, customer, distribution, manufacturing, warehousing, logistics, investment, management, business partnership and other configured relationships.

### A1-Q12.4 — Can two organizations have multiple relationships?

**B.** Manage concurrent relationships independently.

### A1-Q12.5 — Who can establish a relationship?

**C.** Organization Admins or delegates acting within scope can establish relationships with approval workflows on both sides.

### A1-Q12.6 — Must both sides confirm?

**B.** Require both confirmations before activation. Reuse applicable confirmations from an approved agreement.

### A1-Q12.7 — Which resources can be shared?

**C.** Apply separate policies to brand usage, menus, products, recipes, ingredients, pricing, warehouse and production services, location information, equipment, suppliers, customer data, loyalty, promotions, procedures, training, reports, documents and orders. Share nothing by default.

### A1-Q12.8 — How can resources be shared?

**C.** Support viewing, referencing, copying, synchronizing, requesting services, authorized execution and exporting as appropriate to each resource.

### A1-Q12.9 — How are grants scoped?

**C.** Scope by organization, brand, branch, branch group, resource, field, action and time.

### A1-Q12.10 — Can recipients share onward?

**C.** Deny onward sharing by default. Require explicit permission within the original grant.

### A1-Q12.11 — How are updates delivered?

**C.** Configure automatic or scheduled synchronization, confirmation or retention of the current version per resource. Track versions and application times.

### A1-Q12.12 — Can organizations use the same warehouse premises?

**C.** Allow shared services and premises with separate goods ownership, stock balances and documents per organization.

### A1-Q12.13 — What stock information can buyers see?

**C.** Sellers configure disclosure per partner, from hidden stock to availability, order limits, quantities available to promise or authorized detail.

### A1-Q12.14 — How are goods transactions recorded?

**C.** Link each party’s separate documents through a cross-organization transaction.

### A1-Q12.15 — Can prices vary by partner?

**C.** Support multiple price lists by partner, product, volume, region, time and cooperation terms.

### A1-Q12.16 — Can a partner use another organization’s kitchen?

**C.** Allow production orders, contract manufacturing or purchases of finished goods through established supply relationships. The provider manages its kitchen.

### A1-Q12.17 — Who supplies materials for contract manufacturing?

**C.** Allow either party or both to supply materials. Track ownership, usage, waste, output and remaining materials separately.

### A1-Q12.18 — How does traceability work across organizations?

**C.** Link lots and documents and share necessary information for tracing, quality checks and recalls.

### A1-Q12.19 — Can employees work for multiple organizations?

**C.** Link one account to multiple organizations with independent employment records, roles and permissions.

### A1-Q12.20 — Can one organization manage another’s operations?

**C.** Delegate management by contract, operation, branch and time.

### A1-Q12.21 — How are shared or rented assets managed?

**C.** Track equipment owner, user, period, condition, maintenance responsibility and handover.

### A1-Q12.22 — Does common ownership allow automatic consolidation?

**C.** Require authorization at each organization and permission to use its data for the report.

### A1-Q12.23 — How are consolidated reports scoped?

**C.** Configure metrics, sources, scope, period and detail. Distinguish end-customer sales from transactions within the reporting group to avoid double counting.

### A1-Q12.24 — How are customer data shared?

**C.** Default to no sharing. Require an authorized purpose, scope, fields, time and applicable processing conditions.

### A1-Q12.25 — Does viewing imply export rights?

**B.** Manage viewing, downloading, copying, printing, synchronization and export independently.

### A1-Q12.26 — How are sensitive data restricted?

**C.** Support field restrictions, partial masking, anonymization and aggregate-only access.

### A1-Q12.27 — How is effective access determined?

**C.** Require personal permission, the partner grant, resource scope and applicable conditions together.

### A1-Q12.28 — How do multiple roles interact?

**B.** Use the active organization and role. Never pool permissions across organizations.

### A1-Q12.29 — How long can a grant last?

**C.** Support fixed, indefinite, scheduled or agreement-bound grants. Dependent rights cannot exceed the parent term.

### A1-Q12.30 — How are overlapping grants evaluated?

**C.** Evaluate each source independently and check mandatory limits and valid authorization for each action.

### A1-Q12.31 — Which relationship states apply?

**C.** Support Draft, Pending Acceptance, Pending Approval, Scheduled, Active, Suspended with reactivation, Expired, Terminated, Rejected and Cancelled before activation. Track individual grants separately.

### A1-Q12.32 — Can access be revoked partially?

**B.** Revoke by resource, group, action, branch or grantee.

### A1-Q12.33 — What happens to in-flight work at expiry?

**C.** Stop new operations. Retain limited rights to settle pending transactions, reconciliation, returns and related obligations.

### A1-Q12.34 — What happens to copies after revocation?

**C.** Apply resource policy to stop updates or use, request deletion, restrict retention or permit continued use of an allowed version. Distinguish platform copies from external exports.

### A1-Q12.35 — Can access be suspended immediately?

**B.** Authorized parties can suspend a defined scope immediately, record the reason and review afterward.

### A1-Q12.36 — What sharing events are audited?

**C.** Log grants, changes, usage, denials, exports, onward sharing, suspension and revocation with actor, active and owning organizations, resource, grant source, action, time, result and relevant reasons.

#### Example · Two independent grants

```text
Mây Group + An Phú
├── F01 · Mây Group may view daily sales for CN03
└── S01 · An Phú may order coffee
    ├── CN03 · Coffee and sauce
    └── CN04 · Coffee only
```

Neither grant covers CN05. Receiving a shipment does not reveal the supplier’s full stock balance.
