# F.3 — Nhập mua và cấp hàng

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [F.1](01-materials.md) · [F.2](02-recipes-and-stock-deduction.md) · [E.4](../E-payments-and-finance/04-payables-and-reconciliation.md)

F.3 thuộc M28 và phần cấp hàng của M27. F.3 không mở lại yêu cầu cấp hàng thủ công (BR-82), một chứng từ điều chuyển dùng chung (BR-525), việc ẩn số lượng của kho cấp (BR-529), giá nhập được bảo vệ (BR-505, BR-524), nợ nhà cung cấp (BR-721–BR-722), mục tạm (BR-735) hay các tuyến điều chuyển trong V1 (BR-75). Quy tắc cấp hàng theo nguyên liệu, lịch và đặt hàng tự động vẫn thuộc Enhance (BR-81–BR-83).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| F3-Q01 | Hàng từ nhà cung cấp và kho tổng về quán thế nào? | Đang thảo luận |

## F3-Q01 — Nhập mua và cấp hàng · Đang thảo luận

Các phương án dưới đây là đề xuất. Chưa có nội dung nào là yêu cầu đã chốt. Đề xuất xếp phần việc này vào đợt 2.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| F3-Q01.1 | Ghi nhận hàng mua thế nào? | Chỉ ghi phiếu chi, không ghi hàng | Phiếu nhập hàng khi giao, không cần đơn đặt trước | Đơn đặt mua được duyệt trước mỗi lần giao |
| F3-Q01.2 | Ai nhập giá mua? | Nhân viên kho nhập tất cả | Nhân viên kho nhập số lượng, người được xem giá bổ sung giá sau | Chỉ tăng tồn khi đã có giá |
| F3-Q01.3 | Hóa đơn lệch với hàng thì sao? | Theo hóa đơn | Tồn và nợ theo hàng thực nhận, phần lệch được liệt kê đến khi xử lý xong | Từ chối cả chuyến |
| F3-Q01.4 | Mua chợ bằng tiền mặt ghi thế nào? | Nhập riêng phiếu nhập và phiếu chi | Một phiếu nhập, tự tạo phiếu chi liên kết chờ duyệt | Chỉ ghi phiếu chi |
| F3-Q01.5 | Yêu cầu cấp hàng có cần duyệt tại chi nhánh không? | Có, trước khi gửi tới kho tổng | Không, kho cấp quyết định gửi bao nhiêu | Các bước duyệt do từng doanh nghiệp cấu hình |
| F3-Q01.6 | Kho tổng không đủ hàng thì sao? | Từ chối cả yêu cầu | Gửi phần đang có, hiện phần thiếu và đóng yêu cầu | Giữ phần còn lại để gửi sau hoặc lấy từ kho khác |
| F3-Q01.7 | Chi nhánh nhận ít hơn số đã gửi thì sao? | Chi nhánh nhận theo số đã gửi | Chỉ cộng số đếm được, người duyệt xử lý phần còn lại | Từ chối cả chuyến |
| F3-Q01.8 | Trả hàng nhà cung cấp và phiếu nhập sai xử lý thế nào? | Sửa phiếu cũ | Chứng từ liên kết có lý do và được duyệt, phiếu cũ giữ nguyên | Chưa hỗ trợ trong V1 |

**Enhance** · Đơn đặt mua có duyệt, bảng giá và so sánh giá, đánh giá nhà cung cấp, lịch giao, nhiều lần giao cho một yêu cầu và trả hàng từ chi nhánh về kho tổng.
