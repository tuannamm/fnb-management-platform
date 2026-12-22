# A.7 — Quản lý vòng đời

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.7 quyết định đơn vị, doanh nghiệp và dữ liệu kết thúc hoặc quay lại thế nào. A.7 không mở lại việc xóa bản nháp chưa dùng (BR-26, BR-44, BR-58, BR-78), xử lý số dư trước khi lưu trữ kho (BR-78), kết thúc làm việc (BR-267) hay tạm dừng ngắn (BR-580). Chuyển chi nhánh sang thương hiệu khác (BR-41) và chuyển nhượng sở hữu (A1-Q11) vẫn thuộc Enhance.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| A7-Q01 | Chi nhánh và thương hiệu đóng, lưu trữ và mở lại thế nào? | Đã chốt · BR-589–BR-595 |
| A7-Q02 | Doanh nghiệp bị tạm ngưng, đóng hoặc khôi phục thế nào? | Đã chốt · BR-596–BR-602 |
| A7-Q03 | Dữ liệu được giữ bao lâu và khi nào bị xóa? | Đang thảo luận |

## A7-Q01 — Đóng và lưu trữ đơn vị · **V1 + Enhance**

### A7-Q01.1 — Đóng cửa dài ngày thì dùng trạng thái nào?

**B.** Dùng tạm dừng dài ngày kèm ngày dự kiến mở lại. Nhân viên, vai trò, cấu hình và tồn kho giữ nguyên. Không gửi nhắc nhở tại BR-583 trước ngày dự kiến. Chỉ lưu trữ chi nhánh ngừng kinh doanh.

> **V1**

### A7-Q01.2 — Phải xử lý gì trước khi lưu trữ chi nhánh?

**B.** Chặn lưu trữ cho đến khi xong các việc dưới đây, hiện từng việc còn lại và vai trò phụ trách. Riêng khi đóng quán, V1 cho phép chuyển tồn về kho đang cấp hàng cho quán, hoặc kho khác cùng doanh nghiệp nếu không có kho cấp. Quyết định này sửa BR-75. Lưu trữ kho riêng của quán theo BR-78 khi kho đã trống.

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

**B.** Chỉ khi doanh nghiệp yêu cầu, quá hạn phí dịch vụ, vi phạm điều khoản dịch vụ hoặc có sự cố bảo mật. Ghi lý do, người thực hiện và phạm vi. Thông báo cho các Organization Admin và đầu mối chủ sở hữu đã xác minh. Doanh nghiệp xem được lý do và cách khắc phục.

> **V1**

### A7-Q02.2 — Tạm ngưng vì quá hạn phí diễn ra thế nào?

**B.** Báo trước 7 ngày rồi chuyển doanh nghiệp sang chỉ xem. Từng chi nhánh chuyển sau giờ chốt ngày của mình, không chuyển giữa giờ bán. Ở trạng thái chỉ xem, từ chối đơn và chứng từ mới. Vẫn cho xem, thu tiền đơn đang mở, đóng ca đang mở và xuất toàn bộ theo BR-538. Khôi phục bình thường khi đã thanh toán. Không giữ dữ liệu để đòi phí.

> **V1** · Báo trước rồi chỉ xem · **Enhance** · nhắc tự động theo gói dịch vụ

### A7-Q02.3 — Khi có sự cố bảo mật thì sao?

**B.** Chặn ngay tài khoản hoặc phạm vi bị ảnh hưởng, không cần báo trước. Chỉ chặn cả doanh nghiệp khi không khoanh vùng hẹp hơn được và ghi rõ vì sao. Báo ngay cho các Organization Admin và đầu mối chủ sở hữu. Khôi phục theo BR-496 và BR-468.

> **V1**

### A7-Q02.4 — Ai được đóng doanh nghiệp?

**B.** Organization Admin yêu cầu đóng với xác minh riêng. Đầu mối chủ sở hữu đã xác minh xác nhận theo cách tại BR-541. Khi hai vai là cùng một người, người đó xác minh riêng và thời gian chờ tại BR-601 cho phép hủy. Thông báo cho mọi quản trị viên.

> **V1**

### A7-Q02.5 — Phải làm gì trước khi đóng?

**B.** Lưu trữ mọi chi nhánh theo BR-590 và mời xuất toàn bộ dữ liệu. Doanh nghiệp được từ chối xuất, lựa chọn đó được ghi lại. Giải thích rằng sau khi đóng, doanh nghiệp phải tự giữ hồ sơ mà pháp luật yêu cầu. Phí dịch vụ chưa trả xử lý theo hợp đồng, không chặn việc đóng hoặc xuất dữ liệu.

> **V1** · Xuất file · **Enhance** · chuyển thẳng sang nhà cung cấp khác

### A7-Q02.6 — Có thời gian chờ không?

**B.** Sau khi xác nhận, giữ doanh nghiệp ở trạng thái chỉ xem trong 30 ngày. Chỉ Organization Admin được truy cập để xem, xuất dữ liệu hoặc hủy yêu cầu. Khi hủy, doanh nghiệp hoạt động trở lại và từng chi nhánh đã lưu trữ vẫn phải mở lại theo BR-594. Hết 30 ngày, doanh nghiệp đã đóng và không ai trong doanh nghiệp còn quyền truy cập. A7-Q03 quyết định dữ liệu được xử lý thế nào.

> **V1**

### A7-Q02.7 — Tài khoản của nhân viên ra sao?

**B.** Kết thúc mọi tư cách thành viên trong doanh nghiệp đã đóng. Tài khoản cá nhân và tư cách thành viên tại doanh nghiệp khác vẫn có hiệu lực (BR-267). Bỏ doanh nghiệp đã đóng khỏi danh sách chọn của người dùng và từ chối các liên kết cũ.

> **V1**

## A7-Q03 — Hạn lưu và xóa dữ liệu · Đang thảo luận

Các phương án dưới đây là đề xuất. Chưa có nội dung nào là yêu cầu đã chốt. Mọi thời hạn cần rà soát pháp lý trước khi phát hành. Hạn lưu và người đọc nhật ký thuộc A.8.

Các điểm pháp lý cần luật sư xác nhận:

- Nghị định 174/2016/NĐ-CP được dẫn là có ba mức cho tài liệu kế toán: tối thiểu 5 năm, tối thiểu 10 năm và vĩnh viễn. Cần xác nhận văn bản còn hiệu lực ([trả lời của Bộ Tài chính](https://portal.mof.gov.vn/hoidapcstc/home/cthoidap/162984)).
- Luật 91/2025/QH15 được dẫn là yêu cầu doanh nghiệp xóa dữ liệu cá nhân của người lao động khi chấm dứt hợp đồng, trừ khi có thỏa thuận hoặc pháp luật khác quy định ([Tạp chí Luật sư Việt Nam](https://lsvn.vn/doanh-nghiep-phai-xoa-du-lieu-ca-nhan-nguoi-lao-dong-sau-khi-cham-dut-hop-dong-a160294.html)).

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| A7-Q03.1 | Ai quyết định giữ dữ liệu bao lâu? | Không ai, giữ mọi thứ | Nền tảng đặt thời hạn cho từng loại bản ghi | Mỗi doanh nghiệp tự đặt mọi thời hạn |
| A7-Q03.2 | Giữ chứng từ tài chính bao lâu khi doanh nghiệp còn hoạt động? | 5 năm | 10 năm từ khi kết thúc năm tài chính | Vĩnh viễn |
| A7-Q03.3 | Dữ liệu của nhân viên đã nghỉ ra sao? | Giữ tất cả | Xóa thông tin cá nhân không còn cần sau 30 ngày, giữ lịch sử công việc và hồ sơ pháp luật yêu cầu | Xóa tất cả, kể cả trên chứng từ cũ |
| A7-Q03.4 | Ai xử lý yêu cầu xóa dữ liệu của một người? | Nền tảng xóa hết ngay | Từng doanh nghiệp xử lý hồ sơ của mình, nền tảng xử lý tài khoản, có trả lời kèm lý do | Không nhận yêu cầu |
| A7-Q03.5 | Dữ liệu của doanh nghiệp đã đóng ra sao? | Xóa ngay ngày đóng | Khóa 90 ngày, báo lần cuối rồi xóa | Giữ 10 năm |
| A7-Q03.6 | Bản sao lưu thì sao? | Sửa ngay | Tự hết hạn theo chu kỳ 30 ngày, khi khôi phục phải áp dụng lại các lần xóa trước đó | Không áp dụng quy tắc |
| A7-Q03.7 | Việc xóa thực hiện thế nào? | Làm bằng tay | Tự động theo lịch, có lệnh giữ lại khi tranh chấp và nhật ký không chứa nội dung đã xóa | Chỉ khi hết dung lượng |

**Enhance** · Thời hạn dài hơn do doanh nghiệp chọn, kho lưu trữ cho dữ liệu cũ, cổng tự phục vụ về dữ liệu cá nhân và giấy xác nhận đã xóa.
