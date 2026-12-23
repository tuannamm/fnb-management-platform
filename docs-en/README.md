# F&B PRO — Start here

> [Release scope](release-scope.md) · POS and offline processing are excluded. Business actions require connectivity. Priorities through J3-R04, A8-R09, A1-R12 and A3-R08 are confirmed. Enhance is optional. Removed items are historical only.

**Part 0 is on `main`. Next: the product owner reviews the [mockup of part 1a](../mockups/part-1a/README.md).** [SRS part 1a](srs/01a-accounts-and-sign-in.md) · [Code structure](code-structure.md) · [Database design](database-design.md) · [SRS](srs/00-common.md) · [Requirement map](srs/traceability.md) · No V1 business question is open. [Technical design](technical-design.md) · [Release scope](release-scope.md) · [A.3 review](A3-review.md) · [A.1 review](A1-review.md) · [A.8 review](A8-review.md) · [Applications](product-architecture.md) · [Groups G–J review](J-review.md) · [J.3](modules/J-reporting-integrations-and-platform/03-service-plans-and-fees.md) · [J.2](modules/J-reporting-integrations-and-platform/02-notifications-integrations-and-devices.md) · [J.1](modules/J-reporting-integrations-and-platform/01-reporting.md) · [I.1](modules/I-workforce-and-chains/01-workforce-and-chain-operations.md) · [H.1](modules/H-digital-sales/01-digital-channels.md) · [Group F review](F-review.md) · [G.1](modules/G-customers-and-marketing/01-customers-and-promotions.md) · [F.4](modules/F-inventory-and-supply/04-counts-and-losses.md) · [F.3](modules/F-inventory-and-supply/03-purchases-and-replenishment.md) · [F.2](modules/F-inventory-and-supply/02-recipes-and-stock-deduction.md) · [F.1](modules/F-inventory-and-supply/01-materials.md) · [Groups D and E review](E-review.md) · [E.4](modules/E-payments-and-finance/04-payables-and-reconciliation.md) · [E.3](modules/E-payments-and-finance/03-income-and-expenses.md) · [E.2](modules/E-payments-and-finance/02-taxes-and-invoices.md) · [E.1](modules/E-payments-and-finance/01-payments.md) · [D.1](modules/D-kitchen-and-printing/01-preparation-and-printing.md) · [Group C review](C-review.md) · [C.3](modules/C-sales-and-service/03-reservations-and-specialized-sales.md) · [C.2](modules/C-sales-and-service/02-tables-and-floor-service.md) · [C.1](modules/C-sales-and-service/01-orders.md) · [Group B review](B-review.md) · [B.5](modules/B-products-and-menus/05-prices.md) · [B.4](modules/B-products-and-menus/04-menus.md) · [B.3](modules/B-products-and-menus/03-combos.md) · [B.2](modules/B-products-and-menus/02-variants-and-options.md) · [B.1](modules/B-products-and-menus/01-products.md) · [Group A summary](A-summary.md) · [A.8 review](A8-review.md) · [A.8](modules/A-organization-management/08-audit-security-and-platform.md) · [A.7 review](A7-review.md) · [A.7](modules/A-organization-management/07-lifecycle-management.md) · [A.6 review](A6-review.md) · [A.6](modules/A-organization-management/06-branch-operations.md) · [A.5 review](A5-review.md) · [A.5](modules/A-organization-management/05-configuration-and-inheritance.md) · [A.4 review](A4-review.md) · [A.4](modules/A-organization-management/04-data-ownership-and-sharing.md) · [A.3 review](A3-review.md) · [A.3](modules/A-organization-management/03-roles-and-permissions.md) · [A.2 review](A2-review.md) · [A.2](modules/A-organization-management/02-users-and-identity.md) · [A.1](modules/A-organization-management/01-business-structure.md) · [A.1 review](A1-review.md)

Human reference only. Read the [business analysis](brainstorm/full/README.md) or [confirmed decisions](brainstorm/A1-Q01-Q05.md). Agents skip both during routine work.

[Glossary and examples](glossary.md)

## First reading
0. Start with the [BRD](BRD.md) for objectives, confirmed requirements and proposed acceptance criteria.
1. Read [Product scope](product-scope.md) for the overall product, users and operating flows.
2. Use the [module index](modules/README.md) for 10 groups and 49 remaining modules.
3. Read [A.1 — Business structure and ownership](modules/A-organization-management/01-business-structure.md) for confirmed questions and answers. Follow the proposed discussion order below.

## Brainstorming map
```mermaid
mindmap
  root((F&B PRO))
    01 Foundations
      A M01–M05 Organization and administration
      B M06–M10 Products, menus and prices
    02 Order lifecycle
      C M12–M16 Sales and service
      D M17–M19 Kitchen, drinks and printing
      E M20–M24 Payments and finance
    03 Supply
      F M25–M29 Inventory and supply chain
    04 Customer experience
      G M30–M35 Customers and marketing
      H M36–M40 Digital sales and white-label
    05 Chain and platform operations
      I M41–M45 Workforce and chains
      J M46–M50 Reporting, integrations and platform
```

Read phases 01–05 in order, following A–J within them. While discussing A, consult M40, M44 and M50 for branding, franchises and platform administration.

## Group A discussion plan
- A.1 Business structure and ownership
  - A1-Q01 Accounts and organizations — confirmed · **V1**
  - A1-Q02 Tenant and organization — confirmed · **V1**
  - A1-Q03 Organizations and legal entities — confirmed · **V1 + Enhance** · A1-R10–A1-R12 confirmed (BR-809–BR-811)
  - A1-Q04 Organizations and brands — confirmed · **V1 + Enhance**
  - A1-Q05 Brands and branches — confirmed · **V1 + Enhance**
  - A1-Q06 Physical locations and branches — confirmed · **V1 + Enhance**
  - A1-Q07 Central and branch warehouses, replenishment and returns — confirmed (BR-59–BR-88) · **V1 + Enhance**
  - A1-Q08 Central kitchens and production units — confirmed (BR-89–BR-110) · **Enhance**
  - A1-Q09 Franchising — confirmed (BR-16, BR-111–BR-143) · **Enhance**
  - A1-Q10 Co-ownership and capital contributions — confirmed (BR-144–BR-173) · **Enhance**
  - A1-Q11 Ownership transfers — confirmed (BR-174–BR-207) · **Enhance**
  - A1-Q12 Resource sharing across organizations — confirmed (BR-208–BR-243) · **Enhance**
- A.2 Users and identity
  - [A2-Q01](modules/A-organization-management/02-users-and-identity.md) Account and identity model — confirmed (BR-244–BR-275) · **V1 + Enhance**
  - [A2-Q02](modules/A-organization-management/02-users-and-identity.md) User profiles — confirmed (BR-276–BR-309, BR-427 · User data encryption) · **V1 + Enhance**
  - [A2-Q03](modules/A-organization-management/02-users-and-identity.md) Account provisioning and activation — confirmed (BR-310–BR-341) · **V1 + Enhance**
  - [A2-Q04](modules/A-organization-management/02-users-and-identity.md) Organization membership — confirmed (BR-342–BR-377) · **V1 + Enhance**
  - [A2-Q05](modules/A-organization-management/02-users-and-identity.md) Login and authentication — confirmed (BR-274, BR-378–BR-426) · **V1 + Enhance + Removed**
  - [A2-Q06](modules/A-organization-management/02-users-and-identity.md) Passwords, PINs and MFA — confirmed (BR-428–BR-455) · **V1 + Enhance + Removed**
  - [A2-Q07](modules/A-organization-management/02-users-and-identity.md) Online sessions — confirmed (BR-456–BR-463) · **V1 + Enhance**
- [A.3](modules/A-organization-management/03-roles-and-permissions.md) Roles and permissions
  - A3-Q01 Role and permission model · confirmed (BR-464–BR-472) · **V1 + Enhance**
  - A3-Q02 Default role catalog · confirmed (BR-473–BR-480) · **V1 + Enhance**
  - A3-Q03 Permissions and data scope · confirmed (BR-481–BR-489) · **V1 + Enhance**
  - A3-Q04 Role assignment, revocation and conflicts · confirmed (BR-490–BR-497) · **V1 + Enhance**
  - A3-Q05 Default permission matrix · confirmed (BR-498–BR-507) · **V1 + Enhance**
  - A3-Q06 Sensitive data access and step-up authentication · confirmed (BR-508–BR-515) · **V1 + Enhance**
  - [A.3 review](A3-review.md) · A3-R01–A3-R08 confirmed (BR-516–BR-520, BR-812–BR-814) · **V1 + Enhance**
- [A.4](modules/A-organization-management/04-data-ownership-and-sharing.md) Data ownership and sharing
  - A4-Q01 Data ownership and management level · confirmed (BR-521–BR-526) · **V1 + Enhance**
  - A4-Q02 Sharing between brands and branches · confirmed (BR-527–BR-533) · **V1 + Enhance**
  - A4-Q03 Platform access and data export · confirmed (BR-534–BR-540) · **V1 + Enhance**
  - [A.4 review](A4-review.md) · A4-R01–A4-R02 confirmed (BR-541–BR-542) · **V1**
- [A.5](modules/A-organization-management/05-configuration-and-inheritance.md) Configuration and inheritance
  - A5-Q01 Inheritance and overrides · confirmed (BR-543–BR-549) · **V1 + Enhance**
  - A5-Q02 Changing settings · confirmed (BR-550–BR-556) · **V1 + Enhance**
  - A5-Q03 V1 settings and setup checklist · confirmed (BR-557–BR-563) · **V1 + Enhance**
  - [A.5 review](A5-review.md) · A5-R01 V1 sales scope confirmed (BR-564) · **V1 + Enhance**
- [A.6](modules/A-organization-management/06-branch-operations.md) Branch operations
  - A6-Q01 Sales roles and service flow · confirmed (BR-565–BR-571) · **V1 + Enhance**
  - A6-Q02 Sales shifts and cash · confirmed (BR-572–BR-578) · **V1 + Enhance**
  - A6-Q03 Branch status and interruptions · confirmed (BR-579–BR-585) · **V1 + Enhance**
  - [A.6 review](A6-review.md) · A6-R01–A6-R03 confirmed (BR-586–BR-588) · **V1**
- [A.7](modules/A-organization-management/07-lifecycle-management.md) Lifecycle management
  - A7-Q01 Closing and archiving units · confirmed (BR-589–BR-595) · **V1 + Enhance**
  - A7-Q02 Suspending and closing an organization · confirmed (BR-596–BR-602) · **V1 + Enhance**
  - A7-Q03 Data retention and deletion · confirmed (BR-603–BR-609) · **V1 + Enhance**
  - [A.7 review](A7-review.md) · A7-R01–A7-R03 confirmed (BR-610–BR-612) · **V1**
- [A.8](modules/A-organization-management/08-audit-security-and-platform.md) Audit, security and platform governance
  - A8-Q01 Audit logs · confirmed (BR-613–BR-619) · **V1 + Enhance**
  - A8-Q02 Platform staff, recovery and disputes · confirmed (BR-620–BR-626) · **V1 + Enhance**
  - A8-Q03 Incidents, backup and recovery · confirmed (BR-627–BR-633) · **V1 + Enhance**
  - [A.8 review](A8-review.md) · A8-R01–A8-R09 confirmed (BR-634–BR-636, BR-803–BR-808) · **V1**
- [Group A summary](A-summary.md)

## Discussion path for group B
- [B.1](modules/B-products-and-menus/01-products.md) Products (M06)
  - B1-Q01 Items and categories · confirmed (BR-637–BR-643) · **V1 + Enhance**
- [B.2](modules/B-products-and-menus/02-variants-and-options.md) Variants and options (M07)
  - B2-Q01 Sizes and options · confirmed (BR-644–BR-650) · **V1 + Enhance**
- [B.3](modules/B-products-and-menus/03-combos.md) Combos and set menus (M08)
  - B3-Q01 Combos · confirmed (BR-651–BR-656) · **V1 + Enhance**
- [B.4](modules/B-products-and-menus/04-menus.md) Menus (M09)
  - B4-Q01 Showing the menu · confirmed (BR-657–BR-662) · **V1 + Enhance**
- [B.5](modules/B-products-and-menus/05-prices.md) Prices (M10)
  - B5-Q01 Price rules · confirmed (BR-663–BR-668) · **V1 + Enhance**
- [Group B review](B-review.md) · B5-R01–B5-R02 confirmed (BR-669–BR-670) · **V1**

## Discussion path for group C
- [C.1](modules/C-sales-and-service/01-orders.md) Orders (M13)
  - C1-Q01 Order lifecycle · confirmed (BR-671–BR-677) · **V1 + Enhance**
- [C.2](modules/C-sales-and-service/02-tables-and-floor-service.md) Tables and floor service (M12, M15)
  - C2-Q01 Tables and floor service · confirmed (BR-678–BR-684) · **V1 + Enhance**
- [C.3](modules/C-sales-and-service/03-reservations-and-specialized-sales.md) Reservations and specialized sales (M14, M16)
  - C3-Q01 Reservations and specialized sales · confirmed (BR-685–BR-689) · **Enhance**
- [Group C review](C-review.md) · C3-R01–C3-R03 confirmed (BR-690–BR-692) · **V1**

## Discussion path for group D
- [D.1](modules/D-kitchen-and-printing/01-preparation-and-printing.md) Preparation and printing (M17–M19)
  - D1-Q01 Preparation and printing · confirmed (BR-693–BR-698) · **V1 + Enhance**

## Discussion path for group E
- [E.1](modules/E-payments-and-finance/01-payments.md) Payments (M20)
  - E1-Q01 Payments · confirmed (BR-699–BR-706) · **V1 + Enhance**
- [E.2](modules/E-payments-and-finance/02-taxes-and-invoices.md) Taxes and invoices (M21)
  - E2-Q01 Taxes and invoices · confirmed (BR-707–BR-713) · **V1 + Enhance**
- [E.3](modules/E-payments-and-finance/03-income-and-expenses.md) Income and expenses (M23)
  - E3-Q01 Income and expenses · confirmed (BR-714–BR-720) · **V1 + Enhance**
- [E.4](modules/E-payments-and-finance/04-payables-and-reconciliation.md) Payables and reconciliation (M24)
  - E4-Q01 Payables and reconciliation · confirmed (BR-721–BR-727) · **V1 + Enhance**
- M22 Register shifts · confirmed in A6-Q02 (BR-572–BR-578)
- [Groups D and E review](E-review.md) · E4-R01–E4-R02 confirmed (BR-728–BR-729) · **V1**

## Discussion path for group F
- [F.1](modules/F-inventory-and-supply/01-materials.md) Materials (M25)
  - F1-Q01 Materials · confirmed (BR-730–BR-735) · **V1 + Enhance**
- [F.2](modules/F-inventory-and-supply/02-recipes-and-stock-deduction.md) Recipes and stock deduction (M26, M27)
  - F2-Q01 Recipes and stock deduction · confirmed (BR-736–BR-743) · **V1 + Enhance**
- [F.3](modules/F-inventory-and-supply/03-purchases-and-replenishment.md) Purchases and replenishment (M27, M28)
  - F3-Q01 Purchases and replenishment · confirmed (BR-744–BR-751) · **V1 + Enhance**
- [F.4](modules/F-inventory-and-supply/04-counts-and-losses.md) Counts and losses (M27)
  - F4-Q01 Counts and losses · confirmed (BR-752–BR-759) · **V1 + Enhance**
- M29 Production and central kitchens · confirmed in A1-Q08 (BR-89–BR-110) · **Enhance**
- [Group F review](F-review.md) · F4-R01–F4-R03 confirmed (BR-760–BR-762) · **V1 + Enhance**

## Discussion path for group G
- [G.1](modules/G-customers-and-marketing/01-customers-and-promotions.md) Customers, points, promotions, prepaid cards, messages and reviews (M30–M35)
  - G1-Q01 Group G in V1 · confirmed (BR-763–BR-768) · **V1 + Enhance**

## Discussion path for group H
- [H.1](modules/H-digital-sales/01-digital-channels.md) QR ordering, website, delivery, customer app and brand appearance (M36–M40)
  - H1-Q01 Group H in V1 · confirmed (BR-769–BR-774) · **V1 + Enhance**

## Discussion path for group I
- [I.1](modules/I-workforce-and-chains/01-workforce-and-chain-operations.md) Schedules, attendance, payroll, chain operations and equipment (M41–M45)
  - I1-Q01 Group I in V1 · confirmed (BR-775–BR-781) · **V1 + Enhance**

## Discussion path for group J
- [J.1](modules/J-reporting-integrations-and-platform/01-reporting.md) Operational reporting (M46)
  - J1-Q01 Operational reporting · confirmed (BR-782–BR-788) · **V1 + Enhance**
- [J.2](modules/J-reporting-integrations-and-platform/02-notifications-integrations-and-devices.md) Notifications, integrations and devices (M47–M49)
  - J2-Q01 Notifications, integrations and devices in V1 · confirmed (BR-789–BR-793) · **V1 + Enhance**
- [J.3](modules/J-reporting-integrations-and-platform/03-service-plans-and-fees.md) Service plans and fees (M50)
  - J3-Q01 Service plans and fees in V1 · confirmed (BR-794–BR-798) · **V1 + Enhance**
- [Groups G–J review](J-review.md) · J3-R01–J3-R04 confirmed (BR-799–BR-802) · **V1**

[Applications](product-architecture.md) · PA-Q02 Applications in V1 · confirmed · **V1 + Enhance**

[Technical design](technical-design.md) · T1-Q01 Technology for stage 1 · confirmed · T1-Q02 Data protection and permissions · confirmed · T1-Q03 Data model for selling · confirmed · T1-Q04 Building stage 1 · confirmed

[SRS](srs/00-common.md) · Common part · approved · [Requirement map](srs/traceability.md) · one SRS for each build part follows

Approved · [SRS part 1a](srs/01a-accounts-and-sign-in.md) · [Code structure](code-structure.md) · [Database design](database-design.md)

[Test method](tests/README.md) · TDD confirmed · [Part 0](tests/part-0.md) and [part 1a](tests/part-1a.md) test cases · drafts for review
