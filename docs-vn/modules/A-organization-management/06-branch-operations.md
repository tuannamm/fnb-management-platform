# A.6 — Mô hình vận hành chi nhánh

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.6 quy định một chi nhánh vận hành trong ngày thế nào với phạm vi bán hàng V1 tại BR-564. Chi tiết đơn hàng, thanh toán và ca thuộc M13, M20 và M22. A.6 không mở lại giờ chốt ngày (BR-37), giờ hoạt động tại quán (BR-499) hay tạm dừng món (BR-502).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| A6-Q01 | Ai ghi món, ai nhận tiền và đơn đi qua quán thế nào? | Đang thảo luận |
| A6-Q02 | Mở ca, đóng ca và đối chiếu tiền mặt thế nào? | Dự kiến |
| A6-Q03 | Xử lý thế nào khi quán tạm dừng, đóng sớm hoặc mất mạng? | Dự kiến |

## A6-Q01 — Vai trò bán hàng và luồng phục vụ · Đang thảo luận

Các phương án dưới đây là đề xuất. Chưa có nội dung nào là yêu cầu đã chốt.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| A6-Q01.1 | Thu ngân có được tạo đơn không? | Không, chỉ nhận tiền | Có, tạo đơn và nhận tiền | Có, và duyệt cả việc hủy |
| A6-Q01.2 | Phục vụ thấy những đơn nào? | Chỉ đơn mình tạo | Mọi đơn đang mở tại quán | Mọi đơn và doanh thu của quán |
| A6-Q01.3 | Khách trả tiền khi nào? | Luôn trả trước khi làm món | Theo hình thức phục vụ: tại chỗ trả sau, mang đi trả trước | Nhân viên tự quyết từng đơn |
| A6-Q01.4 | Quầy pha chế biết phải làm món gì bằng cách nào? | Gọi miệng hoặc ghi giấy | Danh sách món cần làm dùng chung trên màn hình web | Màn hình bếp có chia trạm và in phiếu |
| A6-Q01.5 | V1 quản lý bàn thế nào? | Ghi chú trên đơn | Danh sách bàn đơn giản theo chi nhánh | Sơ đồ bàn kèm đặt chỗ |
| A6-Q01.6 | Ai được hủy món? | Bất kỳ ai, bất kỳ lúc nào | Người tạo khi chưa gửi, sau đó cần người có tùy chọn duyệt hủy kèm lý do | Không ai được hủy sau khi gửi |
| A6-Q01.7 | Nhận tiền có phải quyền nhạy cảm theo BR-508 không? | Có, áp dụng đầy đủ | Không với thanh toán thường, có với hoàn tiền và hủy đơn đã trả | Không kiểm soát |

**Enhance** · Màn hình bếp và in phiếu, sơ đồ bàn và đặt chỗ, tách gộp đơn và chuyển nhanh giữa các nhân viên trên một thiết bị.
