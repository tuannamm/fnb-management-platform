# Kiến trúc sản phẩm và ứng dụng

## PA-Q01 — Phân chia ứng dụng

### PA-Q01.1 — Người dùng nghiệp vụ truy cập các ứng dụng như thế nào?

**Đã chốt · BR-310.** Dùng một tài khoản nghiệp vụ và một lần đăng nhập để mở các ứng dụng được phép trong doanh nghiệp đang chọn. Chỉ hiện ứng dụng được cấp quyền trên màn hình chọn ứng dụng và áp dụng cùng giới hạn khi truy cập bằng liên kết trực tiếp. Kiểm tra lại quyền khi chuyển doanh nghiệp.

Hà có quyền nhân sự tại A và chỉ được dùng POS tại B. Khi chuyển sang B, liên kết nhân sự đã lưu không mở được ứng dụng nhân sự trong B. BR-02 vẫn áp dụng cho việc tạo tài khoản nhân viên.

```text
Tài khoản nghiệp vụ
└── Doanh nghiệp đang chọn
    └── Màn hình chọn ứng dụng
        ├── Ứng dụng được phép
        └── Ứng dụng khác được phép, nếu có
```

## Thiết kế còn mở

Chưa chốt ranh giới ứng dụng, danh sách app và ma trận quyền HR. Tám giao diện trong [phạm vi sản phẩm](product-scope.md) là bản dự thảo. Chưa quyết định triển khai từng ứng dụng riêng. Quay lại A2-Q03 sau khi thảo luận kiến trúc.
