# A.6 — Mô hình vận hành chi nhánh

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.6 quy định một chi nhánh vận hành trong ngày thế nào với phạm vi bán hàng V1 tại BR-564. Chi tiết đơn hàng, thanh toán và ca thuộc M13, M20 và M22. A.6 không mở lại giờ chốt ngày (BR-37), giờ hoạt động tại quán (BR-499) hay tạm dừng món (BR-502).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| A6-Q01 | Ai ghi món, ai nhận tiền và đơn đi qua quán thế nào? | Đã chốt · BR-565–BR-571 |
| A6-Q02 | Mở ca, đóng ca và đối chiếu tiền mặt thế nào? | Đã chốt · BR-572–BR-578 |
| A6-Q03 | Xử lý thế nào khi quán tạm dừng, đóng sớm hoặc mất mạng? | Đang thảo luận |

## A6-Q01 — Vai trò bán hàng và luồng phục vụ · **V1 + Enhance**

### A6-Q01.1 — Thu ngân có được tạo đơn không?

**B.** Có. Thu ngân tạo đơn và xác nhận thanh toán. Phục vụ tạo đơn và gọi thêm món nhưng không xác nhận thanh toán. Cả hai có phạm vi chi nhánh và một người được giữ cả hai. Hai vai trò không có các quyền đánh dấu gạch ngang dưới đây.

| Việc | Phục vụ | Thu ngân |
|---|:---:|:---:|
| Tạo đơn, gọi thêm món | ✅ | ✅ |
| Xác nhận đã nhận tiền | — | ✅ |
| Duyệt hủy món đã gửi | — | — |
| Đổi giá | — | — |

> **V1**

### A6-Q01.2 — Phục vụ thấy những đơn nào?

**B.** Phục vụ và Thu ngân thấy mọi đơn đang mở tại chi nhánh của mình và được làm tiếp đơn do người khác tạo. Ghi lại người thực hiện từng thao tác. Phục vụ không thấy tổng doanh thu và đơn của chi nhánh khác.

> **V1**

### A6-Q01.3 — Khách trả tiền khi nào?

**B.** Đặt thời điểm thanh toán theo hình thức phục vụ. Mặc định tại chỗ trả sau, mang đi trả trước. Branch Manager được đổi cho quán. Với trả trước, món chỉ được gửi pha chế sau khi xác nhận đã nhận tiền. Với trả sau, đơn không đóng được khi chưa trả tiền hoặc chưa hủy.

> **V1**

### A6-Q01.4 — Quầy pha chế biết phải làm món gì bằng cách nào?

**B.** Mỗi chi nhánh có một danh sách món cần làm dùng chung trên web, đơn cũ trước, gồm số lượng, tùy chọn, ghi chú và bàn. Phục vụ và Thu ngân được đánh dấu đã xong hoặc hoàn tác khi nhầm. Trong V1, người pha chế dùng một trong hai vai trò này.

> **V1** · Danh sách cần làm dùng chung · **Enhance** · màn hình bếp, chia trạm và in phiếu

### A6-Q01.5 — V1 quản lý bàn thế nào?

**B.** Branch Manager quản lý danh sách bàn đơn giản của quán. Mỗi bàn có tối đa một đơn đang mở và hiện trống hoặc đang dùng. Đơn tại chỗ phải chọn bàn khi quán có danh sách bàn. Quán không có bàn thì không cần danh sách.

> **V1** · Danh sách bàn · **Enhance** · sơ đồ, đặt chỗ, chuyển và gộp bàn

### A6-Q01.6 — Ai được hủy món?

**B.** Nhân viên được bỏ món khi chưa gửi pha chế. Sau khi gửi, việc hủy cần lý do và người có tùy chọn duyệt hủy món theo BR-516 duyệt. Người yêu cầu không được tự duyệt, trừ ngoại lệ tại BR-517. Giữ món đã hủy, lý do, người yêu cầu và người duyệt trong lịch sử đơn.

> **V1**

### A6-Q01.7 — Nhận tiền có phải quyền nhạy cảm theo BR-508 không?

**B.** Xác nhận nhận tiền cho đơn bán hàng tại chi nhánh được giao là quyền thông thường. Thu ngân dùng hạn phiên của nhân viên thông thường là 30 phút không hoạt động và tối đa 12 giờ, MFA là tùy chọn. Hoàn tiền, hủy đơn đã trả và phiếu thu chi ngoài đơn vẫn là quyền nhạy cảm. BR-577 quy định tiền ra vào ngăn kéo trong ca. Quyết định này sửa BR-508.

> **V1**

## A6-Q02 — Ca bán hàng và tiền mặt · **V1 + Enhance**

### A6-Q02.1 — Ca thuộc về ai?

**B.** Một ca thuộc về một thu ngân tại một chi nhánh với một ngăn tiền. Mỗi thu ngân có tối đa một ca đang mở. Hai thu ngân làm cùng lúc có hai ca và giữ tiền riêng.

> **V1** · Một thu ngân một ngăn tiền · **Enhance** · dùng chung ngăn tiền

### A6-Q02.2 — Khi nào phải mở ca?

**B.** Thu ngân phải có ca đang mở trước khi xác nhận bất kỳ khoản thanh toán nào, kể cả chuyển khoản. Khi mở ca phải nhập tiền đầu ca, có thể là 0đ. Tạo đơn không cần mở ca. Mọi khoản thanh toán và hoàn tiền đều ghi ca tương ứng.

> **V1**

### A6-Q02.3 — Kiểm đếm tiền khi đóng ca thế nào?

**B.** Thu ngân nhập số tiền đếm được trước khi hệ thống hiện số phải có và chênh lệch. Số đã gửi không sửa được. Liệt kê chuyển khoản riêng để đối chiếu với tài khoản ngân hàng, không tính vào tiền mặt. Bảng dưới minh họa cách tính.

| Khoản | Ví dụ |
|---|---:|
| Tiền đầu ca | 500.000đ |
| Tiền mặt nhận từ đơn | + 2.000.000đ |
| Tiền mặt đã hoàn | − 0đ |
| Tiền thêm vào hoặc lấy ra | − 50.000đ |
| Số phải có | 2.450.000đ |
| Số đếm được | 2.400.000đ |
| Chênh lệch | − 50.000đ |

> **V1** · Đếm trước khi đối chiếu · **Enhance** · đếm theo mệnh giá, in báo cáo và tự đối chiếu ngân hàng

### A6-Q02.4 — Tiền bị lệch thì xử lý ra sao?

**B.** Ghi nhận mọi khoản thừa hoặc thiếu kèm lý do. Ca vẫn đóng để thu ngân ra về. Người có tùy chọn duyệt chênh lệch ca theo BR-516 xem xét sau. Thu ngân không được duyệt ca của mình, trừ ngoại lệ tại BR-517. Hệ thống không bao giờ tự trừ lương.

> **V1** · Xem xét mọi chênh lệch · **Enhance** · ngưỡng chênh lệch

### A6-Q02.5 — Đơn chưa trả khi đóng ca thì sao?

**B.** Đơn chưa trả vẫn mở tại quán và không chặn việc đóng ca. Khoản thanh toán tính vào ca của thu ngân thu tiền. Khi đóng ca, hiện số đơn còn mở.

> **V1**

### A6-Q02.6 — Có được lấy hoặc thêm tiền vào ngăn kéo giữa ca không?

**B.** Được. Thu ngân ghi số tiền, thêm vào hay lấy ra và lý do. Khoản này tính ngay vào số phải có và được gửi cho người có tùy chọn duyệt phiếu chi xem xét, kể cả sau khi đóng ca. Nếu bị từ chối, số tiền trở thành một phần chênh lệch của ca. Đây là khai báo của ca, không phải phiếu chi. Người có quyền tương ứng tạo phiếu chi sau khi được duyệt.

> **V1**

### A6-Q02.7 — Thu ngân quên đóng ca thì sao?

**B.** Ca vẫn mở. Nhắc thu ngân và Branch Manager sau giờ chốt ngày. Branch Manager được kiểm đếm và đóng thay, nhật ký ghi tên cả hai người. Thu ngân không mở được ca mới khi ca cũ còn mở. Doanh thu tính theo thời điểm thanh toán và giờ chốt tại BR-37, không theo lúc đóng ca.

> **V1**

## A6-Q03 — Trạng thái chi nhánh và gián đoạn · Đang thảo luận

Các phương án dưới đây là đề xuất. Chưa có nội dung nào là yêu cầu đã chốt. Đóng cửa vĩnh viễn thuộc A.7.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| A6-Q03.1 | V1 cần những trạng thái vận hành nào? | Mở và đóng | Mở, tạm dừng và đóng, tách khỏi bản nháp hoặc đã kích hoạt | Mỗi kênh bán một trạng thái |
| A6-Q03.2 | Trạng thái có theo giờ hoạt động không? | Không, luôn đổi bằng tay | Có, Branch Manager được mở, tạm dừng hoặc đóng sớm kèm lý do | Giờ hoạt động chỉ để tham khảo |
| A6-Q03.3 | Việc gì vẫn làm được khi quán tạm dừng hoặc đóng? | Mọi việc | Không nhận đơn hoặc món mới, đơn cũ, thanh toán, ca và việc kho vẫn tiếp tục | Không làm được gì |
| A6-Q03.4 | Mất mạng thì xử lý thế nào? | Ngừng gửi, đơn ghi giấy không nhập lại được | Ngừng gửi, đơn ghi giấy được nhập bù và đánh dấu rõ | Lưu đơn trên thiết bị rồi gửi sau |
| A6-Q03.5 | Ai được biết khi quán tạm dừng ngoài kế hoạch? | Không ai | Brand Admin và Organization Admin, kèm lý do và giờ dự kiến mở lại | Khách hàng qua tin nhắn |
| A6-Q03.6 | Ai duyệt khi Branch Manager vắng mặt? | Chờ quản lý | Người khác đã có sẵn vai trò hoặc tùy chọn cần thiết | Thu ngân lâu năm nhất tự động được quyền |
| A6-Q03.7 | Ngày kinh doanh kết thúc thế nào? | Không có gì xảy ra | Tự động tổng kết doanh thu và việc chưa xong, không khóa dữ liệu | Quản lý phải chốt ngày mới bắt đầu được ngày sau |

**Enhance** · Trạng thái theo kênh, lịch ngày lễ, người thay thế tạm thời có ngày kết thúc, thông báo cho khách và khóa ngày đã chốt.
