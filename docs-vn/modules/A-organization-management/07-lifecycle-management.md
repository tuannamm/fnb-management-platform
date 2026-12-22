# A.7 — Quản lý vòng đời

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.7 quyết định đơn vị, doanh nghiệp và dữ liệu kết thúc hoặc quay lại thế nào. A.7 không mở lại việc xóa bản nháp chưa dùng (BR-26, BR-44, BR-58, BR-78), xử lý số dư trước khi lưu trữ kho (BR-78), kết thúc làm việc (BR-267) hay tạm dừng ngắn (BR-580). Chuyển chi nhánh sang thương hiệu khác (BR-41) và chuyển nhượng sở hữu (A1-Q11) vẫn thuộc Enhance.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| A7-Q01 | Chi nhánh và thương hiệu đóng, lưu trữ và mở lại thế nào? | Đang thảo luận |
| A7-Q02 | Doanh nghiệp bị tạm ngưng, đóng hoặc khôi phục thế nào? | Dự kiến |
| A7-Q03 | Dữ liệu được giữ bao lâu và khi nào bị xóa? | Dự kiến |

## A7-Q01 — Đóng và lưu trữ đơn vị · Đang thảo luận

Các phương án dưới đây là đề xuất. Chưa có nội dung nào là yêu cầu đã chốt.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| A7-Q01.1 | Sửa quán hai tháng thì dùng trạng thái nào? | Lưu trữ rồi tạo chi nhánh mới | Tạm dừng dài ngày có ngày dự kiến, giữ nhân viên và cấu hình | Sửa giờ hoạt động thành không có |
| A7-Q01.2 | Phải xử lý gì trước khi lưu trữ chi nhánh? | Không cần gì | Đơn, ca, việc chờ duyệt, tồn kho và hàng đang chuyển | Chỉ cảnh báo |
| A7-Q01.3 | Ai được lưu trữ chi nhánh? | Branch Manager | Organization Admin, có xác minh riêng và lý do | Nền tảng |
| A7-Q01.4 | Quyền của nhân viên tại quán đó ra sao? | Giữ nguyên | Vai trò chỉ thuộc quán đó kết thúc, phân công khác và quan hệ làm việc giữ nguyên | Chấm dứt làm việc |
| A7-Q01.5 | Ai xem được dữ liệu của chi nhánh đã lưu trữ? | Không ai | Vai trò có phạm vi thương hiệu hoặc doanh nghiệp, chỉ xem | Mọi người từng xem được |
| A7-Q01.6 | Chi nhánh đã lưu trữ mở lại thế nào? | Chỉ bằng chi nhánh mới | Trở về bản nháp kèm lịch sử, rồi thiết lập và cấp vai trò lại | Khôi phục cùng mọi vai trò cũ |
| A7-Q01.7 | Lưu trữ thương hiệu thế nào? | Lưu trữ luôn mọi chi nhánh | Chỉ khi mọi chi nhánh đã được lưu trữ | Chuyển chi nhánh sang thương hiệu khác |

**Enhance** · Lên lịch lưu trữ, đóng nhiều chi nhánh cùng lúc, chuyển nhân viên và tồn kho trong một bước và chuyển chi nhánh giữa các thương hiệu.
