# F.4 — Kiểm kê và hao hụt

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [F.1](01-materials.md) · [F.2](02-recipes-and-stock-deduction.md) · [F.3](03-purchases-and-replenishment.md)

F.4 thuộc phần kiểm kê của M27. F.4 không mở lại người được kiểm kê (BR-504), tùy chọn duyệt chênh lệch kho (BR-516), hao hụt từ món đã hủy (BR-739), tồn âm khi bán (BR-740) hay chênh lệch điều chuyển (BR-750).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| F4-Q01 | Quán phát hiện và giải thích hàng bị thiếu thế nào? | Đang thảo luận |

## F4-Q01 — Kiểm kê và hao hụt · Đang thảo luận

Các phương án dưới đây là đề xuất. Chưa có nội dung nào là yêu cầu đã chốt. Đề xuất xếp phần việc này vào đợt 2.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| F4-Q01.1 | Kiểm kê hàng nào và khi nào? | Toàn bộ, mỗi tháng một lần | Toàn bộ hoặc hàng được chọn, lúc nào cũng được, có gợi ý | Lịch tự động tạo phiếu kiểm |
| F4-Q01.2 | Người kiểm có thấy số trên hệ thống không? | Có, trong lúc kiểm | Chỉ sau khi gửi số đếm | Từng kho tự chọn |
| F4-Q01.3 | Có bán hàng trong lúc kiểm được không? | Không, phải ngừng bán | Có, mỗi loại hàng so với số ghi nhận tại lúc đếm | Chỉ kiểm sau giờ đóng cửa |
| F4-Q01.4 | Khi nào chênh lệch làm thay đổi tồn? | Ngay lập tức, không cần duyệt | Sau khi người khác duyệt | Dưới mức thì ngay, trên mức thì cần duyệt |
| F4-Q01.5 | Hàng hỏng hoặc đổ ghi thế nào? | Chỉ phát hiện khi kiểm kê | Phiếu hao hụt có lý do từ danh sách cố định | Không ghi |
| F4-Q01.6 | Phiếu hao hụt có cần duyệt không? | Có, trước khi đổi tồn | Tồn giảm ngay, người duyệt xem xét sau | Không cần xem xét |
| F4-Q01.7 | Hàng không có công thức như khăn giấy tính mức dùng thế nào? | Phiếu xuất cho mỗi lần dùng | Hàng được đánh dấu thì chênh lệch khi kiểm là mức dùng bình thường | Không theo dõi |
| F4-Q01.8 | Báo cáo sử dụng hiện những gì? | Chỉ số tồn hiện tại | Số phải còn và số đếm được giữa hai lần kiểm, kèm phần chưa rõ nguyên nhân | Tự động tìm nguyên nhân từng chênh lệch |

**Enhance** · Lịch kiểm kê, duyệt theo giá trị, quét mã vạch, kiểm theo khu vực trong kho và tự cảnh báo hao hụt bất thường.
