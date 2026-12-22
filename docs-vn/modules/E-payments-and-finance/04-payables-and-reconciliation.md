# E.4 — Công nợ và đối soát

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [E.1](01-payments.md) · [E.3](03-income-and-expenses.md)

E.4 thuộc M24. E.4 không mở lại quỹ và duyệt phiếu chi (BR-714–BR-715), chuyển khoản không nhận được (BR-705), danh mục nhà cung cấp dùng chung (BR-523–BR-524) hay nội dung Accountant được xuất (BR-506). Cách đặt và nhận hàng thuộc M27–M28.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| E4-Q01 | Quán theo dõi nợ và đối chiếu số liệu với tiền thật thế nào? | Đang thảo luận |

## E4-Q01 — Công nợ và đối soát · Đang thảo luận

Các phương án dưới đây là đề xuất. Chưa có nội dung nào là yêu cầu đã chốt. Đề xuất xếp phần việc này vào đợt 2.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| E4-Q01.1 | V1 có theo dõi nợ nhà cung cấp không? | Không | Có, từ hàng đã nhận và hóa đơn chưa trả, kèm hạn thanh toán | Thêm hạn mức nợ và nhắc tự động |
| E4-Q01.2 | Trả nợ nhà cung cấp thế nào? | Trả đủ từng hóa đơn | Một lần trả được cho một phần hoặc nhiều hóa đơn, có duyệt | Tự động từ ngân hàng |
| E4-Q01.3 | Khách có được mua nợ không? | Không, mọi đơn phải trả đủ | Có, với khách có tên | Có, kèm hạn mức và lãi |
| E4-Q01.4 | Đối chiếu chuyển khoản với ngân hàng thế nào? | Không đối chiếu | Accountant đánh dấu từng khoản đã ghi theo sao kê, phần còn lại được liệt kê | Nhập sao kê và tự khớp |
| E4-Q01.5 | Xử lý phí thẻ và ví thế nào? | Bỏ qua | Khoản kết toán ghi tổng tiền, phí là chi phí và số thực nhận | Tính theo hợp đồng |
| E4-Q01.6 | Có khóa sổ tháng không? | Không bao giờ | Accountant khóa sổ, sửa sai sau đó ghi vào tháng hiện tại | Tự động khóa |
| E4-Q01.7 | V1 cung cấp file nào cho kế toán? | Không có | File CSV cố định về bán hàng, thanh toán, hóa đơn, thu chi và công nợ | Kết nối thẳng phần mềm kế toán |

**Enhance** · Hạn mức nợ, nhắc nợ, nhập và tự khớp sao kê, khách mua nợ, kết toán với nền tảng giao hàng và kết nối kế toán.
