# Product and application architecture

> [Release scope](release-scope.md) · POS and offline processing are excluded. Business actions require connectivity. V1 and Enhance are proposed priorities. Removed items are historical only.

## PA-Q01 — App boundaries

### PA-Q01.1 — How do business users access applications?

**Proposal.** Use one business account and one sign-in to access authorized apps in the selected organization. Show only permitted apps in the launcher and enforce the same limits on direct links. Reevaluate access when switching organizations.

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
