# E.1 — Thanh toán

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [A.6](../A-organization-management/06-branch-operations.md) · [C.1](../C-sales-and-service/01-orders.md)

E.1 thuộc M20 trong phạm vi bán hàng V1 (BR-564). E.1 không mở lại người xác nhận thanh toán (BR-565), thời điểm thanh toán (BR-567), ca và kiểm đếm tiền (BR-572–BR-578), duyệt hoàn tiền (BR-587) hay thanh toán đúng một phiên bản đơn (BR-691). Cổng thanh toán, điểm, thẻ quà tặng và số dư trả trước vẫn thuộc Enhance.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| E1-Q01 | Khách trả tiền thế nào và sửa sai sót thanh toán ra sao? | Đã chốt · BR-699–BR-706 |

## E1-Q01 — Thanh toán · **V1 + Enhance**

Phần việc này thuộc đợt 1.

### E1-Q01.1 — V1 ghi nhận những phương thức nào?

**B.** Ghi nhận tiền mặt, chuyển khoản và các phương thức do doanh nghiệp đặt tên, ví dụ máy cà thẻ của ngân hàng hoặc ví điện tử. Thu ngân xác nhận thủ công mọi phương thức. Chỉ tiền mặt được tính vào ngăn kéo, các phương thức khác được liệt kê riêng trong ca (BR-574). V1 không kết nối với máy cà thẻ hoặc ví.

> **V1** · Phương thức xác nhận thủ công · **Enhance** · cổng thanh toán, điểm và thẻ quà tặng

### E1-Q01.2 — Một đơn trả bằng nhiều phương thức được không?

**B.** Được, trong cùng một lần xác nhận. Các phần phải cộng đúng bằng tổng đơn, và đơn chỉ có thể đã trả đủ hoặc chưa trả. BR-728 quy định trường hợp khách chuyển sai số tiền.

> **V1** · Nhiều phương thức trong một lần xác nhận · **Enhance** · tách hóa đơn theo khách và đặt cọc

### E1-Q01.3 — Hệ thống có hỗ trợ tính tiền thối không?

**B.** Thu ngân được nhập số khách đưa hoặc chọn mệnh giá phổ biến và thấy tiền thối. Không bắt buộc nhập. Chỉ số tiền giữ lại được tính vào ngăn kéo. Từ chối khi số khách đưa ít hơn số phải trả bằng tiền mặt.

> **V1**

### E1-Q01.4 — V1 có hiện mã QR chuyển khoản không?

**B.** Hiện mã QR trên màn hình có tài khoản nhận, đúng số tiền và mã đơn. Mã này không xác nhận đã trả tiền. Thêm hoặc đổi tài khoản nhận tiền cần xác minh riêng (BR-512), một Organization Admin khác duyệt trừ ngoại lệ tại BR-517, và báo cho mọi quản trị viên. Tài khoản cũ vẫn dùng cho đến khi được duyệt. Tài khoản nhận tiền thuộc doanh nghiệp và đặt được theo từng chi nhánh. Thiết kế kỹ thuật xác nhận chuẩn mã QR và ngân hàng hỗ trợ.

> **V1** · QR có số tiền, xác nhận thủ công · **Enhance** · tự động xác nhận

### E1-Q01.5 — Kiểm tra chuyển khoản thế nào?

**B.** Thu ngân chỉ xác nhận chuyển khoản sau khi thấy tiền trong tài khoản hoặc thông báo ngân hàng của quán. Màn hình xác nhận nhắc điều này và không xem ảnh chụp của khách là bằng chứng. Doanh nghiệp tự chuẩn bị cách xem tiền vào mà không kèm quyền chuyển tiền. Tổng kết ngày liệt kê các khoản chuyển khoản theo số tiền và mã đơn để đối chiếu sau.

> **V1** · Thu ngân kiểm tra · **Enhance** · tự đối chiếu với ngân hàng

### E1-Q01.6 — Chọn sai phương thức thì sửa thế nào?

**B.** Thu ngân yêu cầu sửa kèm lý do, người có tùy chọn duyệt chênh lệch ca duyệt (BR-575). Tính lại số tiền mặt phải có của ca. Nếu ca đã đóng, gửi chênh lệch xem xét lại như tại BR-586. Giữ cả hai phương thức trong lịch sử. Không sửa được số tiền và thời gian đã ghi.

> **V1**

### E1-Q01.7 — Đã xác nhận nhưng không nhận được tiền thì sao?

**B.** Accountant hoặc Branch Manager đánh dấu khoản thanh toán chưa nhận được, kèm lý do. Đơn vẫn đóng, số tiền chuyển sang nhóm chưa thu, gắn với ca và thu ngân. Khi tiền đến sau, đánh dấu đã nhận. Hệ thống không bao giờ tự trừ lương. Quy tắc áp dụng cho mọi phương thức ngoài tiền mặt.

> **V1**

### E1-Q01.8 — Hoàn một phần thế nào?

**B.** Hoàn theo món đã chọn hoặc theo số tiền, có duyệt theo BR-587. Món được hoàn theo số tiền thực trả sau giảm giá. Tổng các lần hoàn của một đơn không vượt số đã trả, đơn hiện đã hoàn một phần hoặc toàn bộ. Ghi phương thức hoàn. Tiền mặt trừ vào ca đang mở của người yêu cầu. Với chuyển khoản, người có quyền chuyển thực hiện tại ngân hàng và ghi mã giao dịch. BR-799 quy định khoản hoàn do nền tảng giao hàng thực hiện.

> **V1**
