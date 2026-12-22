# B.3 — Combo và set menu

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [B.1](01-products.md) · [B.2](02-variants-and-options.md)

B.3 thuộc M08. B.3 không mở lại việc duyệt giá và giá riêng theo chi nhánh (BR-548, BR-553), chọn món theo chi nhánh (BR-549), giữ giá trên món đã gọi (BR-552) hay duyệt hủy món và hoàn tiền (BR-570, BR-587).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| B3-Q01 | Combo được tạo, tính giá, chế biến và hoàn tiền thế nào? | Đã chốt · BR-651–BR-656 |

## B3-Q01 — Combo · **V1 + Enhance**

Phần việc này thuộc đợt 2.

### B3-Q01.1 — V1 hỗ trợ những combo nào?

**B.** Hỗ trợ combo cố định và combo có lựa chọn ở từng ô. Combo thuộc một thương hiệu, có danh mục, trạng thái và chi nhánh bán như một món (BR-640, BR-641, BR-549), và cần ít nhất hai ô.

> **V1** · Combo cố định và theo ô · **Enhance** · combo theo nhóm người hoặc khung giờ, buffet và gợi ý từ đơn

### B3-Q01.2 — Một ô lựa chọn gồm gì?

**B.** Mỗi ô liệt kê các món được phép kèm size, món mặc định nếu có và số tiền cộng thêm nếu có. Khách chọn đúng một món cho mỗi ô. Tùy chọn của món đã chọn vẫn theo nhóm và giới hạn riêng (BR-646). Combo không chứa combo khác.

> **V1** · Mỗi ô một món · **Enhance** · combo lồng trong combo

### B3-Q01.3 — Tính giá combo thế nào?

**B.** Combo có một giá, cộng thêm số tiền của món đã chọn và phụ thu của tùy chọn đã chọn. Giá combo và số tiền cộng thêm cần duyệt và được có giá trị riêng tại chi nhánh như các giá khác (BR-548, BR-553). Đổi giá lẻ của một thành phần không làm đổi giá combo. BR-670 phát hiện combo có giá lỗi thời.

| Khách chọn | Tính tiền |
|---|---:|
| Combo sáng | 45.000đ |
| Đổi sang trà sữa M | + 5.000đ |
| Thêm trân châu | + 5.000đ |
| Tổng | 55.000đ |

> **V1**

### B3-Q01.4 — Chia doanh thu cho từng món thế nào?

**B.** Chia giá combo theo tỷ lệ giá lẻ có hiệu lực tại quán lúc gọi. Làm tròn từng phần đến đồng gần nhất và cộng phần chênh còn lại vào thành phần có giá lẻ cao nhất, để tổng luôn bằng giá combo. Số tiền cộng thêm và phụ thu tính thẳng cho thành phần liên quan, không chia lại. Lưu kết quả trên đơn và không tính lại.

| Thành phần | Giá lẻ | Doanh thu phân bổ |
|---|---:|---:|
| Cà phê sữa M | 30.000đ | 24.545đ |
| Bánh mì trứng | 25.000đ | 20.455đ |
| Tổng | 55.000đ | 45.000đ |

> **V1**

### B3-Q01.5 — Một thành phần hết hàng thì sao?

**B.** Chỉ hiện những món gọi được tại quán đó theo BR-641. Khi một ô không còn món nào, combo không gọi được tại quán cho đến khi có lại. Nếu chỉ món mặc định không có, nhân viên chọn món khác được phép.

> **V1**

### B3-Q01.6 — Chế biến và hủy combo thế nào?

**B.** Mỗi thành phần là một dòng riêng có ghi thuộc combo nào. Món chế biến vào danh sách cần làm, hàng bán sẵn thì không (BR-637). Món thay thế giữ nguyên giá combo, chỉ đổi số tiền cộng thêm. Xử lý thay đổi theo bảng dưới và dùng BR-587 khi đơn đã trả tiền.

| Tình huống | Xử lý |
|---|---|
| Hủy cả combo trước khi gửi | Nhân viên bỏ được |
| Hủy cả combo sau khi gửi | Cần duyệt theo BR-570 |
| Một thành phần hết sau khi gửi | Thay bằng món khác được phép trong ô |
| Không còn món thay | Bỏ thành phần đó có duyệt, giảm hoặc hoàn số tiền đã phân bổ |

> **V1**
