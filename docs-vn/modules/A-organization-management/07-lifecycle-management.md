# A.7 — Quản lý vòng đời

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.7 quyết định đơn vị, doanh nghiệp và dữ liệu kết thúc hoặc quay lại thế nào. A.7 không mở lại việc xóa bản nháp chưa dùng (BR-26, BR-44, BR-58, BR-78), xử lý số dư trước khi lưu trữ kho (BR-78), kết thúc làm việc (BR-267) hay tạm dừng ngắn (BR-580). Chuyển chi nhánh sang thương hiệu khác (BR-41) và chuyển nhượng sở hữu (A1-Q11) vẫn thuộc Enhance.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| A7-Q01 | Chi nhánh và thương hiệu đóng, lưu trữ và mở lại thế nào? | Đã chốt · BR-589–BR-595 |
| A7-Q02 | Doanh nghiệp bị tạm ngưng, đóng hoặc khôi phục thế nào? | Đã chốt · BR-596–BR-602 |
| A7-Q03 | Dữ liệu được giữ bao lâu và khi nào bị xóa? | Đã chốt · BR-603–BR-609 |

## A7-Q01 — Đóng và lưu trữ đơn vị · **V1 + Enhance**

### A7-Q01.1 — Đóng cửa dài ngày thì dùng trạng thái nào?

**B.** Dùng tạm dừng dài ngày kèm ngày dự kiến mở lại. Nhân viên, vai trò, cấu hình và tồn kho giữ nguyên. Không gửi nhắc nhở tại BR-583 trước ngày dự kiến. Chỉ lưu trữ chi nhánh ngừng kinh doanh.

> **V1**

### A7-Q01.2 — Phải xử lý gì trước khi lưu trữ chi nhánh?

**B.** Chặn lưu trữ cho đến khi xong các việc dưới đây, hiện từng việc còn lại và vai trò phụ trách. Riêng khi đóng quán, V1 cho phép chuyển tồn về kho đang cấp hàng cho quán, hoặc kho khác cùng doanh nghiệp nếu không có kho cấp. Quyết định này sửa BR-75. BR-761 giới hạn trong các kho cùng chủ thể pháp lý. Lưu trữ kho riêng của quán theo BR-78 khi kho đã trống.

| Việc còn lại | Cách xử lý |
|---|---|
| Đơn chưa trả | Thu tiền hoặc hủy có duyệt |
| Ca chưa đóng | Kiểm đếm và đóng |
| Chênh lệch, hoàn tiền và việc chờ duyệt khác | Duyệt hoặc từ chối |
| Tồn kho của quán | Chuyển đi hoặc ghi hao hụt có duyệt |
| Phiếu điều chuyển đang đi | Nhận hoặc trả về |

> **V1**

### A7-Q01.3 — Ai được lưu trữ chi nhánh?

**B.** Chỉ Organization Admin được lưu trữ chi nhánh, có xác minh riêng và lý do. Brand Admin và Branch Manager được đề nghị và xử lý việc còn lại trong quyền của mình. Thông báo cho mọi quản trị viên của doanh nghiệp.

> **V1** · Từng chi nhánh · **Enhance** · lên lịch và lưu trữ hàng loạt

### A7-Q01.4 — Quyền của nhân viên tại quán đó ra sao?

**B.** Kết thúc vai trò và tùy chọn chỉ thuộc chi nhánh đó vào ngày lưu trữ. Giữ phân công khác, vai trò có phạm vi rộng hơn và quan hệ làm việc. Nhắc HR về nhân viên không còn phân công nào.

> **V1**

### A7-Q01.5 — Ai xem được dữ liệu của chi nhánh đã lưu trữ?

**B.** Vai trò có phạm vi thương hiệu hoặc doanh nghiệp được xem, chỉ đọc, trong quyền sẵn có. Báo cáo các kỳ cũ vẫn tính chi nhánh này. Từ chối đơn mới, biến động kho và thay đổi cấu hình. Điều chỉnh bản ghi cũ theo quy tắc của module liên quan.

> **V1**

### A7-Q01.6 — Chi nhánh đã lưu trữ mở lại thế nào?

**B.** Organization Admin đưa chi nhánh về bản nháp với mã và lịch sử cũ. Phải qua danh sách thiết lập, cấp vai trò mới và kích hoạt lại. Không tự khôi phục vai trò hoặc tùy chọn cũ (BR-496).

> **V1**

### A7-Q01.7 — Lưu trữ thương hiệu thế nào?

**B.** Organization Admin chỉ lưu trữ thương hiệu sau khi mọi chi nhánh đã được lưu trữ. Menu, món và giá của thương hiệu chuyển sang chỉ xem. Kết thúc vai trò chỉ thuộc thương hiệu đó.

> **V1** · Sau khi lưu trữ mọi chi nhánh · **Enhance** · chuyển chi nhánh sang thương hiệu khác (BR-41)

## A7-Q02 — Tạm ngưng và đóng doanh nghiệp · **V1 + Enhance**

### A7-Q02.1 — Khi nào nền tảng được tạm ngưng doanh nghiệp?

**B.** Chỉ khi doanh nghiệp yêu cầu, quá hạn phí dịch vụ, vi phạm điều khoản dịch vụ hoặc có sự cố bảo mật. Ghi lý do, người thực hiện và phạm vi. Thông báo cho các Organization Admin và đầu mối chủ sở hữu đã xác minh. Doanh nghiệp xem được lý do và cách khắc phục. BR-796 bổ sung trường hợp hết dùng thử mà chưa ký dịch vụ.

> **V1**

### A7-Q02.2 — Tạm ngưng vì quá hạn phí diễn ra thế nào?

**B.** Báo trước 7 ngày rồi chuyển doanh nghiệp sang chỉ xem. Từng chi nhánh chuyển sau giờ chốt ngày của mình, không chuyển giữa giờ bán. Ở trạng thái chỉ xem, từ chối đơn và chứng từ mới. Vẫn cho xem, thu tiền đơn đang mở, đóng ca đang mở và xuất toàn bộ theo BR-538. Khôi phục bình thường khi đã thanh toán. Không giữ dữ liệu để đòi phí. BR-612 quy định trường hợp doanh nghiệp không bao giờ thanh toán.

> **V1** · Báo trước rồi chỉ xem · **Enhance** · nhắc tự động theo gói dịch vụ

### A7-Q02.3 — Khi có sự cố bảo mật thì sao?

**B.** Chặn ngay tài khoản hoặc phạm vi bị ảnh hưởng, không cần báo trước. Chỉ chặn cả doanh nghiệp khi không khoanh vùng hẹp hơn được và ghi rõ vì sao. Báo ngay cho các Organization Admin và đầu mối chủ sở hữu. Khôi phục theo BR-496 và BR-468.

> **V1**

### A7-Q02.4 — Ai được đóng doanh nghiệp?

**B.** Organization Admin yêu cầu đóng với xác minh riêng. Đầu mối chủ sở hữu đã xác minh xác nhận theo cách tại BR-541. Khi hai vai là cùng một người, người đó xác minh riêng và thời gian chờ tại BR-601 cho phép hủy. Thông báo cho mọi quản trị viên. Nền tảng chỉ đóng doanh nghiệp theo BR-612. BR-807 quy định trường hợp doanh nghiệp đang bị hạn chế.

> **V1**

### A7-Q02.5 — Phải làm gì trước khi đóng?

**B.** Lưu trữ mọi chi nhánh theo BR-590 và mời xuất toàn bộ dữ liệu. Doanh nghiệp được từ chối xuất, lựa chọn đó được ghi lại. Giải thích rằng sau khi đóng, doanh nghiệp phải tự giữ hồ sơ mà pháp luật yêu cầu. Phí dịch vụ chưa trả xử lý theo hợp đồng, không chặn việc đóng hoặc xuất dữ liệu.

> **V1** · Xuất file · **Enhance** · chuyển thẳng sang nhà cung cấp khác

### A7-Q02.6 — Có thời gian chờ không?

**B.** Sau khi xác nhận, giữ doanh nghiệp ở trạng thái chỉ xem trong 30 ngày. Chỉ Organization Admin được truy cập để xem, xuất dữ liệu hoặc hủy yêu cầu. Khi hủy, doanh nghiệp hoạt động trở lại và từng chi nhánh đã lưu trữ vẫn phải mở lại theo BR-594. Hết 30 ngày, doanh nghiệp đã đóng và không ai trong doanh nghiệp còn quyền truy cập. BR-607 quy định cách xử lý dữ liệu. BR-804 tạm dừng thời gian chờ khi khóa vì tranh chấp.

> **V1**

### A7-Q02.7 — Tài khoản của nhân viên ra sao?

**B.** Kết thúc mọi tư cách thành viên trong doanh nghiệp đã đóng. Tài khoản cá nhân và tư cách thành viên tại doanh nghiệp khác vẫn có hiệu lực (BR-267). Bỏ doanh nghiệp đã đóng khỏi danh sách chọn của người dùng và từ chối các liên kết cũ.

> **V1**

## A7-Q03 — Hạn lưu và xóa dữ liệu · **V1 + Enhance**

Các điểm pháp lý cần luật sư xác nhận:

- Nghị định 174/2016/NĐ-CP được dẫn là có ba mức cho tài liệu kế toán: tối thiểu 5 năm, tối thiểu 10 năm và vĩnh viễn. Cần xác nhận văn bản còn hiệu lực ([trả lời của Bộ Tài chính](https://portal.mof.gov.vn/hoidapcstc/home/cthoidap/162984)).
- Luật 91/2025/QH15 được dẫn là yêu cầu doanh nghiệp xóa dữ liệu cá nhân của người lao động khi chấm dứt hợp đồng, trừ khi có thỏa thuận hoặc pháp luật khác quy định ([Tạp chí Luật sư Việt Nam](https://lsvn.vn/doanh-nghiep-phai-xoa-du-lieu-ca-nhan-nguoi-lao-dong-sau-khi-cham-dut-hop-dong-a160294.html)).

### A7-Q03.1 — Ai quyết định giữ dữ liệu bao lâu?

**B.** Nền tảng đặt một thời hạn cho từng loại bản ghi và áp dụng cho mọi doanh nghiệp, bắt đầu với các giá trị dưới đây. Các giá trị này là tạm thời cho đến khi rà soát pháp lý trước khi phát hành, nền tảng có thể điều chỉnh sau đó. Từng module nêu thời hạn cho loại bản ghi mới của mình.

| Loại bản ghi | Thời hạn |
|---|---|
| Chứng từ tài chính, đơn hàng, thanh toán, ca, biến động kho | 10 năm từ khi kết thúc năm tài chính |
| Liên hệ cá nhân của nhân viên đã nghỉ | 30 ngày sau khi nghỉ việc |
| Liên hệ khách hàng trên đơn | 90 ngày sau khi hoàn tất đơn, rồi ẩn danh |
| Lời mời chưa kích hoạt | 30 ngày sau khi hết hạn |
| Chi nhánh nháp chưa dùng | Đến khi doanh nghiệp xóa |

> **V1** · Thời hạn cố định theo loại bản ghi · **Enhance** · thời hạn dài hơn do doanh nghiệp chọn

### A7-Q03.2 — Giữ chứng từ tài chính bao lâu khi doanh nghiệp còn hoạt động?

**B.** Giữ 10 năm từ khi kết thúc năm tài chính của chứng từ, không tách nhóm ngắn hơn. Doanh nghiệp tự lưu ngoài hệ thống những hồ sơ mà pháp luật yêu cầu giữ vĩnh viễn. Lưu trữ chi nhánh không rút ngắn thời hạn.

> **V1**

### A7-Q03.3 — Dữ liệu của nhân viên đã nghỉ ra sao?

**B.** Ba mươi ngày sau khi nghỉ việc, xóa thông tin cá nhân không còn cần như liên hệ cá nhân và địa chỉ nhà. Giữ tên, mã nhân viên, thời gian làm việc, thao tác trên chứng từ và hồ sơ pháp luật yêu cầu, mỗi loại theo thời hạn riêng. Quay lại trong 30 ngày thì dùng lại thông tin sẵn có. Tài khoản cá nhân trên nền tảng là phần riêng (BR-267).

> **V1**

### A7-Q03.4 — Ai xử lý yêu cầu xóa dữ liệu của một người?

**B.** Mỗi bên xử lý phần dữ liệu mình giữ, theo bảng dưới, sau khi xác minh người yêu cầu. Câu trả lời nêu phần đã xóa, phần còn giữ và lý do. Bên này không xóa hoặc tiết lộ dữ liệu của bên khác. Thời hạn trả lời do rà soát pháp lý xác định.

| Người yêu cầu | Dữ liệu | Bên xử lý |
|---|---|---|
| Nhân viên | Hồ sơ nhân viên tại doanh nghiệp | Doanh nghiệp đó |
| Chủ tài khoản | Tài khoản cá nhân trên nền tảng | Nền tảng |
| Khách hàng | Liên hệ ghi trên đơn | Doanh nghiệp nhận đơn |

> **V1** · Người phụ trách xử lý yêu cầu · **Enhance** · cổng tự phục vụ

### A7-Q03.5 — Dữ liệu của doanh nghiệp đã đóng ra sao?

**B.** Khóa dữ liệu 90 ngày sau khi đóng. Không ai trong doanh nghiệp còn quyền truy cập. Trong thời gian này, đầu mối chủ sở hữu đã xác minh được nhận một bản xuất toàn bộ qua cách xác nhận tại BR-541. Báo lần cuối trước khi xóa, rồi xóa dữ liệu của doanh nghiệp. Chỉ giữ phần nền tảng cần để chứng minh hợp đồng, việc đóng và việc xóa.

> **V1**

### A7-Q03.6 — Bản sao lưu thì sao?

**B.** Không sửa bản sao lưu. Mỗi bản hết hạn sau 30 ngày. Sau khi khôi phục từ bản sao lưu, áp dụng lại mọi lần xóa đã thực hiện từ thời điểm sao lưu trước khi mở cho người dùng.

> **V1**

### A7-Q03.7 — Việc xóa thực hiện thế nào?

**B.** Xóa tự động theo lịch. Organization Admin được đặt lệnh giữ lại cho bản ghi cụ thể khi có tranh chấp hoặc yêu cầu của cơ quan có thẩm quyền, kèm lý do. Bản ghi đang được giữ lại không bị xóa, BR-611 giới hạn thời gian của lệnh. Nhật ký ghi loại bản ghi, số lượng và thời gian mỗi lần xóa, không ghi nội dung đã xóa.

> **V1** · Xóa theo lịch có lệnh giữ lại · **Enhance** · giấy xác nhận đã xóa

## Quyết định từ rà soát A.7 · **V1**

Các quyết định này khép những tình huống trong [rà soát A.7](../../A7-review.md).

### A7-R01 — Tài khoản cá nhân không ai dùng xử lý ra sao?

**B.** Người dùng được đóng tài khoản khi không còn tư cách thành viên nào hiệu lực. Tài khoản không có tư cách thành viên hiệu lực và không đăng nhập trong 24 tháng được báo trước, 30 ngày sau thì xóa. Đăng nhập trong thời gian đó thì giữ lại tài khoản. Hồ sơ tại các doanh nghiệp giữ tên và mã riêng theo thời hạn của mình. Mốc 24 tháng chờ rà soát pháp lý cùng BR-603.

> **V1**

### A7-R02 — Lệnh giữ lại kéo dài bao lâu?

**B.** Xem lại mỗi lệnh giữ lại sau 180 ngày. Organization Admin gia hạn kèm lý do. Sau hai lần nhắc không có trả lời, lệnh kết thúc và việc xóa trở lại bình thường. Lệnh theo yêu cầu của cơ quan có thẩm quyền chỉ kết thúc khi yêu cầu đó kết thúc.

> **V1**

### A7-R03 — Doanh nghiệp không bao giờ thanh toán thì sao?

**B.** Sau 90 ngày chỉ xem theo BR-597, gửi thông báo đóng trước 30 ngày cho các Organization Admin và đầu mối chủ sở hữu. Nếu vẫn chưa thanh toán, nền tảng đóng doanh nghiệp và áp dụng BR-607. Thanh toán trước ngày đó thì hoạt động trở lại. Vẫn xuất được dữ liệu cho đến ngày đóng. Điều khoản dịch vụ phải nêu rõ quy tắc này trước khi phát hành. BR-802 áp dụng cùng các mốc này khi hết dùng thử mà chưa ký dịch vụ. BR-805 tạm dừng các mốc này khi khóa vì tranh chấp.

> **V1**
