# J.2 — Notifications, integrations and devices (M47–M49)

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [J.1](01-reporting.md)

J.2 does not reopen security alerts to administrators (BR-619), e-invoices through one provider (BR-707), printing from the browser (BR-697) or manual entry of platform orders (BR-770). Offline synchronization stays removed.

## J2-Q01 — Notifications, integrations and devices in V1 · Open

The options below are proposals. Nothing here is a confirmed requirement.

| Code | Question | A | B | C |
|---|---|---|---|---|
| J2-Q01.1 | Where do business notifications appear? | Only on the screen of each function | In a notification list inside the application, while email stays for account, security and service matters | Also through SMS, Zalo and push |
| J2-Q01.2 | Which events send a notification? | Only those already confirmed | A fixed list, sent only to people who can act on the event | Events and recipients chosen by each organization |
| J2-Q01.3 | Which outside services does V1 connect to? | None | Only the e-invoice provider, with everything else by hand or CSV | Also payments, delivery and accounting |
| J2-Q01.4 | Does V1 have a public API for other software? | Yes, read only | No, use the CSV files in BR-727 | Yes, read and write, with webhooks |
| J2-Q01.5 | Must devices be registered? | Yes, every device | No, any device with a supported browser works after sign-in | Only kitchen screens and shared devices |

**Enhance** · Messages outside the application, custom rules, payment, delivery and accounting connections, a public API and device management.
