# Mockup phần 1a · Tài khoản và đăng nhập

Mở `platform.html` hoặc `app.html` bằng cách nhấp đúp. Hai trang dùng chung dữ liệu mẫu trong trình duyệt. Không có máy chủ, email hay passkey thật.

**Trạng thái: chờ chủ sản phẩm duyệt.** Nội dung theo [SRS phần 1a](../../docs-vn/srs/01a-accounts-and-sign-in.md). Màu lấy từ mockup Platform trước đó.

Thanh tối trên cùng chỉ có trong mockup: mở hộp thư mẫu, đổi thời gian, thử mất kết nối và đặt lại dữ liệu.

| Thử việc này | Cách làm | SRS |
|---|---|---|
| Tạo quán mới | `platform.html`, vào bằng `mai.admin`, chọn Tạo doanh nghiệp | 1a.1, 1a.3 |
| Kích hoạt tài khoản | Mở Hộp thư mẫu, chọn Mở lời mời | 1a.4, 1a.7 |
| Liên kết hết hạn | Đổi thời gian thêm 24 giờ rồi mở lời mời | 1a.4 |
| Đăng nhập, sai 5 lần | `app.html`, dùng `lan.may` | 1a.6 |
| Đổi doanh nghiệp | Vào bằng `ha.nguyen`, chọn Đổi cạnh tên quán | 1a.8 |
| Hết phiên | Đăng nhập, đổi thời gian thêm 30 phút | 1a.10 |
| Quên mật khẩu | Trang đăng nhập, lấy mã trong Hộp thư mẫu | 1a.11 |
| Hồ sơ, email, mật khẩu, mã khôi phục | Mục Tài khoản | 1a.7, 1a.9, 1a.11, 1a.12 |
| Nhờ khôi phục cho nhân viên | `lan.may`, mục Bảo mật. Sau đó `vy.hotro` kiểm tra và `khoa.duyet` duyệt | 1a.13 |
| Lịch sử bảo mật, xuất file | `lan.may`, mục Bảo mật | 1a.14 |
| Đổi vai trò nền tảng cần hai người | `mai.admin` đề xuất, `khoa.duyet` duyệt | 1a.2 |

`check.mjs` tự bấm hết các luồng trên ở 390, 1024 và 1440 px.
