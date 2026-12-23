# V1 production scope and optional enhancements

**Confirmed scope change.** Remove the dedicated POS app (APP-03 and M11) and offline processing across all apps. No offline sign-in, local authorization, offline transactions or deferred replay. The old IDs stay reserved. This also supersedes earlier examples and the relevant A2-Q07 proposals.

**Confirmed release priorities.** V1 is required for the selected workflows. Enhance is optional and carries no delivery commitment. For mixed decisions implement only the V1 clause. Removed items are excluded.

## How to use this review

Read the priority under each decision in [A.1](modules/A-organization-management/01-business-structure.md), [A.2](modules/A-organization-management/02-users-and-identity.md), [A.3](modules/A-organization-management/03-roles-and-permissions.md), [A.4](modules/A-organization-management/04-data-ownership-and-sharing.md), [A.5](modules/A-organization-management/05-configuration-and-inheritance.md), [A.6](modules/A-organization-management/06-branch-operations.md), [A.7](modules/A-organization-management/07-lifecycle-management.md), [A.8](modules/A-organization-management/08-audit-security-and-platform.md), [B.1](modules/B-products-and-menus/01-products.md), [B.2](modules/B-products-and-menus/02-variants-and-options.md), [B.3](modules/B-products-and-menus/03-combos.md), [B.4](modules/B-products-and-menus/04-menus.md), [B.5](modules/B-products-and-menus/05-prices.md), [C.1](modules/C-sales-and-service/01-orders.md), [C.2](modules/C-sales-and-service/02-tables-and-floor-service.md), [C.3](modules/C-sales-and-service/03-reservations-and-specialized-sales.md), [D.1](modules/D-kitchen-and-printing/01-preparation-and-printing.md), [E.1](modules/E-payments-and-finance/01-payments.md), [E.2](modules/E-payments-and-finance/02-taxes-and-invoices.md), [E.3](modules/E-payments-and-finance/03-income-and-expenses.md), [E.4](modules/E-payments-and-finance/04-payables-and-reconciliation.md), [F.1](modules/F-inventory-and-supply/01-materials.md), [F.2](modules/F-inventory-and-supply/02-recipes-and-stock-deduction.md), [F.3](modules/F-inventory-and-supply/03-purchases-and-replenishment.md), [F.4](modules/F-inventory-and-supply/04-counts-and-losses.md), [G.1](modules/G-customers-and-marketing/01-customers-and-promotions.md), [H.1](modules/H-digital-sales/01-digital-channels.md), [I.1](modules/I-workforce-and-chains/01-workforce-and-chain-operations.md), [J.1](modules/J-reporting-integrations-and-platform/01-reporting.md), [J.2](modules/J-reporting-integrations-and-platform/02-notifications-integrations-and-devices.md), [J.3](modules/J-reporting-integrations-and-platform/03-service-plans-and-fees.md) or the [BRD](BRD.md). Each decision counts once. Scenarios follow the same priorities. Coverage ends at J3-R04. The remaining catalog is open.

- Keep tenant isolation, scoped permissions, history, required MFA, revocation and encryption of all stored user information (BR-427) from day one. Deferring document collection never defers protection for collected data.
- Start with manual branch requests to a central warehouse, dispatch, receipt and discrepancy checks. Reconsider automation when manual requests become a bottleneck.
- Revisit production units, franchising, investment, transfers and partner sharing when a real workflow requires them. Until then grant no cross-organization access through these features.
- V1 records orders in a browser with manual payment confirmation and sales shifts (BR-564). No dedicated checkout terminal is implied. Customer self-ordering, payment gateways and delivery are Enhance. Connectivity loss should stop submissions and prompt a server status check before retrying an uncertain result.
- A2-Q07 confirms online sessions (BR-456–BR-463). Device fleets and kiosk handover remain optional.

## V1 build stages

BR-636 sets the order of work inside V1. A later stage is still V1 and is not Enhance.

| Stage | Goal | Main content |
|---|---|---|
| 1 | One café sells for a full day | Setup, accounts, MFA, roles, menu, prices, orders, payments, e-invoices, shifts, encryption, logs, backups · Daily, item and reason reports (BR-782, BR-784, BR-786–BR-787) · Notification list (BR-789–BR-790) · Duties for incidents and restore tests (BR-803) |
| 2 | A chain runs several branches | Warehouses, supply requests, several brands, combos, guest menu page, bulk price changes, income and expenses, supplier debts, reconciliation, delegation, transfers between branches, archiving · Pending work across branches (BR-779) · Platform sales, branch comparison and expenses next to sales (BR-783, BR-785, BR-788) · Platform refunds, comparison of own branches and matching files (BR-799–BR-801) |
| 3 | The platform serves many organizations | Support access, full export, suspension, closing, automatic retention, status page · Trial and service fee records (BR-794–BR-798) · Closing after a trial (BR-802) · Freezes, closing and access at the same time (BR-804–BR-808) |

Stage 1 adds the brand name and available logo to receipts (BR-774). Stage 2 adds branch details and branding to the read-only menu (BR-772, BR-774), manual entry of platform orders and manual settlement (BR-770). Automatic platform connections remain in Enhance.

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
| A1-R10–R12 · Legal entities in V1 | 2 | 0 | 1 | 0 |
| A2-Q01 · Identity | 21 | 5 | 6 | 0 |
| A2-Q02 · Profiles | 12 | 16 | 7 | 0 |
| A2-Q03 · Activation | 21 | 4 | 7 | 0 |
| A2-Q04 · Membership | 24 | 7 | 5 | 0 |
| A2-Q05 · Login | 14 | 19 | 6 | 10 |
| A2-Q06 · Passwords, PINs and MFA | 13 | 9 | 5 | 1 |
| A2-Q07 · Online sessions | 1 | 0 | 7 | 0 |
| A2-R01 · Phone and email verification | 0 | 0 | 1 | 0 |
| A3-Q01 · Role and permission model | 5 | 0 | 4 | 0 |
| A3-Q02 · Default role catalog | 3 | 0 | 5 | 0 |
| A3-Q03 · Permissions and data scope | 5 | 0 | 4 | 0 |
| A3-Q04 · Role assignment, revocation and conflicts | 5 | 0 | 3 | 0 |
| A3-Q05 · Default permission matrix | 6 | 0 | 4 | 0 |
| A3-Q06 · Sensitive data access and step-up authentication | 3 | 0 | 5 | 0 |
| A3-R01–R05 · A.3 review decisions | 5 | 0 | 0 | 0 |
| A3-R06–R08 · Decisions before design | 2 | 0 | 1 | 0 |
| A4-Q01 · Data ownership and management level | 3 | 0 | 3 | 0 |
| A4-Q02 · Sharing between brands and branches | 3 | 0 | 4 | 0 |
| A4-Q03 · Platform access and data export | 5 | 0 | 2 | 0 |
| A4-R01–R02 · A.4 review decisions | 2 | 0 | 0 | 0 |
| A5-Q01 · Inheritance and overrides | 3 | 0 | 4 | 0 |
| A5-Q02 · Changing settings | 4 | 0 | 3 | 0 |
| A5-Q03 · V1 settings and setup checklist | 4 | 0 | 3 | 0 |
| A5-R01 · V1 sales scope | 0 | 0 | 1 | 0 |
| A6-Q01 · Sales roles and service flow | 5 | 0 | 2 | 0 |
| A6-Q02 · Sales shifts and cash | 4 | 0 | 3 | 0 |
| A6-Q03 · Branch status and interruptions | 2 | 0 | 5 | 0 |
| A6-R01–R03 · A.6 review decisions | 3 | 0 | 0 | 0 |
| A7-Q01 · Closing and archiving units | 5 | 0 | 2 | 0 |
| A7-Q02 · Suspending and closing an organization | 5 | 0 | 2 | 0 |
| A7-Q03 · Data retention and deletion | 4 | 0 | 3 | 0 |
| A7-R01–R03 · A.7 review decisions | 3 | 0 | 0 | 0 |
| A8-Q01 · Audit logs | 4 | 0 | 3 | 0 |
| A8-Q02 · Platform staff, recovery and disputes | 3 | 0 | 4 | 0 |
| A8-Q03 · Incidents, backup and recovery | 4 | 0 | 3 | 0 |
| A8-R01–R03 · A.8 review decisions | 3 | 0 | 0 | 0 |
| A8-R04–R09 · Decisions from the Platform mockup | 6 | 0 | 0 | 0 |
| B1-Q01 · Items and categories | 4 | 0 | 3 | 0 |
| B2-Q01 · Sizes and options | 4 | 0 | 3 | 0 |
| B3-Q01 · Combos | 4 | 0 | 2 | 0 |
| B4-Q01 · Showing the menu | 4 | 0 | 2 | 0 |
| B5-Q01 · Price rules | 3 | 0 | 3 | 0 |
| B5-R01–R02 · Group B review decisions | 2 | 0 | 0 | 0 |
| C1-Q01 · Order lifecycle | 4 | 0 | 3 | 0 |
| C2-Q01 · Tables and floor service | 3 | 0 | 4 | 0 |
| C3-Q01 · Reservations and specialized sales | 0 | 5 | 0 | 0 |
| C3-R01–R03 · Group C review decisions | 3 | 0 | 0 | 0 |
| D1-Q01 · Preparation and printing | 4 | 0 | 2 | 0 |
| E1-Q01 · Payments | 4 | 0 | 4 | 0 |
| E2-Q01 · Taxes and invoices | 3 | 0 | 4 | 0 |
| E3-Q01 · Income and expenses | 2 | 0 | 5 | 0 |
| E4-Q01 · Payables and reconciliation | 2 | 0 | 5 | 0 |
| E4-R01–R02 · Groups D and E review decisions | 2 | 0 | 0 | 0 |
| F1-Q01 · Materials | 2 | 0 | 4 | 0 |
| F2-Q01 · Recipes and stock deduction | 5 | 0 | 3 | 0 |
| F3-Q01 · Purchases and replenishment | 5 | 0 | 3 | 0 |
| F4-Q01 · Counts and losses | 5 | 0 | 3 | 0 |
| F4-R01–R03 · Group F review decisions | 2 | 0 | 1 | 0 |
| G1-Q01 · Group G in V1 | 0 | 4 | 2 | 0 |
| H1-Q01 · Group H in V1 | 0 | 3 | 3 | 0 |
| I1-Q01 · Group I in V1 | 1 | 2 | 4 | 0 |
| J1-Q01 · Operational reporting | 2 | 0 | 5 | 0 |
| J2-Q01 · Notifications, integrations and devices | 0 | 1 | 4 | 0 |
| J3-Q01 · Service plans and fees | 2 | 0 | 3 | 0 |
| J3-R01–R04 · Groups G–J review decisions | 4 | 0 | 0 | 0 |
| Total | 330 | 252 | 222 | 11 |

## Removed decisions

- POS login, operator switching, lock and approval · BR-401, BR-403, BR-406, BR-407.
- Offline access, transactions, revocation and PIN use · BR-415–BR-420, BR-443.
- BR-23, BR-426, BR-435 and BR-436 retain only their applicable online rules. Earlier POS and offline examples do not apply.

## Enhancement lookup

In the last column only the clause marked Enhance is deferred. Read the exact split in the [BRD](BRD.md).

| Topic | Entirely Enhance | V1 + Enhance |
|---|---|---|
| A1-Q01 | — | — |
| A1-Q02 | — | — |
| A1-Q03 | BR-14 | BR-08, BR-11–BR-13 |
| A1-Q04 | BR-24 | BR-16, BR-21–BR-23 |
| A1-Q05 | BR-30, BR-32–BR-33, BR-38, BR-40–BR-41 | BR-29, BR-31, BR-36, BR-39, BR-42–BR-43 |
| A1-Q06 | BR-47, BR-49–BR-50, BR-55 | BR-48, BR-52–BR-53, BR-57 |
| A1-Q07 | BR-60, BR-62, BR-64, BR-66, BR-74, BR-80, BR-83, BR-85–BR-86, BR-88 | BR-61, BR-65, BR-72–BR-73, BR-75–BR-77, BR-79, BR-81–BR-82, BR-84 |
| A1-Q08 | BR-89–BR-110 | — |
| A1-Q09 | BR-111–BR-143 | — |
| A1-Q10 | BR-144–BR-173 | — |
| A1-Q11 | BR-174–BR-207 | — |
| A1-Q12 | BR-208–BR-243 | — |
| A1-R10–R12 | — | BR-809 |
| A2-Q01 | BR-253, BR-256, BR-264, BR-271, BR-275 | BR-251, BR-266, BR-269–BR-270, BR-273–BR-274 |
| A2-Q02 | BR-280, BR-284, BR-288–BR-291, BR-294–BR-296, BR-298, BR-300–BR-305 | BR-276, BR-278, BR-281–BR-282, BR-285–BR-286, BR-299 |
| A2-Q03 | BR-314, BR-319, BR-321, BR-332 | BR-313, BR-315, BR-318, BR-320, BR-322, BR-334, BR-336 |
| A2-Q04 | BR-350, BR-354, BR-356, BR-362, BR-369, BR-374, BR-376 | BR-343, BR-352, BR-355, BR-363, BR-368 |
| A2-Q05 | BR-381, BR-387–BR-394, BR-402, BR-404–BR-405, BR-408–BR-414 | BR-378–BR-379, BR-383, BR-423–BR-425 |
| A2-Q06 | BR-436–BR-442, BR-447–BR-448 | BR-428, BR-444–BR-445, BR-450–BR-451 |
| A2-Q07 | — | BR-456–BR-461, BR-463 |
| A2-R01 | — | BR-815 |
| A3-Q01 | — | BR-466, BR-469–BR-471 |
| A3-Q02 | — | BR-474–BR-478 |
| A3-Q03 | — | BR-483–BR-484, BR-486–BR-487 |
| A3-Q04 | — | BR-490, BR-494, BR-497 |
| A3-Q05 | — | BR-499, BR-501, BR-503, BR-507 |
| A3-Q06 | — | BR-508–BR-510, BR-512, BR-515 |
| A3-R01–R05 | — | — |
| A3-R06–R08 | — | BR-813 |
| A4-Q01 | — | BR-523–BR-524, BR-526 |
| A4-Q02 | — | BR-527, BR-529–BR-530, BR-532 |
| A4-Q03 | — | BR-535, BR-539 |
| A4-R01–R02 | — | — |
| A5-Q01 | — | BR-543–BR-544, BR-547–BR-548 |
| A5-Q02 | — | BR-551, BR-553, BR-555 |
| A5-Q03 | — | BR-557, BR-561, BR-563 |
| A5-R01 | — | BR-564 |
| A6-Q01 | — | BR-568–BR-569 |
| A6-Q02 | — | BR-572, BR-574–BR-575 |
| A6-Q03 | — | BR-579–BR-580, BR-583–BR-585 |
| A6-R01–R03 | — | — |
| A7-Q01 | — | BR-591, BR-595 |
| A7-Q02 | — | BR-597, BR-600 |
| A7-Q03 | — | BR-603, BR-606, BR-609 |
| A7-R01–R03 | — | — |
| A8-Q01 | — | BR-613, BR-618–BR-619 |
| A8-Q02 | — | BR-620–BR-622, BR-626 |
| A8-Q03 | — | BR-627, BR-629–BR-630 |
| A8-R01–R03 | — | — |
| B1-Q01 | — | BR-637–BR-639 |
| B2-Q01 | — | BR-645–BR-647 |
| B3-Q01 | — | BR-651–BR-652 |
| B4-Q01 | — | BR-659, BR-662 |
| B5-Q01 | — | BR-666–BR-668 |
| B5-R01–R02 | — | — |
| C1-Q01 | — | BR-671, BR-673, BR-675 |
| C2-Q01 | — | BR-678–BR-681 |
| C3-Q01 | BR-685–BR-689 | — |
| C3-R01–R03 | — | — |
| D1-Q01 | — | BR-693, BR-697 |
| E1-Q01 | — | BR-699–BR-700, BR-702–BR-703 |
| E2-Q01 | — | BR-707, BR-709–BR-710, BR-713 |
| E3-Q01 | — | BR-714–BR-716, BR-718, BR-720 |
| E4-Q01 | — | BR-721, BR-723–BR-725, BR-727 |
| E4-R01–R02 | — | — |
| F1-Q01 | — | BR-730, BR-732–BR-734 |
| F2-Q01 | — | BR-736, BR-741–BR-742 |
| F3-Q01 | — | BR-744, BR-748–BR-749 |
| F4-Q01 | — | BR-752, BR-755, BR-759 |
| F4-R01–R03 | — | BR-761 |
| G1-Q01 | BR-763–BR-764, BR-766–BR-767 | BR-765, BR-768 |
| H1-Q01 | BR-769, BR-771, BR-773 | BR-770, BR-772, BR-774 |
| I1-Q01 | BR-775–BR-776 | BR-777–BR-778, BR-780–BR-781 |
| J1-Q01 | — | BR-782, BR-785–BR-788 |
| J2-Q01 | BR-792 | BR-789–BR-791, BR-793 |
| J3-Q01 | — | BR-795, BR-797–BR-798 |
