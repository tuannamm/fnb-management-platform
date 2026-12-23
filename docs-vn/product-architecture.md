# Kiến trúc sản phẩm và ứng dụng

> [Phạm vi phát hành](release-scope.md) · Loại bỏ POS và xử lý ngoại tuyến. Thao tác nghiệp vụ cần kết nối mạng. Đã chốt ưu tiên đến J3-R04, A8-R09, A1-R12 và A3-R08. Enhance chỉ xem xét khi cần. Mục đã loại chỉ giữ để tra cứu lịch sử.

## PA-Q01 — Phân chia ứng dụng

### PA-Q01.1 — Người dùng nghiệp vụ truy cập các ứng dụng như thế nào?

**V1** · Đăng nhập tập trung. Kiểm tra quyền theo doanh nghiệp và ứng dụng, kể cả khi truy cập liên kết trực tiếp. Kiểm tra lại khi đổi doanh nghiệp.

**V1** · Xác định quyền vào ứng dụng từ chức năng dùng được và kiểm tra từng thao tác, phạm vi trên máy chủ (BR-472). PA-Q02.2 quy định bố cục.

**Enhance** · SSO xuyên ứng dụng (BR-378).

Hà có quyền HR tại A và chỉ có quyền kho tại B. Khi chuyển sang B, liên kết HR đã lưu phải bị chặn. BR-02 quy định việc tạo tài khoản nhân viên.

```text
Tài khoản nghiệp vụ
└── Doanh nghiệp đang chọn
    └── Màn hình chọn ứng dụng
        ├── Ứng dụng được phép
        └── Ứng dụng khác được phép, nếu có
```

## PA-Q02 — Ứng dụng trong V1 (đã chốt)

### PA-Q02.1 — V1 có mấy ứng dụng?

**V1** · Xây dựng hai ứng dụng web. Platform Admin (APP-01) dành cho nhân sự nền tảng với tài khoản riêng (BR-272, BR-620). Một ứng dụng cho doanh nghiệp phục vụ mọi người dùng của doanh nghiệp và chia thành các khu vực làm việc dưới đây. Khách của quán chỉ dùng trang menu, không cần đăng nhập (BR-662). Tách rõ các khu vực trong mã nguồn.

| Khu vực làm việc | Người dùng chính | Giao diện dự kiến |
|---|---|---|
| Bán hàng | Service Staff, Cashier | APP-04 |
| Pha chế | Người làm món, giữ một trong hai vai trò trên (BR-568) | APP-05 |
| Quản lý | Chủ quán, Organization Admin, Brand Admin, Branch Manager, Product Manager, HR (BR-814) | APP-02, APP-07 |
| Kho | Inventory Staff, Warehouse Manager | APP-02 |
| Tài chính | Accountant | APP-02 |

Khu vực không cấp quyền nào. Khu vực chỉ hiện khi người dùng dùng được ít nhất một chức năng trong đó (BR-472). APP-06 trong V1 chỉ là trang menu cho khách. APP-08 thuộc Enhance.

### PA-Q02.2 — Đăng nhập xong người dùng thấy gì?

**V1** · Mở thẳng khu vực làm việc mà người dùng có quyền trong doanh nghiệp đang chọn. Chỉ hiện nút chuyển khi có nhiều khu vực. Không hiện khu vực không có chức năng nào dùng được, và từ chối liên kết trực tiếp đến khu vực đó (PA-Q01.1). Quyết định này chốt bố cục màn hình chọn ứng dụng còn mở tại PA-Q01.1.

### PA-Q02.3 — Ưu tiên màn hình nào?

**V1** · Thiết kế bán hàng và pha chế cho điện thoại và máy tính bảng trước, còn quản lý, kho và tài chính cho máy tính trước. Mọi màn hình đều dùng được trên điện thoại. V1 không có ứng dụng di động cài đặt.

**Enhance** · Ứng dụng di động cài đặt và màn hình số thứ tự (APP-08).

Nam giữ vai trò Cashier tại CN01 nên vào thẳng khu vực bán hàng. Lan quản lý CN01 và cũng bán hàng, nên Lan thấy nút chuyển giữa bán hàng, pha chế và quản lý.

## Thiết kế còn mở

Bảy giao diện trong [phạm vi sản phẩm](product-scope.md) là dự kiến, và PA-Q02 xếp chúng vào các ứng dụng của V1. BR-814 đặt HR trong khu vực quản lý. [T1-Q01](technical-design.md) quy định công nghệ và nơi đặt máy chủ.
