# A.4 — Quyền sở hữu và chia sẻ dữ liệu

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.4 xét dữ liệu bên trong một doanh nghiệp. Chia sẻ giữa các doanh nghiệp đã chốt tại A1-Q12 (BR-208–BR-243) và vẫn thuộc Enhance. A.4 không mở lại cách ly doanh nghiệp (BR-04, BR-07), tách dữ liệu thương hiệu (BR-21), lọc theo phạm vi (BR-488) hay bàn giao việc dở dang khi có người nghỉ (BR-370).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| A4-Q01 | Dữ liệu thuộc về ai và đơn vị nào quản lý từng bản ghi? | Đang thảo luận |
| A4-Q02 | Thương hiệu và chi nhánh trong một doanh nghiệp được chia sẻ gì? | Dự kiến |
| A4-Q03 | Khi nào nền tảng được truy cập dữ liệu doanh nghiệp, doanh nghiệp xuất dữ liệu ra sao? | Dự kiến |

## A4-Q01 — Sở hữu dữ liệu và cấp quản lý · Đang thảo luận

Các phương án dưới đây là đề xuất. Chưa có nội dung nào là yêu cầu đã chốt.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| A4-Q01.1 | Dữ liệu kinh doanh thuộc về ai? | Người tạo ra | Doanh nghiệp, mỗi bản ghi có một đơn vị quản lý | Chi nhánh nơi tạo |
| A4-Q01.2 | Chọn đơn vị quản lý thế nào? | Người tạo tự chọn | Cố định theo loại bản ghi | Mọi thứ ở cấp doanh nghiệp |
| A4-Q01.3 | Nguyên liệu, đơn vị tính và nhà cung cấp lưu ở đâu? | Riêng từng chi nhánh | Một lần cho cả doanh nghiệp | Riêng từng thương hiệu |
| A4-Q01.4 | Ai duy trì danh mục dùng chung? | Organization Admin | Product Manager phạm vi doanh nghiệp quản lý nguyên liệu và đơn vị tính, nhà cung cấp cần tùy chọn được cấp | Bất kỳ ai ghi nhận kho |
| A4-Q01.5 | Ai quản lý chứng từ giữa hai đơn vị? | Chỉ bên gửi | Một chứng từ chung, mỗi bên cập nhật phần của mình | Hai chứng từ riêng |
| A4-Q01.6 | V1 có ghi nhận chủ sở hữu không? | Không ghi | Một chủ sở hữu hoặc người đại diện đã xác minh, dùng để liên hệ và khôi phục | Mọi chủ sở hữu kèm tỷ lệ |

Cấp quản lý đề xuất cho A4-Q01.2:

| Cấp | Bản ghi |
|---|---|
| Doanh nghiệp | Chủ thể pháp lý, thương hiệu, hồ sơ nhân viên, nguyên liệu, đơn vị tính, nhà cung cấp, chi phí văn phòng |
| Thương hiệu | Sản phẩm, biến thể, menu |
| Chi nhánh | Giờ hoạt động, trạng thái bán món, yêu cầu cấp hàng, thu chi tại quán |
| Kho | Số dư tồn, phiếu nhập, phiếu xuất, kiểm đếm |

**Enhance** · Danh mục khác nhau theo thương hiệu, quy tắc nhà cung cấp theo nguyên liệu (BR-81), nhiều chủ sở hữu và góp vốn (BR-144–BR-147).
