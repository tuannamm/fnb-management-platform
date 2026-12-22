# J.1 — Báo cáo vận hành (M46)

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [I.1](../I-workforce-and-chains/01-workforce-and-chain-operations.md) · [J.2](02-notifications-integrations-and-devices.md)

J.1 không mở lại phạm vi dữ liệu (BR-488, BR-530), việc Report Viewer chỉ xem trên màn hình (BR-507) hay các file CSV cố định (BR-727).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| J1-Q01 | V1 cần những báo cáo vận hành nào? | Đã chốt · BR-782–BR-788 |

## J1-Q01 — Báo cáo vận hành · **V1 + Enhance**

### J1-Q01.1 — Mỗi ngày chủ quán xem gì?

**B.** Hiện các số dưới đây theo ngày kinh doanh (BR-37), cả trong ngày lẫn trong tổng kết ngày, có chia tiền bán theo phương thức thanh toán. Hiện riêng đơn chưa thanh toán và khoản chưa thu được (BR-705), không trừ vào tiền bán. Quy tắc này thay cho một con số doanh thu duy nhất trong BR-585. Chỉ người được xem doanh thu mới thấy các số này (BR-566).

| CN01 trong một ngày | Số tiền |
|---|---:|
| Giá gốc của 125 đơn đã thanh toán, gồm chênh lệch giá trên nền tảng | 5.300.000đ |
| Giảm giá và món tặng | − 300.000đ |
| Tiền bán sau giảm giá | 5.000.000đ |
| Hoàn tiền ghi nhận trong ngày | − 100.000đ |
| Tiền bán sau hoàn | 4.900.000đ |
| Hiện riêng · 2 đơn chưa thanh toán | 180.000đ |
| Hiện riêng · khoản chưa thu được | 65.000đ |

> **V1** · Các số cố định trong ngày · **Enhance** · bảng điều khiển tùy chỉnh và so với kỳ trước

### J1-Q01.2 — Đơn nền tảng được tính thế nào?

**B.** Tính tổng tiền khách trả trên nền tảng là tiền bán. Khi đối soát, ghi riêng phí nền tảng và số tiền thực nhận (BR-725), không cộng thêm vào tiền bán hay tiền mặt trong két (BR-770). Phần này thuộc đợt 2.

> **V1**

### J1-Q01.3 — Hoàn tiền tính vào ngày nào?

**B.** Tính khoản hoàn vào ngày kinh doanh ghi nhận việc hoàn và liên kết với đơn gốc. Tiền bán của ngày gốc giữ nguyên. Ngày ít đơn có thể hiện số âm.

> **V1**

### J1-Q01.4 — So sánh chi nhánh thế nào?

**B.** Hiện các chi nhánh trong một bảng cho cùng kỳ, theo chi nhánh và kênh bán. Giới hạn dữ liệu theo phạm vi của người dùng trước khi tính tổng (BR-488) và yêu cầu vai trò có phạm vi thương hiệu hoặc doanh nghiệp (BR-530). Chỉ mở được đơn gốc khi có quyền xem đơn. Phần này thuộc đợt 2. BR-800 mở rộng cho người quản lý nhiều chi nhánh.

> **V1** · Một bảng so sánh · **Enhance** · xếp hạng, bộ lọc tùy chỉnh và gửi báo cáo định kỳ

### J1-Q01.5 — Có báo cáo theo món không?

**B.** Hiện số lượng và tiền bán theo món, size, tùy chọn và nhóm món. Dùng số tiền sau giảm giá, trước hoàn, trong đó giảm giá cả đơn được chia theo BR-675 và combo được chia theo BR-654. Hiện chênh lệch giá trên nền tảng thành một dòng riêng để tổng báo cáo bằng tiền bán sau giảm giá (BR-782). Combo và đơn nền tảng được thêm ở đợt 2.

> **V1** · Báo cáo món cố định · **Enhance** · gợi ý cho menu

### J1-Q01.6 — Theo dõi giảm giá, hủy món và hoàn tiền thế nào?

**B.** Hiện số lần và giá trị của giảm giá, món tặng, món hủy, hoàn tiền và khách bỏ đi, gom theo lý do. Giữ riêng từng nhóm, không cộng thành một tổng thất thoát. Không xếp hạng nhân viên (BR-778). Tên người liên quan nằm trong lịch sử đơn, và tổng kết ngày vẫn hiện tên theo BR-677. Chỉ mở được đơn gốc khi có quyền xem đơn.

> **V1** · Tổng theo lý do · **Enhance** · tự động cảnh báo số liệu bất thường

### J1-Q01.7 — V1 có hiện lãi, lỗ không?

**B.** Hiện tiền bán sau hoàn và chi phí đã duyệt (BR-715) thành hai số riêng cho cùng kỳ, kèm ghi chú rõ rằng phần chênh lệch không phải lợi nhuận. Người xem cần có quyền xem cả hai. V1 không tính lợi nhuận, vì có món chưa có công thức (BR-737) và có phiếu nhập chưa có giá (BR-745). Giá vốn ước tính của từng món vẫn theo BR-742. Phần này thuộc đợt 2.

> **V1** · Hai số riêng · **Enhance** · tính lãi, lỗ
