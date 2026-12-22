# A.7 — Quản lý vòng đời

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.7 quyết định đơn vị, doanh nghiệp và dữ liệu kết thúc hoặc quay lại thế nào. A.7 không mở lại việc xóa bản nháp chưa dùng (BR-26, BR-44, BR-58, BR-78), xử lý số dư trước khi lưu trữ kho (BR-78), kết thúc làm việc (BR-267) hay tạm dừng ngắn (BR-580). Chuyển chi nhánh sang thương hiệu khác (BR-41) và chuyển nhượng sở hữu (A1-Q11) vẫn thuộc Enhance.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| A7-Q01 | Chi nhánh và thương hiệu đóng, lưu trữ và mở lại thế nào? | Đã chốt · BR-589–BR-595 |
| A7-Q02 | Doanh nghiệp bị tạm ngưng, đóng hoặc khôi phục thế nào? | Đang thảo luận |
| A7-Q03 | Dữ liệu được giữ bao lâu và khi nào bị xóa? | Dự kiến |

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

## A7-Q02 — Tạm ngưng và đóng doanh nghiệp · Đang thảo luận

Các phương án dưới đây là đề xuất. Chưa có nội dung nào là yêu cầu đã chốt. Gói dịch vụ và phí thuộc M50. Chủ đề này chỉ quyết định quyền truy cập và dữ liệu.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| A7-Q02.1 | Khi nào nền tảng được tạm ngưng doanh nghiệp? | Bất cứ khi nào Platform Admin quyết định | Theo yêu cầu của doanh nghiệp, quá hạn phí, vi phạm điều khoản hoặc sự cố bảo mật, có ghi lý do | Không bao giờ |
| A7-Q02.2 | Tạm ngưng vì quá hạn phí diễn ra thế nào? | Chặn toàn bộ ngay | Báo trước 7 ngày, sau đó chỉ xem và vẫn xuất được dữ liệu | Chỉ nhắc nhở |
| A7-Q02.3 | Khi có sự cố bảo mật thì sao? | Vẫn báo trước 7 ngày | Chặn ngay tài khoản hoặc phạm vi bị ảnh hưởng, chỉ mở rộng khi cần | Luôn chặn cả doanh nghiệp |
| A7-Q02.4 | Ai được đóng doanh nghiệp? | Một Organization Admin | Organization Admin yêu cầu, đầu mối chủ sở hữu xác nhận | Nền tảng đóng theo email yêu cầu |
| A7-Q02.5 | Phải làm gì trước khi đóng? | Không cần gì | Lưu trữ mọi chi nhánh và được mời xuất toàn bộ dữ liệu | Trả hết phí dịch vụ trước |
| A7-Q02.6 | Có thời gian chờ không? | Không, đóng là xong ngay | 30 ngày chỉ xem, trong thời gian đó được hủy yêu cầu | Một năm |
| A7-Q02.7 | Tài khoản của nhân viên ra sao? | Bị xóa | Tư cách thành viên kết thúc, tài khoản cá nhân và việc làm ở nơi khác giữ nguyên | Vẫn truy cập được |

**Enhance** · Nhắc tự động theo gói dịch vụ, tạm ngưng theo từng module, chuyển doanh nghiệp cho chủ mới và chuyển dữ liệu thẳng sang nhà cung cấp khác.
