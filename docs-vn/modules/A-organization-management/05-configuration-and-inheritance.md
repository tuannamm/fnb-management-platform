# A.5 — Cấu hình và kế thừa

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.5 quyết định cách một giá trị đặt một lần áp dụng cho nhiều chi nhánh. A.5 không mở lại chủ thể pháp lý mặc định (BR-11), giờ chốt ngày kinh doanh theo chi nhánh (BR-37), giờ hoạt động tại quán (BR-499) hay trạng thái bán món tại quán (BR-502). Chi tiết giá thuộc M10 và menu thuộc M09.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| A5-Q01 | Cấp dưới dùng theo hoặc thay giá trị chung thế nào? | Đã chốt · BR-543–BR-549 |
| A5-Q02 | Ai được đổi cấu hình, khi nào áp dụng và khôi phục ra sao? | Đã chốt · BR-550–BR-556 |
| A5-Q03 | V1 cần những cấu hình nào và phải sẵn sàng gì trước khi mở bán? | Đã chốt · BR-557–BR-563 |

## A5-Q01 — Kế thừa và giá trị riêng · **V1 + Enhance**

### A5-Q01.1 — V1 hỗ trợ những cấp nào?

**B.** Hỗ trợ doanh nghiệp, thương hiệu và chi nhánh. Mỗi cấu hình chỉ dùng những cấp được liệt kê tại BR-544. Quán chỉ có một chi nhánh chỉ cần nhập giá trị chung một lần.

> **V1** · Ba cấp · **Enhance** · thiết bị và nhóm chi nhánh

### A5-Q01.2 — Cấu hình nào được có giá trị riêng ở cấp dưới?

**B.** Nền tảng cố định danh sách dưới đây. Cấu hình không cho phép giá trị riêng thì không thay được ở cấp dưới, kể cả qua API. Từng module bổ sung cấu hình của mình vào danh sách này. BR-809 cho phép một chủ thể pháp lý trong V1.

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

**B.** Đặt giá thương hiệu và cho phép giá riêng tại chi nhánh khi cần. Tạo, đổi hoặc bỏ một trong hai loại giá đều cần tùy chọn duyệt giá tại BR-516 với phạm vi bao gồm nơi bị ảnh hưởng. BR-553 quy định việc duyệt. M10 quy định chi tiết về giá.

> **V1** · Giá thương hiệu và chi nhánh · **Enhance** · bảng giá theo giờ, kênh hoặc ngày lễ

### A5-Q01.7 — Chọn món bán theo chi nhánh thế nào?

**B.** Mỗi thương hiệu dùng một menu. Product Manager chọn chi nhánh được bán từng món trong phạm vi của mình. BR-661 quy định mặc định. Branch Manager chỉ tạm dừng và mở bán lại món mà quán có bán (BR-502). Phân biệt "không bán tại quán" với "tạm dừng".

> **V1**

## A5-Q02 — Thay đổi cấu hình · **V1 + Enhance**

### A5-Q02.1 — Ai được đổi cấu hình?

**B.** Vai trò phụ trách từng nhóm cấu hình được đổi trong phạm vi được giao, theo bảng dưới. Vai trò khác được xem khi công việc cần đến. Từng module nêu vai trò phụ trách cấu hình của mình.

| Nhóm | Người phụ trách |
|---|---|
| Tiền tệ, múi giờ, chủ thể pháp lý | Organization Admin |
| Tên, logo | Brand Admin |
| Món, món được bán | Product Manager |
| Giá bán | Product Manager đề xuất, người có quyền duyệt giá duyệt (BR-516) |
| Giờ hoạt động, giờ chốt ngày, hình thức phục vụ | Branch Manager |

> **V1**

### A5-Q02.2 — Thay đổi áp dụng khi nào?

**A.** Áp dụng ngay khi lưu, hoặc ngay khi được duyệt nếu thay đổi cần duyệt. Ngoại lệ là múi giờ và giờ chốt ngày tại BR-556.

> **V1** · Áp dụng ngay · **Enhance** · lên lịch thay đổi

### A5-Q02.3 — Đơn đang mở xử lý thế nào khi giá đổi?

**B.** Món đã gọi giữ giá đã ghi lúc gọi. Món gọi sau theo giá mới. Không tính lại đơn đã đóng. BR-674 quy định việc đổi món và BR-570 quy định việc hủy.

> **V1**

### A5-Q02.4 — Thay đổi nào cần duyệt?

**B.** V1 chỉ cần duyệt giá bán, chủ thể pháp lý, tài khoản nhận tiền (BR-702) và cấu hình thuế (BR-710). Người có tùy chọn duyệt giá duyệt giá bán, một Organization Admin khác duyệt chủ thể pháp lý. Người đề xuất không được tự duyệt, trừ ngoại lệ tại BR-517. Giá trị cũ vẫn có hiệu lực cho đến khi được duyệt. Thay đổi khác chỉ ghi nhật ký, không cần duyệt.

> **V1** · Danh sách cố định · **Enhance** · tùy chỉnh cấp duyệt

### A5-Q02.5 — Hai người cùng sửa một cấu hình thì sao?

**B.** Chặn lần lưu sau nếu giá trị đã đổi kể từ khi người đó mở. Cho thấy giá trị hiện tại, người đổi và thời gian, rồi yêu cầu xem lại trước khi lưu. Cũng kiểm tra như vậy khi người duyệt mở một đề xuất mà giá trị gốc đã thay đổi.

> **V1**

### A5-Q02.6 — Khôi phục giá trị cũ thế nào?

**B.** Lưu lịch sử từng cấu hình gồm người đổi, thời gian, giá trị trước và sau. Khôi phục giá trị cũ tạo thành một thay đổi mới, theo đúng quyền và bước duyệt. Không xóa lịch sử sau đó.

> **V1** · Khôi phục từng cấu hình · **Enhance** · khôi phục cả bộ

### A5-Q02.7 — Cấu hình nào bị khóa sau khi có giao dịch?

**B.** Khóa tiền tệ sau giao dịch đầu tiên của doanh nghiệp. Múi giờ hoặc giờ chốt ngày mới áp dụng từ ngày kinh doanh kế tiếp. Giao dịch cũ giữ nguyên ngày kinh doanh, thời gian và số tiền đã ghi.

> **V1**

## A5-Q03 — Cấu hình V1 và danh sách thiết lập ban đầu · **V1 + Enhance**

### A5-Q03.1 — Thiết lập doanh nghiệp mới thế nào?

**B.** Có danh sách thiết lập có hướng dẫn, lưu tiến độ và làm theo thứ tự nào cũng được. Mỗi mục mở đúng màn hình cấu hình thông thường. Mỗi người thấy các mục mình được làm và người phụ trách các mục còn lại.

> **V1** · Danh sách có hướng dẫn · **Enhance** · mẫu theo loại hình và nhập từ file

### A5-Q03.2 — Phải có gì trước khi kích hoạt chi nhánh?

**B.** Chỉ yêu cầu dữ liệu dưới đây. Module chỉ được thêm yêu cầu khi chức năng của mình không thể hoạt động nếu thiếu.

| Cấp | Bắt buộc | Có thể bổ sung sau |
|---|---|---|
| Doanh nghiệp | Tên, Organization Admin đã kích hoạt, tiền tệ, múi giờ | Chủ thể pháp lý, đến khi nghiệp vụ cần (BR-09) |
| Thương hiệu | Tên, một món có giá đã duyệt | Logo |
| Chi nhánh | Tên, địa chỉ, giờ hoạt động, giờ chốt ngày, một hình thức phục vụ, một món được bán, một người có vai trò còn hiệu lực | Kho (BR-65), giá riêng |

> **V1**

### A5-Q03.3 — Thiếu dữ liệu bắt buộc thì sao?

**B.** Chỉ chặn kích hoạt chi nhánh đó. Hiện từng mục còn thiếu và vai trò phụ trách. Chi nhánh khác vẫn hoạt động.

> **V1**

### A5-Q03.4 — Ai kích hoạt chi nhánh?

**B.** Organization Admin hoặc Brand Admin được cấp quyền tạo chi nhánh theo BR-34 chủ động bấm kích hoạt. Đủ danh sách không tự kích hoạt chi nhánh. Ghi lại người và thời gian kích hoạt.

> **V1**

### A5-Q03.5 — Tập dùng trước khi mở thế nào?

**B.** Chi nhánh nháp nhận cấu hình và cho nhân viên xem menu, giá, quyền của mình. Không nhận đơn hàng, thanh toán hoặc biến động kho. Dữ liệu nháp không xuất hiện trong báo cáo kinh doanh.

> **V1** · Chi nhánh nháp · **Enhance** · môi trường tập riêng

### A5-Q03.6 — Dữ liệu bắt buộc bị xóa sau đó thì sao?

**B.** Với chi nhánh đang hoạt động, chặn xóa dữ liệu bắt buộc và chỉ cho thay bằng giá trị khác. Nếu thiếu vì lý do khác, chỉ dừng thao tác bị ảnh hưởng và báo vai trò phụ trách. Không tự tạm dừng chi nhánh.

> **V1**

### A5-Q03.7 — V1 gợi ý sẵn giá trị nào?

**B.** Gợi ý VND, múi giờ Asia/Ho_Chi_Minh, giờ chốt ngày 00:00 và cả hai hình thức tại chỗ, mang đi. Người dùng xác nhận hoặc thay đổi. Khi giờ hoạt động qua nửa đêm, hỏi có muốn đổi giờ chốt không.

> **V1** · Mặc định cho Việt Nam · **Enhance** · mặc định theo quốc gia

## Phạm vi bán hàng V1 · **V1 + Enhance**

Quyết định này phát sinh khi chuẩn bị danh sách thiết lập. Xem thêm [rà soát A.5](../../A5-review.md).

### A5-R01 — V1 có ghi nhận bán hàng không?

**B.** Có. V1 ghi đơn trên trình duyệt và nhân viên xác nhận thanh toán thủ công, theo bảng dưới. Cần có kết nối mạng. Không đưa trở lại ứng dụng POS chuyên dụng (APP-03, M11) hoặc xử lý ngoại tuyến. Hai vai trò mới bổ sung vào danh mục tại A3-Q02. A.6 quy định cách chi nhánh vận hành với hai vai trò này, còn M13, M20 và M22 quy định chi tiết đơn hàng, thanh toán và ca.

| V1 | Enhance |
|---|---|
| Nhân viên tạo đơn trên trình duyệt cho tại chỗ và mang đi | Khách tự đặt qua QR, website hoặc ứng dụng |
| Nhân viên đánh dấu đã nhận tiền mặt hoặc chuyển khoản | Cổng thanh toán, thẻ và ví có xác nhận tự động |
| Hủy đơn, hủy món kèm lý do, ca bán hàng và kiểm đếm tiền | Giao hàng và kênh đối tác có kết nối. BR-770 quy định đơn nền tảng do nhân viên nhập tay |
| Vai trò Phục vụ (Service Staff) và Thu ngân (Cashier) theo phạm vi chi nhánh | Màn hình bếp, chia trạm và in phiếu bếp |
| Hóa đơn điện tử qua một nhà cung cấp (BR-707) | Nhiều nhà cung cấp hóa đơn điện tử |

> **V1** · Ghi đơn trên trình duyệt và xác nhận thanh toán thủ công · **Enhance** · khách tự đặt, cổng thanh toán và giao hàng
