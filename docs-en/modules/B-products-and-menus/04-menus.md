# B.4 — Menus

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [B.1](01-products.md) · [B.3](03-combos.md)

B.4 covers M09. It does not reopen one menu per brand and items chosen by branch (BR-549), categories (BR-640), item states (BR-641) or changes that apply at once (BR-551). Several menus by channel or area remain Enhance.

| Topic | Question | Status |
|---|---|---|
| B4-Q01 | How do staff and guests see and use the menu? | Confirmed · BR-657–BR-662 |

## B4-Q01 — Showing the menu · **V1 + Enhance**

This work belongs to build stage 1, except the guest page in BR-662, which belongs to stage 2.

### B4-Q01.1 — How do staff find an item?

**B.** Staff browse by category or search by name or code. Search ignores accents and letter case. It covers items and combos sold at the branch, including paused ones.

> **V1**

### B4-Q01.2 — Who decides the display order?

**B.** Product Manager with brand scope sets the order of categories and items once for the brand. Every branch shows the same order. A new item appears last in its category until somebody moves it.

> **V1**

### B4-Q01.3 — Can an item be limited to certain hours?

**A.** V1 has no selling hours for items. Branch Manager pauses and resumes an item by hand under BR-502. A paused item stays paused until somebody resumes it, including on the next day.

> **V1** · Pausing by hand · **Enhance** · weekly selling hours for each item

### B4-Q01.4 — How are items that cannot be ordered shown?

**B.** Show or hide each item as listed below. Branch Manager may give a short reason when pausing. The server applies the same rule when an order is sent, so an item paused in the meantime is refused with its name.

| Situation | Ordering screen |
|---|---|
| Can be ordered | Normal |
| Paused at the branch | Greyed, with the reason if given |
| No approved price | Hidden from staff and reported to Product Manager |
| Not sold at the branch | Hidden |
| Draft or discontinued | Hidden |

> **V1**

### B4-Q01.5 — Which branches sell a new item?

**B.** By default an item or combo is sold at every branch of its brand, including branches created later. Product Manager records the branches that do not sell it. Changing this list applies at once under BR-551. This follows the shared-value rule in BR-547.

> **V1**

### B4-Q01.6 — Do guests see a menu in V1?

**B.** Offer a read-only page for each branch, opened by a link or QR code without sign-in. It shows names, photos, descriptions, prices at that branch, paused items and declared allergens. BR-772 adds branch details. It takes no orders and contains only L1 data (BR-510). The page is off until Product Manager turns it on for a branch. This work belongs to build stage 2.

> **V1** · Read-only branch menu · **Enhance** · menus by channel or area, several languages, printed designs and self-ordering
