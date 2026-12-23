# Máy chủ F&B PRO

File này giúp bạn biết nên đọc từ đâu. Quy tắc đầy đủ về cấu trúc nằm ở [Cấu trúc mã nguồn](../docs-vn/code-structure.md).

## Bản đồ thư mục

```text
server/
├── cmd/
│   ├── server/           khởi động máy chủ
│   └── admin/            lệnh cập nhật cơ sở dữ liệu
├── internal/
│   ├── app/              nối các phần thành một máy chủ
│   │   ├── app.go        danh sách phần được nối và thứ tự các bước kiểm tra
│   │   ├── checks.go     mã yêu cầu, xử lý lỗi bất ngờ, ghi nhật ký khi từ chối
│   │   ├── health.go     báo máy chủ còn hoạt động
│   │   ├── serve.go      lắng nghe và dừng an toàn
│   │   └── api/          mã sinh từ api/openapi.yaml, không sửa tay
│   ├── core/             phần kỹ thuật dùng chung, không có nghiệp vụ
│   │   ├── access/       kiểm tra quyền
│   │   ├── actionid/     chống gửi trùng
│   │   ├── apierror/     mã lỗi và câu báo lỗi
│   │   ├── audit/        nhật ký
│   │   ├── crypto/       mã hóa dữ liệu cá nhân
│   │   ├── db/           giao dịch và cách ly từng doanh nghiệp
│   │   ├── mask/         che bớt số điện thoại
│   │   └── store/        câu lệnh SQL của phần dùng chung
│   └── modules/          module nghiệp vụ, bắt đầu có từ phần 1a
├── migrations/           các thay đổi của cơ sở dữ liệu, theo số thứ tự
└── tests/
    ├── sample/           module mẫu, mọi module thật làm theo
    ├── testdb/           PostgreSQL tạm cho kiểm thử
    └── *_test.go         kiểm thử toàn máy chủ
```

## Bên trong một module

Module mẫu ở `tests/sample` quản lý các ghi chú. Module thật có cùng hình dạng.

```text
sample/
├── sample.go             những gì module khác được phép dùng
├── server.go             chỉ dành cho kiểm thử, module thật không có
└── internal/             Go không cho module khác đọc phần này
    ├── http/             nhận yêu cầu, trả lời
    │   ├── routes.go     danh sách mọi đường dẫn của module
    │   ├── view_notes.go
    │   ├── add_note.go
    │   └── change_note.go
    ├── service/          quy tắc nghiệp vụ, quyền, giao dịch
    │   ├── service.go
    │   ├── view_notes.go
    │   ├── add_note.go
    │   └── change_note.go
    └── store/
        ├── queries.sql   câu lệnh SQL viết tay
        └── *.go          mã sinh từ queries.sql, không sửa tay
```

File đặt tên theo việc và cùng tên ở `http` và `service`. Muốn hiểu việc thêm ghi chú, bạn mở `http/add_note.go` rồi `service/add_note.go`.

## Đường đi của một yêu cầu

Ví dụ: thêm một ghi chú bằng `POST /api/v1/notes`.

| Bước | Việc xảy ra | Nơi đọc |
|---:|---|---|
| 1 | Gắn mã cho yêu cầu và chuẩn bị xử lý lỗi bất ngờ | `internal/app/checks.go` |
| 2 | Xác định người gửi và kiểm tra quyền vào đường dẫn | `Guard` trong `internal/core/access/access.go` |
| 3 | Đọc nội dung gửi lên và mã thao tác | `http/add_note.go` |
| 4 | Kiểm tra quyền tại đúng chi nhánh | `service/add_note.go` |
| 5 | Mở giao dịch chỉ thấy dữ liệu của một doanh nghiệp | `internal/core/db/db.go` |
| 6 | Bỏ qua nếu thao tác này đã được lưu trước đó | `internal/core/actionid/actionid.go` |
| 7 | Mã hóa số điện thoại, lưu ghi chú và nhật ký cùng lúc | `SaveNote` trong `service/add_note.go` |
| 8 | Đọc lại ghi chú, che số điện thoại nếu thiếu quyền | `service/view_notes.go` |
| 9 | Trả lời, hoặc trả mã lỗi | `http/routes.go` |

## Nên đọc theo thứ tự này

1. `internal/app/app.go`
2. `tests/sample/internal/http/routes.go`
3. `add_note.go` ở `http`, rồi ở `service`
4. `internal/core/access/access.go`

Chạy `make dev` ở thư mục gốc để mở máy chủ và hai ứng dụng. Chạy `make -j4 check` để kiểm tra tất cả.
