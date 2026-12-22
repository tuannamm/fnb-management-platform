# E.1 — Thanh toán

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [A.6](../A-organization-management/06-branch-operations.md) · [C.1](../C-sales-and-service/01-orders.md)

E.1 thuộc M20 trong phạm vi bán hàng V1 (BR-564). E.1 không mở lại người xác nhận thanh toán (BR-565), thời điểm thanh toán (BR-567), ca và kiểm đếm tiền (BR-572–BR-578), duyệt hoàn tiền (BR-587) hay thanh toán đúng một phiên bản đơn (BR-691). Cổng thanh toán, điểm, thẻ quà tặng và số dư trả trước vẫn thuộc Enhance.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| E1-Q01 | Khách trả tiền thế nào và sửa sai sót thanh toán ra sao? | Đang thảo luận |

## E1-Q01 — Thanh toán · Đang thảo luận

Các phương án dưới đây là đề xuất. Chưa có nội dung nào là yêu cầu đã chốt. Mọi phần việc V1 của chủ đề này thuộc đợt 1.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| E1-Q01.1 | V1 ghi nhận những phương thức nào? | Chỉ tiền mặt | Tiền mặt, chuyển khoản và phương thức khác do doanh nghiệp đặt tên, đều xác nhận thủ công | Cổng thanh toán |
| E1-Q01.2 | Một đơn trả bằng nhiều phương thức được không? | Không | Được, khi các phần cộng lại đúng bằng tổng | Mỗi khách trả món của mình |
| E1-Q01.3 | Hệ thống có hỗ trợ tính tiền thối không? | Không | Thu ngân nhập số khách đưa nếu cần và thấy tiền thối | Luôn bắt buộc nhập |
| E1-Q01.4 | V1 có hiện mã QR chuyển khoản không? | Mã in sẵn không có số tiền | Mã trên màn hình có số tiền và mã đơn, vẫn xác nhận thủ công | Mã tự động xác nhận |
| E1-Q01.5 | Kiểm tra chuyển khoản thế nào? | Ảnh chụp màn hình của khách là đủ | Thu ngân kiểm tra tài khoản của quán trước khi xác nhận | Không kiểm tra đến cuối tháng |
| E1-Q01.6 | Chọn sai phương thức thì sửa thế nào? | Sửa tự do | Sửa kèm lý do và người duyệt, tính lại ca | Không bao giờ |
| E1-Q01.7 | Chuyển khoản đã xác nhận nhưng không nhận được tiền thì sao? | Không ghi gì | Đánh dấu chưa nhận được, báo cáo là khoản chưa thu và gắn với ca | Xóa đơn |
| E1-Q01.8 | Hoàn một phần thế nào? | Chỉ hoàn toàn bộ | Theo món hoặc số tiền, không vượt số đã trả, có ghi phương thức | Số tiền bất kỳ do thu ngân chọn |

**Enhance** · Cổng thanh toán, tự đối chiếu với ngân hàng, tách hóa đơn theo khách, tiền tip, đặt cọc, điểm và thẻ quà tặng.
