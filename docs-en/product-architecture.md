# Product and application architecture

> [Release scope](release-scope.md) · POS and offline processing are excluded. Business actions require connectivity. Priorities through D1-Q01 are confirmed. Enhance is optional. Removed items are historical only.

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

## Open design choices

The seven interfaces in [product scope](product-scope.md) are candidates. App boundaries, deployments and the HR permission matrix remain open.
