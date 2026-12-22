# C.1 — Đơn hàng

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [A.6](../A-organization-management/06-branch-operations.md) · [Rà soát nhóm B](../../B-review.md)

C.1 thuộc M13 trong phạm vi bán hàng V1 (BR-564). C.1 không mở lại người tạo đơn và nhận tiền (BR-565), thời điểm thanh toán (BR-567), danh sách cần làm (BR-568), hủy món đã gửi (BR-570), hoàn tiền (BR-587), nhập bù (BR-582) hay giữ giá trên món đã gọi (BR-552).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| C1-Q01 | Đơn hàng bắt đầu, thay đổi và kết thúc thế nào? | Đã chốt · BR-671–BR-677 |

## C1-Q01 — Vòng đời đơn hàng · **V1 + Enhance**

Phần việc này thuộc đợt 1.

### C1-Q01.1 — Thể hiện trạng thái đơn thế nào?

**B.** Theo dõi riêng đơn, thanh toán và từng món, theo bảng dưới. Hàng bán sẵn được tính là đã xong ngay khi gửi. Đơn đóng khi đã trả tiền và mọi món đã xong hoặc đã hủy. Đơn đã đóng không mở lại, sai sót sau đó được xử lý bằng hoàn tiền (BR-587). BR-690 quy định món chưa ai đánh dấu.

| Mặt | Giá trị |
|---|---|
| Đơn | Mở, đã đóng, đã hủy |
| Thanh toán | Chưa trả, đã trả, đã hoàn một phần, đã hoàn toàn bộ |
| Từng món | Chờ gửi, đang làm, đã xong, đã hủy |

> **V1** · Ba mặt trạng thái riêng · **Enhance** · hẹn giờ chế biến

### C1-Q01.2 — Đánh số đơn thế nào?

**B.** Mỗi đơn có số ngắn đếm lại từ 1 vào mỗi ngày kinh doanh tại từng chi nhánh, dùng để gọi khách. Kèm một mã cố định, duy nhất trong doanh nghiệp để tra cứu. Số của đơn đã hủy không dùng lại trong ngày.

> **V1**

### C1-Q01.3 — Khách đổi sang bàn khác được không?

**B.** Được. Phục vụ hoặc Thu ngân chuyển đơn đang mở sang một bàn trống trong cùng chi nhánh. Món, trạng thái và lịch sử giữ nguyên, danh sách cần làm hiện bàn mới. Quyết định này sửa BR-569.

> **V1** · Chuyển sang bàn trống · **Enhance** · gộp bàn, tách hóa đơn và chuyển món giữa các đơn

### C1-Q01.4 — Đổi món sau khi gửi thế nào?

**B.** Xét theo rủi ro như bảng dưới. Người có tùy chọn duyệt hủy món (BR-570) duyệt. Đánh dấu rõ món vừa đổi trong danh sách cần làm và giữ cả hai phiên bản trong lịch sử. Không đổi được món trên đơn đã trả tiền, trừ thay thành phần combo theo BR-656.

| Thay đổi | Món chưa xong | Món đã xong |
|---|---|---|
| Số tiền tăng hoặc giữ nguyên | Nhân viên đổi được | Cần duyệt |
| Số tiền giảm | Cần duyệt | Cần duyệt |
| Chỉ đổi ghi chú, ví dụ ít đá | Nhân viên đổi được | Không đổi được, gọi món mới |

> **V1**

### C1-Q01.5 — Giảm giá và tặng món thế nào?

**B.** Giảm đơn theo số tiền hoặc phần trăm, hoặc tặng món. Chọn lý do từ danh sách cố định như phục vụ chậm, món lỗi, khách quen hoặc nhân viên. Người có tùy chọn duyệt giảm giá theo BR-516 duyệt, người yêu cầu không được tự duyệt, trừ ngoại lệ tại BR-517. Khi lập báo cáo, chia mức giảm của đơn cho các món theo tỷ lệ số tiền. Bảng dưới nêu các quy tắc khác. Ghi nhật ký mọi lần giảm giá. BR-765 quy định khuyến mãi được duyệt trước.

| Quy tắc | Nội dung |
|---|---|
| Giá gốc | Vẫn ghi trên đơn, báo cáo tách riêng số đã giảm |
| Số lần | Mỗi đơn tối đa một mức giảm, có thể tặng thêm từng món |
| Giới hạn | Không giảm quá tổng đơn, giảm toàn bộ được xem là tặng cả đơn |
| Sau khi trả tiền | Không giảm nữa, dùng hoàn tiền (BR-587) |

> **V1** · Giảm giá có lý do và duyệt · **Enhance** · mã khuyến mãi và khuyến mãi tự động

### C1-Q01.6 — Gửi đơn hai lần thì sao?

**B.** Mỗi lần gửi có một mã riêng. Khi nhận lại cùng mã, máy chủ trả về kết quả trước đó và không tạo thêm gì. Áp dụng cho đơn mới, món gọi thêm, thanh toán, giảm giá và hoàn tiền. Đây là cách phần bán hàng đáp ứng BR-462. BR-691 quy định đơn thay đổi khi đang thu tiền.

> **V1**

### C1-Q01.7 — Khách bỏ đi không trả tiền thì sao?

**B.** Hủy đơn chưa trả với lý do "khách bỏ đi" và người duyệt theo BR-570. Món đã làm được tính là thất thoát, không tính doanh thu. Tổng kết ngày hiện số lần và giá trị khách bỏ đi, kèm nhân viên phục vụ và người yêu cầu.

> **V1**
