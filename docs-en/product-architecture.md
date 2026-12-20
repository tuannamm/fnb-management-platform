# Product and application architecture

## PA-Q01 — App boundaries

### PA-Q01.1 — How do business users access applications?

**Confirmed · BR-310.** Use one business account and one sign-in to access authorized apps in the selected organization. Show only permitted apps in the launcher and enforce the same limits on direct links. Reevaluate access when switching organizations.

Hà has HR access at A and only POS access at B. After switching to B, a saved HR link cannot open HR under B. BR-02 still governs staff account creation.

```text
Business account
└── Active organization
    └── App launcher
        ├── Authorized app
        └── Another authorized app, if any
```

## Open design choices

App boundaries, the app inventory and the HR permission matrix are open. The eight interfaces in [product scope](product-scope.md) are a draft. No separate deployment per app is implied. Resume A2-Q03 after the architecture discussion.
