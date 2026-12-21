# Kiến trúc sản phẩm và ứng dụng

> [Phạm vi phát hành](release-scope.md) · Loại bỏ POS và xử lý ngoại tuyến. Thao tác nghiệp vụ cần kết nối mạng. V1 và Enhance là phân loại đề xuất. Mục đã loại chỉ giữ để tra cứu lịch sử.

## PA-Q01 — Phân chia ứng dụng

### PA-Q01.1 — Người dùng nghiệp vụ truy cập các ứng dụng như thế nào?

**Đề xuất.** Dùng một tài khoản nghiệp vụ và một lần đăng nhập để mở các ứng dụng được phép trong doanh nghiệp đang chọn. Chỉ hiện ứng dụng được cấp quyền trên màn hình chọn ứng dụng và áp dụng cùng giới hạn khi truy cập bằng liên kết trực tiếp. Kiểm tra lại quyền khi chuyển doanh nghiệp.

Hà có quyền HR tại A và chỉ có quyền kho tại B. Khi chuyển sang B, liên kết HR đã lưu phải bị chặn. BR-02 quy định việc tạo tài khoản nhân viên.

```text
Tài khoản nghiệp vụ
└── Doanh nghiệp đang chọn
    └── Màn hình chọn ứng dụng
        ├── Ứng dụng được phép
        └── Ứng dụng khác được phép, nếu có
```

## Thiết kế còn mở

Bảy giao diện trong [phạm vi sản phẩm](product-scope.md) là dự kiến. Ranh giới ứng dụng, cách triển khai và ma trận quyền HR chưa chốt.
