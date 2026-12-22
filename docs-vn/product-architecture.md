# Kiến trúc sản phẩm và ứng dụng

> [Phạm vi phát hành](release-scope.md) · Loại bỏ POS và xử lý ngoại tuyến. Thao tác nghiệp vụ cần kết nối mạng. Đã chốt ưu tiên đến J3-R04. Enhance chỉ xem xét khi cần. Mục đã loại chỉ giữ để tra cứu lịch sử.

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

## PA-Q02 — Ứng dụng trong V1 · Đang thảo luận

Các phương án dưới đây là đề xuất. Chưa có nội dung nào là yêu cầu đã chốt.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| PA-Q02.1 | V1 có mấy ứng dụng? | Mỗi giao diện trong phạm vi sản phẩm là một ứng dụng | Hai ứng dụng web gồm Platform Admin và một ứng dụng cho doanh nghiệp, cộng trang menu cho khách không cần đăng nhập | Một ứng dụng cho tất cả |
| PA-Q02.2 | Đăng nhập xong người dùng thấy gì? | Luôn là màn hình chọn ứng dụng | Khu vực làm việc mà người dùng có quyền, có nút chuyển khi có nhiều khu vực | Cùng một bảng tổng quan cho mọi người |
| PA-Q02.3 | Ưu tiên màn hình nào? | Chỉ máy tính | Điện thoại và máy tính bảng cho bán hàng và pha chế, máy tính cho quản lý, và mọi màn hình đều dùng được trên điện thoại | Ứng dụng di động cài đặt |

Với phương án B của PA-Q02.1, các khu vực của ứng dụng doanh nghiệp là bán hàng, pha chế, quản lý, kho và tài chính. Các giao diện APP-02, APP-04, APP-05 và APP-07 trở thành khu vực hoặc góc nhìn trong đó. APP-06 trong V1 chỉ là trang menu cho khách, và APP-08 thuộc Enhance.

## Thiết kế còn mở

Bảy giao diện trong [phạm vi sản phẩm](product-scope.md) là dự kiến. Ranh giới ứng dụng, cách triển khai và ma trận quyền HR chưa chốt.
