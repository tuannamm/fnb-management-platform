# F.1 — Nguyên vật liệu

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [Rà soát nhóm D và E](../../E-review.md)

F.1 thuộc M25. F.1 không mở lại việc theo dõi tồn là tùy chọn của từng chi nhánh (BR-65), một danh mục dùng chung và người duy trì (BR-523–BR-524), khóa đơn vị tính gốc (BR-533), số tồn hiện có, khả dụng và đang chuyển (BR-77) hay hàng bán sẵn liên kết tồn (BR-643). Đơn vị sản xuất vẫn thuộc Enhance (BR-89–BR-110).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| F1-Q01 | Quán giữ những gì trong kho, đo lường và tính giá trị thế nào? | Đã chốt · BR-730–BR-735 |

## F1-Q01 — Nguyên vật liệu · **V1 + Enhance**

Phần việc này thuộc đợt 2.

### F1-Q01.1 — V1 theo dõi những loại hàng nào?

**B.** Theo dõi ba loại dưới đây. V1 chưa theo dõi hàng sơ chế trước. Công thức dùng nguyên liệu thô, phần sơ chế còn dư được ghi là hao hụt.

| Loại | Ví dụ |
|---|---|
| Nguyên liệu | Cà phê hạt, sữa tươi, đường |
| Bao bì và vật tư | Ly, nắp, ống hút, khăn giấy |
| Hàng bán sẵn | Nước suối, bánh đóng gói |

> **V1** · Ba loại · **Enhance** · bán thành phẩm và mẻ sơ chế

### F1-Q01.2 — Quy đổi đơn vị mua thế nào?

**B.** Mỗi loại hàng có một đơn vị gốc và các quy đổi nếu cần, ví dụ 1 thùng = 12 hộp = 12 lít. Nhân viên nhập theo đơn vị mua và thấy số lượng gốc trước khi lưu. Đổi quy đổi chỉ áp dụng cho lần nhận sau, chứng từ cũ giữ quy đổi đã dùng.

> **V1**

### F1-Q01.3 — Tính giá vốn thế nào?

**B.** Dùng giá vốn bình quân của từng loại hàng tại từng kho và tính lại mỗi lần nhận hàng, như ví dụ dưới. Hàng điều chuyển mang theo giá vốn của kho gửi. Số lượng đã xuất giữ giá vốn tại thời điểm đó. Khi kho không còn tồn dương, lần nhận kế tiếp quyết định giá vốn. BR-745 quy định trường hợp nhập giá sau. Chỉ người có quyền xem giá vốn thấy các số này (BR-505, BR-516). Kế toán xác nhận phương pháp phù hợp với sổ sách của doanh nghiệp.

| | Số lượng | Giá mỗi lít | Giá trị |
|---|---:|---:|---:|
| Còn trong kho | 6 lít | 30.000đ | 180.000đ |
| Vừa nhận | 24 lít | 32.000đ | 768.000đ |
| Sau khi nhận | 30 lít | 31.600đ | 948.000đ |

> **V1** · Bình quân theo từng kho · **Enhance** · giá vốn theo lô

### F1-Q01.4 — V1 có theo dõi hạn dùng không?

**B.** Nhân viên nhập được ngày hết hạn khi nhận hàng. Liệt kê hàng sắp hết hạn, mặc định trước 3 ngày và chỉnh được theo từng loại hàng, để nhân viên kiểm tra kệ và đánh dấu đã xử lý. BR-756 ghi nhận hàng phải bỏ. Hệ thống không biết hộp nào đã dùng, nên đây là lời nhắc, không phải số tồn theo hạn.

> **V1** · Nhắc hạn dùng · **Enhance** · theo dõi và thu hồi theo lô

### F1-Q01.5 — Kho biết hàng sắp hết bằng cách nào?

**B.** Warehouse Manager được đặt mức tối thiểu cho từng loại hàng trong kho. Liệt kê hàng có số khả dụng dưới mức, và hiện danh sách này khi chi nhánh lập yêu cầu cấp hàng cho kho của mình (BR-529 vẫn ẩn số lượng của kho cấp).

> **V1** · Mức tối thiểu và danh sách · **Enhance** · tồn tối đa và tự động đặt hàng

### F1-Q01.6 — Hàng giao đến chưa có trong danh mục thì sao?

**B.** Warehouse Manager được tạo mục tạm gồm tên, loại và đơn vị gốc rồi nhận hàng ngay. Hệ thống hiện các tên gần giống trước khi tạo. Product Manager có phạm vi toàn doanh nghiệp xác nhận mục đó hoặc gộp vào mục có sẵn cùng đơn vị gốc, tồn và lịch sử chuyển theo. Công thức không dùng được mục tạm. Quyết định này sửa BR-524.

> **V1**
