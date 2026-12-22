# C.3 — Đặt bàn và bán hàng đặc thù

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [C.1](01-orders.md) · [C.2](02-tables-and-floor-service.md)

C.3 thuộc M14 và M16. C.3 quyết định V1 cần những chức năng nào trong số này. C.3 không mở lại phạm vi bán hàng V1 (BR-564), bán theo cân hoặc theo giờ (BR-637, đã thuộc Enhance), hẹn giờ chế biến (BR-671, đã thuộc Enhance) hay số đơn ngắn (BR-672).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| C3-Q01 | V1 gồm những phần đặt bàn và bán hàng đặc thù nào? | Đã chốt · BR-685–BR-689 |

## C3-Q01 — Đặt bàn và bán hàng đặc thù · **Enhance**

Không chức năng nào dưới đây thuộc V1. Chỉ đưa vào kế hoạch khi có khách hàng cụ thể cần dùng và cách làm tạm gây mất tiền hoặc mất khách.

### C3-Q01.1 — V1 có đặt bàn và danh sách chờ không?

**A.** Không. Quán tự ghi sổ đặt bàn. Nhân viên ghi đặt bàn trên hệ thống, danh sách chờ và đặt online thuộc Enhance.

> **Enhance**

### C3-Q01.2 — V1 có đặt món trước để đến lấy không?

**A.** Không. Nhân viên nhập đơn khi đến lúc cần làm. Giữ đơn đến giờ lấy và khách tự đặt trước online thuộc Enhance.

> **Enhance**

### C3-Q01.3 — V1 có màn hình gọi số không?

**A.** Không. Nhân viên gọi số đơn ngắn tại BR-672. Trang công khai hoặc màn hình riêng hiện số đơn thuộc Enhance.

> **Enhance**

### C3-Q01.4 — V1 có buffet và phí phòng theo giờ không?

**A.** Không. Quán có thể bán vé buffet như một món thông thường. Khi đó món khách lấy không được ghi lại nên kho không trừ. Giá theo người hoặc thời gian thuộc Enhance.

> **Enhance**

### C3-Q01.5 — V1 có tab tại bar kèm đặt cọc và rượu khách gửi không?

**A.** Không. Đơn tại chỗ đang mở đã cho khách trả tiền khi ra về (BR-567). Đặt cọc, giữ thẻ và rượu khách gửi thuộc Enhance.

> **Enhance**

## Quyết định từ rà soát nhóm C · **V1**

Các quyết định này khép những tình huống trong [rà soát nhóm C](../../C-review.md). Phần việc này thuộc đợt 1.

### C3-R01 — Nhân viên quên đánh dấu món đã xong thì sao?

**B.** Khi đơn tại chỗ được trả tiền, hỏi thu ngân đã phục vụ đủ món chưa. Trả lời có thì đánh dấu các món còn lại đã xong và đóng đơn. Ghi rõ các dấu này được xác nhận lúc thanh toán và không tính vào báo cáo thời gian chế biến. Trả lời chưa thì đơn vẫn mở. Đơn mang đi luôn chờ dấu đã xong thật.

> **V1**

### C3-R02 — Đơn thay đổi trong lúc đang thu tiền thì sao?

**B.** Mỗi lần thanh toán xác nhận đúng một phiên bản và số tiền của đơn. Nếu đơn đã đổi kể từ khi hiện số tiền, từ chối xác nhận và hiện tổng mới kèm món vừa đổi. Thu ngân thu đúng số tiền rồi xác nhận lại.

> **V1**

### C3-R03 — Khách gọi thêm tại bàn trả trước thế nào?

**B.** Cho tạo đơn mới tại bàn khi mọi đơn đang mở ở đó đã trả tiền. Bàn trống trở lại khi mọi đơn của bàn đã đóng. Chuyển bàn theo BR-673 thì chuyển tất cả các đơn đó cùng lúc. Quyết định này sửa BR-569.

> **V1**
