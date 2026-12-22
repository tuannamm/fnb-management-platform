# A.4 — Quyền sở hữu và chia sẻ dữ liệu

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.4 xét dữ liệu bên trong một doanh nghiệp. Chia sẻ giữa các doanh nghiệp đã chốt tại A1-Q12 (BR-208–BR-243) và vẫn thuộc Enhance. A.4 không mở lại cách ly doanh nghiệp (BR-04, BR-07), tách dữ liệu thương hiệu (BR-21), lọc theo phạm vi (BR-488) hay bàn giao việc dở dang khi có người nghỉ (BR-370).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| A4-Q01 | Dữ liệu thuộc về ai và đơn vị nào quản lý từng bản ghi? | Đã chốt · BR-521–BR-526 |
| A4-Q02 | Thương hiệu và chi nhánh trong một doanh nghiệp được chia sẻ gì? | Đang thảo luận |
| A4-Q03 | Khi nào nền tảng được truy cập dữ liệu doanh nghiệp, doanh nghiệp xuất dữ liệu ra sao? | Dự kiến |

## A4-Q01 — Sở hữu dữ liệu và cấp quản lý · **V1 + Enhance**

### A4-Q01.1 — Dữ liệu kinh doanh thuộc về ai?

**B.** Doanh nghiệp sở hữu dữ liệu kinh doanh của mình. Mỗi bản ghi có đúng một đơn vị quản lý là doanh nghiệp, thương hiệu, chi nhánh hoặc kho. Người tạo chỉ được lưu để truy vết, không có quyền sở hữu hoặc tiếp tục truy cập. Dữ liệu ở lại đơn vị quản lý khi người tạo chuyển hoặc nghỉ. Hồ sơ cá nhân trên nền tảng theo A2-Q02.

> **V1**

### A4-Q01.2 — Chọn đơn vị quản lý thế nào?

**B.** Nền tảng cố định cấp quản lý cho từng loại bản ghi theo bảng dưới. Người tạo chỉ chọn đơn vị cụ thể trong phạm vi của mình. Hồ sơ nhân viên quản lý ở cấp doanh nghiệp, phân công quyết định HR và quản lý nào được xem. Chi phí văn phòng chỉ hiển thị với lần gán có phạm vi toàn doanh nghiệp. Các module khác phải nêu cấp quản lý của loại bản ghi mới.

| Cấp | Bản ghi |
|---|---|
| Doanh nghiệp | Chủ thể pháp lý, thương hiệu, hồ sơ nhân viên, nguyên liệu, đơn vị tính, nhà cung cấp, chi phí văn phòng |
| Thương hiệu | Sản phẩm, biến thể, menu |
| Chi nhánh | Giờ hoạt động, trạng thái bán món, yêu cầu cấp hàng, thu chi tại quán |
| Kho | Số dư tồn, phiếu nhập, phiếu xuất, kiểm đếm |

> **V1**

### A4-Q01.3 — Nguyên liệu, đơn vị tính và nhà cung cấp lưu ở đâu?

**B.** Dùng một danh mục nguyên liệu, đơn vị tính và nhà cung cấp cho cả doanh nghiệp. Sản phẩm và menu vẫn riêng theo thương hiệu. Đây là ngoại lệ có chủ đích của BR-21 cho riêng ba danh mục này. Dùng mục chung không làm lộ sản phẩm, công thức, giá nhập hoặc tồn kho của thương hiệu khác.

> **V1** · Một danh mục dùng chung · **Enhance** · danh mục khác nhau theo thương hiệu

### A4-Q01.4 — Ai duy trì danh mục dùng chung?

**B.** Product Manager có phạm vi toàn doanh nghiệp quản lý nguyên liệu và đơn vị tính. Quản lý nhà cung cấp là tùy chọn có sẵn do Organization Admin cấp trên đúng lần gán vai trò, theo cơ chế BR-516. Người khác được tìm và dùng mục có sẵn khi vai trò cần đến. Product Manager chỉ có phạm vi thương hiệu hoặc chi nhánh không được sửa mục dùng chung. Tài khoản ngân hàng của nhà cung cấp và giá nhập vẫn là trường được bảo vệ.

> **V1** · Kiểm soát người sửa · **Enhance** · đề nghị thêm mục mới và gộp mã trùng

### A4-Q01.5 — Chứng từ giữa hai đơn vị do ai quản lý?

**B.** Dùng một chứng từ chung. Bên gửi là đơn vị quản lý, bên nhận được ghi là đơn vị tham gia. Mỗi bên chỉ cập nhật phần của mình và xem được phần của bên kia trên chứng từ đó. Chuyển chênh lệch cho người có tùy chọn duyệt tại BR-516. Dùng chung chứng từ không làm lộ số dư tồn của bên kia (BR-485).

> **V1**

### A4-Q01.6 — V1 có ghi nhận chủ sở hữu không?

**B.** Ghi một chủ sở hữu hoặc người đại diện đã được nền tảng xác minh. Chỉ dùng để liên hệ và khôi phục ngoại lệ theo BR-468. Hồ sơ này không cấp quyền truy cập (BR-464). Thay đổi cần xác minh riêng, báo cho người cũ và nền tảng xác nhận trước khi có hiệu lực. A.8 quy định bằng chứng hợp lệ và cách xử lý tranh chấp.

> **V1** · Một đầu mối đã xác minh · **Enhance** · nhiều chủ sở hữu và góp vốn (BR-144–BR-147)

## A4-Q02 — Chia sẻ giữa thương hiệu và chi nhánh · Đang thảo luận

Các phương án dưới đây là đề xuất. Chưa có nội dung nào là yêu cầu đã chốt. Kế thừa giá và menu thuộc A.5.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| A4-Q02.1 | Làm sao để được xem dữ liệu của đơn vị khác? | Các quản lý tự chia sẻ | Chỉ qua lần gán vai trò có phạm vi phù hợp | Nút bật chia sẻ theo loại dữ liệu |
| A4-Q02.2 | Chi nhánh thấy gì về chi nhánh khác? | Không thấy gì | Tên, địa chỉ, điện thoại công việc, giờ hoạt động và trạng thái mở hoặc đóng | Mọi dữ liệu vận hành |
| A4-Q02.3 | Chi nhánh thấy gì về tồn của kho cấp hàng? | Không thấy gì | Còn hoặc hết theo từng nguyên liệu | Số lượng chính xác |
| A4-Q02.4 | Chi nhánh có được so sánh kết quả với nơi khác không? | Chỉ xem kết quả của mình | Mức trung bình ẩn danh | Mọi chi nhánh kèm tên |
| A4-Q02.5 | Một đơn vị thấy gì về nhân viên cũng làm ở nơi khác? | Toàn bộ hồ sơ và phân công | Phân công tại đơn vị mình và việc có phân công khác | Chỉ phân công tại đơn vị mình |
| A4-Q02.6 | Ai được dùng liên hệ khách hàng ghi trên đơn? | Mọi thương hiệu trong doanh nghiệp | Chỉ thương hiệu và chi nhánh xử lý đơn đó | Mọi chi nhánh của thương hiệu |
| A4-Q02.7 | Sửa danh mục dùng chung ảnh hưởng nơi đang dùng thế nào? | Áp dụng ngay | Hiện ảnh hưởng, chặn lưu trữ khi đang dùng và khóa đơn vị tính gốc sau khi có giao dịch | Mọi thương hiệu phải duyệt |

**Enhance** · Cấu hình chia sẻ theo loại dữ liệu (BR-21), tra tồn giữa các chi nhánh, so sánh ẩn danh và hồ sơ khách hàng dùng chung (BR-271, BR-276).
