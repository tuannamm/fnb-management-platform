# B.4 — Thực đơn

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [B.1](01-products.md) · [B.3](03-combos.md)

B.4 thuộc M09. B.4 không mở lại việc mỗi thương hiệu một menu và chọn món theo chi nhánh (BR-549), danh mục (BR-640), trạng thái món (BR-641) hay thay đổi áp dụng ngay (BR-551). Nhiều menu theo kênh bán hoặc khu vực vẫn thuộc Enhance.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| B4-Q01 | Nhân viên và khách xem, sử dụng thực đơn thế nào? | Đã chốt · BR-657–BR-662 |

## B4-Q01 — Hiển thị thực đơn · **V1 + Enhance**

Phần việc này thuộc đợt 1, trừ trang cho khách tại BR-662 thuộc đợt 2.

### B4-Q01.1 — Nhân viên tìm món thế nào?

**B.** Nhân viên xem theo danh mục hoặc tìm theo tên, mã món. Tìm kiếm không phân biệt dấu và chữ hoa, chữ thường. Kết quả gồm món và combo bán tại quán, kể cả đang tạm dừng.

> **V1**

### B4-Q01.2 — Ai quyết định thứ tự hiển thị?

**B.** Product Manager có phạm vi thương hiệu đặt thứ tự danh mục và món một lần cho cả thương hiệu. Mọi chi nhánh hiện cùng thứ tự. Món mới nằm cuối danh mục cho đến khi có người chuyển.

> **V1**

### B4-Q01.3 — Có giới hạn giờ bán của món không?

**A.** V1 chưa có giờ bán cho từng món. Branch Manager tạm dừng và mở lại bằng tay theo BR-502. Món đang tạm dừng vẫn giữ trạng thái đó cho đến khi có người mở lại, kể cả sang ngày hôm sau.

> **V1** · Tạm dừng bằng tay · **Enhance** · giờ bán theo tuần cho từng món

### B4-Q01.4 — Món không gọi được hiển thị ra sao?

**B.** Hiện hoặc ẩn món theo bảng dưới. Branch Manager được ghi lý do ngắn khi tạm dừng. Máy chủ áp dụng cùng quy tắc khi gửi đơn, nên món vừa bị tạm dừng sẽ bị từ chối kèm tên món.

| Tình trạng | Màn hình ghi đơn |
|---|---|
| Gọi được | Bình thường |
| Tạm dừng tại quán | Mờ, kèm lý do nếu có |
| Chưa có giá đã duyệt | Ẩn với nhân viên và báo cho Product Manager |
| Không bán tại quán | Ẩn |
| Bản nháp hoặc ngừng kinh doanh | Ẩn |

> **V1**

### B4-Q01.5 — Món mới bán ở chi nhánh nào?

**B.** Mặc định món hoặc combo được bán tại mọi chi nhánh của thương hiệu, kể cả chi nhánh tạo sau. Product Manager ghi những chi nhánh không bán. Thay đổi danh sách này áp dụng ngay theo BR-551. Cách này theo quy tắc giá trị chung tại BR-547.

> **V1**

### B4-Q01.6 — Khách có xem được menu trong V1 không?

**B.** Có trang chỉ xem cho từng chi nhánh, mở bằng liên kết hoặc mã QR, không cần đăng nhập. Trang hiện tên, ảnh, mô tả, giá tại quán đó, món tạm dừng và thông tin dị ứng đã khai báo. BR-772 bổ sung thông tin chi nhánh. Trang không nhận đơn và chỉ chứa dữ liệu L1 (BR-510). Trang tắt cho đến khi Product Manager bật cho chi nhánh. Phần việc này thuộc đợt 2.

> **V1** · Menu chỉ xem theo chi nhánh · **Enhance** · menu theo kênh hoặc khu vực, nhiều ngôn ngữ, thiết kế menu in và khách tự đặt món
