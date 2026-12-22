# J.1 — Báo cáo vận hành (M46)

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [I.1](../I-workforce-and-chains/01-workforce-and-chain-operations.md)

## J1-Q01 — Báo cáo vận hành · Đang thảo luận

Các phương án dưới đây chưa chốt. Đợt 1 gồm báo cáo ngày và hoàn tiền. Đợt 2 thêm đơn nền tảng và so sánh chi nhánh.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| J1-Q01.1 | Xem gì mỗi ngày? | Chỉ tổng kết cuối ngày | Theo ngày kinh doanh, số đơn đã thanh toán, tiền bán sau giảm giá trước hoàn, tiền hoàn và tiền bán sau hoàn. Tách đơn chưa trả và khoản chưa thu được | Tùy chỉnh bảng điều khiển |
| J1-Q01.2 | Đơn nền tảng? | Giá tại quán | Tiền khách trả trên nền tảng, tách phí và tiền thực nhận | Chỉ tiền thực nhận |
| J1-Q01.3 | Ngày ghi hoàn tiền? | Ngày bán nếu kỳ còn mở | Ngày hoàn, liên kết đơn gốc | Chỉ hiện trong đơn |
| J1-Q01.4 | So sánh chi nhánh? | Mở từng chi nhánh | Cùng kỳ theo chi nhánh và kênh, chỉ mở đơn nếu có quyền. Lọc quyền trước khi tính tổng (BR-488, BR-530) | Xếp hạng, bộ lọc tùy chỉnh và gửi định kỳ |

**Ví dụ phương án B** · Đơn GrabFood giá tại quán 40.000đ được ghi nhận 50.000đ tiền bán khi khách trả số đó. Đối soát ghi riêng phí 12.500đ và thực nhận 37.500đ, không cộng thêm tiền bán hay tiền mặt trong két (BR-770, BR-725). Đơn 100.000đ thứ Hai được hoàn 30.000đ thứ Ba vẫn giữ nguyên số bán thứ Hai. Nếu không có đơn khác, thứ Ba hiện −30.000đ và hai ngày cộng lại còn 70.000đ.

**Enhance** · Đề xuất bảng điều khiển tùy chỉnh, phân tích nâng cao và gửi báo cáo định kỳ.
