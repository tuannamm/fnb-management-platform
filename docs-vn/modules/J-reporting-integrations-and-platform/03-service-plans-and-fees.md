# J.3 — Gói dịch vụ và phí (M50)

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [J.2](02-notifications-integrations-and-devices.md) · [A.7](../A-organization-management/07-lifecycle-management.md)

J.3 không mở lại việc ai tạo doanh nghiệp (BR-620), chuyển sang chỉ xem khi quá hạn phí (BR-597) hay đóng doanh nghiệp không trả phí (BR-612). Mức phí là quyết định kinh doanh, nằm ngoài tài liệu này.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| J3-Q01 | Nền tảng thu phí của khách hàng thế nào trong V1? | Đã chốt · BR-794–BR-798 |

## J3-Q01 — Gói dịch vụ và phí trong V1 · **V1 + Enhance**

### J3-Q01.1 — Phí tính theo gì?

**B.** Tính phí dịch vụ mỗi tháng một lần theo số chi nhánh được tính tại BR-798. Không tính phí theo doanh số, vì mặc định nhân viên nền tảng không thấy doanh thu (BR-534). Mức phí là quyết định kinh doanh, nằm ngoài tài liệu này. Phần này thuộc đợt 3.

> **V1**

### J3-Q01.2 — V1 có mấy gói?

**B.** Cung cấp một gói có mọi chức năng V1. Không khóa chức năng nào theo gói. Phần này thuộc đợt 3.

> **V1** · Một gói · **Enhance** · nhiều gói và cam kết theo gói

### J3-Q01.3 — Có dùng thử không?

**B.** Cho doanh nghiệp mới dùng thử 30 ngày kể từ ngày tạo, với mọi chức năng V1. Gửi thông báo theo BR-597 ít nhất 7 ngày trước khi hết hạn dùng thử. Nếu đến lúc đó chưa ký dịch vụ, doanh nghiệp chuyển sang chỉ xem như mô tả tại BR-597. Quy tắc này bổ sung một lý do cho BR-596. Nếu đã ký, kỳ phí đầu tiên là tháng trọn vẹn đầu tiên sau thời gian dùng thử. Phần này thuộc đợt 3.

> **V1**

### J3-Q01.4 — Thu phí thế nào?

**B.** Doanh nghiệp chuyển khoản bên ngoài hệ thống. Platform Admin ghi từng kỳ phí tháng là đã trả hay chưa trả, kèm số chi nhánh, số tiền và ngày trả. Organization Admin xem được các bản ghi này của doanh nghiệp mình. Ghi nhật ký mọi thay đổi kèm người thực hiện. Phí quá hạn theo BR-597, và không có gì chuyển sang chỉ xem khi chưa có thông báo đó. Phần này thuộc đợt 3.

> **V1** · Ghi bằng tay · **Enhance** · thu phí tự động

### J3-Q01.5 — Chi nhánh nào bị tính phí?

**B.** Tính các chi nhánh có vòng đời đang hoạt động (BR-579) vào ngày đầu tháng, gồm cả chi nhánh tạm dừng. Không tính bản nháp và chi nhánh đã lưu trữ. Chi nhánh kích hoạt sau ngày đó được tính từ tháng sau, còn chi nhánh lưu trữ giữa tháng vẫn tính cho tháng đó. Phần này thuộc đợt 3.

| Mây Coffee vào ngày 1 | Được tính |
|---|---:|
| CN01 và CN02, đang kinh doanh | 2 |
| CN03, tạm dừng để sửa quán | 1 |
| CN04, bản nháp | 0 |
| CN05, đã lưu trữ | 0 |
| Tổng trong tháng | 3 |

> **V1** · Đếm vào ngày đầu tháng · **Enhance** · phí theo ngày

## Quyết định từ rà soát nhóm G–J · **V1**

Các quyết định này khép những tình huống trong [rà soát nhóm G–J](../../J-review.md).

### J3-R01 — Nền tảng giao hàng hủy hoặc hoàn tiền một đơn thì sao?

**B.** Khi nền tảng giao hàng hủy đơn hoặc trả tiền cho khách, ghi một khoản hoàn với phương thức là nền tảng đó, kèm lý do và người duyệt theo BR-587. Khoản hoàn có thể là cả đơn hoặc một phần, không vượt số đã trả. Tiền bán giảm vào ngày hoàn (BR-784) và số tiền chờ đối soát giảm theo (BR-725). Két và quỹ ngân hàng không đổi. Thu ngân cho biết món đã làm hay chưa, và tồn kho theo BR-739. Quy tắc này mở rộng BR-706 và thuộc đợt 2.

> **V1**

### J3-R02 — Người quản lý hai chi nhánh có so sánh được không?

**B.** Hiện bảng so sánh tại BR-785 cho người được xem doanh thu ở từ hai chi nhánh trở lên, với đúng các chi nhánh đó. Tổng chỉ gồm các chi nhánh này và ghi rõ số chi nhánh. Không hiện trung bình, xếp hạng hay dấu hiệu nào về chi nhánh khác. Quy tắc này sửa BR-530 và BR-785 và thuộc đợt 2.

> **V1**

### J3-R03 — File bán hàng có khớp với báo cáo bán hàng không?

**B.** Thêm kênh bán, mã đơn nền tảng và chênh lệch giá trên nền tảng vào file bán hàng, thêm ngày kinh doanh của từng khoản hoàn vào file thanh toán. Với cùng kỳ và cùng phạm vi, các file cộng lại bằng tiền bán sau giảm giá và sau hoàn tại BR-782. Quy tắc này sửa BR-727 và thuộc đợt 2.

> **V1**

### J3-R04 — Dùng thử xong mà không ký dịch vụ thì sao?

**B.** Doanh nghiệp hết dùng thử mà chưa ký dịch vụ đi theo các mốc của BR-612: 90 ngày chỉ xem, thông báo đóng trước 30 ngày, rồi đóng theo BR-607. Vẫn xuất được dữ liệu cho đến ngày đóng. Ký dịch vụ trước ngày đó thì hoạt động trở lại. Điều khoản dịch vụ phải nêu rõ quy tắc này trước khi phát hành. Quy tắc này mở rộng BR-612 và thuộc đợt 3.

> **V1**
