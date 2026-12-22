# A.5 — Cấu hình và kế thừa

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.5 quyết định cách một giá trị đặt một lần áp dụng cho nhiều chi nhánh. A.5 không mở lại chủ thể pháp lý mặc định (BR-11), giờ chốt ngày kinh doanh theo chi nhánh (BR-37), giờ hoạt động tại quán (BR-499) hay trạng thái bán món tại quán (BR-502). Chi tiết giá thuộc M10 và menu thuộc M09.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| A5-Q01 | Cấp dưới dùng theo hoặc thay giá trị chung thế nào? | Đã chốt · BR-543–BR-549 |
| A5-Q02 | Ai được đổi cấu hình, khi nào áp dụng và khôi phục ra sao? | Đang thảo luận |
| A5-Q03 | V1 cần những cấu hình nào và phải sẵn sàng gì trước khi mở bán? | Dự kiến |

## A5-Q01 — Kế thừa và giá trị riêng · **V1 + Enhance**

### A5-Q01.1 — V1 hỗ trợ những cấp nào?

**B.** Hỗ trợ doanh nghiệp, thương hiệu và chi nhánh. Mỗi cấu hình chỉ dùng những cấp được liệt kê tại BR-544. Quán chỉ có một chi nhánh chỉ cần nhập giá trị chung một lần.

> **V1** · Ba cấp · **Enhance** · thiết bị và nhóm chi nhánh

### A5-Q01.2 — Cấu hình nào được có giá trị riêng ở cấp dưới?

**B.** Nền tảng cố định danh sách dưới đây. Cấu hình không cho phép giá trị riêng thì không thay được ở cấp dưới, kể cả qua API. Từng module bổ sung cấu hình của mình vào danh sách này.

| Cấu hình | Giá trị chung | Được có giá trị riêng |
|---|---|---|
| Tiền tệ, múi giờ | Doanh nghiệp | Không |
| Chủ thể pháp lý mặc định | Doanh nghiệp | Không trong V1 (BR-11) |
| Tên, logo | Thương hiệu | Không trong V1 (BR-23) |
| Giá bán | Thương hiệu | Chi nhánh |
| Món được bán | Thương hiệu | Chi nhánh |
| Giờ hoạt động, giờ chốt ngày, hình thức phục vụ | Không có | Đặt tại từng chi nhánh (BR-31, BR-36–BR-37) |
| MFA, hạn phiên | Nền tảng | Không (BR-458, BR-508) |

> **V1** · Danh sách cố định · **Enhance** · khóa do doanh nghiệp chọn

### A5-Q01.3 — Giá trị riêng ra sao khi giá trị chung thay đổi?

**B.** Giữ giá trị riêng. Nơi dùng theo giá trị chung sẽ đổi theo. Trước khi lưu, liệt kê nơi sẽ đổi và nơi giữ giá trị riêng.

> **V1**

### A5-Q01.4 — Chi nhánh quay về giá trị chung thế nào?

**B.** Có thao tác "dùng giá trị chung" để xóa giá trị riêng và theo các thay đổi sau này. Giá trị riêng bằng giá trị chung vẫn là giá trị riêng. Luôn hiển thị giá trị hiện tại lấy từ đâu.

> **V1**

### A5-Q01.5 — Chi nhánh mới nhận giá trị nào?

**B.** Chi nhánh mới dùng theo giá trị chung ngay từ đầu và chỉ nhập cấu hình riêng của quán. Không sao chép giá trị chung vào chi nhánh.

> **V1** · Dùng theo giá trị chung · **Enhance** · mẫu chi nhánh

### A5-Q01.6 — Giá bán theo chi nhánh đặt thế nào?

**B.** Đặt giá thương hiệu và cho phép giá riêng tại chi nhánh khi cần. Tạo, đổi hoặc bỏ một trong hai loại giá đều cần tùy chọn duyệt giá tại BR-516 với phạm vi bao gồm nơi bị ảnh hưởng. M10 quy định chi tiết về giá.

> **V1** · Giá thương hiệu và chi nhánh · **Enhance** · bảng giá theo giờ, kênh hoặc ngày lễ

### A5-Q01.7 — Chọn món bán theo chi nhánh thế nào?

**B.** Mỗi thương hiệu dùng một menu. Product Manager chọn chi nhánh được bán từng món trong phạm vi của mình. Branch Manager chỉ tạm dừng và mở bán lại món mà quán có bán (BR-502). Phân biệt "không bán tại quán" với "tạm dừng".

> **V1**

## A5-Q02 — Thay đổi cấu hình · Đang thảo luận

Các phương án dưới đây là đề xuất. Chưa có nội dung nào là yêu cầu đã chốt.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| A5-Q02.1 | Ai được đổi cấu hình? | Organization Admin đổi mọi thứ | Vai trò phụ trách từng nhóm cấu hình | Bất kỳ ai có phạm vi phù hợp |
| A5-Q02.2 | Thay đổi áp dụng khi nào? | Ngay khi lưu hoặc được duyệt | Theo ngày giờ đã lên lịch | Từ đầu ngày kinh doanh kế tiếp |
| A5-Q02.3 | Đơn đang mở xử lý thế nào khi giá đổi? | Tính lại cả đơn | Món đã gọi giữ giá cũ, món gọi thêm theo giá mới | Cả đơn giữ giá cũ |
| A5-Q02.4 | Thay đổi nào cần duyệt? | Tất cả | Chỉ giá bán và chủ thể pháp lý | Không cần |
| A5-Q02.5 | Hai người cùng sửa một cấu hình thì sao? | Người lưu sau thắng | Chặn người lưu sau đến khi xem lại giá trị mới | Người mở trước khóa màn hình |
| A5-Q02.6 | Khôi phục giá trị cũ thế nào? | Tự nhớ và nhập lại | Chọn từ lịch sử, tạo thành một thay đổi mới | Đưa toàn bộ cấu hình về một ngày |
| A5-Q02.7 | Cấu hình nào bị khóa sau khi có giao dịch? | Không có | Khóa tiền tệ, múi giờ và giờ chốt ngày mới áp dụng từ ngày kinh doanh kế tiếp | Mọi cấu hình cấp doanh nghiệp |

Người phụ trách đề xuất cho A5-Q02.1:

| Nhóm | Người phụ trách |
|---|---|
| Tiền tệ, múi giờ, chủ thể pháp lý | Organization Admin |
| Tên, logo | Brand Admin |
| Món, món được bán | Product Manager |
| Giá bán | Product Manager đề xuất, người có quyền duyệt giá duyệt (BR-516) |
| Giờ hoạt động, giờ chốt ngày, hình thức phục vụ | Branch Manager |

**Enhance** · Lên lịch thay đổi, đổi hàng loạt tại các chi nhánh được chọn, tùy chỉnh cấp duyệt và khôi phục cả bộ cấu hình.
