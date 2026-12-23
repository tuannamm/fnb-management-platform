# Group A summary · Organization and administration

[Reading map](README.md) · [BRD](BRD.md) · [Release scope](release-scope.md) · [Glossary](glossary.md)

Group A is recorded in 8 parts and 649 decisions. Of these, 401 include V1 work. This summary adds no requirements. The BRD holds the exact rules. No software has been built or tested.

## Decisions by part

| Part | BRD | V1 only | Enhance only | Split | Removed | Total | Review |
|---|---|---:|---:|---:|---:|---:|---|
| A.1 · Business structure | BR-01–BR-243, BR-809–BR-811 | 39 | 177 | 30 | 0 | 246 | [A.1](A1-review.md) |
| A.2 · Users and identity | BR-244–BR-463, BR-815 | 106 | 60 | 44 | 11 | 221 | [A.2](A2-review.md) |
| A.3 · Roles and permissions | BR-464–BR-520, BR-812–BR-814 | 34 | 0 | 26 | 0 | 60 | [A.3](A3-review.md) |
| A.4 · Data ownership and sharing | BR-521–BR-542 | 13 | 0 | 9 | 0 | 22 | [A.4](A4-review.md) |
| A.5 · Configuration and inheritance | BR-543–BR-564 | 11 | 0 | 11 | 0 | 22 | [A.5](A5-review.md) |
| A.6 · Branch operations | BR-565–BR-588 | 14 | 0 | 10 | 0 | 24 | [A.6](A6-review.md) |
| A.7 · Lifecycle management | BR-589–BR-612 | 17 | 0 | 7 | 0 | 24 | [A.7](A7-review.md) |
| A.8 · Audit, security and platform | BR-613–BR-636, BR-803–BR-808 | 20 | 0 | 10 | 0 | 30 | [A.8](A8-review.md) |
| Total | BR-01–BR-636, BR-803–BR-815 | 254 | 237 | 147 | 11 | 649 | |

## What V1 can do

```text
Platform creates an organization → administrator signs in with MFA → guided setup
    → brand, menu and prices → branch activated → staff invited with scoped roles
    → cashier opens a shift → staff take orders → payment is confirmed by hand
    → shift closes with a cash count → daily summary
    → branch requests supplies → warehouse dispatches → branch receives
```

## Main principles

| Principle | Where |
|---|---|
| Each organization is isolated and owns its data | BR-04, BR-521 |
| A role always comes with a scope, and different roles never widen each other | BR-471 |
| Holding a permission, proving identity and being approved by another person are three separate checks | BR-508, BR-511, BR-516 |
| Nobody approves their own request, except in a one-person organization, where it is marked | BR-517 |
| Personal data is encrypted, and the server returns only permitted values | BR-427, BR-510 |
| Shared values are followed, not copied | BR-543–BR-549 |
| Selling needs a connection. Paper orders are entered later with a clear mark | BR-564, BR-582 |
| History is never rewritten | BR-552, BR-614 |

## Outside V1

- Production units, franchising, capital contributions, ownership transfer and sharing between organizations (A1-Q08–A1-Q12).
- Customer self-ordering, payment gateways, delivery, kitchen displays and printing.
- Custom roles, configurable approval chains, scheduled changes and anomaly detection.
- The dedicated POS app and offline processing are removed from the product.

## Conditions before launch

| Condition | Source |
|---|---|
| At least two eligible platform staff and an on-call rota | BR-620, BR-627 |
| Legal review of retention periods, deletion requests, leak notices and personal data duties | BR-603, BR-606, BR-616, BR-632 |
| Service terms covering suspension, closing, export and data use | BR-540, BR-597, BR-600, BR-607, BR-612 |
| Technical confirmation of the 15-minute and 4-hour targets, with one successful test restore | BR-628–BR-630 |
| Tax and e-invoice rules confirmed by a tax adviser and the provider, including whether a browser-based system qualifies | BR-707–BR-712 |

## Questions passed to other groups

| Group | Question |
|---|---|
| B · M06–M10 | Price structure, items without an approved price, options and combos |
| C · M12–M13 | Discounts, free items, changing sent items, splitting and merging orders |
| E · M20–M24 | Partial refunds, wrong payment method, transfers not received, accounting period locks, export fields |
| F · M25–M29 | When stock is deducted, conflicting sources, approval thresholds, stock effect of cancelled items |
| J · M46, M50 | Report list with data classes, service plans and fees |
| Every module | Approval options, sensitive actions, duplicate submissions, record level, logged events and retention |

## Status

Every topic in group A is confirmed. Cases R04–R09 in the [A.1 review](A1-review.md) stay open because they depend on later groups or Enhance work. A8-R01–A8-R03 are confirmed in BR-634–BR-636, and BR-636 sets the V1 build stages. The conditions before launch and the questions above still need work.

Next group: [B — Products, menus and prices](modules/B-products-and-menus/01-products.md). Orders, shifts and stock all depend on items and prices.
