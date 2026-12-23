# J.2 — Notifications, integrations and devices (M47–M49)

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [J.1](01-reporting.md) · [J.3](03-service-plans-and-fees.md)

J.2 does not reopen security alerts to administrators (BR-619), e-invoices through one provider (BR-707), printing from the browser (BR-697) or manual entry of platform orders (BR-770). Offline synchronization stays removed.

| Topic | Question | Status |
|---|---|---|
| J2-Q01 | Which notifications, integrations and device rules does V1 need? | Confirmed · BR-789–BR-793 |

## J2-Q01 — Notifications, integrations and devices in V1 · **V1 + Enhance**

### J2-Q01.1 — Where do business notifications appear?

**B.** Show business notifications in one list inside the application, limited to the user's rights and scope. Opening a notification leads to the original transaction and grants no extra right. Account, security and service messages keep the channels already confirmed, such as BR-541, BR-619 and BR-631. V1 sends no business notification by email, SMS, Zalo or push.

> **V1** · List inside the application · **Enhance** · browser push first, then SMS and Zalo

### J2-Q01.2 — Which events send a notification?

**B.** Send the fixed notifications below only to people who can act on the event at that branch. Notices already set by other rules stay. Remove the notification from the pending ones when somebody has handled the event.

| Event | Recipient |
|---|---|
| A cancellation, discount or refund waits for approval | Holders of that approval option at the branch (BR-516) |
| The kitchen cannot make an item (BR-696) | Sales staff at the branch |
| The branch is still paused after the expected reopening time (BR-583) | Branch Manager |
| A shift is still open after the business-day cutoff | Cashier of the shift and Branch Manager |
| A shift difference waits for review (BR-575) | Holders of the shift difference option at the branch |

> **V1** · Fixed list · **Enhance** · events and recipients chosen by the organization

### J2-Q01.3 — Which outside services does V1 connect to?

**B.** Connect to the e-invoice provider only (BR-707). Payments, delivery platforms and accounting stay manual or use CSV files (BR-699, BR-770, BR-727). BR-815 adds an email sending service for account, security and service messages.

> **V1** · E-invoice provider · **Enhance** · payment, delivery and accounting connections

### J2-Q01.4 — Does V1 have a public API for other software?

**B.** No. V1 offers no public API or webhook. Other software uses the CSV files in BR-727.

> **Enhance**

### J2-Q01.5 — Must devices be registered?

**B.** No. Any device with a supported browser works after sign-in, with the session rules in A2-Q07. V1 keeps no device list and does not monitor printers. Technical design lists the supported browsers.

> **V1** · Any supported browser · **Enhance** · device registration and monitoring
