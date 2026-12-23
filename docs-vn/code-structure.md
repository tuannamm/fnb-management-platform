# Cấu trúc mã nguồn · Đợt 1

[Thiết kế kỹ thuật](technical-design.md) · [Thiết kế cơ sở dữ liệu](database-design.md) · [SRS](srs/00-common.md)

**Trạng thái: chủ sản phẩm đã duyệt (T1-Q05).** Phần 0 đã theo cấu trúc này.

## Kho mã

```text
fnb-management-platform/
├── AGENTS.md                 quy ước cho agent, tài liệu và mã nguồn
├── docs-en/  docs-vn/        tài liệu
├── mockups/                  mockup đã duyệt
├── api/
│   └── openapi.yaml          bản mô tả API duy nhất
├── server/                   Go và Gin
│   ├── cmd/
│   │   ├── server/           chạy API và việc nền
│   │   └── admin/            lệnh triển khai, như tạo hai tài khoản nền tảng đầu tiên
│   ├── internal/
│   │   ├── app/              nối các module, đường API và thiết lập
│   │   ├── core/             phần kỹ thuật dùng chung, không có quy tắc nghiệp vụ
│   │   └── modules/          mỗi module nghiệp vụ một thư mục
│   ├── migrations/           các thay đổi cơ sở dữ liệu bằng SQL, có đánh số
│   └── tests/                kiểm thử xuyên module: cách ly, phân quyền, luồng
├── web/                      React và TypeScript
│   ├── apps/
│   │   ├── platform/         Platform Admin
│   │   └── business/         ứng dụng doanh nghiệp
│   └── packages/
│       ├── ui/               nút, ô nhập, bảng và thông báo dùng chung
│       └── api/              mã sinh từ openapi.yaml
├── deploy/                   file Docker cho máy cá nhân và máy chủ
├── .github/workflows/        kiểm tra tự động
└── Makefile                  các lệnh ngắn
```

## Một module máy chủ

```text
server/internal/modules/orders/
├── orders.go                 hàm và kiểu công khai cho module khác
└── internal/                 trình biên dịch Go không cho module khác dùng
    ├── http/                 đọc yêu cầu, ghi câu trả lời
    ├── service/              quy tắc nghiệp vụ và giao dịch
    └── store/
        ├── queries.sql       viết tay
        └── *.go              do sqlc sinh ra
```

- `http` gọi `service`, và `service` gọi `store`. Không bỏ qua lớp nào và không gọi ngược.
- Module khác chỉ dùng `modules/orders`. Go từ chối việc dùng `modules/orders/internal`.
- File đặt tên theo việc và cùng tên ở `http` và `service`, ví dụ `sign_in.go`. File viết tay được tách trước khi vượt khoảng 200 dòng. Mã sinh tự động, SQL và kiểm thử không áp dụng giới hạn này.
- `server/tests/sample` là khuôn cho mọi module. `server/README.md` có bản đồ thư mục và đường đi của một yêu cầu.
- Kiểm thử nghiệp vụ đặt cạnh lớp service và ghi mã BR.
- Kiểm thử có trước mã ([cách kiểm thử](tests/README.md)). Kiểm thử trên trình duyệt nằm trong `web/tests/`.

### Phần kỹ thuật dùng chung trong `core`

| Thư mục | Công việc |
|---|---|
| `db` | Kết nối, giao dịch, khai báo doanh nghiệp (T1-Q02.1) |
| `access` | Bộ kiểm tra quyền duy nhất (T1-Q02.2) |
| `crypto` | Mã hóa và tạo dấu vân tay cho trường cá nhân (T1-Q02.3) |
| `audit` | Ghi nhật ký trong cùng giao dịch (T1-Q02.4) |
| `actionid` | Xử lý gửi trùng (T1-Q02.5) |
| `apierror` | Mã lỗi và thông báo tại SRS-0.5 |
| `money`, `clock` | Số nguyên đồng, UTC và ngày kinh doanh |

## Các module và hướng phụ thuộc

| Bậc | Module | Công việc | Phần xây dựng |
|---:|---|---|---|
| 1 | `identity` | Tài khoản, liên hệ, đăng nhập, MFA, phiên | 1a |
| 1 | `notify` | Email và danh sách thông báo | 1a, 6 |
| 2 | `tenancy` | Doanh nghiệp, đầu mối chủ sở hữu, nhân sự nền tảng | 1a |
| 2 | `members` | Quan hệ thành viên, hồ sơ nhân viên, lời mời, vai trò, tùy chọn | 1a, 1b |
| 3 | `venues` | Thương hiệu, chi nhánh, giờ mở cửa, bàn | 2 |
| 3 | `catalog` | Danh mục, món, size, tùy chọn, giá | 3 |
| 4 | `orders` | Đơn, dòng món, danh sách pha chế | 4 |
| 5 | `payments` | Ca, thanh toán, hoàn tiền, tài khoản nhận tiền | 5, 6 |
| 6 | `invoices` | Chủ thể pháp lý, thiết lập thuế, hóa đơn điện tử | 8 |
| 6 | `reports` | Báo cáo ngày, theo món và theo lý do, chỉ đọc | 7 |

Module chỉ được gọi module ở bậc thấp hơn. Hai ngoại lệ đi qua hàm do `app` nối sẵn khi khởi động: `orders` được báo khi đơn đã trả tiền, và `core/access` đọc vai trò từ `members`. Báo cáo đọc module khác qua các khung nhìn chỉ đọc mà từng module công bố.

## Ứng dụng web

```text
web/apps/business/src/
├── main.tsx
├── app/                      đăng nhập, chọn doanh nghiệp, thanh trên cùng, đường dẫn
└── areas/
    ├── sales/                PA-Q02
    ├── preparation/
    ├── management/
    ├── stock/                đợt 2
    └── finance/              đợt 2, trừ hóa đơn
```

- Khu vực này không dùng mã của khu vực khác. Phần dùng chung chuyển vào `packages/ui`.
- Câu chữ cho người dùng nằm trong một file cho mỗi khu vực (SRS-0.9.1).
- Màn hình chỉ gọi máy chủ qua `packages/api`.

## Các lệnh

| Lệnh | Kết quả |
|---|---|
| `make dev` | Cơ sở dữ liệu trong Docker, máy chủ và hai ứng dụng với dữ liệu giả |
| `make check` | Định dạng, mã sinh tự động, kiểm thử, hướng phụ thuộc và kiểu dữ liệu. GitHub chạy cùng các kiểm tra này |
| `make generate` | Sinh lại mã từ `openapi.yaml` và các file SQL |
| `make migrate` | Đưa cơ sở dữ liệu trên máy lên phiên bản mới nhất |

## T1-Q05 — Đã chốt phương án B

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| T1-Q05.1 | Chia mã máy chủ thế nào? | Theo lớp kỹ thuật: mọi handler, mọi service | Theo module nghiệp vụ, các lớp nằm bên trong và được Go khóa lại | Một thư mục cho tất cả |
| T1-Q05.2 | Giữ các ứng dụng web thế nào? | Hai dự án riêng | Một không gian chung có hai ứng dụng và các gói dùng chung, dùng npm workspaces | Một ứng dụng chứa cả hai phần |
| T1-Q05.3 | Dùng thư viện web nào? | Next.js | Vite, React Router và TanStack Query, với thành phần giao diện riêng trong `packages/ui` | Một mẫu trang quản trị có sẵn |
| T1-Q05.4 | Có lưu mã sinh tự động trong kho không? | Không, mỗi máy tự sinh | Có. Kiểm tra báo lỗi khi mã không khớp với nguồn | Chỉ lưu cho máy chủ |
