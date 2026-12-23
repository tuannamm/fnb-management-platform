# A.8 — Kiểm soát, bảo mật và quản trị nền tảng

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.8 tập hợp các câu hỏi mà những chủ đề khác để lại cho quản trị nền tảng. A.8 không mở lại nội dung phải loại khỏi nhật ký (BR-463, BR-515), quyền hỗ trợ (BR-535), truy cập khẩn cấp (BR-536) hay việc chặn khi có sự cố (BR-598).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| A8-Q01 | Ghi nhật ký những gì, ai đọc và giữ bao lâu? | Đã chốt · BR-613–BR-619 |
| A8-Q02 | Vai trò nào vận hành nền tảng, xử lý khôi phục và tranh chấp sở hữu thế nào? | Đã chốt · BR-620–BR-626 |
| A8-Q03 | Xử lý sự cố, sao lưu và phục hồi dịch vụ thế nào? | Đã chốt · BR-627–BR-633 |

## A8-Q01 — Nhật ký kiểm soát · **V1 + Enhance**

### A8-Q01.1 — Ai đọc nhật ký của doanh nghiệp?

**B.** Hiển thị nhật ký theo vai trò và phạm vi, theo bảng dưới. Đọc được một dòng nhật ký về giao dịch không cấp quyền mở toàn bộ chứng từ hoặc báo cáo. Nhân viên nền tảng chỉ đọc nhật ký của doanh nghiệp qua BR-535 hoặc BR-536.

| Người đọc | Nội dung |
|---|---|
| Organization Admin | Đăng nhập, phân quyền, bảo mật, cấu hình doanh nghiệp, xuất dữ liệu, truy cập của nền tảng |
| Brand Admin | Thay đổi thương hiệu, menu và giá trong phạm vi |
| Branch Manager | Hủy món, hoàn tiền, ca và tạm dừng tại chi nhánh |
| Accountant | Thay đổi chứng từ tài chính trong phạm vi |
| Mỗi người dùng | Hoạt động đăng nhập của chính mình |

> **V1** · Vai trò hiện có theo phạm vi · **Enhance** · vai trò kiểm soát viên riêng

### A8-Q01.2 — Có sửa hoặc xóa được nhật ký không?

**B.** Không ai được sửa hoặc xóa sớm nhật ký, kể cả Organization Admin và nhân viên nền tảng. Đính chính bằng một dòng mới. Nhật ký chỉ tự động bị xóa khi hết hạn lưu, trừ khi đang có lệnh giữ lại.

> **V1**

### A8-Q01.3 — V1 ghi những sự kiện nào?

**B.** Ghi một danh sách cố định các sự kiện quan trọng, theo bảng dưới. Mỗi dòng theo BR-515, nêu người thực hiện, thời gian, phạm vi và kết quả. Từng module bổ sung sự kiện quan trọng của mình vào danh sách.

| Nhóm | Sự kiện |
|---|---|
| Truy cập | Đăng nhập, thất bại, đổi mật khẩu, thêm hoặc xóa MFA |
| Phân quyền | Cấp, thu hồi, đình chỉ, ngoại lệ quản trị viên duy nhất |
| Cấu hình | Giá, món được bán, giờ hoạt động, tiền tệ |
| Tiền | Hủy món, hoàn tiền, chênh lệch ca, tiền ra vào ngăn kéo, tự xác nhận |
| Kho | Điều chỉnh tồn, chênh lệch khi nhận, hao hụt |
| Dữ liệu | Xem trường nhạy cảm, xuất file, xóa theo hạn, lệnh giữ lại |
| Nền tảng | Quyền hỗ trợ, truy cập khẩn cấp, tạm ngưng, đóng |

> **V1**

### A8-Q01.4 — Giữ nhật ký bao lâu?

**B.** Giữ nhật ký truy cập và bảo mật 2 năm. Giữ lịch sử thay đổi của chứng từ bằng thời hạn của chính chứng từ đó theo BR-603. Các thời hạn này cũng chờ rà soát pháp lý. Sau khi doanh nghiệp đóng, nhật ký theo BR-607.

> **V1**

### A8-Q01.5 — Nhật ký hiện gì về một thay đổi?

**B.** Hiện giá trị cũ và mới, che dữ liệu cá nhân và thay dữ liệu L4 bằng ghi chú đã thay đổi. Các ví dụ dưới đây áp dụng cho mọi người đọc. Không lưu giá trị đầy đủ trong nhật ký.

| Thay đổi | Hiển thị |
|---|---|
| Giá bán | 30.000đ → 3.000đ |
| Điện thoại cá nhân | `******6789` → `******1234` |
| CCCD | Đã thay đổi |

> **V1**

### A8-Q01.6 — Có xuất được nhật ký không?

**B.** Chỉ Organization Admin được xuất nhật ký, theo khoảng thời gian đã chọn và có xác minh riêng. File xuất che dữ liệu như trên màn hình và việc xuất cũng được ghi lại. Người đọc khác chỉ xem và lọc trên màn hình.

> **V1** · Xuất file · **Enhance** · gửi nhật ký sang hệ thống khác

### A8-Q01.7 — Sự kiện nào gửi cảnh báo?

**B.** Gửi các cảnh báo cố định dưới đây cho mọi Organization Admin. Khi doanh nghiệp chỉ có một quản trị viên, gửi thêm cho đầu mối chủ sở hữu, vì tài khoản đó có thể là tài khoản bị chiếm. Cảnh báo không chứa dữ liệu kinh doanh. Không ai trong doanh nghiệp tắt được các cảnh báo này. Cảnh báo được gửi đến email đã xác minh (BR-815).

| Cảnh báo | Ví dụ |
|---|---|
| Quản trị viên | Thêm hoặc gỡ Organization Admin |
| Bảo mật đăng nhập | Xóa MFA hoặc dùng thiết bị mới trên tài khoản quản trị |
| Ngoại lệ | Dùng ngoại lệ quản trị viên duy nhất |
| Thao tác lớn | Yêu cầu xuất toàn bộ hoặc đóng doanh nghiệp |
| Nền tảng | Mở truy cập khẩn cấp |

> **V1** · Cảnh báo cố định · **Enhance** · cảnh báo do doanh nghiệp chọn và phát hiện bất thường

## A8-Q02 — Nhân sự nền tảng, khôi phục và tranh chấp · **V1 + Enhance**

### A8-Q02.1 — V1 cần những vai trò nền tảng nào?

**B.** Dùng ba vai trò nền tảng theo bảng dưới, trên tài khoản tách khỏi tài khoản nghiệp vụ (BR-272). Một người được giữ nhiều vai trò, nhưng mọi việc cần duyệt đều phải có hai người khác nhau. Nền tảng phải có ít nhất hai người đủ điều kiện trước khi phát hành. BR-803 phân công sự cố, bảo trì và khôi phục thử.

| Vai trò | Được làm | Không được làm |
|---|---|---|
| Platform Admin | Tạo, tạm ngưng và đóng doanh nghiệp theo quy tắc, đề xuất nhân sự | Mặc định xem dữ liệu kinh doanh hoặc tự duyệt yêu cầu của mình |
| Hỗ trợ (Support) | Hướng dẫn người dùng, dùng quyền hỗ trợ được cấp | Sửa dữ liệu kinh doanh hoặc mở truy cập khẩn cấp |
| Người duyệt (Reviewer) | Duyệt truy cập khẩn cấp, khôi phục, sửa dữ liệu và bổ nhiệm nhân sự | Tự duyệt yêu cầu của mình |

> **V1** · Ba vai trò · **Enhance** · nhóm hỗ trợ theo khu vực

### A8-Q02.2 — Ai bổ nhiệm nhân sự nền tảng?

**B.** Platform Admin đề xuất thay đổi vai trò, một Người duyệt khác duyệt. Mọi tài khoản nền tảng dùng MFA chống lừa đảo (BR-446). Thu hồi quyền của người nghỉ việc ngay trong ngày. Tạo hai tài khoản đầu tiên khi triển khai hệ thống và ghi lại người chấp thuận.

> **V1** · Bổ nhiệm cần hai người · **Enhance** · quyền tạm thời cho nhân sự

### A8-Q02.3 — Khôi phục doanh nghiệp mất quản trị viên duy nhất thế nào?

**B.** Đầu mối chủ sở hữu xác nhận qua điện thoại hoặc email đã xác minh. Nền tảng đối chiếu bằng chứng dưới đây. Một Platform Admin và một Người duyệt là hai người khác nhau cùng duyệt. Báo cho quản trị viên cũ và chờ 24 giờ, sau đó cấp quyền cho quản trị viên mới và thu hồi quyền cũ. Nếu tài khoản cũ có thể đã bị chiếm, chặn trước theo BR-598. Nếu không liên hệ được đầu mối chủ sở hữu hoặc có người phản đối, xử lý như tranh chấp theo BR-624. BR-806 quy định trường hợp khóa vì tranh chấp trong lúc chờ. Trong V1, BR-815 chỉ dùng email làm liên hệ.

| Loại hình | Bằng chứng đối chiếu |
|---|---|
| Công ty | Giấy đăng ký doanh nghiệp và giấy tờ người đại diện |
| Hộ kinh doanh | Giấy đăng ký hộ kinh doanh và giấy tờ chủ hộ |
| Cá nhân | Giấy tờ tùy thân và thông tin thanh toán dịch vụ trước đây |

> **V1** · Quy trình xác minh thủ công · **Enhance** · công cụ quản lý vụ việc

### A8-Q02.4 — Có giữ bản chụp giấy tờ tùy thân không?

**B.** Chỉ dùng bản chụp để kiểm tra một vụ việc. Mã hóa như dữ liệu L4 và chỉ người xử lý vụ việc được xem. Xóa 30 ngày sau khi xong việc. Chỉ giữ loại giấy tờ, người kiểm tra, ngày và kết quả.

> **V1**

### A8-Q02.5 — Hai người cùng nhận là chủ doanh nghiệp thì sao?

**B.** Chỉ khóa các thao tác ảnh hưởng lớn dưới đây và giữ kinh doanh hằng ngày bình thường. Nền tảng không phân xử ai là chủ. Mở khóa khi các bên thống nhất bằng văn bản hoặc có quyết định của cơ quan có thẩm quyền. Việc khóa hoặc mở khóa cần hai người của nền tảng và được báo cho mọi bên đã biết. BR-635 quy định bằng chứng và thời hạn.

| Bị khóa | Vẫn hoạt động |
|---|---|
| Đổi đầu mối chủ sở hữu | Đơn hàng và thanh toán |
| Xuất toàn bộ dữ liệu | Nhập xuất kho |
| Đóng doanh nghiệp | Phân công nhân viên và cấp vai trò thông thường |
| Thêm hoặc gỡ Organization Admin | Báo cáo theo quyền hiện có |

> **V1**

### A8-Q02.6 — Sửa dữ liệu hỏng do lỗi phần mềm thế nào?

**B.** Viết phương án sửa và lý do, để một Người duyệt khác duyệt, chạy thử trên bản sao và sao lưu trước khi chạy thật. Ghi số bản ghi và giá trị trước, sau theo BR-617. Báo cho từng doanh nghiệp bị ảnh hưởng. Sửa chứng từ tài chính đã phát hành bằng bút toán điều chỉnh và giữ nguyên số gốc.

> **V1**

### A8-Q02.7 — Người dùng mất cả điện thoại lẫn mã khôi phục thì sao?

**B.** Organization Admin chỉ xác nhận người đó đang làm việc tại doanh nghiệp. Bộ phận hỗ trợ của nền tảng xác minh danh tính, một Người duyệt duyệt, hệ thống báo đến điện thoại và email cũ. Sau 24 giờ không có phản đối, đặt lại phương thức đăng nhập và kết thúc mọi phiên cũ. Organization Admin không bao giờ trực tiếp đặt lại tài khoản cá nhân (BR-453). Người không thuộc doanh nghiệp nào chỉ qua bước xác minh danh tính. Trong V1, BR-815 chỉ gửi thông báo qua email.

> **V1** · Khôi phục có hỗ trợ · **Enhance** · xác minh danh tính điện tử

## A8-Q03 — Sự cố, sao lưu và phục hồi · **V1 + Enhance**

### A8-Q03.1 — Phân loại sự cố thế nào?

**B.** Xếp mỗi sự cố vào một trong ba mức dưới đây. Phản hồi đầu tiên nghĩa là đã có người cụ thể nhận xử lý và báo tình trạng, chưa phải đã sửa xong. Mức nghiêm trọng cần có lịch trực luân phiên trước khi phát hành.

| Mức | Ví dụ | Phản hồi đầu tiên |
|---|---|---|
| Nghiêm trọng | Lộ dữ liệu, mất dữ liệu hoặc không chi nhánh nào bán được | 1 giờ, cả ngày lẫn đêm |
| Lớn | Hỏng một chức năng chính, ví dụ đóng ca | 4 giờ, trong khung 07:00–22:00 |
| Nhỏ | Lệch cột trên báo cáo | Ngày làm việc kế tiếp |

> **V1** · Ba mức · **Enhance** · cam kết dịch vụ theo gói

### A8-Q03.2 — Trường hợp xấu nhất được mất bao nhiêu dữ liệu gần nhất?

**B.** Tối đa 15 phút. Báo cho từng doanh nghiệp bị ảnh hưởng khoảng thời gian bị mất để quán nhập bù theo BR-582. Thiết kế kỹ thuật phải xác nhận mục tiêu này trước khi đưa vào điều khoản dịch vụ.

> **V1**

### A8-Q03.3 — Bao lâu thì phải bán hàng lại được?

**B.** Phục hồi việc ghi đơn, thu tiền và ca trong 4 giờ. Báo cáo và xuất dữ liệu có thể phục hồi sau. Trong lúc chờ, quán ghi giấy. Khi ngừng dịch vụ kéo dài qua một ngày kinh doanh, nền tảng nới giới hạn nhập bù tại BR-582 cho các chi nhánh bị ảnh hưởng. Thiết kế kỹ thuật phải xác nhận mục tiêu này trước khi đưa vào điều khoản dịch vụ.

> **V1** · Phục hồi trong 4 giờ · **Enhance** · hệ thống dự phòng ở khu vực khác

### A8-Q03.4 — Bảo vệ bản sao lưu thế nào?

**B.** Mã hóa bản sao lưu và để ở nơi khác, với quyền truy cập tách khỏi hệ thống chính. 90 ngày khôi phục thử một lần, ghi thời gian thực hiện và dữ liệu phục hồi được. Bản sao lưu hết hạn theo BR-608.

> **V1** · Sao lưu tách riêng có khôi phục thử · **Enhance** · chương trình kiểm thử bảo mật độc lập

### A8-Q03.5 — Báo cho doanh nghiệp khi ngừng dịch vụ thế nào?

**B.** Công bố tình trạng trên một trang đặt ngoài hệ thống chính. Nhắn cho Organization Admin khi sự cố nghiêm trọng hoặc lớn bắt đầu và kết thúc. Sau sự cố nghiêm trọng, gửi nguyên nhân và cách phòng tránh trong 5 ngày làm việc.

> **V1**

### A8-Q03.6 — Lộ dữ liệu cá nhân thì sao?

**B.** Trong 24 giờ sau khi xác nhận, báo cho từng doanh nghiệp bị ảnh hưởng dữ liệu nào, khoảng thời gian nào, đã làm gì và họ cần làm gì. Báo cơ quan chức năng và cá nhân liên quan trong thời hạn của pháp luật. Luật sư xác nhận thời hạn và bên có trách nhiệm báo trước khi phát hành. Cung cấp thông tin để doanh nghiệp báo cho nhân viên và khách hàng của mình.

> **V1**

### A8-Q03.7 — Bảo trì định kỳ vào lúc nào?

**B.** Báo trước 3 ngày và thực hiện trong khung 02:00–05:00 giờ Việt Nam. Báo riêng cho các quán bán trong khung đó để chuẩn bị ghi giấy. Bản vá bảo mật khẩn cấp được làm sớm hơn và báo ngay khi có thể.

> **V1**

## Quyết định từ rà soát A.8 · **V1**

Các quyết định này khép những tình huống trong [rà soát A.8](../../A8-review.md). Xem thêm [tổng kết nhóm A](../../A-summary.md).

### A8-R01 — Lời mời có hiệu lực bao lâu?

**B.** Lời mời với vai trò thông thường có hiệu lực 7 ngày. Lời mời với Organization Admin hoặc vai trò nhạy cảm theo BR-508 có hiệu lực 24 giờ. Khi một lời mời có cả hai loại thì dùng 24 giờ. Gửi lại thì tính hạn mới và hủy liên kết cũ.

> **V1**

### A8-R02 — Việc khóa khi tranh chấp có bị lạm dụng không?

**B.** Chỉ khóa theo BR-624 khi người yêu cầu đưa ra bằng chứng ban đầu thuộc các loại tại BR-622. Việc khóa kết thúc sau 30 ngày, trừ khi có bên chứng minh đang thương lượng, khởi kiện hoặc được cơ quan có thẩm quyền xem xét. Mỗi lần gia hạn tối đa 30 ngày và cần chứng minh như vậy. Bắt đầu, gia hạn và kết thúc khóa đều cần hai người của nền tảng.

> **V1**

### A8-R03 — Xây dựng V1 theo thứ tự nào?

**B.** Xây V1 theo ba đợt dưới đây. V1 chỉ hoàn tất sau đợt 3 và không quyết định V1 nào chuyển sang Enhance vì thuộc đợt sau. Các biện pháp cần cho dữ liệu khách hàng thật thuộc đợt 1: cách ly doanh nghiệp, mã hóa, MFA, phân quyền theo phạm vi, nhật ký và sao lưu có khôi phục thử. Trước đợt 3, nhân sự nền tảng xử lý yêu cầu xuất, xóa và đóng theo quy trình bằng văn bản cần hai người. Từng module sau này xếp phần việc V1 của mình vào một đợt.

| Đợt | Mục tiêu | Nội dung chính |
|---|---|---|
| 1 | Một quán bán được trọn ngày | Thiết lập, tài khoản, MFA, vai trò, menu, giá, đơn hàng, thanh toán, ca, mã hóa, nhật ký, sao lưu |
| 2 | Một chuỗi vận hành nhiều quán | Kho, yêu cầu cấp hàng, nhiều thương hiệu, ủy quyền, điều chuyển giữa các quán, lưu trữ chi nhánh |
| 3 | Nền tảng phục vụ nhiều doanh nghiệp | Quyền hỗ trợ, xuất toàn bộ, tạm ngưng, đóng doanh nghiệp, xóa tự động theo hạn, trang trạng thái |

> **V1**

### A8-R04 — Vai trò nền tảng nào xử lý sự cố, bảo trì và khôi phục thử?

**B.** Người trực, giữ vai trò nền tảng bất kỳ, nhận sự cố và cập nhật (BR-627). Platform Admin đăng trạng thái và lên lịch bảo trì (BR-631, BR-633). Khi có sự cố mà không có Platform Admin, người trực được đăng trạng thái, và nhật ký ghi rõ việc đó. Platform Admin ghi kết quả từng lần khôi phục thử, và một Người duyệt là người khác xác nhận kết quả (BR-630). Quy tắc này mở rộng BR-620.

> **V1**

### A8-R05 — Thời gian chờ đóng ra sao khi khóa vì tranh chấp?

**B.** Khi việc khóa vì tranh chấp bắt đầu trong 30 ngày chờ tại BR-601, thời gian chờ tạm dừng. Hết khóa, thời gian chờ chạy tiếp với số ngày còn lại. Trong lúc đó doanh nghiệp vẫn chỉ xem, và thông báo khóa cho mọi bên đã biết nêu số ngày còn lại. Quy tắc này sửa BR-601 và thuộc đợt 3.

> **V1**

### A8-R06 — Khóa vì tranh chấp có hoãn việc đóng do chưa trả phí không?

**B.** Việc khóa vì tranh chấp hoãn việc đóng do chưa trả phí hoặc hết dùng thử. Doanh nghiệp vẫn chỉ xem, các mốc trong BR-612 và BR-802 tạm dừng và chạy tiếp khi hết khóa. Khoản nợ vẫn còn, và trả nợ thì dùng lại bình thường ngay cả khi đang khóa. Quy tắc này sửa BR-612 và thuộc đợt 3.

> **V1**

### A8-R07 — Yêu cầu khôi phục quản trị viên ra sao khi khóa vì tranh chấp?

**B.** Khi việc khóa vì tranh chấp bắt đầu trong 24 giờ chờ tại BR-622, yêu cầu khôi phục dừng hẳn. Không thêm hoặc gỡ quản trị viên nào. Sau tranh chấp, yêu cầu mới cần đầu mối chủ sở hữu xác nhận lại và hai người duyệt lại. Việc chặn tài khoản bị chiếm theo BR-598 vẫn giữ nguyên. Quy tắc này sửa BR-622 và thuộc đợt 3.

> **V1**

### A8-R08 — Doanh nghiệp đang bị hạn chế có được yêu cầu đóng không?

**B.** Doanh nghiệp đang chỉ xem vì quá hạn phí hoặc hết dùng thử được yêu cầu đóng theo BR-599. Doanh nghiệp cũng được làm nốt việc còn lại tại BR-590, nhưng không được bán đơn mới. Từ chối yêu cầu khi đang khóa vì tranh chấp (BR-624) hoặc khi cả doanh nghiệp bị chặn vì bảo mật (BR-598), và hiện lý do. Quy tắc này giữ đúng BR-600, theo đó phí chưa trả không chặn việc đóng, và thuộc đợt 3.

> **V1**

### A8-R09 — Truy cập khẩn cấp có thay quyền hỗ trợ đã cấp không?

**B.** Truy cập khẩn cấp (BR-536) và quyền hỗ trợ do doanh nghiệp cấp (BR-535) tồn tại song song. Mỗi quyền giữ người dùng, phạm vi, thời hạn và nhật ký riêng, và kết thúc quyền này không làm hết quyền kia. Người có cả hai thấy rõ mỗi lần xem đang dùng quyền nào. Doanh nghiệp thấy cả hai và chỉ thu hồi được quyền do mình cấp. Phần này thuộc đợt 3.

> **V1**
