# F&B PRO — Business Requirements Document (BRD)
**Draft 0.1.** [Reading map](README.md) · [Decision record](modules/A-organization-management/01-business-structure.md)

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
Business users cannot self-register. Platform Admin creates only Organization Admin accounts for businesses. Each Organization Admin creates staff accounts within their organization.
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

## 4. Open decisions and risks
- A1-Q03. How should organizations relate to legal entities and invoice issuers? A business type alone does not settle this relationship.
- A.3. Define whether Organization Admin and Owner coincide and who grants ownership. Treating these roles as equivalent prematurely could grant unintended access.
- A1-Q12. Define who may authorize sharing, what may be shared and how access is revoked. Until then, keep data separate.
