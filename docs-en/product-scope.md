# F&B PRO product scope

> [Release scope](release-scope.md) · POS and offline processing are excluded. Business actions require connectivity. Priorities through J3-R04, A8-R09, A1-R12 and A3-R08 are confirmed. Enhance is optional. Removed items are historical only.

This catalog includes optional ideas. Use the release notes under each BRD entry for V1.

## 7 candidate interfaces

These interfaces reflect user journeys. V1 combines them into two web applications and the guest menu page ([PA-Q02](product-architecture.md)).

- APP-01 Platform Admin serves platform operators.
- APP-02 Management Portal serves owners, managers and accountants.
- APP-03 · Removed (POS).
- APP-04 Staff App serves floor staff.
- APP-05 Kitchen Display System serves kitchens and drink stations.
- APP-06 Customer Web/App serves guests.
- APP-07 Owner App lets owners monitor operations remotely.
- APP-08 Queue Display shows orders and queue numbers.

## 14 compatible operating models

- Dine-in, takeaway, delivery, self-service, counter service and table service.
- Buffet by guest and duration, multi-counter food courts, delivery-only cloud kitchens, coffee and tea with sizes, toppings and custom recipes.
- Bars with open tabs, bakeries tracking production and expiry, franchises and central kitchens supplying branches.

A café can combine counter service, table service, online orders and sales of freshly baked goods.

## A. Organization and administration

### M01. Organizations

> **V1** · Organization, tenant isolation · **Enhance** · multiple legal entities, capital, transfers and partner sharing

- [A1-Q12](modules/A-organization-management/01-business-structure.md) Manage confirmed relationships, scoped grants, partner services, separate stock and documents, reporting, revocation and audit. See BR-208 through BR-243. · **Enhance**

- [A1-Q11](modules/A-organization-management/01-business-structure.md) Manage ownership transfers, approvals, settlements, successor records, data boundaries and operational handover. See BR-174 through BR-207. · **Enhance**

- [A1-Q10](modules/A-organization-management/01-business-structure.md) Optional contribution tracking separates ownership, contributions, profit rights, voting and account access. Manage agreement scopes, valuation, installments, allocations, investor views, approvals and exit. See BR-144 through BR-173. · **Enhance**

- Company profiles, multiple brands, legal entities, billing details and organizational structure.
- [A1-Q03](modules/A-organization-management/01-business-structure.md) Only Organization Admin manages legal entity records, including document versions, validity and expiry alerts. Setup is optional until required. Support entity-based access and reporting. Each branch has at most one primary entity, selected by branch, brand then organization precedence. Changes require approval, allow scheduling and preserve history. · **V1 + Enhance**
- Owner accounts and ownership transfers.
- One account can own and join multiple organizations with independent roles, including employment elsewhere. [A1-Q01](modules/A-organization-management/01-business-structure.md)
- Business users cannot self-register. Platform Admin provisions the first Organization Admin. The organization manages subsequent administrators. Organization Admins and their explicitly authorized delegates can create staff accounts within scope. (A2-Q03.1–2)
- [A1-Q02](modules/A-organization-management/01-business-structure.md) Each tenant corresponds to one organization and vice versa. Individuals, household businesses, companies and other organizations are supported. Platform Admin can create an empty organization or include its first brand and branch. Sharing requires explicit permission even with a common owner. · **V1**

### M02. Brands

> **V1** · Manual creation, name and logo · **Enhance** · templates, imports and separate themes

- [A1-Q04](modules/A-organization-management/01-business-structure.md) An organization may own any number of independent brands. Each branch requires a brand. A draft brand may have no branches. Exactly one organization owns each brand. Other organizations may use it only within the scope and term of a franchise grant. · **V1 + Enhance**
- Only Organization Admin can create brands after setup. Initial provisioning by Platform Admin follows A1-Q02.3. Support creation from scratch, copying, templates and data import. Brand Admin manages one or more assigned brands within the organization. Within one organization, brand data is separate by default. Sharing is configurable by data type.
- Brand identity, separate interface settings, history, preview and restoration. Only empty drafts can be deleted. Archive other brands.

- Name, logo, slogan, colors, visual identity, contacts and social links.
- Brand policies, shared menus, operating defaults and shared membership rules.

### M03. Branches

> **V1** · Physical branches, one location each · **Enhance** · virtual branches, multiple locations and routing

- [A1-Q06](modules/A-organization-management/01-business-structure.md) Organization-managed locations can serve multiple brands. Branches use peer locations with functions per link and separate resource permissions. Virtual branches need a site only for work requiring one. · **V1 + Enhance**
- Use one shared address per location, warn on duplicates, scope visibility by channel and audience and suspend only site-dependent operations during closures. See BR-45 through BR-58 for access, relocation and archival.

- [A1-Q05](modules/A-organization-management/01-business-structure.md) Physical and virtual branches belong to one brand at a time. Support optional groups, delegated creation, cross-brand management within one organization, service modes, independent channels, business dates and three status layers. · **V1 + Enhance**
- See BR-27 through BR-44 for setup, operating schedules, routing, controlled conversions, transfers and archival.

- Create and manage branches, including franchises. Set opening hours, closures, holidays, service areas, time zones and currencies.
- Inherit brand settings, configure overrides, pause orders or suspend operations.

### M04. Accounts and permissions

> **V1** · Individual invitations, central login, scoped access, required MFA and encryption · **Enhance** · bulk import, enterprise SSO and personal PINs

- [A2-Q07](modules/A-organization-management/02-users-and-identity.md) (BR-456–BR-463) · **V1** · Online sessions, aligned tabs, expiry, sign-out, revocation, safe retry and audit. **Enhance** · Device controls, custom limits and live notifications.
- [A2-R01](modules/A-organization-management/02-users-and-identity.md) (BR-815) · **V1** · Phone and email are required but not verified, and people sign in with the username. **Enhance** · Verification, and sign-in by phone or email.

- [A2-Q06](modules/A-organization-management/02-users-and-identity.md) Password policy, organization PINs, MFA, step-up, recovery and audit. (BR-428–BR-455) · **V1 + Enhance + Removed**

- [A2-Q05](modules/A-organization-management/02-users-and-identity.md) Central login, app access and audit. See individual notes for enhancements and removals (BR-378–BR-426). · **V1 + Enhance + Removed**

- [A2-Q04](modules/A-organization-management/02-users-and-identity.md) Membership, approved join requests, assignments, grant sources, suspension, exit and return. (BR-342–BR-377) · **V1 + Enhance**

- [A2-Q03](modules/A-organization-management/02-users-and-identity.md) Scoped provisioning, individual invitations, mandatory personal phone verification, activation, approvals and audit. (BR-310–BR-341) · **V1 + Enhance**

- [A2-Q01](modules/A-organization-management/02-users-and-identity.md) One personal business account with a required personal phone, multiple contact methods and globally unique usernames. Independent memberships and employee records, verified linking, separate customer, privileged and service accounts. See BR-274 for device access. (BR-244–BR-275) · **V1 + Enhance**
- [A2-Q02](modules/A-organization-management/02-users-and-identity.md) Manage personal, membership, employee and customer profiles, scoped edits, visibility, personalization, history and data requests. (BR-276–BR-309, BR-427 · User data encryption) · **V1 + Enhance**

- Sign-in, sign-out, two-factor authentication, staff PINs, devices and sessions.
- [A3-Q01](modules/A-organization-management/03-roles-and-permissions.md) (BR-464–BR-472) · **V1** · Scoped system roles, separate ownership, admin succession and app checks. **Enhance** · Custom roles, dual approval, suggestions and permission preview.
- [A3-Q02](modules/A-organization-management/03-roles-and-permissions.md) (BR-473–BR-480) · **V1** · Nine predefined organization roles, scoped delegation and limited employee self-service. Assign only usable roles. **Enhance** · Specialized roles.
- [A3-Q03](modules/A-organization-management/03-roles-and-permissions.md) (BR-481–BR-489) · **V1** · Resource actions, scope, protected fields, delegation, scoped totals and transfers. **Enhance** · Custom rules and temporary delegation.
- [A3-Q04](modules/A-organization-management/03-roles-and-permissions.md) · [A3-Q05](modules/A-organization-management/03-roles-and-permissions.md) (BR-490–BR-507) · **V1** · Controlled grants, scoped suspension and nine default role profiles. **Enhance** · Bulk previews, custom approvals and export templates.
- [A3-Q06](modules/A-organization-management/03-roles-and-permissions.md) (BR-508–BR-515) · **V1** · Sensitive permissions, data classes L1–L4, server-side masking, step-up rules and access history. **Enhance** · Custom classes, approved full access and anomaly detection.
- [A3-R01–R05](modules/A-organization-management/03-roles-and-permissions.md) (BR-516–BR-520) · **V1** · Approval options per assignment, a logged exception for one-person organizations, HR transfer requests, reviewer independence and one sensitive list.
- [A3-R06–R08](modules/A-organization-management/03-roles-and-permissions.md) (BR-812–BR-814) · **V1** · A changed invitation recipient confirmed by Organization Admin, daily approvals after one MFA sign-in and one management area by role. **Enhance** · Verification thresholds by amount.
- [A4-Q01](modules/A-organization-management/04-data-ownership-and-sharing.md) (BR-521–BR-526) · **V1** · Organization-owned data, fixed management levels, shared ingredient and supplier catalogs, two-sided documents and one verified owner contact. **Enhance** · Brand-specific catalogs, entry requests and multiple owners.
- [A4-Q02](modules/A-organization-management/04-data-ownership-and-sharing.md) (BR-527–BR-533) · **V1** · Access by role assignment only, a basic branch directory, warehouse availability, per-order customer contacts and safe shared catalog changes. **Enhance** · Sharing settings, stock lookup, anonymous comparisons and shared customer profiles.
- [A4-Q03](modules/A-organization-management/04-data-ownership-and-sharing.md) (BR-534–BR-540) · **V1** · Minimal platform visibility, time-limited support access, two-person emergency access, confirmed full CSV export and limits on platform data use. **Enhance** · Ticket-linked access, scheduled and API exports.
- [A4-R01–R02](modules/A-organization-management/04-data-ownership-and-sharing.md) (BR-541–BR-542) · **V1** · One-time owner confirmation and one primary unit per employee.
- [A5-Q01](modules/A-organization-management/05-configuration-and-inheritance.md) (BR-543–BR-549) · **V1** · Shared values at organization and brand level, own values where allowed, branch prices and items on sale by branch. **Enhance** · Device and group levels, organization locks, templates and time or channel price lists.
- [A5-Q02](modules/A-organization-management/05-configuration-and-inheritance.md) (BR-550–BR-556) · **V1** · Responsible roles, immediate changes, kept order prices, price and legal entity approval, edit conflicts, history and locked settings. **Enhance** · Scheduled changes, configurable approval and full restoration.
- [A5-Q03](modules/A-organization-management/05-configuration-and-inheritance.md) (BR-557–BR-563) · **V1** · Guided setup, minimum data, deliberate activation, draft branches and Vietnam defaults. **Enhance** · Templates, import and a practice environment.
- [A5-R01](modules/A-organization-management/05-configuration-and-inheritance.md) (BR-564) · **V1** · Browser orders, manual payment confirmation, sales shifts, Service Staff and Cashier roles. **Enhance** · Self-ordering, payment gateway and delivery.
- [A6-Q01](modules/A-organization-management/06-branch-operations.md) (BR-565–BR-571) · **V1** · Service Staff and Cashier rights, payment timing, a shared preparation list, a table list and approved cancellation. **Enhance** · Kitchen display, printing, floor plan and reservations.
- [A6-Q02](modules/A-organization-management/06-branch-operations.md) (BR-572–BR-578) · **V1** · One shift per cashier and drawer, a count before comparison, reviewed differences, recorded cash movements and closing on behalf. **Enhance** · Shared drawers, thresholds, printed reports and bank matching.
- [A6-Q03](modules/A-organization-management/06-branch-operations.md) (BR-579–BR-585) · **V1** · Open, paused and closed states, limits while closed, marked late entries after an outage, internal notices and a daily summary. **Enhance** · Channel states, holiday schedules, substitutes and day locks.
- [A6-R01–R03](modules/A-organization-management/06-branch-operations.md) (BR-586–BR-588) · **V1** · Late payments in the right shift, approved refunds and suggested approval options for Branch Manager.
- [A7-Q01](modules/A-organization-management/07-lifecycle-management.md) (BR-589–BR-595) · **V1** · Long pauses, settled work before archiving, read-only history and controlled reopening. **Enhance** · Scheduled or bulk archiving and moving branches between brands.
- [A7-Q02](modules/A-organization-management/07-lifecycle-management.md) (BR-596–BR-602) · **V1** · Reasoned suspension, notice before read-only, contained security blocks, confirmed closing and a 30-day waiting period. **Enhance** · Reminders by plan and direct transfer to another provider.
- [A7-Q03](modules/A-organization-management/07-lifecycle-management.md) (BR-603–BR-609) · **V1** · Retention by record type, deletion of former employees' personal details, answered requests, expiring backups and holds. Periods await legal review. **Enhance** · Longer periods, a privacy portal and deletion certificates.
- [A7-R01–R03](modules/A-organization-management/07-lifecycle-management.md) (BR-610–BR-612) · **V1** · Unused personal accounts, reviewed holds and closing after long non-payment.

### M05. Audit and oversight

- [A8-Q01](modules/A-organization-management/08-audit-security-and-platform.md) (BR-613–BR-619) · **V1** · Logs by role and scope, entries nobody can change, a fixed event list, masked values, controlled export and fixed alerts. **Enhance** · An auditor role, chosen alerts and anomaly detection.

- Track logins, data changes, price edits, item and order cancellations, refunds and staff actions.
- Compare previous and current values and flag unusual behavior.

## B. Products and menus

### M06. Products

- [B1-Q01](modules/B-products-and-menus/01-products.md) (BR-637–BR-643) · **V1** · Prepared and ready-made items, automatic codes, two-level categories, item states, declared allergens and a one-to-one stock link. **Enhance** · Sale by weight or time, barcodes, languages and import.

- Categories, subcategories, food, drinks, packaged goods and sales by weight or duration.
- SKUs, barcodes, photos, videos, descriptions, ingredients, allergens, units and available, sold-out or discontinued status.

### M07. Variants and modifiers

- [B2-Q01](modules/B-products-and-menus/02-variants-and-options.md) (BR-644–BR-650) · **V1** · Sizes with own prices, option groups shared by brand, choice limits, fixed surcharges, options paused by branch and notes with an allergy mark. **Enhance** · Dependent choices, surcharges by size and free toppings.

- S/M/L sizes, toppings, sugar, ice, spice, doneness and ingredient selection, additions or removals.
- Required or optional choices, quantity limits, surcharges and dependencies.

Traditional milk tea costs VND 35,000 for M or 40,000 for L. Choose 30%, 50% or 100% sugar and no, light or regular ice. Pearls add VND 5,000, pudding 7,000 and cheese foam 10,000.

### M08. Combos and set menus

- [B3-Q01](modules/B-products-and-menus/03-combos.md) (BR-651–BR-656) · **V1** · Fixed and slot combos, one combo price with extras, revenue divided by single prices, availability by branch and preparation by component. **Enhance** · Combos by group or time, buffets and suggestions.

- Fixed, customizable, group and time-based combos and set menus.
- Size upgrades, paid substitutions, choice limits and value allocation for reporting and refunds.

### M09. Menus

- [B4-Q01](modules/B-products-and-menus/04-menus.md) (BR-657–BR-662) · **V1** · Search without accents, one display order per brand, visible reasons for paused items, new items sold everywhere by default and a read-only guest page. **Enhance** · Selling hours, menus by channel or area, languages and printed designs.

- Multiple menus by branch, time, breakfast, lunch, dinner, sales channel and area.
- Multiple languages, display order, scheduled publishing, duplication and versioning.

### M10. Pricing

- [B5-Q01](modules/B-products-and-menus/05-prices.md) (BR-663–BR-668) · **V1** · Tax-inclusive prices, whole dong, warnings on changes above 50%, bulk changes with preview and one price for both service modes. **Enhance** · Prices by service mode, market prices, import and scheduling.
- [B5-R01–R02](modules/B-products-and-menus/05-prices.md) (BR-669–BR-670) · **V1** · Checks on first prices and warnings about outdated combo prices.

- Default, branch, time, channel, customer segment and holiday price lists.
- Open pricing for seafood and market-priced items, price history and scheduled activation.

## C. Sales and service

### M11. Removed (POS)

### M12. Areas and tables

> **V1** · Simple table list, moving to a free table · **Enhance** · floor plan and merging tables (BR-569, BR-673)

- Floors, rooms, areas, drag-and-drop layouts, shapes, capacity and live table status.
- Open, transfer, merge and split tables, join tables for groups, flag cleaning and seat multiple parties at one table.

Track physical availability, service progress and reservations separately. Proposed labels include Available, Reserved, Occupied, Ordering, Dining, Payment Requested, Cleaning and Disabled.

### M13. Orders

- [C1-Q01](modules/C-sales-and-service/01-orders.md) (BR-671–BR-677) · **V1** · Separate order, payment and item states, daily numbers, moving to a free table, changes by risk, approved discounts, no duplicate submissions and recorded walkouts. **Enhance** · Merging tables, splitting bills, scheduled preparation and promotions.
- [C3-R01–R03](modules/C-sales-and-service/03-reservations-and-specialized-sales.md) (BR-690–BR-692) · **V1** · Closing paid dine-in orders, payment of one exact version and further orders at prepaid tables.

> **V1** · Staff-created dine-in and takeaway orders · **Enhance** · other order channels (BR-564)

- Table, counter, takeaway, delivery, scheduled, QR and partner orders.
- Add rounds, edit, cancel items or orders with reasons, split, merge and move items between orders.
- Schedule preparation, track each item and retain change history.

### M14. Reservations and waitlists

> **Enhance** · Reservations, waitlists and advance orders ([C3-Q01](modules/C-sales-and-service/03-reservations-and-specialized-sales.md), BR-685–BR-686)

- Online or staff bookings, timed capacity checks, area and table selection, deposits, confirmations and reminders.
- Reschedule, cancel, check guests in, track no-shows, manage waitlists, call guests when tables open and accept preorders.

### M15. Floor service

- [C2-Q01](modules/C-sales-and-service/02-tables-and-floor-service.md) (BR-678–BR-684) · **V1** · Tables by area, waiting times from orders, side tables, safe renaming and provisional bills on screen. **Enhance** · Floor plans, alarms, served marks, table assignment and guest calls.

- Assign and hand over tables. Receive requests for staff, utensils or payment.
- Monitor service times and outstanding items, confirm delivery to guests and record incidents.

### M16. Specialized sales

> **Enhance** · Buffet, hourly fees, pickup display, tabs with a deposit and stored bottles ([C3-Q01](modules/C-sales-and-service/03-reservations-and-specialized-sales.md), BR-687–BR-689)

- Per-person adult and child buffet pricing, time and per-round item limits and food waste charges.
- Hourly room fees, timed services, weighed sales, bar tabs, guest bottle storage and pickup numbers.

## D. Kitchen and beverage preparation

### M17. Kitchen display system (KDS)

> **V1** · Shared preparation list on the web · **Enhance** · full kitchen display (BR-568)

- Receive items live, group by order and display tables, toppings and notes.
- Accept items, mark them ready, undo mistakes and report shortages or unfulfillable items.
- Track wait times, alert on overdue items and aggregate preparation quantities.

### M18. Kitchen and station routing

- Multiple stations, automatic category or item routing, multi-stage preparation and order priorities.
- Sequence courses, hold and release items, synchronize station status and manage the pass.

Route shaking beef to the hot kitchen, salad to the cold kitchen, milk coffee to the drink station and tiramisu to pastry.

### M19. Printing

- [D1-Q01](modules/D-kitchen-and-printing/01-preparation-and-printing.md) (BR-693–BR-698) · **V1** · Preparation areas, added-up items, live updates, items that cannot be made, browser receipts and marked reprints. **Enhance** · Stations, preparation tickets, cup labels and automatic printing.

- Print receipts, preliminary bills, kitchen tickets, cup labels, product labels and cancellation slips.
- Route items to printers automatically, control reprints, design templates, manage queues and flag disconnections.

## E. Payments and finance

### M20. Payments

- [E1-Q01](modules/E-payments-and-finance/01-payments.md) (BR-699–BR-706) · **V1** · Named methods confirmed by hand, mixed payment, change, transfer QR codes, protected receiving accounts, approved corrections, uncollected transfers and partial refunds. **Enhance** · Gateways, automatic matching, bill splitting and deposits.

> **V1** · Manual confirmation of cash and transfers · **Enhance** · gateways, cards and wallets (BR-564)

- Cash, transfers, QR, bank cards, wallets, points, gift cards and prepaid balances.
- Prepayment or postpayment, mixed methods, partial payments, splits by guest or item, deposits and tips.
- Full and partial refunds and transaction reconciliation.

### M21. Invoices, taxes and surcharges

- [E2-Q01](modules/E-payments-and-finance/02-taxes-and-invoices.md) (BR-707–BR-713) · **V1** · E-invoices through one provider at payment, buyer details on request, dated tax settings, waiting invoices and linked corrections. **Enhance** · Several providers, service charges, surcharges and tax declarations.

- Sales and electronic invoices, guest invoice requests, adjustments and corrections.
- Product taxes, inclusive or exclusive pricing, service charges, holiday and area surcharges, packaging, delivery fees and rounding rules.

Verify current Vietnamese requirements when specifying taxes and invoicing.

### M22. Register shifts

> **V1** · One shift per cashier with a cash count · **Enhance** · shared drawers, thresholds and printed reports (BR-572–BR-578)

- Open, close and hand over shifts, track opening float and cash movements, count cash and reconcile sales.
- Record overages and shortages, approve discrepancies, track unpaid orders, carry orders forward and print closing reports.

### M23. Cash management

- [E3-Q01](modules/E-payments-and-finance/03-income-and-expenses.md) (BR-714–BR-720) · **V1** · Branch safes and bank accounts, approved expenses, editable categories, cash handed over after a shift, attachments and reversals. **Enhance** · Recurring drafts, budgets, approval by amount and accounting links.

- Cashbook, receipts, disbursement vouchers, categories and fixed, incidental and recurring expenses.
- Multiple funds, bank accounts, fund transfers, supporting documents and approvals.

### M24. Receivables, payables and reconciliation

- [E4-Q01](modules/E-payments-and-finance/04-payables-and-reconciliation.md) (BR-721–BR-727) · **V1** · Supplier debts, payments across bills, bank comparison by hand, settlements with fees, closing a month and fixed accounting files. **Enhance** · Guest credit, reminders, automatic matching and accounting links.
- [E4-R01–R02](modules/E-payments-and-finance/04-payables-and-reconciliation.md) (BR-728–BR-729) · **V1** · Transfers of the wrong amount and suggested sets of approval options.

- Customer receivables, supplier payables, credit limits, payment history and reminders.
- Reconcile banks, payment gateways, delivery platforms and branch revenue.

## F. Inventory and supply chain

### M25. Materials

- [F1-Q01](modules/F-inventory-and-supply/01-materials.md) (BR-730–BR-735) · **V1** · Three kinds of goods, unit conversions, average cost per warehouse, expiry reminders, minimum stock and provisional entries. **Enhance** · Semi-finished goods, batches, recalls and automatic orders.

- Raw materials, intermediate and finished goods, packaging and consumables.
- Units and conversions, purchase prices, costs, lot codes, production and expiry dates and minimum and maximum stock.

### M26. Recipes and quantities

- [F2-Q01](modules/F-inventory-and-supply/02-recipes-and-stock-deduction.md) (BR-736–BR-743) · **V1** · Recipes for sizes and options, deduction when sent, stock effect of cancelled items, sales despite missing stock, estimated cost and packaging by service mode. **Enhance** · Recipes in several levels or by branch, waste rates, substitutes and full cost.

- Version recipes for items, sizes, toppings, intermediate goods and nested preparations.
- Quantities, waste rates, substitutions, estimated cost, automatic consumption records and material handling for cancellations and remakes.

Milk coffee M/L uses 25/35 g coffee, 30/45 ml condensed milk and 150/200 g ice respectively. Each serving uses one cup, lid and straw.

### M27. Stock control

> **V1** · Manual requests, dispatch, receipt and discrepancy checks · **Enhance** · multiple sources, partial receipt, returns and automation

- [F3-Q01](modules/F-inventory-and-supply/03-purchases-and-replenishment.md) (BR-748–BR-750) · **V1** · Direct supply requests, one dispatch with a visible shortage and settled transfer differences. **Enhance** · Approval steps and several dispatches.
- [F4-Q01](modules/F-inventory-and-supply/04-counts-and-losses.md) (BR-752–BR-759) · **V1** · Full and partial counts, hidden system quantities, approved differences, loss records with reasons, goods used by count and the usage report. **Enhance** · Schedules, barcodes, approval by value and automatic alerts.
- [F4-R01–R03](modules/F-inventory-and-supply/04-counts-and-losses.md) (BR-760–BR-762) · **V1** · Opening balance, goods between legal entities and documents entered after a count. **Enhance** · Internal sales with an invoice.

- [A1-Q07](modules/A-organization-management/01-business-structure.md) Inventory tracking is optional per branch. The organization manages central, branch and shared warehouses. Each physical warehouse uses one location and manages goods for one legal entity at a time. · **V1 + Enhance**
- Branches request supplies from central warehouses via transfers. Track approvals, dispatch, partial receipts and discrepancies. Use one source warehouse per dish, defaulting to the fulfillment branch. See BR-59 through BR-88.
- Warehouses are peers. Each can enable multiple independent capabilities and act as a central warehouse through supply relationships.
- Create or link a warehouse during setup. Configure supply priorities, ingredient coverage, schedules, automation, limits, partial supply, rerouting and returns.

- Multiple stores per branch, receipts, issues, transfers, counts, adjustments, disposal and losses.
- Lot tracking, low stock and expiry alerts, stock cards, movement history and theoretical versus actual stock.

### M28. Purchasing and suppliers

> **V1** · Record purchases · **Enhance** · sourcing rules by ingredient (BR-81)

- [F3-Q01](modules/F-inventory-and-supply/03-purchases-and-replenishment.md) (BR-744–BR-747, BR-751) · **V1** · Goods receipts, prices entered later, bill differences, linked cash purchases, supplier returns and corrections. **Enhance** · Purchase orders, price lists and delivery schedules.

- Configure direct purchasing by branch and ingredient. (BR-81)

- Supplier profiles, price lists, purchase price comparisons, supplier ratings, requisitions, approvals and purchase orders.
- Delivery schedules, partial receipts, quality checks, returns and documentation.

### M29. Production and central kitchens

> **Enhance** · Production units and central kitchens (A1-Q08)

- [A1-Q08](modules/A-organization-management/01-business-structure.md) Optional organization units can serve authorized brands and branches. Each operates at one site under one legal entity at a time. Production may draw from multiple authorized warehouses. Transfers from other sites require receipt before use. See BR-89 through BR-110. · **Enhance**

- Production plans and orders, preparation, intermediate goods, batches, inputs, outputs and yield.
- Lot management, branch distribution, traceability and recalls.

## G. Customers and marketing

### M30. CRM

- [G1-Q01](modules/G-customers-and-marketing/01-customers-and-promotions.md) (BR-763–BR-768) · **V1** · Contacts stay on one order, and complaints use reasons on existing actions. **Enhance** · Profiles, points, vouchers, prepaid cards, messages and surveys.

- Profiles, purchase history, preferences, birthdays, notes, segments, total spend, visit frequency and usual branches.
- Merge duplicates, manage communication consent and handle personal data requests.

### M31. Membership and loyalty

- Enrollment, digital cards, member QR codes, earning, redemption, expiry and policy-based point reversals on refunds.
- Tiers, upgrades, downgrades, benefits, birthday gifts, digital stamps, buy ten get one free and cross-branch policies.

### M32. Promotions and vouchers

- [G1-Q01](modules/G-customers-and-marketing/01-customers-and-promotions.md) (BR-765) · **V1** · Simple promotions approved once. **Enhance** · Voucher codes, combined offers and budgets.

- Percentage and fixed discounts, buy X get Y, order and product discounts and happy hours.
- Personal and shared vouchers, promo codes, usage limits, minimum requirements, branch restrictions, stacking, priority and budgets.

### M33. Gift cards and prepayment

- Issue digital or physical cards, top up, track balances, redeem partially and gift cards to others.
- Transaction history, locking and unlocking, validity periods and prepaid visit packs.

### M34. Marketing automation

- Email, SMS, Zalo and push campaigns, birthday greetings and return visit reminders.
- Behavioral offers, automated segmentation, campaign measurement and opt-outs.

### M35. Reviews and customer care

- Item, service and branch reviews, post-payment surveys, feedback and complaints.
- Manage support requests, assign cases, track progress and record compensation.

## H. Digital sales and white-label

### M36. QR menus and ordering

- [H1-Q01](modules/H-digital-sales/01-digital-channels.md) (BR-769–BR-774) · **V1** · Branch details on the read-only menu page, and the brand name and logo. **Enhance** · QR ordering first, then website, customer app and themes.

- Table, branch and takeaway QR codes, browser menus and guest checkout.
- Multiple guests per table, private or shared carts, additional rounds, item tracking, staff calls, bill requests, online payments and bill viewing.
- Manage table sessions and prevent unauthorized orders from stale or copied QR codes.

### M37. Brand website

- Home, about, menus, branch directory, maps, reservations, ordering, news, offers, careers and contact pages.
- Content management, SEO, custom domains and multilingual interfaces.

### M38. Online orders and delivery

- [H1-Q01](modules/H-digital-sales/01-digital-channels.md) (BR-770–BR-771) · **V1** · Platform orders entered by hand. **Enhance** · Connected platforms and own delivery.

- Branch selection, guest location, delivery coverage, fees, immediate or scheduled delivery and pickup preorders.
- Addresses, tracking, in-house driver assignment, courier integrations, delivery confirmation and failure handling.

### M39. Customer app

- Registration, login, profiles, member cards, rewards, vouchers, order history and reordering.
- Favorite items and branches, reservations, ordering, notifications, feedback and support.

Possible channels include web apps, PWAs, Zalo Mini Apps, iOS and Android.

### M40. White-label management

> **V1** · Brand name and logo · **Enhance** · separate themes for each interface (BR-23)

- Logo, favicon, colors, typography, themes, template library, layouts, banners, domains and branded email.
- Notification, receipt and QR templates, admin interfaces and mobile branding. Preview, publish and restore versions.

## I. Workforce and chain management

### M41. Employees

- [I1-Q01](modules/I-workforce-and-chains/01-workforce-and-chain-operations.md) (BR-775–BR-781) · **V1** · Action history, wage and repair expenses, daily summary and one pending work list in stage 2. **Enhance** · Schedules first, then attendance, payroll, staff performance, checklists and equipment.

- Profiles, positions, departments, single or multiple branch assignments, status, contracts and documents.
- Employment history, transfers, offboarding and access revocation.

### M42. Scheduling and attendance

- Shift creation, scheduling, signups, swaps and location or device-based clock-in and clock-out.
- Leave, late arrivals, early departures, overtime and timesheet approval.

### M43. Payroll and performance

- Hourly, per-shift or monthly pay, allowances, bonuses, commissions and tip sharing.
- Payroll registers, payslips, staff KPIs and performance reports.

### M44. Chains and franchises

> **V1** · Manage multiple owned branches · **Enhance** · franchise agreements and fees (A1-Q09)

[A1-Q09](modules/A-organization-management/01-business-structure.md) Optional franchising uses the original brand and a valid agreement. Scope, branch activation, standards, data access, sourcing, fees and exit are governed separately. See BR-16 and BR-111 through BR-143. · **Enhance**

- Centrally manage brands, company-owned branches, franchisees and head office and branch permissions.
- Synchronize menus, pricing and recipes. Manage branch exceptions, approvals, operating standards, consolidated reporting and franchise fees.

### M45. Operations and assets

- Opening, closing and cleaning checklists, quality checks, standard operating procedures (SOPs), task assignment and photo confirmation.
- Incident reports, equipment and assets, maintenance schedules and repair tracking.

## J. Reporting, integrations and platform

### M46. Dashboards and reporting

- [J1-Q01](modules/J-reporting-integrations-and-platform/01-reporting.md) (BR-782–BR-788) · **V1** · Daily sales and refunds, an item report and totals by reason for discounts, cancellations and refunds. Build stage 2 adds platform orders, a branch comparison and approved expenses next to sales. **Enhance** · Custom dashboards, comparison with earlier periods, rankings, automatic alerts, scheduled reports and profit and loss.

- Revenue by day, hour, branch and channel. Order count, average value and cancellation rate.
- Best and slow sellers, margins, stock receipts, issues, balances, losses, income, expenses, cost of goods and profit.
- New and returning guests, spend, staff sales, performance and working hours.
- Preparation times, late items, table duration, occupancy and voucher and promotion effectiveness.
- Branch comparisons and oversight of cancellations, refunds and price changes.
- Custom dashboards, advanced filters, prior-period comparisons, drill-downs, Excel/PDF/CSV exports, scheduled delivery and live monitoring.

### M47. Notifications and automation

- [J2-Q01](modules/J-reporting-integrations-and-platform/02-notifications-integrations-and-devices.md) (BR-789–BR-793, covers M47–M49) · **V1** · A notification list inside the application with fixed events, the e-invoice connection and any device with a supported browser. **Enhance** · Browser push, SMS and Zalo, custom rules, payment, delivery and accounting connections, a public API and device management.

- Notification center, in-app messages, email, SMS, Zalo and push.
- Stock, unusual revenue, cancellation, cash discrepancy and slow preparation alerts and booking reminders. Configure triggers and actions and review delivery history.

### M48. Third-party integrations

The candidates below require verification of APIs, partner terms and access permissions.

- Payments via VNPay, MoMo, ZaloPay and VietQR, plus bank reconciliation services.
- Food delivery via GrabFood, ShopeeFood and beFood and courier services via Ahamove and GrabExpress.
- E-invoices via MISA, Viettel and VNPT and accounting via MISA and FAST.
- Marketing via Zalo OA, SMS and email and maps via Google Maps and Goong.
- Printers, scales, scanners, public APIs and webhooks.

### M49. Devices and synchronization

- Register and monitor devices, printers, kitchen and customer displays and local networking.
- Local storage, synchronization on reconnection, conflict resolution, order and transaction deduplication, queues and sync error alerts.

### M50. Platform administration

- [J3-Q01](modules/J-reporting-integrations-and-platform/03-service-plans-and-fees.md) (BR-794–BR-798) · **V1** · A monthly fee for each active branch, one plan with every function, a 30-day trial and fees recorded by hand. **Enhance** · Several plans, automatic collection and fees by day.
- [J3-R01–R04](modules/J-reporting-integrations-and-platform/03-service-plans-and-fees.md) (BR-799–BR-802) · **V1** · Refunds by a delivery platform, comparison of a manager's own branches, sales files that match the report and closing after an unused trial.
- [A8-Q02](modules/A-organization-management/08-audit-security-and-platform.md) (BR-620–BR-626) · **V1** · Three platform roles, two-person appointment and recovery, short-lived document copies, dispute freezes, controlled data correction and assisted account recovery. **Enhance** · Regional teams, temporary rights and electronic identity checks.
- [A8-Q03](modules/A-organization-management/08-audit-security-and-platform.md) (BR-627–BR-633) · **V1** · Three incident levels, 15-minute data loss and 4-hour recovery targets, separate tested backups, a status page, leak notices and planned maintenance. **Enhance** · Commitments by plan, a standby region and independent security tests.
- [A8-R01–R03](modules/A-organization-management/08-audit-security-and-platform.md) (BR-634–BR-636) · **V1** · Invitation lifetime, limits on dispute freezes and three V1 build stages.
- [A8-R04–R09](modules/A-organization-management/08-audit-security-and-platform.md) (BR-803–BR-808) · **V1** · Duties for incidents and restore tests, dispute freezes during closing or recovery, closing while restricted and emergency access next to support access.

- Platform operators manage tenants, organizations, brands, branches, system accounts, modules, templates, domains and integrations.
- System health and error monitoring, backups, recovery, imports, exports and tenant data lifecycle management.
- Manage support requests. Support access requires authorization, time limits and audit logs.

## Cross-cutting requirements

- Isolate tenant data and support multiple brands per organization and multiple branches per brand.
- Concurrent devices, multiple languages, white-label branding and configurable workflows by operating model.
- Online operation, live updates, responsive desktop, tablet and mobile interfaces and accessibility.
- Audit changes and transactions, import and export data, protect accounts, data and transactions and support backup and recovery.

### Configuration inheritance

Settings flow from platform to organization, brand, branch and device. Apply inheritance to prices, menus, recipes, promotions, interfaces and operating policies.

When raising milk coffee from VND 30,000 to 35,000, the owner can target all ten branches or a subset, preserve overrides, preview impact, schedule activation and restore the previous price list.

## Operating flows

Track order, payment and preparation states independently. Orders may be paid before preparation or fully served before payment.

### FLOW-01. Prepaid café

The guest orders and the cashier creates the order and collects payment. The station receives and prepares items, marks them ready, calls the pickup number and closes the order.

### FLOW-02. Postpaid restaurant

Seat guests, open the table and take the first round. Prepare and serve items and accept more rounds. On request, split or merge bills as needed, collect payment and clear the table.

### FLOW-03. Table QR ordering

Scan the QR code to identify the branch and table session, select items and submit. Confirm automatically or obtain staff approval. The kitchen receives items, guests track progress and the venue serves and collects payment as configured.

### FLOW-04. Online orders

Guests choose items, pickup or delivery and payment on the website. The customer, system or staff selects the branch according to configuration. By default the selling branch fulfills the order. A separately assigned branch can prepare, pack and hand off or deliver it. Complete and reconcile the order.

## Next specification steps

Start with M01–M05 as a proposed sequence. Each specification covers purpose, actors, features, business rules, user flows, states and transitions, permissions, configuration, edge cases, dependencies and acceptance criteria.

## Open decisions

- Should the platform include a chart of accounts, double-entry bookkeeping and formal financial statements? The proposal favors internal finance and accounting integrations.
- Should HR extend to recruitment, advanced contracts, insurance and complex payroll? Prioritize staff, shifts, attendance, pay and F&B performance for discussion.
- M29. Define rules for creating, approving and releasing automated production orders in M29. · **Enhance**
- Should AI form a separate group? Ideas include natural-language business queries, revenue and ingredient forecasts, purchasing suggestions, loss detection, menu optimization, feedback analysis, menu extraction from images or PDFs, purchase invoice recognition and an operations assistant.
