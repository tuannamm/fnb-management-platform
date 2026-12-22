# A.5 — Configuration and inheritance

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.5 decides how a value set once applies to many branches. It does not reopen the legal entity default (BR-11), the business-day cutoff per branch (BR-37), local hours (BR-499) or local item availability (BR-502). Detailed pricing belongs to M10 and menus to M09.

| Topic | Question | Status |
|---|---|---|
| A5-Q01 | How do lower levels follow or replace a shared value? | Open |
| A5-Q02 | Who may change a setting, when does it apply and how is it restored? | Planned |
| A5-Q03 | Which settings does V1 need and what must be ready before opening? | Planned |

## A5-Q01 — Inheritance and overrides · Open

The options below are proposals. Nothing here is a confirmed requirement.

| Code | Question | A | B | C |
|---|---|---|---|---|
| A5-Q01.1 | Which levels does V1 support? | Organization and branch | Organization, brand and branch | Also device and branch group |
| A5-Q01.2 | Which settings may have an own value at a lower level? | All of them | A fixed list by setting | Organization Admin opens or locks each one |
| A5-Q01.3 | What happens to own values when the shared value changes? | Overwritten | Kept, while other branches follow the change | Each branch is asked |
| A5-Q01.4 | How does a branch return to the shared value? | Retype the same value | A "use shared value" action that follows later changes | Not possible |
| A5-Q01.5 | What values does a new branch receive? | A copy made at creation | It follows the shared values | Empty values |
| A5-Q01.6 | How are prices set by branch? | One price for the whole brand | A brand price with an own price where needed | Each branch sets every price |
| A5-Q01.7 | How are items on sale chosen by branch? | Every branch sells the whole menu | One brand menu with a chosen set of branches per item | A separate menu per branch |

Proposed levels for A5-Q01.2:

| Setting | Shared value | Own value allowed |
|---|---|---|
| Currency, time zone | Organization | No |
| Default legal entity | Organization | No in V1 (BR-11) |
| Name, logo | Brand | No in V1 (BR-23) |
| Item price | Brand | Branch |
| Items on sale | Brand | Branch |
| Opening hours, business-day cutoff, service modes | None | Set per branch (BR-31, BR-36–BR-37) |
| MFA, session limits | Platform | No (BR-458, BR-508) |

**Enhance** · Inheritance by device or branch group, locks chosen by the organization, templates and price lists by time or channel.
