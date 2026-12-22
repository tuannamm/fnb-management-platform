# E.4 — Công nợ và đối soát

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [E.1](01-payments.md) · [E.3](03-income-and-expenses.md)

E.4 thuộc M24. E.4 không mở lại quỹ và duyệt phiếu chi (BR-714–BR-715), chuyển khoản không nhận được (BR-705), danh mục nhà cung cấp dùng chung (BR-523–BR-524) hay nội dung Accountant được xuất (BR-506). Cách đặt và nhận hàng thuộc M27–M28.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| E4-Q01 | Quán theo dõi nợ và đối chiếu số liệu với tiền thật thế nào? | Đã chốt · BR-721–BR-727 |

## E4-Q01 — Công nợ và đối soát · **V1 + Enhance**

Phần việc này thuộc đợt 2.

### E4-Q01.1 — V1 có theo dõi nợ nhà cung cấp không?

**B.** Có. Ghi khoản nợ khi nhận hàng hoặc nhập hóa đơn mà chưa trả đủ, gồm nhà cung cấp, số tiền và hạn thanh toán. Liệt kê theo ngày đến hạn và hiện rõ khoản quá hạn. Số tiền và giá nhập là trường được bảo vệ (BR-524), nên người chỉ có vai trò kho không thấy. BR-746 quy định số tiền khi hóa đơn lệch với hàng.

> **V1** · Nợ kèm hạn thanh toán · **Enhance** · hạn mức nợ và nhắc tự động

### E4-Q01.2 — Trả nợ nhà cung cấp thế nào?

**B.** Một lần trả thanh toán được một phần hoặc nhiều hóa đơn của cùng nhà cung cấp, như ví dụ dưới. Đây là phiếu chi, cần chọn quỹ và được duyệt (BR-715). Từ chối số tiền vượt khoản nợ, trừ khi ghi rõ là ứng trước để trừ vào hóa đơn sau. Trả nợ không làm chi phí bị tính hai lần.

| Hóa đơn của nhà cung cấp sữa | Còn nợ | Lần trả 25.000.000đ |
|---|---:|---:|
| Ngày 05 | 18.000.000đ | 18.000.000đ |
| Ngày 20 | 22.000.000đ | 7.000.000đ |
| Còn phải trả | | 15.000.000đ |

> **V1**

### E4-Q01.3 — Khách có được mua nợ không?

**A.** Không. Mọi đơn phải được trả đủ hoặc hủy (BR-567, BR-700).

> **V1** · Trả đủ · **Enhance** · khách có tên mua nợ

### E4-Q01.4 — Đối chiếu chuyển khoản với ngân hàng thế nào?

**B.** Accountant so các khoản chuyển đã ghi trong một khoảng thời gian với sao kê và đánh dấu từng khoản khớp. Khoản có trên hệ thống mà không có trên sao kê thì đánh dấu chưa nhận được (BR-705). Khoản có trên sao kê mà không có trên hệ thống thì ghi vào danh sách cần tìm hiểu kèm số tiền, ngày và ghi chú. Hiện tỷ lệ đã đối chiếu của khoảng thời gian.

> **V1** · Đối chiếu thủ công · **Enhance** · nhập sao kê và tự khớp

### E4-Q01.5 — Xử lý phí thẻ và ví thế nào?

**B.** Accountant ghi khoản kết toán cho một phương thức và khoảng thời gian, gồm tổng tiền, phí và số thực nhận như ví dụ dưới. Phí được ghi là chi phí, số thực nhận vào quỹ ngân hàng. Hiện phần chênh khi tổng tiền không bằng các khoản thanh toán đã ghi.

| Khoản kết toán máy cà thẻ | Số tiền |
|---|---:|
| Tổng khách đã trả | 10.000.000đ |
| Phí ngân hàng, ghi là chi phí | − 150.000đ |
| Thực nhận vào tài khoản | 9.850.000đ |

> **V1** · Kết toán thủ công, gồm cả nền tảng giao hàng (BR-770) · **Enhance** · nhập kết toán tự động từ nền tảng

### E4-Q01.6 — Có khóa sổ tháng không?

**B.** Accountant có phạm vi bao gồm chủ thể pháp lý được khóa sổ tháng cho chủ thể đó. Trước khi khóa, liệt kê ca chưa đóng, chứng từ chờ duyệt, khoản chuyển chưa đối chiếu, hóa đơn chưa lập được, phiếu nhập hàng chưa có giá (BR-745) và phiếu hao hụt chưa xem xét (BR-757). Chỉ khóa được sau khi hết thời gian nhập bù tại BR-582. Sau đó không lập, sửa hoặc đảo chứng từ mang ngày của tháng đã khóa, việc sửa sai mang ngày hiện tại. Mở khóa cần lý do và người khác duyệt, trừ ngoại lệ tại BR-517. Khóa sổ không bao giờ chặn bán hàng.

> **V1**

### E4-Q01.7 — V1 cung cấp file nào cho kế toán?

**B.** Cung cấp các file CSV cố định dưới đây theo khoảng thời gian, trong phạm vi của người xuất. Việc xuất theo BR-506 và quy tắc xác minh tại BR-511. Các file không chứa thông tin liên hệ của khách. BR-801 thêm trường vào file bán hàng và file thanh toán.

| File | Nội dung | Không có |
|---|---|---|
| Bán hàng | Đơn, món, giảm giá, thuế, chi nhánh | Ghi chú và dấu dị ứng |
| Thanh toán | Đơn, phương thức, số tiền, ca, hoàn tiền | Số tài khoản của khách |
| Hóa đơn | Số hóa đơn, mã tra cứu, trạng thái, số tiền | Email người mua |
| Thu chi | Quỹ, nhóm, số tiền, trạng thái | File đính kèm |
| Công nợ | Nhà cung cấp, hóa đơn, còn nợ, hạn | Tài khoản ngân hàng của nhà cung cấp |

> **V1** · File CSV cố định · **Enhance** · kết nối thẳng phần mềm kế toán

## Quyết định từ rà soát nhóm D và E · **V1**

Các quyết định này khép những tình huống trong [rà soát nhóm D và E](../../E-review.md).

### E4-R01 — Khách chuyển sai số tiền thì sao?

**B.** Ghi đúng số tiền đã đến. Khi thiếu, thu phần còn lại bằng phương thức bất kỳ trong cùng lần xác nhận (BR-700). Khi thừa, ghi tổng đơn là doanh thu và phần thừa là tiền của khách cần trả lại. Việc trả lại cần duyệt theo BR-587, không làm giảm doanh thu và không đổi hóa đơn. Hiện tiền khách chưa trả lại trong tổng kết ngày. Phần việc này thuộc đợt 1.

> **V1**

### E4-R02 — Cấp nhiều tùy chọn duyệt mà không nhầm lẫn thế nào?

**B.** Hiện các bộ gợi ý dưới đây khi Organization Admin cấp tùy chọn duyệt. Gợi ý "Duyệt tại quán" khi gán Branch Manager, mở rộng BR-588. Organization Admin bỏ được từng tùy chọn trước khi xác nhận. Bộ gợi ý chỉ giúp cấp quyền. Từng tùy chọn vẫn được lưu, kiểm tra, ghi nhật ký và thu hồi riêng, và việc đổi bộ gợi ý về sau không tự cấp thêm quyền. Phần việc này thuộc đợt 1.

| Bộ gợi ý | Tùy chọn |
|---|---|
| Duyệt tại quán | Hủy món, giảm giá, hoàn tiền, chênh lệch ca, chênh lệch kho |
| Duyệt tài chính | Phiếu chi, cấu hình thuế, sửa hóa đơn, mở lại sổ tháng |
| Ngoài cả hai bộ | Duyệt giá, xem giá vốn |

> **V1**
