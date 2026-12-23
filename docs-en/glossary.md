# F&B PRO glossary

> [Release scope](release-scope.md) · POS and offline processing are excluded. Business actions require connectivity. Priorities through J3-R04, A8-R09, A1-R12 and A3-R08 are confirmed. Enhance is optional. Removed items are historical only.

These are product terms. See [A.1](modules/A-organization-management/01-business-structure.md) for decisions and the [BRD](BRD.md) for requirements. Examples illustrate the terms. Open relationships remain subject to discussion.

## Business structure
- **Platform** is the entire service shared by all tenants.
- **Tenant** identifies the data isolation boundary. Each tenant corresponds to exactly one organization and vice versa (A1-Q02.1).
- **Organization** is the business managed within that boundary. It may manage multiple legal entities.
- **Legal Entity** identifies the party named on a transaction. This product label includes individual operators and household businesses and does not assert legal personality.
- **Brand** is the identity guests recognize. Brands are peers. Each branch belongs to one brand at a time. Exactly one organization owns each brand. Other organizations may use it only within the scope and term of a franchise grant. (A1-Q04, A1-Q09)
- **Branch** is an operating unit. **Location** is an independent physical site managed by the organization. Multiple branches can share it. A branch’s sites are peers (A1-Q06).
- **Address** describes a location. Different locations can share an address. Internal handoff points are not managed separately.
- **Branch–location link** defines the functions a branch uses at a site, such as preparation or pickup. Resource access is separate.

Example. ABC manages the Mây Coffee brand. The District 1 branch uses business A for transactions and the District 3 branch uses business B. A shared brand alone cannot identify the transaction party.

## Brand operations

- **Brand Admin** manages assigned brands. **Organization Admin** creates brands after initial setup.
- **Brand identity** covers the name, logo, colors and typography. **White-label** applies a brand’s identity to each interface independently.
- **Brand configuration** defines operating settings. A **brand template** supplies reusable starting settings. Copying uses an existing brand as the source. Sharing controls ongoing data access.
- **Draft** is a brand in setup, possibly without branches. **Archive** retains a brand and its history. Permanent deletion is limited to drafts without business data.

## Branch operations

- **Physical Branch** operates at a physical site. **Virtual Branch** handles online sales without requiring a customer storefront. A cloud kitchen can have physical premises without seating.
- **Sales Channel** is where orders enter, such as a website. **Service Mode** is how customers receive the order, such as delivery.
- **Selling Branch** records the sale. **Fulfillment Branch** prepares and hands off the order. **Fulfillment Location** is the actual site. **Order Routing** assigns the order to a branch.
- **Branch Group** is an optional grouping. **Branch Manager** manages assigned branches, potentially across brands of one organization.
- **Operating Hours** define availability. **Service Area** defines geographic coverage. **Business Date** groups activity by a branch cutoff while preserving transaction timestamps.
- **Lifecycle Status** tracks administrative state, **Operational Status** tracks current service and **Channel Status** tracks each channel’s availability.

## Warehouses and replenishment

- A **warehouse capability** defines what a warehouse can do. A **supply relationship** identifies which warehouse supplies another. The same warehouse can serve a branch and act as a central warehouse. These roles imply no hierarchy.

- **Supply priority** ranks eligible warehouses for a branch and ingredient. **Outstanding quantity** is the amount still to be supplied. A **receipt discrepancy** is a difference between dispatched and received quantities.
- **Automatic replenishment** can suggest quantities, prepare drafts or submit requests. A **replenishment limit** sets the threshold above which approval is required.

- **Warehouse** tracks quantities and movements at a physical location. A **storage area** is an optional subdivision. A **Warehouse Manager** manages assigned warehouses.
- A **central warehouse** supplies other warehouses. A **branch warehouse** serves a branch. A **shared warehouse** has one balance accessible by multiple authorized units.
- A **replenishment request** asks for supplies. A **stock transfer** moves stock between warehouses. A **purchase order** requests goods from a supplier. **Consumption** records ingredients used for preparation.
- **On-hand** describes goods physically present. **Available** is usable stock. **Reserved** is held for a need. **In-transit** is dispatched but not yet received. **Quarantine**, **damaged** and **expired** distinguish pending inspection, damage and expiry.

## People and access
- **User** is a person’s account. **Membership** here means the link between a user and an organization. Customer loyalty membership belongs to M31.
- Business users cannot self-register. Platform Admin provisions the first Organization Admin. The organization manages subsequent administrators. Organization Admins and their explicitly authorized delegates can create staff accounts within scope. (A2-Q03.1–2) Only Organization Admin manages legal entity records (BR-10).
- **Owner** denotes ownership. **Organization Admin** is an independently assigned administrative role (BR-464).

## Configuration and decisions
- **Default**, **inheritance** and **override** describe a fallback value, its use at a lower level and an authorized local replacement. For the primary entity, branch overrides brand, which overrides organization.
- **Approval** authorizes a change. **Effective time** determines when the approved change starts applying. Earlier records retain their original entity.
- **BRD** means Business Requirements Document. **BR-08** identifies a requirement, **A1-Q03.1** its source question and **M01** a product module.

## Central kitchens and production units

- A **production unit** is the team responsible for making goods. A **central kitchen** is a production unit serving other sites. The **location** identifies where production happens, the **warehouse** tracks stock and the **branch** handles sales.
- **Production demand** describes a need. A **production order** specifies planned output. A **batch** records one run and its actual yield. An order for 100 L split into four runs of 25, 25, 25 and 23 L yields 98 L.
- **Intermediate goods** such as sauce are inputs for further preparation. **Finished goods** such as packaged cookies are ready for sale.

## Franchising

- A **brand owner** controls the original brand. A **franchisor** grants rights to a **franchisee**. An authorized franchisee may become a **subfranchisor** within its grant without acquiring ownership.
- A **franchise agreement** records the parties, signing entities, terms and scope. The **operator** runs the branch. Its responsible legal entity can differ from the signatory.
- **Network sales** count each branch transaction once. **Royalties** are franchise fees calculated under agreed terms, distinct from platform charges.

## Co-ownership and capital contributions

- An **owner** has a recorded ownership interest. A **contributor** commits resources to a defined scope. A contributor may have no login and need not own the organization.
- **Committed capital** is pledged. **Paid-in capital** is the amount contributed. **Outstanding capital** is the remaining commitment.
- **Profit rights** determine how much a participant may receive. **Allocated** amounts have been assigned, while **paid** amounts have been settled. **Voting rights** govern participation in decisions. **Access rights** govern account actions and require separate grants.

## Ownership transfers

- A **transferor** gives up specified rights to a **recipient**. A **reservation** sets rights aside during review without transferring them.
- **Effective** means rights have changed hands. **Completed** means handover and related obligations are settled.
- A **successor branch** is a new record in the receiving organization linked to the old branch for traceability. The link grants no historical access by itself.

## Resource sharing across organizations

- A **relationship** records how two organizations cooperate. A **grant** authorizes specific actions on resources. Acceptance alone grants no blanket access.
- A **shared warehouse** within one organization can have a common balance. **Shared premises** across organizations keep ownership, balances and documents separate.
- **Available to promise** is what the supplier can commit to a partner. It can differ from internal stock. **Onward sharing** grants a third party limited rights under an authorized original grant.

## A2-Q01 — Account and identity model

- A **user** is a person. A **business account** has a stable ID. **Login identifiers** such as verified email may change. A contact phone alone grants no sign-in or recovery rights.
- **Organization membership** links an account to one organization. An **employee record** holds local work history. A **role** grants scoped actions. Investors can have membership without employment, while staff can have records without logins.
- A **customer profile** holds brand or program data. **Loyalty membership** tracks customer benefits independently of work access.
- **Device registration** tracks equipment. Devices use individual employee logins. **Service accounts** identify integrations.

## A2-Q02 — User profiles

- A **Personal Profile** belongs to the account holder. Each **Membership Profile** describes the person in one organization, including non-employees. An **Employee Profile** describes employment. A **Customer Profile** is scoped to a brand or program.
- A **username** is unique platform-wide. An **employee code** is local. Display names may repeat. A required personal phone can coexist with additional numbers. Contact, login and recovery purposes remain distinct.

## PA-Q01 · Apps

An **app** is a user-facing entry point. A **module** groups business capabilities. The **app launcher** lists permitted apps for the selected organization. Access to an app alone does not authorize every action within it. A **work area** is a part of the business application, such as sales or stock (PA-Q02).

## A2-Q03 — Account provisioning and activation

**Provisioning** prepares access for a named person. An **invitation** requests confirmation. **Activation** enables the account. **Effective access** still depends on membership, roles, scope and timing.

## A2-Q04 — Organization membership

- An **invitation** comes from the organization. A **join request** comes from an existing user and requires approval. Neither alone grants access.
- A **relationship** explains why someone participates. A **participation period** records when. A **position** names the job. An **assignment** defines duties, unit and schedule.
- A **role** groups permissions. A **permission** authorizes an action. **Data scope** limits the records involved. A **grant source** explains why that permission applies.

## A2-Q02.35 — Stored user information

- **Encryption** protects stored values and allows authorized decryption. **Masking** hides part of a displayed value. A masked screen says nothing about storage protection.
- **Password hashing** creates a one-way verifier. A **salt** is a random value specific to each verifier. **CCCD** refers to Vietnamese citizen identification.

## A2-Q05 — Login and authentication

- **Authentication** verifies the actor. **Authorization** determines permitted actions. **Single sign-on (SSO)** reuses authentication across permitted apps while each checks authorization.
- **Operator switch** changes who acts. **Transaction approval** authorizes a specific request without transferring the approver’s role.
- **Restricted mode** exposes only designated functions after staff authentication.

## A2-Q06 — Passwords, PINs and MFA

- **Password** belongs to the platform account. A **personal PIN** is scoped to one organization. An employee code identifies the user.
- **MFA** combines independent factor types. A password and PIN both prove knowledge. **Step-up** raises assurance when current authentication falls short.
- **TOTP** is a time-based one-time password. A **passkey** uses a cryptographic credential. User verification matters when assessing MFA. A **recovery code** restores access once.

## Release priorities

**V1** is necessary for production. **Enhance** is optional and subject to review. **Removed** is excluded from the product. A mixed item names the V1 subset first.

## A2-Q07 — Online sessions

A **session** represents an authenticated sign-in. **Organization access** depends on effective permissions. **Idle timeout** measures inactivity. **Absolute timeout** limits total duration. **Revocation** ends access before normal expiry.

**Organization context** identifies the business selected across tabs sharing a session. **Global sign-out** ends all sessions of that account. **Scoped revocation** removes the affected rights across sessions without terminating unrelated access. **Unknown outcome** means the response was lost and the server must be checked before retrying.

## A3-Q01 — Role and permission model

**RBAC** groups permissions into roles. A **system role** is defined by the platform. A **role assignment** binds a membership, role and scope. A **job title** describes work without granting privileges. A **custom role** is organization-defined and deferred.

## A3-Q02 — Default role catalog

**Role catalog** lists predefined roles. **Assignment** makes a role effective for a member in a scope. **Delegation** authorizes a specific additional responsibility such as staff invitations. See BR-487. **Employee self-service** provides eligible employees with their own permitted information without granting HR access.

## A3-Q03 — Permissions and data scope

A **resource** is the object of an **action**. **Scope** limits records. **Field access** limits values within each record. **Self** covers eligible personal records only. **Delegation** adds predefined authority to one assignment within its scope.

## A3-Q04 · A3-Q05

**Revocation** ends one grant. **Suspension** temporarily blocks all grants matching its target. **Effective access** is what remains after checking all sources and restrictions. **Self-assignment** grants a role to oneself. **Self-delegation** adds delegated authority to oneself and is prohibited. **Independent approval** requires another eligible actor. A **default permission matrix** describes each role before combining assignments. **Branch availability** controls local service independently of the shared product definition.

## A3-Q06 — Sensitive data access

**Data classes** L1–L4 rank information as public, internal, confidential or restricted. **Masking** shows part of a value. **Hiding** returns no value. **Encryption** protects stored data and does not decide who may view it. **Step-up authentication** requires stronger or fresher verification before one operation. A **step-up window** is the limited time such verification can be reused in the same context. Verification proves identity. It neither grants a permission nor replaces **independent approval**. A **sensitive permission** is one listed in BR-508. A role is sensitive when an assignment carries such a permission.

## A3-R01–R05 — Review decisions

An **approval option** is a predefined right to approve or view costs, attached to one role assignment. **Delegation** under BR-487 instead covers inviting staff, creating branches and managing locations, and can never be granted to oneself. **Self-confirmation** lets the only eligible approver complete their own transaction and is always marked as not independently reviewed. It differs from **independent approval**, which needs another person.

## A4-Q01 — Data ownership

**Data ownership** states which organization the data belongs to. The **managing unit** is the one organization, brand, branch or warehouse responsible for a record. A **participating unit** takes part in a shared document without managing it. **Access** states who may see or change data. The **shared catalog** holds ingredients, units and suppliers for the whole organization. The **verified owner contact** is used only for contact, recovery and confirming a full export or the closing of the organization. It grants no access (BR-464, BR-526, BR-538, BR-599).

## A4-Q02 — Sharing inside an organization

The **branch directory** lists basic branch details and contains no staff or business results. The **availability indicator** shows only available or unavailable and promises no quantity. It differs from **branch availability**, which controls whether an item is on sale. The **other-assignment indicator** states that an employee has another assignment in the same organization without naming it. An **order contact** is customer information recorded for one order and is not a **customer profile**. The **base unit** is the unit in which an ingredient's stock is kept.

## A4-Q03 — Platform access

**Support access** is read-only access that an organization grants to one named support person for a limited time. **Emergency access** opens without consent, needs two platform approvers and is always reported to the organization. A **reconciliation export** covers permitted financial records in one scope (BR-506). A **full export** covers the whole organization and needs confirmation under BR-538.

## A5-Q01 — Inheritance

A **shared value** is set at a higher level and followed by lower levels. An **own value** replaces it at one level and stays when the shared value changes. **Following** means later changes to the shared value apply automatically. **Copying** takes the value once and does not follow later changes. V1 follows and does not copy. **Not sold here** means Product Manager has not chosen the item for that branch. **Paused** means Branch Manager has temporarily stopped selling it. The **primary unit** is the unit whose HR edits an employee's shared details (BR-542). It differs from the **managing unit** of a record, which is the organization for employee records.

## A5-Q02 — Changing settings

A **setting** is a value that controls how the organization, a brand or a branch works. A **proposal** is a change waiting for approval and has no effect yet. The **recorded price** is the price stored on an order item when it was added. **Restoring** reuses an earlier value through a new change. A **locked setting** can no longer change.

## A5-Q03 · A5-R01 — Setup and V1 sales

The **setup checklist** lists required and optional data for opening. **Activation** is the deliberate action that lets a draft branch run. **Service Staff** take orders and **Cashier** collects payment. Cashier may also take orders (BR-565). **Manual payment confirmation** means a staff member states that money was received. The system does not verify it with a bank. A **sales order** is a guest's order and differs from a **supply request** or a **purchase order**.

## A6-Q01 — Service flow

An **open order** is not yet paid or cancelled. **Sending** passes items to the **preparation list**, which shows what the branch still has to make. **Removing** an item happens before sending. **Cancelling** happens after sending and needs approval. A **refund** returns money already received and is a sensitive permission. The **table list** names a branch's tables and shows whether each is free or in use.

## A6-Q02 — Sales shifts

A **sales shift** covers one cashier's payments with one cash drawer. It differs from a **work schedule**, which plans when staff work. **Opening cash** is what the drawer holds at the start. **Expected cash** is calculated from recorded movements. **Counted cash** is what the cashier finds. The **difference** is counted cash minus expected cash. A **cash movement** states that money entered or left the drawer and is not yet an **expense document**.

## A6-Q03 — Branch status

**Paused** at branch level means the whole branch has temporarily stopped taking orders. It differs from pausing one item (BR-502). **Closed** means outside opening hours or closed early. **Archived** means the branch has stopped doing business and keeps its history. A **late entry** is an order written on paper during an outage and entered afterwards. It is not **offline processing**, which stores orders on a device and is removed from the product. The **daily summary** lists results and unfinished work and does not lock data.

## A7-Q01 — Closing units

A **long pause** keeps a branch, its staff and its stock while it is closed for weeks or months. **Archiving** ends business at a branch or brand and keeps its history read-only. **Deleting** removes a draft that was never used. **Reopening** returns an archived branch to draft with its history. Archiving a branch ends local rights and does not end **employment**.

## A7-Q02 — Suspending and closing

**Organization suspension** limits an organization for one of the reasons in BR-596 and can be lifted. **Read-only** allows viewing and export but no new orders or records. The **waiting period** is the 30 days between a confirmed closing request and final closing. A **closed organization** has no users with access. Suspending an organization differs from **suspending a person's access** (BR-495) and from **pausing a branch** (BR-579).

## A7-Q03 — Retention and deletion

A **retention period** states how long a record type is kept. **Deleting** removes data. **Anonymizing** keeps a record and removes what identifies a person. A **hold** stops deletion of specific records because of a dispute or a lawful request. The **locked period** is the 90 days after closing in which nobody in the organization has access. **Archiving** a branch keeps its history and is not deletion.

## A8-Q01 — Audit logs

An **audit log** records who did what, when, where and with what result. A **change history** shows how one record changed and lives as long as that record. An **alert** tells people about an event at once. A **correction entry** explains an earlier entry without changing it. A log differs from a **report**, which summarizes business results.

## A8-Q02 — Platform staff and disputes

A **Platform Admin** runs the platform and differs from an **Organization Admin**, who runs one organization. **Support** helps users with access an organization grants. A **Reviewer** approves another platform person's request. **Organization recovery** gives an organization a new administrator (BR-622). **Account recovery** lets one person sign in again (BR-626). A **dispute freeze** blocks high-impact actions and differs from **organization suspension**, which limits daily business (BR-597). A **data correction** repairs damage caused by the software.

## A8-Q03 — Incidents and recovery

An **incident** is an unplanned fault or security event. **Maintenance** is planned. The **data loss target** (RPO) is the longest period of recent data that may be lost. The **recovery time target** (RTO) is the longest time before selling works again. A **backup** is a separate copy used to restore data. A **standby system** runs alongside the main one and is Enhance. **Data recovery** differs from **organization recovery** and **account recovery**, which concern access.

## A8-R03 · B1-Q01 — Build stages and items

A **build stage** orders work inside V1 (BR-636). **Enhance** is optional work after V1. An **item** is something a guest can order. A **prepared item** is made when ordered. A **ready-made item** is sold as received, such as bottled water. An **ingredient** is used to make items and belongs to the shared catalog (BR-523). A **category** groups items for staff and guests.

## B1-Q01 · B2-Q01 — Item details and options

**Discontinued** means the brand no longer sells an item anywhere. It differs from **not sold here** and **paused**, which concern one branch. **Not declared** means nobody has recorded allergens and does not mean there are none. A **size** is a version of an item with its own price. An **option** changes how an item is made, such as less ice. An **option group** collects related options. A **topping** is an option that usually costs extra. A **surcharge** is the amount an option adds.

## B3-Q01 — Combos

A **combo** sells several items together at one price. A **slot** is one place in a combo, such as the drink, with the items a guest may choose. A **component** is the item chosen for a slot. **Revenue allocation** divides the combo price between its components for reports and refunds. A combo differs from an **option group**, which changes one item.

## B4-Q01 — Showing the menu

A **menu** is everything a brand sells, arranged by category. The **ordering screen** is what staff use to take orders. A **guest menu page** lets guests read the menu and does not take orders. It differs from **self-ordering**, which is Enhance (BR-564). **Selling hours** limit when one item can be ordered and differ from a branch's **opening hours**. They are Enhance (BR-659).

## B5-Q01 — Prices

The **displayed price** is what guests see on the menu. The **recorded price** is stored on an order (BR-552). A **market price** changes often with supply, such as seafood. A **bulk change** proposes new prices for many items together. A **discount** lowers the amount on one order and does not change the price. It belongs to M13 and M32.

## C1-Q01 — Orders

An **order draft** exists only on the screen of the person writing it. An **open order** has been sent and is not finished. **Closed** means paid and complete. **Cancelled** means ended without a sale. The **order number** is short and used to call guests. The **order code** is permanent and unique. A **free item** is given away with a reason and approval and keeps its normal price on record. A **walkout** is a guest who leaves without paying.

## C2-Q01 — Tables and floor service

An **area** groups tables, such as the first floor or garden. **Waiting time** counts from the moment an item is sent. **Served** means an item has reached the guest and differs from **done**, which means it is made. A **provisional bill** shows the current total before payment. It is neither a **receipt**, which proves payment, nor a tax **invoice**.

## C3-Q01 — Reservations and specialized sales

A **reservation** holds a table for a future time. A **waitlist** queues guests who are already there. An **advance order** asks for items to be ready later. A **pickup display** shows order numbers to waiting guests. A **bar tab** is an open order paid at the end. **Stored bottles** belong to a guest and stay at the café. All of these are Enhance except an open order paid at the end (BR-685–BR-689).

## D1-Q01 — Preparation and printing

A **preparation area** is where items are made, such as the bar or kitchen. A **station** in a kitchen display is Enhance and adds routing and several steps. A **preparation ticket** is a printed note for the kitchen. A **receipt** proves that an order was paid and is not a tax **invoice** (M21). A **reprint** is a further copy of the same receipt.

## E1-Q01 — Payments

A **payment method** is how the guest pays, such as cash or bank transfer. A **mixed payment** uses several methods for one order. **Change** is cash returned from the amount handed over and differs from a **refund**, which returns money for a sale. A **transfer QR code** fills in the account, amount and order code and does not prove that money arrived. A **payment gateway** confirms payment automatically and is Enhance (BR-564). A **receiving account** is the bank account that guests transfer to. An **uncollected** amount was confirmed but never arrived.

## E2-Q01 — Taxes and invoices

An **e-invoice** is the legal tax invoice in electronic form. A **cash-register e-invoice** is created at the point of sale and sent to the tax authority. An **e-invoice provider** is a company that issues and transmits them. A **receipt** (BR-697) only proves payment. An **adjustment invoice** corrects an earlier one. A **tax setting** states the method and rates used by one legal entity from a certain date.

## E3-Q01 — Income and expenses

A **fund** is a place where money is kept, such as the branch safe or a bank account. A **cash drawer** belongs to one shift (BR-572) and differs from the **branch safe**. An **expense document** records money spent. **Other income** is money received outside sales, such as selling scrap. A **fund transfer** moves money between funds and is neither income nor expense. A **reversal** cancels a document through an opposite entry.

## E4-Q01 — Payables and reconciliation

A **supplier debt** is money the café still owes for goods or services. A **supplier payment** settles all or part of one or more debts. **Bank comparison** checks recorded transfers against the bank statement. A **settlement** is the amount a bank or wallet pays out after deducting its **fee**. **Closing a month** stops changes to that month's documents. It differs from the **daily summary** (BR-585), which locks nothing.

## F1-Q01 — Materials

**Goods** are everything kept in stock: ingredients, packaging and consumables, and ready-made goods. A **semi-finished good** is prepared in advance, such as cooked pearls. The **base unit** is used for stock (BR-533). A **purchase unit** is how the supplier sells, such as a case. A **conversion** states how many base units one purchase unit holds. **Average cost** spreads the purchase price over all units in a warehouse. **Minimum stock** is the level below which a warehouse should reorder. A **provisional entry** is a good that Product Manager has not confirmed yet. **Guest money to return** is an excess transfer and is not sales.

## F2-Q01 — Recipes and stock deduction

A **recipe** lists the goods and quantities used for one unit of an item. A **recipe line** is one of those goods. **Stock deduction** lowers a balance because an item was made or sold. A **theoretical balance** results from recorded movements, and an **actual balance** comes from counting. **Negative stock** means the records show less than zero. **Estimated cost** is the cost of a recipe at current average costs, without wages or rent. A **loss** is stock used or spoiled without a sale.

## F3-Q01 — Purchases and replenishment

A **goods receipt** records what arrived from a supplier. A **purchase order** is a request sent to a supplier before delivery. A **supply request** asks another warehouse of the same organization for goods. A **transfer** moves goods between two warehouses and is not a purchase. **In transit** means sent and not yet received. A **supplier return** sends goods back to the supplier. A **provisional cost** is the last known cost, used until the price on the bill is entered.

## F4-Q01 — Counts and losses

A **stock count** compares the goods on the shelf with the records. A **full count** covers every good in a warehouse, and a **partial count** covers selected goods. A **stock difference** is the counted quantity minus the recorded quantity. A **stock adjustment** changes the record to the counted quantity. A **recorded loss** has a known reason, and an **unexplained difference** has none. A good **used by count** has no recipe, and its normal use is found by counting.

## G1-Q01 — Customers and promotions

A **customer profile** links several orders to one person and is different from a contact kept on one order (BR-532). **Points** are a benefit that a guest collects and exchanges. A **promotion** is a price reduction approved in advance, while a **discount** under BR-675 is approved for one order. A **voucher** is a code that gives a promotion. **Prepaid money** was paid by a guest for later use and is not sales yet. **Marketing consent** is a separate permission to receive offers. The **opening balance** (BR-760) is the first counted stock of a warehouse.

## H1-Q01 — Digital channels

A **sales channel** is where an order comes from, such as staff at the café or a delivery platform. A **delivery platform** is another company's app that takes orders and money from guests, such as GrabFood. **QR ordering** lets a guest send an order from a phone, while the guest menu page (BR-662) can only be read. A **platform fee** is what the delivery platform keeps. The **platform price difference** is the total on the platform minus the café's own prices.

## I1-Q01 — Workforce and chain operations

A **work schedule** plans hours. **Attendance** records hours worked. A **sales shift** tracks one cashier’s money (BR-572). **Payroll** calculates individual pay. The **pending work list** shows only actions the user can handle across authorized branches (BR-779).

## J1-Q01 — Operational reporting

**Sales after discounts** is the total guests paid for orders, before refunds. **Sales after refunds** subtracts the refunds recorded that day (BR-784). An **uncollected amount** was confirmed as paid but never arrived (BR-705). It stays in sales and is shown separately. **Settlement proceeds** are what a platform or bank transfers after its fee, and are not sales. **Approved expenses** shown next to sales do not give a **profit** (BR-788).

## J2-Q01 — Notifications, integrations and devices

A **notification** tells a person about something to handle at the branch (BR-790), and differs from a security **alert** (BR-619). The **pending work list** (BR-779) collects open work across branches, while notifications announce single events. An **integration** exchanges data with another company's system. A **public API** lets other software read or write data, and a **webhook** sends data to other software when an event happens. V1 has neither (BR-792).

## J3-Q01 — Service plans and fees

A **service plan** states which functions an organization may use. V1 has one plan (BR-795). The **service fee** is what an organization pays the platform operator for each counted branch (BR-794). It differs from a **platform fee**, which a delivery platform keeps (BR-770). A **trial** is the first 30 days without a fee (BR-796). A **service agreement** is the contract that starts the fee. A **counted branch** is active on the first day of the month, even when it is paused (BR-798).

## T1-Q01 — Technical terms

A **modular monolith** is one program divided into parts with clear boundaries. **Microservices** are many small programs that talk over the network. A **module** in the source code follows a business area and is not the same as a catalog module such as M20. **Row-level security** lets the database itself refuse rows of another organization. A **load test** measures the system with simulated users.

## SRS — Requirement documents

The **BRD** holds the business rules. The **SRS** describes how each function behaves for a user. The **requirement map** links every V1 rule to the part that builds and tests it. A **split** rule contains both V1 and Enhance work.

## TDD — Test terms

**TDD** (test-driven development) writes a failing test first, then the least code that passes it, and then cleans the code. A **test case** describes one situation and its expected result. A **test** is the program that checks it. An **acceptance scenario** in the BRD shows the intent of a rule, and one or more test cases make it exact.
