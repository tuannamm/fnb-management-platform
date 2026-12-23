# SRS · Common part

[Reading map](../README.md) · [Requirement map](traceability.md) · [BRD](../BRD.md) · [Technical design](../technical-design.md) · [Applications](../product-architecture.md)

**Status: approved by the product owner, including the values in SRS-0.9.** For internal use. Nothing has been built or tested.

## SRS-0.1 — How this set works

| Document | Answers |
|---|---|
| [BRD](../BRD.md) | Which business rules apply |
| SRS | What a user sees, enters and gets back, step by step |
| [Technical design](../technical-design.md) | How the system is built |
| [Requirement map](traceability.md) | Which part builds and tests each rule |

- The common part applies to every screen and API. Each build part 1–9 gets its own SRS, which the product owner approves with the mockups before coding starts (T1-Q04). Part 0 follows this common part and the technical design.
- The SRS refers to BR numbers and does not copy the rules. When documents disagree, the BRD comes first. An agent that finds a contradiction or a missing rule stops and asks.
- Only V1 is built. For a split BR, only the clause after **V1** counts, even when the first sentences describe more.
- Before the SRS of a part is written, the BRs of that part are cleaned: the V1 clause is stated separately, and missing acceptance scenarios are added. Numbers never change and no rule is merged or removed.

### Form of a function

| Field | Content |
|---|---|
| Code and name | SRS-5.3 · Take cash |
| Rules | BR numbers |
| Who | Role, approval option and scope |
| Before | What must already be true |
| Steps | What the user does and what the system answers |
| Fields | Type, required or not, limits |
| Errors | Each failure, its message and what stays unchanged |
| After | New states, log entries and notifications |
| Tests | Examples with real numbers |

## SRS-0.2 — Users and functions of stage 1

A role always comes with a scope (BR-471). Approval rights are options and not roles (BR-516). A person sees only functions of their roles, and the server refuses all others (BR-472).

| Function | Who | Rules |
|---|---|---|
| Create an organization and its first administrator | Platform Admin | BR-02, BR-06, BR-310 |
| Accounts, roles, options, security, receiving accounts | Organization Admin | BR-473, BR-490, BR-516, BR-702 |
| Staff records and assignments | HR | BR-475, BR-542 |
| Invitations | Organization Admin, or HR with the delegated option | BR-311, BR-487, BR-812 |
| Brand name and logo | Brand Admin | BR-550 |
| Create and activate a branch | Organization Admin, or Brand Admin with the delegated option | BR-34, BR-560 |
| Opening hours, cutoff, service modes, tables, preparation areas, pausing | Branch Manager | BR-550, BR-569, BR-583, BR-693 |
| Items, sizes, options, proposing prices | Product Manager | BR-477, BR-550 |
| Pause an item, size or option at a branch | Branch Manager | BR-502, BR-648 |
| Create orders, mark items done | Service Staff, Cashier | BR-565, BR-568 |
| Shifts, payments, receipts | Cashier | BR-565, BR-573, BR-697 |
| Approve prices | Holder of the price option | BR-553 |
| Approve cancellations, discounts, refunds, shift differences | Holder of the matching option at the branch | BR-570, BR-575, BR-587, BR-675 |
| Mark a payment as not received | Accountant, Branch Manager | BR-705 |
| Daily summary of a branch | Branch Manager | BR-585, BR-782 |
| Reports on screen | People allowed to see revenue, within scope | BR-507, BR-530, BR-782 |
| Turn on e-invoices, legal entity | Organization Admin | BR-10, BR-707 |
| Propose tax settings, correct invoices | Accountant | BR-710, BR-712 |

## SRS-0.3 — Behavior of every screen

| Code | Behavior | Rules |
|---|---|---|
| SRS-0.3.1 | The top bar shows the organization, the branch and the user. A switcher for work areas appears only when there are several | PA-Q02 |
| SRS-0.3.2 | Each list and form has five states: loading, empty with the next useful action, content, error with a retry button, and no permission | |
| SRS-0.3.3 | Functions without permission are not shown. A direct link to them gives the same answer as a record that does not exist | BR-472, BR-510 |
| SRS-0.3.4 | When someone else has changed the same record, saving is refused. The screen shows the current value, who changed it and when, and keeps what the user typed | BR-554 |
| SRS-0.3.5 | When the connection is lost, a bar stays visible with the time of the last update. Buttons that send data are blocked, and nothing is saved for later sending | BR-462, BR-582, BR-695 |
| SRS-0.3.6 | After an uncertain submission, the screen first asks the server for the result of the same identifier and only then offers to send again | BR-462, BR-676 |
| SRS-0.3.7 | An action that is hard to undo names the exact object and amount in the confirmation. The button uses a verb, such as "Refund 27,000 VND" | |
| SRS-0.3.8 | Before a session ends, a warning lets the user stay signed in within the limits. After signing in again, the user returns to the same screen when the rights still allow it | BR-458–BR-459 |
| SRS-0.3.9 | Status is never shown by color alone. Text or an icon goes with it | |
| SRS-0.3.10 | Everything works with a keyboard, and every field has a visible label | |

## SRS-0.4 — Input and display

| Kind | Rule |
|---|---|
| Money | Whole dong. Shown as `65.000đ`, with a minus sign for negative amounts. Letters and decimals are refused |
| Date and time | `23/12/2026` and `14:05` in the time zone of the organization (BR-556). A business day is named when it differs from the calendar day |
| Text | Spaces at both ends are removed. Vietnamese letters are allowed everywhere except usernames |
| Search | Ignores accents and letter case (BR-657). Encrypted phone, email and username match only in full (T1-Q02.3) |
| Phone | Entered in the usual Vietnamese form and stored in one international form. Shown masked without the right to see it (BR-509–BR-510) |
| Reason | Required where a rule asks for one. A fixed list comes first, with a free text field for "other" |
| Required fields | Marked in the label. Errors appear next to the field and are repeated in a summary when there are several |

## SRS-0.5 — Errors and messages

A message says what happened, what stayed unchanged and what to do next. It never shows technical details or whether hidden data exists. Every error has a request code that support can look up.

| Code | When | Message in the application | HTTP |
|---|---|---|---:|
| `signed_out` | The session has ended | Phiên làm việc đã hết. Hãy đăng nhập lại để tiếp tục. | 401 |
| `verify_again` | Separate verification is needed (BR-511–BR-512) | Hãy xác minh lại để tiếp tục. | 403 |
| `not_found` | The record does not exist or is outside the user's rights | Không tìm thấy nội dung này hoặc bạn không có quyền xem. | 404 |
| `not_allowed` | The user sees the record but may not do this action | Bạn không có quyền thực hiện thao tác này. | 403 |
| `invalid_input` | A field is missing or wrong | Hãy kiểm tra lại các ô được đánh dấu. | 422 |
| `changed` | The record has a newer version | Nội dung vừa được người khác thay đổi. Hãy xem lại trước khi lưu. | 409 |
| `wrong_state` | The state no longer allows the action | Không thực hiện được vì trạng thái đã thay đổi. | 409 |
| `repeated_id` | The same identifier came with different content | Yêu cầu bị trùng mã. Hãy tải lại trang và thử lại. | 409 |
| `too_many` | Too many attempts (BR-422) | Bạn đã thử quá nhiều lần. Hãy chờ rồi thử lại. | 429 |
| `read_only` | The organization is read-only (BR-597, stage 3) | Doanh nghiệp đang ở chế độ chỉ xem. | 403 |
| `system_error` | Any other failure | Có lỗi xảy ra. Thao tác chưa được xác nhận. Hãy kiểm tra lại trước khi thử lại. | 500 |

Each part adds its own messages to this table, for example the changed items when a payment is refused (BR-691).

## SRS-0.6 — Quality requirements

| Topic | Requirement | Source | Checked in part |
|---|---|---|---:|
| Speed | 95% of requests are answered within 0.5 seconds with 3,000 simulated users, without a lost or duplicate order | T1-Q01.10 | 9 |
| Live updates | The preparation list changes within 5 seconds under a normal connection | BR-695 | 4 |
| Data loss | At most 15 minutes | BR-628 | 9 |
| Recovery | Orders, payments and shifts work again within 4 hours | BR-629 | 9 |
| Backups | Continuous and daily, encrypted, kept elsewhere for 30 days, test restore every 90 days | BR-608, BR-630 | 9 |
| Isolation | No route and no query returns data of another organization | BR-04, T1-Q02.1 | 0 and all |
| Personal data | A database copy contains no readable personal value | BR-427 | 1 and all |
| Sign-in | MFA for sensitive rights, session limits by role | BR-444, BR-458, BR-813 | 1 |
| Logs | Important events are logged with the change and cannot be edited | BR-614–BR-615 | 0 and all |
| Screens | Usable at 390, 1024 and 1440 px. Main buttons on sales screens are at least 48 px high | PA-Q02.3 | all |

## SRS-0.7 — API rules

- One OpenAPI file describes every route. Each route names its permission (T1-Q01).
- The organization comes from the session and never from the request body. The branch is part of the address or body and is checked against the scope.
- Every request that changes data carries the action identifier (T1-Q02.5). Every change to an existing record carries the version that the user saw.
- Money is a whole number of dong. Time is sent in UTC, and the business day as a date.
- Lists return pages with a marker for the next page. A total appears only when the user may see all counted rows.
- Prices, totals and rights sent by the client are ignored. The server calculates them (BR-668).

## SRS-0.8 — Tests

- The name of a business test starts with its BR, for example `BR-691 payment is refused after an item is added`.
- Each function is tested for the right role, a wrong role, another branch and another organization.
- Sample data uses the café "Mây Coffee" with branches CN01 and CN02 and the people Lan, Nam and Hà. No real person, phone number or bank account is used.
- A part is finished only when every BR of that part in the [requirement map](traceability.md) names at least one passing test, and the other conditions in T1-Q04.2 are met.
- Code is written with TDD. The [test method](../tests/README.md) sets the cycle, the work of the agents and the lists of test cases.

## SRS-0.9 — Confirmed values

No BR sets these values. The product owner confirmed them.

| Code | Topic | Value |
|---|---|---|
| SRS-0.9.1 | Language of V1 | Vietnamese only, with all text kept in one place so that other languages can follow |
| SRS-0.9.2 | Browsers | The two latest major versions of Chrome, Edge and Safari on computer, Android and iPhone |
| SRS-0.9.3 | Length limits | Names up to 100 characters, notes on an item 200, reasons 200, descriptions 1,000 |
| SRS-0.9.4 | Rows for each page | 50 |
| SRS-0.9.5 | Warning before a session ends | 2 minutes |
| SRS-0.9.6 | Photos | JPG, PNG or WebP up to 5 MB, reduced by the server |
| SRS-0.9.7 | Accessibility | WCAG 2.2 level AA |
| SRS-0.9.8 | Size of part 1 | Part 1 holds 202 of the 398 rules of stage 1. It is split into 1a, sign-in and accounts, and 1b, members, invitations and roles, each with its own SRS and acceptance |
