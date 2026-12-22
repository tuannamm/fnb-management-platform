# Product and application architecture

> [Release scope](release-scope.md) · POS and offline processing are excluded. Business actions require connectivity. Priorities through J3-R04 are confirmed. Enhance is optional. Removed items are historical only.

## PA-Q01 — App boundaries

### PA-Q01.1 — How do business users access applications?

**V1** · Central login. Check access for the selected organization and app, including direct links. Recheck access on organization switch.

**V1** · Derive app access from usable functions and enforce each action and scope server-side (BR-472). The launcher layout is open.

**Enhance** · Cross-app SSO (BR-378).

Hà has HR access at A and only inventory access at B. Switching to B must block saved HR links. BR-02 governs staff account creation.

```text
Business account
└── Active organization
    └── App launcher
        ├── Authorized app
        └── Another authorized app, if any
```

## PA-Q02 — Applications in V1 · Open

The options below are proposals. Nothing here is a confirmed requirement.

| Code | Question | A | B | C |
|---|---|---|---|---|
| PA-Q02.1 | How many applications does V1 have? | One for each interface in the product scope | Two web applications, Platform Admin and one application for businesses, plus the guest menu page without sign-in | One application for everyone |
| PA-Q02.2 | What does a user see after sign-in? | Always a launcher | The work area the user has rights to, with a switcher when there are several | The same dashboard for everyone |
| PA-Q02.3 | Which screens come first? | Desktop only | Phone and tablet for sales and preparation, desktop for management, and every screen usable on a phone | Native mobile apps |

With option B of PA-Q02.1, the areas of the business application are sales, preparation, management, stock and finance. The interfaces APP-02, APP-04, APP-05 and APP-07 become areas or views of it. APP-06 is only the guest menu page in V1, and APP-08 is Enhance.

## Open design choices

The seven interfaces in [product scope](product-scope.md) are candidates. App boundaries, deployments and the HR permission matrix remain open.
