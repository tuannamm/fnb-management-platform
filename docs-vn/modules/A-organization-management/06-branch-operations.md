# A.6 — Mô hình vận hành chi nhánh

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.6 quy định một chi nhánh vận hành trong ngày thế nào với phạm vi bán hàng V1 tại BR-564. Chi tiết đơn hàng, thanh toán và ca thuộc M13, M20 và M22. A.6 không mở lại giờ chốt ngày (BR-37), giờ hoạt động tại quán (BR-499) hay tạm dừng món (BR-502).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| A6-Q01 | Ai ghi món, ai nhận tiền và đơn đi qua quán thế nào? | Đã chốt · BR-565–BR-571 |
| A6-Q02 | Mở ca, đóng ca và đối chiếu tiền mặt thế nào? | Đang thảo luận |
| A6-Q03 | Xử lý thế nào khi quán tạm dừng, đóng sớm hoặc mất mạng? | Dự kiến |

## A6-Q01 — Vai trò bán hàng và luồng phục vụ · **V1 + Enhance**

### A6-Q01.1 — Thu ngân có được tạo đơn không?

**B.** Có. Thu ngân tạo đơn và xác nhận thanh toán. Phục vụ tạo đơn và gọi thêm món nhưng không xác nhận thanh toán. Cả hai có phạm vi chi nhánh và một người được giữ cả hai. Hai vai trò không có các quyền đánh dấu gạch ngang dưới đây.

| Việc | Phục vụ | Thu ngân |
|---|:---:|:---:|
| Tạo đơn, gọi thêm món | ✅ | ✅ |
| Xác nhận đã nhận tiền | — | ✅ |
| Duyệt hủy món đã gửi | — | — |
| Đổi giá | — | — |

> **V1**

### A6-Q01.2 — Phục vụ thấy những đơn nào?

**B.** Phục vụ và Thu ngân thấy mọi đơn đang mở tại chi nhánh của mình và được làm tiếp đơn do người khác tạo. Ghi lại người thực hiện từng thao tác. Phục vụ không thấy tổng doanh thu và đơn của chi nhánh khác.

> **V1**

### A6-Q01.3 — Khách trả tiền khi nào?

**B.** Đặt thời điểm thanh toán theo hình thức phục vụ. Mặc định tại chỗ trả sau, mang đi trả trước. Branch Manager được đổi cho quán. Với trả trước, món chỉ được gửi pha chế sau khi xác nhận đã nhận tiền. Với trả sau, đơn không đóng được khi chưa trả tiền hoặc chưa hủy.

> **V1**

### A6-Q01.4 — Quầy pha chế biết phải làm món gì bằng cách nào?

**B.** Mỗi chi nhánh có một danh sách món cần làm dùng chung trên web, đơn cũ trước, gồm số lượng, tùy chọn, ghi chú và bàn. Phục vụ và Thu ngân được đánh dấu đã xong hoặc hoàn tác khi nhầm. Trong V1, người pha chế dùng một trong hai vai trò này.

> **V1** · Danh sách cần làm dùng chung · **Enhance** · màn hình bếp, chia trạm và in phiếu

### A6-Q01.5 — V1 quản lý bàn thế nào?

**B.** Branch Manager quản lý danh sách bàn đơn giản của quán. Mỗi bàn có tối đa một đơn đang mở và hiện trống hoặc đang dùng. Đơn tại chỗ phải chọn bàn khi quán có danh sách bàn. Quán không có bàn thì không cần danh sách.

> **V1** · Danh sách bàn · **Enhance** · sơ đồ, đặt chỗ, chuyển và gộp bàn

### A6-Q01.6 — Ai được hủy món?

**B.** Nhân viên được bỏ món khi chưa gửi pha chế. Sau khi gửi, việc hủy cần lý do và người có tùy chọn duyệt hủy món theo BR-516 duyệt. Người yêu cầu không được tự duyệt, trừ ngoại lệ tại BR-517. Giữ món đã hủy, lý do, người yêu cầu và người duyệt trong lịch sử đơn.

> **V1**

### A6-Q01.7 — Nhận tiền có phải quyền nhạy cảm theo BR-508 không?

**B.** Xác nhận nhận tiền cho đơn bán hàng tại chi nhánh được giao là quyền thông thường. Thu ngân dùng hạn phiên của nhân viên thông thường là 30 phút không hoạt động và tối đa 12 giờ, MFA là tùy chọn. Hoàn tiền, hủy đơn đã trả và phiếu thu chi ngoài đơn vẫn là quyền nhạy cảm. Quyết định này sửa BR-508.

> **V1**

## A6-Q02 — Ca bán hàng và tiền mặt · Đang thảo luận

Các phương án dưới đây là đề xuất. Chưa có nội dung nào là yêu cầu đã chốt.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| A6-Q02.1 | Ca thuộc về ai? | Cả chi nhánh | Một thu ngân với một ngăn tiền | V1 không có ca |
| A6-Q02.2 | Khi nào phải mở ca? | Không bắt buộc | Trước khi xác nhận bất kỳ khoản thanh toán nào, kèm tiền đầu ca | Chỉ khi nhận tiền mặt |
| A6-Q02.3 | Kiểm đếm tiền khi đóng ca thế nào? | Cho xem số phải có trước | Thu ngân nhập số đếm được trước khi thấy số phải có | Không kiểm đếm |
| A6-Q02.4 | Tiền bị lệch thì xử lý ra sao? | Thu ngân sửa số đếm cho khớp | Ghi nhận kèm lý do và người có quyền duyệt xem xét | Tự động trừ lương |
| A6-Q02.5 | Đơn chưa trả khi đóng ca thì sao? | Không cho đóng ca | Giữ mở tại quán và tính vào ca thu tiền | Tự động hủy |
| A6-Q02.6 | Có được lấy hoặc thêm tiền vào ngăn kéo giữa ca không? | Được, không cần ghi | Được, ghi kèm lý do và gửi xem xét | Không bao giờ |
| A6-Q02.7 | Thu ngân quên đóng ca thì sao? | Hệ thống tự đóng, coi như không lệch | Ca vẫn mở và được nhắc, quản lý kiểm đếm rồi đóng thay | Ca mới thay luôn ca cũ |

**Enhance** · Nhiều thu ngân dùng chung ngăn tiền, ngưỡng chênh lệch, đếm theo mệnh giá, in báo cáo cuối ca và tự đối chiếu ngân hàng.
