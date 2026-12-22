# E.2 — Taxes and invoices

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [E.1](01-payments.md)

E.2 covers M21. It does not reopen prices that already include tax (BR-663), receipts (BR-697), the legal entity of a branch (BR-08–BR-12) or refunds (BR-706).

| Topic | Question | Status |
|---|---|---|
| E2-Q01 | How does V1 issue legal invoices and separate tax? | Confirmed · BR-707–BR-713 |

## Legal points checked on 2026-12-22

A lawyer or tax adviser must confirm every point below before launch.

- Decree 254/2026/ND-CP on e-invoices took effect on 2026-07-01 ([Bac Ninh Department of Justice](https://stp.bacninh.gov.vn/news/-/details/184511/toan-van-nghi-inh-so-2542026n-cp-ve-hoa-on-ien-tu-chung-tu-ien-tu-135167814)). It is reported to replace Decrees 123/2020 and 70/2025. The repeal clause itself was not read.
- Article 6.1(c) names food service and restaurants among direct sellers that use cash-register e-invoices. Article 6.1(d) covers household businesses with annual revenue above 1 billion VND ([decree text](https://lawplayer.com/vn/act/vn-congbao-469957)). It is unclear whether point (c) also applies to food households below that level.
- Article 3.4 describes a cash register as one electronic device or several devices combined by an IT solution. Whether browser software alone qualifies is unconfirmed.
- The reduction of VAT from 10% to 8% is reported to end on 2026-12-31, with no extension found so far ([Thu Vien Phap Luat](https://thuvienphapluat.vn/ma-so-thue/bai-viet/nam-2027-co-con-ap-dung-muc-thue-suat-thue-gtgt-8-nua-khong-240170.html)).
- Household food businesses are reported to pay 3% VAT and 1.5% PIT on revenue above an exemption of 1 billion VND a year ([TAF](https://taf.vn/thue-ho-kinh-doanh-2026.html)). Older sources state 500 million.

## E2-Q01 — Taxes and invoices · **V1 + Enhance**

This work belongs to build stage 1.

### E2-Q01.1 — How does V1 issue e-invoices?

**B.** Connect to one e-invoice provider. The organization signs its own contract with the provider and registers its legal entity (BR-08–BR-09), and the platform sends sales data on its behalf. Organization Admin turns the function on for each legal entity after checking the obligation with a tax adviser. When it is off, show clearly that no invoice is issued. Before launch, confirm with the provider and a tax adviser that a browser-based system qualifies under current rules.

> **V1** · One provider · **Enhance** · several providers

### E2-Q01.2 — When is an invoice created?

**B.** Create the invoice automatically when payment is confirmed, once for each paid order. Use the items, discounts and amounts recorded on the order. The receipt (BR-697) then also shows the lookup code of the invoice when it is available. A tax adviser confirms the exact time of issue, especially for guests who pay before being served.

> **V1**

### E2-Q01.3 — How are buyer details handled?

**B.** By default, issue the invoice as a sale to a consumer, with the wording the rules require. When a guest asks for a company invoice, the cashier enters the tax code, name, address and email before confirming payment. Collect only the fields the invoice needs, use them for nothing else and keep them with the invoice (BR-604).

> **V1** · Entered by the cashier · **Enhance** · buyers enter their own details

### E2-Q01.4 — How are tax rates managed?

**B.** Keep tax settings for each legal entity: the calculation method, the rate of each tax group and the start date. Assign each item, option and combo part to a tax group. Accountant proposes a setting and another person with the matching approval option approves it, except under BR-517. A new rate applies from its start date and never changes earlier invoices. The menu price stays the same when a rate changes, because it already includes tax (BR-663).

| From | Group "Food and drink" | Note |
|---|---:|---|
| 2025-07-01 | 8% | Illustration, to be verified |
| 2027-01-01 | 10% | If the reduction is not extended |

> **V1** · Dated tax settings · **Enhance** · automatic tax declarations

### E2-Q01.5 — What if the provider is unavailable?

**B.** Selling continues. Invoices wait on the server and are sent again automatically without creating duplicates (BR-676). Accountant sees a list of invoices that are waiting or refused, with the reason. Alert Accountant and Organization Admin when an invoice approaches the legal deadline. This queue is on the server and is not offline processing.

> **V1**

### E2-Q01.6 — What happens to an invoice after a refund or mistake?

**B.** Never delete an issued invoice. Create an adjustment or replacement through the provider, linked to the original invoice and to the refund or reason. An approved refund prepares the document automatically. Other corrections are requested by Accountant and approved by another person, except under BR-517. A tax adviser confirms which document each case needs.

> **V1**

### E2-Q01.7 — Does V1 support service charges and holiday surcharges?

**A.** No. The guest pays the menu prices minus any discount. A café that charges more on a holiday changes its prices in advance, for example with BR-666.

> **V1** · Menu prices only · **Enhance** · service charges and surcharges
