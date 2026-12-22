# B.1 — Sản phẩm

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [Tổng kết nhóm A](../../A-summary.md)

B.1 thuộc M06. B.1 không mở lại việc tách sản phẩm theo thương hiệu và dùng chung danh mục nguyên liệu (BR-523), người quản lý món (BR-477, BR-503), chọn món theo chi nhánh (BR-549), tạm dừng tại quán (BR-502) hay duyệt giá (BR-548, BR-553). Size và topping thuộc B.2, công thức thuộc M26.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| B1-Q01 | Món là gì, cần thông tin nào và được sắp xếp ra sao? | Đã chốt · BR-637–BR-643 |

## B1-Q01 — Món và danh mục · **V1 + Enhance**

Phần việc này thuộc đợt 1, trừ liên kết tồn kho tại BR-643 thuộc đợt 2.

### B1-Q01.1 — V1 hỗ trợ những loại món nào?

**B.** Hỗ trợ món chế biến và hàng bán sẵn. Món chế biến vào danh sách cần làm tại BR-568. Hàng bán sẵn đưa thẳng cho khách và không vào danh sách đó. Không đổi được loại sau lần bán đầu tiên.

> **V1** · Món chế biến và hàng bán sẵn · **Enhance** · bán theo cân hoặc theo giờ

### B1-Q01.2 — Món cần có thông tin gì?

**B.** Cần tên, loại, danh mục và đơn vị bán để lưu món. Cần giá đã duyệt trước khi bán (BR-548, BR-553). Ảnh và mô tả là tùy chọn. Cảnh báo khi trùng tên trong cùng thương hiệu và vẫn cho lưu.

> **V1** · Thông tin chính, ảnh và mô tả · **Enhance** · nhiều ngôn ngữ, video, nhập từ file và sao chép giữa thương hiệu

### B1-Q01.3 — Đặt mã món thế nào?

**B.** Hệ thống cấp cho mỗi món một mã duy nhất trong doanh nghiệp, không đổi và không dùng lại. Có ô tùy chọn riêng cho mã cũ của quán, khi dùng thì không được trùng trong thương hiệu.

> **V1** · Mã tự động · **Enhance** · quét mã vạch

### B1-Q01.4 — Tổ chức danh mục thế nào?

**B.** Mỗi thương hiệu có danh mục riêng, tối đa hai cấp. Mỗi món thuộc đúng một danh mục nên tổng theo danh mục không tính trùng. Không xóa được danh mục còn món. Chuyển món sang danh mục khác chỉ ảnh hưởng lần bán sau, lần bán trước giữ danh mục đã ghi.

> **V1**

### B1-Q01.5 — Món có những trạng thái nào?

**B.** Tách trạng thái của món khỏi trạng thái tại từng quán, theo bảng dưới. Nhân viên chỉ gọi được món khi món đang bán, có bán tại quán, không tạm dừng và có giá đã duyệt. Món ngừng kinh doanh vẫn hiện trên đơn cũ, báo cáo và có thể bán lại.

| Cấp | Trạng thái | Người đổi |
|---|---|---|
| Món | Bản nháp, đang bán, ngừng kinh doanh | Product Manager |
| Chi nhánh | Có bán hoặc không bán tại quán | Product Manager (BR-549) |
| Chi nhánh | Tạm dừng hoặc mở bán lại | Branch Manager (BR-502) |

> **V1**

### B1-Q01.6 — Thông tin dị ứng xử lý ra sao?

**B.** Product Manager được chọn chất gây dị ứng từ danh sách chung. Ghi một trong ba kết quả: có chứa các chất đã chọn, đã kiểm tra và không chứa chất nào trong danh sách, hoặc chưa khai báo. Mục để trống luôn hiện "chưa khai báo", không bao giờ hiện "không có". Hiển thị cho nhân viên khi ghi đơn. Nền tảng không kiểm chứng nội dung doanh nghiệp khai báo.

> **V1**

### B1-Q01.7 — Hàng bán sẵn liên quan đến tồn kho thế nào?

**B.** Liên kết hàng bán sẵn với một mục trong danh mục dùng chung (BR-523) có cùng đơn vị. Bán một thì trừ một ở nguồn tồn của quán khi quán theo dõi tồn kho (BR-65). Món chưa liên kết vẫn bán được và hiện là không theo dõi tồn. Nhóm F quyết định thời điểm trừ tồn. Phần việc này thuộc đợt 2.

> **V1**
