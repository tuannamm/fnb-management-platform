# Database design · Build stage 1

[Technical design](technical-design.md) · [Code structure](code-structure.md) · [SRS part 1a](srs/01a-accounts-and-sign-in.md)

**Status: approved by the product owner (T1-Q06).** The map covers all of stage 1. Columns are listed for the foundation and part 1a. Each later part adds its columns together with its SRS. The foundation tables exist on the branch of part 0.

## Rules for every table

| Topic | Rule |
|---|---|
| Place | One PostgreSQL schema for each server module, such as `identity` or `orders` |
| Key | `id`, a UUID version 7 (T1-Q03.6) |
| Organization | Business tables have `organization_id`. Row-level security is on and also applies to the table owner. Indexes start with this column |
| Links | A link between business tables contains the organization: `(organization_id, order_id)`. A row can therefore never point to another organization, even by mistake |
| Time | `created_at` and other times in UTC. The business day is a `date` (T1-Q03.7) |
| Version | Rows that people edit have `version`, which rises with each change (BR-554) |
| Money | `bigint`, whole dong |
| State | Text with a fixed list checked by the database |
| Personal data | `*_enc` holds the encrypted value with its key version. `*_fp` holds the keyed fingerprint for exact lookup |
| Deleting | Business rows are ended or archived. Only scheduled deletion removes them |
| Changes | Numbered SQL files. A released file is never edited. A column is removed only after no code uses it |

## Map of stage 1

```text
identity ── accounts ─┬─ contacts
                      ├─ totp, passkeys, recovery codes
                      └─ sessions
                            │
tenancy ─── organizations ──┼── owner contacts
                │           │
members ─── memberships ────┘── employees ── assignments
                │
                ├── invitations
                └── role assignments ── options

venues ──── brands ── branches ── hours, tables, areas
                │         │
catalog ─── items ── sizes ── prices (brand, branch)
                │
orders ──── orders ── order lines ── chosen options
                │  └── history
payments ── payments ── parts ── refunds, corrections
                └── shifts ── cash movements, counts
invoices ── legal entity, tax settings, invoices
core ────── log entries, action results
```

| Schema | Tables | Part |
|---|---|---|
| `core` | `log_entries`, `action_results` | 0 |
| `identity` | `accounts`, `contacts`, `totp_devices`, `passkeys`, `recovery_codes`, `sessions`, `one_time_codes`, `verifications`, `failed_attempts`, `recovery_requests` | 1a |
| `tenancy` | `organizations`, `owner_contacts`, `platform_role_requests`, `platform_roles` | 1a |
| `members` | `memberships`, `invitations`, `role_assignments` in 1a, then `employees`, `unit_assignments`, `assignment_options` | 1a, 1b |
| `notify` | `messages` in 1a, then `notifications` | 1a, 6 |
| `venues` | `brands`, `branches`, `opening_hours`, `branch_pauses`, `tables`, `preparation_areas` | 2 |
| `catalog` | `categories`, `items`, `sizes`, `option_groups`, `options`, `item_option_groups`, `prices`, `branch_items` | 3 |
| `orders` | `orders`, `order_lines`, `order_line_options`, `order_history`, `daily_counters` | 4 |
| `payments` | `shifts`, `cash_movements`, `shift_calculations`, `payments`, `payment_parts`, `refunds`, `corrections`, `receiving_accounts`, `approval_requests` | 5, 6 |
| `invoices` | `legal_entities`, `tax_settings`, `invoices`, `invoice_attempts` | 8 |

Reports have no tables of their own.

## Foundation

### `core.log_entries`

| Column | Type | Note |
|---|---|---|
| `id`, `at` | uuid, time | |
| `organization_id` | uuid, may be empty | Empty for platform events |
| `actor_account_id`, `actor_role`, `scope` | uuid, text, text | The role that was used (BR-515) |
| `permission` | text | The permission that was asked for |
| `event`, `object_type`, `object_id` | text, text, uuid | Fixed event list (BR-615) |
| `result`, `reason` | text | Allowed, refused or failed |
| `old_values`, `new_values` | jsonb | Masked values only (BR-617) |
| `request_id` | text | Shown to the user with an error |

The application account may add and read. It may neither change nor delete.

### `core.action_results`

| Column | Type | Note |
|---|---|---|
| `scope_id`, `action_id` | uuid, uuid | Unique together. The scope is the organization, or the account outside an organization |
| `content_hash` | bytes | Covers the person, the operation and the content. A difference with the same identifier is refused |
| `status`, `record_id` | smallint, uuid | The first result. A repeat reads the record again with the current rights, so no personal value is stored here |
| `created_at` | time | Kept for 7 days |

## Part 1a

### `identity.accounts`

| Column | Type | Note |
|---|---|---|
| `id` | uuid | Never changes (BR-250) |
| `kind` | text | `business` or `platform` (BR-272) |
| `state` | text | `invited`, `active`, `locked`, `closed` |
| `username_enc`, `username_fp` | bytes | Fingerprint unique for all accounts (BR-255) |
| `full_name_enc`, `display_name_enc` | bytes | BR-281 |
| `password_hash`, `password_changed_at`, `must_change_password` | text, time, boolean | Argon2id. Empty for platform accounts |
| `last_organization_id` | uuid | BR-396 |
| `version`, `created_at` | integer, time | |

### `identity.contacts`

| Column | Type | Note |
|---|---|---|
| `account_id`, `kind` | uuid, text | `phone` or `email` |
| `value_enc`, `value_fp` | bytes | Fingerprint of an email unique for business accounts |
| `verified_at`, `use_for_sign_in`, `use_for_recovery` | time, boolean, boolean | Separate purposes (BR-287). In V1 all three stay empty or false, except recovery for the email (BR-815) |
| `ended_at` | time | Old values stay in the history |

One email belongs to one business account at a time, although it is not verified in V1 (BR-815). The database keeps this unique (BR-254).

### Sign-in methods

| Table | Main columns |
|---|---|
| `identity.totp_devices` | `account_id`, `secret_enc`, `confirmed_at`, `last_used_step`, `ended_at` |
| `identity.passkeys` | `account_id`, `credential_id`, `public_key`, `sign_count`, `name`, `ended_at` |
| `identity.recovery_codes` | `account_id`, `set_id`, `code_hash`, `used_at`, `replaced_at` |
| `identity.one_time_codes` | `purpose`, `account_id` or `invitation_id`, `target_fp`, `code_hash`, `expires_at`, `tries_left`, `used_at` |
| `identity.failed_attempts` | `identifier_fp`, `source_fp`, `at`, `kind` |

### `identity.sessions`

| Column | Type | Note |
|---|---|---|
| `id`, `account_id` | uuid | |
| `token_hash` | bytes | The value in the browser is never stored |
| `organization_id` | uuid, may be empty | The organization in use |
| `signed_in_at`, `last_active_at`, `mfa_at` | time | Limits in BR-458 |
| `device_label_enc` | bytes | For the notice about a new device |
| `ended_at`, `end_reason` | time, text | Sign-out, limit, revoked |

`identity.verifications` stores one separate verification: session, organization, scope, group of actions, fingerprint of the exact content, time and use (BR-511–BR-512). `identity.recovery_requests` stores who asked, checked and approved, the kind of proof, the end of the 24 hours, an objection and the result (BR-626).

### `tenancy`

| Table | Main columns |
|---|---|
| `tenancy.organizations` | `id`, `code`, `name`, `business_type`, `state`, `currency`, `time_zone`, `version`, `created_at` |
| `tenancy.owner_contacts` | `organization_id`, `name_enc`, `phone_enc`, `phone_fp`, `email_enc`, `email_fp`, `verified_at`, `ended_at` |
| `tenancy.platform_role_requests` | `account_id`, `role`, `action`, `requested_by`, `decided_by`, `decision`, `reason`, `decided_at` |
| `tenancy.platform_roles` | `account_id`, `role`, `request_id`, `ended_at` |

The database refuses a request whose `requested_by` equals `decided_by` (BR-620).

### `members` needed in part 1a

| Table | Main columns |
|---|---|
| `members.memberships` | `organization_id`, `account_id`, `state`, `joined_at`, `ended_at`. One current row for each pair |
| `members.invitations` | `organization_id`, `membership_id`, `account_id`, `name_enc`, `phone_enc`, `phone_fp`, `email_enc`, `email_fp`, `token_hash`, `state`, `expires_at`, `sent_count`, `delivery_note`, `invited_by`, `replaces_id` |
| `members.role_assignments` | `organization_id`, `membership_id`, `role`, `scope_kind`, `scope_id`, `state`, `starts_at`, `ends_at`, `granted_by`, `request_id` |

`notify.messages` stores purpose, encrypted recipient, state, tries and time of each email. It never stores the code.

### Tables without an organization

Accounts, contacts, sign-in methods and sessions belong to the platform. Their row-level security depends on the signed-in account. The sign-in itself uses a few fixed database functions that return only what the check needs.

## T1-Q06 — Confirmed as option B

| Code | Question | A | B | C |
|---|---|---|---|---|
| T1-Q06.1 | How are tables grouped? | All in one schema | One schema for each server module | One database for each module |
| T1-Q06.2 | How do links protect organizations? | A link by `id` only | A link by organization and `id` together | No links, only code |
| T1-Q06.3 | When are columns of later parts designed? | All now | The map now, columns together with the SRS of each part | Only when coding |
| T1-Q06.4 | How are database changes made? | By hand on the server | Numbered SQL files run by goose, first on test data and with a backup before production | Generated from Go code |
