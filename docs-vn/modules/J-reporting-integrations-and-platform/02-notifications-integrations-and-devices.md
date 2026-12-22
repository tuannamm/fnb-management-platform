# J.2 — Thông báo, tích hợp và thiết bị (M47–M49)

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [J.1](01-reporting.md)

J.2 không mở lại cảnh báo bảo mật cho quản trị viên (BR-619), hóa đơn điện tử qua một nhà cung cấp (BR-707), in từ trình duyệt (BR-697) hay nhập tay đơn nền tảng (BR-770). Đồng bộ ngoại tuyến vẫn bị loại.

## J2-Q01 — Thông báo, tích hợp và thiết bị trong V1 · Đang thảo luận

Các phương án dưới đây là đề xuất. Chưa có nội dung nào là yêu cầu đã chốt.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| J2-Q01.1 | Thông báo nghiệp vụ hiện ở đâu? | Chỉ trên màn hình của từng chức năng | Trong một danh sách thông báo của ứng dụng, còn email dành cho tài khoản, bảo mật và dịch vụ | Thêm SMS, Zalo và thông báo đẩy |
| J2-Q01.2 | Việc nào thì gửi thông báo? | Chỉ những việc đã chốt | Một danh sách cố định, chỉ gửi cho người xử lý được việc đó | Doanh nghiệp tự chọn việc và người nhận |
| J2-Q01.3 | V1 kết nối với dịch vụ bên ngoài nào? | Không kết nối | Chỉ nhà cung cấp hóa đơn điện tử, phần còn lại làm tay hoặc dùng CSV | Thêm thanh toán, giao hàng và kế toán |
| J2-Q01.4 | V1 có API công khai cho phần mềm khác không? | Có, chỉ đọc | Không, dùng các file CSV trong BR-727 | Có, đọc và ghi, kèm webhook |
| J2-Q01.5 | Có phải đăng ký thiết bị không? | Có, mọi thiết bị | Không, thiết bị có trình duyệt được hỗ trợ dùng được sau khi đăng nhập | Chỉ màn hình bếp và thiết bị dùng chung |

**Enhance** · Tin nhắn ngoài ứng dụng, quy tắc tùy chỉnh, kết nối thanh toán, giao hàng và kế toán, API công khai và quản lý thiết bị.
