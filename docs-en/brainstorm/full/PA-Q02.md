# PA-Q02 — Ứng dụng trong V1

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| PA-Q02.1 | V1 có mấy ứng dụng? | Mỗi giao diện trong phạm vi sản phẩm là một ứng dụng | Hai ứng dụng web gồm Platform Admin và một ứng dụng cho doanh nghiệp, cộng trang menu cho khách không cần đăng nhập | Một ứng dụng cho tất cả |
| PA-Q02.2 | Đăng nhập xong người dùng thấy gì? | Luôn là màn hình chọn ứng dụng | Khu vực làm việc mà người dùng có quyền, có nút chuyển khi có nhiều khu vực | Cùng một bảng tổng quan cho mọi người |
| PA-Q02.3 | Ưu tiên màn hình nào? | Chỉ máy tính | Điện thoại và máy tính bảng cho bán hàng và pha chế, máy tính cho quản lý, và mọi màn hình đều dùng được trên điện thoại | Ứng dụng di động cài đặt |

Với phương án B của PA-Q02.1, các khu vực của ứng dụng doanh nghiệp là bán hàng, pha chế, quản lý, kho và tài chính. Các giao diện APP-02, APP-04, APP-05 và APP-07 trở thành khu vực hoặc góc nhìn trong đó. APP-06 trong V1 chỉ là trang menu cho khách, và APP-08 thuộc Enhance.

| Khu vực | Người dùng chính |
|---|---|
| Bán hàng | Phục vụ, thu ngân |
| Pha chế | Người làm món, dùng vai trò phục vụ hoặc thu ngân |
| Quản lý | Chủ quán, quản lý chi nhánh |
| Kho | Nhân viên kho, quản lý kho |
| Tài chính | Kế toán |

Ở quán nhỏ, một người thường vừa bán hàng, vừa pha chế, vừa duyệt. Tách thành nhiều ứng dụng buộc họ chuyển qua lại, còn đội phát triển phải làm và bảo trì nhiều bản. Platform Admin vẫn tách riêng vì dùng tài khoản riêng (BR-620). Điểm yếu là ứng dụng doanh nghiệp sẽ lớn dần, nên các khu vực cần được tách rõ trong mã nguồn ngay từ đầu.
