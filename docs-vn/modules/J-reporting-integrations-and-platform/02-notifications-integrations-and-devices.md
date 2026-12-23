# J.2 — Thông báo, tích hợp và thiết bị (M47–M49)

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [J.1](01-reporting.md) · [J.3](03-service-plans-and-fees.md)

J.2 không mở lại cảnh báo bảo mật cho quản trị viên (BR-619), hóa đơn điện tử qua một nhà cung cấp (BR-707), in từ trình duyệt (BR-697) hay nhập tay đơn nền tảng (BR-770). Đồng bộ ngoại tuyến vẫn bị loại.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| J2-Q01 | V1 cần những thông báo, tích hợp và quy tắc thiết bị nào? | Đã chốt · BR-789–BR-793 |

## J2-Q01 — Thông báo, tích hợp và thiết bị trong V1 · **V1 + Enhance**

### J2-Q01.1 — Thông báo nghiệp vụ hiện ở đâu?

**B.** Hiện thông báo nghiệp vụ trong một danh sách của ứng dụng, giới hạn theo quyền và phạm vi của người dùng. Mở thông báo sẽ đến giao dịch gốc và không cấp thêm quyền. Tin về tài khoản, bảo mật và dịch vụ giữ các kênh đã chốt, như BR-541, BR-619 và BR-631. V1 không gửi thông báo nghiệp vụ qua email, SMS, Zalo hay thông báo đẩy.

> **V1** · Danh sách trong ứng dụng · **Enhance** · thông báo đẩy qua trình duyệt trước, sau đó SMS và Zalo

### J2-Q01.2 — Việc nào thì gửi thông báo?

**B.** Chỉ gửi các thông báo cố định dưới đây cho người xử lý được việc đó tại chi nhánh. Các thông báo đã quy định ở quy tắc khác vẫn giữ nguyên. Khi đã có người xử lý, thông báo không còn nằm trong phần đang chờ.

| Việc xảy ra | Người nhận |
|---|---|
| Có yêu cầu hủy món, giảm giá hoặc hoàn tiền chờ duyệt | Người có quyền duyệt việc đó tại chi nhánh (BR-516) |
| Bếp không làm được món (BR-696) | Nhân viên bán hàng tại chi nhánh |
| Quá giờ dự kiến mở lại mà chi nhánh vẫn tạm dừng (BR-583) | Branch Manager |
| Qua giờ chốt ngày mà ca chưa đóng | Thu ngân của ca và Branch Manager |
| Có chênh lệch ca chờ duyệt (BR-575) | Người có quyền duyệt chênh lệch ca tại chi nhánh |

> **V1** · Danh sách cố định · **Enhance** · doanh nghiệp tự chọn việc và người nhận

### J2-Q01.3 — V1 kết nối với dịch vụ bên ngoài nào?

**B.** Chỉ kết nối với nhà cung cấp hóa đơn điện tử (BR-707). Thanh toán, nền tảng giao hàng và kế toán vẫn làm tay hoặc dùng file CSV (BR-699, BR-770, BR-727). BR-815 thêm dịch vụ gửi email cho tin về tài khoản, bảo mật và dịch vụ.

> **V1** · Nhà cung cấp hóa đơn điện tử · **Enhance** · kết nối thanh toán, giao hàng và kế toán

### J2-Q01.4 — V1 có API công khai cho phần mềm khác không?

**B.** Không. V1 không có API công khai hay webhook. Phần mềm khác dùng các file CSV trong BR-727.

> **Enhance**

### J2-Q01.5 — Có phải đăng ký thiết bị không?

**B.** Không. Mọi thiết bị có trình duyệt được hỗ trợ đều dùng được sau khi đăng nhập, theo quy tắc phiên trong A2-Q07. V1 không lưu danh sách thiết bị và không giám sát máy in. Thiết kế kỹ thuật liệt kê các trình duyệt được hỗ trợ.

> **V1** · Mọi trình duyệt được hỗ trợ · **Enhance** · đăng ký và giám sát thiết bị
