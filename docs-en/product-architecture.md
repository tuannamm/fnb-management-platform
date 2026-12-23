# Product and application architecture

> [Release scope](release-scope.md) · POS and offline processing are excluded. Business actions require connectivity. Priorities through J3-R04, A8-R09, A1-R12 and A3-R08 are confirmed. Enhance is optional. Removed items are historical only.

## PA-Q01 — App boundaries

### PA-Q01.1 — How do business users access applications?

**V1** · Central login. Check access for the selected organization and app, including direct links. Recheck access on organization switch.

**V1** · Derive app access from usable functions and enforce each action and scope server-side (BR-472). PA-Q02.2 sets the layout.

**Enhance** · Cross-app SSO (BR-378).

Hà has HR access at A and only inventory access at B. Switching to B must block saved HR links. BR-02 governs staff account creation.

```text
Business account
└── Active organization
    └── App launcher
        ├── Authorized app
        └── Another authorized app, if any
```

## PA-Q02 — Applications in V1 (confirmed)

### PA-Q02.1 — How many applications does V1 have?

**V1** · Build two web applications. Platform Admin (APP-01) serves platform staff with separate accounts (BR-272, BR-620). One business application serves every user of an organization and is divided into the work areas below. Guests use only the menu page without sign-in (BR-662). Keep the areas clearly separated in the source code.

| Work area | Main users | Candidate interface |
|---|---|---|
| Sales | Service Staff, Cashier | APP-04 |
| Preparation | Staff who make items, with either of these two roles (BR-568) | APP-05 |
| Management | Owner, Organization Admin, Brand Admin, Branch Manager, Product Manager, HR (BR-814) | APP-02, APP-07 |
| Stock | Inventory Staff, Warehouse Manager | APP-02 |
| Finance | Accountant | APP-02 |

An area grants no right. It appears when the user can use at least one function in it (BR-472). APP-06 is only the guest menu page in V1. APP-08 is Enhance.

### PA-Q02.2 — What does a user see after sign-in?

**V1** · Open the work area the user has rights to in the selected organization. Show a switcher only when there are several areas. Never show an area without a usable function, and refuse its direct links (PA-Q01.1). This settles the launcher layout left open in PA-Q01.1.

### PA-Q02.3 — Which screens come first?

**V1** · Design sales and preparation for phone and tablet first, and management, stock and finance for desktop first. Every screen stays usable on a phone. V1 has no installed mobile app.

**Enhance** · Installed mobile apps and the queue display (APP-08).

Nam holds the Cashier role at CN01 and opens the sales area directly. Lan manages CN01 and also sells, so Lan sees a switcher with sales, preparation and management.

## Open design choices

The seven interfaces in [product scope](product-scope.md) are candidates, and PA-Q02 maps them to the V1 applications. BR-814 places HR in the management area. [T1-Q01](technical-design.md) sets the technology and hosting.
