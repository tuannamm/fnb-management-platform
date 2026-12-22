# C.1 — Đơn hàng

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [A.6](../A-organization-management/06-branch-operations.md) · [Rà soát nhóm B](../../B-review.md)

C.1 thuộc M13 trong phạm vi bán hàng V1 (BR-564). C.1 không mở lại người tạo đơn và nhận tiền (BR-565), thời điểm thanh toán (BR-567), danh sách cần làm (BR-568), hủy món đã gửi (BR-570), hoàn tiền (BR-587), nhập bù (BR-582) hay giữ giá trên món đã gọi (BR-552).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| C1-Q01 | Đơn hàng bắt đầu, thay đổi và kết thúc thế nào? | Đang thảo luận |

## C1-Q01 — Vòng đời đơn hàng · Đang thảo luận

Các phương án dưới đây là đề xuất. Chưa có nội dung nào là yêu cầu đã chốt. Mọi phần việc V1 của chủ đề này thuộc đợt 1.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| C1-Q01.1 | Thể hiện trạng thái đơn thế nào? | Một trạng thái cho tất cả | Mở, đã đóng hoặc đã hủy, theo dõi riêng thanh toán và chế biến | Trạng thái do từng quán tự đặt |
| C1-Q01.2 | Đánh số đơn thế nào? | Một mã dài | Số ngắn đếm lại mỗi ngày kinh doanh, kèm mã cố định | Không có số |
| C1-Q01.3 | Khách đổi sang bàn khác được không? | Chưa có trong V1 | Được, chuyển đơn đang mở sang bàn trống | Thêm cả gộp bàn và tách hóa đơn |
| C1-Q01.4 | Đổi món sau khi gửi thế nào? | Sửa tự do | Được khi món chưa làm xong và số tiền không giảm, còn lại cần duyệt | Không bao giờ |
| C1-Q01.5 | Giảm giá và tặng món thế nào? | Chưa có trong V1 | Giảm số tiền, phần trăm hoặc tặng món, có lý do cố định và người duyệt | Thu ngân tự quyết |
| C1-Q01.6 | Gửi đơn hai lần thì sao? | Tạo hai đơn | Cùng một lần gửi chỉ tạo một đơn | Nhân viên tự kiểm tra |
| C1-Q01.7 | Khách bỏ đi không trả tiền thì sao? | Đơn vẫn mở | Hủy có duyệt và tính là khách bỏ đi | Xóa đơn |

**Enhance** · Gộp bàn, tách hóa đơn, chuyển món giữa các đơn, hẹn giờ chế biến, mã khuyến mãi và khuyến mãi tự động.
