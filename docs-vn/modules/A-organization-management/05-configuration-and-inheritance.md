# A.5 — Cấu hình và kế thừa

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.5 quyết định cách một giá trị đặt một lần áp dụng cho nhiều chi nhánh. A.5 không mở lại chủ thể pháp lý mặc định (BR-11), giờ chốt ngày kinh doanh theo chi nhánh (BR-37), giờ hoạt động tại quán (BR-499) hay trạng thái bán món tại quán (BR-502). Chi tiết giá thuộc M10 và menu thuộc M09.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| A5-Q01 | Cấp dưới dùng theo hoặc thay giá trị chung thế nào? | Đang thảo luận |
| A5-Q02 | Ai được đổi cấu hình, khi nào áp dụng và khôi phục ra sao? | Dự kiến |
| A5-Q03 | V1 cần những cấu hình nào và phải sẵn sàng gì trước khi mở bán? | Dự kiến |

## A5-Q01 — Kế thừa và giá trị riêng · Đang thảo luận

Các phương án dưới đây là đề xuất. Chưa có nội dung nào là yêu cầu đã chốt.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| A5-Q01.1 | V1 hỗ trợ những cấp nào? | Doanh nghiệp và chi nhánh | Doanh nghiệp, thương hiệu và chi nhánh | Thêm thiết bị và nhóm chi nhánh |
| A5-Q01.2 | Cấu hình nào được có giá trị riêng ở cấp dưới? | Tất cả | Danh sách cố định theo từng cấu hình | Organization Admin tự mở hoặc khóa từng mục |
| A5-Q01.3 | Giá trị riêng ra sao khi giá trị chung thay đổi? | Bị ghi đè | Được giữ, các chi nhánh khác đổi theo | Hỏi từng chi nhánh |
| A5-Q01.4 | Chi nhánh quay về giá trị chung thế nào? | Nhập lại đúng giá trị đó | Thao tác "dùng giá trị chung" và theo các thay đổi sau này | Không quay về được |
| A5-Q01.5 | Chi nhánh mới nhận giá trị nào? | Bản sao tại lúc tạo | Dùng theo giá trị chung | Để trống |
| A5-Q01.6 | Giá bán theo chi nhánh đặt thế nào? | Một giá cho cả thương hiệu | Giá thương hiệu, chi nhánh có giá riêng khi cần | Từng chi nhánh tự đặt mọi giá |
| A5-Q01.7 | Chọn món bán theo chi nhánh thế nào? | Mọi chi nhánh bán toàn bộ menu | Một menu thương hiệu, mỗi món chọn chi nhánh được bán | Mỗi chi nhánh một menu riêng |

Cấp đề xuất cho A5-Q01.2:

| Cấu hình | Giá trị chung | Được có giá trị riêng |
|---|---|---|
| Tiền tệ, múi giờ | Doanh nghiệp | Không |
| Chủ thể pháp lý mặc định | Doanh nghiệp | Không trong V1 (BR-11) |
| Tên, logo | Thương hiệu | Không trong V1 (BR-23) |
| Giá bán | Thương hiệu | Chi nhánh |
| Món được bán | Thương hiệu | Chi nhánh |
| Giờ hoạt động, giờ chốt ngày, hình thức phục vụ | Không có | Đặt tại từng chi nhánh (BR-31, BR-36–BR-37) |
| MFA, hạn phiên | Nền tảng | Không (BR-458, BR-508) |

**Enhance** · Kế thừa theo thiết bị hoặc nhóm chi nhánh, khóa cấu hình do doanh nghiệp chọn, mẫu cấu hình và bảng giá theo giờ hoặc kênh.
