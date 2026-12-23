# Thiết kế cơ sở dữ liệu · Đợt 1

[Thiết kế kỹ thuật](technical-design.md) · [Cấu trúc mã nguồn](code-structure.md) · [SRS phần 1a](srs/01a-accounts-and-sign-in.md)

**Trạng thái: chủ sản phẩm đã duyệt (T1-Q06).** Bản đồ bao gồm toàn bộ đợt 1. Các cột được liệt kê cho phần nền móng và phần 1a. Mỗi phần sau bổ sung cột cùng lúc với SRS của phần đó. Các bảng nền móng đã có trên nhánh của phần 0.

## Quy tắc cho mọi bảng

| Chủ đề | Quy tắc |
|---|---|
| Vị trí | Mỗi module máy chủ một schema PostgreSQL, ví dụ `identity` hoặc `orders` |
| Khóa | `id`, là UUID phiên bản 7 (T1-Q03.6) |
| Doanh nghiệp | Bảng nghiệp vụ có `organization_id`. Phân quyền theo dòng luôn bật và áp dụng cả với chủ sở hữu bảng. Chỉ mục bắt đầu bằng cột này |
| Liên kết | Liên kết giữa các bảng nghiệp vụ có cả doanh nghiệp: `(organization_id, order_id)`. Nhờ vậy một dòng không bao giờ trỏ sang doanh nghiệp khác, kể cả do nhầm lẫn |
| Thời gian | `created_at` và các thời điểm khác theo UTC. Ngày kinh doanh là kiểu `date` (T1-Q03.7) |
| Phiên bản | Dòng do người dùng sửa có `version`, tăng sau mỗi lần sửa (BR-554) |
| Tiền | `bigint`, số nguyên đồng |
| Trạng thái | Chữ theo danh sách cố định, được cơ sở dữ liệu kiểm tra |
| Dữ liệu cá nhân | `*_enc` chứa giá trị đã mã hóa kèm phiên bản khóa. `*_fp` chứa dấu vân tay tạo bằng khóa để tra chính xác |
| Xóa | Dòng nghiệp vụ được kết thúc hoặc lưu trữ. Chỉ việc xóa theo lịch mới gỡ bỏ |
| Thay đổi | File SQL có đánh số. Không sửa file đã phát hành. Chỉ bỏ một cột khi không còn mã nào dùng |

## Bản đồ đợt 1

```text
identity ── tài khoản ─┬─ liên hệ
                       ├─ totp, passkey, mã khôi phục
                       └─ phiên
                            │
tenancy ─── doanh nghiệp ───┼── đầu mối chủ sở hữu
                │           │
members ─── thành viên ─────┘── nhân viên ── phân công
                │
                ├── lời mời
                └── vai trò được cấp ── tùy chọn

venues ──── thương hiệu ── chi nhánh ── giờ, bàn, khu
                │              │
catalog ─── món ── size ── giá (thương hiệu, chi nhánh)
                │
orders ──── đơn ── dòng món ── tùy chọn đã chọn
                │  └── lịch sử
payments ── thanh toán ── phần thanh toán ── hoàn, sửa sai
                └── ca ── tiền ra vào, số đếm
invoices ── chủ thể pháp lý, thiết lập thuế, hóa đơn
core ────── nhật ký, kết quả thao tác
```

| Schema | Bảng | Phần |
|---|---|---|
| `core` | `log_entries`, `action_results` | 0 |
| `identity` | `accounts`, `contacts`, `totp_devices`, `passkeys`, `recovery_codes`, `sessions`, `one_time_codes`, `verifications`, `failed_attempts`, `recovery_requests` | 1a |
| `tenancy` | `organizations`, `owner_contacts`, `platform_role_requests`, `platform_roles` | 1a |
| `members` | `memberships`, `invitations`, `role_assignments` ở 1a, sau đó `employees`, `unit_assignments`, `assignment_options` | 1a, 1b |
| `notify` | `messages` ở 1a, sau đó `notifications` | 1a, 6 |
| `venues` | `brands`, `branches`, `opening_hours`, `branch_pauses`, `tables`, `preparation_areas` | 2 |
| `catalog` | `categories`, `items`, `sizes`, `option_groups`, `options`, `item_option_groups`, `prices`, `branch_items` | 3 |
| `orders` | `orders`, `order_lines`, `order_line_options`, `order_history`, `daily_counters` | 4 |
| `payments` | `shifts`, `cash_movements`, `shift_calculations`, `payments`, `payment_parts`, `refunds`, `corrections`, `receiving_accounts`, `approval_requests` | 5, 6 |
| `invoices` | `legal_entities`, `tax_settings`, `invoices`, `invoice_attempts` | 8 |

Báo cáo không có bảng riêng.

## Nền móng

### `core.log_entries`

| Cột | Kiểu | Ghi chú |
|---|---|---|
| `id`, `at` | uuid, thời gian | |
| `organization_id` | uuid, có thể trống | Trống với sự kiện của nền tảng |
| `actor_account_id`, `actor_role`, `scope` | uuid, chữ, chữ | Vai trò đã dùng (BR-515) |
| `permission` | chữ | Quyền được yêu cầu |
| `event`, `object_type`, `object_id` | chữ, chữ, uuid | Danh sách sự kiện cố định (BR-615) |
| `result`, `reason` | chữ | Được phép, bị từ chối hoặc thất bại |
| `old_values`, `new_values` | jsonb | Chỉ giá trị đã che (BR-617) |
| `request_id` | chữ | Hiện cho người dùng khi có lỗi |

Tài khoản của ứng dụng chỉ thêm và đọc được, không sửa và không xóa được.

### `core.action_results`

| Cột | Kiểu | Ghi chú |
|---|---|---|
| `scope_id`, `action_id` | uuid, uuid | Duy nhất theo cặp. Phạm vi là doanh nghiệp, hoặc tài khoản khi ở ngoài doanh nghiệp |
| `content_hash` | bytes | Gồm người dùng, thao tác và nội dung. Cùng mã mà khác một trong ba thì bị từ chối |
| `status`, `record_id` | smallint, uuid | Kết quả đầu tiên. Lần gửi lại đọc bản ghi theo quyền hiện tại, nên ở đây không lưu giá trị cá nhân nào |
| `created_at` | thời gian | Giữ 7 ngày |

## Phần 1a

### `identity.accounts`

| Cột | Kiểu | Ghi chú |
|---|---|---|
| `id` | uuid | Không bao giờ đổi (BR-250) |
| `kind` | chữ | `business` hoặc `platform` (BR-272) |
| `state` | chữ | `invited`, `active`, `locked`, `closed` |
| `username_enc`, `username_fp` | bytes | Dấu vân tay duy nhất trong mọi tài khoản (BR-255) |
| `full_name_enc`, `display_name_enc` | bytes | BR-281 |
| `password_hash`, `password_changed_at`, `must_change_password` | chữ, thời gian, đúng/sai | Argon2id. Trống với tài khoản nền tảng |
| `last_organization_id` | uuid | BR-396 |
| `version`, `created_at` | số nguyên, thời gian | |

### `identity.contacts`

| Cột | Kiểu | Ghi chú |
|---|---|---|
| `account_id`, `kind` | uuid, chữ | `phone` hoặc `email` |
| `value_enc`, `value_fp` | bytes | Dấu vân tay của email là duy nhất trong các tài khoản nghiệp vụ |
| `verified_at`, `use_for_sign_in`, `use_for_recovery` | thời gian, đúng/sai, đúng/sai | Các mục đích tách riêng (BR-287). Trong V1, cả ba để trống hoặc sai, trừ việc khôi phục với email (BR-815) |
| `ended_at` | thời gian | Giá trị cũ được giữ trong lịch sử |

Mỗi email chỉ thuộc một tài khoản nghiệp vụ tại một thời điểm, dù chưa được xác minh trong V1 (BR-815). Cơ sở dữ liệu bảo đảm tính duy nhất này (BR-254).

### Cách đăng nhập

| Bảng | Cột chính |
|---|---|
| `identity.totp_devices` | `account_id`, `secret_enc`, `confirmed_at`, `last_used_step`, `ended_at` |
| `identity.passkeys` | `account_id`, `credential_id`, `public_key`, `sign_count`, `name`, `ended_at` |
| `identity.recovery_codes` | `account_id`, `set_id`, `code_hash`, `used_at`, `replaced_at` |
| `identity.one_time_codes` | `purpose`, `account_id` hoặc `invitation_id`, `target_fp`, `code_hash`, `expires_at`, `tries_left`, `used_at` |
| `identity.failed_attempts` | `identifier_fp`, `source_fp`, `at`, `kind` |

### `identity.sessions`

| Cột | Kiểu | Ghi chú |
|---|---|---|
| `id`, `account_id` | uuid | |
| `token_hash` | bytes | Không bao giờ lưu giá trị nằm trong trình duyệt |
| `organization_id` | uuid, có thể trống | Doanh nghiệp đang dùng |
| `signed_in_at`, `last_active_at`, `mfa_at` | thời gian | Giới hạn tại BR-458 |
| `device_label_enc` | bytes | Dùng cho thông báo thiết bị mới |
| `ended_at`, `end_reason` | thời gian, chữ | Đăng xuất, hết hạn, bị thu hồi |

`identity.verifications` lưu một lần xác minh riêng: phiên, doanh nghiệp, phạm vi, nhóm thao tác, dấu vân tay của đúng nội dung, thời điểm và việc sử dụng (BR-511–BR-512). `identity.recovery_requests` lưu người yêu cầu, người kiểm tra và người duyệt, loại giấy tờ, thời điểm hết 24 giờ, việc phản đối và kết quả (BR-626).

### `tenancy`

| Bảng | Cột chính |
|---|---|
| `tenancy.organizations` | `id`, `code`, `name`, `business_type`, `state`, `currency`, `time_zone`, `version`, `created_at` |
| `tenancy.owner_contacts` | `organization_id`, `name_enc`, `phone_enc`, `phone_fp`, `email_enc`, `email_fp`, `verified_at`, `ended_at` |
| `tenancy.platform_role_requests` | `account_id`, `role`, `action`, `requested_by`, `decided_by`, `decision`, `reason`, `decided_at` |
| `tenancy.platform_roles` | `account_id`, `role`, `request_id`, `ended_at` |

Cơ sở dữ liệu từ chối yêu cầu có `requested_by` trùng với `decided_by` (BR-620).

### `members` cần cho phần 1a

| Bảng | Cột chính |
|---|---|
| `members.memberships` | `organization_id`, `account_id`, `state`, `joined_at`, `ended_at`. Mỗi cặp có một dòng hiện hành |
| `members.invitations` | `organization_id`, `membership_id`, `account_id`, `name_enc`, `phone_enc`, `phone_fp`, `email_enc`, `email_fp`, `token_hash`, `state`, `expires_at`, `sent_count`, `delivery_note`, `invited_by`, `replaces_id` |
| `members.role_assignments` | `organization_id`, `membership_id`, `role`, `scope_kind`, `scope_id`, `state`, `starts_at`, `ends_at`, `granted_by`, `request_id` |

`notify.messages` lưu mục đích, người nhận đã mã hóa, trạng thái, số lần thử và thời điểm của từng email. Bảng này không bao giờ lưu mã xác minh.

### Bảng không thuộc doanh nghiệp

Tài khoản, liên hệ, cách đăng nhập và phiên thuộc nền tảng. Phân quyền theo dòng của các bảng này dựa trên tài khoản đang đăng nhập. Riêng việc đăng nhập dùng vài hàm cố định trong cơ sở dữ liệu, chỉ trả về phần cần để kiểm tra.

## T1-Q06 — Đã chốt phương án B

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| T1-Q06.1 | Nhóm các bảng thế nào? | Tất cả trong một schema | Mỗi module máy chủ một schema | Mỗi module một cơ sở dữ liệu |
| T1-Q06.2 | Liên kết bảo vệ doanh nghiệp thế nào? | Liên kết chỉ bằng `id` | Liên kết bằng cả doanh nghiệp và `id` | Không có liên kết, chỉ dựa vào mã nguồn |
| T1-Q06.3 | Khi nào thiết kế cột cho các phần sau? | Tất cả ngay bây giờ | Có bản đồ ngay, còn cột làm cùng SRS của từng phần | Chỉ khi viết mã |
| T1-Q06.4 | Thay đổi cơ sở dữ liệu thế nào? | Sửa tay trên máy chủ | File SQL có đánh số chạy bằng goose, thử trên dữ liệu giả trước và sao lưu trước khi chạy thật | Sinh từ mã Go |
