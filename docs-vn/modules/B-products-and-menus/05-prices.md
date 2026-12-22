# B.5 — Giá bán

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [B.1](01-products.md) · [B.2](02-variants-and-options.md) · [B.3](03-combos.md)

B.5 thuộc M10. B.5 không mở lại giá thương hiệu và chi nhánh (BR-548), duyệt giá (BR-553), thay đổi áp dụng ngay (BR-551), giữ giá trên món đã gọi (BR-552) hay giá của size, tùy chọn và combo (BR-647, BR-653). Bảng giá theo giờ, kênh hoặc ngày lễ vẫn thuộc Enhance. Giảm giá thuộc M13 và M32, cách tính thuế thuộc M21.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| B5-Q01 | Giá bán có ý nghĩa gì và phòng tránh nhầm lẫn thế nào? | Đã chốt · BR-663–BR-668 |

## B5-Q01 — Quy tắc giá bán · **V1 + Enhance**

Phần việc này thuộc đợt 1, trừ đổi giá hàng loạt tại BR-666 thuộc đợt 2.

### B5-Q01.1 — Giá hiển thị đã gồm thuế chưa?

**B.** Rồi. Giá trên menu là số tiền khách trả. BR-707–BR-712 tách phần thuế cho hóa đơn và báo cáo. Kiểm tra thuế suất, đối tượng chịu thuế, cách ghi hóa đơn theo quy định hiện hành trước khi phát hành.

> **V1**

### B5-Q01.2 — Số tiền nào hợp lệ?

**B.** Giá món, size và combo là số nguyên đồng lớn hơn 0. Phụ thu tùy chọn và số tiền cộng thêm trong combo được phép bằng 0đ. Cảnh báo khi số tiền không tròn 500đ và vẫn cho lưu. Không dùng giá 0đ để tặng món. BR-675 quy định cách tặng món.

> **V1**

### B5-Q01.3 — Phát hiện thay đổi bất thường thế nào?

**B.** Khi giá mới chênh quá 50% so với giá hiện tại, cảnh báo cho cả người đề xuất và người duyệt kèm giá cũ, giá mới và phần trăm. Người duyệt phải xác nhận riêng cảnh báo đó. Quy tắc áp dụng cho món, size, phụ thu, combo và giá riêng tại chi nhánh. BR-669 áp dụng cho giá đặt lần đầu.

> **V1**

### B5-Q01.4 — Đổi giá nhiều món cùng lúc thế nào?

**B.** Product Manager chọn các món, tăng hoặc giảm theo số tiền hay phần trăm và chọn cách làm tròn. Màn hình xem trước hiện từng kết quả như bảng dưới, kèm giá riêng của chi nhánh và combo không tự đổi. Gửi duyệt một lần, người duyệt được bỏ từng món khỏi danh sách. Phần việc này thuộc đợt 2.

| Món | Giá cũ | Tăng 10% | Làm tròn 1.000đ |
|---|---:|---:|---:|
| Cà phê sữa | 30.000đ | 33.000đ | 33.000đ |
| Bạc xỉu | 32.000đ | 35.200đ | 35.000đ |
| Trà đào | 38.000đ | 41.800đ | 42.000đ |

> **V1** · Đổi hàng loạt có xem trước · **Enhance** · nhập từ bảng tính và lên lịch đổi giá

### B5-Q01.5 — Giá tại chỗ và mang đi có khác nhau không?

**A.** V1 dùng chung một giá cho cả hai hình thức phục vụ. Quán thu phí bao bì có thể tạo một tùy chọn có phụ thu theo BR-647.

> **V1** · Một giá · **Enhance** · giá theo hình thức phục vụ

### B5-Q01.6 — V1 có hỗ trợ món thời giá không?

**A.** Không. Khi giá nhập thay đổi, chi nhánh dùng giá riêng theo BR-548 và chờ duyệt. Không ai được nhập giá khi đang ghi đơn. BR-770 cho phép nhập tổng tiền của đơn nền tảng.

> **V1** · Chỉ dùng giá đã duyệt · **Enhance** · thời giá đi cùng bán theo cân

## Quyết định từ rà soát nhóm B · **V1**

Các quyết định này khép những tình huống trong [rà soát nhóm B](../../B-review.md).

### B5-R01 — Phát hiện giá nhập sai lần đầu thế nào?

**B.** Với giá đặt lần đầu, hiện giá thấp nhất và cao nhất trong cùng danh mục. Khi giá mới thấp hơn một nửa giá thấp nhất hoặc cao hơn gấp đôi giá cao nhất, cảnh báo cho người đề xuất và người duyệt, người duyệt phải xác nhận riêng như tại BR-665. Khi danh mục chưa có giá nào khác, ghi rõ là không có gì để so sánh.

> **V1**

### B5-R02 — Phát hiện giá combo lỗi thời thế nào?

**B.** Khi giá một thành phần đổi, liệt kê các combo bị ảnh hưởng và báo cho Product Manager. Cảnh báo khi combo bằng hoặc đắt hơn tổng các thành phần rẻ nhất được phép khi mua lẻ tại quán đó. Không tự đổi giá combo. Phần việc này thuộc đợt 2.

> **V1**
