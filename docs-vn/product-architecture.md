# Kiến trúc sản phẩm và ứng dụng

> [Phạm vi phát hành](release-scope.md) · Loại bỏ POS và xử lý ngoại tuyến. Thao tác nghiệp vụ cần kết nối mạng. Đã chốt ưu tiên đến I1-Q01. Enhance chỉ xem xét khi cần. Mục đã loại chỉ giữ để tra cứu lịch sử.

## PA-Q01 — Phân chia ứng dụng

### PA-Q01.1 — Người dùng nghiệp vụ truy cập các ứng dụng như thế nào?

**V1** · Đăng nhập tập trung. Kiểm tra quyền theo doanh nghiệp và ứng dụng, kể cả khi truy cập liên kết trực tiếp. Kiểm tra lại khi đổi doanh nghiệp.

**V1** · Xác định quyền vào ứng dụng từ chức năng dùng được và kiểm tra từng thao tác, phạm vi trên máy chủ (BR-472). Chưa chốt bố cục màn hình chọn ứng dụng.

**Enhance** · SSO xuyên ứng dụng (BR-378).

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
