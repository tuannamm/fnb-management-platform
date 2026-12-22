# A.6 — Mô hình vận hành chi nhánh

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.6 quy định một chi nhánh vận hành trong ngày thế nào với phạm vi bán hàng V1 tại BR-564. Chi tiết đơn hàng, thanh toán và ca thuộc M13, M20 và M22. A.6 không mở lại giờ chốt ngày (BR-37), giờ hoạt động tại quán (BR-499) hay tạm dừng món (BR-502).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| A6-Q01 | Ai ghi món, ai nhận tiền và đơn đi qua quán thế nào? | Đã chốt · BR-565–BR-571 |
| A6-Q02 | Mở ca, đóng ca và đối chiếu tiền mặt thế nào? | Đã chốt · BR-572–BR-578 |
| A6-Q03 | Xử lý thế nào khi quán tạm dừng, đóng sớm hoặc mất mạng? | Đã chốt · BR-579–BR-585 |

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

**B.** Mỗi chi nhánh có một danh sách món cần làm dùng chung trên web, đơn cũ trước, gồm số lượng, tùy chọn, ghi chú và bàn. Phục vụ và Thu ngân được đánh dấu đã xong hoặc hoàn tác khi nhầm. Trong V1, người pha chế dùng một trong hai vai trò này. BR-693 bổ sung cách lọc theo khu chế biến.

> **V1** · Danh sách cần làm dùng chung · **Enhance** · màn hình bếp, chia trạm và in phiếu

### A6-Q01.5 — V1 quản lý bàn thế nào?

**B.** Branch Manager quản lý danh sách bàn đơn giản của quán. Mỗi bàn có tối đa một đơn đang mở, trừ trường hợp tại BR-692, và hiện trống hoặc đang dùng. Đơn tại chỗ phải chọn bàn khi quán có danh sách bàn. Quán không có bàn thì không cần danh sách.

> **V1** · Danh sách bàn, chuyển sang bàn trống (BR-673) · **Enhance** · sơ đồ, đặt chỗ và gộp bàn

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

**B.** Thu ngân nhập số tiền đếm được trước khi hệ thống hiện số phải có và chênh lệch. Số đã gửi không sửa được. BR-717 quy định tiền chuyển vào két của quán. Liệt kê chuyển khoản riêng để đối chiếu với tài khoản ngân hàng, không tính vào tiền mặt. Bảng dưới minh họa cách tính.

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

## A6-Q03 — Trạng thái chi nhánh và gián đoạn · **V1 + Enhance**

### A6-Q03.1 — V1 cần những trạng thái vận hành nào?

**B.** Chi nhánh đã kích hoạt có trạng thái mở, tạm dừng hoặc đóng. Tách các trạng thái này khỏi vòng đời, theo bảng dưới. Trong V1, tại chỗ và mang đi dùng chung một trạng thái.

| Nhóm trạng thái | Trả lời câu hỏi | Giá trị |
|---|---|---|
| Vòng đời | Chi nhánh này có tồn tại để kinh doanh không? | Bản nháp, đã kích hoạt, lưu trữ |
| Vận hành | Ngay lúc này có nhận khách không? | Mở, tạm dừng, đóng |

> **V1** · Ba trạng thái vận hành · **Enhance** · trạng thái theo kênh

### A6-Q03.2 — Trạng thái có theo giờ hoạt động không?

**B.** Chi nhánh tự mở và đóng theo giờ hoạt động. Branch Manager được mở thêm giờ, đóng sớm hoặc tạm dừng kèm lý do. Mở thêm giờ hoặc đóng sớm có hiệu lực đến lần chuyển trạng thái kế tiếp theo giờ hoạt động. Tạm dừng kéo dài đến khi người có quyền mở lại.

> **V1** · Giờ theo tuần và thay đổi bằng tay · **Enhance** · lịch ngày lễ

### A6-Q03.3 — Việc gì vẫn làm được khi quán tạm dừng hoặc đóng?

**B.** Từ chối đơn mới và món gọi thêm. Vẫn làm xong món đã gửi, thu tiền, hủy món có duyệt, đóng ca, nhập xuất kho và sửa cấu hình. Máy chủ áp dụng quy tắc này cho mọi kênh và yêu cầu API.

> **V1**

### A6-Q03.4 — Mất mạng thì xử lý thế nào?

**B.** Báo mất kết nối và ngừng gửi. Không lưu đơn trên thiết bị để gửi sau. Quán được ghi đơn ra giấy. Khi có mạng, thu ngân kiểm tra đơn đã có trên hệ thống chưa, rồi nhập bù kèm lý do. Chỉ nhập bù cho ngày kinh doanh hiện tại hoặc ngày liền trước, trừ khi BR-629 nới giới hạn sau sự cố của nền tảng, và luôn đánh dấu rõ. Cách ghi theo bảng dưới.

| Đơn nhập bù | Cách ghi |
|---|---|
| Giờ thực tế | Do thu ngân nhập |
| Giờ nhập | Do hệ thống ghi |
| Giá | Giá có hiệu lực tại giờ thực tế |
| Ngày kinh doanh | Theo giờ thực tế |
| Ca | Ca của thu ngân đã nhận tiền (BR-586) |

> **V1**

### A6-Q03.5 — Ai được biết khi quán tạm dừng ngoài kế hoạch?

**B.** Khi tạm dừng phải nhập lý do và giờ dự kiến mở lại. Hiển thị cả hai cho Brand Admin và Organization Admin và gửi thông báo. Nhắc Branch Manager khi quá giờ dự kiến mà quán vẫn tạm dừng.

> **V1** · Thông báo nội bộ · **Enhance** · thông báo cho khách

### A6-Q03.6 — Ai duyệt khi Branch Manager vắng mặt?

**B.** Chỉ người đã có sẵn vai trò hoặc tùy chọn duyệt cần thiết mới được xử lý. Organization Admin được gán nhiều Branch Manager cho một quán hoặc cấp riêng một tùy chọn duyệt cho ca trưởng. Không tự chuyển quyền theo thâm niên. Cảnh báo Organization Admin khi chi nhánh không có ai hoặc chỉ có một người duyệt được việc hủy món.

> **V1** · Cấp quyền sẵn từ trước · **Enhance** · người thay thế tạm thời

### A6-Q03.7 — Ngày kinh doanh kết thúc thế nào?

**B.** Sau giờ chốt, tạo bản tổng kết cho Branch Manager gồm doanh thu đã thu, ca chưa đóng, đơn chưa trả, chênh lệch ca chờ duyệt và đơn nhập bù. Cập nhật lại khi có dữ liệu bổ sung cho ngày đó. Không khóa dữ liệu và không chặn ngày sau bắt đầu. Nhóm tài chính quyết định việc khóa kỳ kế toán.

> **V1** · Tổng kết ngày · **Enhance** · khóa ngày đã chốt

## Quyết định từ rà soát A.6 · **V1**

Các quyết định này khép những tình huống trong [rà soát A.6](../../A6-review.md).

### A6-R01 — Khoản tiền mặt nhập bù tính vào ca nào?

**B.** Đơn nhập bù ghi rõ thu ngân đã nhận tiền và tính vào ca của người đó. Nếu ca đã đóng, tính lại chênh lệch và gửi xem xét lại. Ghi riêng người nhập đơn. Quyết định này sửa dòng ca trong BR-582.

> **V1**

### A6-R02 — Ai hoàn tiền cho đơn đã trả?

**B.** Thu ngân yêu cầu hoàn tiền kèm lý do. Người có tùy chọn duyệt hoàn tiền theo BR-516 duyệt. Người yêu cầu không được tự duyệt, trừ ngoại lệ tại BR-517. Tiền mặt hoàn lại trừ vào ca đang mở của người yêu cầu. Giữ khoản thanh toán gốc và liên kết khoản hoàn với khoản đó. BR-706 quy định hoàn một phần và hoàn bằng chuyển khoản.

> **V1**

### A6-R03 — Chi nhánh mới có người duyệt bằng cách nào?

**B.** Khi Organization Admin gán Branch Manager, hệ thống gợi ý tùy chọn duyệt hủy món, chênh lệch ca và hoàn tiền. Organization Admin xác nhận hoặc bỏ từng mục, không cấp gì khi chưa xác nhận. Danh sách thiết lập tại BR-557 báo chi nhánh chưa có người duyệt nhưng không chặn kích hoạt.

> **V1**
