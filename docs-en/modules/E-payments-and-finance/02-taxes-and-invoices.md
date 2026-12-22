# E.2 — Taxes and invoices

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [E.1](01-payments.md)

E.2 covers M21. It does not reopen prices that already include tax (BR-663), receipts (BR-697), the legal entity of a branch (BR-08–BR-12) or refunds (BR-706).

| Topic | Question | Status |
|---|---|---|
| E2-Q01 | How does V1 issue legal invoices and separate tax? | Open |

## Legal points checked on 2026-12-22

A lawyer or tax adviser must confirm every point below before launch.

- Decree 254/2026/ND-CP on e-invoices took effect on 2026-07-01 ([Bac Ninh Department of Justice](https://stp.bacninh.gov.vn/news/-/details/184511/toan-van-nghi-inh-so-2542026n-cp-ve-hoa-on-ien-tu-chung-tu-ien-tu-135167814)). It is reported to replace Decrees 123/2020 and 70/2025. The repeal clause itself was not read.
- Article 6.1(c) names food service and restaurants among direct sellers that use cash-register e-invoices. Article 6.1(d) covers household businesses with annual revenue above 1 billion VND ([decree text](https://lawplayer.com/vn/act/vn-congbao-469957)). It is unclear whether point (c) also applies to food households below that level.
- Article 3.4 describes a cash register as one electronic device or several devices combined by an IT solution. Whether browser software alone qualifies is unconfirmed.
- The reduction of VAT from 10% to 8% is reported to end on 2026-12-31, with no extension found so far ([Thu Vien Phap Luat](https://thuvienphapluat.vn/ma-so-thue/bai-viet/nam-2027-co-con-ap-dung-muc-thue-suat-thue-gtgt-8-nua-khong-240170.html)).
- Household food businesses are reported to pay 3% VAT and 1.5% PIT on revenue above an exemption of 1 billion VND a year ([TAF](https://taf.vn/thue-ho-kinh-doanh-2026.html)). Older sources state 500 million.

## E2-Q01 — Taxes and invoices · Open

The options below are proposals. Nothing here is a confirmed requirement. The proposal places this work in build stage 1, because a café that must issue invoices could not otherwise use V1 for a full day.

| Code | Question | A | B | C |
|---|---|---|---|---|
| E2-Q01.1 | How does V1 issue e-invoices? | It does not, the café enters each sale again elsewhere | It connects to one e-invoice provider | The platform becomes a provider |
| E2-Q01.2 | When is an invoice created? | In one batch at month end | Automatically when payment is confirmed | Only when a guest asks |
| E2-Q01.3 | How are buyer details handled? | Always required | Sold to a consumer by default, with details entered before payment when a guest asks | Never recorded |
| E2-Q01.4 | How are tax rates managed? | Fixed in the software | A setting for each legal entity with method, rates and start date, plus a tax group for each item | Typed for each order |
| E2-Q01.5 | What if the provider is unavailable? | Selling stops | Selling continues, invoices wait on the server and are sent again, with a list and an alert | The invoice is skipped |
| E2-Q01.6 | What happens to an invoice after a refund or mistake? | It is deleted | An adjustment or replacement linked to the original is created through the provider | Nothing |
| E2-Q01.7 | Does V1 support service charges and holiday surcharges? | No | A percentage added to the bill | Rules by date and area |

**Enhance** · Several providers, service charges and surcharges, automatic tax declarations and buyer self-service.
