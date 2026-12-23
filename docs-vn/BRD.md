# F&B PRO — Tài liệu yêu cầu nghiệp vụ (BRD)

> [Phạm vi phát hành](release-scope.md) · Loại bỏ POS và xử lý ngoại tuyến. Thao tác nghiệp vụ cần kết nối mạng. Đã chốt ưu tiên đến J3-R04, A8-R09, A1-R12 và A3-R08. Enhance chỉ xem xét khi cần. Mục đã loại chỉ giữ để tra cứu lịch sử.

**Bản nháp 0.1.** [Sơ đồ đọc tài liệu](README.md) · [Biên bản quyết định](modules/A-organization-management/01-business-structure.md) · [A.2](modules/A-organization-management/02-users-and-identity.md)

## 1. Nhu cầu kinh doanh
Quán độc lập, chuỗi và đơn vị nhượng quyền cần quản lý nhiều thương hiệu trên cùng nền tảng. Một người có thể quản lý quán này và làm việc cho quán khác. Quyền truy cập phải phù hợp với doanh nghiệp đang thao tác. Doanh nghiệp cần tự tạo tài khoản nhân viên mà không phải nhờ đội vận hành nền tảng.

## 2. Phạm vi và các bên liên quan
[Danh mục](product-scope.md) gồm [49 module](modules/README.md). V1 có hai ứng dụng web và trang menu cho khách ([PA-Q02](product-architecture.md)). BR-794–BR-798 đã chốt gói dịch vụ, chỉ còn mức phí chưa chốt. [SRS](srs/00-common.md) mô tả cách từng chức năng hoạt động, và [bảng đối chiếu yêu cầu](srs/traceability.md) gắn mỗi quy tắc V1 với một phần xây dựng.
- A–B. Quản trị viên nền tảng và doanh nghiệp thiết lập tổ chức, quyền truy cập, sản phẩm và thực đơn.
- C–E. Khách, phục vụ, thu ngân, bếp và kế toán theo dõi đơn từ lúc gọi món đến chế biến, thanh toán và đối soát.
- F. Bộ phận mua hàng, kho và sản xuất theo dõi nguồn cung, công thức, tồn kho và hao hụt.
- G–H. Khách và đội marketing sử dụng chương trình thành viên, đặt món QR và cửa hàng số mang nhận diện riêng. Các phần này thuộc Enhance, trừ trang menu chỉ để xem (BR-662).
- I–J. Chủ doanh nghiệp, quản lý và đội vận hành nền tảng theo dõi nhân sự, chi nhánh, báo cáo, tích hợp và thiết bị.

## 3. Yêu cầu đã chốt và tình huống nghiệm thu đề xuất
Các tình huống minh họa kết quả mong đợi. Chưa có kiểm thử trên phần mềm.

### BR-01 · A1-Q01.1
Một tài khoản có thể sở hữu và tham gia nhiều doanh nghiệp độc lập. Kiểm tra Nam dùng cùng tài khoản cho Mây Coffee và Bếp Nhà mà không cần tài khoản thứ hai.

> **V1**

### BR-02 · A1-Q01.2
Người dùng nghiệp vụ không được tự đăng ký. Platform Admin cấp tài khoản Organization Admin đầu tiên. Doanh nghiệp quản lý việc bổ sung quản trị viên. Organization Admin và người được ủy quyền cụ thể được tạo tài khoản nhân viên trong phạm vi cho phép. (A2-Q03.1–2)

> **V1**
Kiểm tra Platform Admin tạo được quản trị viên Mây Coffee nhưng không thể trực tiếp tạo thu ngân. Quản trị viên này tạo được thu ngân tại Mây Coffee và không thể tạo tại Bếp Nhà nếu chưa được cấp quyền riêng.

### BR-03 · A1-Q01.3
Vai trò độc lập theo doanh nghiệp. Kiểm tra Nam là chủ Mây Coffee và thu ngân tại Lá Tea chỉ có quyền thu ngân khi làm việc tại Lá Tea.

> **V1**

### BR-04 · A1-Q02.1
Tenant và Organization tương ứng một-một. Kiểm tra doanh nghiệp độc lập thứ hai có Tenant riêng dù cùng quản trị viên.

> **V1**

### BR-05 · A1-Q02.2
Hỗ trợ cá nhân, hộ kinh doanh, công ty và các tổ chức kinh doanh khác. Kiểm tra khi tạo Organization cho hộ kinh doanh, hệ thống không bắt buộc chọn loại hình công ty.

> **V1**

### BR-06 · A1-Q02.3
Platform Admin chọn tạo Organization trống hoặc thiết lập sẵn thương hiệu và chi nhánh đầu tiên. Kiểm tra cách thứ nhất không tạo thương hiệu hay chi nhánh, cách thứ hai tạo một thương hiệu có một chi nhánh.

> **V1**

### BR-07 · A1-Q02.4
Chia sẻ giữa các doanh nghiệp cần cấp quyền rõ ràng. Kiểm tra nhân viên Mây Coffee không thể xem doanh thu Bếp Nhà chỉ vì hai quán có chung chủ.

> **V1**

### BR-08 · A1-Q03.1
Một doanh nghiệp có thể quản lý nhiều chủ thể kinh doanh. Mỗi chi nhánh có tối đa một chủ thể chính tại một thời điểm. BR-809 cho phép một chủ thể trong V1.

> **V1** · Một chủ thể khi cần · **Enhance** · nhiều chủ thể

Nghiệm thu đề xuất — Hai chi nhánh có thể dùng hai chủ thể khác nhau. Từ chối hai liên kết chính có thời gian hiệu lực chồng lấn tại cùng một chi nhánh.

### BR-09 · A1-Q03.2
Có thể bỏ qua khi khởi tạo. Chỉ yêu cầu bổ sung thông tin còn thiếu khi thực hiện nghiệp vụ cần thông tin đó. BR-811 liệt kê các nghiệp vụ đó.

> **V1**

Nghiệm thu đề xuất — Tạo doanh nghiệp trống. Kiểm tra nghiệp vụ cần chủ thể yêu cầu bổ sung thông tin trước khi hoàn tất.

### BR-10 · A1-Q03.3
Chỉ Organization Admin của doanh nghiệp tương ứng được tạo và quản lý hồ sơ chủ thể. Riêng vai trò Platform Admin, Owner hoặc quyền xem báo cáo không cấp quyền này.

> **V1**

Nghiệm thu đề xuất — Kiểm tra quản trị viên doanh nghiệp sửa được hồ sơ và người chỉ có quyền xem báo cáo không sửa được.

### BR-11 · A1-Q03.4
Doanh nghiệp đặt mặc định. Thương hiệu có thể đặt ngoại lệ. Cấu hình riêng của chi nhánh được ghi đè theo quyền và có ưu tiên cao nhất. Chọn chủ thể đã có khác với sửa hồ sơ chủ thể. Trong V1, BR-809 chỉ cho phép chủ thể mặc định của doanh nghiệp.

> **V1** · Dùng mặc định doanh nghiệp · **Enhance** · ghi đè theo thương hiệu và chi nhánh

Nghiệm thu đề xuất — Nếu doanh nghiệp chọn A, thương hiệu chọn B và chi nhánh chọn C, kết quả là C. Bỏ cấu hình C thì dùng B. Bỏ cả hai ngoại lệ thì dùng A.

### BR-12 · A1-Q03.5
Được thay đổi khi có phê duyệt, hỗ trợ hẹn thời điểm hiệu lực và giữ nguyên chủ thể trên giao dịch, hóa đơn lịch sử. BR-810 quy định việc duyệt và ngày áp dụng.

> **V1** · Giữ lịch sử và chặn đổi chưa duyệt · **Enhance** · hẹn lịch thay đổi

Nghiệm thu đề xuất — Với thay đổi đã duyệt có hiệu lực ngày 01/07, giao dịch ngày 30/06 vẫn thuộc chủ thể cũ và giao dịch mới từ 01/07 thuộc chủ thể mới. Thay đổi chưa duyệt không được có hiệu lực.

### BR-13 · A1-Q03.6
Hỗ trợ cả phân quyền và báo cáo theo chủ thể. Báo cáo chỉ hiển thị dữ liệu trong phạm vi người xem được cấp quyền.

> **V1** · Giới hạn quyền và báo cáo · **Enhance** · báo cáo nhiều chủ thể

Nghiệm thu đề xuất — Người chỉ được xem A thấy doanh thu A và không xem được doanh thu B qua số tổng hợp hoặc chi tiết.

### BR-14 · A1-Q03.7
Quản lý tài liệu, thời hạn hiệu lực, lịch sử phiên bản và cảnh báo hết hạn theo từng chủ thể.

> **Enhance**

Nghiệm thu đề xuất — Thay giấy phép, kiểm tra vẫn tra cứu được phiên bản cũ và có cảnh báo hết hạn cho phiên bản hiện hành.

### BR-15 · A1-Q04.1
Một doanh nghiệp có thể sở hữu nhiều thương hiệu, không giới hạn số lượng ở cấp nghiệp vụ.

> **V1**

Nghiệm thu đề xuất — Tạo thương hiệu thứ hai trong cùng doanh nghiệp.

### BR-16 · A1-Q04.2
Mỗi thương hiệu thuộc duy nhất một doanh nghiệp. Doanh nghiệp khác chỉ được sử dụng thương hiệu trong phạm vi và thời hạn được cấp quyền nhượng quyền. (A1-Q09.1)

> **V1** · Một doanh nghiệp sở hữu · **Enhance** · nhượng quyền

Nghiệm thu đề xuất — Cho B dùng M01 theo F01 tại CN03. Từ chối sử dụng ngoài F01 dù hai bên có chung chủ sở hữu.

### BR-17 · A1-Q04.3
Các thương hiệu độc lập, ngang cấp. Không tổ chức theo thương hiệu mẹ, thương hiệu con hay nhóm thương hiệu.

> **V1**

Nghiệm thu đề xuất — Tạo thương hiệu không yêu cầu chọn thương hiệu mẹ hoặc nhóm.

### BR-18 · A1-Q04.4
Mọi chi nhánh đều phải thuộc một thương hiệu, kể cả khi doanh nghiệp chỉ có một quán.

> **V1**

Nghiệm thu đề xuất — Từ chối tạo chi nhánh chỉ gắn với doanh nghiệp.

### BR-19 · A1-Q04.5
Sau khởi tạo, chỉ Organization Admin được tạo thương hiệu. Platform Admin có thể thiết lập thương hiệu đầu tiên khi khởi tạo theo A1-Q02.3.

> **V1**

Nghiệm thu đề xuất — Sau khởi tạo, cho phép Organization Admin thêm thương hiệu và từ chối người chỉ có vai trò Brand Admin.

### BR-20 · A1-Q04.6
Có. Brand Admin quản lý một hoặc nhiều thương hiệu được phân công trong doanh nghiệp.

> **V1**

Nghiệm thu đề xuất — Phân công A và B. Kiểm tra việc phân công này không cấp quyền quản lý C.

### BR-21 · A1-Q04.7
Trong cùng doanh nghiệp, dữ liệu thương hiệu mặc định độc lập. Có thể cấu hình chia sẻ theo từng loại dữ liệu. BR-523 giữ nguyên liệu, đơn vị tính và nhà cung cấp trong một danh mục của doanh nghiệp.

> **V1** · Tách dữ liệu thương hiệu · **Enhance** · cấu hình chia sẻ

Nghiệm thu đề xuất — Chia sẻ thực đơn không tự động chia sẻ hồ sơ khách hàng.

### BR-22 · A1-Q04.8
Hỗ trợ tạo mới, sao chép, dùng mẫu và nhập dữ liệu.

> **V1** · Tạo thủ công · **Enhance** · sao chép, mẫu và nhập dữ liệu

Nghiệm thu đề xuất — Kiểm tra quản trị viên có quyền có thể bắt đầu cả bốn quy trình.

### BR-23 · A1-Q04.9
Mỗi thương hiệu có thể cấu hình riêng giao diện quản trị, nhân viên, website và khách hàng.

> **V1** · Tên và logo thương hiệu · **Enhance** · giao diện riêng cho từng ứng dụng

### BR-24 · A1-Q04.10
Cho phép đổi tên và nhận diện, lưu phiên bản, xem trước, hẹn lịch áp dụng và khôi phục phiên bản cũ.

> **Enhance**

Nghiệm thu đề xuất — Xem trước nhận diện mới, hẹn giờ áp dụng rồi khôi phục phiên bản cũ sau khi xuất bản.

### BR-25 · A1-Q04.11
Có. Thương hiệu có thể tồn tại ở trạng thái nháp khi chưa có chi nhánh. Lý do là thương hiệu có thể kinh doanh online trước khi mở cửa hàng vật lý.

> **V1**

Nghiệm thu đề xuất — Lưu bản nháp chưa có chi nhánh. Xem BR-29 và BR-30 khi kích hoạt bán online.

### BR-26 · A1-Q04.12
Chỉ được xóa vĩnh viễn bản nháp chưa phát sinh dữ liệu nghiệp vụ. Các trường hợp khác chỉ được lưu trữ.

> **V1**

Nghiệm thu đề xuất — Cho phép xóa bản nháp trống. Chặn xóa bản nháp đã có dữ liệu nghiệp vụ và thương hiệu đang hoạt động kể cả khi chưa có doanh số.

### BR-27 · A1-Q05.1
Một thương hiệu có thể có nhiều chi nhánh, không giới hạn ở cấp nghiệp vụ.

> **V1**

Nghiệm thu đề xuất — Thêm chi nhánh thứ hai.

### BR-28 · A1-Q05.2
Mỗi chi nhánh thuộc đúng một thương hiệu tại một thời điểm.

> **V1**

Nghiệm thu đề xuất — Chặn liên kết đồng thời.

### BR-29 · A1-Q05.3
Hỗ trợ chi nhánh vật lý và trực tuyến, mỗi giao dịch bán thuộc một chi nhánh.

> **V1** · Gắn giao dịch với chi nhánh thực · **Enhance** · chi nhánh ảo

Nghiệm thu đề xuất — Nhận đơn qua chi nhánh trực tuyến khi chưa có cửa hàng.

### BR-30 · A1-Q05.4
Cho chọn tự tạo hoặc thiết lập thủ công chi nhánh trực tuyến khi kích hoạt.

> **Enhance**

Nghiệm thu đề xuất — Thử cả hai cách từ thương hiệu chưa có chi nhánh.

### BR-31 · A1-Q05.5
Cho phép bật tắt độc lập nhiều hình thức phục vụ.

> **V1** · Tại chỗ và mang đi · **Enhance** · hình thức khác

Nghiệm thu đề xuất — Tắt giao hàng và giữ phục vụ tại bàn.

### BR-32 · A1-Q05.6
Hỗ trợ nhiều kênh với cấu hình và trạng thái riêng.

> **Enhance**

### BR-33 · A1-Q05.7
Cho phép một chi nhánh thuộc nhiều nhóm tùy chọn.

> **Enhance**

Nghiệm thu đề xuất — Gỡ nhóm Kiosk nhưng giữ nhóm Miền Nam.

### BR-34 · A1-Q05.8
Organization Admin và Brand Admin được cấp quyền.

> **V1**

Nghiệm thu đề xuất — Chặn Brand Admin chưa có quyền.

### BR-35 · A1-Q05.9
Quản lý nhiều chi nhánh được giao thuộc nhiều thương hiệu trong cùng doanh nghiệp.

> **V1**

Nghiệm thu đề xuất — Chặn truy cập chi nhánh chưa được giao.

### BR-36 · A1-Q05.10
Cấu hình theo ngày, khung giờ, kênh, hình thức phục vụ, ngày lễ, xuyên đêm và đặt trước.

> **V1** · Lịch mở cửa theo tuần · **Enhance** · lịch theo kênh, ngày đặc biệt và đặt trước

Nghiệm thu đề xuất — Kiểm tra giờ ngừng giao ngày lễ khi vẫn cho đến lấy.

### BR-37 · A1-Q05.11
Cho phép cấu hình mốc kết thúc ngày kinh doanh riêng mỗi chi nhánh. Mốc mới áp dụng từ ngày kinh doanh kế tiếp (BR-556).

> **V1**

Nghiệm thu đề xuất — Với mốc 02:00, đơn lúc 00:30 thuộc ngày kinh doanh trước và vẫn giữ giờ giao dịch thực.

### BR-38 · A1-Q05.12
Cho phép cấu hình khách chọn, hệ thống tự động và nhân viên điều phối.

> **Enhance**

Nghiệm thu đề xuất — Thử cả ba cách.

### BR-39 · A1-Q05.13
Mặc định cùng chi nhánh, cho phép tách chi nhánh bán và thực hiện theo quy trình cấu hình.

> **V1** · Cùng chi nhánh xử lý · **Enhance** · chi nhánh khác thực hiện

Nghiệm thu đề xuất — Kiểm tra báo cáo hợp nhất chỉ ghi nhận một lần khi chi nhánh khác làm món.

### BR-40 · A1-Q05.14
Cho chuyển hai chiều vật lý và trực tuyến sau kiểm tra điều kiện, phê duyệt và giữ lịch sử.

> **Enhance**

Nghiệm thu đề xuất — Chặn chuyển đổi chưa duyệt.

### BR-41 · A1-Q05.15
Cho chuyển trong cùng doanh nghiệp với phê duyệt, hẹn lịch, kiểm tra dữ liệu liên quan và giữ lịch sử.

> **Enhance**

Nghiệm thu đề xuất — Giữ doanh số cũ theo thương hiệu ban đầu.

### BR-42 · A1-Q05.16
Tách trạng thái quản trị, vận hành và từng kênh bán.

> **V1** · Trạng thái chi nhánh · **Enhance** · trạng thái riêng theo kênh

Nghiệm thu đề xuất — Chi nhánh đang hoạt động vẫn mở khi một kênh tạm dừng.

### BR-43 · A1-Q05.17
Tạo mới, sao chép, dùng mẫu hoặc nhập dữ liệu.

> **V1** · Tạo thủ công · **Enhance** · sao chép, mẫu và nhập dữ liệu

Nghiệm thu đề xuất — Kiểm tra cả bốn cách.

### BR-44 · A1-Q05.18
Chỉ xóa vĩnh viễn bản nháp chưa có dữ liệu nghiệp vụ, các trường hợp khác chỉ lưu trữ.

> **V1**

Nghiệm thu đề xuất — Chặn xóa khi đã có đơn.

### BR-45 · A1-Q06.1
Location là đối tượng độc lập có thể tái sử dụng.

> **V1**

Nghiệm thu đề xuất — Liên kết chi nhánh thứ hai mà không tạo bản sao địa điểm.

### BR-46 · A1-Q06.2
Organization quản lý danh mục địa điểm.

> **V1**

Nghiệm thu đề xuất — Kiểm tra danh mục theo phạm vi doanh nghiệp hiện tại.

### BR-47 · A1-Q06.3
Nhiều chi nhánh thuộc nhiều thương hiệu trong cùng doanh nghiệp được dùng chung địa điểm.

> **Enhance**

Nghiệm thu đề xuất — Liên kết M01 và T01 với L01, từ chối liên kết từ doanh nghiệp khác.

### BR-48 · A1-Q06.4
Chi nhánh vật lý được liên kết nhiều địa điểm ngang cấp, không phân biệt chính phụ.

> **V1** · Một địa điểm cho chi nhánh thực · **Enhance** · nhiều địa điểm

Nghiệm thu đề xuất — Liên kết L01 và L02 với M01 mà không yêu cầu chọn địa điểm chính.

### BR-49 · A1-Q06.5
Chi nhánh trực tuyến không bắt buộc có địa điểm khi khởi tạo. Chỉ yêu cầu địa điểm thực tế khi nghiệp vụ cần.

> **Enhance**

Nghiệm thu đề xuất — Tạo chi nhánh trực tuyến chưa có địa điểm và yêu cầu nơi nhận hợp lệ trước khi xác nhận khách đến lấy.

### BR-50 · A1-Q06.6
Cho phép nhiều chức năng đồng thời, cấu hình theo từng liên kết giữa chi nhánh và địa điểm.

> **Enhance**

Nghiệm thu đề xuất — Bật nhận hàng tại L01 cho M01 mà không tự bật cho T01.

### BR-51 · A1-Q06.7
Chỉ dùng địa chỉ chung của địa điểm. Không quản lý riêng các điểm bàn giao bên trong.

> **V1**

Nghiệm thu đề xuất — Kiểm tra việc nhận hàng dùng địa chỉ chung mà không yêu cầu tạo hồ sơ quầy hoặc cửa.

### BR-52 · A1-Q06.8
Cho phép trùng địa chỉ. Cảnh báo và gợi ý dùng lại địa điểm hiện có trước khi tạo mới.

> **V1** · Cho phép trùng địa chỉ · **Enhance** · gợi ý dùng lại

Nghiệm thu đề xuất — Với hai gian cùng số nhà, hiển thị gợi ý và vẫn cho phép tạo hai hồ sơ riêng.

### BR-53 · A1-Q06.9
Cấu hình hiển thị theo đối tượng và kênh cho khách hàng, nhân viên, tài xế, nhà cung cấp và hệ thống nội bộ.

> **V1** · Giới hạn người xem địa chỉ · **Enhance** · cấu hình chi tiết theo kênh

Nghiệm thu đề xuất — Cho tài xế được phân công xem địa chỉ bếp đã ẩn khỏi bản đồ cửa hàng công khai.

### BR-54 · A1-Q06.10
Organization Admin và Brand Admin được cấp quyền có thể tạo và quản lý địa điểm.

> **V1**

Nghiệm thu đề xuất — Chặn Brand Admin chưa có quyền quản lý địa điểm sửa hồ sơ.

### BR-55 · A1-Q06.11
Cho phép chuyển địa điểm có phê duyệt, hẹn lịch hiệu lực, kiểm tra đơn liên quan và bảo toàn lịch sử.

> **Enhance**

Nghiệm thu đề xuất — Khi chuyển ngày 01/07, nhận diện đơn hẹn lấy ngày 02/07 đặt từ tháng 6 và giữ địa điểm cũ trên đơn đã hoàn thành tháng 6.

### BR-56 · A1-Q06.12
Chỉ chia sẻ thông tin địa điểm. Tài nguyên được quản lý và cấp quyền riêng.

> **V1**

Nghiệm thu đề xuất — Kiểm tra T01 không thể xem kho hoặc đơn M01 chỉ vì dùng chung L01.

### BR-57 · A1-Q06.13
Mỗi địa điểm có lịch và trạng thái riêng. Chỉ dừng nghiệp vụ phụ thuộc địa điểm đó. Các kênh có thể phục vụ từ nơi khác vẫn hoạt động.

> **V1** · Dừng nghiệp vụ bị ảnh hưởng · **Enhance** · phục vụ từ nơi khác

Nghiệm thu đề xuất — Đóng L01 để bảo trì. Dừng nhận hàng tại đó nhưng vẫn giao từ L02 nếu đủ điều kiện.

### BR-58 · A1-Q06.14
Chỉ xóa vĩnh viễn địa điểm chưa từng sử dụng và chưa có dữ liệu nghiệp vụ. Các trường hợp khác chỉ được lưu trữ sau khi xử lý liên kết đang hoạt động.

> **V1**

Nghiệm thu đề xuất — Cho xóa địa điểm trống chưa dùng. Chặn xóa địa điểm từng sử dụng dù đã gỡ liên kết.

### BR-59 · A1-Q07.1
Organization quản lý kho và cấp quyền sử dụng cho từng đơn vị.

> **V1**

Nghiệm thu đề xuất — Tạo kho tổng mà không cần tạo chi nhánh bán hàng.

### BR-60 · A1-Q07.2
Cho phép nhiều kho tổng theo khu vực hoặc nhu cầu vận hành.

> **Enhance**

Nghiệm thu đề xuất — Thiết lập hai kho tổng miền Bắc và miền Nam.

### BR-61 · A1-Q07.3
Chi nhánh có thể dùng nhiều kho ngang cấp. Nguồn trừ tồn do cấu hình nghiệp vụ xác định.

> **V1** · Một kho xuất cho mỗi chi nhánh · **Enhance** · nhiều kho xuất

Nghiệm thu đề xuất — Thiết lập kho bếp và kho quầy riêng mà không bắt buộc chọn kho mặc định.

### BR-62 · A1-Q07.4
Các chi nhánh thuộc nhiều thương hiệu trong cùng doanh nghiệp có thể dùng chung kho theo quyền.

> **Enhance**

Nghiệm thu đề xuất — Báo cáo hợp nhất chỉ tính một lần số dư 20 lít dùng chung.

### BR-63 · A1-Q07.5
Mỗi kho vật lý thuộc một Location. Một Location có thể có nhiều kho.

> **V1**

Nghiệm thu đề xuất — Tách riêng số tồn của hai kho tại cùng địa điểm.

### BR-64 · A1-Q07.6
Cho phép thiết lập khu vực lưu trữ tùy chọn trong kho.

> **Enhance**

Nghiệm thu đề xuất — Vận hành kho nhỏ mà không cần khai báo kệ.

### BR-65 · A1-Q07.7
Không. Chi nhánh có thể hoạt động mà không bật quản lý tồn kho. Khi bật, có thể dùng kho riêng hoặc kho chung theo quyền.

> **V1** · Tùy chọn quản lý tồn kho tại chi nhánh · **Enhance** · kho dùng chung

Nghiệm thu đề xuất — Tạo chi nhánh chưa có kho và vận hành khi tắt quản lý tồn.

### BR-66 · A1-Q07.8
Chi nhánh trực tuyến có thể dùng kho riêng, kho chung hoặc kho của đơn vị thực hiện.

> **Enhance**

Nghiệm thu đề xuất — Kiểm tra đơn online có thể dùng kho của quán thực hiện.

### BR-67 · A1-Q07.9
Mỗi kho chỉ quản lý hàng thuộc một chủ thể kinh doanh tại một thời điểm.

> **V1**

Nghiệm thu đề xuất — Dùng hai kho riêng cho hai chủ thể tại cùng địa điểm.

### BR-68 · A1-Q07.10
Organization Admin và người được cấp quyền quản lý kho tương ứng.

> **V1**

Nghiệm thu đề xuất — Chặn người chỉ có quyền xem tạo kho.

### BR-69 · A1-Q07.11
Warehouse Manager có thể quản lý nhiều kho được phân công.

> **V1**

Nghiệm thu đề xuất — Giao hai kho và chặn quản lý kho thứ ba chưa được giao.

### BR-70 · A1-Q07.12
Phân quyền riêng cho từng thao tác kho.

> **V1**

Nghiệm thu đề xuất — Cho chi nhánh yêu cầu cấp hàng mà không cấp quyền xuất kho tổng.

### BR-71 · A1-Q07.13
Không. Toàn bộ nguyên liệu của một món phải được trừ từ cùng một kho.

> **V1**

Nghiệm thu đề xuất — Không trừ cà phê ở W01 và sữa ở W03 cho cùng một ly. Nếu cần, điều chuyển sữa về W01 trước.

### BR-72 · A1-Q07.14
Mặc định theo chi nhánh thực hiện. Cho phép cấu hình nguồn khác theo nguyên liệu và nghiệp vụ thực tế, tuân thủ nguyên tắc một món trừ từ một kho.

> **V1** · Trừ kho chi nhánh · **Enhance** · quy tắc chọn kho

Nghiệm thu đề xuất — Với đơn M02 bán và M01 thực hiện, chỉ ghi nhận tiêu hao một lần ở nguồn đã chọn.

### BR-73 · A1-Q07.15
Cấu hình chặn, cảnh báo hoặc cho phép tồn âm theo quyền, theo từng kho và nguyên liệu.

> **V1** · Chặn xuất kho và điều chuyển, cảnh báo khi bán (BR-740) · **Enhance** · cấu hình tồn âm

Nghiệm thu đề xuất — Chặn xuất âm khi không có quyền và không tự trừ kho khác.

### BR-74 · A1-Q07.16
Cho giữ trước nguyên vật liệu và thành phẩm theo nghiệp vụ.

> **Enhance**

Nghiệm thu đề xuất — Giữ hàng cho đơn bánh hẹn trước và kiểm tra số khả dụng đã tính lượng giữ.

### BR-75 · A1-Q07.17
Cho phép điều chuyển giữa các kho được cấp quyền cùng doanh nghiệp, kể cả kho ngang cấp. Áp dụng kiểm soát riêng khi khác chủ thể.

> **V1** · Chuyển từ kho tổng về chi nhánh và chuyển tồn khỏi chi nhánh khi đóng quán (BR-590), trong cùng chủ thể pháp lý (BR-761) · **Enhance** · tuyến khác

Nghiệm thu đề xuất — Kiểm tra trả hàng về kho tổng và chuyển ngang giữa hai kho chi nhánh.

### BR-76 · A1-Q07.18
Hỗ trợ yêu cầu cấp hàng, phê duyệt theo cấu hình, xuất, vận chuyển, nhận từng phần, xử lý chênh lệch và hoàn tất.

> **V1** · Yêu cầu, xuất, nhận và đối chiếu chênh lệch · **Enhance** · duyệt tùy chỉnh và nhận từng phần

Nghiệm thu đề xuất — Yêu cầu 10 kg chưa làm tăng tồn kho đích. Sau khi xuất và nhận 8 kg, chỉ cộng 8 kg, theo dõi 2 kg còn lại.

### BR-77 · A1-Q07.19
Theo dõi tồn thực tế, khả dụng, giữ trước, đang chuyển, chờ kiểm tra, hư hỏng và hết hạn.

> **V1** · Tồn thực tế, khả dụng và đang chuyển · **Enhance** · trạng thái khác

Nghiệm thu đề xuất — Không tính hàng đang chuyển vào số khả dụng ở kho đích trước khi nhận.

### BR-78 · A1-Q07.20
Chỉ xóa vĩnh viễn kho chưa phát sinh dữ liệu nghiệp vụ. Các trường hợp khác phải xử lý tồn, chứng từ và liên kết trước khi lưu trữ.

> **V1**

Nghiệm thu đề xuất — Chặn xóa vĩnh viễn kho từng có giao dịch dù tồn đã về 0.

### BR-79 · A1-Q07.21
Cho phép chọn tự động tạo kho mới hoặc liên kết kho hiện có theo quyền.

> **V1** · Gắn kho có sẵn · **Enhance** · tự tạo kho

Nghiệm thu đề xuất — Kiểm tra liên kết kho hiện có không nhân đôi số tồn.

### BR-80 · A1-Q07.22
Cấu hình nhiều kho tổng cung ứng cho từng chi nhánh, có thứ tự ưu tiên và phạm vi nguyên liệu.

> **Enhance**

Nghiệm thu đề xuất — Bỏ qua kho ưu tiên cao hơn nếu kho đó không cung ứng nguyên liệu được yêu cầu.

### BR-81 · A1-Q07.23
Cấu hình quyền mua trực tiếp từ nhà cung cấp theo từng chi nhánh và nguyên liệu.

> **V1** · Ghi nhận nhập mua · **Enhance** · quy tắc nguồn mua theo nguyên liệu

Nghiệm thu đề xuất — Cho một chi nhánh mua trái cây tại địa phương nhưng bắt buộc lấy cà phê từ kho tổng.

### BR-82 · A1-Q07.24
Hỗ trợ tạo thủ công, gợi ý số lượng, tự tạo phiếu nháp và tự gửi yêu cầu.

> **V1** · Yêu cầu cấp hàng thủ công · **Enhance** · gợi ý và tự động hóa

Nghiệm thu đề xuất — Phiếu nháp tự động chưa được gửi. Yêu cầu tự gửi vẫn theo quy tắc duyệt và chưa làm thay đổi tồn.

### BR-83 · A1-Q07.25
Hỗ trợ đặt hàng theo ngày, tuần, tháng hoặc các ngày cụ thể trong tuần.

> **Enhance**

Nghiệm thu đề xuất — Với lịch thứ Hai và thứ Năm, kiểm tra thứ Ba không phát sinh yêu cầu theo lịch.

### BR-84 · A1-Q07.26
Cho cấp một phần, giữ phần thiếu để cấp bổ sung hoặc điều phối từ kho tổng khác đủ điều kiện.

> **V1** · Ghi nhận phần thiếu · **Enhance** · cấp nhiều đợt hoặc chuyển nguồn

Nghiệm thu đề xuất — Yêu cầu 25 lít, cấp 15 lít thì chỉ còn 10 lít cần cấp. Phân biệt với thiếu hàng trong lúc giao nhận.

### BR-85 · A1-Q07.27
Cấu hình hạn mức theo chi nhánh, nguyên liệu và thời gian. Vượt hạn mức phải được phê duyệt.

> **Enhance**

Nghiệm thu đề xuất — Yêu cầu tự gửi vượt hạn mức phải chờ duyệt.

### BR-86 · A1-Q07.28
Cho phép trả hàng về kho tổng, ghi nhận lý do, tình trạng nguyên liệu, kiểm tra chất lượng và xác nhận nhận lại.

> **Enhance**

Nghiệm thu đề xuất — Kiểm tra phiếu trả có tình trạng lúc gửi và kết quả kiểm tra khi nhận.

### BR-87 · A1-Q07.29
Tất cả Warehouse ngang cấp, kho tổng được xác định thông qua chức năng và quan hệ cung ứng.

> **V1**

Nghiệm thu đề xuất — Một quán chỉ có kho chi nhánh có thể nhập hàng trực tiếp khi được phép mà không cần tạo kho cấp trên.

### BR-88 · A1-Q07.30
Cho phép một kho có nhiều chức năng, cấu hình độc lập theo nhu cầu vận hành.

> **Enhance**

Nghiệm thu đề xuất — Tắt chức năng cấp hàng cho kho khác ở W01. W01 vẫn có thể xuất nguyên liệu phục vụ bán hàng tại chỗ nếu chức năng này đang bật.

### BR-89 · A1-Q08.1
Hoàn toàn tùy chọn theo nhu cầu quản lý sản xuất.

> **Enhance**

Nghiệm thu đề xuất — Quán cà phê quản lý tồn kho mà không cần tạo đơn vị sản xuất.

### BR-90 · A1-Q08.2
Thuộc Organization và liên kết với các Brand, Branch được phép phục vụ.

> **Enhance**

Nghiệm thu đề xuất — Liên kết hai chi nhánh với một đơn vị do doanh nghiệp quản lý.

### BR-91 · A1-Q08.3
Sử dụng chung Production Unit, phân biệt bằng chức năng và phạm vi phục vụ.

> **Enhance**

Nghiệm thu đề xuất — Dùng một hồ sơ đơn vị sản xuất để quản lý bếp trung tâm.

### BR-92 · A1-Q08.4
Nhiều đơn vị, tùy nhu cầu vận hành.

> **Enhance**

Nghiệm thu đề xuất — Tạo xưởng bánh và bếp nấu sốt trong cùng doanh nghiệp.

### BR-93 · A1-Q08.5
Hỗ trợ cả bếp trung tâm độc lập và đơn vị sản xuất tại chi nhánh.

> **Enhance**

Nghiệm thu đề xuất — Cửa hàng làm bánh tại chỗ để bán.

### BR-94 · A1-Q08.6
Nhiều thương hiệu thuộc cùng doanh nghiệp, theo phạm vi được cấp quyền.

> **Enhance**

Nghiệm thu đề xuất — Đơn vị phục vụ thương hiệu A và B không tự động có quyền với thương hiệu C.

### BR-95 · A1-Q08.7
Một địa điểm tại một thời điểm.

> **Enhance**

Nghiệm thu đề xuất — Dùng hai đơn vị riêng cho hai địa điểm hoạt động đồng thời.

### BR-96 · A1-Q08.8
Có, mỗi đơn vị được quản lý độc lập.

> **Enhance**

Nghiệm thu đề xuất — Quản lý riêng xưởng bánh và bếp sơ chế tại L01.

### BR-97 · A1-Q08.9
Có một chủ thể pháp lý chịu trách nhiệm tại một thời điểm, hỗ trợ thay đổi và lưu lịch sử.

> **Enhance**

Nghiệm thu đề xuất — Sau khi đổi từ LE01 sang LE02, vẫn tra cứu được giai đoạn LE01 phụ trách.

### BR-98 · A1-Q08.10
Hoạt động bán hàng được thực hiện thông qua Branch liên kết, kể cả khi cùng địa điểm.

> **Enhance**

Nghiệm thu đề xuất — Ghi nhận giao dịch tại quầy bánh cho chi nhánh liên kết.

### BR-99 · A1-Q08.11
Có thể tạo kho riêng hoặc sử dụng kho hiện có được cấp quyền.

> **Enhance**

Nghiệm thu đề xuất — Bếp dùng kho hiện có mà không phải tạo kho trùng.

### BR-100 · A1-Q08.12
Nhiều kho, cấu hình theo mục đích sử dụng.

> **Enhance**

Nghiệm thu đề xuất — Liên kết kho lạnh, kho khô và kho bao bì với cùng xưởng bánh.

### BR-101 · A1-Q08.13
Được lấy từ nhiều kho đã cấp quyền, ghi nhận nguồn xuất theo từng nguyên liệu.

> **Enhance**

Nghiệm thu đề xuất — Trên cùng lệnh, truy được bột từ kho khô và bơ từ kho lạnh.

### BR-102 · A1-Q08.14
Cho phép cấu hình kho nhận theo sản phẩm và lệnh sản xuất, có thể trùng kho nguyên liệu.

> **Enhance**

Nghiệm thu đề xuất — Ghi nhận cả xuất nguyên liệu và nhập sản phẩm tại W01.

### BR-103 · A1-Q08.15
Phải điều chuyển và xác nhận nhận hàng trước khi đưa vào sản xuất.

> **Enhance**

Nghiệm thu đề xuất — Nơi nhận chưa thể dùng hàng đang vận chuyển để sản xuất.

### BR-104 · A1-Q08.16
Nguyên liệu đã sơ chế, bán thành phẩm, thành phẩm và sản phẩm đóng gói.

> **Enhance**

Nghiệm thu đề xuất — Ghi nhận thịt đã sơ chế, sốt, bánh thành phẩm và bánh quy đóng gói.

### BR-105 · A1-Q08.17
Được phép cung ứng cho cả chi nhánh và đơn vị sản xuất khác thông qua kho.

> **Enhance**

Nghiệm thu đề xuất — Xưởng sơ chế cấp hàng qua kho cho xưởng làm nhân bánh.

### BR-106 · A1-Q08.18
Nhiều đơn vị, cấu hình theo sản phẩm, phạm vi cung ứng và độ ưu tiên.

> **Enhance**

Nghiệm thu đề xuất — Chi nhánh có hai bếp cấp sốt đủ điều kiện theo thứ tự ưu tiên.

### BR-107 · A1-Q08.19
Thủ công, yêu cầu cấp hàng, kế hoạch định kỳ, mức tồn và dự báo nhu cầu.

> **Enhance**

Nghiệm thu đề xuất — Ghi nhận dự báo là nguồn nhu cầu mà chưa giả định quy tắc phê duyệt.

### BR-108 · A1-Q08.20
Cho phép nhiều đơn vị, phân quyền riêng theo từng đơn vị và nghiệp vụ.

> **Enhance**

Nghiệm thu đề xuất — Nhân viên được xuất nguyên liệu tại PU01 nhưng chỉ được xem PU02.

### BR-109 · A1-Q08.21
Dừng phát hành lệnh sản xuất mới tại đơn vị đó, xử lý riêng các lệnh đang thực hiện và cho phép điều phối sang đơn vị khác đủ điều kiện.

> **Enhance**

Nghiệm thu đề xuất — Tạm dừng PU01 mà không chặn chi nhánh liên kết bán hàng còn khả dụng.

### BR-110 · A1-Q08.22
Chỉ xóa bản nháp chưa phát sinh dữ liệu nghiệp vụ. Các trường hợp còn lại sử dụng ngừng hoạt động hoặc lưu trữ và giữ lịch sử.

> **Enhance**

Nghiệm thu đề xuất — Đơn vị đã có mẻ sản xuất vẫn giữ lịch sử sau khi lưu trữ.

### BR-111 · A1-Q09.1
Một thương hiệu gốc, cho phép cấp quyền sử dụng cho Organization khác.

> **Enhance**

Nghiệm thu đề xuất — B sử dụng M01 của A qua F01 mà không sao chép M01.

### BR-112 · A1-Q09.2
Nhượng quyền hoàn toàn tùy chọn.

> **Enhance**

Nghiệm thu đề xuất — Chuỗi có thể chỉ vận hành các chi nhánh của mình.

### BR-113 · A1-Q09.3
Một doanh nghiệp có thể vừa nhượng quyền vừa nhận quyền tùy theo thương hiệu và thỏa thuận.

> **Enhance**

Nghiệm thu đề xuất — B nhận quyền M01 từ A và cấp quyền B01.

### BR-114 · A1-Q09.4
Nhiều thương hiệu từ nhiều doanh nghiệp khác nhau.

> **Enhance**

Nghiệm thu đề xuất — B có thể nhận quyền riêng từ A và C.

### BR-115 · A1-Q09.5
Một thương hiệu có thể có cả chi nhánh tự vận hành và nhượng quyền. Ghi nhận hình thức vận hành từng chi nhánh.

> **Enhance**

Nghiệm thu đề xuất — M01 có CN01 tự vận hành và CN03 nhượng quyền.

### BR-116 · A1-Q09.6
Chỉ cho nhượng quyền thứ cấp khi được cấp quyền rõ ràng, giới hạn phạm vi, thời gian và số cấp trong quyền gốc.

> **Enhance**

Nghiệm thu đề xuất — Từ chối thời hạn cấp lại vượt quá quyền gốc.

### BR-117 · A1-Q09.7
Có, phải tồn tại thỏa thuận hợp lệ trước khi kích hoạt quyền nhượng quyền.

> **Enhance**

Nghiệm thu đề xuất — Bản nháp chưa cấp quyền.

### BR-118 · A1-Q09.8
Một thỏa thuận khung có thể chứa nhiều nhóm điều khoản, mỗi nhóm quản lý một thương hiệu độc lập.

> **Enhance**

Nghiệm thu đề xuất — Đổi điều khoản M01 không ảnh hưởng M02.

### BR-119 · A1-Q09.9
Một hoặc nhiều chi nhánh, cho phép bổ sung trong thời gian hiệu lực theo điều kiện đã cấu hình.

> **Enhance**

Nghiệm thu đề xuất — Cho thêm chi nhánh thứ hai khi hạn mức là hai.

### BR-120 · A1-Q09.10
Lưu doanh nghiệp, chủ thể pháp lý ký kết của từng bên, người đại diện, hồ sơ đính kèm, phiên bản và lịch sử thay đổi.

> **Enhance**

Nghiệm thu đề xuất — Phân biệt chủ thể ký với chủ thể phụ trách chi nhánh.

### BR-121 · A1-Q09.11
Cấu hình theo thương hiệu, địa lý, số lượng chi nhánh, loại hình kinh doanh, kênh bán và thời gian.

> **Enhance**

Nghiệm thu đề xuất — Quyền chỉ mở cửa hàng vật lý không bao gồm chi nhánh ảo.

### BR-122 · A1-Q09.12
Cấu hình cảnh báo, chặn hoặc duyệt ngoại lệ khi phạm vi độc quyền chồng lấn theo điều khoản.

> **Enhance**

Nghiệm thu đề xuất — Phạm vi chồng lấn cần duyệt không được bỏ qua bước xét duyệt.

### BR-123 · A1-Q09.13
Cấu hình theo thỏa thuận, cho phép tự kích hoạt trong phạm vi hoặc yêu cầu phê duyệt. Luôn kiểm tra giới hạn.

> **Enhance**

Nghiệm thu đề xuất — Chặn chi nhánh thứ ba khi hạn mức là hai dù được tự kích hoạt.

### BR-124 · A1-Q09.14
Bên nhận quyền quản lý chính, bên nhượng quyền có các quyền giám sát hoặc can thiệp được cấp cụ thể.

> **Enhance**

Nghiệm thu đề xuất — Quyền xem báo cáo không cho phép sửa đơn.

### BR-125 · A1-Q09.15
Bên nhận quyền tạo và quản lý, bên nhượng quyền có thể được cấp quyền kiểm tra đào tạo, chứng nhận và tuân thủ.

> **Enhance**

Nghiệm thu đề xuất — Quyền kiểm tra chứng nhận không cho phép tạo tài khoản nhân viên.

### BR-126 · A1-Q09.16
Cấu hình quyền kiểm soát độc lập cho từng nhóm nghiệp vụ.

> **Enhance**

Nghiệm thu đề xuất — Bắt buộc tuân thủ công thức nhưng để đơn vị vận hành xếp ca.

### BR-127 · A1-Q09.17
Mỗi tiêu chuẩn có chính sách riêng gồm bắt buộc, điều chỉnh trong giới hạn, yêu cầu phê duyệt, khuyến nghị hoặc tự quản lý.

> **Enhance**

Nghiệm thu đề xuất — Giá ngoài khoảng cho phép đi qua quy trình ngoại lệ đã cấu hình.

### BR-128 · A1-Q09.18
Hỗ trợ phiên bản, ngày hiệu lực, phạm vi áp dụng, xác nhận triển khai và ngoại lệ được duyệt.

> **Enhance**

Nghiệm thu đề xuất — Ngoại lệ của CN03 không áp dụng cho CN04.

### BR-129 · A1-Q09.19
Thỏa thuận có thể cấm, cho phép hoặc yêu cầu duyệt sản phẩm riêng.

> **Enhance**

Nghiệm thu đề xuất — Món cần duyệt chưa được bán trước khi phê duyệt.

### BR-130 · A1-Q09.20
Mặc định không chia sẻ. Cấp quyền chi tiết theo thương hiệu, chi nhánh, loại dữ liệu, hành động và thời gian.

> **Enhance**

Nghiệm thu đề xuất — Quyền trên CN03 và CN04 không bao gồm CN05.

### BR-131 · A1-Q09.21
Mặc định chỉ xem dữ liệu tổng hợp khi được cấp quyền báo cáo. Truy cập thông tin định danh cần phạm vi cho phép riêng và đáp ứng điều kiện xử lý dữ liệu áp dụng.

> **Enhance**

Nghiệm thu đề xuất — Báo cáo tổng hợp không hiển thị số điện thoại khách.

### BR-132 · A1-Q09.22
Hỗ trợ chương trình riêng, chương trình toàn thương hiệu và kết hợp cả hai.

> **Enhance**

Nghiệm thu đề xuất — Vận hành chương trình riêng song song với chương trình toàn thương hiệu.

### BR-133 · A1-Q09.23
Cho phép xem riêng và tổng hợp các chi nhánh tự vận hành, nhượng quyền và toàn mạng lưới theo quyền truy cập, tránh tính trùng.

> **Enhance**

Nghiệm thu đề xuất — CN03 và CN04 đóng góp 12 và 8 triệu đồng, tổng 20 triệu đồng, mỗi khoản chỉ tính một lần.

### BR-134 · A1-Q09.24
Cấu hình nghĩa vụ nhập hàng theo nguyên liệu, nhóm nguyên liệu, sản phẩm và thỏa thuận.

> **Enhance**

Nghiệm thu đề xuất — Bắt buộc dùng hạt cà phê chỉ định và cho mua đá tại địa phương.

### BR-135 · A1-Q09.25
Hỗ trợ nhiều hình thức cung ứng theo quan hệ được thiết lập, gồm mua bán, ký gửi hoặc hình thức được cấu hình phù hợp. Theo dõi riêng chứng từ và tồn kho của từng bên.

> **Enhance**

Nghiệm thu đề xuất — Đặt 20 kg cà phê không cấp quyền tự xuất kho của bên cung ứng.

### BR-136 · A1-Q09.26
Bên nhận quyền có thể tổ chức kho tổng và bếp trung tâm riêng trong phạm vi tiêu chuẩn thương hiệu và thỏa thuận.

> **Enhance**

Nghiệm thu đề xuất — Bên nhận quyền chỉ được chế biến các sản phẩm được phép cho thương hiệu.

### BR-137 · A1-Q09.27
Hỗ trợ nhiều loại phí, công thức và chu kỳ tính phí.

> **Enhance**

Nghiệm thu đề xuất — Cấu hình phí ban đầu cùng phí định kỳ theo doanh thu.

### BR-138 · A1-Q09.28
Hỗ trợ kỳ đối soát, xác nhận hai bên, điều chỉnh, khiếu nại, công nợ và lịch sử thanh toán.

> **Enhance**

Nghiệm thu đề xuất — Truy vết khoản khiếu nại qua điều chỉnh và thanh toán.

### BR-139 · A1-Q09.29
Hỗ trợ bản nháp, chờ phê duyệt, đã phê duyệt, chờ hiệu lực, đang hiệu lực, tạm đình chỉ có thể kích hoạt lại, hết hạn, chấm dứt trước hạn, bị từ chối và đã hủy trước hiệu lực.

> **Enhance**

Nghiệm thu đề xuất — Hủy thỏa thuận đã lên lịch trước ngày hiệu lực.

### BR-140 · A1-Q09.30
Hỗ trợ phụ lục, phiên bản, gia hạn, ngày hiệu lực và lưu lịch sử đầy đủ.

> **Enhance**

Nghiệm thu đề xuất — Tra cứu điều khoản có hiệu lực trước khi gia hạn.

### BR-141 · A1-Q09.31
Cho phép đình chỉ theo chi nhánh, chức năng, thương hiệu hoặc thỏa thuận tùy phạm vi được phép.

> **Enhance**

Nghiệm thu đề xuất — Chỉ đình chỉ CN03 thì CN04 vẫn hoạt động.

### BR-142 · A1-Q09.32
Thu hồi quyền sử dụng thương hiệu, xử lý các nghiệp vụ còn tồn đọng, bảo toàn lịch sử và cho phép chuyển sang thương hiệu hợp lệ khác.

> **Enhance**

Nghiệm thu đề xuất — Dừng đơn mới dưới M01 và xử lý đơn trả trước theo điều khoản chuyển tiếp.

### BR-143 · A1-Q09.33
Giữ lịch sử theo chính sách lưu trữ, thu hồi quyền truy cập vận hành và giới hạn quyền tra cứu phục vụ đối soát, kiểm tra hoặc nghĩa vụ còn tồn tại.

> **Enhance**

Nghiệm thu đề xuất — Giữ lịch sử bán hàng không khôi phục quyền vận hành của đối tác.

### BR-144 · A1-Q10.1
Quản lý góp vốn là tùy chọn, có thể kích hoạt khi cần.

> **Enhance**

Nghiệm thu đề xuất — Quán có thể hoạt động khi chưa khai báo vốn góp.

### BR-145 · A1-Q10.2
Mỗi doanh nghiệp có thể có nhiều chủ sở hữu.

> **Enhance**

Nghiệm thu đề xuất — Ghi nhận hai chủ sở hữu An Phú.

### BR-146 · A1-Q10.3
Tách hồ sơ sở hữu và thỏa thuận góp vốn, cho phép xác định phạm vi riêng.

> **Enhance**

Nghiệm thu đề xuất — Góp vốn vào CN03 không mặc nhiên tạo quyền sở hữu An Phú.

### BR-147 · A1-Q10.4
Cá nhân, hộ kinh doanh, doanh nghiệp và các bên tham gia khác, kể cả khi chưa có tài khoản trên hệ thống.

> **Enhance**

Nghiệm thu đề xuất — Ghi nhận hộ kinh doanh bên ngoài tham gia góp vốn.

### BR-148 · A1-Q10.5
Người góp vốn không bắt buộc có tài khoản. Cho phép liên kết tài khoản sau khi có nhu cầu truy cập.

> **Enhance**

Nghiệm thu đề xuất — Liên kết tài khoản mà không tạo trùng hồ sơ bên góp vốn.

### BR-149 · A1-Q10.6
Hỗ trợ phạm vi độc lập theo doanh nghiệp, chủ thể pháp lý, thương hiệu, chi nhánh, nhóm chi nhánh, kho, đơn vị sản xuất và dự án.

> **Enhance**

Nghiệm thu đề xuất — Góp vốn kinh doanh thương hiệu không thay đổi chủ sở hữu theo BR-16.

### BR-150 · A1-Q10.7
Một thỏa thuận có thể bao gồm nhiều đối tượng với phạm vi và nguyên tắc phân bổ riêng.

> **Enhance**

Nghiệm thu đề xuất — Một thỏa thuận bao gồm hai cửa hàng và kho dùng chung.

### BR-151 · A1-Q10.8
Một chi nhánh có thể có nhiều thỏa thuận đồng thời nhưng phải kiểm soát phạm vi, thứ tự phân bổ và quyền lợi chồng lấn.

> **Enhance**

Nghiệm thu đề xuất — Sau khi chia 35 trong 100 triệu đồng cho Lan, chỉ chuyển 65 triệu còn lại sang phần phân bổ của đơn vị vận hành.

### BR-152 · A1-Q10.9
Có thể tạo Organization mới hoặc quản lý bằng thỏa thuận hợp tác với một đơn vị vận hành được xác định.

> **Enhance**

Nghiệm thu đề xuất — Dự án chung không đòi hỏi hợp nhất dữ liệu của các bên.

### BR-153 · A1-Q10.10
Phân loại tiền, thiết bị, hàng hóa, quyền sử dụng tài sản, tài sản trí tuệ, công sức và đóng góp khác theo bản chất và thỏa thuận.

> **Enhance**

Nghiệm thu đề xuất — Ghi nhận công quản lý không tự động tạo phần sở hữu.

### BR-154 · A1-Q10.11
Ghi nhận giá trị đề xuất, giá trị được phê duyệt, phương pháp định giá, hồ sơ chứng minh và lịch sử điều chỉnh.

> **Enhance**

Nghiệm thu đề xuất — Giữ đề xuất gốc sau khi duyệt giá trị điều chỉnh.

### BR-155 · A1-Q10.12
Hỗ trợ nhiều đợt, lịch góp vốn, thời hạn, số tiền còn thiếu, nhắc hạn và trạng thái quá hạn.

> **Enhance**

Nghiệm thu đề xuất — Cam kết 400 triệu đồng, đã góp 200 triệu thì còn thiếu 200 triệu.

### BR-156 · A1-Q10.13
Cấu hình quyền lợi khi chưa góp đủ theo thỏa thuận, bao gồm điều kiện kích hoạt.

> **Enhance**

Nghiệm thu đề xuất — Quyền lợi yêu cầu góp đủ chưa có hiệu lực khi mới góp một phần.

### BR-157 · A1-Q10.14
Hỗ trợ quy trình xác nhận một hoặc nhiều bên, chứng từ đính kèm, đối chiếu và lịch sử phê duyệt.

> **Enhance**

Nghiệm thu đề xuất — Giao dịch cần hai bên xác nhận vẫn chờ sau xác nhận đầu tiên.

### BR-158 · A1-Q10.15
Tính tỷ lệ sở hữu theo vốn thực góp, vốn cam kết hoặc tỷ lệ độc lập theo hồ sơ sở hữu.

> **Enhance**

Nghiệm thu đề xuất — Phân biệt 40% vốn cam kết và 25% vốn thực góp.

### BR-159 · A1-Q10.16
Cấu hình tỷ lệ chia lợi nhuận độc lập với tỷ lệ sở hữu.

> **Enhance**

Nghiệm thu đề xuất — Người vận hành không sở hữu vốn có thể hưởng 15% lợi nhuận theo thỏa thuận.

### BR-160 · A1-Q10.17
Kiểm soát riêng theo từng loại quyền, phạm vi và thời gian hiệu lực. Cho phép phần chưa phân bổ hoặc giữ lại khi phù hợp.

> **Enhance**

Nghiệm thu đề xuất — Ghi nhận chia 80% và giữ lại 20% tái đầu tư.

### BR-161 · A1-Q10.18
Hỗ trợ nhiều phương pháp và thứ tự phân bổ lợi nhuận.

> **Enhance**

Nghiệm thu đề xuất — Ưu tiên hoàn vốn theo thỏa thuận trước khi chia phần còn lại.

### BR-162 · A1-Q10.19
Cấu hình riêng nguyên tắc phân bổ lỗ, hạn mức, điều kiện và xử lý lỗ lũy kế theo thỏa thuận.

> **Enhance**

Nghiệm thu đề xuất — Phân bổ lỗ không tự động tạo nghĩa vụ góp thêm.

### BR-163 · A1-Q10.20
Khi thay đổi giữa kỳ, cho phép cấu hình theo ngày, kết quả thực tế từng giai đoạn, tỷ lệ cuối kỳ hoặc quy tắc đã phê duyệt.

> **Enhance**

Nghiệm thu đề xuất — Hai giai đoạn có 20 và 80 triệu đồng với tỷ lệ 35% và 40% cho kết quả 39 triệu theo thực tế.

### BR-164 · A1-Q10.21
Góp vốn không tự động cấp quyền quản trị. Quyền truy cập và quyền quản trị được cấp riêng.

> **Enhance**

Nghiệm thu đề xuất — Ghi nhận nhà đầu tư không tự cấp quyền Organization Admin.

### BR-165 · A1-Q10.22
Có không gian dành riêng cho nhà đầu tư trong hệ thống, có thể tích hợp vào Owner App hoặc Management Portal.

> **Enhance**

Nghiệm thu đề xuất — Nhà đầu tư có quyền xem vốn cam kết và khoản được phân bổ của mình.

### BR-166 · A1-Q10.23
Cấu hình quyền xem theo phạm vi đầu tư, loại dữ liệu, mức độ chi tiết, hành động và thời gian.

> **Enhance**

Nghiệm thu đề xuất — Quyền chỉ xem báo cáo đã duyệt của CN03 không gồm CN04 và bảng lương cá nhân.

### BR-167 · A1-Q10.24
Hỗ trợ nhiều cơ chế biểu quyết tùy thỏa thuận.

> **Enhance**

Nghiệm thu đề xuất — Trọng số biểu quyết có thể khác tỷ lệ sở hữu.

### BR-168 · A1-Q10.25
Cấu hình phê duyệt của các bên góp vốn theo nghiệp vụ, phạm vi, giá trị giao dịch và điều kiện.

> **Enhance**

Nghiệm thu đề xuất — Mua thiết bị vượt ngưỡng đã thỏa thuận cần phê duyệt.

### BR-169 · A1-Q10.26
Có, cần hồ sơ thỏa thuận hoặc hồ sơ sở hữu làm căn cứ ghi nhận quyền lợi.

> **Enhance**

Nghiệm thu đề xuất — Truy quyền lợi về thỏa thuận hoặc hồ sơ sở hữu liên quan.

### BR-170 · A1-Q10.27
Hỗ trợ bản nháp, chờ phê duyệt, đã phê duyệt, chờ hiệu lực, đang hiệu lực, tạm đình chỉ có thể kích hoạt lại, hết hạn, chấm dứt trước hạn, hoàn thành, từ chối và hủy trước hiệu lực.

> **Enhance**

Nghiệm thu đề xuất — Phân biệt chấm dứt trước hạn với hoàn thành.

### BR-171 · A1-Q10.28
Hỗ trợ tăng vốn, giảm vốn, điều chỉnh tỷ lệ, bổ sung thành viên, phiên bản, phê duyệt và ngày hiệu lực. Bảo toàn dữ liệu kỳ đã chốt.

> **Enhance**

Nghiệm thu đề xuất — Tỷ lệ mới không ghi đè kỳ đã chốt.

### BR-172 · A1-Q10.29
Hỗ trợ yêu cầu rút vốn, phê duyệt, xác định giá trị, nghĩa vụ còn lại, lịch thanh toán và hoàn tất.

> **Enhance**

Nghiệm thu đề xuất — Phân biệt duyệt yêu cầu với hoàn tất thanh toán.

### BR-173 · A1-Q10.30
Kết thúc quyền lợi theo ngày hiệu lực, thu hồi quyền truy cập liên quan, giữ lịch sử và cho phép tra cứu giới hạn phục vụ đối soát.

> **Enhance**

Nghiệm thu đề xuất — Thu hồi quyền nhà đầu tư vẫn giữ phân công nhân viên độc lập.

### BR-174 · A1-Q11.1
Tùy chọn quản lý toàn bộ quy trình từ đề nghị, phê duyệt, xác nhận, bàn giao đến hoàn tất.

> **Enhance**

### BR-175 · A1-Q11.2
Hỗ trợ chuyển phần sở hữu doanh nghiệp và chủ thể pháp lý, thương hiệu, chi nhánh, quyền vận hành và tài sản kho, đơn vị sản xuất, vốn góp, quyền hưởng lợi, biểu quyết, nhượng quyền và phần tham gia dự án theo điều kiện từng loại.

> **Enhance**

### BR-176 · A1-Q11.3
Hỗ trợ toàn bộ hoặc một phần đối với các quyền có thể phân chia.

> **Enhance**

### BR-177 · A1-Q11.4
Hỗ trợ mua bán, tặng cho, thừa kế, tái cơ cấu, chuyển giao nội bộ và các hình thức được phép khác.

> **Enhance**

### BR-178 · A1-Q11.5
Hỗ trợ nhiều bên chuyển và nhiều bên nhận, xác định phần chuyển của từng bên.

> **Enhance**

Nghiệm thu đề xuất — Ba bên bán phân bổ phần sở hữu cho hai bên mua.

### BR-179 · A1-Q11.6
Xác định riêng từng quyền được chuyển, quyền được giữ lại và nghĩa vụ đi kèm.

> **Enhance**

### BR-180 · A1-Q11.7
Theo giá trị vốn, số đơn vị sở hữu, điểm phần trăm trên tổng quyền hoặc tỷ lệ trên phần đang nắm giữ. Hiển thị trước và sau chuyển để xác nhận.

> **Enhance**

### BR-181 · A1-Q11.8
Theo điều kiện thỏa thuận, yêu cầu xác định bên tiếp tục chịu nghĩa vụ và phê duyệt khi cần.

> **Enhance**

### BR-182 · A1-Q11.9
Quản lý độc lập giá trị vốn gốc, giá trị được định giá, giá chuyển nhượng và số tiền thực thanh toán.

> **Enhance**

### BR-183 · A1-Q11.10
Cấu hình theo thỏa thuận, danh sách người có quyền ưu tiên, thời hạn phản hồi và điều kiện thực hiện.

> **Enhance**

### BR-184 · A1-Q11.11
Giữ phần quyền khi gửi phê duyệt và kiểm tra lại trước khi thực hiện. Bản nháp chưa giữ quyền. Giải phóng khi hủy, từ chối hoặc hết hạn.

> **Enhance**

Nghiệm thu đề xuất — Giữ 25 trong 35 điểm phần trăm của Lan. Chặn yêu cầu thêm 15 điểm. Hủy yêu cầu đầu thì giải phóng 25 điểm.

### BR-185 · A1-Q11.12
Giữ Organization nếu đơn vị kinh doanh tiếp tục tồn tại và chỉ thay đổi chủ sở hữu. Tạo Organization mới hoặc sử dụng Organization nhận hiện có khi chuyển hoạt động sang doanh nghiệp khác.

> **Enhance**

### BR-186 · A1-Q11.13
Đóng hồ sơ hoạt động cũ, tạo hồ sơ Branch kế nhiệm tại Organization nhận và liên kết bằng hồ sơ bàn giao.

> **Enhance**

### BR-187 · A1-Q11.14
Chỉ cho phép khi người nhận sở hữu thương hiệu hoặc có quyền sử dụng hợp lệ.

> **Enhance**

### BR-188 · A1-Q11.15
Lập danh sách phụ thuộc và xác định phương án xử lý riêng cho từng chi nhánh, thỏa thuận, quyền sử dụng và dữ liệu liên quan trước khi chuyển. Mỗi thương hiệu chỉ có một chủ sở hữu tại một thời điểm.

> **Enhance**

### BR-189 · A1-Q11.16
Kiểm tra điều khoản chuyển giao, phê duyệt của bên có thẩm quyền và xác lập quyền sử dụng hợp lệ cho bên nhận trước khi tiếp tục hoạt động dưới thương hiệu đó.

> **Enhance**

Nghiệm thu đề xuất — Chặn bán dưới M01 đến khi bên nhận có quyền hợp lệ.

### BR-190 · A1-Q11.17
Hỗ trợ mẫu bàn giao theo loại giao dịch, bổ sung hạng mục, người phụ trách, chứng từ, trạng thái và xác nhận hai bên.

> **Enhance**

### BR-191 · A1-Q11.18
Chốt tồn sổ, kiểm kê thực tế, ghi nhận chênh lệch và xác nhận số lượng, giá trị, lô, hạn sử dụng được bàn giao.

> **Enhance**

### BR-192 · A1-Q11.19
Chỉ bàn giao các mặt hàng và số lượng được xác định thuộc phạm vi chuyển nhượng.

> **Enhance**

### BR-193 · A1-Q11.20
Cho phép cấu hình theo từng nhóm đơn, xác định bên thực hiện, bên chịu trách nhiệm tài chính và phương án đối soát.

> **Enhance**

### BR-194 · A1-Q11.21
Phân loại từng khoản, xác nhận bên chịu trách nhiệm, điều kiện chuyển giao, số dư và hồ sơ liên quan.

> **Enhance**

### BR-195 · A1-Q11.22
Giữ hồ sơ lịch sử tại doanh nghiệp cũ, kết thúc phân công liên quan và thiết lập quan hệ làm việc, quyền truy cập mới khi được xác nhận. Giữ các phân công độc lập.

> **Enhance**

Nghiệm thu đề xuất — Ghi nhận nhận 18 kg so với 20 kg trên sổ và giữ phân công tại CN04.

### BR-196 · A1-Q11.23
Mặc định tách biệt, chỉ bàn giao phạm vi dữ liệu được phép, có thể là báo cáo tổng hợp hoặc dữ liệu chi tiết đã được phê duyệt.

> **Enhance**

### BR-197 · A1-Q11.24
Xử lý theo chủ thể quản lý chương trình, phạm vi quyền sử dụng dữ liệu, điều kiện áp dụng và trách nhiệm đối với quyền lợi khách hàng.

> **Enhance**

### BR-198 · A1-Q11.25
Bên nhận sử dụng tài khoản của mình, được cấp quyền mới. Thu hồi các quyền cũ thuộc phạm vi bàn giao và thiết lập lại các quyền truy cập tích hợp cần thiết. Không bàn giao mật khẩu cá nhân.

> **Enhance**

### BR-199 · A1-Q11.26
Giữ nguyên dữ liệu theo chủ thể và thời điểm phát sinh, hỗ trợ báo cáo liên tục theo cửa hàng khi người xem có đủ quyền.

> **Enhance**

Nghiệm thu đề xuất — Bàn giao CN03 không cấp quyền xem CN04 hay chuyển mật khẩu cá nhân.

### BR-200 · A1-Q11.27
Chủ thể có quyền chuyển nhượng hoặc người được ủy quyền theo phạm vi, kết hợp kiểm tra quyền sở hữu và điều kiện giao dịch.

> **Enhance**

### BR-201 · A1-Q11.28
Cấu hình theo loại giao dịch, bên chuyển, bên nhận, đồng sở hữu, bên nhượng quyền và các bên có thẩm quyền liên quan.

> **Enhance**

### BR-202 · A1-Q11.29
Hỗ trợ chuyển ngay, lên lịch hoặc hiệu lực khi hoàn thành các điều kiện tiên quyết, đồng thời kiểm tra lại trước khi thực hiện.

> **Enhance**

### BR-203 · A1-Q11.30
Hỗ trợ đặt cọc, nhiều đợt thanh toán, công nợ, điều kiện thanh toán, chứng từ và xác nhận hoàn tất.

> **Enhance**

### BR-204 · A1-Q11.31
Hỗ trợ bản nháp, chờ xác nhận, chờ duyệt, đã duyệt, chờ đủ điều kiện, chờ thời điểm hiệu lực, đang thực hiện, đã chuyển quyền, hoàn tất, từ chối, hủy, hết hạn, tạm dừng và thất bại. Bỏ qua bước không áp dụng.

> **Enhance**

### BR-205 · A1-Q11.32
Bảo đảm phần thay đổi quyền sở hữu cốt lõi được thực hiện nhất quán, cho phép khôi phục hoặc xử lý bù các bước liên quan, ghi nhận lỗi và hỗ trợ tiếp tục có kiểm soát.

> **Enhance**

### BR-206 · A1-Q11.33
Cho phép hủy trước hiệu lực theo điều kiện. Sau hiệu lực phải thực hiện giao dịch điều chỉnh hoặc chuyển ngược có phê duyệt và giữ lịch sử.

> **Enhance**

### BR-207 · A1-Q11.34
Chỉ cho phép xóa bản nháp chưa phát sinh phê duyệt, chứng từ, thanh toán hoặc dữ liệu nghiệp vụ. Các giao dịch còn lại phải giữ lịch sử.

> **Enhance**

Nghiệm thu đề xuất — Sau hiệu lực, điều chỉnh bằng giao dịch chuyển ngược đã duyệt và giữ giao dịch gốc.

### BR-208 · A1-Q12.1
Hỗ trợ giữa các Organization có quan hệ hợp tác hợp lệ và được cấp quyền cụ thể.

> **Enhance**

### BR-209 · A1-Q12.2
Có, tạo hồ sơ quan hệ hợp tác trước khi chia sẻ tài nguyên.

> **Enhance**

### BR-210 · A1-Q12.3
Hỗ trợ độc lập các quan hệ nhượng quyền, nhà cung cấp, khách hàng, phân phối, sản xuất, lưu kho, vận chuyển, đầu tư, quản lý, hợp tác kinh doanh và loại khác được cấu hình.

> **Enhance**

### BR-211 · A1-Q12.4
Có thể có nhiều quan hệ, quản lý độc lập.

> **Enhance**

### BR-212 · A1-Q12.5
Organization Admin hoặc người được ủy quyền theo phạm vi, hỗ trợ quy trình phê duyệt của hai bên.

> **Enhance**

### BR-213 · A1-Q12.6
Hai bên phải xác nhận trước khi quan hệ hợp tác có hiệu lực. Cho phép dùng lại xác nhận phù hợp từ thỏa thuận đã duyệt.

> **Enhance**

Nghiệm thu đề xuất — Lời mời đơn phương chưa cấp quyền.

### BR-214 · A1-Q12.7
Áp dụng chính sách riêng cho quyền dùng thương hiệu, menu, sản phẩm, công thức, nguyên liệu, giá, dịch vụ kho và sản xuất, thông tin địa điểm, thiết bị, nhà cung cấp, dữ liệu khách hàng, thành viên, khuyến mãi, quy trình, đào tạo, báo cáo, chứng từ và đơn hàng. Mặc định không chia sẻ.

> **Enhance**

### BR-215 · A1-Q12.8
Hỗ trợ xem, tham chiếu, sao chép, đồng bộ, yêu cầu dịch vụ, thực hiện theo ủy quyền và xuất dữ liệu tùy tài nguyên.

> **Enhance**

### BR-216 · A1-Q12.9
Theo Organization, Brand, Branch, nhóm chi nhánh, tài nguyên cụ thể, trường dữ liệu, hành động và thời gian.

> **Enhance**

### BR-217 · A1-Q12.10
Mặc định không cho phép, chỉ được chia sẻ tiếp khi có quyền rõ ràng và giới hạn theo phạm vi quyền gốc.

> **Enhance**

### BR-218 · A1-Q12.11
Cấu hình theo từng tài nguyên, hỗ trợ đồng bộ tự động, theo lịch, chờ xác nhận hoặc giữ phiên bản hiện tại. Lưu phiên bản và thời điểm áp dụng.

> **Enhance**

Nghiệm thu đề xuất — Quyền xem định lượng không làm lộ giá vốn và nhà cung cấp.

### BR-219 · A1-Q12.12
Cho phép sử dụng chung dịch vụ và cơ sở vật lý, quản lý riêng quyền sở hữu hàng hóa, số dư tồn và chứng từ của từng doanh nghiệp.

> **Enhance**

### BR-220 · A1-Q12.13
Bên bán cấu hình thông tin được công bố cho từng đối tác. Có thể ẩn tồn, hiện tình trạng còn hàng, giới hạn đặt, lượng có thể cam kết hoặc chi tiết được phép.

> **Enhance**

### BR-221 · A1-Q12.14
Tạo giao dịch liên doanh nghiệp, liên kết các chứng từ riêng của từng bên.

> **Enhance**

### BR-222 · A1-Q12.15
Hỗ trợ nhiều bảng giá theo đối tác, sản phẩm, sản lượng, khu vực, thời gian và điều kiện hợp tác.

> **Enhance**

### BR-223 · A1-Q12.16
Hỗ trợ đặt sản xuất, gia công hoặc mua bán thành phẩm thông qua quan hệ cung ứng được thiết lập. Bên cung ứng quản lý bếp.

> **Enhance**

### BR-224 · A1-Q12.17
Hỗ trợ nguyên liệu do bên sản xuất cung cấp, bên đặt hàng cung cấp hoặc kết hợp cả hai. Theo dõi riêng quyền sở hữu, sử dụng, hao hụt, thành phẩm và nguyên liệu dư.

> **Enhance**

### BR-225 · A1-Q12.18
Liên kết lô hàng và chứng từ liên doanh nghiệp, chia sẻ thông tin cần thiết phục vụ truy xuất, kiểm tra chất lượng và thu hồi sản phẩm.

> **Enhance**

Nghiệm thu đề xuất — Đặt 20 kg, xác nhận và xuất 15 kg, nhận 14 kg. Phân biệt 5 kg chưa xác nhận với 1 kg giao thiếu.

### BR-226 · A1-Q12.19
Một tài khoản có thể được liên kết với nhiều doanh nghiệp, mỗi doanh nghiệp quản lý hồ sơ làm việc, vai trò và quyền hạn độc lập.

> **Enhance**

### BR-227 · A1-Q12.20
Có, cấp quyền quản lý theo hợp đồng, phạm vi nghiệp vụ, chi nhánh và thời gian.

> **Enhance**

### BR-228 · A1-Q12.21
Quản lý chủ sở hữu, bên sử dụng, thời gian, tình trạng, trách nhiệm bảo trì và bàn giao thiết bị.

> **Enhance**

Nghiệm thu đề xuất — Quản lý tại B không được dùng quyền kế toán của A.

### BR-229 · A1-Q12.22
Cho phép tổng hợp khi người xem có quyền phù hợp tại từng doanh nghiệp và được phép sử dụng dữ liệu cho báo cáo đó.

> **Enhance**

### BR-230 · A1-Q12.23
Cấu hình theo từng chỉ số, nguồn dữ liệu, phạm vi, kỳ báo cáo và mức chi tiết. Phân biệt bán cho khách cuối và giao dịch giữa các bên trong phạm vi báo cáo để tránh tính trùng.

> **Enhance**

### BR-231 · A1-Q12.24
Mặc định không chia sẻ, chỉ cho phép theo mục đích, phạm vi, trường dữ liệu, thời gian và điều kiện xử lý dữ liệu phù hợp.

> **Enhance**

### BR-232 · A1-Q12.25
Quản lý độc lập quyền xem, tải xuống, sao chép, in, đồng bộ và xuất dữ liệu.

> **Enhance**

### BR-233 · A1-Q12.26
Cho phép giới hạn theo trường dữ liệu, che một phần thông tin, ẩn danh hoặc chỉ cung cấp số liệu tổng hợp.

> **Enhance**

Nghiệm thu đề xuất — Người chỉ được xem báo cáo không được tải dữ liệu chi tiết.

### BR-234 · A1-Q12.27
Kết hợp quyền cá nhân, quyền của doanh nghiệp đối tác, phạm vi tài nguyên và điều kiện hiệu lực.

> **Enhance**

### BR-235 · A1-Q12.28
Áp dụng quyền theo Organization và vai trò đang sử dụng, không cộng dồn quyền giữa các doanh nghiệp.

> **Enhance**

### BR-236 · A1-Q12.29
Hỗ trợ quyền có thời hạn, không xác định thời hạn, theo lịch hoặc theo thời gian hiệu lực của thỏa thuận gốc. Quyền phụ thuộc không vượt thời hạn của thỏa thuận gốc.

> **Enhance**

### BR-237 · A1-Q12.30
Đánh giá từng nguồn quyền độc lập, kiểm tra giới hạn bắt buộc và nguồn quyền còn hiệu lực cho từng hành động.

> **Enhance**

Nghiệm thu đề xuất — Kết thúc một thỏa thuận vẫn giữ quyền độc lập còn hiệu lực.

### BR-238 · A1-Q12.31
Hỗ trợ nháp, chờ đối tác xác nhận, chờ duyệt, chờ hiệu lực, đang hiệu lực, tạm đình chỉ có thể kích hoạt lại, hết hạn, chấm dứt, từ chối và hủy trước hiệu lực. Theo dõi trạng thái từng quyền riêng.

> **Enhance**

### BR-239 · A1-Q12.32
Có thể thu hồi từng tài nguyên, nhóm tài nguyên, hành động, chi nhánh hoặc người được cấp quyền.

> **Enhance**

### BR-240 · A1-Q12.33
Dừng nghiệp vụ mới, giữ quyền xử lý giới hạn cho các giao dịch tồn đọng, đối soát, hoàn trả và nghĩa vụ liên quan.

> **Enhance**

### BR-241 · A1-Q12.34
Xử lý theo chính sách của từng tài nguyên, có thể ngừng đồng bộ, ngừng sử dụng, yêu cầu xóa, lưu trữ giới hạn hoặc tiếp tục sử dụng phiên bản được phép. Phân biệt bản sao trên nền tảng và bản đã xuất ra ngoài.

> **Enhance**

### BR-242 · A1-Q12.35
Có, cho phép người có thẩm quyền đình chỉ ngay theo phạm vi, ghi nhận lý do và thực hiện rà soát sau đó.

> **Enhance**

### BR-243 · A1-Q12.36
Lưu lịch sử đầy đủ đối với việc cấp, sửa, sử dụng, từ chối, xuất dữ liệu, chia sẻ tiếp, đình chỉ và thu hồi quyền. Ghi người thực hiện, doanh nghiệp đang sử dụng và sở hữu tài nguyên, tài nguyên, nguồn quyền, hành động, thời điểm, kết quả và lý do khi cần.

> **Enhance**

Nghiệm thu đề xuất — Sau khi quyền đặt hàng hết hạn, cho nhận chuyến đã xuất theo quyền đối soát còn hiệu lực và chặn đơn mới.

### BR-244 · A2-Q01.1
Tài khoản được quản lý tập trung tại Platform và liên kết đến các Organization.

> **V1**

Nghiệm thu đề xuất — Tài khoản tạo cho Mây Coffee vẫn là tài khoản đó khi người này vào làm tại Lá Tea.

### BR-245 · A2-Q01.2
Mỗi người sử dụng một tài khoản nghiệp vụ cá nhân xuyên suốt nền tảng, có cơ chế xử lý trường hợp phát sinh tài khoản trùng.

> **V1**

Nghiệm thu đề xuất — Tài khoản thứ hai dùng email của Hà bị từ chối và chuyển sang kiểm tra danh tính.

### BR-246 · A2-Q01.3
Có, quản lý hai đối tượng độc lập và cho phép liên kết.

> **V1**

### BR-247 · A2-Q01.4
Có, mỗi quan hệ giữa tài khoản và doanh nghiệp được quản lý độc lập.

> **V1**

### BR-248 · A2-Q01.5
Một Membership hiện hành cho mỗi cặp Account và Organization, bên trong có thể chứa nhiều vai trò, phạm vi và lịch sử tham gia.

> **V1**

### BR-249 · A2-Q01.6
Không bắt buộc, tùy bản chất quan hệ với doanh nghiệp.

> **V1**

Nghiệm thu đề xuất — Quản trị viên được cấp quyền có thể là thành viên khi chưa có hồ sơ lao động.

### BR-250 · A2-Q01.7
Mã định danh duy nhất do hệ thống sinh ra, không thay đổi trong suốt vòng đời tài khoản.

> **V1**

Nghiệm thu đề xuất — Hà đổi số điện thoại, email và tên đăng nhập. Mã tài khoản giữ nguyên trong mọi bản ghi.

### BR-251 · A2-Q01.8
Số điện thoại, email, tên đăng nhập và khả năng liên kết nhà cung cấp định danh bên ngoài. Trong V1, BR-815 chỉ cho đăng nhập bằng tên đăng nhập.

> **V1** · Username (BR-815) · **Enhance** · điện thoại, email và nhà cung cấp ngoài

Quy tắc V1 — Chỉ đăng nhập bằng tên đăng nhập (BR-815). Không có nhà cung cấp bên ngoài.

Nghiệm thu đề xuất — Trang đăng nhập không có nút Google hay Facebook.

### BR-252 · A2-Q01.9
Mọi người dùng nghiệp vụ phải có số điện thoại cá nhân.

> **V1**

Nghiệm thu đề xuất — Kích hoạt khi chưa có số điện thoại cá nhân bị từ chối.

### BR-253 · A2-Q01.10
Mỗi tài khoản được có nhiều email và số điện thoại, phân biệt chính, phụ, trạng thái xác minh và mục đích sử dụng.

> **Enhance**

### BR-254 · A2-Q01.11
Mỗi định danh đăng nhập đã được xác minh chỉ liên kết với một tài khoản nghiệp vụ tại một thời điểm. Trong V1, BR-815 áp dụng quy tắc này cho email chưa xác minh.

> **V1**

Nghiệm thu đề xuất — Nam không lưu được email của tài khoản Hà làm email của mình.

### BR-255 · A2-Q01.12
Username phải duy nhất trên toàn nền tảng. Mã nhân viên vẫn theo phạm vi doanh nghiệp tại BR-256.

> **V1**

Nghiệm thu đề xuất — "ha.nguyen" đã có tại Lá Tea. Mây Coffee không cấp lại được tên này, nhưng cả hai nơi đều dùng được mã nhân viên NV01.

### BR-256 · A2-Q01.13
Cho phép sử dụng trong phạm vi doanh nghiệp khi được cấu hình, kết hợp phương thức xác thực phù hợp.

> **Enhance**

Nghiệm thu đề xuất — Hai doanh nghiệp dùng NV001. Chỉ tra mã trong doanh nghiệp đã chọn.

### BR-257 · A2-Q01.14
Tạo hồ sơ nhân viên tại doanh nghiệp và thực hiện quy trình mời liên kết có xác nhận.

> **V1**

### BR-258 · A2-Q01.15
Hiển thị kết quả gửi lời mời và trạng thái xử lý trong doanh nghiệp hiện tại, không tiết lộ sự tồn tại của tài khoản toàn cục.

> **V1**

### BR-259 · A2-Q01.16
Xem tên doanh nghiệp, thương hiệu, chi nhánh, vị trí công việc, phạm vi dự kiến và người gửi lời mời.

> **V1**

### BR-260 · A2-Q01.17
Chấp nhận, từ chối, báo cáo lời mời sai người hoặc yêu cầu xác minh thêm.

> **V1**

### BR-261 · A2-Q01.18
Giữ hồ sơ nhân viên tại doanh nghiệp, không kích hoạt liên kết và quyền truy cập.

> **V1**

### BR-262 · A2-Q01.19
Dừng tự động liên kết, đưa vào quy trình xác minh xung đột định danh.

> **V1**

Nghiệm thu đề xuất — Nếu email và số điện thoại trỏ đến hai tài khoản, không tự liên kết với bên nào hay tiết lộ nơi làm việc khác.

### BR-263 · A2-Q01.20
Có quy trình xác minh và giải phóng định danh, bảo vệ tài khoản cũ và cho phép tái sử dụng số khi đủ điều kiện.

> **V1**

Nghiệm thu đề xuất — Nam nhận địa chỉ email công ty từng thuộc về Hà. Địa chỉ chỉ được giải phóng sau khi tài khoản của Hà được kiểm tra và báo trước, và Nam không nhận được gì từ tài khoản của Hà.

### BR-264 · A2-Q01.21
Có quy trình hợp nhất được kiểm soát, xác minh quyền sở hữu các tài khoản, xử lý xung đột và giữ lịch sử.

> **Enhance**

### BR-265 · A2-Q01.22
Có, cho phép quản lý hồ sơ nhân sự, phân công và các nghiệp vụ nội bộ phù hợp trước khi cấp tài khoản.

> **V1**

### BR-266 · A2-Q01.23
Một hồ sơ nhân sự chính trong doanh nghiệp, hỗ trợ nhiều phân công, vị trí, hợp đồng và đợt làm việc độc lập.

> **V1** · Một hồ sơ và phân công · **Enhance** · nhiều hợp đồng

### BR-267 · A2-Q01.24
Kết thúc quan hệ làm việc và thu hồi quyền liên quan tại doanh nghiệp đó, giữ tài khoản và các quan hệ độc lập còn hợp lệ.

> **V1**

### BR-268 · A2-Q01.25
Xác minh hồ sơ cũ, ghi nhận đợt làm việc mới, tái liên kết nếu cần và cấp lại quyền theo công việc hiện tại.

> **V1**

### BR-269 · A2-Q01.26
Quản lý độc lập, cho phép đề nghị cập nhật từng thông tin và yêu cầu xác nhận phù hợp.

> **V1** · Tách thay đổi cục bộ · **Enhance** · yêu cầu cập nhật từng trường

Nghiệm thu đề xuất — Đổi số công việc không làm đổi số đăng nhập.

Nghiệm thu đề xuất — Sửa số liên hệ LT-042 không đổi cách đăng nhập U01.

### BR-270 · A2-Q01.27
Tách tài khoản nghiệp vụ và tài khoản khách hàng về mục đích, quyền và dữ liệu. Cho phép liên kết danh tính có xác minh khi phát sinh nhu cầu.

> **V1** · Tách danh tính khách và nhân viên · **Enhance** · liên kết đã xác minh

Quy tắc V1 — V1 chỉ có tài khoản nghiệp vụ và tài khoản nền tảng. Khách hàng không có tài khoản.

Nghiệm thu đề xuất — Khách không tìm thấy cách nào để tạo tài khoản.

### BR-271 · A2-Q01.28
Hỗ trợ danh tính đăng nhập dùng chung khi được phép, nhưng tách hồ sơ khách hàng, dữ liệu và quyền lợi theo phạm vi thương hiệu hoặc chương trình thành viên.

> **Enhance**

Nghiệm thu đề xuất — Dùng chung đăng nhập không làm lộ lịch sử mua của thương hiệu khác.

### BR-272 · A2-Q01.29
Tách tài khoản quản trị Platform đặc quyền khỏi tài khoản nghiệp vụ cá nhân.

> **V1**

Nghiệm thu đề xuất — Tài khoản Platform Admin không mở được ứng dụng doanh nghiệp, và tài khoản nghiệp vụ không mở được Platform Admin.

### BR-273 · A2-Q01.30
Không cho phép sử dụng chung tài khoản cá nhân. Hỗ trợ thiết bị dùng chung với định danh nhân viên riêng.

> **V1** · Đăng nhập riêng · **Enhance** · bàn giao nhanh trên máy dùng chung

Quy tắc V1 — Mỗi người đăng nhập bằng tài khoản của mình. Thiết bị dùng chung cần đăng xuất rồi đăng nhập lại.

Nghiệm thu đề xuất — Hai người dùng chung một máy tính bảng. Mỗi thao tác ghi tên người đang đăng nhập.

### BR-274 · A2-Q01.31
Thiết bị không có tài khoản đăng nhập riêng. Nhân viên xác thực để vận hành máy hoặc mở chế độ giới hạn. Màn hình có thể liên kết với phiên đã xác thực. Thiết bị ngoại vi không có giao diện đăng nhập nhận lệnh được phép. (A2-Q05.32–37)

> **V1** · Không cấp tài khoản cho thiết bị · **Enhance** · màn hình giới hạn và ngoại vi

Quy tắc V1 — Thiết bị không có tài khoản. Màn hình pha chế dùng phiên của một người đã đăng nhập.

Nghiệm thu đề xuất — Máy tính bảng trong bếp không hiện danh sách cho đến khi có người đăng nhập.

### BR-275 · A2-Q01.32
Có, hỗ trợ Service Account dành cho hệ thống, ứng dụng và đối tác tích hợp, quản lý quyền và vòng đời riêng.

> **Enhance**

### BR-276 · A2-Q02.1
Hồ sơ cá nhân toàn nền tảng kết hợp hồ sơ theo từng doanh nghiệp, hồ sơ nhân sự và hồ sơ khách hàng độc lập.

> **V1** · Hồ sơ cá nhân, thành viên và nhân viên · **Enhance** · hồ sơ khách hàng

Quy tắc V1 — Giữ ba hồ sơ riêng: cá nhân, thành viên và nhân viên.

Nghiệm thu đề xuất — HR của Mây Coffee sửa hồ sơ nhân viên. Hồ sơ cá nhân không đổi.

### BR-277 · A2-Q02.2
Mỗi liên kết doanh nghiệp có một hồ sơ hiển thị riêng (Membership Profile), kể cả với người không phải nhân viên.

> **V1**

### BR-278 · A2-Q02.3
Hỗ trợ thông tin cơ bản, cá nhân, liên hệ, địa chỉ, bản địa hóa, tùy chọn, quyền riêng tư và trạng thái xác minh. Phân biệt trường bắt buộc, tùy chọn và nhạy cảm.

> **V1** · Định danh và liên hệ tối thiểu · **Enhance** · hồ sơ mở rộng

Quy tắc V1 — Hồ sơ cá nhân gồm họ tên, tên hiển thị, số điện thoại, email và tên đăng nhập.

Nghiệm thu đề xuất — Biểu mẫu hồ sơ không có ô địa chỉ hay CCCD.

### BR-279 · A2-Q02.4
Yêu cầu tên hiển thị, số điện thoại cá nhân bắt buộc theo BR-252 và chỉ những thông tin khác cần thiết để đăng nhập, xác thực và khôi phục tài khoản.

> **V1**

Nghiệm thu đề xuất — Hồ sơ chỉ có tên hiển thị, số điện thoại và email vẫn kích hoạt được.

### BR-280 · A2-Q02.5
Có, phân biệt mức độ hoàn thiện theo từng mục đích sử dụng và yêu cầu nghiệp vụ.

> **Enhance**

### BR-281 · A2-Q02.6
Phân biệt họ tên, tên thường dùng, tên nội bộ, tên trên hồ sơ lao động, tên phục vụ khách và tên khách hàng theo phạm vi. Username dùng để đăng nhập.

> **V1** · Họ tên và tên hiển thị · **Enhance** · tên theo ngữ cảnh khác

Quy tắc V1 — V1 có họ tên và tên hiển thị.

Nghiệm thu đề xuất — Danh sách pha chế hiện "Hà", còn hồ sơ nhân viên hiện "Nguyễn Thu Hà".

### BR-282 · A2-Q02.7
Hỗ trợ họ tên đầy đủ và các thành phần tên tùy chọn, cho phép hiển thị theo ngôn ngữ và nhu cầu sử dụng.

> **V1** · Họ tên · **Enhance** · định dạng theo vùng

Quy tắc V1 — Họ tên là một ô nhập.

Nghiệm thu đề xuất — "Nguyễn Thu Hà" được lưu đúng như đã nhập.

### BR-283 · A2-Q02.8
Cho phép trùng tên, cảnh báo khi cần và sử dụng thêm mã nhân viên hoặc thông tin phân biệt phù hợp.

> **V1**

Nghiệm thu đề xuất — Phân biệt hai nhân viên tên Nam bằng NV001 và NV028.

### BR-284 · A2-Q02.9
Có, phân biệt ảnh cá nhân, ảnh làm việc và ảnh hiển thị công khai.

> **Enhance**

### BR-285 · A2-Q02.10
Doanh nghiệp cấu hình chính sách đối với tên và ảnh sử dụng trong phạm vi của mình, cho phép tự chỉnh sửa, yêu cầu duyệt hoặc chỉ quản trị viên được sửa.

> **V1** · Admin sửa đúng phạm vi · **Enhance** · luồng tùy chỉnh

### BR-286 · A2-Q02.11
Hỗ trợ ảnh mặc định, chữ viết tắt, biểu tượng vai trò hoặc cấu hình nhận diện của doanh nghiệp. Không lấy ảnh ngoài phạm vi được phép.

> **V1** · Chữ cái đầu · **Enhance** · biểu tượng thương hiệu

Quy tắc V1 — Khi chưa có ảnh, hiện chữ cái đầu của tên hiển thị.

Nghiệm thu đề xuất — Tài khoản chưa có ảnh hiện chữ "H".

### BR-287 · A2-Q02.12
Quản lý độc lập theo mục đích, phạm vi, trạng thái xác minh và quyền sử dụng.

> **V1**

Nghiệm thu đề xuất — Email của Hà được xác minh để liên hệ nhưng không dùng để đăng nhập. Không thể đăng nhập bằng email đó.

### BR-288 · A2-Q02.13
Hỗ trợ nhiều địa chỉ theo loại và mục đích sử dụng.

> **Enhance**

### BR-289 · A2-Q02.14
Chỉ thu thập khi nghiệp vụ cần, quản lý trong phạm vi hồ sơ bảo mật riêng với quyền truy cập và thời gian lưu trữ phù hợp.

> **Enhance**

### BR-290 · A2-Q02.15
Quản lý theo hồ sơ thanh toán riêng, phân biệt mục đích nhận lương, nhận lợi nhuận, hoàn ứng và các khoản thanh toán khác.

> **Enhance**

### BR-291 · A2-Q02.16
Quản lý liên hệ khẩn cấp trong hồ sơ nhân sự từng doanh nghiệp.

> **Enhance**

### BR-292 · A2-Q02.17
Người dùng sở hữu tài khoản, các trường đặc biệt phải qua xác minh hoặc quy trình hỗ trợ được kiểm soát.

> **V1**

Nghiệm thu đề xuất — Hà đổi tên hiển thị ngay. Đổi email đăng nhập phải xác minh.

### BR-293 · A2-Q02.18
Không, chỉ quản lý hồ sơ thuộc doanh nghiệp của mình và gửi yêu cầu cập nhật khi cần.

> **V1**

### BR-294 · A2-Q02.19
Cho phép lựa chọn từng trường thông tin được phép chia sẻ, xem trước và xác nhận trước khi tạo bản sao tại doanh nghiệp.

> **Enhance**

### BR-295 · A2-Q02.20
Cho phép đề nghị cập nhật đến các doanh nghiệp được lựa chọn, theo từng trường và chính sách phê duyệt.

> **Enhance**

### BR-296 · A2-Q02.21
Cấu hình theo trường dữ liệu, mức độ nhạy cảm, vai trò người sửa và chính sách doanh nghiệp.

> **Enhance**

### BR-297 · A2-Q02.22
Phát hiện xung đột phiên bản, hiển thị thay đổi và yêu cầu xác nhận lại khi cần.

> **V1**

Nghiệm thu đề xuất — Đề nghị đổi A thành B phát hiện giá trị hiện tại đã đổi sang C trước khi duyệt.

### BR-298 · A2-Q02.23
Có, áp dụng cho những trường nghiệp vụ phù hợp, hỗ trợ ngày hiệu lực và lịch sử thay đổi.

> **Enhance**

### BR-299 · A2-Q02.24
Cấu hình theo từng trường dữ liệu, đối tượng xem, mục đích và phạm vi được phân quyền.

> **V1** · Giới hạn trường theo quyền · **Enhance** · tùy chỉnh đối tượng xem

### BR-300 · A2-Q02.25
Danh bạ nội bộ có phạm vi theo doanh nghiệp, thương hiệu, chi nhánh, phòng ban và quyền được phép.

> **Enhance**

### BR-301 · A2-Q02.26
Cấu hình theo từng thương hiệu, chi nhánh, kênh bán và giao diện sử dụng.

> **Enhance**

### BR-302 · A2-Q02.27
Sử dụng giá trị thay thế đã cấu hình an toàn hoặc ẩn trường thông tin đó.

> **Enhance**

Nghiệm thu đề xuất — Ẩn tên công khai bị thiếu để tránh lộ email đăng nhập.

### BR-303 · A2-Q02.28
Hỗ trợ tùy chọn cá nhân toàn nền tảng và tùy chọn riêng theo doanh nghiệp, ứng dụng hoặc thiết bị khi phù hợp.

> **Enhance**

### BR-304 · A2-Q02.29
Phân biệt cấu hình bắt buộc của doanh nghiệp, tùy chọn được phép cá nhân hóa và giá trị mặc định.

> **Enhance**

### BR-305 · A2-Q02.30
Đồng bộ theo từng loại tùy chọn, phân biệt cấu hình theo tài khoản, ứng dụng và thiết bị.

> **Enhance**

### BR-306 · A2-Q02.31
Lưu lịch sử theo trường dữ liệu và mức độ nhạy cảm, gồm người thực hiện, thời gian, nguồn thay đổi, phê duyệt và thông tin trước sau phù hợp.

> **V1**

Nghiệm thu đề xuất — Lịch sử cho biết ai đổi số điện thoại, lúc nào và từ màn hình nào, với cả hai số đều được che.

### BR-307 · A2-Q02.32
Bảo toàn thông tin tại thời điểm phát sinh đối với chứng từ và dữ liệu cần truy vết, cho phép hiển thị tên hiện tại trên các giao diện phù hợp.

> **V1**

Nghiệm thu đề xuất — Sau khi đổi tên, phiếu cũ vẫn giữ tên đã ghi nhận.

### BR-308 · A2-Q02.33
Ngừng chia sẻ và cập nhật thông tin cá nhân theo quan hệ đã kết thúc, giữ hồ sơ nghiệp vụ cần thiết theo chính sách lưu trữ và quyền truy cập còn hiệu lực.

> **V1**

### BR-309 · A2-Q02.34
Xác minh yêu cầu chỉnh sửa, tải xuống hoặc xóa, phân loại dữ liệu, xử lý theo phạm vi trách nhiệm và chính sách lưu trữ áp dụng, thông báo kết quả.

> **V1**

### BR-310 · A2-Q03.1
Platform Admin cấp tài khoản Organization Admin đầu tiên. Doanh nghiệp tự quản lý việc bổ sung quản trị viên.

> **V1**

Nghiệm thu đề xuất — Platform Admin tạo Lan làm quản trị viên đầu tiên. Chỉ Lan mời được Nam làm người thứ hai.

### BR-311 · A2-Q03.2
Organization Admin và người được ủy quyền cụ thể được tạo tài khoản nhân viên trong phạm vi được giao.

> **V1**

Nghiệm thu đề xuất — Người chỉ được ủy quyền tại CN01 không thể cấp tài khoản thu ngân CN02.

### BR-312 · A2-Q03.3
Có thể tạo đề nghị nhưng phải được người có thẩm quyền phê duyệt trước khi cấp quyền.

> **V1**

### BR-313 · A2-Q03.4
Bắt buộc với nhân viên, các đối tượng khác như Owner, Investor hoặc người được ủy quyền có thể sử dụng hồ sơ quan hệ tương ứng.

> **V1** · Nhân viên cần hồ sơ · **Enhance** · loại tham gia mở rộng

### BR-314 · A2-Q03.5
Có thể chuẩn bị tài khoản trước, hoàn thành xác minh và lên lịch hiệu lực quyền truy cập.

> **Enhance**

### BR-315 · A2-Q03.6
Hỗ trợ thủ công, hàng loạt, nhập Excel/CSV, cấp từ hồ sơ nhân viên, tích hợp HR và API được phép. Mọi cách đều tuân thủ thẩm quyền và xác minh.

> **V1** · Tạo thủ công và dùng hồ sơ có sẵn · **Enhance** · nhập hàng loạt, HR và API

### BR-316 · A2-Q03.7
Chỉ yêu cầu thông tin tối thiểu theo mục đích gồm tên, doanh nghiệp, hồ sơ quan hệ phù hợp và số điện thoại hoặc email khi gửi lời mời từ xa. BR-815 yêu cầu có email trong V1.

> **V1**

Nghiệm thu đề xuất — Lời mời không có email bị từ chối (BR-815).

### BR-317 · A2-Q03.8
Phải có số điện thoại cá nhân trước khi hoàn tất kích hoạt tài khoản nghiệp vụ.

> **V1**

Nghiệm thu đề xuất — Lan đã mở lời mời nhưng chưa nhập số điện thoại. Chưa thể kích hoạt.

### BR-318 · A2-Q03.9
Hỗ trợ hệ thống gợi ý, quản trị viên đặt hoặc người dùng lựa chọn trong quá trình kích hoạt. Username phải duy nhất toàn nền tảng.

> **V1** · Cấp username duy nhất · **Enhance** · gợi ý và tự chọn

Quy tắc V1 — Người tạo tài khoản cấp tên đăng nhập. Người dùng không tự chọn được trong V1.

Nghiệm thu đề xuất — "lan.mc" đã có người dùng. Quản trị viên phải nhập tên khác trước khi gửi.

### BR-319 · A2-Q03.10
Kiểm tra trước, hiển thị kết quả từng dòng, cho phép sửa lỗi và lựa chọn xử lý toàn bộ hoặc các dòng hợp lệ. Không tiết lộ doanh nghiệp khác.

> **Enhance**

### BR-320 · A2-Q03.11
Cấu hình SMS, email, Zalo khi có tích hợp, thông báo trong ứng dụng cho người đã có tài khoản, QR cá nhân và liên kết dùng một lần.

> **V1** · Liên kết mời riêng dùng một lần · **Enhance** · thêm kênh gửi

Quy tắc V1 — Mỗi lời mời là một liên kết chỉ dùng một lần.

Nghiệm thu đề xuất — Nam mở liên kết đã được dùng. Hệ thống từ chối.

### BR-321 · A2-Q03.12
Có, hỗ trợ quy trình kích hoạt tại cửa hàng với xác minh người nhận.

> **Enhance**

### BR-322 · A2-Q03.13
Cấu hình theo loại lời mời, mức độ đặc quyền và chính sách nền tảng. BR-634 quy định giá trị mặc định.

> **V1** · Bắt buộc hạn lời mời · **Enhance** · tùy chỉnh thời hạn

Quy tắc V1 — Dùng các thời hạn cố định tại BR-634.

Nghiệm thu đề xuất — Lời mời làm quản trị viên được mở sau 25 giờ. Hệ thống từ chối.

### BR-323 · A2-Q03.14
Có, áp dụng giới hạn gửi lại, vô hiệu hóa thông tin kích hoạt cũ và lưu lịch sử.

> **V1**

Nghiệm thu đề xuất — Gửi lại làm liên kết đầu mất hiệu lực, và lịch sử ghi cả hai lần.

### BR-324 · A2-Q03.15
Có, người có thẩm quyền được phép thu hồi và lời mời mất hiệu lực ngay.

> **V1**

Nghiệm thu đề xuất — Lan rút lại lời mời. Một phút sau, liên kết bị từ chối.

### BR-325 · A2-Q03.16
Vô hiệu hóa lời mời cũ, kiểm tra lại thông tin và phát hành lời mời mới. Nếu đã chấp nhận, xử lý theo quy trình liên kết sai người. BR-812 quy định lời mời có kèm vai trò.

> **V1**

Nghiệm thu đề xuất — Sau khi sửa người nhận, lời mời cũ không dùng được.

### BR-326 · A2-Q03.17
Không, mỗi lời mời cấp tài khoản phải gắn với một người nhận hoặc hồ sơ cụ thể.

> **V1**

Nghiệm thu đề xuất — Liên kết của Lan đã bị người khác dùng. Lan mở thì bị từ chối, người mời thấy ai đã chấp nhận và thu hồi quyền.

### BR-327 · A2-Q03.18
Người dùng tự thiết lập phương thức xác thực trong quá trình kích hoạt sau khi xác minh.

> **V1**

Nghiệm thu đề xuất — Lan nhập mật khẩu khi kích hoạt. Platform Admin và các quản trị viên khác đều không thấy.

### BR-328 · A2-Q03.19
Bắt buộc xác minh số điện thoại cá nhân trước khi hoàn tất kích hoạt. BR-815 thay quy tắc này trong V1.

> **V1**

Nghiệm thu đề xuất — Trong V1, người dùng nhập số điện thoại và kích hoạt mà không cần mã. Số điện thoại hiện là chưa xác minh (BR-815).

### BR-329 · A2-Q03.20
Bắt buộc xác minh khi email được sử dụng cho đăng nhập, khôi phục hoặc nghiệp vụ yêu cầu email đã xác minh. BR-815 thay quy tắc này trong V1.

> **V1**

Nghiệm thu đề xuất — Trong V1, email chưa được xác minh. Email nhận mã lấy lại mật khẩu nhưng không dùng để đăng nhập (BR-815).

### BR-330 · A2-Q03.21
Thực hiện các bước phù hợp với loại tài khoản gồm kiểm tra lời mời, xem phạm vi, xác minh, xác nhận tham gia, hoàn thành hồ sơ tối thiểu, thiết lập xác thực, xác nhận điều khoản áp dụng, kích hoạt và kiểm tra quyền.

> **V1**

Nghiệm thu đề xuất — Bỏ dở khi đang kích hoạt thì chưa có quyền gì. Mở lại liên kết còn hạn thì làm tiếp được.

### BR-331 · A2-Q03.22
Không, đăng nhập tài khoản hiện hữu, xác nhận liên kết và hoàn thành các điều kiện bổ sung của doanh nghiệp nếu có.

> **V1**

Nghiệm thu đề xuất — Hà đã có tài khoản và được Lá Tea mời. Hà đăng nhập rồi chấp nhận mà không cần mật khẩu thứ hai.

### BR-332 · A2-Q03.23
Có, lưu tiến độ các bước phù hợp và yêu cầu xác minh lại những bước đã hết hiệu lực.

> **Enhance**

### BR-333 · A2-Q03.24
Chỉ được truy cập khi Membership, vai trò, phạm vi và điều kiện hiệu lực cho phép.

> **V1**

### BR-334 · A2-Q03.25
Cấu hình theo người khởi tạo, loại tài khoản, vai trò dự kiến, phạm vi và mức độ đặc quyền.

> **V1** · Duyệt bắt buộc khi cần · **Enhance** · tùy chỉnh luồng duyệt

### BR-335 · A2-Q03.26
Quản lý trạng thái lời mời độc lập với trạng thái tài khoản.

> **V1**

Nghiệm thu đề xuất — Lời mời hết hạn trong khi tài khoản vẫn hoạt động tại doanh nghiệp khác.

### BR-336 · A2-Q03.27
Hỗ trợ nháp, chờ duyệt, sẵn sàng gửi, đã gửi, chờ xác minh, đã chấp nhận, từ chối, hết hạn, thu hồi, gửi thất bại và cần xác minh bổ sung.

> **V1** · Theo dõi gửi, chấp nhận, từ chối, hết hạn và thu hồi · **Enhance** · trạng thái quy trình nâng cao

Quy tắc V1 — V1 có các trạng thái đã gửi, đã chấp nhận, đã từ chối, hết hạn và đã thu hồi, có ghi chú khi gửi không thành công.

Nghiệm thu đề xuất — Lan thấy lời mời của Nam đã hết hạn và gửi lại được.

### BR-337 · A2-Q03.28
Giữ hồ sơ nghiệp vụ và lịch sử cần thiết, vô hiệu hóa lời mời, cho phép phát hành lại và xử lý hồ sơ chưa kích hoạt theo chính sách lưu trữ.

> **V1**

Nghiệm thu đề xuất — Lời mời hết hạn tại B không làm gián đoạn tài khoản đang dùng tại A.

### BR-338 · A2-Q03.29
Đình chỉ ngay quyền truy cập liên quan, xác minh sự cố, thu hồi liên kết sai, rà soát hoạt động đã phát sinh và thực hiện liên kết lại có kiểm soát. Giữ các quan hệ hợp lệ không liên quan.

> **V1**

### BR-339 · A2-Q03.30
Hủy lời mời hoặc thu hồi quyền tại doanh nghiệp, cập nhật trạng thái tuyển dụng và bảo toàn lịch sử cần thiết.

> **V1**

### BR-340 · A2-Q03.31
Kiểm tra lại căn cứ cấp quyền, thẩm quyền phê duyệt và cho phép chuyển trách nhiệm quản lý lời mời cho người phù hợp.

> **V1**

### BR-341 · A2-Q03.32
Lưu lịch sử khởi tạo, phê duyệt, gửi lời mời, gửi lại, xác minh, từ chối, thu hồi, kích hoạt và xử lý ngoại lệ. Không lưu mật khẩu, OTP và bí mật kích hoạt trong nhật ký nghiệp vụ.

> **V1**

Nghiệm thu đề xuất — Ghi nhận sự kiện xác minh mà không lưu mã OTP.

### BR-342 · A2-Q04.1
Cho phép nhiều loại quan hệ cùng tồn tại trong một Membership, quản lý độc lập từng quan hệ.

> **V1**

Nghiệm thu đề xuất — Một tư cách thành viên có thể gắn với quan hệ lao động và quản trị độc lập.

### BR-343 · A2-Q04.2
Phân biệt sở hữu, đầu tư, lao động, quản trị, đại diện, hợp tác độc lập, cố vấn và quan hệ khác được cấu hình với vai trò phân quyền.

> **V1** · Nhân viên và quản trị viên · **Enhance** · đối tác và cố vấn

### BR-344 · A2-Q04.3
Có mã định danh độc lập, duy nhất và ổn định trong suốt vòng đời liên kết.

> **V1**

### BR-345 · A2-Q04.4
Có, cho phép tồn tại Membership đang chờ phân công hoặc chỉ được sử dụng các chức năng cá nhân được phép.

> **V1**

### BR-346 · A2-Q04.5
Không đặt giới hạn nghiệp vụ cố định, hỗ trợ kiểm soát nếu phát sinh dấu hiệu bất thường.

> **V1**

### BR-347 · A2-Q04.6
Khi tài khoản đã được xác định và người nhận xác nhận tham gia hoặc hoàn tất quy trình xác lập quan hệ hợp lệ.

> **V1**

### BR-348 · A2-Q04.7
Sử dụng lại Membership hiện tại, đối chiếu nội dung lời mời và xử lý riêng các quan hệ, phân công hoặc quyền bổ sung.

> **V1**

Nghiệm thu đề xuất — Nhận CN03 và từ chối CN04 mà không tạo trùng liên kết hay tiết lộ doanh nghiệp khác.

### BR-349 · A2-Q04.8
Phát hiện nội dung trùng lặp, sử dụng lại yêu cầu đang tồn tại hoặc cho phép cập nhật có kiểm soát.

> **V1**

### BR-350 · A2-Q04.9
Khi doanh nghiệp bật tính năng, người đã có tài khoản nghiệp vụ được gửi yêu cầu qua mã hoặc liên kết do doanh nghiệp cấp. Phải phê duyệt và xác nhận cá nhân. QR không tự cấp quyền.

> **Enhance**

### BR-351 · A2-Q04.10
Có, xác minh và liên kết với hồ sơ hiện có, giữ lịch sử nhân sự trước khi cấp tài khoản.

> **V1**

### BR-352 · A2-Q04.11
Cảnh báo trùng lặp, cho người có thẩm quyền xác minh, lựa chọn hồ sơ chính hoặc thực hiện hợp nhất có kiểm soát.

> **V1** · Phát hiện và rà soát trùng · **Enhance** · gộp hồ sơ

### BR-353 · A2-Q04.12
Nhiều đơn vị thuộc doanh nghiệp, theo từng phân công và phạm vi được phép.

> **V1**

### BR-354 · A2-Q04.13
Cho phép xác định đơn vị làm việc chính theo nhu cầu nghiệp vụ, không bắt buộc cho mọi người và không tự động cấp thêm quyền.

> **Enhance**

### BR-355 · A2-Q04.14
Có ngày giờ bắt đầu, kết thúc, lịch hiệu lực và hỗ trợ phân công không xác định thời hạn.

> **V1** · Ngày hiệu lực · **Enhance** · lịch tùy chỉnh

### BR-356 · A2-Q04.15
Hỗ trợ yêu cầu điều động, thời gian, phạm vi công việc, phê duyệt và tự động kết thúc phân công khi hết hạn.

> **Enhance**

Nghiệm thu đề xuất — Điều động ba ngày hết hạn mà không kết thúc phân công dài hạn.

### BR-357 · A2-Q04.16
Kết thúc phân công cũ theo ngày hiệu lực, tạo phân công mới, xử lý quyền liên quan và bảo toàn lịch sử.

> **V1**

### BR-358 · A2-Q04.17
Nhiều chức vụ theo phạm vi và thời gian, hỗ trợ kiểm tra xung đột trách nhiệm.

> **V1**

### BR-359 · A2-Q04.18
Hỗ trợ nhiều nguồn cấp quyền, mỗi nguồn có căn cứ, phạm vi và thời gian hiệu lực riêng.

> **V1**

### BR-360 · A2-Q04.19
Thu hồi quyền phát sinh từ quan hệ đã kết thúc, đánh giá lại những nguồn quyền còn hiệu lực.

> **V1**

Nghiệm thu đề xuất — Kết thúc phân công quản lý vẫn giữ quyền kho được cấp từ nguồn độc lập.

### BR-361 · A2-Q04.20
Chỉ tạo hoặc kích hoạt liên kết truy cập khi có nhu cầu, được cấp quyền và hoàn thành xác nhận phù hợp.

> **V1**

### BR-362 · A2-Q04.21
Phân biệt quyền truy cập qua quan hệ hợp tác A1-Q12 và Membership trực tiếp. Chỉ tạo Membership trực tiếp khi có căn cứ độc lập hoặc nhu cầu phù hợp được phê duyệt.

> **Enhance**

### BR-363 · A2-Q04.22
Quản lý chờ duyệt, chờ hiệu lực, đang hoạt động, tạm đình chỉ có thể kích hoạt lại, hết hạn, đã kết thúc, từ chối và hủy trước hiệu lực. Tách trạng thái liên kết khỏi tài khoản, lời mời, quan hệ lao động và phân công.

> **V1** · Chờ, hoạt động, đình chỉ và kết thúc kể cả hết hạn · **Enhance** · chuyển trạng thái theo lịch

### BR-364 · A2-Q04.23
Hỗ trợ có thời hạn, không xác định thời hạn và phụ thuộc vào hiệu lực của quan hệ làm căn cứ.

> **V1**

### BR-365 · A2-Q04.24
Phát hiện xung đột trước khi hết hạn, yêu cầu xử lý phạm vi và thời hạn còn hợp lệ, không tự mở rộng quyền vượt quá căn cứ hiện có.

> **V1**

### BR-366 · A2-Q04.25
Có, đình chỉ theo quan hệ, phân công, vai trò, đơn vị hoặc phạm vi nghiệp vụ được phép.

> **V1**

### BR-367 · A2-Q04.26
Chỉ đình chỉ trong Organization liên quan, giữ các quan hệ hợp lệ tại doanh nghiệp khác.

> **V1**

### BR-368 · A2-Q04.27
Cấu hình theo lý do đình chỉ và điều kiện khôi phục, kiểm tra lại các nguồn quyền trước khi kích hoạt. Không khôi phục quyền đã hết hạn.

> **V1** · Kiểm tra quyền trước khi mở lại · **Enhance** · tự động khôi phục

Nghiệm thu đề xuất — Chỉ khôi phục quyền tại CN01 sau đình chỉ nếu phân công còn hiệu lực.

### BR-369 · A2-Q04.28
Được gửi yêu cầu rời khỏi doanh nghiệp, hỗ trợ quy trình xác nhận, xử lý trách nhiệm và bàn giao theo loại quan hệ.

> **Enhance**

### BR-370 · A2-Q04.29
Kiểm tra toàn bộ các phụ thuộc có liên quan theo loại vai trò và phạm vi trách nhiệm. Chuyển công việc tồn đọng mà không buộc giữ quyền của người đã nghỉ.

> **V1**

### BR-371 · A2-Q04.30
Thu hồi quyền và vô hiệu hóa các phiên hoặc ngữ cảnh truy cập liên quan đến doanh nghiệp đó, giữ những phiên độc lập còn hợp lệ.

> **V1**

### BR-372 · A2-Q04.31
Chỉ cho phép xóa bản ghi tạo nhầm chưa phát sinh hiệu lực, quyền truy cập hoặc dữ liệu nghiệp vụ, các trường hợp khác kết thúc và lưu lịch sử theo chính sách.

> **V1**

### BR-373 · A2-Q04.32
Sử dụng lại định danh Membership phù hợp, ghi nhận đợt tham gia mới, thực hiện xác nhận và cấp lại quyền theo điều kiện hiện tại.

> **V1**

Nghiệm thu đề xuất — Thu ngân quay lại làm việc không tự nhận lại quyền quản lý cũ.

### BR-374 · A2-Q04.33
Sử dụng Membership đang tồn tại, bổ sung quan hệ lao động và phân công mới sau khi được xác nhận.

> **Enhance**

### BR-375 · A2-Q04.34
Người dùng được xem danh sách của mình. Doanh nghiệp chỉ được xem quan hệ thuộc phạm vi của mình. Trường hợp hỗ trợ hoặc kiểm tra đặc biệt cần quyền hợp lệ và lưu lịch sử.

> **V1**

### BR-376 · A2-Q04.35
Hỗ trợ xem tổng hợp quan hệ tham gia, phân công, quyền hiệu lực, nguồn cấp quyền, thời hạn và lý do có quyền theo phạm vi người xem được phép.

> **Enhance**

Nghiệm thu đề xuất — Người có quyền kiểm tra truy được quyền xem báo cáo về G01.

### BR-377 · A2-Q04.36
Lưu lịch sử thiết lập, xác nhận, phân công, thay đổi phạm vi, cấp quyền, đình chỉ, khôi phục, bàn giao, kết thúc và tái tham gia.

> **V1**

### BR-378 · A2-Q05.1
Xác thực tập trung tại Platform, hỗ trợ Single Sign-On (SSO) giữa các ứng dụng được phép. Kiểm tra riêng quyền từng ứng dụng.

> **V1** · Đăng nhập tập trung và kiểm tra quyền ứng dụng · **Enhance** · SSO xuyên ứng dụng

Quy tắc V1 — Một trang đăng nhập dùng cho ứng dụng doanh nghiệp. Platform Admin đăng nhập riêng.

Nghiệm thu đề xuất — Đăng nhập một lần mở được mọi khu vực làm việc mà người dùng có quyền.

### BR-379 · A2-Q05.2
Hỗ trợ cổng đăng nhập chung, trang đăng nhập riêng từng App và trang đăng nhập White-label.

> **V1** · Cổng chung · **Enhance** · trang đăng nhập riêng theo thương hiệu

Quy tắc V1 — V1 có một trang đăng nhập chung mang tên sản phẩm.

Nghiệm thu đề xuất — Nhân viên của hai doanh nghiệp dùng cùng một địa chỉ.

### BR-380 · A2-Q05.3
Tùy điểm truy cập và phương thức đăng nhập. Có thể xác định Organization trước hoặc sau xác thực.

> **V1**

Nghiệm thu đề xuất — Hà đăng nhập trước, rồi chọn giữa Mây Coffee và Lá Tea.

### BR-381 · A2-Q05.4
Sử dụng định danh nghiệp vụ tập trung, hỗ trợ SSO có kiểm soát và xác thực lại khi chính sách yêu cầu. Tách định danh khách hàng.

> **Enhance**

### BR-382 · A2-Q05.5
Có cổng quản trị riêng, tài khoản đặc quyền riêng, chính sách xác thực và phiên độc lập.

> **V1**

Nghiệm thu đề xuất — Phiên nghiệp vụ không tự mở cổng quản trị đặc quyền.

### BR-383 · A2-Q05.6
Hỗ trợ nhiều phương thức xác thực tùy loại tài khoản, ứng dụng và chính sách được phép. Hỗ trợ mật khẩu, OTP, liên kết email, mã nhân viên kèm PIN cá nhân, passkey, xác nhận QR, nhà cung cấp đã liên kết và SSO doanh nghiệp.

> **V1** · Mật khẩu và MFA bắt buộc theo chính sách · **Enhance** · phương thức đăng nhập khác

Quy tắc V1 — V1 đăng nhập bằng mật khẩu, thêm MFA khi quyền yêu cầu.

Nghiệm thu đề xuất — Trang đăng nhập không có liên kết qua email và không có PIN.

### BR-384 · A2-Q05.7
Chỉ những định danh đã xác minh và được bật mục đích Login mới được sử dụng.

> **V1**

Nghiệm thu đề xuất — Email liên hệ đã xác minh nhưng chưa bật đăng nhập không được dùng đăng nhập.

### BR-385 · A2-Q05.8
Dùng một ô chung cho username, email hoặc số điện thoại, xử lý định dạng theo quy tắc rõ ràng.

> **V1**

Nghiệm thu đề xuất — "Ha.Nguyen" và "ha.nguyen" tìm ra cùng một tài khoản.

### BR-386 · A2-Q05.9
Không cho phép username có định dạng dễ nhầm với email hoặc số điện thoại đăng nhập.

> **V1**

Nghiệm thu đề xuất — Tên đăng nhập "0912345678" bị từ chối, và "ha@moc" cũng vậy.

### BR-387 · A2-Q05.10
Hỗ trợ OTP, Passkey, Magic Link hoặc phương thức không mật khẩu khác theo chính sách cho phép.

> **Enhance**

### BR-388 · A2-Q05.11
Không bắt buộc nếu tài khoản có phương thức xác thực thay thế và khôi phục phù hợp với chính sách. Vẫn bắt buộc số điện thoại cá nhân.

> **Enhance**

### BR-389 · A2-Q05.12
Hỗ trợ thông qua cơ chế xác thực của thiết bị và hệ điều hành, kết hợp phương thức xác thực phù hợp.

> **Enhance**

### BR-390 · A2-Q05.13
Hỗ trợ các nhà cung cấp được nền tảng cho phép và đã liên kết hợp lệ với tài khoản.

> **Enhance**

### BR-391 · A2-Q05.14
Cho phép tiếp tục quy trình kích hoạt nếu có lời mời hợp lệ. Nếu không có lời mời thì không tạo tài khoản.

> **Enhance**

### BR-392 · A2-Q05.15
Yêu cầu đăng nhập hoặc xác minh quyền sở hữu tài khoản hiện tại trước khi liên kết.

> **Enhance**

### BR-393 · A2-Q05.16
Hỗ trợ Enterprise SSO cho doanh nghiệp, cấu hình nhà cung cấp định danh, phạm vi và chính sách truy cập.

> **Enhance**

### BR-394 · A2-Q05.17
Ngừng phương thức xác thực và quyền phụ thuộc vào doanh nghiệp đó, giữ những quan hệ và phương thức độc lập còn hợp lệ.

> **Enhance**

Nghiệm thu đề xuất — Ngừng SSO tại A vẫn giữ quyền độc lập tại B.

### BR-395 · A2-Q05.18
Tự động vào Organization đó nếu đủ điều kiện, kiểm tra quyền trước khi mở ứng dụng.

> **V1**

Nghiệm thu đề xuất — Nam chỉ thuộc Mây Coffee nên không bao giờ thấy màn hình chọn doanh nghiệp.

### BR-396 · A2-Q05.19
Hỗ trợ lựa chọn Organization, ghi nhớ lựa chọn gần nhất hoặc mặc định theo cấu hình và ngữ cảnh đăng nhập.

> **V1**

Nghiệm thu đề xuất — Lần trước Hà làm việc ở Lá Tea. Lần đăng nhập sau mở Lá Tea, và Hà có thể chuyển.

### BR-397 · A2-Q05.20
Cho phép truy cập khu vực cá nhân giới hạn, quản lý hồ sơ, bảo mật và các yêu cầu tham gia được phép.

> **V1**

Nghiệm thu đề xuất — Quan hệ cuối cùng của Hà đã kết thúc. Hà vẫn đăng nhập, đổi mật khẩu được và không thấy dữ liệu kinh doanh nào.

### BR-398 · A2-Q05.21
Ghi nhớ đích truy cập hợp lệ, xác thực người dùng và kiểm tra Organization, quyền, trạng thái tài nguyên trước khi mở.

> **V1**

Nghiệm thu đề xuất — Từ chối liên kết duyệt ca đã mất quyền và không mở nhầm doanh nghiệp khác.

### BR-399 · A2-Q05.22
Từ chối truy cập, thông báo phù hợp và cho phép chọn ứng dụng hoặc doanh nghiệp khác mà người dùng có quyền.

> **V1**

Nghiệm thu đề xuất — Hà mở liên kết đến khu vực tài chính khi không có quyền. Thông báo hiện ra kèm lối về khu vực bán hàng.

### BR-400 · A2-Q05.23
Tùy ứng dụng, nhiệm vụ, thiết bị, phạm vi quyền và số lượng chi nhánh hợp lệ.

> **V1**

### BR-401 · A2-Q05.24
Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### BR-402 · A2-Q05.25
Cho phép khi đã xác định Organization và hoàn thành phương thức xác thực phù hợp.

> **Enhance**

### BR-403 · A2-Q05.26
Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### BR-404 · A2-Q05.27
Cấu hình theo loại đơn, quyền tiếp quản, ca làm việc và quy trình bàn giao, giữ lịch sử người tạo và người tiếp tục xử lý.

> **Enhance**

### BR-405 · A2-Q05.28
Hai nghiệp vụ độc lập nhưng có thể cấu hình hướng dẫn hoặc đề nghị mở ca sau khi đăng nhập.

> **Enhance**

### BR-406 · A2-Q05.29
Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### BR-407 · A2-Q05.30
Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### BR-408 · A2-Q05.31
Hủy hiệu lực phê duyệt nếu nội dung quan trọng đã thay đổi, yêu cầu xác nhận lại.

> **Enhance**

Nghiệm thu đề xuất — Lan duyệt 150.000 đồng cho DH-1024. Đổi thành 250.000 đồng phải duyệt lại. Nam vẫn là người thao tác.

### BR-409 · A2-Q05.32
Nhân viên có quyền đăng nhập, chọn chế độ Kiosk. Hệ thống chuyển sang môi trường phục vụ khách có phạm vi giới hạn. Nhân viên xác thực lại khi trở về quản trị.

> **Enhance**

### BR-410 · A2-Q05.33
Không, phân biệt người mở chế độ Kiosk, thiết bị tiếp nhận, khách đặt hàng và người xử lý đơn nếu có.

> **Enhance**

### BR-411 · A2-Q05.34
Nhân viên có quyền mở chế độ màn hình bếp giới hạn, yêu cầu nhận diện cá nhân đối với các hành động cần truy vết.

> **Enhance**

### BR-412 · A2-Q05.35
Được mở hoặc liên kết từ phiên nhân viên đã xác thực, chỉ hiển thị dữ liệu được phép và không cung cấp quyền quản trị.

> **Enhance**

### BR-413 · A2-Q05.36
Thiết bị nhận lệnh từ ứng dụng hoặc thành phần kết nối được phép, hoạt động trong phạm vi nghiệp vụ đã xác thực và không có tài khoản người dùng riêng.

> **Enhance**

### BR-414 · A2-Q05.37
Hỗ trợ bàn giao cho nhân viên có quyền, giới hạn thời gian chuyển tiếp và dừng chế độ hoạt động khi không còn căn cứ hợp lệ.

> **Enhance**

Nghiệm thu đề xuất — Khách tại kiosk không thể mở chức năng nhân viên. Máy in không cần đăng nhập riêng.

### BR-415 · A2-Q05.38
Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### BR-416 · A2-Q05.39
Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### BR-417 · A2-Q05.40
Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### BR-418 · A2-Q05.41
Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### BR-419 · A2-Q05.42
Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### BR-420 · A2-Q05.43
Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### BR-421 · A2-Q05.44
Hiển thị thông báo chung phù hợp trước khi xác minh được danh tính, tránh tiết lộ sự tồn tại của tài khoản.

> **V1**

Nghiệm thu đề xuất — Tên đăng nhập không tồn tại và mật khẩu sai cho cùng một thông báo trong thời gian gần như nhau.

### BR-422 · A2-Q05.45
Áp dụng giới hạn thử lại, thời gian chờ, xác minh bổ sung hoặc đình chỉ tạm thời theo mức độ rủi ro.

> **V1**

Nghiệm thu đề xuất — Nhập sai mật khẩu nhiều lần cho một tài khoản làm chậm các lần thử sau. Chủ tài khoản vẫn khôi phục được.

### BR-423 · A2-Q05.46
Đánh giá tình huống và áp dụng biện pháp phù hợp như thông báo, xác thực bổ sung, hạn chế truy cập hoặc đình chỉ tạm thời.

> **V1** · Cảnh báo và xác minh truy cập đáng ngờ · **Enhance** · đánh giá rủi ro thích ứng

Quy tắc V1 — V1 báo cho người dùng khi có đăng nhập từ thiết bị mới. Nhập sai nhiều lần thì phải chờ.

Nghiệm thu đề xuất — Hà đăng nhập trên điện thoại mới và nhận được thông báo.

### BR-424 · A2-Q05.47
Cấu hình xác thực bổ sung theo nghiệp vụ, giá trị giao dịch, vai trò và mức độ rủi ro.

> **V1** · Xác minh thao tác nhạy cảm · **Enhance** · tùy chỉnh ngưỡng

Quy tắc V1 — V1 dùng danh sách cố định tại BR-512 và BR-813.

Nghiệm thu đề xuất — Đổi email đăng nhập phải xác minh, còn đổi tên hiển thị thì không.

### BR-425 · A2-Q05.48
Hỗ trợ thông báo theo chính sách bảo mật, loại tài khoản và mức độ rủi ro. Các trường hợp bắt buộc không được tự ý tắt.

> **V1** · Cảnh báo bảo mật bắt buộc · **Enhance** · tùy chỉnh thông báo

Quy tắc V1 — V1 gửi các thông báo bảo mật cố định. Không ai tắt được.

Nghiệm thu đề xuất — Phần thiết lập không có nút tắt thông báo đổi mật khẩu.

### BR-426 · A2-Q05.49
Ghi kết quả xác thực để kiểm tra và xử lý sự cố. Loại mật khẩu, PIN, OTP và bí mật xác thực khỏi nhật ký.

> **V1**

Nghiệm thu đề xuất — Ghi nhận lần đăng nhập thất bại mà không lưu mật khẩu đã nhập.

### BR-427 · A2-Q02.35
Mã hóa toàn bộ thông tin người dùng khi lưu trong cơ sở dữ liệu của mọi ứng dụng, bao gồm quản trị viên, nhân viên và khách hàng. Đặc biệt bảo vệ số điện thoại, email, số căn cước công dân (CCCD) và bản chụp giấy tờ nếu có lưu. Áp dụng cùng yêu cầu với dữ liệu lịch sử và bản sao.

> **V1**

Nghiệm thu đề xuất — Kiểm tra bản xuất cơ sở dữ liệu và bản sao lưu không chứa giá trị hồ sơ thử nghiệm ở dạng rõ, kể cả điện thoại, email và CCCD. Tra cứu đúng quyền, đăng nhập và phát hiện trùng vẫn hoạt động. Người thiếu quyền không thể lấy giá trị gốc.

### BR-428 · A2-Q06.1
Platform quy định mức bảo mật tối thiểu, Organization được phép thiết lập điều kiện nghiêm ngặt hơn.

> **V1** · Áp dụng chính sách Platform · **Enhance** · tùy chỉnh theo doanh nghiệp

Quy tắc V1 — Quy định của nền tảng giống nhau cho mọi doanh nghiệp.

Nghiệm thu đề xuất — Mây Coffee không có thiết lập nào làm lỏng hay chặt hơn quy định mật khẩu.

### BR-429 · A2-Q06.2
Một mật khẩu chung cho tài khoản Platform nếu có sử dụng mật khẩu. Tài khoản đặc quyền Platform Admin vẫn độc lập.

> **V1**

Nghiệm thu đề xuất — Hà dùng một mật khẩu cho Mây Coffee và Lá Tea.

### BR-430 · A2-Q06.3
15 ký tự khi mật khẩu là yếu tố xác thực duy nhất, cho phép tối thiểu 8 ký tự nếu luôn đi kèm MFA. Hỗ trợ độ dài ít nhất 64 ký tự, khoảng trắng và Unicode.

> **V1**

Nghiệm thu đề xuất — Khi không có MFA, mật khẩu 14 ký tự bị từ chối và "ba con meo uong tra" được chấp nhận.

### BR-431 · A2-Q06.4
Không bắt buộc. Ưu tiên độ dài, kiểm tra mật khẩu yếu, phổ biến hoặc đã bị lộ.

> **V1**

Nghiệm thu đề xuất — "123456789012345" bị từ chối vì quá phổ biến. Không bắt buộc có ký hiệu hay chữ hoa.

### BR-432 · A2-Q06.5
Khi có dấu hiệu lộ mật khẩu, sự cố bảo mật hoặc yêu cầu khắc phục hợp lệ. Không ép đổi định kỳ.

> **V1**

Nghiệm thu đề xuất — Mật khẩu đã dùng một năm vẫn hợp lệ. Khi nghi bị lộ, lần đăng nhập sau bắt buộc đổi.

### BR-433 · A2-Q06.6
Cho phép, kết hợp chính sách bảo vệ thông tin trên thiết bị dùng chung.

> **V1**

Nghiệm thu đề xuất — Có thể dán và hiện mật khẩu. Rời trang thì mật khẩu được ẩn và xóa khỏi ô nhập.

### BR-434 · A2-Q06.7
Chỉ được khởi tạo quy trình đặt lại mật khẩu trong phạm vi được phép. Người dùng tự thiết lập mật khẩu.

> **V1**

Nghiệm thu đề xuất — Lan bắt đầu việc đặt lại cho Hà. Hà nhận mã và tự đặt mật khẩu, còn Lan không thấy cả hai.

### BR-435 · A2-Q06.8
Khi chủ động đổi mật khẩu, cho phép thu hồi phiên khác. Khi đặt lại do quên, thu hồi phiên cũ. Khi nghi bị chiếm tài khoản, thu hồi mọi phiên và yêu cầu xác thực lại.

> **V1**

Nghiệm thu đề xuất — Hà đặt lại mật khẩu đã quên trên điện thoại. Phiên trên laptop kết thúc.

### BR-436 · A2-Q06.9
Hỗ trợ PIN cá nhân trên ứng dụng trực tuyến đủ điều kiện cho kiểm kho, bếp và phục vụ tại bàn.

> **Enhance**

### BR-437 · A2-Q06.10
Một PIN cá nhân cho từng Organization, dùng tại các chi nhánh được phân công hợp lệ.

> **Enhance**

### BR-438 · A2-Q06.11
Tối thiểu 6 chữ số, cho phép cấu hình dài hơn và loại bỏ PIN quá dễ đoán.

> **Enhance**

### BR-439 · A2-Q06.12
Cho phép trùng khi hệ thống đã xác định riêng danh tính nhân viên trước khi kiểm tra PIN.

> **Enhance**

### BR-440 · A2-Q06.13
Đăng nhập nghiệp vụ đủ điều kiện, mở khóa, chuyển nhân viên và xác nhận thao tác theo chính sách. Có thể yêu cầu xác thực mạnh hơn với thao tác nhạy cảm.

> **Enhance**

### BR-441 · A2-Q06.14
Chỉ được yêu cầu đặt lại hoặc thu hồi PIN. Nhân viên tự thiết lập PIN mới.

> **Enhance**

### BR-442 · A2-Q06.15
Giới hạn số lần thử, tăng thời gian chờ, tạm khóa phương thức PIN và yêu cầu xác thực mạnh hơn khi cần. Đánh giá phạm vi trước khi ảnh hưởng doanh nghiệp khác.

> **Enhance**

### BR-443 · A2-Q06.16
Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### BR-444 · A2-Q06.17
Bắt buộc với Platform Admin, Organization Admin, người quản trị phân quyền và quyền tài chính nhạy cảm. Áp dụng theo quyền truy cập dữ liệu HR, nhiệm vụ quản lý, thiết bị và rủi ro thu ngân, chính sách phục vụ và pha chế. Khách hàng tùy chọn hoặc theo rủi ro. BR-508 định nghĩa quyền nhạy cảm (BR-520).

> **V1** · Bắt buộc MFA cho quyền đặc biệt và nhạy cảm · **Enhance** · thêm cấu hình theo vai trò

Quy tắc V1 — V1 bắt buộc MFA với Platform Admin, Organization Admin và mọi quyền nhạy cảm tại BR-508.

Nghiệm thu đề xuất — Lan được cấp quyền duyệt hoàn tiền và phải thiết lập MFA trước khi dùng.

### BR-445 · A2-Q06.18
Phân loại theo mức bảo mật và điều kiện dùng. Hỗ trợ TOTP, passkey có xác minh người dùng, khóa bảo mật, xác nhận giao dịch qua thông báo và SMS OTP giới hạn theo rủi ro. Chỉ công nhận MFA khi các yếu tố độc lập. Mã khôi phục dùng để lấy lại quyền truy cập.

> **V1** · Passkey xác minh người dùng hoặc khóa bảo mật cho Platform Admin, TOTP kèm mật khẩu cho người đủ điều kiện · **Enhance** · thêm push và SMS

Quy tắc V1 — Nhân sự nền tảng dùng passkey hoặc khóa bảo mật. Người dùng nghiệp vụ dùng mật khẩu và ứng dụng TOTP. V1 không dùng thông báo đẩy hay SMS làm yếu tố thứ hai.

Nghiệm thu đề xuất — Người dùng nghiệp vụ không chọn được SMS làm yếu tố thứ hai.

### BR-446 · A2-Q06.19
Bắt buộc phương thức chống lừa đảo đăng nhập, chẳng hạn passkey có xác minh người dùng hoặc khóa bảo mật phù hợp.

> **V1**

Nghiệm thu đề xuất — Platform Admin chỉ có mật khẩu và mã TOTP bị từ chối.

### BR-447 · A2-Q06.20
Hỗ trợ nhiều phương thức, có phương thức chính, dự phòng và giới hạn theo chính sách.

> **Enhance**

### BR-448 · A2-Q06.21
Được tăng mức bảo mật trong phạm vi doanh nghiệp, phải đảm bảo mức tối thiểu của Platform.

> **Enhance**

### BR-449 · A2-Q06.22
Đánh giá mức xác thực hiện tại và yêu cầu xác thực bổ sung nếu chưa đáp ứng chính sách đích.

> **V1**

Nghiệm thu đề xuất — Phiên chưa có MFA mở phần quản lý vai trò. Người dùng phải xác minh trước khi trang mở ra.

### BR-450 · A2-Q06.23
Cấu hình theo nghiệp vụ, quyền, giá trị giao dịch và rủi ro. Bao gồm đổi định danh đăng nhập, MFA, quyền quản trị, xem CCCD đầy đủ, xuất dữ liệu cá nhân, đổi tài khoản nhận tiền, hoàn tiền lớn, điều chỉnh doanh thu, tồn kho, công nợ, bảo mật hoặc quản trị có ảnh hưởng lớn. BR-813 liệt kê các việc duyệt không cần xác minh riêng.

> **V1** · Xác thực tăng cường cho thao tác nhạy cảm · **Enhance** · tùy chỉnh ngưỡng

Quy tắc V1 — V1 dùng danh sách cố định tại BR-512, BR-702 và BR-813.

Nghiệm thu đề xuất — Không màn hình nào cho đặt ngưỡng xác minh.

### BR-451 · A2-Q06.24
Sử dụng phương thức dự phòng, mã khôi phục hoặc quy trình xác minh danh tính có kiểm soát (BR-626).

> **V1** · Mã khôi phục dùng một lần và khôi phục có kiểm soát · **Enhance** · thêm phương thức dự phòng

Quy tắc V1 — V1 có mã khôi phục và khôi phục có hỗ trợ (BR-626).

Nghiệm thu đề xuất — Hà mất điện thoại và đăng nhập bằng mã khôi phục.

### BR-452 · A2-Q06.25
Nhiều mã dùng một lần, hiển thị khi cấp và vô hiệu hóa mã cũ khi tạo lại.

> **V1**

Nghiệm thu đề xuất — Từ chối mã đã dùng và mã chưa dùng thuộc bộ đã thay thế.

### BR-453 · A2-Q06.26
Chỉ được hỗ trợ quy trình khôi phục trong phạm vi thẩm quyền, không trực tiếp vô hiệu hóa yếu tố xác thực cá nhân toàn Platform.

> **V1**

Nghiệm thu đề xuất — Lan yêu cầu hỗ trợ được cho Hà nhưng không có nút nào để gỡ MFA của Hà.

### BR-454 · A2-Q06.27
Xác thực lại bằng phương thức đủ mạnh hoặc hoàn thành quy trình khôi phục, gửi thông báo và ghi nhận lịch sử.

> **V1**

Nghiệm thu đề xuất — Hà thay ứng dụng TOTP sau khi xác minh. Hà nhận thông báo qua email.

### BR-455 · A2-Q06.28
Ghi nhận thành công, thất bại, khôi phục, thu hồi và thay đổi chính sách. Loại bỏ mật khẩu, PIN, OTP, mã khôi phục và bí mật xác thực. Mã hóa thông tin cá nhân theo BR-427.

> **V1**

Nghiệm thu đề xuất — Nhật ký cho biết một mã khôi phục đã được dùng, nhưng không ghi mã.

### BR-456 · A2-Q07.1
Cho phép nhiều phiên đồng thời, chưa cấu hình giới hạn số phiên theo doanh nghiệp.

> **V1** · Nhiều phiên đồng thời · **Enhance** · Tùy chỉnh số phiên tối đa

Nghiệm thu đề xuất — Đăng nhập trên điện thoại vẫn giữ phiên trên laptop.

### BR-457 · A2-Q07.2
Chuyển tất cả tab dùng chung phiên trình duyệt. Cảnh báo nếu đang nhập liệu. Tab cũ phải tải lại và kiểm tra quyền trước khi thao tác. Máy chủ kiểm tra phạm vi doanh nghiệp với từng yêu cầu và chặn gửi nhầm dữ liệu giữa các doanh nghiệp.

> **V1** · Một doanh nghiệp cho các tab cùng phiên · **Enhance** · Mỗi tab chọn doanh nghiệp độc lập

Nghiệm thu đề xuất — Hà sửa hồ sơ nhân viên Mây Coffee. Đổi sang Lá Tea ở tab khác không được chuyển nội dung đang sửa sang Lá Tea.

### BR-458 · A2-Q07.3
Áp dụng hạn không hoạt động và hạn tối đa theo quyền đang sử dụng. Tải lại dữ liệu tự động không tính là thao tác. Yêu cầu xác thực bổ sung khi cần nếu chuyển sang phạm vi nhạy cảm hơn. BR-508 định nghĩa quyền HR và tài chính nhạy cảm (BR-520).

> **V1** · Mặc định của Platform theo quyền thực tế · **Enhance** · Thời hạn riêng theo doanh nghiệp

| Quyền đang sử dụng | Không hoạt động | Tối đa |
|---|---:|---:|
| Platform Admin | 5 phút | 4 giờ |
| Organization Admin | 15 phút | 8 giờ |
| HR hoặc tài chính có quyền nhạy cảm | 15 phút | 8 giờ |
| Quản lý chi nhánh | 30 phút | 12 giờ |
| Nhân viên thông thường | 30 phút | 12 giờ |

Nghiệm thu đề xuất — Tự tải dữ liệu không gia hạn phiên đang không hoạt động. Thao tác liên tục không vượt được hạn tối đa.

### BR-459 · A2-Q07.4
Cảnh báo trước khi hết hạn. Hoạt động chỉ gia hạn thời gian không thao tác. Khi hết hạn phải xác thực lại và kiểm tra quyền trước khi quay lại màn hình cũ. Chỉ giữ nội dung chưa lưu trong bộ nhớ tạm của màn hình khi an toàn. Chỉ khôi phục cho đúng người dùng, đúng doanh nghiệp và còn đủ quyền.

> **V1** · Cảnh báo và quay lại an toàn sau xác thực · **Enhance** · Tự khôi phục bản nháp xuyên thiết bị

Nghiệm thu đề xuất — Người khác đăng nhập sau khi hết phiên không thấy biểu mẫu của người trước.

### BR-460 · A2-Q07.5
Kết thúc phiên hiện tại hoặc thu hồi tất cả phiên của tài khoản kể cả phiên hiện tại. Giữ quy tắc đổi và đặt lại mật khẩu tại BR-435.

> **V1** · Phiên hiện tại hoặc mọi phiên · **Enhance** · Danh sách thiết bị và thu hồi riêng từng phiên từ xa

Nghiệm thu đề xuất — Đăng xuất trên laptop vẫn giữ phiên điện thoại. Đăng xuất mọi nơi kết thúc cả hai.

### BR-461 · A2-Q07.6
Thu hồi ngay quyền bị ảnh hưởng trên mọi phiên. Máy chủ từ chối ngay yêu cầu tiếp theo thiếu quyền. Giữ các nguồn quyền độc lập. Kiểm tra lại phạm vi chi nhánh và điều kiện trước khi dùng quyền mới. Khóa tài khoản toàn Platform sẽ thu hồi mọi phiên của tài khoản đó.

> **V1** · Máy chủ chặn ngay từ yêu cầu tiếp theo · **Enhance** · Cập nhật màn hình và thông báo thu hồi theo thời gian thực

Nghiệm thu đề xuất — Nghỉ việc tại Mây Coffee làm mất quyền phát sinh từ việc làm ở đó. Quyền độc lập tại Lá Tea vẫn còn.

### BR-462 · A2-Q07.7
Thông báo mất kết nối và chặn thao tác cần máy chủ. Khi có mạng, kiểm tra phiên, quyền và kết quả trên máy chủ trước khi thử lại yêu cầu chưa rõ trạng thái. Hiển thị bản ghi đã tạo. Chỉ cho gửi lại an toàn sau khi xác nhận chưa tạo. Không xếp hàng giao dịch ngoại tuyến. BR-676 áp dụng quy tắc này cho bán hàng.

> **V1**

Nghiệm thu đề xuất — Nếu mất phản hồi khi yêu cầu cấp 10 kg cà phê, tìm lại phiếu đã tạo mà không phát sinh phiếu trùng.

### BR-463 · A2-Q07.8
Ghi đăng nhập thành công và thất bại, tạo phiên, xác thực lại, đăng xuất hiện tại và toàn bộ, hết hạn, thu hồi phiên hoặc quyền, chuyển doanh nghiệp và sự kiện bảo mật bất thường. Mã hóa thông tin người dùng theo BR-427. Loại mật khẩu, PIN, OTP và bí mật phiên có thể dùng lại.

> **V1** · Lịch sử sự kiện bảo mật · **Enhance** · Phân tích hành vi, cảnh báo vị trí và đánh giá rủi ro thiết bị nâng cao

Nghiệm thu đề xuất — Người kiểm tra truy vết được lần đăng xuất toàn bộ mà không lấy được thông tin để dùng lại phiên.

### BR-464 · A3-Q01.1
Owner và Organization Admin độc lập. Một người có thể giữ cả hai tư cách. Chỉ sở hữu doanh nghiệp không tự cấp quyền truy cập.

> **V1**

Nghiệm thu đề xuất — Chủ doanh nghiệp chưa được cấp vai trò quản trị không được sửa chủ thể pháp lý.

### BR-465 · A3-Q01.2
Platform Admin tạo Organization Admin đầu tiên. Doanh nghiệp có thể bổ nhiệm thêm. Khuyến khích có người dự phòng nhưng không bắt buộc.

> **V1**

Nghiệm thu đề xuất — Quán nhỏ có thể bắt đầu với một quản trị viên đang hoạt động.

### BR-466 · A3-Q01.3
Mọi Organization Admin đang hoạt động đều có thể bổ nhiệm thành viên cùng doanh nghiệp sau khi xác thực lại. Kiểm tra MFA bắt buộc và điều kiện trước khi kích hoạt. Thông báo và ghi nhật ký thay đổi.

> **V1** · Xác thực lại · **Enhance** · duyệt hai người

Nghiệm thu đề xuất — Người kế nhiệm chưa đủ điều kiện MFA không được quản trị doanh nghiệp.

### BR-467 · A3-Q01.4
Chặn việc rời hoặc gỡ quyền thông thường cho đến khi người thay thế đã kích hoạt và đủ điều kiện. Chỉ gửi lời mời là chưa đủ.

> **V1**

Nghiệm thu đề xuất — Lan chỉ hoàn tất bàn giao sau khi Nam kích hoạt và đáp ứng điều kiện bảo mật.

### BR-468 · A3-Q01.5
Cho phép khóa khẩn cấp ngay cả với quản trị viên cuối cùng. Hỗ trợ khôi phục ngoại lệ qua Platform sau khi xác minh thẩm quyền và ghi nhật ký. Quy trình này không cho phép Platform Admin tạo tài khoản nhân viên thường. BR-526 ghi nhận người cần xác minh và BR-622 quy định các bước.

> **V1**

Nghiệm thu đề xuất — Khóa tài khoản bị chiếm ngay khi chưa có người thay thế và xác minh người kế nhiệm riêng.

### BR-469 · A3-Q01.6
Gán vai trò do Platform định nghĩa kèm phạm vi rõ ràng cho thành viên doanh nghiệp. Dùng quyền tiêu chuẩn. Hoãn vai trò tự tạo, sao chép, ngoại lệ cá nhân, kế thừa phức tạp, tự động hóa, mẫu theo ngành và sao chép giữa doanh nghiệp.

> **V1** · Vai trò có sẵn theo phạm vi · **Enhance** · vai trò tùy chỉnh và ngoại lệ cá nhân

Nghiệm thu đề xuất — Hai phân công HR có thể dùng cùng vai trò với phạm vi chi nhánh khác nhau.

### BR-470 · A3-Q01.7
Gán vai trò riêng với chức danh. Đổi chức danh không tự cấp thêm quyền. Đánh giá lại quyền phụ thuộc phân công cũ.

> **V1** · Gán vai trò riêng · **Enhance** · gợi ý theo chức danh

Nghiệm thu đề xuất — Đổi chức danh nhân viên thành quản lý không tự cấp quyền quản lý.

### BR-471 · A3-Q01.8
Xét từng lần gán còn hiệu lực với phạm vi riêng trong doanh nghiệp đang chọn. Chỉ kết hợp quyền hợp lệ cho đúng thao tác và tài nguyên. Không ghép quyền của vai trò này với phạm vi của vai trò khác.

> **V1** · Nhiều vai trò đúng phạm vi · **Enhance** · xem trước quyền thực tế

Nghiệm thu đề xuất — HR tại CN01 kiêm quản lý kho K02 thuộc CN02 không có quyền HR tại CN02 từ hai phân công này.

### BR-472 · A3-Q01.9
Hiển thị và cho vào ứng dụng khi có ít nhất một chức năng dùng được trong ngữ cảnh hiện tại. Kiểm tra thao tác và phạm vi dữ liệu ở từng yêu cầu, kể cả liên kết trực tiếp và API.

> **V1**

Nghiệm thu đề xuất — Quyền vào HR chưa đủ để xuất danh sách nhân viên hoặc xem CCCD đầy đủ.

### BR-473 · A3-Q02.1
Organization Admin quản lý cấu hình, cơ cấu doanh nghiệp, tài khoản, gán vai trò và bảo mật. Nghiệp vụ khác cần gán thêm vai trò. Không tự cấp quyền xem lương, CCCD đầy đủ hoặc mọi báo cáo.

> **V1**

Nghiệm thu đề xuất — Quản trị viên chưa có quyền báo cáo không được mở mọi báo cáo.

### BR-474 · A3-Q02.2
Tách Brand Admin và Branch Manager. Brand Admin quản lý thương hiệu được giao, cần ủy quyền rõ ràng để tạo chi nhánh và quản lý địa điểm. Branch Manager vận hành chi nhánh được giao và có thể yêu cầu cấp hàng. Sau khởi tạo chỉ Organization Admin được tạo thương hiệu mới.

> **V1** · Vai trò thương hiệu và chi nhánh · **Enhance** · Regional Manager

Nghiệm thu đề xuất — Quản lý được giao CN01 và CN02 không được quản lý CN05.

### BR-475 · A3-Q02.3
HR quản lý hồ sơ và phân công nhân viên. BR-542 quy định ai sửa hồ sơ của người làm ở nhiều đơn vị. Khởi tạo tài khoản, gửi và gửi lại lời mời cần ủy quyền rõ ràng trong phạm vi được giao. HR không được tự cấp quyền quản trị.

> **V1** · HR kèm ủy quyền đúng phạm vi · **Enhance** · HR Manager và Payroll Officer

Nghiệm thu đề xuất — HR chỉ được ủy quyền ở CN01 không thể mời nhân viên CN02.

### BR-476 · A3-Q02.4
Tách Warehouse Manager và Inventory Staff. Quản lý kho xử lý yêu cầu cấp hàng và vận hành kho được giao. Nhân viên kho ghi nhận nhập, xuất và kiểm đếm tại kho được giao. Ghi nhận chênh lệch không tự cấp quyền duyệt.

> **V1** · Quản lý và nhân viên kho · **Enhance** · vai trò mua hàng, kiểm kê và duyệt chuyên biệt

Nghiệm thu đề xuất — Xuất 10 kg nhưng nhận 9 kg thì người nhận ghi thực nhận 9 kg và báo thiếu 1 kg, không tự duyệt điều chỉnh.

### BR-477 · A3-Q02.5
Gán riêng Product Manager để quản lý danh mục, sản phẩm, biến thể, topping, combo và menu. BR-524 bổ sung nguyên liệu và đơn vị tính dùng chung ở phạm vi doanh nghiệp. Quyền duyệt giá, xem giá vốn và công thức cần chốt riêng tại module liên quan. BR-741 quy định về công thức.

> **V1** · Product Manager · **Enhance** · vai trò riêng cho giá, menu và công thức

Nghiệm thu đề xuất — Cập nhật menu không mặc nhiên cho xem giá nhập nguyên liệu.

### BR-478 · A3-Q02.6
Tách Accountant phụ trách thu chi, công nợ và đối soát với Report Viewer xem báo cáo tổng hợp được phép. Quyền xem không tự cấp quyền xuất hoặc xem dữ liệu cá nhân chi tiết. Tạo khoản chi không tự cấp quyền duyệt.

> **V1** · Kế toán và báo cáo · **Enhance** · Finance Manager và vai trò riêng theo báo cáo

Nghiệm thu đề xuất — Chủ doanh nghiệp chỉ có quyền xem báo cáo không thể lập phiếu chi.

### BR-479 · A3-Q02.7
Cho phép tự phục vụ giới hạn khi tư cách thành viên đang hoạt động và quan hệ lao động còn hiệu lực. Chỉ truy cập dữ liệu cá nhân của chính mình trong phạm vi được phép, không cần vai trò Employee riêng. Chấm công, lương và nghỉ phép vẫn chờ chốt ở nhóm nhân sự.

> **V1**

Nghiệm thu đề xuất — Nhân viên đủ điều kiện được dùng chức năng cá nhân đã bật mà không có quyền HR.

### BR-480 · A3-Q02.8
Chỉ cho gán khi có ít nhất một chức năng sử dụng được trong phạm vi dự kiến. Vai trò trong danh mục không kích hoạt module chưa triển khai.

> **V1**

Nghiệm thu đề xuất — Chặn gán Accountant khi chưa có chức năng kế toán nào dùng được.

### BR-481 · A3-Q03.1
Xác định quyền theo tài nguyên và hành động, dùng chung giữa ứng dụng, màn hình và API. Tên kỹ thuật chỉ là minh họa.

> **V1**

Nghiệm thu đề xuất — Quyền employee.view không cho phép gọi employee.update qua API.

### BR-482 · A3-Q03.2
Kiểm tra riêng từng quyền và áp dụng ràng buộc vòng đời, nghiệp vụ ngay cả khi có quyền.

> **V1**

Nghiệm thu đề xuất — Thương hiệu đã có giao dịch phải lưu trữ thay vì xóa vĩnh viễn.

### BR-483 · A3-Q03.3
Chỉ tạo quyền phù hợp với tài nguyên. Tách xem, tạo, sửa, xóa, lưu trữ, duyệt, từ chối, hủy và xuất dữ liệu. Chốt hành động chuyên biệt tại module tương ứng.

> **V1** · Tách hành động · **Enhance** · tùy chỉnh ngưỡng và cấp duyệt

Nghiệm thu đề xuất — Xem báo cáo không cho phép xuất. Sửa yêu cầu không cho phép duyệt.

### BR-484 · A3-Q03.4
Áp dụng phân công theo thương hiệu cho dữ liệu phù hợp của chi nhánh hiện tại và mới thuộc thương hiệu đó trong giới hạn vai trò. Muốn giới hạn ở một số chi nhánh cố định thì gán theo chi nhánh. Không suy ra quyền vận hành kho từ quyền thương hiệu hoặc chi nhánh.

> **V1** · Kế thừa theo thương hiệu · **Enhance** · ngoại lệ tùy chỉnh

Nghiệm thu đề xuất — HR của thương hiệu A bao gồm CN04 mới. HR chỉ được gán CN01 và CN02 không thể truy cập CN04.

### BR-485 · A3-Q03.5
Chi nhánh xem yêu cầu cấp hàng của mình và trạng thái xử lý. Thao tác kho cần phạm vi kho phù hợp. Quan hệ cấp hàng không tự cho phép xem toàn bộ tồn hoặc xuất hàng. BR-529 chỉ hiện còn hoặc hết.

> **V1**

Nghiệm thu đề xuất — CN01 không thể xem yêu cầu CN02 hoặc sửa tồn kho tổng chỉ vì dùng chung kho cấp hàng.

### BR-486 · A3-Q03.6
Dùng nhóm trường có sẵn cho dữ liệu cơ bản, liên hệ, định danh, ngân hàng và lương thưởng. Ẩn, che hoặc hiển thị theo quyền và phạm vi. Kiểm tra riêng quyền xem đầy đủ, áp dụng xác thực tăng cường và truy vết khi cần. Vẫn áp dụng BR-427.

> **V1** · Nhóm trường có sẵn · **Enhance** · tùy chỉnh nhóm và cách che

Nghiệm thu đề xuất — HR chỉ có quyền cơ bản không thể lấy CCCD đầy đủ qua API.

### BR-487 · A3-Q03.7
Chỉ Organization Admin được cấp hoặc thu hồi tùy chọn có sẵn trên từng lần gán vai trò. HR có thể được ủy quyền tạo tài khoản, gửi và gửi lại lời mời nhân viên. Brand Admin có hai tùy chọn riêng để tạo chi nhánh và quản lý địa điểm. Giới hạn trong phạm vi được gán. Cấm tự ủy quyền và ủy quyền tiếp. Thu hồi lần gán thì gỡ cả ủy quyền phụ thuộc. Ghi người thực hiện, người nhận, phạm vi và thời điểm. BR-812 quy định việc đổi người nhận của lời mời có kèm vai trò.

> **V1** · Ủy quyền theo lần gán · **Enhance** · ủy quyền tạm thời và tự hết hạn

Nghiệm thu đề xuất — HR tại CN01 và CN02 chỉ được ủy quyền mời ở CN01 không thể mời ở CN02.

### BR-488 · A3-Q03.8
Giới hạn bản ghi trước khi đếm, tổng hợp và phân trang trên danh sách, tìm kiếm, bộ lọc, dashboard, báo cáo, file xuất và API.

> **V1**

Nghiệm thu đề xuất — CN01 thu 12 triệu đồng và CN02 thu 8 triệu đồng thì báo cáo chỉ có quyền CN01 hiển thị tổng 12 triệu đồng.

### BR-489 · A3-Q03.9
Kiểm tra quyền chuyển tại nơi đi và quyền nhận tại nơi đến theo từng bước. Có thể do hai người khác nhau thực hiện. Từng module quyết định một người đủ quyền có được làm cả hai bước hay không.

> **V1**

Nghiệm thu đề xuất — Nhận 9 trong 10 kg thì ghi thiếu 1 kg, không tự sửa phiếu xuất nguồn hoặc duyệt chênh lệch.

### BR-490 · A3-Q04.1
Chỉ Organization Admin gán và thu hồi vai trò nghiệp vụ trong doanh nghiệp. Việc mời nhân viên theo BR-487 không cấp quyền quản lý vai trò.

> **V1** · Chỉ Admin · **Enhance** · phân cấp gán vai trò

### BR-491 · A3-Q04.2
Vai trò thông thường cần xác thực lại và ghi nhật ký. Vai trò nhạy cảm cần quản trị viên khác đủ điều kiện duyệt. Chỉ quản trị viên duy nhất được dùng ngoại lệ với MFA, lý do, nhật ký và thông báo bảo mật. Cấm gỡ hoặc đình chỉ quản trị viên khác để lách duyệt. Không được tự ủy quyền. Không được bỏ qua duyệt giao dịch, trừ ngoại lệ tại BR-517. BR-519 giới hạn người được duyệt và thời điểm dùng ngoại lệ.

> **V1**

Nghiệm thu đề xuất — Admin duy nhất tự gán Accountant vẫn phải theo BR-517 khi xác nhận giao dịch cần duyệt độc lập.

### BR-492 · A3-Q04.3
Giữ lần gán và ủy quyền hiện tại, báo trùng và không tạo mới. Cho phép phạm vi khác có giao nhau kèm cảnh báo. Cấp lại vai trò đã thu hồi tạo lần gán mới và giữ lịch sử.

> **V1**

### BR-493 · A3-Q04.4
Kết thúc phân công cũ và kích hoạt phân công mới cùng thời điểm. Giữ lịch sử và thu hồi ủy quyền phụ thuộc lần gán cũ. Xét riêng ủy quyền mới. Kiêm nhiệm cần bổ sung phân công. BR-518 quy định điều chuyển do HR khởi tạo.

> **V1**

### BR-494 · A3-Q04.5
Thông báo lần gán đã kết thúc và quyền còn lại, chỉ nêu nguồn độc lập trong phạm vi người thao tác được xem. Không tự gỡ nguồn khác.

> **V1** · Nguồn còn lại · **Enhance** · mô phỏng hàng loạt

### BR-495 · A3-Q04.6
Đình chỉ chặn mọi nguồn trong đúng phạm vi bị nhắm tới. Kiểm tra khóa tài khoản Platform, đình chỉ tư cách thành viên, đình chỉ phạm vi và đình chỉ lần gán trước khi xét quyền còn lại. Đình chỉ một lần gán chỉ chặn nguồn đó. Giữ phạm vi và doanh nghiệp không bị ảnh hưởng.

> **V1**

Nghiệm thu đề xuất — Lan bị đình chỉ tại CN01 thì cả quyền trực tiếp và quyền qua Brand A đều bị chặn ở CN01. CN02 vẫn dùng được.

### BR-496 · A3-Q04.7
Chỉ bỏ giới hạn tương ứng. Kiểm tra lại tư cách thành viên, quan hệ lao động, phân công, ủy quyền, thời hạn và các đình chỉ còn lại. Không khôi phục quyền đã thu hồi hoặc kết thúc. Ghi nhật ký cấp, sửa, thu hồi, đình chỉ và khôi phục.

> **V1**

### BR-497 · A3-Q04.8
Áp dụng quy tắc cố định từng nghiệp vụ. Khi cần duyệt độc lập, chặn tự duyệt dù kiêm nhiệm và cần người khác đủ quyền duyệt trước khi hoàn tất, trừ ngoại lệ tại BR-517. Từng module chốt giao dịch áp dụng.

> **V1** · Quy tắc cố định · **Enhance** · tùy chỉnh cấp duyệt

### BR-498 · A3-Q05.1
Hiển thị tên, mã nhân viên nếu có, đơn vị, trạng thái tài khoản và kích hoạt, vai trò, phạm vi và định danh đăng nhập đã che. Không tự mở hồ sơ HR chi tiết, địa chỉ cá nhân, CCCD đầy đủ, ngân hàng hoặc lương.

> **V1**

### BR-499 · A3-Q05.2
Branch Manager sửa giờ và tạm ngừng phục vụ tại chi nhánh. Brand Admin xem giờ và trạng thái vận hành trong phạm vi. Quản lý hồ sơ địa điểm là nghiệp vụ riêng theo BR-487.

> **V1** · Giờ từng quán · **Enhance** · lịch hàng loạt

### BR-500 · A3-Q05.3
Hiển thị danh sách tại chi nhánh, mã nhân viên, chức danh và liên hệ công việc. Không dùng liên hệ cá nhân thay cho liên hệ công việc bị thiếu. Không mặc định sửa hồ sơ HR hoặc thay đổi lương.

> **V1**

### BR-501 · A3-Q05.4
Hiển thị đầy đủ liên hệ công việc, che liên hệ cá nhân. Không mặc định xem CCCD đầy đủ, ngân hàng hoặc lương. Nhập thông tin để gửi lời mời không cấp quyền đọc lại đầy đủ.

> **V1** · Che liên hệ cá nhân · **Enhance** · xem đầy đủ theo mục đích

### BR-502 · A3-Q05.5
Branch Manager được tạm dừng và mở bán lại tại quán, không sửa menu chung hoặc vượt trạng thái ngừng kinh doanh ở cấp cao hơn. BR-549 quy định chi nhánh nào được bán món. Product Manager quản lý menu trong phạm vi.

> **V1**

Nghiệm thu đề xuất — Dừng bán cà phê sữa ở CN01 không ảnh hưởng CN02.

### BR-503 · A3-Q05.6
Được tạo, sửa và lưu trữ sản phẩm trong phạm vi. Không xóa vĩnh viễn, xem giá vốn hoặc tự có quyền duyệt giá. Giá và công thức chốt tại module liên quan.

> **V1** · Lưu trữ · **Enhance** · xóa nháp và quản lý phiên bản

### BR-504 · A3-Q05.7
Được nhập, xuất và kiểm đếm tại kho được giao mà không phải gán thêm Inventory Staff. Duyệt chênh lệch vẫn là thao tác riêng.

> **V1**

### BR-505 · A3-Q05.8
Được xem tồn và lịch sử số lượng nhập xuất tại kho được giao. Không xem giá vốn hoặc giá nhập. Xem số lượng không cấp quyền xem giá trị tồn kho. BR-741 hiện phần trừ do bán hàng theo tổng mỗi ngày. BR-753 ẩn số lượng với người đang kiểm kê.

> **V1**

### BR-506 · A3-Q05.9
Được xuất file đối soát thu, chi, công nợ và dữ liệu đối soát đúng phạm vi và trường được phép. Kiểm tra quyền xuất riêng với quyền xem. Loại hồ sơ nhân viên, CCCD, tài khoản đăng nhập và toàn bộ danh sách khách hàng. Bảng lương chưa chốt. BR-727 liệt kê các file.

> **V1**

### BR-507 · A3-Q05.10
Chỉ lọc và xem tổng hợp được phép trên màn hình. Không mặc định xuất file hay xem chứng từ gốc. Quyền từ vai trò khác giữ phạm vi riêng.

> **V1** · Tổng hợp trên màn hình · **Enhance** · mẫu xuất được duyệt

Nghiệm thu đề xuất — Hà được xuất đối soát CN01 với vai trò Accountant. Report Viewer tại Brand A không mở rộng quyền xuất sang CN02.

### BR-508 · A3-Q06.1
Xét theo quyền nhạy cảm thực sự đi kèm lần gán trong phạm vi đó. Quyền nhạy cảm gồm xem đầy đủ thông tin cá nhân, bảng lương, giá vốn, báo cáo tài chính toàn doanh nghiệp, ghi nhận thu chi, xuất dữ liệu tài chính, quản lý tài khoản và cấp hoặc thu hồi quyền. Xác nhận nhận tiền cho đơn bán hàng tại chi nhánh được giao không phải quyền nhạy cảm (BR-571). Organization Admin và Accountant luôn nhạy cảm. Inventory Staff là thông thường. Product Manager là thông thường nếu không có quyền giá vốn hoặc duyệt giá. Brand Admin, Branch Manager, HR, Warehouse Manager và Report Viewer xét theo quyền, dữ liệu và phạm vi được giao. Áp dụng BR-491 khi tự gán quyền nhạy cảm và BR-520 cho MFA, hạn phiên và việc cấp quyền.

> **V1** · Danh mục quyền nhạy cảm do nền tảng định nghĩa · **Enhance** · quy định nghiêm ngặt hơn theo doanh nghiệp

Nghiệm thu đề xuất — Report Viewer chỉ xem số lượng tồn của một kho là thông thường. Report Viewer xem doanh thu toàn doanh nghiệp là nhạy cảm.

### BR-509 · A3-Q06.2
Giữ thông tin đã che. HR được ủy quyền theo BR-487 có thể dùng thao tác gửi lại lời mời có sẵn, hệ thống tự gửi mà không tiết lộ giá trị đầy đủ. Quyền gửi và quyền đọc được kiểm tra riêng. V1 không có chức năng gọi điện hoặc nhắn tin nội bộ.

> **V1** · Che liên hệ và gửi lại lời mời · **Enhance** · xem đầy đủ theo mục đích có phê duyệt

Nghiệm thu đề xuất — HR được ủy quyền tại CN01 gửi lại lời mời và vẫn chỉ thấy `******6789`.

### BR-510 · A3-Q06.3
Máy chủ chỉ trả giá trị người dùng được phép xem. Dùng bốn mức L1–L4 do nền tảng định nghĩa dưới đây. Áp dụng thống nhất cho web, ứng dụng di động, API, tìm kiếm, báo cáo, file xuất, thông báo và nhật ký. Kết quả tìm kiếm, bộ lọc và thông báo lỗi không được làm lộ trường bị ẩn. BR-427 vẫn áp dụng cho mọi thông tin người dùng lưu trữ, bất kể mức phân loại. Mật khẩu, PIN, OTP và bí mật xác thực theo A2-Q06.

| Mức | Ý nghĩa | Ví dụ |
|---|---|---|
| L1 | Công khai | Tên thương hiệu, menu công khai, hình ảnh sản phẩm |
| L2 | Nội bộ | Mã nhân viên, chức danh, lịch nội bộ, số lượng tồn |
| L3 | Bảo mật | Điện thoại và email cá nhân, doanh thu, công nợ, giá nhập |
| L4 | Hạn chế đặc biệt | CCCD, tài khoản ngân hàng cá nhân, bảng lương, giấy tờ định danh |

| Trường | Hiển thị giới hạn |
|---|---|
| Điện thoại | `******6789` |
| Email | `n***@example.com` |
| CCCD, tài khoản ngân hàng, lương, địa chỉ nhà | Ẩn hoàn toàn |
| Ngày sinh | Ẩn nếu nghiệp vụ không cần |

> **V1** · Phân loại cố định và che tại máy chủ · **Enhance** · phân loại và quy tắc che tùy chỉnh

Nghiệm thu đề xuất — Phản hồi API cho HR có quyền cơ bản không chứa trường CCCD hoặc ngân hàng. Tìm theo số CCCD không làm lộ kết quả trùng khớp.

### BR-511 · A3-Q06.4
Yêu cầu MFA và cho dùng lại tối đa 5 phút tính từ lúc xác minh thành công. Chỉ dùng lại khi cùng tài khoản, phiên, doanh nghiệp, phạm vi dữ liệu và nhóm nghiệp vụ, mức dữ liệu không tăng, không có thay đổi quyền hoặc sự kiện bảo mật liên quan. Xuất thêm file không gia hạn. Lần đăng nhập đầu phiên không được tính. Thao tác L4 nếu có sau này phải xác minh từng lần.

> **V1**

Nghiệm thu đề xuất — Xác thực MFA lúc 09:00, Accountant xuất file CN01 lúc 09:02 và 09:04. Lần xuất lúc 09:06 phải xác minh lại. Chuyển sang CN02 lúc 09:03 cũng phải kiểm tra quyền và xác minh lại.

### BR-512 · A3-Q06.5
Xác minh riêng từng thay đổi và gắn kết quả với đúng nội dung đó. Áp dụng khi đổi mật khẩu, điện thoại hoặc email đăng nhập, thêm hoặc xóa MFA, bổ nhiệm Organization Admin, thu hồi quyền quản trị, tự gán vai trò nhạy cảm theo BR-491, cấp vai trò hoặc tùy chọn nhạy cảm cho bất kỳ ai (BR-520), đổi cấu hình bảo mật và xem CCCD đầy đủ nếu được phép. Hoàn tiền, điều chỉnh doanh thu, tài khoản nhận tiền và điều chỉnh tồn kho do từng module chốt theo BR-450. BR-702 quy định tài khoản nhận chuyển khoản của khách.

> **V1** · Danh mục cố định · **Enhance** · chính sách theo doanh nghiệp, giá trị và rủi ro

Nghiệm thu đề xuất — Lan xác minh việc bổ nhiệm Nam rồi đổi người được bổ nhiệm thành Hà. Kết quả xác minh trước đó bị từ chối.

### BR-513 · A3-Q06.6
Giữ mốc đăng nhập ban đầu, áp giới hạn nghiêm ngặt hơn theo BR-458 và yêu cầu xác thực lại để tạo phiên mới nếu đã quá hạn. Xác minh cho một giao dịch không đặt lại thời hạn tối đa. Khi chuyển sang phạm vi ít nhạy cảm hơn, kiểm tra lại quyền với dữ liệu đã mở ở phạm vi cũ.

> **V1**

Nghiệm thu đề xuất — Nam đăng nhập lúc 08:00 với quyền nhân viên và mở Organization Admin lúc 17:00. Phiên đã kéo dài 9 giờ so với giới hạn 8 giờ nên Nam phải xác thực lại.

### BR-514 · A3-Q06.7
Kiểm tra lại quyền hiện tại sau khi xác minh và trước khi thực thi. Từ chối nếu tư cách thành viên bị đình chỉ, phiên bị thu hồi, tài khoản bị khóa, phạm vi hoặc ủy quyền đã đổi, hoặc nội dung quan trọng của giao dịch đã đổi. Kiểm tra lại lần nữa trước khi cho tải file đã tạo.

> **V1**

Nghiệm thu đề xuất — Hà yêu cầu xuất file lúc 09:00:00, bị thu hồi vai trò Accountant lúc 09:00:10 và nhập đúng mã MFA lúc 09:00:15. Hệ thống từ chối xuất.

### BR-515 · A3-Q06.8
Ghi cả lần được phép, bị từ chối và xác minh thất bại. Gồm người thực hiện, doanh nghiệp, phạm vi, vai trò sử dụng, tài nguyên, hành động, mức dữ liệu, thời gian, kết quả xác minh, kết quả nghiệp vụ, lý do từ chối và mã yêu cầu. Không ghi mật khẩu, PIN, OTP, mã khôi phục, giá trị phiên có thể dùng lại, số CCCD hoặc tài khoản ngân hàng đầy đủ, nội dung bảng lương, nội dung file đã xuất hay thông tin cá nhân dạng rõ không cần thiết. BR-613 và BR-616 quy định người đọc và hạn lưu nhật ký.

> **V1** · Lịch sử truy cập không chứa giá trị nhạy cảm · **Enhance** · bảng giám sát và phát hiện bất thường

Nghiệm thu đề xuất — Nhật ký cho biết trường CCCD được yêu cầu và bị từ chối mà không chứa số CCCD.

### BR-516 · A3-R01
Organization Admin được cấp tùy chọn duyệt và xem giá vốn có sẵn trên đúng lần gán vai trò. Mỗi tùy chọn giới hạn trong phạm vi lần gán và kết thúc cùng lần gán. Từng module liệt kê tùy chọn và vai trò đủ điều kiện, tối thiểu gồm chênh lệch kho, phiếu chi, giá và xem giá vốn. BR-570 bổ sung hủy món và BR-575 bổ sung chênh lệch ca. BR-587 bổ sung hoàn tiền và BR-588 gợi ý tùy chọn cho Branch Manager. BR-675 bổ sung giảm giá. BR-729 có các bộ gợi ý. Xem các tùy chọn này là quyền nhạy cảm theo BR-508. Tự cấp cho mình theo quy tắc tự gán quyền nhạy cảm tại BR-491, không thuộc lệnh cấm tự ủy quyền tại BR-487. Vai trò duyệt chuyên biệt vẫn thuộc Enhance.

> **V1**

Nghiệm thu đề xuất — Branch Manager CN01 có tùy chọn duyệt chênh lệch kho. Người này được duyệt phiếu thiếu 1 kg do người khác ghi tại CN01, không được duyệt tại CN02.

### BR-517 · A3-R02
Khi không có người duyệt nào khác đủ điều kiện, người có quyền duyệt được tự xác nhận giao dịch của mình bằng MFA và lý do. Giao dịch và nhật ký phải ghi rõ chưa được duyệt độc lập. Từng module có thể loại trừ giao dịch cụ thể. Ngoại lệ chấm dứt khi có người duyệt khác đủ điều kiện. Quyết định này sửa BR-491 và BR-497.

> **V1**

Nghiệm thu đề xuất — Nam vận hành quán một mình và tự xác nhận phiếu chi bằng MFA kèm lý do. Sau khi Lan được cấp tùy chọn duyệt, Nam không còn được tự xác nhận phiếu chi của mình.

### BR-518 · A3-R03
HR lên lịch điều chuyển trong phạm vi được giao, hệ thống gửi yêu cầu cấp vai trò đến Organization Admin. Vai trò gắn với phân công cũ kết thúc đúng ngày hiệu lực. Vai trò mới chỉ bắt đầu khi được duyệt và không sớm hơn ngày đó. Cảnh báo HR và Organization Admin khi yêu cầu còn chờ. HR không có thêm quyền cấp vai trò. Quyết định này bổ sung BR-493 cho điều chuyển do HR khởi tạo.

> **V1**

Nghiệm thu đề xuất — HR chuyển Lan từ CN01 sang CN02 vào ngày 1. Quyền CN01 kết thúc ngày 1. Quyền CN02 bắt đầu ngày 2, khi Organization Admin duyệt.

### BR-519 · A3-R04
Quản trị viên được người yêu cầu bổ nhiệm trong 24 giờ gần nhất không được duyệt việc tự gán quyền nhạy cảm của người đó. Khóa ngoại lệ quản trị viên duy nhất tại BR-491 trong 24 giờ sau khi người yêu cầu đình chỉ hoặc gỡ quản trị viên khác. Thông báo cho mọi quản trị viên của doanh nghiệp trong cả hai trường hợp, kể cả người bị đình chỉ hoặc bị gỡ. Đình chỉ khẩn cấp vẫn có hiệu lực ngay theo BR-468.

> **V1**

Nghiệm thu đề xuất — Lan bổ nhiệm Hà lúc 09:00. Hà không được duyệt vai trò Accountant cho Lan trước 09:00 hôm sau, còn Nam thì được.

### BR-520 · A3-R05
Dùng danh mục BR-508 cho MFA bắt buộc theo BR-444, hạn 15 phút không hoạt động và tối đa 8 giờ tại BR-458, và xác minh riêng theo BR-512 mỗi lần cấp vai trò hoặc tùy chọn nhạy cảm cho bất kỳ ai. HR không có quyền nhạy cảm giữ hạn phiên của nhân viên thông thường. HR được ủy quyền quản lý tài khoản dùng hạn của quyền nhạy cảm. Platform Admin giữ hạn nghiêm ngặt hơn. BR-813 quy định giới hạn cho việc duyệt tại chi nhánh.

> **V1**

Nghiệm thu đề xuất — HR tại CN01 được cấp tùy chọn mời nhân viên. Từ yêu cầu kế tiếp, MFA trở thành bắt buộc và áp dụng hạn phiên của quyền nhạy cảm.

### BR-521 · A4-Q01.1
Doanh nghiệp sở hữu dữ liệu kinh doanh của mình. Mỗi bản ghi có đúng một đơn vị quản lý là doanh nghiệp, thương hiệu, chi nhánh hoặc kho. Người tạo chỉ được lưu để truy vết, không có quyền sở hữu hoặc tiếp tục truy cập. Dữ liệu ở lại đơn vị quản lý khi người tạo chuyển hoặc nghỉ. Hồ sơ cá nhân trên nền tảng theo A2-Q02.

> **V1**

Nghiệm thu đề xuất — Lan ghi phiếu chi tại CN01 rồi nghỉ việc. Phiếu vẫn thuộc Mây Coffee và do CN01 quản lý.

### BR-522 · A4-Q01.2
Nền tảng cố định cấp quản lý cho từng loại bản ghi theo bảng dưới. Người tạo chỉ chọn đơn vị cụ thể trong phạm vi của mình. Hồ sơ nhân viên quản lý ở cấp doanh nghiệp, phân công quyết định HR và quản lý nào được xem. Chi phí văn phòng chỉ hiển thị với lần gán có phạm vi toàn doanh nghiệp. Các module khác phải nêu cấp quản lý của loại bản ghi mới.

| Cấp | Bản ghi |
|---|---|
| Doanh nghiệp | Chủ thể pháp lý, thương hiệu, hồ sơ nhân viên, nguyên liệu, đơn vị tính, nhà cung cấp, chi phí văn phòng |
| Thương hiệu | Sản phẩm, biến thể, menu |
| Chi nhánh | Giờ hoạt động, trạng thái bán món, yêu cầu cấp hàng, thu chi tại quán |
| Kho | Số dư tồn, phiếu nhập, phiếu xuất, kiểm đếm |

> **V1**

Nghiệm thu đề xuất — Accountant chỉ có phạm vi CN01 không thấy tiền thuê văn phòng. HR tại CN01 chỉ thấy nhân viên được phân công tại CN01.

### BR-523 · A4-Q01.3
Dùng một danh mục nguyên liệu, đơn vị tính và nhà cung cấp cho cả doanh nghiệp. Sản phẩm và menu vẫn riêng theo thương hiệu. Đây là ngoại lệ có chủ đích của BR-21 cho riêng ba danh mục này. Dùng mục chung không làm lộ sản phẩm, công thức, giá nhập hoặc tồn kho của thương hiệu khác.

> **V1** · Một danh mục dùng chung · **Enhance** · danh mục khác nhau theo thương hiệu

Nghiệm thu đề xuất — Brand A và Brand B cùng dùng một mã sữa tươi. Người dùng của Brand A không thấy món nào của Brand B đang dùng mã đó.

### BR-524 · A4-Q01.4
Product Manager có phạm vi toàn doanh nghiệp quản lý nguyên liệu và đơn vị tính. Quản lý nhà cung cấp là tùy chọn có sẵn do Organization Admin cấp trên đúng lần gán vai trò, theo cơ chế BR-516. Người khác được tìm và dùng mục có sẵn khi vai trò cần đến. Product Manager chỉ có phạm vi thương hiệu hoặc chi nhánh không được sửa mục dùng chung. Tài khoản ngân hàng của nhà cung cấp và giá nhập vẫn là trường được bảo vệ.

> **V1** · Kiểm soát người sửa, mục tạm và gộp mã (BR-735) · **Enhance** · đề nghị từ vai trò khác

Nghiệm thu đề xuất — Product Manager của Brand A dùng được mã sữa tươi nhưng không đổi tên được.

### BR-525 · A4-Q01.5
Dùng một chứng từ chung. Bên gửi là đơn vị quản lý, bên nhận được ghi là đơn vị tham gia. Mỗi bên chỉ cập nhật phần của mình và xem được phần của bên kia trên chứng từ đó. Chuyển chênh lệch cho người có tùy chọn duyệt tại BR-516. Dùng chung chứng từ không làm lộ số dư tồn của bên kia (BR-485).

> **V1**

Nghiệm thu đề xuất — K01 ghi xuất 10 kg và CN01 ghi nhận 9 kg trên cùng chứng từ. CN01 không sửa được số 10 kg và không thấy tồn của K01.

### BR-526 · A4-Q01.6
Ghi một chủ sở hữu hoặc người đại diện đã được nền tảng xác minh. Chỉ dùng để liên hệ, khôi phục ngoại lệ theo BR-468, xác nhận bản xuất toàn bộ theo BR-538 và xác nhận đóng doanh nghiệp theo BR-599. Hồ sơ này không cấp quyền truy cập (BR-464). Thay đổi cần xác minh riêng, báo cho người cũ và nền tảng xác nhận trước khi có hiệu lực. BR-622 quy định bằng chứng và BR-624 quy định cách xử lý tranh chấp. Trong V1, nền tảng kiểm tra đầu mối bằng tay và dùng email (BR-815).

> **V1** · Một đầu mối đã xác minh · **Enhance** · nhiều chủ sở hữu và góp vốn (BR-144–BR-147)

Nghiệm thu đề xuất — Kẻ chiếm tài khoản Organization Admin duy nhất gửi chủ sở hữu mới. Người cũ được báo và thay đổi chưa có hiệu lực cho đến khi nền tảng xác nhận.

### BR-527 · A4-Q02.1
Chỉ được xem dữ liệu của đơn vị khác qua lần gán vai trò có phạm vi phù hợp. Quản lý không được tự chia sẻ dữ liệu cho nhau. BR-528, BR-529, BR-531 và chứng từ chung tại BR-525 là những ngoại lệ có sẵn duy nhất giữa các đơn vị. BR-535 và BR-536 quy định truy cập của nền tảng.

> **V1** · Chỉ qua lần gán vai trò · **Enhance** · cấu hình chia sẻ theo loại dữ liệu (BR-21)

Nghiệm thu đề xuất — Lan ở CN01 cần xem báo cáo Brand A. Organization Admin gán Report Viewer phạm vi Brand A. Quản lý CN02 không cấp được quyền này.

### BR-528 · A4-Q02.2
Thành viên có lần gán vai trò còn hiệu lực xem được danh bạ cơ bản của các chi nhánh trong doanh nghiệp gồm tên, địa chỉ, điện thoại công việc, giờ hoạt động và trạng thái mở hoặc đóng. Danh bạ không có danh sách nhân viên, tồn, doanh thu hoặc đơn hàng. Danh bạ nhân viên tại BR-300 vẫn thuộc Enhance.

> **V1**

Nghiệm thu đề xuất — Lan tìm được điện thoại công việc của CN02 nhưng không mở được danh sách nhân viên hoặc doanh thu.

### BR-529 · A4-Q02.3
Khi lập yêu cầu cấp hàng, chi nhánh thấy còn hoặc hết cho từng nguyên liệu mà kho đó cấp cho mình. Còn nghĩa là số lượng khả dụng lớn hơn 0, không bảo đảm đủ số lượng cần. Kho xác nhận khi xử lý yêu cầu. Số lượng chính xác vẫn bị ẩn (BR-485).

> **V1** · Còn hoặc hết · **Enhance** · tra tồn giữa các chi nhánh

Nghiệm thu đề xuất — K01 còn 120 lít sữa. CN01 chỉ thấy sữa còn, kể cả khi gọi qua API.

### BR-530 · A4-Q02.4
Người có phạm vi chi nhánh chỉ xem kết quả của chi nhánh đó. So sánh nhiều quán cần vai trò có phạm vi thương hiệu hoặc doanh nghiệp. V1 không hiện mức trung bình hoặc xếp hạng cho người dùng cấp chi nhánh vì nhóm nhỏ sẽ làm lộ kết quả của quán khác. BR-800 cho phép so sánh các chi nhánh của chính người dùng.

> **V1** · Kết quả của mình · **Enhance** · so sánh ẩn danh khi đủ số chi nhánh

Nghiệm thu đề xuất — Brand A có hai chi nhánh. Lan thấy doanh thu CN01 nhưng không thấy mức trung bình để tính ra CN02.

### BR-531 · A4-Q02.5
Trong cùng doanh nghiệp, quản lý thấy phân công tại đơn vị mình và dấu hiệu còn phân công khác. Đơn vị, vai trò và lịch của phân công kia bị ẩn, trừ khi phạm vi của người xem bao gồm nơi đó. Không hiện dấu hiệu về việc làm tại doanh nghiệp khác (BR-375).

> **V1**

Nghiệm thu đề xuất — Hà làm tại CN01 và CN03. Lan ở CN01 thấy còn phân công khác, không thấy tên CN03.

### BR-532 · A4-Q02.6
Chỉ thương hiệu và chi nhánh xử lý đơn đó được dùng liên hệ, chỉ để hoàn tất, hỗ trợ và đối soát đơn. Vẫn áp dụng quyền theo vai trò và trường dữ liệu. Không dùng để tiếp thị hoặc chia sẻ cho thương hiệu khác. Hồ sơ khách hàng và đồng ý tiếp thị thuộc nhóm khách hàng.

> **V1** · Theo từng đơn · **Enhance** · hồ sơ khách hàng dùng chung khi khách đồng ý (BR-271, BR-276)

Nghiệm thu đề xuất — Khách đặt món của Brand A tại CN01. Nhân viên Brand B không tìm được số điện thoại đó.

### BR-533 · A4-Q02.7
Hiện số nơi đang dùng trước khi lưu. Chặn lưu trữ mục đang được dùng. Khóa đơn vị tính gốc của nguyên liệu sau giao dịch đầu tiên, muốn dùng đơn vị gốc khác phải tạo mục mới. Được đổi tên, chứng từ cũ giữ tên đã ghi. Ghi nhật ký mọi thay đổi.

> **V1**

Nghiệm thu đề xuất — Sữa đang tồn 120 lít. Hệ thống từ chối đổi đơn vị gốc từ lít sang chai.

### BR-534 · A4-Q03.1
Platform Admin thấy tên và trạng thái doanh nghiệp, liên hệ quản trị viên và mức sử dụng kỹ thuật như số tài khoản, số chi nhánh, dung lượng và lỗi hệ thống. Mặc định không thấy doanh thu, tồn, nhân viên hoặc khách hàng.

> **V1**

Nghiệm thu đề xuất — Platform Admin mở Mây Coffee, thấy bốn chi nhánh và trạng thái hoạt động, không thấy doanh thu.

### BR-535 · A4-Q03.2
Organization Admin cấp quyền chỉ xem cho một nhân viên hỗ trợ cụ thể, chọn phạm vi và thời hạn tối đa 24 giờ. Quyền tự hết hạn và thu hồi được bất cứ lúc nào. Dữ liệu L4 luôn ẩn. Ghi nhật ký mọi lần xem và cho doanh nghiệp xem lịch sử đó.

> **V1** · Quyền chỉ xem có thời hạn · **Enhance** · gắn với phiếu yêu cầu và bảng theo dõi phiên

Nghiệm thu đề xuất — Lan cấp cho S01 quyền xem K01 trong 4 giờ. S01 không mở được doanh thu CN01 và quyền tự hết sau 4 giờ.

### BR-536 · A4-Q03.3
Cần hai người khác nhau của nền tảng duyệt, có lý do, phạm vi và thời hạn. Báo cho doanh nghiệp ngay khi mở quyền và ghi nhật ký mọi lần xem. Vẫn áp dụng các giới hạn tại BR-535. Không có ngoại lệ cho một người. Khi nền tảng chỉ có một người đủ điều kiện thì phải chờ doanh nghiệp đồng ý. BR-808 quy định khi đang có quyền hỗ trợ cùng lúc.

> **V1**

Nghiệm thu đề xuất — Lỗi hệ thống làm sai tồn tại K01 và không liên hệ được quản trị viên. Hai người của nền tảng duyệt mở quyền 2 giờ, Mây Coffee được báo ngay.

### BR-537 · A4-Q03.4
Không. Bộ phận hỗ trợ hướng dẫn, người có quyền của doanh nghiệp tự sửa. Lỗi do phần mềm được sửa bằng quy trình kỹ thuật riêng, có duyệt, có nhật ký và báo cho doanh nghiệp. BR-625 quy định quy trình này.

> **V1**

Nghiệm thu đề xuất — S01 phát hiện số tiền sai khi xem phiếu chi. S01 không sửa được và hướng dẫn Accountant CN01 xử lý.

### BR-538 · A4-Q03.5
Organization Admin yêu cầu với xác minh riêng, đầu mối chủ sở hữu đã xác minh tại BR-526 xác nhận theo BR-541. Khi hai vai là cùng một người, người đó xác minh riêng, hệ thống báo cho mọi quản trị viên và mở tải sau 24 giờ. Mã hóa file và đặt hạn cho liên kết tải. Mặc định loại dữ liệu L4.

> **V1**

Nghiệm thu đề xuất — Lan yêu cầu xuất toàn bộ. Chưa tải được gì cho đến khi Nam, đầu mối chủ sở hữu đã xác minh, xác nhận.

### BR-539 · A4-Q03.6
Cung cấp file CSV theo từng loại bản ghi, có mã ổn định để nối các file và hướng dẫn giải thích từng file, từng cột. Không cung cấp bản sao cơ sở dữ liệu thô.

> **V1** · CSV theo yêu cầu · **Enhance** · xuất theo lịch và qua API

Nghiệm thu đề xuất — File phiếu chi dẫn đến mã chi nhánh CN01 có trong file chi nhánh.

### BR-540 · A4-Q03.7
Chỉ dùng dữ liệu doanh nghiệp để vận hành dịch vụ và lập số tổng ẩn danh không suy ra được doanh nghiệp nào. Bán dữ liệu, tiếp thị và huấn luyện AI cần doanh nghiệp đồng ý riêng. Không công bố số tổng từ nhóm quá nhỏ để ẩn danh. Cần rà soát pháp lý điều khoản dịch vụ trước khi phát hành.

> **V1**

Nghiệm thu đề xuất — Một phường chỉ có một quán cà phê dùng nền tảng. Hệ thống không hiện doanh thu trung bình quán cà phê của phường đó.

### BR-541 · A4-R01
Gửi xác nhận dùng một lần đến điện thoại hoặc email đã xác minh của đầu mối. Đầu mối được đồng ý hoặc từ chối và không thấy dữ liệu kinh doanh. Yêu cầu hết hạn sau 72 giờ. Trong 24 giờ chờ tại BR-538, mọi quản trị viên nhận được thông báo cũng dừng được bản xuất. Ghi lại mọi phản hồi. Trong V1, BR-815 chỉ dùng email.

> **V1**

Nghiệm thu đề xuất — Nam không có tài khoản và từ chối yêu cầu qua liên kết trong email. Việc xuất dữ liệu bị hủy và Lan được báo.

### BR-542 · A4-R02
Mỗi nhân viên có đúng một đơn vị chính. HR phụ trách đơn vị đó sửa thông tin chung. HR khác chỉ sửa phân công tại đơn vị mình. HR có phạm vi toàn doanh nghiệp sửa được mọi hồ sơ. Phân công đầu tiên là đơn vị chính. Nếu phân công chính kết thúc mà vẫn còn phân công khác, phân công còn hiệu lực lâu nhất trở thành đơn vị chính cho đến khi HR phạm vi toàn doanh nghiệp thay đổi.

> **V1**

Nghiệm thu đề xuất — Đơn vị chính của Hà là CN01. HR tại CN03 sửa được phân công CN03 nhưng không sửa được điện thoại của Hà.

### BR-543 · A5-Q01.1
Hỗ trợ doanh nghiệp, thương hiệu và chi nhánh. Mỗi cấu hình chỉ dùng những cấp được liệt kê tại BR-544. Quán chỉ có một chi nhánh chỉ cần nhập giá trị chung một lần.

> **V1** · Ba cấp · **Enhance** · thiết bị và nhóm chi nhánh

Nghiệm thu đề xuất — Quán một chi nhánh nhập mỗi giá một lần ở cấp thương hiệu và chi nhánh dùng theo.

### BR-544 · A5-Q01.2
Nền tảng cố định danh sách dưới đây. Cấu hình không cho phép giá trị riêng thì không thay được ở cấp dưới, kể cả qua API. Từng module bổ sung cấu hình của mình vào danh sách này. BR-809 cho phép một chủ thể pháp lý trong V1.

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

Nghiệm thu đề xuất — CN07 đặt được giá cà phê sữa riêng nhưng không đặt được loại tiền khác.

### BR-545 · A5-Q01.3
Giữ giá trị riêng. Nơi dùng theo giá trị chung sẽ đổi theo. Trước khi lưu, liệt kê nơi sẽ đổi và nơi giữ giá trị riêng.

> **V1**

Nghiệm thu đề xuất — Giá thương hiệu tăng từ 30.000đ lên 35.000đ. Chín chi nhánh đổi theo và CN07 giữ 45.000đ.

### BR-546 · A5-Q01.4
Có thao tác "dùng giá trị chung" để xóa giá trị riêng và theo các thay đổi sau này. Giá trị riêng bằng giá trị chung vẫn là giá trị riêng. Luôn hiển thị giá trị hiện tại lấy từ đâu.

> **V1**

Nghiệm thu đề xuất — CN07 chọn dùng giá chung 35.000đ. Khi giá thương hiệu tăng lên 38.000đ, CN07 đổi theo.

### BR-547 · A5-Q01.5
Chi nhánh mới dùng theo giá trị chung ngay từ đầu và chỉ nhập cấu hình riêng của quán. Không sao chép giá trị chung vào chi nhánh.

> **V1** · Dùng theo giá trị chung · **Enhance** · mẫu chi nhánh

Nghiệm thu đề xuất — Tạo CN11 thì thấy ngay giá của thương hiệu. Giờ hoạt động còn trống và phải nhập.

### BR-548 · A5-Q01.6
Đặt giá thương hiệu và cho phép giá riêng tại chi nhánh khi cần. Tạo, đổi hoặc bỏ một trong hai loại giá đều cần tùy chọn duyệt giá tại BR-516 với phạm vi bao gồm nơi bị ảnh hưởng. BR-553 quy định việc duyệt. M10 quy định chi tiết về giá.

> **V1** · Giá thương hiệu và chi nhánh · **Enhance** · bảng giá theo giờ, kênh hoặc ngày lễ

Nghiệm thu đề xuất — Người chỉ có quyền duyệt giá tại CN07 duyệt được giá riêng của quán nhưng không duyệt được giá thương hiệu.

### BR-549 · A5-Q01.7
Mỗi thương hiệu dùng một menu. Product Manager chọn chi nhánh được bán từng món trong phạm vi của mình. BR-661 quy định mặc định. Branch Manager chỉ tạm dừng và mở bán lại món mà quán có bán (BR-502). Phân biệt "không bán tại quán" với "tạm dừng".

> **V1**

Nghiệm thu đề xuất — CN02 không có lò nướng nên Product Manager bỏ bánh sừng bò tại đó. Quản lý CN02 không tự bật lại được.

### BR-550 · A5-Q02.1
Vai trò phụ trách từng nhóm cấu hình được đổi trong phạm vi được giao, theo bảng dưới. Vai trò khác được xem khi công việc cần đến. Từng module nêu vai trò phụ trách cấu hình của mình.

| Nhóm | Người phụ trách |
|---|---|
| Tiền tệ, múi giờ, chủ thể pháp lý | Organization Admin |
| Tên, logo | Brand Admin |
| Món, món được bán | Product Manager |
| Giá bán | Product Manager đề xuất, người có quyền duyệt giá duyệt (BR-516) |
| Giờ hoạt động, giờ chốt ngày, hình thức phục vụ | Branch Manager |

> **V1**

Nghiệm thu đề xuất — Quản lý CN01 đổi được giờ hoạt động của CN01, không đổi được giờ của CN02 hoặc tiền tệ.

### BR-551 · A5-Q02.2
Áp dụng ngay khi lưu, hoặc ngay khi được duyệt nếu thay đổi cần duyệt. Ngoại lệ là múi giờ và giờ chốt ngày tại BR-556.

> **V1** · Áp dụng ngay · **Enhance** · lên lịch thay đổi

Nghiệm thu đề xuất — Giá được duyệt lúc 22:30 sau giờ đóng cửa là giá áp dụng khi CN01 mở cửa sáng hôm sau.

### BR-552 · A5-Q02.3
Món đã gọi giữ giá đã ghi lúc gọi. Món gọi sau theo giá mới. Không tính lại đơn đã đóng. BR-674 quy định việc đổi món và BR-570 quy định việc hủy.

> **V1**

Nghiệm thu đề xuất — Bàn 4 gọi hai cà phê sữa giá 30.000đ và thêm một ly sau khi giá lên 35.000đ. Tổng là 95.000đ.

### BR-553 · A5-Q02.4
V1 chỉ cần duyệt giá bán, chủ thể pháp lý, tài khoản nhận tiền (BR-702) và cấu hình thuế (BR-710). Người có tùy chọn duyệt giá duyệt giá bán, một Organization Admin khác duyệt chủ thể pháp lý. Người đề xuất không được tự duyệt, trừ ngoại lệ tại BR-517. Giá trị cũ vẫn có hiệu lực cho đến khi được duyệt. Thay đổi khác chỉ ghi nhật ký, không cần duyệt.

> **V1** · Danh sách cố định · **Enhance** · tùy chỉnh cấp duyệt

Nghiệm thu đề xuất — Product Manager đề xuất 35.000đ. Đơn mới vẫn dùng 30.000đ cho đến khi người duyệt chấp nhận.

### BR-554 · A5-Q02.5
Chặn lần lưu sau nếu giá trị đã đổi kể từ khi người đó mở. Cho thấy giá trị hiện tại, người đổi và thời gian, rồi yêu cầu xem lại trước khi lưu. Cũng kiểm tra như vậy khi người duyệt mở một đề xuất mà giá trị gốc đã thay đổi.

> **V1**

Nghiệm thu đề xuất — Lan lưu 35.000đ. Nam vẫn thấy 30.000đ và lưu 32.000đ. Hệ thống chặn và hiện giá trị của Lan.

### BR-555 · A5-Q02.6
Lưu lịch sử từng cấu hình gồm người đổi, thời gian, giá trị trước và sau. Khôi phục giá trị cũ tạo thành một thay đổi mới, theo đúng quyền và bước duyệt. Không xóa lịch sử sau đó.

> **V1** · Khôi phục từng cấu hình · **Enhance** · khôi phục cả bộ

Nghiệm thu đề xuất — Khôi phục giá 30.000đ vẫn phải chờ duyệt như mọi thay đổi giá khác.

### BR-556 · A5-Q02.7
Khóa tiền tệ sau giao dịch đầu tiên của doanh nghiệp. Múi giờ hoặc giờ chốt ngày mới áp dụng từ ngày kinh doanh kế tiếp. Giao dịch cũ giữ nguyên ngày kinh doanh, thời gian và số tiền đã ghi.

> **V1**

Nghiệm thu đề xuất — CN01 đổi giờ chốt từ 00:00 sang 02:00 trong ngày 5. Giao dịch lúc 00:30 ngày 5 giữ nguyên ngày kinh doanh ban đầu.

### BR-557 · A5-Q03.1
Có danh sách thiết lập có hướng dẫn, lưu tiến độ và làm theo thứ tự nào cũng được. Mỗi mục mở đúng màn hình cấu hình thông thường. Mỗi người thấy các mục mình được làm và người phụ trách các mục còn lại.

> **V1** · Danh sách có hướng dẫn · **Enhance** · mẫu theo loại hình và nhập từ file

Nghiệm thu đề xuất — Lan nhập xong địa chỉ quán, thoát ra và hôm sau quay lại. Danh sách vẫn báo thiếu giờ hoạt động.

### BR-558 · A5-Q03.2
Chỉ yêu cầu dữ liệu dưới đây. Module chỉ được thêm yêu cầu khi chức năng của mình không thể hoạt động nếu thiếu.

| Cấp | Bắt buộc | Có thể bổ sung sau |
|---|---|---|
| Doanh nghiệp | Tên, Organization Admin đã kích hoạt, tiền tệ, múi giờ | Chủ thể pháp lý, đến khi nghiệp vụ cần (BR-09) |
| Thương hiệu | Tên, một món có giá đã duyệt | Logo |
| Chi nhánh | Tên, địa chỉ, giờ hoạt động, giờ chốt ngày, một hình thức phục vụ, một món được bán, một người có vai trò còn hiệu lực | Kho (BR-65), giá riêng |

> **V1**

Nghiệm thu đề xuất — Quán không có kho và logo vẫn kích hoạt được CN01 khi đủ dữ liệu bắt buộc.

### BR-559 · A5-Q03.3
Chỉ chặn kích hoạt chi nhánh đó. Hiện từng mục còn thiếu và vai trò phụ trách. Chi nhánh khác vẫn hoạt động.

> **V1**

Nghiệm thu đề xuất — CN02 chưa có giờ hoạt động. Hệ thống từ chối kích hoạt, chỉ ra mục còn thiếu và CN01 không bị ảnh hưởng.

### BR-560 · A5-Q03.4
Organization Admin hoặc Brand Admin được cấp quyền tạo chi nhánh theo BR-34 chủ động bấm kích hoạt. Đủ danh sách không tự kích hoạt chi nhánh. Ghi lại người và thời gian kích hoạt.

> **V1**

Nghiệm thu đề xuất — CN02 đủ dữ liệu trước ngày mở một tuần. Quán vẫn là bản nháp cho đến khi Lan kích hoạt.

### BR-561 · A5-Q03.5
Chi nhánh nháp nhận cấu hình và cho nhân viên xem menu, giá, quyền của mình. Không nhận đơn hàng, thanh toán hoặc biến động kho. Dữ liệu nháp không xuất hiện trong báo cáo kinh doanh.

> **V1** · Chi nhánh nháp · **Enhance** · môi trường tập riêng

Nghiệm thu đề xuất — Thu ngân tại CN02 đang nháp xem được menu nhưng không gửi được đơn.

### BR-562 · A5-Q03.6
Với chi nhánh đang hoạt động, chặn xóa dữ liệu bắt buộc và chỉ cho thay bằng giá trị khác. Nếu thiếu vì lý do khác, chỉ dừng thao tác bị ảnh hưởng và báo vai trò phụ trách. Không tự tạm dừng chi nhánh.

> **V1**

Nghiệm thu đề xuất — Người duy nhất có vai trò tại CN01 nghỉ việc. CN01 vẫn hoạt động và Organization Admin được nhắc gán người mới.

### BR-563 · A5-Q03.7
Gợi ý VND, múi giờ Asia/Ho_Chi_Minh, giờ chốt ngày 00:00 và cả hai hình thức tại chỗ, mang đi. Người dùng xác nhận hoặc thay đổi. Khi giờ hoạt động qua nửa đêm, hỏi có muốn đổi giờ chốt không.

> **V1** · Mặc định cho Việt Nam · **Enhance** · mặc định theo quốc gia

Nghiệm thu đề xuất — CN01 nhập giờ hoạt động 18:00 đến 02:00 và được hỏi lại về giờ chốt 00:00.

### BR-564 · A5-R01
Có. V1 ghi đơn trên trình duyệt và nhân viên xác nhận thanh toán thủ công, theo bảng dưới. Cần có kết nối mạng. Không đưa trở lại ứng dụng POS chuyên dụng (APP-03, M11) hoặc xử lý ngoại tuyến. Hai vai trò mới bổ sung vào danh mục tại A3-Q02. A.6 quy định cách chi nhánh vận hành với hai vai trò này, còn M13, M20 và M22 quy định chi tiết đơn hàng, thanh toán và ca.

| V1 | Enhance |
|---|---|
| Nhân viên tạo đơn trên trình duyệt cho tại chỗ và mang đi | Khách tự đặt qua QR, website hoặc ứng dụng |
| Nhân viên đánh dấu đã nhận tiền mặt hoặc chuyển khoản | Cổng thanh toán, thẻ và ví có xác nhận tự động |
| Hủy đơn, hủy món kèm lý do, ca bán hàng và kiểm đếm tiền | Giao hàng và kênh đối tác có kết nối. BR-770 quy định đơn nền tảng do nhân viên nhập tay |
| Vai trò Phục vụ (Service Staff) và Thu ngân (Cashier) theo phạm vi chi nhánh | Màn hình bếp, chia trạm và in phiếu bếp |
| Hóa đơn điện tử qua một nhà cung cấp (BR-707) | Nhiều nhà cung cấp hóa đơn điện tử |

> **V1** · Ghi đơn trên trình duyệt và xác nhận thanh toán thủ công · **Enhance** · khách tự đặt, cổng thanh toán và giao hàng

Nghiệm thu đề xuất — Khách tại CN01 gọi hai cà phê sữa và chuyển khoản. Nhân viên ghi đơn và đánh dấu đã nhận 60.000đ.

### BR-565 · A6-Q01.1
Có. Thu ngân tạo đơn và xác nhận thanh toán. Phục vụ tạo đơn và gọi thêm món nhưng không xác nhận thanh toán. Cả hai có phạm vi chi nhánh và một người được giữ cả hai. Hai vai trò không có các quyền đánh dấu gạch ngang dưới đây.

| Việc | Phục vụ | Thu ngân |
|---|:---:|:---:|
| Tạo đơn, gọi thêm món | ✅ | ✅ |
| Xác nhận đã nhận tiền | — | ✅ |
| Duyệt hủy món đã gửi | — | — |
| Đổi giá | — | — |

> **V1**

Nghiệm thu đề xuất — Hà ghi món bàn 4 nhưng không đánh dấu đã trả tiền được. Thu ngân Nam làm được.

### BR-566 · A6-Q01.2
Phục vụ và Thu ngân thấy mọi đơn đang mở tại chi nhánh của mình và được làm tiếp đơn do người khác tạo. Ghi lại người thực hiện từng thao tác. Phục vụ không thấy tổng doanh thu và đơn của chi nhánh khác.

> **V1**

Nghiệm thu đề xuất — Hà nghỉ giữa ca. Nhân viên khác gọi thêm món cho bàn 4 và hệ thống ghi tên người đó.

### BR-567 · A6-Q01.3
Đặt thời điểm thanh toán theo hình thức phục vụ. Mặc định tại chỗ trả sau, mang đi trả trước. Branch Manager được đổi cho quán. Với trả trước, món chỉ được gửi pha chế sau khi xác nhận đã nhận tiền. Với trả sau, đơn không đóng được khi chưa trả tiền hoặc chưa hủy.

> **V1**

Nghiệm thu đề xuất — Đơn mang đi tại CN01 chưa vào danh sách cần làm cho đến khi Nam xác nhận đã nhận tiền.

### BR-568 · A6-Q01.4
Mỗi chi nhánh có một danh sách món cần làm dùng chung trên web, đơn cũ trước, gồm số lượng, tùy chọn, ghi chú và bàn. Phục vụ và Thu ngân được đánh dấu đã xong hoặc hoàn tác khi nhầm. Trong V1, người pha chế dùng một trong hai vai trò này. BR-693 bổ sung cách lọc theo khu chế biến.

> **V1** · Danh sách cần làm dùng chung · **Enhance** · màn hình bếp, chia trạm và in phiếu

Nghiệm thu đề xuất — Hai cà phê sữa của bàn 4 xuất hiện một lần trong danh sách và biến mất khi được đánh dấu đã xong.

### BR-569 · A6-Q01.5
Branch Manager quản lý danh sách bàn đơn giản của quán. Mỗi bàn có tối đa một đơn đang mở, trừ trường hợp tại BR-692, và hiện trống hoặc đang dùng. Đơn tại chỗ phải chọn bàn khi quán có danh sách bàn. Quán không có bàn thì không cần danh sách.

> **V1** · Danh sách bàn, chuyển sang bàn trống (BR-673) · **Enhance** · sơ đồ, đặt chỗ và gộp bàn

Nghiệm thu đề xuất — Bàn 4 đang có đơn mở. Hệ thống từ chối tạo đơn thứ hai và mở đơn hiện có.

### BR-570 · A6-Q01.6
Nhân viên được bỏ món khi chưa gửi pha chế. Sau khi gửi, việc hủy cần lý do và người có tùy chọn duyệt hủy món theo BR-516 duyệt. Người yêu cầu không được tự duyệt, trừ ngoại lệ tại BR-517. Giữ món đã hủy, lý do, người yêu cầu và người duyệt trong lịch sử đơn.

> **V1**

Nghiệm thu đề xuất — Nam yêu cầu hủy ly cà phê đang làm. Món vẫn nằm trên hóa đơn cho đến khi Lan duyệt.

### BR-571 · A6-Q01.7
Xác nhận nhận tiền cho đơn bán hàng tại chi nhánh được giao là quyền thông thường. Thu ngân dùng hạn phiên của nhân viên thông thường là 30 phút không hoạt động và tối đa 12 giờ, MFA là tùy chọn. Hoàn tiền, hủy đơn đã trả và phiếu thu chi ngoài đơn vẫn là quyền nhạy cảm. BR-577 quy định tiền ra vào ngăn kéo trong ca. Quyết định này sửa BR-508.

> **V1**

Nghiệm thu đề xuất — Nam không thao tác 20 phút và vẫn xác nhận được thanh toán. Nam không hoàn tiền được nếu thiếu quyền tương ứng và MFA.

### BR-572 · A6-Q02.1
Một ca thuộc về một thu ngân tại một chi nhánh với một ngăn tiền. Mỗi thu ngân có tối đa một ca đang mở. Hai thu ngân làm cùng lúc có hai ca và giữ tiền riêng.

> **V1** · Một thu ngân một ngăn tiền · **Enhance** · dùng chung ngăn tiền

Nghiệm thu đề xuất — Nam và Hà cùng nhận tiền buổi trưa. Tiền thiếu trong ca của Nam không xuất hiện ở ca của Hà.

### BR-573 · A6-Q02.2
Thu ngân phải có ca đang mở trước khi xác nhận bất kỳ khoản thanh toán nào, kể cả chuyển khoản. Khi mở ca phải nhập tiền đầu ca, có thể là 0đ. Tạo đơn không cần mở ca. Mọi khoản thanh toán và hoàn tiền đều ghi ca tương ứng.

> **V1**

Nghiệm thu đề xuất — Nam chưa mở ca. Nam tạo được đơn nhưng không xác nhận thanh toán được.

### BR-574 · A6-Q02.3
Thu ngân nhập số tiền đếm được trước khi hệ thống hiện số phải có và chênh lệch. Số đã gửi không sửa được. BR-717 quy định tiền chuyển vào két của quán. Liệt kê chuyển khoản riêng để đối chiếu với tài khoản ngân hàng, không tính vào tiền mặt. Bảng dưới minh họa cách tính.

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

Nghiệm thu đề xuất — Nam gửi số 2.400.000đ rồi mới thấy số phải có là 2.450.000đ.

### BR-575 · A6-Q02.4
Ghi nhận mọi khoản thừa hoặc thiếu kèm lý do. Ca vẫn đóng để thu ngân ra về. Người có tùy chọn duyệt chênh lệch ca theo BR-516 xem xét sau. Thu ngân không được duyệt ca của mình, trừ ngoại lệ tại BR-517. Hệ thống không bao giờ tự trừ lương.

> **V1** · Xem xét mọi chênh lệch · **Enhance** · ngưỡng chênh lệch

Nghiệm thu đề xuất — Nam đóng ca thiếu 50.000đ rồi ra về. Lan xem xét vào sáng hôm sau.

### BR-576 · A6-Q02.5
Đơn chưa trả vẫn mở tại quán và không chặn việc đóng ca. Khoản thanh toán tính vào ca của thu ngân thu tiền. Khi đóng ca, hiện số đơn còn mở.

> **V1**

Nghiệm thu đề xuất — Bàn 4 còn ngồi khi Nam đóng ca lúc 15:00. Hà thu 95.000đ lúc 15:30 và tính vào ca của Hà.

### BR-577 · A6-Q02.6
Được. Thu ngân ghi số tiền, thêm vào hay lấy ra và lý do. Khoản này tính ngay vào số phải có và được gửi cho người có tùy chọn duyệt phiếu chi xem xét, kể cả sau khi đóng ca. Nếu bị từ chối, số tiền trở thành một phần chênh lệch của ca. Đây là khai báo của ca, không phải phiếu chi. Người có quyền tương ứng tạo phiếu chi sau khi được duyệt.

> **V1**

Nghiệm thu đề xuất — Nam lấy 50.000đ mua đá. Lan từ chối vì không có hóa đơn và ca thiếu thêm 50.000đ.

### BR-578 · A6-Q02.7
Ca vẫn mở. Nhắc thu ngân và Branch Manager sau giờ chốt ngày. Branch Manager được kiểm đếm và đóng thay, nhật ký ghi tên cả hai người. Thu ngân không mở được ca mới khi ca cũ còn mở. Doanh thu tính theo thời điểm thanh toán và giờ chốt tại BR-37, không theo lúc đóng ca.

> **V1**

Nghiệm thu đề xuất — Nam quên đóng ca ngày 5. Lan kiểm đếm và đóng thay ngày 6. Doanh thu vẫn thuộc ngày 5.

### BR-579 · A6-Q03.1
Chi nhánh đã kích hoạt có trạng thái mở, tạm dừng hoặc đóng. Tách các trạng thái này khỏi vòng đời, theo bảng dưới. Trong V1, tại chỗ và mang đi dùng chung một trạng thái.

| Nhóm trạng thái | Trả lời câu hỏi | Giá trị |
|---|---|---|
| Vòng đời | Chi nhánh này có tồn tại để kinh doanh không? | Bản nháp, đã kích hoạt, lưu trữ |
| Vận hành | Ngay lúc này có nhận khách không? | Mở, tạm dừng, đóng |

> **V1** · Ba trạng thái vận hành · **Enhance** · trạng thái theo kênh

Nghiệm thu đề xuất — CN01 mất điện. Quán chuyển sang tạm dừng và vẫn là chi nhánh đã kích hoạt.

### BR-580 · A6-Q03.2
Chi nhánh tự mở và đóng theo giờ hoạt động. Branch Manager được mở thêm giờ, đóng sớm hoặc tạm dừng kèm lý do. Mở thêm giờ hoặc đóng sớm có hiệu lực đến lần chuyển trạng thái kế tiếp theo giờ hoạt động. Tạm dừng kéo dài đến khi người có quyền mở lại.

> **V1** · Giờ theo tuần và thay đổi bằng tay · **Enhance** · lịch ngày lễ

Nghiệm thu đề xuất — Lan mở thêm giờ cho CN01 đến 23:00 tối nay. Hôm sau quán vẫn đóng lúc 22:00.

### BR-581 · A6-Q03.3
Từ chối đơn mới và món gọi thêm. Vẫn làm xong món đã gửi, thu tiền, hủy món có duyệt, đóng ca, nhập xuất kho và sửa cấu hình. Máy chủ áp dụng quy tắc này cho mọi kênh và yêu cầu API.

> **V1**

Nghiệm thu đề xuất — CN01 tạm dừng khi còn ba bàn. Cả ba bàn trả tiền được nhưng không gọi thêm nước được.

### BR-582 · A6-Q03.4
Báo mất kết nối và ngừng gửi. Không lưu đơn trên thiết bị để gửi sau. Quán được ghi đơn ra giấy. Khi có mạng, thu ngân kiểm tra đơn đã có trên hệ thống chưa, rồi nhập bù kèm lý do. Chỉ nhập bù cho ngày kinh doanh hiện tại hoặc ngày liền trước, trừ khi BR-629 nới giới hạn sau sự cố của nền tảng, và luôn đánh dấu rõ. Cách ghi theo bảng dưới.

| Đơn nhập bù | Cách ghi |
|---|---|
| Giờ thực tế | Do thu ngân nhập |
| Giờ nhập | Do hệ thống ghi |
| Giá | Giá có hiệu lực tại giờ thực tế |
| Ngày kinh doanh | Theo giờ thực tế |
| Ca | Ca của thu ngân đã nhận tiền (BR-586) |

> **V1**

Nghiệm thu đề xuất — Đơn ghi giấy lúc 19:20 được nhập lúc 20:15. Đơn dùng giá lúc 19:20 và hiện là đơn nhập bù.

### BR-583 · A6-Q03.5
Khi tạm dừng phải nhập lý do và giờ dự kiến mở lại. Hiển thị cả hai cho Brand Admin và Organization Admin và gửi thông báo. Nhắc Branch Manager khi quá giờ dự kiến mà quán vẫn tạm dừng.

> **V1** · Thông báo nội bộ · **Enhance** · thông báo cho khách

Nghiệm thu đề xuất — CN01 dự kiến mở lại lúc 20:00. Lúc 20:01 Lan được nhắc rằng quán vẫn đang tạm dừng.

### BR-584 · A6-Q03.6
Chỉ người đã có sẵn vai trò hoặc tùy chọn duyệt cần thiết mới được xử lý. Organization Admin được gán nhiều Branch Manager cho một quán hoặc cấp riêng một tùy chọn duyệt cho ca trưởng. Không tự chuyển quyền theo thâm niên. Cảnh báo Organization Admin khi chi nhánh không có ai hoặc chỉ có một người duyệt được việc hủy món.

> **V1** · Cấp quyền sẵn từ trước · **Enhance** · người thay thế tạm thời

Nghiệm thu đề xuất — Lan vắng mặt. Hà là ca trưởng có tùy chọn duyệt hủy món và duyệt yêu cầu của Nam.

### BR-585 · A6-Q03.7
Sau giờ chốt, tạo bản tổng kết cho Branch Manager gồm các số tiền bán và hoàn tiền trong BR-782, ca chưa đóng, đơn chưa trả, chênh lệch ca chờ duyệt và đơn nhập bù. Cập nhật lại khi có dữ liệu bổ sung cho ngày đó. Không khóa dữ liệu và không chặn ngày sau bắt đầu. BR-726 quy định riêng việc khóa sổ tháng.

> **V1** · Tổng kết ngày · **Enhance** · khóa ngày đã chốt

Nghiệm thu đề xuất — Lan nghỉ ốm. CN01 vẫn mở cửa sáng hôm sau và bản tổng kết cho thấy còn một ca chưa đóng.

### BR-586 · A6-R01
Đơn nhập bù ghi rõ thu ngân đã nhận tiền và tính vào ca của người đó. Nếu ca đã đóng, tính lại chênh lệch và gửi xem xét lại. Ghi riêng người nhập đơn. Quyết định này sửa dòng ca trong BR-582.

> **V1**

Nghiệm thu đề xuất — Hà nhập đơn mà Nam đã nhận 60.000đ. Khoản này tính vào ca của Nam, ca của Hà không đổi.

### BR-587 · A6-R02
Thu ngân yêu cầu hoàn tiền kèm lý do. Người có tùy chọn duyệt hoàn tiền theo BR-516 duyệt. Người yêu cầu không được tự duyệt, trừ ngoại lệ tại BR-517. Tiền mặt hoàn lại trừ vào ca đang mở của người yêu cầu. Giữ khoản thanh toán gốc và liên kết khoản hoàn với khoản đó. BR-706 quy định hoàn một phần và hoàn bằng chuyển khoản.

> **V1**

Nghiệm thu đề xuất — Khách mang đi nhận sai món. Nam yêu cầu hoàn 30.000đ và chỉ trả tiền sau khi Lan duyệt.

### BR-588 · A6-R03
Khi Organization Admin gán Branch Manager, hệ thống gợi ý bộ "Duyệt tại quán" tại BR-729. Organization Admin xác nhận hoặc bỏ từng mục, không cấp gì khi chưa xác nhận. Danh sách thiết lập tại BR-557 báo chi nhánh chưa có người duyệt nhưng không chặn kích hoạt.

> **V1**

Nghiệm thu đề xuất — Lan được gán Branch Manager CN02. Quản trị viên giữ hai tùy chọn được gợi ý và bỏ quyền duyệt hoàn tiền.

### BR-589 · A7-Q01.1
Dùng tạm dừng dài ngày kèm ngày dự kiến mở lại. Nhân viên, vai trò, cấu hình và tồn kho giữ nguyên. Không gửi nhắc nhở tại BR-583 trước ngày dự kiến. Chỉ lưu trữ chi nhánh ngừng kinh doanh.

> **V1**

Nghiệm thu đề xuất — CN02 đóng hai tháng để sửa và mở lại với cùng mã, nhân viên và báo cáo.

### BR-590 · A7-Q01.2
Chặn lưu trữ cho đến khi xong các việc dưới đây, hiện từng việc còn lại và vai trò phụ trách. Riêng khi đóng quán, V1 cho phép chuyển tồn về kho đang cấp hàng cho quán, hoặc kho khác cùng doanh nghiệp nếu không có kho cấp. Quyết định này sửa BR-75. BR-761 giới hạn trong các kho cùng chủ thể pháp lý. Lưu trữ kho riêng của quán theo BR-78 khi kho đã trống.

| Việc còn lại | Cách xử lý |
|---|---|
| Đơn chưa trả | Thu tiền hoặc hủy có duyệt |
| Ca chưa đóng | Kiểm đếm và đóng |
| Chênh lệch, hoàn tiền và việc chờ duyệt khác | Duyệt hoặc từ chối |
| Tồn kho của quán | Chuyển đi hoặc ghi hao hụt có duyệt |
| Phiếu điều chuyển đang đi | Nhận hoặc trả về |

> **V1**

Nghiệm thu đề xuất — CN02 còn 20 kg cà phê. Hệ thống từ chối lưu trữ cho đến khi K01 nhận hàng hoặc ghi hao hụt đã duyệt.

### BR-591 · A7-Q01.3
Chỉ Organization Admin được lưu trữ chi nhánh, có xác minh riêng và lý do. Brand Admin và Branch Manager được đề nghị và xử lý việc còn lại trong quyền của mình. Thông báo cho mọi quản trị viên của doanh nghiệp.

> **V1** · Từng chi nhánh · **Enhance** · lên lịch và lưu trữ hàng loạt

Nghiệm thu đề xuất — Lan là Branch Manager CN02 đề nghị lưu trữ. Chưa có gì thay đổi cho đến khi Organization Admin xác minh và xác nhận.

### BR-592 · A7-Q01.4
Kết thúc vai trò và tùy chọn chỉ thuộc chi nhánh đó vào ngày lưu trữ. Giữ phân công khác, vai trò có phạm vi rộng hơn và quan hệ làm việc. Nhắc HR về nhân viên không còn phân công nào.

> **V1**

Nghiệm thu đề xuất — Hà làm tại CN01 và CN02. Sau khi lưu trữ CN02, Hà vẫn giữ vai trò tại CN01.

### BR-593 · A7-Q01.5
Vai trò có phạm vi thương hiệu hoặc doanh nghiệp được xem, chỉ đọc, trong quyền sẵn có. Báo cáo các kỳ cũ vẫn tính chi nhánh này. Từ chối đơn mới, biến động kho và thay đổi cấu hình. Điều chỉnh bản ghi cũ theo quy tắc của module liên quan.

> **V1**

Nghiệm thu đề xuất — Báo cáo năm trước của thương hiệu vẫn có doanh thu CN02. Thu ngân cũ của CN02 không mở được nữa.

### BR-594 · A7-Q01.6
Organization Admin đưa chi nhánh về bản nháp với mã và lịch sử cũ. Phải qua danh sách thiết lập, cấp vai trò mới và kích hoạt lại. Không tự khôi phục vai trò hoặc tùy chọn cũ (BR-496).

> **V1**

Nghiệm thu đề xuất — CN02 mở lại sau một năm. Quản lý cũ đã nghỉ việc không có lại quyền truy cập.

### BR-595 · A7-Q01.7
Organization Admin chỉ lưu trữ thương hiệu sau khi mọi chi nhánh đã được lưu trữ. Menu, món và giá của thương hiệu chuyển sang chỉ xem. Kết thúc vai trò chỉ thuộc thương hiệu đó.

> **V1** · Sau khi lưu trữ mọi chi nhánh · **Enhance** · chuyển chi nhánh sang thương hiệu khác (BR-41)

Nghiệm thu đề xuất — Brand B còn CN04 đang hoạt động. Hệ thống từ chối lưu trữ Brand B và chỉ ra CN04.

### BR-596 · A7-Q02.1
Chỉ khi doanh nghiệp yêu cầu, quá hạn phí dịch vụ, vi phạm điều khoản dịch vụ hoặc có sự cố bảo mật. Ghi lý do, người thực hiện và phạm vi. Thông báo cho các Organization Admin và đầu mối chủ sở hữu đã xác minh. Doanh nghiệp xem được lý do và cách khắc phục. BR-796 bổ sung trường hợp hết dùng thử mà chưa ký dịch vụ.

> **V1**

Nghiệm thu đề xuất — Platform Admin tạm ngưng Mây Coffee mà không chọn lý do. Hệ thống từ chối.

### BR-597 · A7-Q02.2
Báo trước 7 ngày rồi chuyển doanh nghiệp sang chỉ xem. Từng chi nhánh chuyển sau giờ chốt ngày của mình, không chuyển giữa giờ bán. Ở trạng thái chỉ xem, từ chối đơn và chứng từ mới. Vẫn cho xem, thu tiền đơn đang mở, đóng ca đang mở và xuất toàn bộ theo BR-538. Khôi phục bình thường khi đã thanh toán. Không giữ dữ liệu để đòi phí. BR-612 quy định trường hợp doanh nghiệp không bao giờ thanh toán.

> **V1** · Báo trước rồi chỉ xem · **Enhance** · nhắc tự động theo gói dịch vụ

Nghiệm thu đề xuất — Thời hạn báo trước hết lúc trưa ngày 10. CN01 vẫn bán và chuyển sang chỉ xem sau giờ chốt đêm đó.

### BR-598 · A7-Q02.3
Chặn ngay tài khoản hoặc phạm vi bị ảnh hưởng, không cần báo trước. Chỉ chặn cả doanh nghiệp khi không khoanh vùng hẹp hơn được và ghi rõ vì sao. Báo ngay cho các Organization Admin và đầu mối chủ sở hữu. Khôi phục theo BR-496 và BR-468.

> **V1**

Nghiệm thu đề xuất — Tài khoản của Lan bị chiếm. Tài khoản bị chặn, mọi phiên kết thúc và các chi nhánh vẫn bán hàng.

### BR-599 · A7-Q02.4
Organization Admin yêu cầu đóng với xác minh riêng. Đầu mối chủ sở hữu đã xác minh xác nhận theo cách tại BR-541. Khi hai vai là cùng một người, người đó xác minh riêng và thời gian chờ tại BR-601 cho phép hủy. Thông báo cho mọi quản trị viên. Nền tảng chỉ đóng doanh nghiệp theo BR-612. BR-807 quy định trường hợp doanh nghiệp đang bị hạn chế.

> **V1**

Nghiệm thu đề xuất — Yêu cầu đóng được gửi từ tài khoản bị chiếm. Đầu mối chủ sở hữu Nam từ chối và không có gì thay đổi.

### BR-600 · A7-Q02.5
Lưu trữ mọi chi nhánh theo BR-590 và mời xuất toàn bộ dữ liệu. Doanh nghiệp được từ chối xuất, lựa chọn đó được ghi lại. Giải thích rằng sau khi đóng, doanh nghiệp phải tự giữ hồ sơ mà pháp luật yêu cầu. Phí dịch vụ chưa trả xử lý theo hợp đồng, không chặn việc đóng hoặc xuất dữ liệu.

> **V1** · Xuất file · **Enhance** · chuyển thẳng sang nhà cung cấp khác

Nghiệm thu đề xuất — Mây Coffee nợ một tháng phí. Doanh nghiệp vẫn xuất được dữ liệu và yêu cầu đóng.

### BR-601 · A7-Q02.6
Sau khi xác nhận, giữ doanh nghiệp ở trạng thái chỉ xem trong 30 ngày. Chỉ Organization Admin được truy cập để xem, xuất dữ liệu hoặc hủy yêu cầu. Khi hủy, doanh nghiệp hoạt động trở lại và từng chi nhánh đã lưu trữ vẫn phải mở lại theo BR-594. Hết 30 ngày, doanh nghiệp đã đóng và không ai trong doanh nghiệp còn quyền truy cập. BR-607 quy định cách xử lý dữ liệu. BR-804 tạm dừng thời gian chờ khi khóa vì tranh chấp.

> **V1**

Nghiệm thu đề xuất — Ngày thứ 20, quản trị viên hủy yêu cầu. Mây Coffee dùng lại được và CN01 trở về bản nháp khi mở lại.

### BR-602 · A7-Q02.7
Kết thúc mọi tư cách thành viên trong doanh nghiệp đã đóng. Tài khoản cá nhân và tư cách thành viên tại doanh nghiệp khác vẫn có hiệu lực (BR-267). Bỏ doanh nghiệp đã đóng khỏi danh sách chọn của người dùng và từ chối các liên kết cũ.

> **V1**

Nghiệm thu đề xuất — Hà cũng làm tại Lá Tea. Sau khi Mây Coffee đóng, Hà đăng nhập và chỉ thấy Lá Tea.

### BR-603 · A7-Q03.1
Nền tảng đặt một thời hạn cho từng loại bản ghi và áp dụng cho mọi doanh nghiệp, bắt đầu với các giá trị dưới đây. Các giá trị này là tạm thời cho đến khi rà soát pháp lý trước khi phát hành, nền tảng có thể điều chỉnh sau đó. Từng module nêu thời hạn cho loại bản ghi mới của mình.

| Loại bản ghi | Thời hạn |
|---|---|
| Chứng từ tài chính, đơn hàng, thanh toán, ca, biến động kho | 10 năm từ khi kết thúc năm tài chính |
| Liên hệ cá nhân của nhân viên đã nghỉ | 30 ngày sau khi nghỉ việc |
| Liên hệ khách hàng trên đơn | 90 ngày sau khi hoàn tất đơn, rồi ẩn danh |
| Lời mời chưa kích hoạt | 30 ngày sau khi hết hạn |
| Chi nhánh nháp chưa dùng | Đến khi doanh nghiệp xóa |

> **V1** · Thời hạn cố định theo loại bản ghi · **Enhance** · thời hạn dài hơn do doanh nghiệp chọn

Nghiệm thu đề xuất — Chín mươi ngày sau khi hoàn tất đơn, số điện thoại không còn, món và số tiền vẫn giữ.

### BR-604 · A7-Q03.2
Giữ 10 năm từ khi kết thúc năm tài chính của chứng từ, không tách nhóm ngắn hơn. Doanh nghiệp tự lưu ngoài hệ thống những hồ sơ mà pháp luật yêu cầu giữ vĩnh viễn. Lưu trữ chi nhánh không rút ngắn thời hạn.

> **V1**

Nghiệm thu đề xuất — CN02 được lưu trữ năm 2027. Các khoản thanh toán năm 2026 vẫn tra cứu được đến hết năm 2036.

### BR-605 · A7-Q03.3
Ba mươi ngày sau khi nghỉ việc, xóa thông tin cá nhân không còn cần như liên hệ cá nhân và địa chỉ nhà. Giữ tên, mã nhân viên, thời gian làm việc, thao tác trên chứng từ và hồ sơ pháp luật yêu cầu, mỗi loại theo thời hạn riêng. Quay lại trong 30 ngày thì dùng lại thông tin sẵn có. Tài khoản cá nhân trên nền tảng là phần riêng (BR-267).

> **V1**

Nghiệm thu đề xuất — Hà đã nghỉ hai tháng. Địa chỉ nhà đã bị xóa và các khoản thanh toán cũ vẫn cho biết ai xác nhận.

### BR-606 · A7-Q03.4
Mỗi bên xử lý phần dữ liệu mình giữ, theo bảng dưới, sau khi xác minh người yêu cầu. Câu trả lời nêu phần đã xóa, phần còn giữ và lý do. Bên này không xóa hoặc tiết lộ dữ liệu của bên khác. Thời hạn trả lời do rà soát pháp lý xác định.

| Người yêu cầu | Dữ liệu | Bên xử lý |
|---|---|---|
| Nhân viên | Hồ sơ nhân viên tại doanh nghiệp | Doanh nghiệp đó |
| Chủ tài khoản | Tài khoản cá nhân trên nền tảng | Nền tảng |
| Khách hàng | Liên hệ ghi trên đơn | Doanh nghiệp nhận đơn |

> **V1** · Người phụ trách xử lý yêu cầu · **Enhance** · cổng tự phục vụ

Nghiệm thu đề xuất — Hà yêu cầu Mây Coffee xóa tất cả. Câu trả lời giải thích rằng chứng từ thanh toán được giữ và không nhắc đến việc Hà làm tại Lá Tea.

### BR-607 · A7-Q03.5
Khóa dữ liệu 90 ngày sau khi đóng. Không ai trong doanh nghiệp còn quyền truy cập. Trong thời gian này, đầu mối chủ sở hữu đã xác minh được nhận một bản xuất toàn bộ qua cách xác nhận tại BR-541. Báo lần cuối trước khi xóa, rồi xóa dữ liệu của doanh nghiệp. Chỉ giữ phần nền tảng cần để chứng minh hợp đồng, việc đóng và việc xóa.

> **V1**

Nghiệm thu đề xuất — Ngày thứ 60, Nam yêu cầu bản xuất. Nam nhận được file và dữ liệu vẫn bị xóa sau ngày thứ 90.

### BR-608 · A7-Q03.6
Không sửa bản sao lưu. Mỗi bản hết hạn sau 30 ngày. Sau khi khôi phục từ bản sao lưu, áp dụng lại mọi lần xóa đã thực hiện từ thời điểm sao lưu trước khi mở cho người dùng.

> **V1**

Nghiệm thu đề xuất — Khôi phục bản sao lưu cách đây mười ngày. Địa chỉ đã xóa năm ngày trước không xuất hiện lại.

### BR-609 · A7-Q03.7
Xóa tự động theo lịch. Organization Admin được đặt lệnh giữ lại cho bản ghi cụ thể khi có tranh chấp hoặc yêu cầu của cơ quan có thẩm quyền, kèm lý do. Bản ghi đang được giữ lại không bị xóa, BR-611 giới hạn thời gian của lệnh. Nhật ký ghi loại bản ghi, số lượng và thời gian mỗi lần xóa, không ghi nội dung đã xóa.

> **V1** · Xóa theo lịch có lệnh giữ lại · **Enhance** · giấy xác nhận đã xóa

Nghiệm thu đề xuất — Khoản thiếu trong ca của Nam đang tranh chấp. Lệnh giữ lại giữ hồ sơ ca đó quá thời hạn thông thường.

### BR-610 · A7-R01
Người dùng được đóng tài khoản khi không còn tư cách thành viên nào hiệu lực. Tài khoản không có tư cách thành viên hiệu lực và không đăng nhập trong 24 tháng được báo trước, 30 ngày sau thì xóa. Đăng nhập trong thời gian đó thì giữ lại tài khoản. Hồ sơ tại các doanh nghiệp giữ tên và mã riêng theo thời hạn của mình. Mốc 24 tháng chờ rà soát pháp lý cùng BR-603.

> **V1**

Nghiệm thu đề xuất — Hà không làm ở đâu trong 24 tháng. Hệ thống gửi thông báo, không ai đăng nhập và tài khoản bị xóa sau 30 ngày.

### BR-611 · A7-R02
Xem lại mỗi lệnh giữ lại sau 180 ngày. Organization Admin gia hạn kèm lý do. Sau hai lần nhắc không có trả lời, lệnh kết thúc và việc xóa trở lại bình thường. Lệnh theo yêu cầu của cơ quan có thẩm quyền chỉ kết thúc khi yêu cầu đó kết thúc.

> **V1**

Nghiệm thu đề xuất — Tranh chấp về một ca đã xong và không ai gia hạn. Sau hai lần nhắc, ca đó theo thời hạn thông thường.

### BR-612 · A7-R03
Sau 90 ngày chỉ xem theo BR-597, gửi thông báo đóng trước 30 ngày cho các Organization Admin và đầu mối chủ sở hữu. Nếu vẫn chưa thanh toán, nền tảng đóng doanh nghiệp và áp dụng BR-607. Thanh toán trước ngày đó thì hoạt động trở lại. Vẫn xuất được dữ liệu cho đến ngày đóng. Điều khoản dịch vụ phải nêu rõ quy tắc này trước khi phát hành. BR-802 áp dụng cùng các mốc này khi hết dùng thử mà chưa ký dịch vụ. BR-805 tạm dừng các mốc này khi khóa vì tranh chấp.

> **V1**

Nghiệm thu đề xuất — Mây Coffee thanh toán vào ngày thứ 25 của thông báo. Doanh nghiệp hoạt động trở lại và không mất dữ liệu.

### BR-613 · A8-Q01.1
Hiển thị nhật ký theo vai trò và phạm vi, theo bảng dưới. Đọc được một dòng nhật ký về giao dịch không cấp quyền mở toàn bộ chứng từ hoặc báo cáo. Nhân viên nền tảng chỉ đọc nhật ký của doanh nghiệp qua BR-535 hoặc BR-536.

| Người đọc | Nội dung |
|---|---|
| Organization Admin | Đăng nhập, phân quyền, bảo mật, cấu hình doanh nghiệp, xuất dữ liệu, truy cập của nền tảng |
| Brand Admin | Thay đổi thương hiệu, menu và giá trong phạm vi |
| Branch Manager | Hủy món, hoàn tiền, ca và tạm dừng tại chi nhánh |
| Accountant | Thay đổi chứng từ tài chính trong phạm vi |
| Mỗi người dùng | Hoạt động đăng nhập của chính mình |

> **V1** · Vai trò hiện có theo phạm vi · **Enhance** · vai trò kiểm soát viên riêng

Nghiệm thu đề xuất — Lan ở CN01 thấy các lần hủy món tại CN01, không thấy việc đình chỉ nhân viên ở CN03.

### BR-614 · A8-Q01.2
Không ai được sửa hoặc xóa sớm nhật ký, kể cả Organization Admin và nhân viên nền tảng. Đính chính bằng một dòng mới. Nhật ký chỉ tự động bị xóa khi hết hạn lưu, trừ khi đang có lệnh giữ lại.

> **V1**

Nghiệm thu đề xuất — Quản trị viên gọi API để xóa dòng ghi việc tự cấp vai trò. Máy chủ từ chối.

### BR-615 · A8-Q01.3
Ghi một danh sách cố định các sự kiện quan trọng, theo bảng dưới. Mỗi dòng theo BR-515, nêu người thực hiện, thời gian, phạm vi và kết quả. Từng module bổ sung sự kiện quan trọng của mình vào danh sách.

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

Nghiệm thu đề xuất — Giá cà phê sữa đổi từ 30.000đ thành 3.000đ. Nhật ký cho biết ai đề xuất, ai duyệt và lúc nào.

### BR-616 · A8-Q01.4
Giữ nhật ký truy cập và bảo mật 2 năm. Giữ lịch sử thay đổi của chứng từ bằng thời hạn của chính chứng từ đó theo BR-603. Các thời hạn này cũng chờ rà soát pháp lý. Sau khi doanh nghiệp đóng, nhật ký theo BR-607.

> **V1**

Nghiệm thu đề xuất — Phiếu chi sửa năm 2026 vẫn có lịch sử thay đổi vào năm 2035. Lần đăng nhập năm 2026 không còn trong nhật ký.

### BR-617 · A8-Q01.5
Hiện giá trị cũ và mới, che dữ liệu cá nhân và thay dữ liệu L4 bằng ghi chú đã thay đổi. Các ví dụ dưới đây áp dụng cho mọi người đọc. Không lưu giá trị đầy đủ trong nhật ký.

| Thay đổi | Hiển thị |
|---|---|
| Giá bán | 30.000đ → 3.000đ |
| Điện thoại cá nhân | `******6789` → `******1234` |
| CCCD | Đã thay đổi |

> **V1**

Nghiệm thu đề xuất — HR sửa điện thoại của nhân viên. Nhật ký chỉ hiện bốn số cuối trước và sau khi sửa.

### BR-618 · A8-Q01.6
Chỉ Organization Admin được xuất nhật ký, theo khoảng thời gian đã chọn và có xác minh riêng. File xuất che dữ liệu như trên màn hình và việc xuất cũng được ghi lại. Người đọc khác chỉ xem và lọc trên màn hình.

> **V1** · Xuất file · **Enhance** · gửi nhật ký sang hệ thống khác

Nghiệm thu đề xuất — Branch Manager Lan lọc được các lần hoàn tiền tại CN01 trên màn hình nhưng không có thao tác xuất.

### BR-619 · A8-Q01.7
Gửi các cảnh báo cố định dưới đây cho mọi Organization Admin. Khi doanh nghiệp chỉ có một quản trị viên, gửi thêm cho đầu mối chủ sở hữu, vì tài khoản đó có thể là tài khoản bị chiếm. Cảnh báo không chứa dữ liệu kinh doanh. Không ai trong doanh nghiệp tắt được các cảnh báo này. Cảnh báo được gửi đến email đã khai báo (BR-815).

| Cảnh báo | Ví dụ |
|---|---|
| Quản trị viên | Thêm hoặc gỡ Organization Admin |
| Bảo mật đăng nhập | Xóa MFA hoặc dùng thiết bị mới trên tài khoản quản trị |
| Ngoại lệ | Dùng ngoại lệ quản trị viên duy nhất |
| Thao tác lớn | Yêu cầu xuất toàn bộ hoặc đóng doanh nghiệp |
| Nền tảng | Mở truy cập khẩn cấp |

> **V1** · Cảnh báo cố định · **Enhance** · cảnh báo do doanh nghiệp chọn và phát hiện bất thường

Nghiệm thu đề xuất — Mây Coffee có một quản trị viên. MFA của tài khoản đó bị xóa và đầu mối chủ sở hữu Nam nhận được cảnh báo.

### BR-620 · A8-Q02.1
Dùng ba vai trò nền tảng theo bảng dưới, trên tài khoản tách khỏi tài khoản nghiệp vụ (BR-272). Một người được giữ nhiều vai trò, nhưng mọi việc cần duyệt đều phải có hai người khác nhau. Nền tảng phải có ít nhất hai người đủ điều kiện trước khi phát hành. BR-803 phân công sự cố, bảo trì và khôi phục thử.

| Vai trò | Được làm | Không được làm |
|---|---|---|
| Platform Admin | Tạo, tạm ngưng và đóng doanh nghiệp theo quy tắc, đề xuất nhân sự | Mặc định xem dữ liệu kinh doanh hoặc tự duyệt yêu cầu của mình |
| Hỗ trợ (Support) | Hướng dẫn người dùng, dùng quyền hỗ trợ được cấp | Sửa dữ liệu kinh doanh hoặc mở truy cập khẩn cấp |
| Người duyệt (Reviewer) | Duyệt truy cập khẩn cấp, khôi phục, sửa dữ liệu và bổ nhiệm nhân sự | Tự duyệt yêu cầu của mình |

> **V1** · Ba vai trò · **Enhance** · nhóm hỗ trợ theo khu vực

Nghiệm thu đề xuất — Nhân viên Hỗ trợ gọi API để đóng một doanh nghiệp. Máy chủ từ chối.

### BR-621 · A8-Q02.2
Platform Admin đề xuất thay đổi vai trò, một Người duyệt khác duyệt. Mọi tài khoản nền tảng dùng MFA chống lừa đảo (BR-446). Thu hồi quyền của người nghỉ việc ngay trong ngày. Tạo hai tài khoản đầu tiên khi triển khai hệ thống và ghi lại người chấp thuận.

> **V1** · Bổ nhiệm cần hai người · **Enhance** · quyền tạm thời cho nhân sự

Nghiệm thu đề xuất — Platform Admin đề xuất vai trò Hỗ trợ cho đồng nghiệp mới. Quyền chỉ có hiệu lực sau khi người khác duyệt.

### BR-622 · A8-Q02.3
Đầu mối chủ sở hữu xác nhận qua điện thoại hoặc email đã xác minh. Nền tảng đối chiếu bằng chứng dưới đây. Một Platform Admin và một Người duyệt là hai người khác nhau cùng duyệt. Báo cho quản trị viên cũ và chờ 24 giờ, sau đó cấp quyền cho quản trị viên mới và thu hồi quyền cũ. Nếu tài khoản cũ có thể đã bị chiếm, chặn trước theo BR-598. Nếu không liên hệ được đầu mối chủ sở hữu hoặc có người phản đối, xử lý như tranh chấp theo BR-624. BR-806 quy định trường hợp khóa vì tranh chấp trong lúc chờ. Trong V1, BR-815 chỉ dùng email làm liên hệ.

| Loại hình | Bằng chứng đối chiếu |
|---|---|
| Công ty | Giấy đăng ký doanh nghiệp và giấy tờ người đại diện |
| Hộ kinh doanh | Giấy đăng ký hộ kinh doanh và giấy tờ chủ hộ |
| Cá nhân | Giấy tờ tùy thân và thông tin thanh toán dịch vụ trước đây |

> **V1** · Quy trình xác minh thủ công · **Enhance** · công cụ quản lý vụ việc

Nghiệm thu đề xuất — Một người gọi lúc 21:00 và nhận là chủ Mây Coffee. Không có gì thay đổi vì đầu mối chủ sở hữu chưa xác nhận.

### BR-623 · A8-Q02.4
Chỉ dùng bản chụp để kiểm tra một vụ việc. Mã hóa như dữ liệu L4 và chỉ người xử lý vụ việc được xem. Xóa 30 ngày sau khi xong việc. Chỉ giữ loại giấy tờ, người kiểm tra, ngày và kết quả.

> **V1**

Nghiệm thu đề xuất — Vụ khôi phục đã xong 40 ngày. Hồ sơ cho biết đã kiểm tra giấy tờ tùy thân và bản chụp không còn.

### BR-624 · A8-Q02.5
Chỉ khóa các thao tác ảnh hưởng lớn dưới đây và giữ kinh doanh hằng ngày bình thường. Nền tảng không phân xử ai là chủ. Mở khóa khi các bên thống nhất bằng văn bản hoặc có quyết định của cơ quan có thẩm quyền. Việc khóa hoặc mở khóa cần hai người của nền tảng và được báo cho mọi bên đã biết. BR-635 quy định bằng chứng và thời hạn.

| Bị khóa | Vẫn hoạt động |
|---|---|
| Đổi đầu mối chủ sở hữu | Đơn hàng và thanh toán |
| Xuất toàn bộ dữ liệu | Nhập xuất kho |
| Đóng doanh nghiệp | Phân công nhân viên và cấp vai trò thông thường |
| Thêm hoặc gỡ Organization Admin | Báo cáo theo quyền hiện có |

> **V1**

Nghiệm thu đề xuất — Hai người góp vốn tranh chấp Mây Coffee. CN01 vẫn bán hàng và yêu cầu xuất toàn bộ bị từ chối.

### BR-625 · A8-Q02.6
Viết phương án sửa và lý do, để một Người duyệt khác duyệt, chạy thử trên bản sao và sao lưu trước khi chạy thật. Ghi số bản ghi và giá trị trước, sau theo BR-617. Báo cho từng doanh nghiệp bị ảnh hưởng. Sửa chứng từ tài chính đã phát hành bằng bút toán điều chỉnh và giữ nguyên số gốc.

> **V1**

Nghiệm thu đề xuất — Lỗi phần mềm nhân đôi một phiếu nhập. Việc sửa tạo một bút toán điều chỉnh và K01 thấy lý do số dư thay đổi.

### BR-626 · A8-Q02.7
Organization Admin chỉ xác nhận người đó đang làm việc tại doanh nghiệp. Bộ phận hỗ trợ của nền tảng xác minh danh tính, một Người duyệt duyệt, hệ thống báo đến điện thoại và email cũ. Sau 24 giờ không có phản đối, đặt lại phương thức đăng nhập và kết thúc mọi phiên cũ. Organization Admin không bao giờ trực tiếp đặt lại tài khoản cá nhân (BR-453). Người không thuộc doanh nghiệp nào chỉ qua bước xác minh danh tính. Trong V1, BR-815 chỉ gửi thông báo qua email.

> **V1** · Khôi phục có hỗ trợ · **Enhance** · xác minh danh tính điện tử

Nghiệm thu đề xuất — Có người giả làm Hà. Hà thật thấy thông báo ở email cũ và phản đối, việc đặt lại dừng lại.

### BR-627 · A8-Q03.1
Xếp mỗi sự cố vào một trong ba mức dưới đây. Phản hồi đầu tiên nghĩa là đã có người cụ thể nhận xử lý và báo tình trạng, chưa phải đã sửa xong. Mức nghiêm trọng cần có lịch trực luân phiên trước khi phát hành.

| Mức | Ví dụ | Phản hồi đầu tiên |
|---|---|---|
| Nghiêm trọng | Lộ dữ liệu, mất dữ liệu hoặc không chi nhánh nào bán được | 1 giờ, cả ngày lẫn đêm |
| Lớn | Hỏng một chức năng chính, ví dụ đóng ca | 4 giờ, trong khung 07:00–22:00 |
| Nhỏ | Lệch cột trên báo cáo | Ngày làm việc kế tiếp |

> **V1** · Ba mức · **Enhance** · cam kết dịch vụ theo gói

Nghiệm thu đề xuất — Lúc 02:30 không chi nhánh nào đăng nhập được. Người trực nhận xử lý trước 03:30.

### BR-628 · A8-Q03.2
Tối đa 15 phút. Báo cho từng doanh nghiệp bị ảnh hưởng khoảng thời gian bị mất để quán nhập bù theo BR-582. Thiết kế kỹ thuật phải xác nhận mục tiêu này trước khi đưa vào điều khoản dịch vụ.

> **V1**

Nghiệm thu đề xuất — Máy chủ hỏng lúc 12:15. Dữ liệu được khôi phục đến 12:00 hoặc muộn hơn và quán nhập lại các đơn bị thiếu.

### BR-629 · A8-Q03.3
Phục hồi việc ghi đơn, thu tiền và ca trong 4 giờ. Báo cáo và xuất dữ liệu có thể phục hồi sau. Trong lúc chờ, quán ghi giấy. Khi ngừng dịch vụ kéo dài qua một ngày kinh doanh, nền tảng nới giới hạn nhập bù tại BR-582 cho các chi nhánh bị ảnh hưởng. Thiết kế kỹ thuật phải xác nhận mục tiêu này trước khi đưa vào điều khoản dịch vụ.

> **V1** · Phục hồi trong 4 giờ · **Enhance** · hệ thống dự phòng ở khu vực khác

Nghiệm thu đề xuất — Sự cố bắt đầu lúc 12:15. Thu ngân xác nhận thanh toán lại được trước 16:15, báo cáo có lại vào buổi tối.

### BR-630 · A8-Q03.4
Mã hóa bản sao lưu và để ở nơi khác, với quyền truy cập tách khỏi hệ thống chính. 90 ngày khôi phục thử một lần, ghi thời gian thực hiện và dữ liệu phục hồi được. Bản sao lưu hết hạn theo BR-608.

> **V1** · Sao lưu tách riêng có khôi phục thử · **Enhance** · chương trình kiểm thử bảo mật độc lập

Nghiệm thu đề xuất — Kẻ tấn công chiếm tài khoản máy chủ chính. Tài khoản đó không xóa được bản sao lưu.

### BR-631 · A8-Q03.5
Công bố tình trạng trên một trang đặt ngoài hệ thống chính. Nhắn cho Organization Admin khi sự cố nghiêm trọng hoặc lớn bắt đầu và kết thúc. Sau sự cố nghiêm trọng, gửi nguyên nhân và cách phòng tránh trong 5 ngày làm việc.

> **V1**

Nghiệm thu đề xuất — Hệ thống chính ngừng hoạt động. Trang trạng thái vẫn mở được và hiện cập nhật mới nhất.

### BR-632 · A8-Q03.6
Trong 24 giờ sau khi xác nhận, báo cho từng doanh nghiệp bị ảnh hưởng dữ liệu nào, khoảng thời gian nào, đã làm gì và họ cần làm gì. Báo cơ quan chức năng và cá nhân liên quan trong thời hạn của pháp luật. Luật sư xác nhận thời hạn và bên có trách nhiệm báo trước khi phát hành. Cung cấp thông tin để doanh nghiệp báo cho nhân viên và khách hàng của mình.

> **V1**

Nghiệm thu đề xuất — Vụ lộ dữ liệu chỉ ảnh hưởng Mây Coffee. Lá Tea không nhận thông tin về dữ liệu của Mây Coffee.

### BR-633 · A8-Q03.7
Báo trước 3 ngày và thực hiện trong khung 02:00–05:00 giờ Việt Nam. Báo riêng cho các quán bán trong khung đó để chuẩn bị ghi giấy. Bản vá bảo mật khẩn cấp được làm sớm hơn và báo ngay khi có thể.

> **V1**

Nghiệm thu đề xuất — Bảo trì dự kiến lúc 02:00 thứ Sáu. Organization Admin được báo trước 02:00 thứ Ba.

### BR-634 · A8-R01
Lời mời với vai trò thông thường có hiệu lực 7 ngày. Lời mời với Organization Admin hoặc vai trò nhạy cảm theo BR-508 có hiệu lực 24 giờ. Khi một lời mời có cả hai loại thì dùng 24 giờ. Gửi lại thì tính hạn mới và hủy liên kết cũ.

> **V1**

Nghiệm thu đề xuất — Hà mở lời mời vai trò Phục vụ vào ngày thứ 8. Hệ thống từ chối và Hà phải xin gửi lại.

### BR-635 · A8-R02
Chỉ khóa theo BR-624 khi người yêu cầu đưa ra bằng chứng ban đầu thuộc các loại tại BR-622. Việc khóa kết thúc sau 30 ngày, trừ khi có bên chứng minh đang thương lượng, khởi kiện hoặc được cơ quan có thẩm quyền xem xét. Mỗi lần gia hạn tối đa 30 ngày và cần chứng minh như vậy. Bắt đầu, gia hạn và kết thúc khóa đều cần hai người của nền tảng.

> **V1**

Nghiệm thu đề xuất — Một nhân viên cũ nhận là chủ Mây Coffee mà không có giấy tờ. Không có việc khóa và bản xuất toàn bộ vẫn tiếp tục.

### BR-636 · A8-R03
Xây V1 theo ba đợt dưới đây. V1 chỉ hoàn tất sau đợt 3 và không quyết định V1 nào chuyển sang Enhance vì thuộc đợt sau. Các biện pháp cần cho dữ liệu khách hàng thật thuộc đợt 1: cách ly doanh nghiệp, mã hóa, MFA, phân quyền theo phạm vi, nhật ký và sao lưu có khôi phục thử. Trước đợt 3, nhân sự nền tảng xử lý yêu cầu xuất, xóa và đóng theo quy trình bằng văn bản cần hai người. Từng module sau này xếp phần việc V1 của mình vào một đợt.

| Đợt | Mục tiêu | Nội dung chính |
|---|---|---|
| 1 | Một quán bán được trọn ngày | Thiết lập, tài khoản, MFA, vai trò, menu, giá, đơn hàng, thanh toán, ca, mã hóa, nhật ký, sao lưu |
| 2 | Một chuỗi vận hành nhiều quán | Kho, yêu cầu cấp hàng, nhiều thương hiệu, ủy quyền, điều chuyển giữa các quán, lưu trữ chi nhánh |
| 3 | Nền tảng phục vụ nhiều doanh nghiệp | Quyền hỗ trợ, xuất toàn bộ, tạm ngưng, đóng doanh nghiệp, xóa tự động theo hạn, trang trạng thái |

> **V1**

Nghiệm thu đề xuất — Quán đầu tiên dùng đợt 1. Dữ liệu của quán đã được mã hóa và sao lưu, dù chưa có cấp hàng từ kho tổng.

### BR-637 · B1-Q01.1
Hỗ trợ món chế biến và hàng bán sẵn. Món chế biến vào danh sách cần làm tại BR-568. Hàng bán sẵn đưa thẳng cho khách và không vào danh sách đó. Không đổi được loại sau lần bán đầu tiên.

> **V1** · Món chế biến và hàng bán sẵn · **Enhance** · bán theo cân hoặc theo giờ

Nghiệm thu đề xuất — Bàn 4 gọi cà phê sữa và nước suối. Chỉ cà phê xuất hiện trong danh sách cần làm.

### BR-638 · B1-Q01.2
Cần tên, loại, danh mục và đơn vị bán để lưu món. Cần giá đã duyệt trước khi bán (BR-548, BR-553). Ảnh và mô tả là tùy chọn. Cảnh báo khi trùng tên trong cùng thương hiệu và vẫn cho lưu.

> **V1** · Thông tin chính, ảnh và mô tả · **Enhance** · nhiều ngôn ngữ, video, nhập từ file và sao chép giữa thương hiệu

Nghiệm thu đề xuất — Món được lưu khi chưa có giá. Nhân viên không gọi được món và API cũng từ chối.

### BR-639 · B1-Q01.3
Hệ thống cấp cho mỗi món một mã duy nhất trong doanh nghiệp, không đổi và không dùng lại. Có ô tùy chọn riêng cho mã cũ của quán, khi dùng thì không được trùng trong thương hiệu.

> **V1** · Mã tự động · **Enhance** · quét mã vạch

Nghiệm thu đề xuất — Một món ngừng kinh doanh. Món mới cùng tên nhận mã khác.

### BR-640 · B1-Q01.4
Mỗi thương hiệu có danh mục riêng, tối đa hai cấp. Mỗi món thuộc đúng một danh mục nên tổng theo danh mục không tính trùng. Không xóa được danh mục còn món. Chuyển món sang danh mục khác chỉ ảnh hưởng lần bán sau, lần bán trước giữ danh mục đã ghi.

> **V1**

Nghiệm thu đề xuất — Bạc xỉu chuyển từ Cà phê sang Đồ uống sữa trong tháng 6. Báo cáo tháng 5 vẫn tính vào Cà phê.

### BR-641 · B1-Q01.5
Tách trạng thái của món khỏi trạng thái tại từng quán, theo bảng dưới. Nhân viên chỉ gọi được món khi món đang bán, có bán tại quán, không tạm dừng và có giá đã duyệt. Món ngừng kinh doanh vẫn hiện trên đơn cũ, báo cáo và có thể bán lại.

| Cấp | Trạng thái | Người đổi |
|---|---|---|
| Món | Bản nháp, đang bán, ngừng kinh doanh | Product Manager |
| Chi nhánh | Có bán hoặc không bán tại quán | Product Manager (BR-549) |
| Chi nhánh | Tạm dừng hoặc mở bán lại | Branch Manager (BR-502) |

> **V1**

Nghiệm thu đề xuất — Cà phê sữa ngừng kinh doanh. Quản lý CN01 không tự mở bán lại được và báo cáo tháng trước vẫn có doanh thu món này.

### BR-642 · B1-Q01.6
Product Manager được chọn chất gây dị ứng từ danh sách chung. Ghi một trong ba kết quả: có chứa các chất đã chọn, đã kiểm tra và không chứa chất nào trong danh sách, hoặc chưa khai báo. Mục để trống luôn hiện "chưa khai báo", không bao giờ hiện "không có". Hiển thị cho nhân viên khi ghi đơn. Nền tảng không kiểm chứng nội dung doanh nghiệp khai báo.

> **V1**

Nghiệm thu đề xuất — Khách dị ứng đậu phộng hỏi về món chưa nhập. Nhân viên thấy "chưa khai báo" và hỏi lại bếp.

### BR-643 · B1-Q01.7
Liên kết hàng bán sẵn với một mục trong danh mục dùng chung (BR-523) có cùng đơn vị. Bán một thì trừ một ở nguồn tồn của quán khi quán theo dõi tồn kho (BR-65). Món chưa liên kết vẫn bán được và hiện là không theo dõi tồn. BR-738 quy định thời điểm trừ tồn. Phần việc này thuộc đợt 2.

> **V1**

Nghiệm thu đề xuất — CN01 theo dõi tồn và bán một chai nước suối. Số dư giảm từ 24 còn 23.

### BR-644 · B2-Q01.1
Size thuộc một món và có giá riêng. Món không có size thì chỉ có một giá. Tùy chọn thay đổi cách làm món. Báo cáo đếm riêng size và tùy chọn bên trong món.

> **V1**

Nghiệm thu đề xuất — CN01 bán 30 ly M và 20 ly L trà sữa. Báo cáo hiện một món 50 ly kèm số ly từng size.

### BR-645 · B2-Q01.2
Nhóm tùy chọn thuộc một thương hiệu và gắn được vào nhiều món. Từng món được bỏ bớt một số tùy chọn trong nhóm. Không dùng chung tùy chọn và phụ thu giữa các thương hiệu (BR-523).

> **V1** · Nhóm dùng chung theo thương hiệu · **Enhance** · ảnh cho tùy chọn

Nghiệm thu đề xuất — Thêm pudding vào nhóm topping. Cả 20 loại trà sữa dùng nhóm này đều có pudding, trừ một món đã bỏ bớt.

### BR-646 · B2-Q01.3
Mỗi nhóm có số tối thiểu, tối đa và lựa chọn mặc định nếu cần. Nhân viên chưa gửi được món khi nhóm bắt buộc chưa đủ, máy chủ cũng kiểm tra các giới hạn này. Chỉ được chọn một tùy chọn nhiều lần khi nhóm cho phép.

> **V1** · Giới hạn theo nhóm · **Enhance** · lựa chọn phụ thuộc nhau

Nghiệm thu đề xuất — Trà sữa được gửi khi chưa chọn size. Hệ thống từ chối và chỉ ra nhóm size.

### BR-647 · B2-Q01.4
Mỗi size có giá riêng. Tùy chọn có thể cộng một số tiền cố định từ 0đ trở lên, giống nhau ở mọi món và size dùng tùy chọn đó. Giá size và phụ thu cần duyệt theo BR-553 và được có giá trị riêng tại chi nhánh (BR-548). Bảng dưới là ví dụ một ly.

| Lựa chọn | Số tiền |
|---|---:|
| Size L | 40.000đ |
| 50% đường, ít đá | 0đ |
| Trân châu | 5.000đ |
| Kem cheese | 10.000đ |
| Tổng | 55.000đ |

> **V1** · Phụ thu cố định · **Enhance** · phụ thu theo size và topping miễn phí

Nghiệm thu đề xuất — Phụ thu trân châu đổi từ 5.000đ lên 6.000đ. Đơn mới vẫn tính 5.000đ cho đến khi được duyệt.

### BR-648 · B2-Q01.5
Branch Manager được tạm dừng và mở lại một tùy chọn hoặc một size tại quán, giống như với món tại BR-502. Khi nhóm bắt buộc không còn đủ lựa chọn, món không gọi được tại quán đó cho đến khi có lại. Lựa chọn mặc định đang tạm dừng không được tự chọn, nhân viên phải chọn mục khác.

> **V1**

Nghiệm thu đề xuất — CN01 tạm dừng trân châu. Quán vẫn bán trà sữa với topping khác và CN02 vẫn có trân châu.

### BR-649 · B2-Q01.6
Cho ghi chú ngắn theo từng món, hiện trong danh sách cần làm. Ghi chú không bao giờ đổi giá. Dấu dị ứng riêng hiện nổi bật trong danh sách và trên món. Tùy chọn cũng khai báo chất gây dị ứng theo BR-642, nhân viên thấy kết quả của món cùng các tùy chọn đã chọn. Ghi chú có hạn lưu như liên hệ trên đơn tại BR-603.

> **V1**

Nghiệm thu đề xuất — Khách dị ứng sữa gọi trà trái cây thêm kem cheese. Màn hình ghi đơn cho thấy kem cheese có chứa sữa.

### BR-650 · B2-Q01.7
Đơn cũ giữ tên và số tiền đã ghi của tùy chọn (BR-552). Trước khi lưu, hiện số món đang dùng nhóm. Tùy chọn hoặc size đã bán chỉ được ngừng dùng, không được xóa.

> **V1**

Nghiệm thu đề xuất — Pudding ngừng dùng. Hóa đơn hôm qua vẫn hiện pudding 7.000đ.

### BR-651 · B3-Q01.1
Hỗ trợ combo cố định và combo có lựa chọn ở từng ô. Combo thuộc một thương hiệu, có danh mục, trạng thái và chi nhánh bán như một món (BR-640, BR-641, BR-549), và cần ít nhất hai ô.

> **V1** · Combo cố định và theo ô · **Enhance** · combo theo nhóm người hoặc khung giờ, buffet và gợi ý từ đơn

Nghiệm thu đề xuất — Mây Coffee tạo combo sáng gồm ô đồ uống và ô đồ ăn, chỉ bán tại CN01.

### BR-652 · B3-Q01.2
Mỗi ô liệt kê các món được phép kèm size, món mặc định nếu có và số tiền cộng thêm nếu có. Khách chọn đúng một món cho mỗi ô. Tùy chọn của món đã chọn vẫn theo nhóm và giới hạn riêng (BR-646). Combo không chứa combo khác.

> **V1** · Mỗi ô một món · **Enhance** · combo lồng trong combo

Nghiệm thu đề xuất — Ô đồ uống cho phép cà phê sữa M, trà đào M và trà sữa M cộng thêm 5.000đ. Hệ thống từ chối size L.

### BR-653 · B3-Q01.3
Combo có một giá, cộng thêm số tiền của món đã chọn và phụ thu của tùy chọn đã chọn. Giá combo và số tiền cộng thêm cần duyệt và được có giá trị riêng tại chi nhánh như các giá khác (BR-548, BR-553). Đổi giá lẻ của một thành phần không làm đổi giá combo. BR-670 phát hiện combo có giá lỗi thời.

| Khách chọn | Tính tiền |
|---|---:|
| Combo sáng | 45.000đ |
| Đổi sang trà sữa M | + 5.000đ |
| Thêm trân châu | + 5.000đ |
| Tổng | 55.000đ |

> **V1**

Nghiệm thu đề xuất — Cà phê sữa tăng lên 35.000đ. Combo sáng vẫn 45.000đ cho đến khi có người đổi.

### BR-654 · B3-Q01.4
Chia giá combo theo tỷ lệ giá lẻ có hiệu lực tại quán lúc gọi. Làm tròn từng phần đến đồng gần nhất và cộng phần chênh còn lại vào thành phần có giá lẻ cao nhất, để tổng luôn bằng giá combo. Số tiền cộng thêm và phụ thu tính thẳng cho thành phần liên quan, không chia lại. Lưu kết quả trên đơn và không tính lại.

| Thành phần | Giá lẻ | Doanh thu phân bổ |
|---|---:|---:|
| Cà phê sữa M | 30.000đ | 24.545đ |
| Bánh mì trứng | 25.000đ | 20.455đ |
| Tổng | 55.000đ | 45.000đ |

> **V1**

Nghiệm thu đề xuất — Báo cáo cà phê tính một ly cà phê sữa với 24.545đ từ combo.

### BR-655 · B3-Q01.5
Chỉ hiện những món gọi được tại quán đó theo BR-641. Khi một ô không còn món nào, combo không gọi được tại quán cho đến khi có lại. Nếu chỉ món mặc định không có, nhân viên chọn món khác được phép.

> **V1**

Nghiệm thu đề xuất — CN01 tạm dừng cả hai món trong ô đồ ăn. Combo sáng ngừng bán tại đó và CN02 vẫn bán.

### BR-656 · B3-Q01.6
Mỗi thành phần là một dòng riêng có ghi thuộc combo nào. Món chế biến vào danh sách cần làm, hàng bán sẵn thì không (BR-637). Món thay thế giữ nguyên giá combo, chỉ đổi số tiền cộng thêm. Xử lý thay đổi theo bảng dưới và dùng BR-587 khi đơn đã trả tiền.

| Tình huống | Xử lý |
|---|---|
| Hủy cả combo trước khi gửi | Nhân viên bỏ được |
| Hủy cả combo sau khi gửi | Cần duyệt theo BR-570 |
| Một thành phần hết sau khi gửi | Thay bằng món khác được phép trong ô |
| Không còn món thay | Bỏ thành phần đó có duyệt, giảm hoặc hoàn số tiền đã phân bổ |

> **V1**

Nghiệm thu đề xuất — Hết bánh mì sau khi gửi và không có món thay. Lan duyệt và hóa đơn giảm 20.455đ.

### BR-657 · B4-Q01.1
Nhân viên xem theo danh mục hoặc tìm theo tên, mã món. Tìm kiếm không phân biệt dấu và chữ hoa, chữ thường. Kết quả gồm món và combo bán tại quán, kể cả đang tạm dừng.

> **V1**

Nghiệm thu đề xuất — Nam gõ "ca phe sua" và tìm thấy "Cà phê sữa".

### BR-658 · B4-Q01.2
Product Manager có phạm vi thương hiệu đặt thứ tự danh mục và món một lần cho cả thương hiệu. Mọi chi nhánh hiện cùng thứ tự. Món mới nằm cuối danh mục cho đến khi có người chuyển.

> **V1**

Nghiệm thu đề xuất — Hà chuyển từ CN01 sang CN02 và thấy cà phê sữa ở cùng vị trí.

### BR-659 · B4-Q01.3
V1 chưa có giờ bán cho từng món. Branch Manager tạm dừng và mở lại bằng tay theo BR-502. Món đang tạm dừng vẫn giữ trạng thái đó cho đến khi có người mở lại, kể cả sang ngày hôm sau.

> **V1** · Tạm dừng bằng tay · **Enhance** · giờ bán theo tuần cho từng món

Nghiệm thu đề xuất — Lan tạm dừng bánh mì lúc 10:00. Đến 07:00 hôm sau món vẫn tạm dừng cho đến khi Lan mở lại.

### BR-660 · B4-Q01.4
Hiện hoặc ẩn món theo bảng dưới. Branch Manager được ghi lý do ngắn khi tạm dừng. Máy chủ áp dụng cùng quy tắc khi gửi đơn, nên món vừa bị tạm dừng sẽ bị từ chối kèm tên món.

| Tình trạng | Màn hình ghi đơn |
|---|---|
| Gọi được | Bình thường |
| Tạm dừng tại quán | Mờ, kèm lý do nếu có |
| Chưa có giá đã duyệt | Ẩn với nhân viên và báo cho Product Manager |
| Không bán tại quán | Ẩn |
| Bản nháp hoặc ngừng kinh doanh | Ẩn |

> **V1**

Nghiệm thu đề xuất — Cà phê trứng tạm dừng với lý do "hết trứng". Nhân viên thấy món mờ và giải thích được cho khách.

### BR-661 · B4-Q01.5
Mặc định món hoặc combo được bán tại mọi chi nhánh của thương hiệu, kể cả chi nhánh tạo sau. Product Manager ghi những chi nhánh không bán. Thay đổi danh sách này áp dụng ngay theo BR-551. Cách này theo quy tắc giá trị chung tại BR-547.

> **V1**

Nghiệm thu đề xuất — Bánh sừng bò không bán tại CN02. Chi nhánh mới CN05 bán ngay từ đầu.

### BR-662 · B4-Q01.6
Có trang chỉ xem cho từng chi nhánh, mở bằng liên kết hoặc mã QR, không cần đăng nhập. Trang hiện tên, ảnh, mô tả, giá tại quán đó, món tạm dừng và thông tin dị ứng đã khai báo. BR-772 bổ sung thông tin chi nhánh. Trang không nhận đơn và chỉ chứa dữ liệu L1 (BR-510). Trang tắt cho đến khi Product Manager bật cho chi nhánh. Phần việc này thuộc đợt 2.

> **V1** · Menu chỉ xem theo chi nhánh · **Enhance** · menu theo kênh hoặc khu vực, nhiều ngôn ngữ, thiết kế menu in và khách tự đặt món

Nghiệm thu đề xuất — Một giá riêng được duyệt tại CN07. Trang của CN07 hiện giá mới, trang của các quán khác không đổi.

### BR-663 · B5-Q01.1
Rồi. Giá trên menu là số tiền khách trả. BR-707–BR-712 tách phần thuế cho hóa đơn và báo cáo. Kiểm tra thuế suất, đối tượng chịu thuế, cách ghi hóa đơn theo quy định hiện hành trước khi phát hành.

> **V1**

Nghiệm thu đề xuất — Cà phê sữa ghi 30.000đ. Khách trả 30.000đ dù áp dụng mức thuế nào.

### BR-664 · B5-Q01.2
Giá món, size và combo là số nguyên đồng lớn hơn 0. Phụ thu tùy chọn và số tiền cộng thêm trong combo được phép bằng 0đ. Cảnh báo khi số tiền không tròn 500đ và vẫn cho lưu. Không dùng giá 0đ để tặng món. BR-675 quy định cách tặng món.

> **V1**

Nghiệm thu đề xuất — Giá 30.300đ hiện cảnh báo và vẫn lưu được. Giá 0đ bị từ chối.

### BR-665 · B5-Q01.3
Khi giá mới chênh quá 50% so với giá hiện tại, cảnh báo cho cả người đề xuất và người duyệt kèm giá cũ, giá mới và phần trăm. Người duyệt phải xác nhận riêng cảnh báo đó. Quy tắc áp dụng cho món, size, phụ thu, combo và giá riêng tại chi nhánh. BR-669 áp dụng cho giá đặt lần đầu.

> **V1**

Nghiệm thu đề xuất — Hà đề xuất 3.500đ thay vì 35.000đ. Nam thấy giá giảm 88% so với 30.000đ và phải xác nhận riêng.

### BR-666 · B5-Q01.4
Product Manager chọn các món, tăng hoặc giảm theo số tiền hay phần trăm và chọn cách làm tròn. Màn hình xem trước hiện từng kết quả như bảng dưới, kèm giá riêng của chi nhánh và combo không tự đổi. Gửi duyệt một lần, người duyệt được bỏ từng món khỏi danh sách. Phần việc này thuộc đợt 2.

| Món | Giá cũ | Tăng 10% | Làm tròn 1.000đ |
|---|---:|---:|---:|
| Cà phê sữa | 30.000đ | 33.000đ | 33.000đ |
| Bạc xỉu | 32.000đ | 35.200đ | 35.000đ |
| Trà đào | 38.000đ | 41.800đ | 42.000đ |

> **V1** · Đổi hàng loạt có xem trước · **Enhance** · nhập từ bảng tính và lên lịch đổi giá

Nghiệm thu đề xuất — Hai mươi lăm món tăng 10%. Nam bỏ một món và duyệt 24 món còn lại trong một lần.

### BR-667 · B5-Q01.5
V1 dùng chung một giá cho cả hai hình thức phục vụ. Quán thu phí bao bì có thể tạo một tùy chọn có phụ thu theo BR-647.

> **V1** · Một giá · **Enhance** · giá theo hình thức phục vụ

Nghiệm thu đề xuất — Cà phê sữa giá 30.000đ khi uống tại bàn và khi mang đi.

### BR-668 · B5-Q01.6
Không. Khi giá nhập thay đổi, chi nhánh dùng giá riêng theo BR-548 và chờ duyệt. Không ai được nhập giá khi đang ghi đơn. BR-770 cho phép nhập tổng tiền của đơn nền tảng.

> **V1** · Chỉ dùng giá đã duyệt · **Enhance** · thời giá đi cùng bán theo cân

Nghiệm thu đề xuất — Nam gửi đơn qua API kèm giá 20.000đ. Máy chủ bỏ qua và dùng giá đã duyệt.

### BR-669 · B5-R01
Với giá đặt lần đầu, hiện giá thấp nhất và cao nhất trong cùng danh mục. Khi giá mới thấp hơn một nửa giá thấp nhất hoặc cao hơn gấp đôi giá cao nhất, cảnh báo cho người đề xuất và người duyệt, người duyệt phải xác nhận riêng như tại BR-665. Khi danh mục chưa có giá nào khác, ghi rõ là không có gì để so sánh.

> **V1**

Nghiệm thu đề xuất — Giá các món cà phê từ 25.000đ đến 45.000đ. Món cà phê mới giá 3.500đ hiện cảnh báo.

### BR-670 · B5-R02
Khi giá một thành phần đổi, liệt kê các combo bị ảnh hưởng và báo cho Product Manager. Cảnh báo khi combo bằng hoặc đắt hơn tổng các thành phần rẻ nhất được phép khi mua lẻ tại quán đó. Không tự đổi giá combo. Phần việc này thuộc đợt 2.

> **V1**

Nghiệm thu đề xuất — Giá mua lẻ giảm còn tổng 44.000đ trong khi combo vẫn 45.000đ. Product Manager nhận được cảnh báo.

### BR-671 · C1-Q01.1
Theo dõi riêng đơn, thanh toán và từng món, theo bảng dưới. Hàng bán sẵn được tính là đã xong ngay khi gửi. Đơn đóng khi đã trả tiền và mọi món đã xong hoặc đã hủy. Đơn đã đóng không mở lại, sai sót sau đó được xử lý bằng hoàn tiền (BR-587). BR-690 quy định món chưa ai đánh dấu.

| Mặt | Giá trị |
|---|---|
| Đơn | Mở, đã đóng, đã hủy |
| Thanh toán | Chưa trả, đã trả, đã hoàn một phần, đã hoàn toàn bộ |
| Từng món | Chờ gửi, đang làm, đã xong, đã hủy |

> **V1** · Ba mặt trạng thái riêng · **Enhance** · hẹn giờ chế biến

Nghiệm thu đề xuất — Đơn mang đi đã trả tiền khi còn một ly đang làm. Đơn vẫn mở cho đến khi làm xong ly đó.

### BR-672 · C1-Q01.2
Mỗi đơn có số ngắn đếm lại từ 1 vào mỗi ngày kinh doanh tại từng chi nhánh, dùng để gọi khách. Kèm một mã cố định, duy nhất trong doanh nghiệp để tra cứu. Số của đơn đã hủy không dùng lại trong ngày.

> **V1**

Nghiệm thu đề xuất — CN01 gọi đơn 27 hôm nay và hôm qua cũng có đơn 27. Hai mã cố định khác nhau.

### BR-673 · C1-Q01.3
Được. Phục vụ hoặc Thu ngân chuyển đơn đang mở sang một bàn trống trong cùng chi nhánh. Món, trạng thái và lịch sử giữ nguyên, danh sách cần làm hiện bàn mới. Quyết định này sửa BR-569.

> **V1** · Chuyển sang bàn trống · **Enhance** · gộp bàn, tách hóa đơn và chuyển món giữa các đơn

Nghiệm thu đề xuất — Đơn 27 chuyển từ bàn 4 sang bàn 9. Bàn 4 trống và nhân viên mang cà phê ra bàn 9.

### BR-674 · C1-Q01.4
Xét theo rủi ro như bảng dưới. Người có tùy chọn duyệt hủy món (BR-570) duyệt. Đánh dấu rõ món vừa đổi trong danh sách cần làm và giữ cả hai phiên bản trong lịch sử. Không đổi được món trên đơn đã trả tiền, trừ thay thành phần combo theo BR-656.

| Thay đổi | Món chưa xong | Món đã xong |
|---|---|---|
| Số tiền tăng hoặc giữ nguyên | Nhân viên đổi được | Cần duyệt |
| Số tiền giảm | Cần duyệt | Cần duyệt |
| Chỉ đổi ghi chú, ví dụ ít đá | Nhân viên đổi được | Không đổi được, gọi món mới |

> **V1**

Nghiệm thu đề xuất — Hà đổi một ly từ M sang L khi chưa làm. Không cần duyệt. Đổi từ L sang M phải chờ Lan duyệt.

### BR-675 · C1-Q01.5
Giảm đơn theo số tiền hoặc phần trăm, hoặc tặng món. Chọn lý do từ danh sách cố định như phục vụ chậm, món lỗi, khách quen hoặc nhân viên. Người có tùy chọn duyệt giảm giá theo BR-516 duyệt, người yêu cầu không được tự duyệt, trừ ngoại lệ tại BR-517. Khi lập báo cáo, chia mức giảm của đơn cho các món theo tỷ lệ số tiền. Bảng dưới nêu các quy tắc khác. Ghi nhật ký mọi lần giảm giá. BR-765 quy định khuyến mãi được duyệt trước.

| Quy tắc | Nội dung |
|---|---|
| Giá gốc | Vẫn ghi trên đơn, báo cáo tách riêng số đã giảm |
| Số lần | Mỗi đơn tối đa một mức giảm, có thể tặng thêm từng món |
| Giới hạn | Không giảm quá tổng đơn, giảm toàn bộ được xem là tặng cả đơn |
| Sau khi trả tiền | Không giảm nữa, dùng hoàn tiền (BR-587) |

> **V1** · Giảm giá có lý do và duyệt · **Enhance** · mã khuyến mãi và khuyến mãi tự động

Nghiệm thu đề xuất — Lan tặng bàn 9 một đĩa bánh 25.000đ vì phục vụ chậm. Hóa đơn không tăng và báo cáo ghi 25.000đ đã tặng.

### BR-676 · C1-Q01.6
Mỗi lần gửi có một mã riêng. Khi nhận lại cùng mã, máy chủ trả về kết quả trước đó và không tạo thêm gì. Áp dụng cho đơn mới, món gọi thêm, thanh toán, giảm giá và hoàn tiền. Đây là cách phần bán hàng đáp ứng BR-462. BR-691 quy định đơn thay đổi khi đang thu tiền.

> **V1**

Nghiệm thu đề xuất — Mạng chậm và Nam bấm gửi hai lần. Chỉ có một đơn và quầy làm hai ly, không phải bốn.

### BR-677 · C1-Q01.7
Hủy đơn chưa trả với lý do "khách bỏ đi" và người duyệt theo BR-570. Món đã làm được tính là thất thoát, không tính doanh thu. Tổng kết ngày hiện số lần và giá trị khách bỏ đi, kèm nhân viên phục vụ và người yêu cầu.

> **V1**

Nghiệm thu đề xuất — Bàn 9 bỏ đi khi hóa đơn 65.000đ. Lan duyệt hủy, bàn trống trở lại và tổng kết ngày ghi một lần khách bỏ đi.

### BR-678 · C2-Q01.1
Mỗi bàn có tên duy nhất trong chi nhánh, khu vực nếu cần, số chỗ nếu cần và thứ tự hiển thị. Số chỗ chỉ để tham khảo, không chặn việc tạo đơn. Branch Manager quản lý danh sách (BR-569).

> **V1** · Danh sách bàn theo khu vực · **Enhance** · sơ đồ bàn

Nghiệm thu đề xuất — Lan thêm bàn 7 ở sân với 4 chỗ. Nhân viên vẫn mở được đơn cho 5 khách tại bàn đó.

### BR-679 · C2-Q01.2
Với mỗi bàn đang dùng, hiện thời gian từ lúc mở đơn, số món chưa xong, thời gian chờ lâu nhất của các món đó và số tiền chưa trả. Nhân viên được sắp danh sách theo thời gian chờ. Mọi số liệu lấy từ đơn hàng nên không ai phải nhập thêm. Phục vụ thấy số tiền của từng đơn đang mở, không thấy tổng của quán (BR-566).

> **V1** · Thời gian chờ trên danh sách bàn · **Enhance** · chuông báo và chỉ tiêu thời gian

Nghiệm thu đề xuất — Bàn 7 có hai món chưa xong, món lâu nhất gửi cách đây 25 phút. Bàn này đứng đầu khi sắp theo thời gian chờ.

### BR-680 · C2-Q01.3
Chưa có trong V1. Dấu đã xong trong danh sách cần làm (BR-568) là bước cuối của một món. Báo cáo hiện thời gian đến khi làm xong, không gọi đó là thời gian phục vụ.

> **V1** · Chỉ đánh dấu đã xong · **Enhance** · đánh dấu đã mang ra

Nghiệm thu đề xuất — Ly cà phê được đánh dấu đã xong lúc 19:08. Đơn không cần thêm dấu nào trước khi đóng.

### BR-681 · C2-Q01.4
Chưa có trong V1. Mọi người có vai trò bán hàng tại chi nhánh phục vụ mọi bàn (BR-566), và từng thao tác ghi tên người làm.

> **V1** · Dùng chung bàn · **Enhance** · chia khu vực, bàn giao và khách gọi nhân viên

Nghiệm thu đề xuất — Hà mở bàn 4 và nhân viên khác gọi thêm món. Lịch sử ghi tên cả hai.

### BR-682 · C2-Q01.5
Branch Manager được thêm bàn phụ như 4A và 4B, mỗi bàn phụ có đơn riêng. Nhóm dùng nhiều bàn có một đơn tại một bàn, kèm ghi chú trên đơn nêu các bàn còn lại. Trong V1, các bàn còn lại vẫn hiện trống, nên danh sách bàn hiện ghi chú của đơn bên cạnh bàn đang dùng.

> **V1**

Nghiệm thu đề xuất — Nhóm 12 người ngồi bàn 5 và 6. Danh sách hiện bàn 5 đang dùng kèm ghi chú "gồm cả bàn 6".

### BR-683 · C2-Q01.6
Branch Manager được đổi tên bàn bất cứ lúc nào, đơn cũ giữ tên đã ghi. Chỉ ngừng dùng bàn khi không có đơn đang mở. Chỉ xóa bàn chưa từng được dùng.

> **V1**

Nghiệm thu đề xuất — Bàn 4 đổi tên thành G4 hôm nay. Đơn hôm qua vẫn ghi bàn 4.

### BR-684 · C2-Q01.7
Hiện tạm tính của một đơn gồm món, tùy chọn, giảm giá và tổng tiền, ghi rõ "Tạm tính, chưa thanh toán". Màn hình không hiện thông tin của đơn khác. Tạm tính không phải chứng từ đã trả tiền hoặc hóa đơn thuế.

> **V1**

Nghiệm thu đề xuất — Hà cho bàn 3 xem tạm tính 185.000đ. Khách không thấy bàn 4 trên màn hình đó.

### BR-685 · C3-Q01.1
Không. Quán tự ghi sổ đặt bàn. Nhân viên ghi đặt bàn trên hệ thống, danh sách chờ và đặt online thuộc Enhance.

> **Enhance**

Nghiệm thu đề xuất — Khách gọi đặt bàn 7 lúc 19:00. Nhân viên ghi sổ và danh sách bàn trong V1 không giữ bàn đó.

### BR-686 · C3-Q01.2
Không. Nhân viên nhập đơn khi đến lúc cần làm. Giữ đơn đến giờ lấy và khách tự đặt trước online thuộc Enhance.

> **Enhance**

Nghiệm thu đề xuất — Khách gọi đặt mười ly cho 14:00. Nhân viên nhập đơn lúc 13:45.

### BR-687 · C3-Q01.3
Không. Nhân viên gọi số đơn ngắn tại BR-672. Trang công khai hoặc màn hình riêng hiện số đơn thuộc Enhance.

> **Enhance**

Nghiệm thu đề xuất — Đơn 27 đã xong. Nam gọi số 27 tại quầy.

### BR-688 · C3-Q01.4
Không. Quán có thể bán vé buffet như một món thông thường. Khi đó món khách lấy không được ghi lại nên kho không trừ. Giá theo người hoặc thời gian thuộc Enhance.

> **Enhance**

Nghiệm thu đề xuất — Bán hai vé buffet người lớn như hai món. Các món khách lấy không có trên đơn.

### BR-689 · C3-Q01.5
Không. Đơn tại chỗ đang mở đã cho khách trả tiền khi ra về (BR-567). Đặt cọc, giữ thẻ và rượu khách gửi thuộc Enhance.

> **Enhance**

Nghiệm thu đề xuất — Khách gọi bốn lượt trên một đơn đang mở và trả một lần lúc 23:00.

### BR-690 · C3-R01
Khi đơn tại chỗ được trả tiền, hỏi thu ngân đã phục vụ đủ món chưa. Trả lời có thì đánh dấu các món còn lại đã xong và đóng đơn. Ghi rõ các dấu này được xác nhận lúc thanh toán và không tính vào báo cáo thời gian chế biến. Trả lời chưa thì đơn vẫn mở. Đơn mang đi luôn chờ dấu đã xong thật.

> **V1**

Nghiệm thu đề xuất — Bàn 3 trả tiền khi còn một món chưa đánh dấu. Nam xác nhận đã phục vụ đủ và bàn trống trở lại.

### BR-691 · C3-R02
Mỗi lần thanh toán xác nhận đúng một phiên bản và số tiền của đơn. Nếu đơn đã đổi kể từ khi hiện số tiền, từ chối xác nhận và hiện tổng mới kèm món vừa đổi. Thu ngân thu đúng số tiền rồi xác nhận lại.

> **V1**

Nghiệm thu đề xuất — Nam hiện 65.000đ và Hà gọi thêm bánh 25.000đ. Hệ thống từ chối xác nhận và hiện 90.000đ.

### BR-692 · C3-R03
Cho tạo đơn mới tại bàn khi mọi đơn đang mở ở đó đã trả tiền. Bàn trống trở lại khi mọi đơn của bàn đã đóng. Chuyển bàn theo BR-673 thì chuyển tất cả các đơn đó cùng lúc. Quyết định này sửa BR-569.

> **V1**

Nghiệm thu đề xuất — Bàn 4 đã trả tiền hai ly cà phê đang làm. Hà mở đơn thứ hai cho một đĩa bánh.

### BR-693 · D1-Q01.1
Branch Manager được tạo các khu chế biến và gán danh mục vào khu. Chi nhánh vẫn có một danh sách, mỗi máy chọn xem một khu hoặc tất cả. Món có danh mục chưa gán khu xuất hiện ở mọi cách xem. Chi nhánh không tạo khu vẫn dùng như trước (BR-568).

> **V1** · Lọc theo khu · **Enhance** · chia trạm có điều phối và nhiều công đoạn

Nghiệm thu đề xuất — Máy ở bếp chỉ hiện đồ ăn. Danh mục mới chưa gán khu vẫn hiện ở đó cho đến khi có người gán.

### BR-694 · D1-Q01.2
Có hai cách xem: theo đơn, hoặc cộng các món giống nhau về size và tùy chọn. Món có ghi chú hoặc dấu dị ứng luôn đứng riêng. Ở cách xem cộng dồn, đánh dấu xong một số phần thì tính cho các đơn cũ nhất trước.

> **V1**

Nghiệm thu đề xuất — Sáu ly cà phê sữa giống nhau hiện một dòng. Đánh dấu xong bốn ly thì bốn ly cũ nhất hoàn tất.

### BR-695 · D1-Q01.3
Món mới và món vừa đổi tự hiện trong 5 giây khi kết nối bình thường, có âm báo và từng máy tắt được. Khi mất kết nối, hiện cảnh báo lớn và giờ cập nhật cuối.

> **V1**

Nghiệm thu đề xuất — Bếp mất kết nối lúc 08:05. Màn hình cảnh báo danh sách được cập nhật lần cuối lúc 08:05.

### BR-696 · D1-Q01.4
Người dùng danh sách được đánh dấu món "không làm được" kèm lý do. Nhân viên bán hàng tại quán nhận thông báo để mời khách đổi món (BR-674) hoặc yêu cầu hủy (BR-570). Dấu này không làm đổi hóa đơn hoặc trạng thái bán của món. Gợi ý Branch Manager tạm dừng món.

> **V1**

Nghiệm thu đề xuất — Bếp hết trứng. Hà nhận thông báo, khách chọn món khác và hóa đơn chỉ thay đổi khi đó.

### BR-697 · D1-Q01.5
Sau khi thanh toán, nhân viên in được biên nhận từ trình duyệt trên giấy 58 mm, 80 mm hoặc A4. V1 không tự động in. Biên nhận theo bảng dưới và dùng tên, giá đã ghi trên đơn.

| Biên nhận có | Không có |
|---|---|
| Tên quán, địa chỉ, số đơn, mã đơn, thời gian | Giá vốn |
| Món, size, tùy chọn, số lượng, giá | Dấu dị ứng và ghi chú |
| Giảm giá, tổng tiền, phương thức thanh toán | Số điện thoại khách |
| Dòng "Không phải hóa đơn thuế" | Dữ liệu của đơn khác |

> **V1** · Biên nhận từ trình duyệt · **Enhance** · phiếu bếp, tem ly, in tự động và thiết kế mẫu

Nghiệm thu đề xuất — Khách xin biên nhận đơn 27. Biên nhận hiện 65.000đ và dòng "Không phải hóa đơn thuế".

### BR-698 · D1-Q01.6
Mọi lần in sau đều ghi "Bản in lại" kèm thời gian in và lưu nhật ký người in. Biên nhận của đơn đã hoàn tiền hiện khoản hoàn. Hệ thống ghi nhận yêu cầu in, không xác nhận được giấy đã ra hay chưa.

> **V1**

Nghiệm thu đề xuất — Máy in kẹt giấy và Nam in lại. Tờ thứ hai có chữ "Bản in lại".

### BR-699 · E1-Q01.1
Ghi nhận tiền mặt, chuyển khoản và các phương thức do doanh nghiệp đặt tên, ví dụ máy cà thẻ của ngân hàng hoặc ví điện tử. Thu ngân xác nhận thủ công mọi phương thức. Chỉ tiền mặt được tính vào ngăn kéo, các phương thức khác được liệt kê riêng trong ca (BR-574). V1 không kết nối với máy cà thẻ hoặc ví.

> **V1** · Phương thức xác nhận thủ công · **Enhance** · cổng thanh toán, điểm và thẻ quà tặng

Nghiệm thu đề xuất — Khách trả 185.000đ bằng máy cà thẻ của ngân hàng. Nam ghi "Máy cà thẻ" và số tiền trong ngăn kéo không đổi.

### BR-700 · E1-Q01.2
Được, trong cùng một lần xác nhận. Các phần phải cộng đúng bằng tổng đơn, và đơn chỉ có thể đã trả đủ hoặc chưa trả. BR-728 quy định trường hợp khách chuyển sai số tiền.

> **V1** · Nhiều phương thức trong một lần xác nhận · **Enhance** · tách hóa đơn theo khách và đặt cọc

Nghiệm thu đề xuất — Đơn 185.000đ được trả 100.000đ tiền mặt và 80.000đ chuyển khoản. Hệ thống từ chối xác nhận vì thiếu 5.000đ.

### BR-701 · E1-Q01.3
Thu ngân được nhập số khách đưa hoặc chọn mệnh giá phổ biến và thấy tiền thối. Không bắt buộc nhập. Chỉ số tiền giữ lại được tính vào ngăn kéo. Từ chối khi số khách đưa ít hơn số phải trả bằng tiền mặt.

> **V1**

Nghiệm thu đề xuất — Khách đưa 200.000đ cho đơn 65.000đ. Màn hình hiện thối 135.000đ và ngăn kéo tăng 65.000đ.

### BR-702 · E1-Q01.4
Hiện mã QR trên màn hình có tài khoản nhận, đúng số tiền và mã đơn. Mã này không xác nhận đã trả tiền. Thêm hoặc đổi tài khoản nhận tiền cần xác minh riêng (BR-512), một Organization Admin khác duyệt trừ ngoại lệ tại BR-517, và báo cho mọi quản trị viên. Tài khoản cũ vẫn dùng cho đến khi được duyệt. Tài khoản nhận tiền thuộc doanh nghiệp và đặt được theo từng chi nhánh. Thiết kế kỹ thuật xác nhận chuẩn mã QR và ngân hàng hỗ trợ.

> **V1** · QR có số tiền, xác nhận thủ công · **Enhance** · tự động xác nhận

Nghiệm thu đề xuất — Kẻ gian dùng tài khoản quản trị bị chiếm để đổi tài khoản nhận tiền. Tài khoản cũ vẫn được dùng và các quản trị viên khác nhận thông báo.

### BR-703 · E1-Q01.5
Thu ngân chỉ xác nhận chuyển khoản sau khi thấy tiền trong tài khoản hoặc thông báo ngân hàng của quán. Màn hình xác nhận nhắc điều này và không xem ảnh chụp của khách là bằng chứng. Doanh nghiệp tự chuẩn bị cách xem tiền vào mà không kèm quyền chuyển tiền. Tổng kết ngày liệt kê các khoản chuyển khoản theo số tiền và mã đơn để đối chiếu sau.

> **V1** · Thu ngân kiểm tra · **Enhance** · tự đối chiếu với ngân hàng

Nghiệm thu đề xuất — Khách đưa màn hình chuyển khoản thành công. Tiền chưa đến nên Nam không xác nhận.

### BR-704 · E1-Q01.6
Thu ngân yêu cầu sửa kèm lý do, người có tùy chọn duyệt chênh lệch ca duyệt (BR-575). Tính lại số tiền mặt phải có của ca. Nếu ca đã đóng, gửi chênh lệch xem xét lại như tại BR-586. Giữ cả hai phương thức trong lịch sử. Không sửa được số tiền và thời gian đã ghi.

> **V1**

Nghiệm thu đề xuất — Nam ghi nhầm 65.000đ chuyển khoản thành tiền mặt. Sau khi được duyệt, số tiền mặt phải có giảm 65.000đ.

### BR-705 · E1-Q01.7
Accountant hoặc Branch Manager đánh dấu khoản thanh toán chưa nhận được, kèm lý do. Đơn vẫn đóng, số tiền chuyển sang nhóm chưa thu, gắn với ca và thu ngân. Khi tiền đến sau, đánh dấu đã nhận. Hệ thống không bao giờ tự trừ lương. Quy tắc áp dụng cho mọi phương thức ngoài tiền mặt.

> **V1**

Nghiệm thu đề xuất — Sao kê không có 65.000đ của đơn 27. Báo cáo hiện 65.000đ chưa thu thay vì đã nhận.

### BR-706 · E1-Q01.8
Hoàn theo món đã chọn hoặc theo số tiền, có duyệt theo BR-587. Món được hoàn theo số tiền thực trả sau giảm giá. Tổng các lần hoàn của một đơn không vượt số đã trả, đơn hiện đã hoàn một phần hoặc toàn bộ. Ghi phương thức hoàn. Tiền mặt trừ vào ca đang mở của người yêu cầu. Với chuyển khoản, người có quyền chuyển thực hiện tại ngân hàng và ghi mã giao dịch. BR-799 quy định khoản hoàn do nền tảng giao hàng thực hiện.

> **V1**

Nghiệm thu đề xuất — Một trong năm ly bị sai và có giá 27.000đ sau giảm giá. Số tiền hoàn là 27.000đ, không phải giá menu 30.000đ.

### BR-707 · E2-Q01.1
Kết nối với một nhà cung cấp hóa đơn điện tử. Doanh nghiệp tự ký hợp đồng với nhà cung cấp và đăng ký chủ thể pháp lý của mình (BR-08–BR-09), nền tảng gửi dữ liệu bán hàng thay doanh nghiệp. Organization Admin bật chức năng cho từng chủ thể pháp lý sau khi xác định nghĩa vụ cùng tư vấn thuế. Khi tắt, hiện rõ là không lập hóa đơn. Trước khi phát hành, xác nhận với nhà cung cấp và tư vấn thuế rằng hệ thống chạy trên trình duyệt đáp ứng quy định hiện hành.

> **V1** · Một nhà cung cấp · **Enhance** · nhiều nhà cung cấp

Nghiệm thu đề xuất — Mây Coffee bật hóa đơn cho công ty của mình. Dữ liệu bán hàng được gửi đến nhà cung cấp theo mã số thuế của công ty đó.

### BR-708 · E2-Q01.2
Tự động lập hóa đơn khi xác nhận thanh toán, một lần cho mỗi đơn đã trả tiền. Dùng món, giảm giá và số tiền đã ghi trên đơn. Biên nhận (BR-697) hiện thêm mã tra cứu hóa đơn khi có. Tư vấn thuế xác nhận thời điểm lập chính xác, nhất là khi khách trả tiền trước lúc được phục vụ.

> **V1**

Nghiệm thu đề xuất — Nam xác nhận 65.000đ cho đơn 27. Một hóa đơn 65.000đ được lập mà không cần thao tác thêm.

### BR-709 · E2-Q01.3
Mặc định lập hóa đơn bán cho người tiêu dùng, ghi theo cách quy định yêu cầu. Khi khách cần hóa đơn công ty, thu ngân nhập mã số thuế, tên, địa chỉ và email trước khi xác nhận thanh toán. Chỉ thu thập các trường hóa đơn cần, không dùng cho việc khác và giữ cùng hóa đơn (BR-604).

> **V1** · Thu ngân nhập · **Enhance** · người mua tự nhập thông tin

Nghiệm thu đề xuất — Khách xin hóa đơn công ty sau khi đã trả tiền. Nhân viên xử lý theo BR-712, không lập thêm hóa đơn thứ hai.

### BR-710 · E2-Q01.4
Lưu cấu hình thuế cho từng chủ thể pháp lý gồm phương pháp tính, mức thuế của từng nhóm và ngày áp dụng. Gán mỗi món, tùy chọn và thành phần combo vào một nhóm thuế. Accountant đề xuất, người khác có tùy chọn duyệt tương ứng duyệt, trừ ngoại lệ tại BR-517. Mức mới áp dụng từ ngày bắt đầu và không đổi hóa đơn đã lập. Giá trên menu giữ nguyên khi mức thuế đổi, vì đã gồm thuế (BR-663).

| Từ ngày | Nhóm "Đồ ăn uống" | Ghi chú |
|---|---:|---|
| 2025-07-01 | 8% | Ví dụ minh họa, cần kiểm tra |
| 2027-01-01 | 10% | Nếu mức giảm không được gia hạn |

> **V1** · Cấu hình thuế theo ngày · **Enhance** · tự động kê khai thuế

Nghiệm thu đề xuất — Mức thuế đổi từ 2027-01-01. Khách vẫn trả 30.000đ và phần thuế bên trong lớn hơn từ ngày đó.

### BR-711 · E2-Q01.5
Vẫn bán hàng. Hóa đơn chờ trên máy chủ và được gửi lại tự động, không tạo trùng (BR-676). Accountant thấy danh sách hóa đơn đang chờ hoặc bị từ chối kèm lý do. Cảnh báo cho Accountant và Organization Admin khi hóa đơn gần đến hạn theo quy định. Hàng chờ này nằm trên máy chủ, không phải xử lý ngoại tuyến.

> **V1**

Nghiệm thu đề xuất — Nhà cung cấp gián đoạn 40 phút. CN01 vẫn bán và 30 hóa đơn đang chờ được gửi khi dịch vụ trở lại.

### BR-712 · E2-Q01.6
Không xóa hóa đơn đã lập. Lập hóa đơn điều chỉnh hoặc thay thế qua nhà cung cấp, liên kết với hóa đơn gốc và khoản hoàn tiền hoặc lý do. Khoản hoàn tiền đã duyệt tự chuẩn bị chứng từ này. Các sửa đổi khác do Accountant yêu cầu và người khác duyệt, trừ ngoại lệ tại BR-517. Tư vấn thuế xác nhận từng trường hợp cần loại chứng từ nào.

> **V1**

Nghiệm thu đề xuất — Khoản hoàn 27.000đ của đơn 27 được duyệt. Hệ thống chuẩn bị hóa đơn điều chỉnh liên kết với hóa đơn của đơn đó.

### BR-713 · E2-Q01.7
Không. Khách trả theo giá trên menu sau khi trừ giảm giá. Quán muốn thu thêm vào ngày lễ thì đổi giá trước, ví dụ theo BR-666.

> **V1** · Chỉ theo giá menu · **Enhance** · phí phục vụ và phụ thu

Nghiệm thu đề xuất — Hai món có giá 65.000đ trên menu. Hóa đơn là 65.000đ vào ngày thường và ngày lễ.

### BR-714 · E3-Q01.1
Theo dõi một két cho mỗi chi nhánh và các tài khoản ngân hàng của doanh nghiệp. Số dư quỹ được tính từ các khoản đã ghi, như ví dụ dưới đây. Chuyển quỹ là chứng từ riêng, không tính vào thu hoặc chi. Số dư ngân hàng trong hệ thống là số tính ra và được đối chiếu với sao kê theo BR-724.

| Két CN01 trong ngày | Số tiền |
|---|---:|
| Đầu ngày | 1.200.000đ |
| Nhận từ các ca đã đóng | + 6.000.000đ |
| Mua rau, trái cây | − 700.000đ |
| Chuyển vào tài khoản ngân hàng | − 1.500.000đ |
| Cuối ngày | 5.000.000đ |

> **V1** · Két chi nhánh và tài khoản ngân hàng · **Enhance** · nhiều két trong một quán và kết nối phần mềm kế toán

Nghiệm thu đề xuất — Chuyển 1.500.000đ vào ngân hàng làm giảm két và tăng tài khoản. Chi phí trong ngày không đổi.

### BR-715 · E3-Q01.2
Accountant hoặc Branch Manager lập phiếu chi, thu khác và chuyển quỹ trong phạm vi của mình. Người khác có tùy chọn duyệt phiếu chi duyệt (BR-516), trừ ngoại lệ tại BR-517. Số dư quỹ chỉ đổi sau khi được duyệt. Chứng từ nêu quỹ, nhóm, số tiền, ngày, người nhận và lý do.

> **V1** · Một bước duyệt · **Enhance** · duyệt theo số tiền

Nghiệm thu đề xuất — Lan lập phiếu chi sửa chữa 800.000đ. Số dư két chỉ đổi khi Accountant duyệt.

### BR-716 · E3-Q01.3
Bắt đầu với các nhóm dưới đây. Accountant có phạm vi toàn doanh nghiệp được thêm, đổi tên hoặc ngừng dùng một nhóm. Chứng từ cũ giữ tên nhóm đã ghi. Nhóm lương chỉ hiện tổng tiền, chi tiết lương của từng người là dữ liệu L4 (BR-510).

| Nhóm chi có sẵn | Nhóm thu khác có sẵn |
|---|---|
| Nguyên liệu mua lẻ | Bán phế liệu |
| Thuê mặt bằng | Nhà cung cấp hoàn tiền |
| Điện, nước, internet | Góp thêm vốn |
| Lương và phụ cấp | Khác |
| Sửa chữa, dụng cụ | |
| Tiếp thị | |
| Khác | |

> **V1** · Nhóm chỉnh sửa được · **Enhance** · ngân sách theo nhóm

Nghiệm thu đề xuất — "Tiếp thị" đổi thành "Quảng cáo" trong tháng 6. Chứng từ tháng 5 vẫn ghi "Tiếp thị".

### BR-717 · E3-Q01.4
Khi đóng ca, thu ngân ghi số tiền để lại cho ca sau. Phần tiền đếm được còn lại chuyển vào két của quán, theo số đếm được chứ không theo số phải có (BR-574). Branch Manager hoặc người giữ két khác xác nhận số đã nhận. Nếu số nhận khác, ghi là chênh lệch bàn giao và xem xét như chênh lệch ca (BR-575). Khi một người làm cả hai việc, ghi rõ việc bàn giao chưa được xác nhận độc lập.

> **V1**

Nghiệm thu đề xuất — Nam đếm 3.700.000đ, để lại 200.000đ và bàn giao 3.500.000đ. Lan xác nhận 3.450.000đ và hệ thống ghi chênh lệch 50.000đ.

### BR-718 · E3-Q01.5
Cho đính kèm ảnh và PDF trên mọi chứng từ. Hiện "thiếu chứng từ" cho người duyệt và trong danh sách của Accountant khi chưa có file. Người duyệt quyết định có chấp nhận hay không. Xem file đính kèm là dữ liệu L3 và giữ bằng thời hạn của chứng từ (BR-604).

> **V1** · Đính kèm thủ công · **Enhance** · đọc hóa đơn từ ảnh

Nghiệm thu đề xuất — Mua rau ngoài chợ 700.000đ không có hóa đơn. Người duyệt thấy dấu thiếu chứng từ và vẫn được duyệt.

### BR-719 · E3-Q01.6
Sửa hoặc xóa tự do khi chứng từ chưa được duyệt. Sau khi duyệt, sửa bằng bút toán đảo có duyệt riêng rồi lập chứng từ mới. Liên kết cả ba chứng từ. Bút toán đảo mang ngày lập của nó.

> **V1**

Nghiệm thu đề xuất — Phiếu chi đã duyệt ghi 8.000.000đ thay vì 800.000đ. Bút toán đảo và phiếu mới cho số dư đúng, lịch sử vẫn đầy đủ.

### BR-720 · E3-Q01.7
Không. Accountant nhập từng lần và được sao chép một chứng từ cũ thành bản nháp mới. Bản sao không kèm file đính kèm và cần được duyệt riêng.

> **V1** · Sao chép chứng từ cũ · **Enhance** · bản nháp theo lịch

Nghiệm thu đề xuất — Accountant sao chép phiếu tiền thuê tháng 5 và đổi sang tháng 6. Không có gì tự được trả hoặc duyệt.

### BR-721 · E4-Q01.1
Có. Ghi khoản nợ khi nhận hàng hoặc nhập hóa đơn mà chưa trả đủ, gồm nhà cung cấp, số tiền và hạn thanh toán. Liệt kê theo ngày đến hạn và hiện rõ khoản quá hạn. Số tiền và giá nhập là trường được bảo vệ (BR-524), nên người chỉ có vai trò kho không thấy. BR-746 quy định số tiền khi hóa đơn lệch với hàng.

> **V1** · Nợ kèm hạn thanh toán · **Enhance** · hạn mức nợ và nhắc tự động

Nghiệm thu đề xuất — K01 nhận sữa trị giá 18.000.000đ mà chưa trả tiền. Accountant thấy khoản nợ, nhân viên kho chỉ thấy số lượng.

### BR-722 · E4-Q01.2
Một lần trả thanh toán được một phần hoặc nhiều hóa đơn của cùng nhà cung cấp, như ví dụ dưới. Đây là phiếu chi, cần chọn quỹ và được duyệt (BR-715). Từ chối số tiền vượt khoản nợ, trừ khi ghi rõ là ứng trước để trừ vào hóa đơn sau. Trả nợ không làm chi phí bị tính hai lần.

| Hóa đơn của nhà cung cấp sữa | Còn nợ | Lần trả 25.000.000đ |
|---|---:|---:|
| Ngày 05 | 18.000.000đ | 18.000.000đ |
| Ngày 20 | 22.000.000đ | 7.000.000đ |
| Còn phải trả | | 15.000.000đ |

> **V1**

Nghiệm thu đề xuất — Sau khi trả 25.000.000đ, nợ nhà cung cấp sữa còn 15.000.000đ.

### BR-723 · E4-Q01.3
Không. Mọi đơn phải được trả đủ hoặc hủy (BR-567, BR-700).

> **V1** · Trả đủ · **Enhance** · khách có tên mua nợ

Nghiệm thu đề xuất — Khách quen muốn trả cuối tháng. V1 không đóng được đơn khi chưa thanh toán.

### BR-724 · E4-Q01.4
Accountant so các khoản chuyển đã ghi trong một khoảng thời gian với sao kê và đánh dấu từng khoản khớp. Khoản có trên hệ thống mà không có trên sao kê thì đánh dấu chưa nhận được (BR-705). Khoản có trên sao kê mà không có trên hệ thống thì ghi vào danh sách cần tìm hiểu kèm số tiền, ngày và ghi chú. Hiện tỷ lệ đã đối chiếu của khoảng thời gian.

> **V1** · Đối chiếu thủ công · **Enhance** · nhập sao kê và tự khớp

Nghiệm thu đề xuất — Trong 80 khoản chuyển ngày 5, 79 khoản khớp. Khoản còn lại được đánh dấu chưa nhận được và hiện cùng ca.

### BR-725 · E4-Q01.5
Accountant ghi khoản kết toán cho một phương thức và khoảng thời gian, gồm tổng tiền, phí và số thực nhận như ví dụ dưới. Phí được ghi là chi phí, số thực nhận vào quỹ ngân hàng. Hiện phần chênh khi tổng tiền không bằng các khoản thanh toán đã ghi.

| Khoản kết toán máy cà thẻ | Số tiền |
|---|---:|
| Tổng khách đã trả | 10.000.000đ |
| Phí ngân hàng, ghi là chi phí | − 150.000đ |
| Thực nhận vào tài khoản | 9.850.000đ |

> **V1** · Kết toán thủ công, gồm cả nền tảng giao hàng (BR-770) · **Enhance** · nhập kết toán tự động từ nền tảng

Nghiệm thu đề xuất — Doanh thu vẫn là 10.000.000đ, chi phí 150.000đ và tài khoản tăng 9.850.000đ.

### BR-726 · E4-Q01.6
Accountant có phạm vi bao gồm chủ thể pháp lý được khóa sổ tháng cho chủ thể đó. Trước khi khóa, liệt kê ca chưa đóng, chứng từ chờ duyệt, khoản chuyển chưa đối chiếu, hóa đơn chưa lập được, phiếu nhập hàng chưa có giá (BR-745) và phiếu hao hụt chưa xem xét (BR-757). Chỉ khóa được sau khi hết thời gian nhập bù tại BR-582. Sau đó không lập, sửa hoặc đảo chứng từ mang ngày của tháng đã khóa, việc sửa sai mang ngày hiện tại. Mở khóa cần lý do và người khác duyệt, trừ ngoại lệ tại BR-517. Khóa sổ không bao giờ chặn bán hàng.

> **V1**

Nghiệm thu đề xuất — Tháng 5 đã khóa sổ. Lỗi trên phiếu chi tháng 5 được sửa trong tháng 6 và số liệu tháng 5 giữ nguyên.

### BR-727 · E4-Q01.7
Cung cấp các file CSV cố định dưới đây theo khoảng thời gian, trong phạm vi của người xuất. Việc xuất theo BR-506 và quy tắc xác minh tại BR-511. Các file không chứa thông tin liên hệ của khách. BR-801 thêm trường vào file bán hàng và file thanh toán.

| File | Nội dung | Không có |
|---|---|---|
| Bán hàng | Đơn, món, giảm giá, thuế, chi nhánh | Ghi chú và dấu dị ứng |
| Thanh toán | Đơn, phương thức, số tiền, ca, hoàn tiền | Số tài khoản của khách |
| Hóa đơn | Số hóa đơn, mã tra cứu, trạng thái, số tiền | Email người mua |
| Thu chi | Quỹ, nhóm, số tiền, trạng thái | File đính kèm |
| Công nợ | Nhà cung cấp, hóa đơn, còn nợ, hạn | Tài khoản ngân hàng của nhà cung cấp |

> **V1** · File CSV cố định · **Enhance** · kết nối thẳng phần mềm kế toán

Nghiệm thu đề xuất — Accountant của CN01 xuất thanh toán tháng 5. File không có khoản nào của CN02.

### BR-728 · E4-R01
Ghi đúng số tiền đã đến. Khi thiếu, thu phần còn lại bằng phương thức bất kỳ trong cùng lần xác nhận (BR-700). Khi thừa, ghi tổng đơn là doanh thu và phần thừa là tiền của khách cần trả lại. Việc trả lại cần duyệt theo BR-587, không làm giảm doanh thu và không đổi hóa đơn. Hiện tiền khách chưa trả lại trong tổng kết ngày. Phần việc này thuộc đợt 1.

> **V1**

Nghiệm thu đề xuất — Khách chuyển 650.000đ cho đơn 65.000đ. Doanh thu là 65.000đ và 585.000đ chờ trả lại.

### BR-729 · E4-R02
Hiện các bộ gợi ý dưới đây khi Organization Admin cấp tùy chọn duyệt. Gợi ý "Duyệt tại quán" khi gán Branch Manager, mở rộng BR-588. Organization Admin bỏ được từng tùy chọn trước khi xác nhận. Bộ gợi ý chỉ giúp cấp quyền. Từng tùy chọn vẫn được lưu, kiểm tra, ghi nhật ký và thu hồi riêng, và việc đổi bộ gợi ý về sau không tự cấp thêm quyền. Phần việc này thuộc đợt 1.

| Bộ gợi ý | Tùy chọn |
|---|---|
| Duyệt tại quán | Hủy món, giảm giá, hoàn tiền, chênh lệch ca, chênh lệch kho |
| Duyệt tài chính | Phiếu chi, cấu hình thuế, sửa hóa đơn, mở lại sổ tháng |
| Ngoài cả hai bộ | Duyệt giá, xem giá vốn |

> **V1**

Nghiệm thu đề xuất — Lan được gán Branch Manager. Hệ thống gợi ý năm tùy chọn, quản trị viên bỏ hoàn tiền và bốn tùy chọn được cấp.

### BR-730 · F1-Q01.1
Theo dõi ba loại dưới đây. V1 chưa theo dõi hàng sơ chế trước. Công thức dùng nguyên liệu thô, phần sơ chế còn dư được ghi là hao hụt.

| Loại | Ví dụ |
|---|---|
| Nguyên liệu | Cà phê hạt, sữa tươi, đường |
| Bao bì và vật tư | Ly, nắp, ống hút, khăn giấy |
| Hàng bán sẵn | Nước suối, bánh đóng gói |

> **V1** · Ba loại · **Enhance** · bán thành phẩm và mẻ sơ chế

Nghiệm thu đề xuất — Ly và nắp nằm trong nhóm bao bì và không cộng vào tổng nguyên liệu.

### BR-731 · F1-Q01.2
Mỗi loại hàng có một đơn vị gốc và các quy đổi nếu cần, ví dụ 1 thùng = 12 hộp = 12 lít. Nhân viên nhập theo đơn vị mua và thấy số lượng gốc trước khi lưu. Đổi quy đổi chỉ áp dụng cho lần nhận sau, chứng từ cũ giữ quy đổi đã dùng.

> **V1**

Nghiệm thu đề xuất — Hà nhập 2 thùng sữa và thấy 24 lít trước khi lưu.

### BR-732 · F1-Q01.3
Dùng giá vốn bình quân của từng loại hàng tại từng kho và tính lại mỗi lần nhận hàng, như ví dụ dưới. Hàng điều chuyển mang theo giá vốn của kho gửi. Số lượng đã xuất giữ giá vốn tại thời điểm đó. Khi kho không còn tồn dương, lần nhận kế tiếp quyết định giá vốn. BR-745 quy định trường hợp nhập giá sau. Chỉ người có quyền xem giá vốn thấy các số này (BR-505, BR-516). Kế toán xác nhận phương pháp phù hợp với sổ sách của doanh nghiệp.

| | Số lượng | Giá mỗi lít | Giá trị |
|---|---:|---:|---:|
| Còn trong kho | 6 lít | 30.000đ | 180.000đ |
| Vừa nhận | 24 lít | 32.000đ | 768.000đ |
| Sau khi nhận | 30 lít | 31.600đ | 948.000đ |

> **V1** · Bình quân theo từng kho · **Enhance** · giá vốn theo lô

Nghiệm thu đề xuất — Sau khi nhận hàng, mỗi lít sữa xuất tại K01 có giá vốn 31.600đ.

### BR-733 · F1-Q01.4
Nhân viên nhập được ngày hết hạn khi nhận hàng. Liệt kê hàng sắp hết hạn, mặc định trước 3 ngày và chỉnh được theo từng loại hàng, để nhân viên kiểm tra kệ và đánh dấu đã xử lý. BR-756 ghi nhận hàng phải bỏ. Hệ thống không biết hộp nào đã dùng, nên đây là lời nhắc, không phải số tồn theo hạn.

> **V1** · Nhắc hạn dùng · **Enhance** · theo dõi và thu hồi theo lô

Nghiệm thu đề xuất — Sữa nhận ngày 1 hết hạn ngày 10. Hàng xuất hiện trong danh sách từ ngày 7.

### BR-734 · F1-Q01.5
Warehouse Manager được đặt mức tối thiểu cho từng loại hàng trong kho. Liệt kê hàng có số khả dụng dưới mức, và hiện danh sách này khi chi nhánh lập yêu cầu cấp hàng cho kho của mình (BR-529 vẫn ẩn số lượng của kho cấp).

> **V1** · Mức tối thiểu và danh sách · **Enhance** · tồn tối đa và tự động đặt hàng

Nghiệm thu đề xuất — Mức tối thiểu của sữa tại CN01 là 10 lít và còn 8 lít khả dụng. Sữa xuất hiện trong danh sách.

### BR-735 · F1-Q01.6
Warehouse Manager được tạo mục tạm gồm tên, loại và đơn vị gốc rồi nhận hàng ngay. Hệ thống hiện các tên gần giống trước khi tạo. Product Manager có phạm vi toàn doanh nghiệp xác nhận mục đó hoặc gộp vào mục có sẵn cùng đơn vị gốc, tồn và lịch sử chuyển theo. Công thức không dùng được mục tạm. Quyết định này sửa BR-524.

> **V1**

Nghiệm thu đề xuất — "Sua tuoi 1L" được tạo lúc nhận hàng. Product Manager gộp vào "Sữa tươi" và chỉ còn một số tồn.

### BR-736 · F2-Q01.1
Mỗi size của món có thể có công thức, món không có size thì có một công thức. Tùy chọn có dùng nguyên liệu được khai định lượng riêng và cộng vào công thức. Tùy chọn như ít đá không cần khai. Combo trừ tồn theo từng thành phần (BR-656). Hàng bán sẵn dùng liên kết tại BR-643 và không cần công thức.

> **V1** · Size và tùy chọn · **Enhance** · công thức nhiều cấp, tỷ lệ hao hụt và nguyên liệu thay thế

Nghiệm thu đề xuất — Trà sữa L thêm trân châu trừ công thức size L và thêm 20 g trân châu.

### BR-737 · F2-Q01.2
Không. Món chưa có công thức vẫn bán được và không trừ tồn. Liệt kê các món này cho Product Manager và hiện số lượng món đó bên cạnh số tồn, để không ai hiểu nhầm số tồn là đầy đủ. Chi nhánh không theo dõi tồn kho (BR-65) thì không trừ gì dù món đã có công thức.

> **V1**

Nghiệm thu đề xuất — CN01 có công thức cho 25 trong 40 món. Cả 40 món đều bán được, và màn hình tồn kho ghi "15 món chưa có công thức".

### BR-738 · F2-Q01.3
Trừ tồn của món pha chế khi món được gửi pha chế. Với đơn trả tiền trước, đó là lúc xác nhận thanh toán (BR-567). Trừ hàng bán sẵn khi nhân viên gửi đơn, hoặc khi xác nhận thanh toán nếu trước đó chưa gửi. Mỗi món chỉ trừ một lần từ nguồn tồn của chi nhánh (BR-61, BR-71). Dấu đã xong không trừ tồn.

> **V1**

Nghiệm thu đề xuất — Bàn 5 gửi hai ly cà phê lúc 9:00 và trả tiền lúc 11:00. Tồn giảm lúc 9:00 và không đổi lúc 11:00.

### BR-739 · F2-Q01.4
Người yêu cầu hủy cho biết món đã làm chưa, và người duyệt thấy câu trả lời này (BR-570). Với hàng bán sẵn, câu hỏi là hàng còn bán lại được không. Món đã đánh dấu xong luôn được tính là đã làm. Tồn chỉ thay đổi khi việc hủy được duyệt. Bảng dưới nêu từng tình huống.

| Tình huống | Tồn kho |
|---|---|
| Hủy, chưa làm | Trả lại |
| Hủy, đã làm | Ghi là hao hụt |
| Đổi từ M sang L, chưa làm | Trả lại M và trừ L |
| Tặng món | Vẫn trừ, ghi là món tặng |
| Khách bỏ đi không trả tiền, món đã làm | Ghi là hao hụt |
| Hoàn tiền | Riêng việc này không đổi tồn |
| Làm lại món | Trừ thêm một lần |

> **V1**

Nghiệm thu đề xuất — Một ly cà phê đã gửi bị hủy khi chưa làm. Sau khi duyệt, 25 g cà phê được trả lại kho.

### BR-740 · F2-Q01.5
Vẫn bán và cảnh báo nhân viên bằng tên loại hàng, không kèm số lượng. Tồn có thể âm. Liệt kê hàng tồn âm cho Branch Manager và Warehouse Manager đến khi phiếu nhập còn thiếu hoặc lần kiểm kê điều chỉnh lại. Khi tồn không dương, dùng giá vốn gần nhất đã biết. Xuất kho và điều chuyển vẫn bị chặn khi thiếu tồn. Khi hàng thật sự hết, Branch Manager tạm dừng món (BR-502). Quyết định này sửa BR-73.

> **V1**

Nghiệm thu đề xuất — Hệ thống ghi 0 ml sữa trong khi tủ lạnh còn 10 hộp. Ly cà phê vẫn bán được, sữa hiện −30 ml và nằm trong danh sách. Việc điều chuyển sữa từ chính kho đó bị từ chối.

### BR-741 · F2-Q01.6
Công thức mới áp dụng cho món được gửi sau khi lưu. Lần bán cũ giữ định lượng đã dùng. Lịch sử ghi ai đổi, khi nào, giá trị trước và sau. Product Manager lập công thức trong phạm vi của mình. Chỉ Product Manager đúng phạm vi và người có quyền xem giá vốn thấy định lượng. Vai trò kho thấy phần trừ do bán hàng dưới dạng một số tổng mỗi ngày cho từng loại hàng, để lịch sử không làm lộ công thức.

> **V1** · Một công thức cho cả thương hiệu · **Enhance** · công thức theo chi nhánh

Nghiệm thu đề xuất — Cà phê tăng từ 25 g lên 27 g lúc 14:00. Các ly gửi buổi sáng vẫn giữ 25 g.

### BR-742 · F2-Q01.7
Hiện giá vốn dự kiến và tỷ lệ trên giá bán, chỉ cho người có quyền xem giá vốn (BR-516). Dùng giá bình quân tại nguồn tồn của chi nhánh được chọn (BR-732), như ví dụ dưới. Ghi rõ số này chưa gồm lương, mặt bằng và điện nước. Khi một loại hàng chưa có giá vốn, đánh dấu kết quả là chưa đầy đủ, không tính là 0đ.

| Cà phê sữa M, mang đi | Định lượng | Giá vốn |
|---|---:|---:|
| Cà phê hạt | 25 g | 5.000đ |
| Sữa đặc | 30 ml | 1.800đ |
| Đá | 150 g | 300đ |
| Ly, nắp, ống hút | 1 bộ | 1.200đ |
| Giá vốn dự kiến | | 8.300đ |
| Tỷ lệ trên giá bán 30.000đ | | khoảng 28% |

> **V1** · Giá vốn dự kiến · **Enhance** · giá vốn đầy đủ gồm chi phí chung, và cảnh báo món không còn lãi

Nghiệm thu đề xuất — Chủ quán thấy 8.300đ và khoảng 28%. Product Manager không có quyền xem giá vốn chỉ thấy định lượng.

### BR-743 · F2-Q01.8
Mỗi dòng công thức áp dụng cho tại chỗ, mang đi hoặc cả hai, mặc định là cả hai. Hình thức phục vụ của đơn lúc gửi món quyết định dòng nào được trừ.

> **V1**

Nghiệm thu đề xuất — Cùng một ly cà phê, bán mang đi thì trừ ly giấy, nắp và ống hút, uống tại chỗ thì không trừ các thứ đó.

### BR-744 · F3-Q01.1
Inventory Staff hoặc Warehouse Manager lập phiếu nhập khi hàng tới, gồm nhà cung cấp, loại hàng, số lượng, kho nhận và ngày. Không cần đơn đặt trước. Hạn dùng (BR-733) và ảnh hóa đơn (BR-718) là tùy chọn. Tồn tăng khi phiếu được xác nhận, và phiếu đã xác nhận không sửa được (BR-751). Mua chợ không cần tên nhà cung cấp.

> **V1** · Phiếu nhập hàng · **Enhance** · đơn đặt mua có duyệt, bảng giá, đánh giá nhà cung cấp và lịch giao

Nghiệm thu đề xuất — Hà xác nhận phiếu nhập 2 thùng sữa tại K01. Tồn tăng 24 lít mà không cần đơn đặt mua.

### BR-745 · F3-Q01.2
Vai trò kho nhập số lượng và tồn tăng ngay. Accountant hoặc người khác có quyền xem giá vốn (BR-516) nhập giá theo hóa đơn sau. Người có cả hai quyền nhập một lần. Trong lúc chờ, dùng giá vốn gần nhất đã biết và đánh dấu là tạm tính. Khi có giá, tính lại bình quân cho số lượng còn trong kho và hiện phần ảnh hưởng của số lượng đã dùng thành một khoản chênh lệch giá riêng. Lần bán cũ không đổi. Liệt kê các phiếu chưa có giá, kể cả trước khi khóa sổ tháng.

| Thời điểm | Việc | Tồn sữa | Giá vốn mỗi lít |
|---|---|---:|---:|
| Trước đó | Còn 6 lít trong kho | 6 lít | 30.000đ |
| 8:00 | Nhận 24 lít, chưa có giá | 30 lít | 30.000đ, tạm tính |
| 17:00 | Nhập giá 32.000đ, chưa dùng lít nào | 30 lít | 31.600đ |

> **V1**

Nghiệm thu đề xuất — Hà ghi 24 lít và không thấy giá. Accountant nhập 32.000đ lúc 17:00 và giá bình quân thành 31.600đ.

### BR-746 · F3-Q01.3
Tồn và nợ tính theo số lượng thực nhận. Người nhập hóa đơn ghi số lượng trên hóa đơn, và phần lệch vào danh sách của nhà cung cấp đó. Phần lệch được xử lý xong khi nhà cung cấp giao bù bằng một phiếu nhập mới hoặc sửa hóa đơn. Hàng giao nhiều hơn hóa đơn áp dụng cùng quy tắc. Hàng không đặt hoặc hàng hỏng mà nhân viên từ chối thì không ghi là đã nhận.

> **V1**

Nghiệm thu đề xuất — Hóa đơn ghi 10 hộp và 9 hộp tới. Tồn và nợ tính 9 hộp, 1 hộp chờ trong danh sách của nhà cung cấp.

### BR-747 · F3-Q01.4
Đánh dấu phiếu nhập đã trả tiền kèm số tiền và quỹ. Hệ thống tạo một phiếu chi liên kết chờ duyệt (BR-715). Chỉ người được lập phiếu chi mới đánh dấu đã trả tiền. Khi tiền lấy từ ngăn kéo của ca đang mở, liên kết với khai báo của thu ngân (BR-577) thay vì tính thêm lần nữa. Hàng vào tồn ngay, còn tiền chỉ ra khỏi quỹ sau khi duyệt. Nếu phiếu chi bị từ chối, hàng vẫn trong tồn và phiếu nhập trở lại trạng thái chưa trả.

> **V1**

Nghiệm thu đề xuất — Mua 10 kg cam hết 300.000đ từ két. Tồn tăng 10 kg ngay, và két giảm 300.000đ đúng một lần sau khi duyệt.

### BR-748 · F3-Q01.5
Không. Branch Manager hoặc Warehouse Manager của kho chi nhánh gửi yêu cầu trực tiếp. Warehouse Manager của kho cấp quyết định gửi bao nhiêu và được từ chối kèm lý do. Chi nhánh rút được yêu cầu khi hàng chưa xuất.

> **V1** · Kho cấp quyết định · **Enhance** · các bước duyệt do từng doanh nghiệp cấu hình

Nghiệm thu đề xuất — CN01 xin 10 kg cà phê lúc 21:00. K01 thấy ngay, không phải chờ ai duyệt tại CN01.

### BR-749 · F3-Q01.6
Gửi phần đang có trong một lần xuất, hiện phần thiếu của từng loại hàng và đóng yêu cầu. Chi nhánh thấy phần thiếu và tạo được yêu cầu mới từ đó bằng một thao tác. Kho cấp không cam kết phần còn lại.

> **V1** · Một lần xuất, hiện phần thiếu · **Enhance** · nhiều lần xuất và lấy từ kho khác (BR-84)

Nghiệm thu đề xuất — CN01 xin 10 kg và K01 gửi 6 kg. Yêu cầu đã đóng ghi thiếu 4 kg.

### BR-750 · F3-Q01.7
Chỉ cộng số lượng đếm được cho chi nhánh. Phần còn lại vẫn là đang chuyển đến khi người có tùy chọn duyệt chênh lệch kho chọn kết luận, như ví dụ gửi 6 kg và đếm được 5 kg. Người gửi và người nhận của lần điều chuyển đó không được tự kết luận, trừ ngoại lệ tại BR-517. Khi nhận nhiều hơn số đã gửi, cộng đúng số đã gửi và để người duyệt xử lý phần thừa.

| Kết luận | Tồn kho |
|---|---|
| Bên gửi đã gửi thiếu | 1 kg về lại kho gửi |
| Mất hoặc hỏng trên đường | Ghi 1 kg là hao hụt của kho gửi |
| Bên nhận đếm sai | Cộng 1 kg cho kho nhận |

> **V1**

Nghiệm thu đề xuất — CN01 đếm được 5 kg trong 6 kg đã gửi. CN01 tăng 5 kg và 1 kg vẫn là đang chuyển đến khi có kết luận.

### BR-751 · F3-Q01.8
Lập chứng từ liên kết có lý do và được người có tùy chọn duyệt chênh lệch kho duyệt. Phiếu nhập gốc giữ nguyên. Tồn và nợ giảm theo giá của phiếu đó. Khi đã trả hết nợ, số tiền trở thành khoản trừ vào hóa đơn sau hoặc khoản nhà cung cấp hoàn lại (BR-716). Trả hàng phải còn đủ tồn. Sửa phiếu nhập sai có thể làm tồn âm và khi đó theo danh sách tại BR-740. Với tháng đã khóa, chứng từ mang ngày hiện tại (BR-726).

> **V1**

Nghiệm thu đề xuất — Trả 2 hộp sữa hỏng giá 32.000đ mỗi hộp. Sau khi duyệt, tồn giảm 2 hộp và nợ giảm 64.000đ.

### BR-752 · F4-Q01.1
Inventory Staff hoặc Warehouse Manager bắt đầu kiểm toàn bộ hoặc một số loại hàng trong một kho vào bất kỳ lúc nào. Gợi ý hàng tồn âm, hàng dưới mức tối thiểu và hàng lâu chưa kiểm, kèm ngày kiểm gần nhất.

> **V1** · Kiểm toàn bộ và một phần · **Enhance** · lịch kiểm, quét mã vạch và kiểm theo khu vực trong kho

Nghiệm thu đề xuất — Hà kiểm cà phê và sữa mỗi thứ Hai, kiểm khăn giấy mỗi tháng một lần.

### BR-753 · F4-Q01.2
Chỉ sau khi gửi. Khi một người đang có phiếu kiểm mở, ẩn số lượng của các loại hàng đang kiểm với người đó trên mọi màn hình. Phiếu đã gửi không sửa được. Đếm lại thì tạo phiếu mới, và cả hai phiếu nằm trong lịch sử.

> **V1**

Nghiệm thu đề xuất — Hà nhập 20 lít sữa. Chỉ sau khi gửi, màn hình mới hiện số ghi nhận 23 lít và chênh lệch −3 lít.

### BR-754 · F4-Q01.3
Có. Mỗi loại hàng được so với số ghi nhận tại lúc nhập số đếm của hàng đó. Lần bán và phiếu nhập sau đó không ảnh hưởng đến kết quả so sánh. Hàng để ở nhiều nơi được nhập thành một số tổng.

> **V1**

Nghiệm thu đề xuất — Sữa được đếm lúc 9:10 và một ly cà phê được gửi lúc 9:15. Ly cà phê không làm đổi chênh lệch của phiếu kiểm.

### BR-755 · F4-Q01.4
Sau khi người có tùy chọn duyệt chênh lệch kho duyệt. Người kiểm không được tự duyệt, trừ ngoại lệ tại BR-517. Với từng loại hàng, người duyệt chấp nhận, hoặc từ chối và yêu cầu đếm lại. Việc duyệt cộng hoặc trừ phần chênh lệch, không ghi đè lần bán hay phiếu nhập phát sinh sau khi đếm. Chênh lệch bị từ chối không làm đổi tồn. Giá trị của chênh lệch chỉ hiện cho người có quyền xem giá vốn.

> **V1** · Duyệt mọi chênh lệch · **Enhance** · duyệt theo giá trị

Nghiệm thu đề xuất — Phiếu kiểm cho thấy −3 lít. 1 lít được bán trước khi duyệt, nên tồn đi từ 22 lít xuống 19 lít.

### BR-756 · F4-Q01.5
Inventory Staff, Warehouse Manager hoặc Branch Manager lập phiếu hao hụt gồm loại hàng, số lượng và một lý do trong danh sách dưới. Ghi chú và ảnh là tùy chọn. Lời nhắc hạn dùng (BR-733) mở được phiếu hao hụt trực tiếp. Hao hụt từ món đã hủy theo BR-739 và không cần lập thêm phiếu. BR-761 thêm một lý do cho hàng chuyển sang công ty khác.

| Lý do | Ví dụ |
|---|---|
| Hết hạn | 3 hộp sữa quá ngày |
| Hỏng, vỡ | Vỡ 2 chai si rô |
| Đổ, làm sai | Đổ một bình cà phê |
| Pha thử, đào tạo | Nhân viên mới tập pha 5 ly |
| Dùng nội bộ | Nước uống cho nhân viên |

> **V1**

Nghiệm thu đề xuất — 3 hộp sữa quá ngày. Hà mở lời nhắc và ghi 3 hộp là hết hạn.

### BR-757 · F4-Q01.6
Tồn giảm ngay, và người có tùy chọn duyệt chênh lệch kho xem xét sau. Người lập không được tự xem xét, trừ ngoại lệ tại BR-517. Nếu bị từ chối, tồn vẫn giảm và số lượng đó được tính là chênh lệch chưa rõ nguyên nhân. Người lập rút được phiếu ghi nhầm trước khi xem xét, và tồn được trả lại. Hao hụt có thể làm tồn âm vì hàng đã mất thật. Hiện số phiếu chưa xem xét cho người duyệt và trước khi khóa sổ tháng.

> **V1**

Nghiệm thu đề xuất — Hà ghi đổ 2 lít sữa. Tồn giảm ngay. Lan từ chối lý do, và 2 lít chuyển sang chênh lệch chưa rõ nguyên nhân.

### BR-758 · F4-Q01.7
Product Manager có phạm vi toàn doanh nghiệp được đánh dấu một loại hàng là "tính theo kiểm kê". Khi đếm thấy ít hơn, phần giảm là mức dùng bình thường, không phải hàng mất chưa rõ nguyên nhân. Phần giảm vẫn cần duyệt theo BR-755. Hàng đang nằm trong công thức không được đánh dấu như vậy.

> **V1**

Nghiệm thu đề xuất — Khăn giấy giảm từ 20 xuống 8 gói trong một tháng. Báo cáo ghi đã dùng 12 gói và không có hàng thiếu.

### BR-759 · F4-Q01.8
Với từng loại hàng và kho, hiện các số dưới đây giữa hai lần kiểm, kèm phần chưa rõ nguyên nhân theo số lượng và tỷ lệ trên mức dùng theo công thức. Giá trị tiền chỉ hiện cho người có quyền xem giá vốn. Hiện số món chưa có công thức (BR-737) và số phiếu nhập chưa có giá (BR-745) bên cạnh báo cáo. Hệ thống chỉ nêu chênh lệch, không kết luận nguyên nhân hay người gây ra.

| Sữa tươi tại CN01, ngày 1 đến ngày 8 | Số lượng |
|---|---:|
| Đếm được ngày 1 | 20 lít |
| Nhận thêm | + 60 lít |
| Dùng theo công thức | − 55 lít |
| Hao hụt đã ghi | − 2 lít |
| Số phải còn | 23 lít |
| Đếm được ngày 8 | 20 lít |
| Chưa rõ nguyên nhân | − 3 lít |

> **V1** · Báo cáo giữa hai lần kiểm · **Enhance** · tự cảnh báo hao hụt bất thường

Nghiệm thu đề xuất — Báo cáo ghi 3 lít chưa rõ nguyên nhân, khoảng 5% của 55 lít dùng theo công thức.

### BR-760 · F4-R01
Lần kiểm kê đầu tiên của kho đặt tồn đầu kỳ. Người có quyền xem giá vốn nhập giá vốn đầu kỳ, và giá còn thiếu được đánh dấu là chưa đầy đủ (BR-742). Lần kiểm này không tạo hàng mua, không tạo nợ và không tạo chênh lệch chưa rõ nguyên nhân. Hàng không có trong phiếu bắt đầu từ 0. Hệ thống bắt đầu trừ tồn khi phiếu được duyệt theo BR-755. Lần bán giữa lúc đếm và lúc duyệt không được trừ, nên hệ thống khuyên đếm sau giờ đóng cửa và duyệt trước giờ mở cửa kế tiếp. Phần việc này thuộc đợt 2.

> **V1**

Nghiệm thu đề xuất — CN01 đếm được 20 lít sữa sau giờ đóng cửa và phiếu được duyệt. Tồn bắt đầu từ 20 lít, và nợ nhà cung cấp không đổi.

### BR-761 · F4-R02
Trong V1 thì không, dưới dạng điều chuyển. Hệ thống từ chối và giải thích lý do, kể cả khi liên kết kho cấp và khi đóng chi nhánh. Công ty nhận lập phiếu nhập hàng với công ty kia là nhà cung cấp (BR-744). Công ty gửi ghi hàng rời kho với một lý do riêng nêu tên công ty nhận, được xem xét theo BR-757, và lập hóa đơn ngoài hệ thống. Quyết định này sửa BR-75 và BR-590. Tư vấn thuế xác nhận chứng từ trước khi phát hành. Phần việc này thuộc đợt 2. BR-809 chỉ cho phép một chủ thể trong V1, nên trường hợp này chỉ phát sinh trong Enhance.

> **V1** · Điều chuyển trong cùng chủ thể pháp lý · **Enhance** · bán nội bộ có hóa đơn riêng

Nghiệm thu đề xuất — K01 thuộc công ty A và CN03 thuộc công ty B. Điều chuyển giữa hai kho bị từ chối, và màn hình hướng dẫn cách ghi nhận hàng.

### BR-762 · F4-R03
Khi một chứng từ kho mang thời điểm trước lần kiểm đã duyệt gần nhất của cùng loại hàng và kho, cảnh báo và hỏi lần kiểm đó đã phản ánh biến động này chưa. Nếu rồi, giữ chứng từ cùng nợ và giá, không đổi tồn, và sửa lại số phải còn cùng chênh lệch chưa rõ nguyên nhân của lần kiểm. Nếu chưa, đổi tồn như thường. Ghi lại câu trả lời và người trả lời. Phần việc này thuộc đợt 2.

> **V1**

Nghiệm thu đề xuất — 24 lít nhận ngày 7 được nhập ngày 9, sau lần kiểm ngày 8. Hà trả lời đã phản ánh. Nợ được ghi, tồn giữ nguyên và phần thừa 24 lít được giải thích.

### BR-763 · G1-Q01.1
Không. Tên và số điện thoại của khách chỉ nằm trên một đơn (BR-532) và được xóa theo BR-603. V1 không nối các đơn của cùng một khách. Hồ sơ khách hàng là phần đầu tiên của Enhance, đi cùng việc xin đồng ý, cho khách xem và xóa dữ liệu.

> **Enhance**

Nghiệm thu đề xuất — Cùng một số điện thoại có trên hai đơn. Không màn hình nào trong V1 hiện hai đơn đó là của một khách.

### BR-764 · G1-Q01.2
Không. Tích điểm và tem làm sau hồ sơ khách hàng trong Enhance. Trong lúc chờ, quán dùng thẻ tem giấy và ghi ly tặng theo BR-675 với lý do "khách quen".

> **Enhance**

Nghiệm thu đề xuất — Khách đưa thẻ giấy đủ tem. Ly cà phê tặng được duyệt và báo cáo ghi là tặng khách quen.

### BR-765 · G1-Q01.3
Product Manager lập khuyến mãi đơn giản gồm các thành phần dưới đây, và người có tùy chọn duyệt giá duyệt một lần (BR-516, BR-553). Sau đó nhân viên áp dụng vào đơn mà không cần duyệt thêm, chỉ khi khuyến mãi còn hiệu lực tại chi nhánh đó. Sửa khuyến mãi cần duyệt lại, dừng khuyến mãi thì không. Mỗi món nhận tối đa một khuyến mãi. Mức giảm tính trên giá món hoặc size, không tính trên phụ thu tùy chọn, và số còn lại phải lớn hơn 0. Có thể giảm giá tiếp theo BR-675 trên số tiền còn lại và phải duyệt riêng. Đơn, hóa đơn và báo cáo hiện giá gốc và phần giảm. Phần việc này thuộc đợt 2.

| Thành phần | Ví dụ |
|---|---|
| Tên | Giờ vàng trà sữa |
| Mức giảm | 20%, hoặc một số tiền cố định |
| Món áp dụng | Danh mục trà sữa |
| Chi nhánh | CN01, CN02 |
| Thời gian | 1/3 đến 31/3, 14:00–16:00 |
| Kết quả | Ly trà sữa 40.000đ còn 32.000đ |

> **V1** · Khuyến mãi đơn giản duyệt một lần · **Enhance** · mã voucher, ưu đãi tự động và kết hợp, ngân sách

Nghiệm thu đề xuất — Lúc 15:00 Nam áp dụng khuyến mãi cho ly trà sữa và giá còn 32.000đ. Lúc 16:05 máy chủ từ chối áp dụng cho món mới.

### BR-766 · G1-Q01.4
Không. Thẻ quà tặng và tiền trả trước thuộc Enhance và cần kiểm tra pháp lý, kế toán trước. Tiền khách trả trước là khoản quán còn nợ khách, chưa phải doanh thu cho đến khi được dùng.

> **Enhance**

Nghiệm thu đề xuất — V1 không có màn hình nhận tiền khi chưa có đơn.

### BR-767 · G1-Q01.5
Không. Tin marketing thuộc Enhance, cần khách đồng ý riêng và có cách từ chối nhận tin. Số điện thoại trên đơn không bao giờ được dùng cho việc này (BR-532).

> **Enhance**

Nghiệm thu đề xuất — Không file hay danh sách nào trong V1 xuất số điện thoại của khách để quảng cáo.

### BR-768 · G1-Q01.6
V1 xử lý khiếu nại bằng các thao tác đã có: hủy hoặc làm lại món (BR-570, BR-739), tặng món (BR-675) hoặc hoàn tiền (BR-587), mỗi thao tác có lý do trong lịch sử đơn. Đếm được các lý do theo chi nhánh và món. V1 không đăng đánh giá.

> **V1** · Lý do trên các thao tác đã có · **Enhance** · khảo sát, đánh giá và theo dõi khiếu nại

Nghiệm thu đề xuất — CN01 hoàn tiền 6 lần trong một tuần, 4 lần vì pha sai. Lịch sử đơn cho biết cả hai con số.

### BR-769 · H1-Q01.1
Chưa có trong V1. Khách quét mã để xem menu (BR-662) và nhân viên ghi đơn. Đặt món bằng QR là phần đầu tiên của nhóm H trong Enhance. Thiết kế phải ngăn được đơn từ khách đã rời bàn.

> **Enhance**

Nghiệm thu đề xuất — Khách quét mã ở bàn 5. Trang hiện menu và không có nút đặt món.

### BR-770 · H1-Q01.2
Cashier nhập đơn là mang đi, kèm tên nền tảng, mã đơn của nền tảng và tổng tiền nền tảng hiển thị. Giá món giữ như đã duyệt, phần còn lại là một khoản chênh lệch giá, có thể âm. Đây là số tiền duy nhất được nhập tay trên đơn (BR-668). Đơn được tính là đã trả với phương thức là nền tảng đó, vào danh sách pha chế ngay và không tính vào ngăn kéo (BR-699). Từ chối mã đơn nền tảng đã dùng tại chi nhánh đó trong cùng ngày kinh doanh. Accountant ghi phí và số thực nhận theo kỳ (BR-725). Không lưu thông tin liên hệ của khách từ nền tảng. Tư vấn thuế xác nhận ai lập hóa đơn và theo số tiền nào trước khi phát hành, nên đến lúc đó chưa bật hóa đơn cho các đơn này. Quyết định này sửa BR-564 và thuộc đợt 2.

| Đơn GrabFood | Số tiền |
|---|---:|
| Giá tại quán | 40.000đ |
| Chênh lệch giá trên nền tảng | + 10.000đ |
| Tổng khách trả | 50.000đ |
| Phí nền tảng, ghi khi kết toán | − 12.500đ |
| Quán thực nhận | 37.500đ |

> **V1** · Nhập tay · **Enhance** · kết nối tự động với từng nền tảng

Nghiệm thu đề xuất — Nam nhập đơn GrabFood GF-123 với 50.000đ. Doanh thu là 50.000đ, ngăn kéo không đổi, và nhập lại GF-123 trong ngày bị từ chối.

### BR-771 · H1-Q01.3
Không. Nhân viên nhập đơn gọi điện là mang đi kèm tên và số điện thoại (BR-532). Quán tự sắp xếp việc giao, và V1 không lưu địa chỉ, vùng giao, phí giao hay tài xế.

> **Enhance**

Nghiệm thu đề xuất — Đơn gọi điện được nhập là mang đi. Không trường nào trong V1 hỏi địa chỉ.

### BR-772 · H1-Q01.4
Không. Trang menu cho khách (BR-662) hiện thêm địa chỉ chi nhánh, số điện thoại của quán, giờ mở cửa và quán có đang mở không. Đường dẫn của trang chia sẻ được trên mạng xã hội và bản đồ. Phần việc này thuộc đợt 2.

> **V1** · Thông tin chi nhánh trên trang menu · **Enhance** · website có nhiều trang, quản lý nội dung và tên miền riêng

Nghiệm thu đề xuất — CN01 đang tạm ngừng. Trang của quán hiện "Tạm đóng cửa" kèm giờ mở cửa thường ngày.

### BR-773 · H1-Q01.5
Không. Ứng dụng cho khách làm sau hồ sơ khách hàng (BR-763) trong Enhance và bắt đầu trên trình duyệt, để khách không phải cài đặt.

> **Enhance**

Nghiệm thu đề xuất — Không màn hình nào của V1 cho khách đăng nhập.

### BR-774 · H1-Q01.6
Hiện tên và logo thương hiệu trên trang menu cho khách và trên biên nhận. Khi thương hiệu chưa có logo, hiện tên. Màn hình nhân viên dùng chung một giao diện dễ đọc cho mọi thương hiệu và cho biết đang ở thương hiệu, chi nhánh nào.

> **V1** · Tên và logo · **Enhance** · màu, phông chữ, bố cục và tên miền riêng (BR-23)

Nghiệm thu đề xuất — Hai thương hiệu dùng cùng một màn hình ghi đơn. Biên nhận của mỗi bên mang tên và logo riêng.

### BR-775 · I1-Q01.1
Quán tiếp tục tự xếp lịch. Lịch làm việc là tính năng nhân sự đầu tiên trong Enhance.

> **Enhance**

Nghiệm thu đề xuất — Quán dùng bảng tính mà không cần nhập lại lịch làm việc.

### BR-776 · I1-Q01.2
V1 chưa chấm công. Không dùng ca bán hàng (BR-572) để tính giờ công.

> **Enhance** · Chấm công

Nghiệm thu đề xuất — Đóng ca bán hàng muộn không làm tăng giờ công. Nhân viên bếp có thể làm việc mà không mở ca bán hàng.

### BR-777 · I1-Q01.3
Kế toán chỉ ghi tổng lương tháng vào chi phí (BR-716). Tính lương từng người thuộc Enhance.

> **V1** · Tổng chi phí lương · **Enhance** · tính lương từng người

Nghiệm thu đề xuất — CN01 ghi 45.000.000đ cho tháng 3 mà không nhập lương từng người.

### BR-778 · I1-Q01.4
Lưu người thực hiện trong lịch sử từng thao tác. V1 không xếp hạng doanh thu hay tính hoa hồng.

> **V1** · Lịch sử thao tác · **Enhance** · đánh giá và hoa hồng

Nghiệm thu đề xuất — Quản lý tra được ai hủy món mà không xếp hạng nhân viên theo doanh thu.

### BR-779 · I1-Q01.5
Trong đợt 2, gom việc cần xử lý của các chi nhánh vào một danh sách. Chỉ hiện việc thuộc chi nhánh và quyền xử lý của người dùng. Ưu tiên việc đang khiến khách phải chờ. Cho phép mở trực tiếp giao dịch gốc và giữ nguyên quy trình phê duyệt, MFA và lịch sử của từng phân hệ.

> **V1** · Đợt 2

Nghiệm thu đề xuất — Lan thấy yêu cầu hủy món khiến khách tại CN01 phải chờ trước khoản thiếu 50.000đ hôm qua tại CN02. Lan không thấy việc của CN03 ngoài phạm vi.

### BR-780 · I1-Q01.6
Dùng tổng kết ngày (BR-585) để xem ca chưa đóng, đơn chưa thanh toán và chênh lệch ca chờ duyệt. Checklist mở quán, đóng quán, vệ sinh và kiểm tra thiết bị có thể làm sau.

> **V1** · Tổng kết ngày · **Enhance** · checklist chi tiết

Nghiệm thu đề xuất — Quản lý thấy đơn chưa thanh toán mà không cần hoàn thành checklist vệ sinh.

### BR-781 · I1-Q01.7
Ghi chi phí sửa chữa theo BR-716. Quản lý thiết bị và lịch bảo trì thuộc Enhance.

> **V1** · Chi phí sửa chữa · **Enhance** · thiết bị và bảo trì

Nghiệm thu đề xuất — Ghi chi phí sửa máy pha cà phê mà không cần đăng ký máy.

### BR-782 · J1-Q01.1
Hiện các số dưới đây theo ngày kinh doanh (BR-37), cả trong ngày lẫn trong tổng kết ngày, có chia tiền bán theo phương thức thanh toán. Hiện riêng đơn chưa thanh toán và khoản chưa thu được (BR-705), không trừ vào tiền bán. Quy tắc này thay cho một con số doanh thu duy nhất trong BR-585. Chỉ người được xem doanh thu mới thấy các số này (BR-566).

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

Nghiệm thu đề xuất — Khoản chuyển 65.000đ không về tài khoản. Tiền bán sau hoàn vẫn là 4.900.000đ và 65.000đ hiện là chưa thu được.

### BR-783 · J1-Q01.2
Tính tổng tiền khách trả trên nền tảng là tiền bán. Khi đối soát, ghi riêng phí nền tảng và số tiền thực nhận (BR-725), không cộng thêm vào tiền bán hay tiền mặt trong két (BR-770). Phần này thuộc đợt 2.

> **V1**

Nghiệm thu đề xuất — Đơn GrabFood có giá tại quán 40.000đ và khách trả 50.000đ. Tiền bán là 50.000đ. Khi đối soát, hệ thống ghi phí 12.500đ và thực nhận 37.500đ.

### BR-784 · J1-Q01.3
Tính khoản hoàn vào ngày kinh doanh ghi nhận việc hoàn và liên kết với đơn gốc. Tiền bán của ngày gốc giữ nguyên. Ngày ít đơn có thể hiện số âm.

> **V1**

Nghiệm thu đề xuất — Đơn 100.000đ hôm thứ Hai được hoàn 30.000đ hôm thứ Ba. Thứ Hai vẫn là 100.000đ, thứ Ba không có đơn khác nên hiện −30.000đ, và cả hai ngày cộng lại là 70.000đ.

### BR-785 · J1-Q01.4
Hiện các chi nhánh trong một bảng cho cùng kỳ, theo chi nhánh và kênh bán. Giới hạn dữ liệu theo phạm vi của người dùng trước khi tính tổng (BR-488) và yêu cầu vai trò có phạm vi thương hiệu hoặc doanh nghiệp (BR-530). Chỉ mở được đơn gốc khi có quyền xem đơn. Phần này thuộc đợt 2. BR-800 mở rộng cho người quản lý nhiều chi nhánh.

> **V1** · Một bảng so sánh · **Enhance** · xếp hạng, bộ lọc tùy chỉnh và gửi báo cáo định kỳ

Nghiệm thu đề xuất — Lan chỉ có quyền tại CN01. Lan không thấy tổng của chuỗi hay số liệu của CN02.

### BR-786 · J1-Q01.5
Hiện số lượng và tiền bán theo món, size, tùy chọn và nhóm món. Dùng số tiền sau giảm giá, trước hoàn, trong đó giảm giá cả đơn được chia theo BR-675 và combo được chia theo BR-654. Hiện chênh lệch giá trên nền tảng thành một dòng riêng để tổng báo cáo bằng tiền bán sau giảm giá (BR-782). Combo và đơn nền tảng được thêm ở đợt 2.

> **V1** · Báo cáo món cố định · **Enhance** · gợi ý cho menu

Nghiệm thu đề xuất — Một ly cà phê sữa bán trong combo cộng thêm một ly và 24.545đ vào dòng cà phê, và giá combo không bị tính lần nữa.

### BR-787 · J1-Q01.6
Hiện số lần và giá trị của giảm giá, món tặng, món hủy, hoàn tiền và khách bỏ đi, gom theo lý do. Giữ riêng từng nhóm, không cộng thành một tổng thất thoát. Không xếp hạng nhân viên (BR-778). Tên người liên quan nằm trong lịch sử đơn, và tổng kết ngày vẫn hiện tên theo BR-677. Chỉ mở được đơn gốc khi có quyền xem đơn.

> **V1** · Tổng theo lý do · **Enhance** · tự động cảnh báo số liệu bất thường

Nghiệm thu đề xuất — CN01 có 6 lần hoàn tiền trong tuần, 4 lần do làm sai món. Báo cáo hiện cả hai số mà không liệt kê nhân viên.

### BR-788 · J1-Q01.7
Hiện tiền bán sau hoàn và chi phí đã duyệt (BR-715) thành hai số riêng cho cùng kỳ, kèm ghi chú rõ rằng phần chênh lệch không phải lợi nhuận. Người xem cần có quyền xem cả hai. V1 không tính lợi nhuận, vì có món chưa có công thức (BR-737) và có phiếu nhập chưa có giá (BR-745). Giá vốn ước tính của từng món vẫn theo BR-742. Phần này thuộc đợt 2.

> **V1** · Hai số riêng · **Enhance** · tính lãi, lỗ

Nghiệm thu đề xuất — Chủ quán thấy tiền bán 150.000.000đ và chi phí đã duyệt 60.000.000đ. Không màn hình nào ghi 90.000.000đ là lợi nhuận.

### BR-789 · J2-Q01.1
Hiện thông báo nghiệp vụ trong một danh sách của ứng dụng, giới hạn theo quyền và phạm vi của người dùng. Mở thông báo sẽ đến giao dịch gốc và không cấp thêm quyền. Tin về tài khoản, bảo mật và dịch vụ giữ các kênh đã chốt, như BR-541, BR-619 và BR-631. V1 không gửi thông báo nghiệp vụ qua email, SMS, Zalo hay thông báo đẩy.

> **V1** · Danh sách trong ứng dụng · **Enhance** · thông báo đẩy qua trình duyệt trước, sau đó SMS và Zalo

Nghiệm thu đề xuất — Nam yêu cầu hoàn tiền. Lan thấy yêu cầu trong danh sách và mở đơn, không có email hay SMS nào được gửi.

### BR-790 · J2-Q01.2
Chỉ gửi các thông báo cố định dưới đây cho người xử lý được việc đó tại chi nhánh. Các thông báo đã quy định ở quy tắc khác vẫn giữ nguyên. Khi đã có người xử lý, thông báo không còn nằm trong phần đang chờ.

| Việc xảy ra | Người nhận |
|---|---|
| Có yêu cầu hủy món, giảm giá hoặc hoàn tiền chờ duyệt | Người có quyền duyệt việc đó tại chi nhánh (BR-516) |
| Bếp không làm được món (BR-696) | Nhân viên bán hàng tại chi nhánh |
| Quá giờ dự kiến mở lại mà chi nhánh vẫn tạm dừng (BR-583) | Branch Manager |
| Qua giờ chốt ngày mà ca chưa đóng | Thu ngân của ca và Branch Manager |
| Có chênh lệch ca chờ duyệt (BR-575) | Người có quyền duyệt chênh lệch ca tại chi nhánh |

> **V1** · Danh sách cố định · **Enhance** · doanh nghiệp tự chọn việc và người nhận

Nghiệm thu đề xuất — Lan và Hà đều duyệt được hoàn tiền tại CN01. Lan duyệt một yêu cầu và yêu cầu đó không còn chờ trong danh sách của Hà. Không ai ở CN02 nhận thông báo.

### BR-791 · J2-Q01.3
Chỉ kết nối với nhà cung cấp hóa đơn điện tử (BR-707). Thanh toán, nền tảng giao hàng và kế toán vẫn làm tay hoặc dùng file CSV (BR-699, BR-770, BR-727). BR-815 thêm dịch vụ gửi email cho tin về tài khoản, bảo mật và dịch vụ.

> **V1** · Nhà cung cấp hóa đơn điện tử · **Enhance** · kết nối thanh toán, giao hàng và kế toán

Nghiệm thu đề xuất — Ngân hàng hoặc nền tảng giao hàng gặp sự cố. Đơn hàng, xác nhận thanh toán bằng tay và ca trong hệ thống vẫn hoạt động.

### BR-792 · J2-Q01.4
Không. V1 không có API công khai hay webhook. Phần mềm khác dùng các file CSV trong BR-727.

> **Enhance**

Nghiệm thu đề xuất — Kế toán xuất file bán hàng tháng 5 rồi nhập vào phần mềm kế toán. Không màn hình nào cấp khóa API.

### BR-793 · J2-Q01.5
Không. Mọi thiết bị có trình duyệt được hỗ trợ đều dùng được sau khi đăng nhập, theo quy tắc phiên trong A2-Q07. V1 không lưu danh sách thiết bị và không giám sát máy in. Thiết kế kỹ thuật liệt kê các trình duyệt được hỗ trợ.

> **V1** · Mọi trình duyệt được hỗ trợ · **Enhance** · đăng ký và giám sát thiết bị

Nghiệm thu đề xuất — Máy tính bảng hỏng giữa ngày. Nam đăng nhập trên máy khác và làm tiếp mà không cần đăng ký máy.

### BR-794 · J3-Q01.1
Tính phí dịch vụ mỗi tháng một lần theo số chi nhánh được tính tại BR-798. Không tính phí theo doanh số, vì mặc định nhân viên nền tảng không thấy doanh thu (BR-534). Mức phí là quyết định kinh doanh, nằm ngoài tài liệu này. Phần này thuộc đợt 3.

> **V1**

Nghiệm thu đề xuất — Mây Coffee có 3 chi nhánh được tính trong tháng 5. Phí tháng 5 bằng 3 lần phí của một chi nhánh, dù các chi nhánh bán được bao nhiêu.

### BR-795 · J3-Q01.2
Cung cấp một gói có mọi chức năng V1. Không khóa chức năng nào theo gói. Phần này thuộc đợt 3.

> **V1** · Một gói · **Enhance** · nhiều gói và cam kết theo gói

Nghiệm thu đề xuất — Quán có một chi nhánh và chuỗi mười chi nhánh thấy cùng các chức năng, chỉ giới hạn theo quyền của từng người dùng.

### BR-796 · J3-Q01.3
Cho doanh nghiệp mới dùng thử 30 ngày kể từ ngày tạo, với mọi chức năng V1. Gửi thông báo theo BR-597 ít nhất 7 ngày trước khi hết hạn dùng thử. Nếu đến lúc đó chưa ký dịch vụ, doanh nghiệp chuyển sang chỉ xem như mô tả tại BR-597. Quy tắc này bổ sung một lý do cho BR-596. Nếu đã ký, kỳ phí đầu tiên là tháng trọn vẹn đầu tiên sau thời gian dùng thử. Phần này thuộc đợt 3.

> **V1**

Nghiệm thu đề xuất — Mây Coffee hết dùng thử ngày 12 tháng 5 và ký dịch vụ ngày 10 tháng 5. Không có gì bị gián đoạn, và kỳ phí đầu tiên là tháng 6.

### BR-797 · J3-Q01.4
Doanh nghiệp chuyển khoản bên ngoài hệ thống. Platform Admin ghi từng kỳ phí tháng là đã trả hay chưa trả, kèm số chi nhánh, số tiền và ngày trả. Organization Admin xem được các bản ghi này của doanh nghiệp mình. Ghi nhật ký mọi thay đổi kèm người thực hiện. Phí quá hạn theo BR-597, và không có gì chuyển sang chỉ xem khi chưa có thông báo đó. Phần này thuộc đợt 3.

> **V1** · Ghi bằng tay · **Enhance** · thu phí tự động

Nghiệm thu đề xuất — Một khoản đã trả bị ghi nhầm là chưa trả. Lan thấy điều đó trong 7 ngày báo trước, Platform Admin sửa lại và không chi nhánh nào chuyển sang chỉ xem.

### BR-798 · J3-Q01.5
Tính các chi nhánh có vòng đời đang hoạt động (BR-579) vào ngày đầu tháng, gồm cả chi nhánh tạm dừng. Không tính bản nháp và chi nhánh đã lưu trữ. Chi nhánh kích hoạt sau ngày đó được tính từ tháng sau, còn chi nhánh lưu trữ giữa tháng vẫn tính cho tháng đó. Phần này thuộc đợt 3.

| Mây Coffee vào ngày 1 | Được tính |
|---|---:|
| CN01 và CN02, đang kinh doanh | 2 |
| CN03, tạm dừng để sửa quán | 1 |
| CN04, bản nháp | 0 |
| CN05, đã lưu trữ | 0 |
| Tổng trong tháng | 3 |

> **V1** · Đếm vào ngày đầu tháng · **Enhance** · phí theo ngày

Nghiệm thu đề xuất — CN04 được kích hoạt ngày 10. Tháng này không tính thêm và CN04 được tính từ tháng sau.

### BR-799 · J3-R01
Khi nền tảng giao hàng hủy đơn hoặc trả tiền cho khách, ghi một khoản hoàn với phương thức là nền tảng đó, kèm lý do và người duyệt theo BR-587. Khoản hoàn có thể là cả đơn hoặc một phần, không vượt số đã trả. Tiền bán giảm vào ngày hoàn (BR-784) và số tiền chờ đối soát giảm theo (BR-725). Két và quỹ ngân hàng không đổi. Thu ngân cho biết món đã làm hay chưa, và tồn kho theo BR-739. Quy tắc này mở rộng BR-706 và thuộc đợt 2.

> **V1**

Nghiệm thu đề xuất — GrabFood hủy đơn 50.000đ sau khi cà phê đã làm xong. Tiền bán sau hoàn giảm 50.000đ, két không đổi và ly cà phê được ghi là hao hụt.

### BR-800 · J3-R02
Hiện bảng so sánh tại BR-785 cho người được xem doanh thu ở từ hai chi nhánh trở lên, với đúng các chi nhánh đó. Tổng chỉ gồm các chi nhánh này và ghi rõ số chi nhánh. Không hiện trung bình, xếp hạng hay dấu hiệu nào về chi nhánh khác. Quy tắc này sửa BR-530 và BR-785 và thuộc đợt 2.

> **V1**

Nghiệm thu đề xuất — Lan quản lý CN01 và CN02 trong thương hiệu có bốn chi nhánh. Bảng hiện CN01, CN02 và "Tổng 2 chi nhánh", không có gì về hai chi nhánh còn lại.

### BR-801 · J3-R03
Thêm kênh bán, mã đơn nền tảng và chênh lệch giá trên nền tảng vào file bán hàng, thêm ngày kinh doanh của từng khoản hoàn vào file thanh toán. Với cùng kỳ và cùng phạm vi, các file cộng lại bằng tiền bán sau giảm giá và sau hoàn tại BR-782. Quy tắc này sửa BR-727 và thuộc đợt 2.

> **V1**

Nghiệm thu đề xuất — Kế toán xuất dữ liệu tháng 5 của CN01. File bán hàng cùng các khoản hoàn trong file thanh toán cho ra đúng tiền bán sau hoàn của báo cáo tháng 5.

### BR-802 · J3-R04
Doanh nghiệp hết dùng thử mà chưa ký dịch vụ đi theo các mốc của BR-612: 90 ngày chỉ xem, thông báo đóng trước 30 ngày, rồi đóng theo BR-607. Vẫn xuất được dữ liệu cho đến ngày đóng. Ký dịch vụ trước ngày đó thì hoạt động trở lại. Điều khoản dịch vụ phải nêu rõ quy tắc này trước khi phát hành. Quy tắc này mở rộng BR-612 và thuộc đợt 3.

> **V1**

Nghiệm thu đề xuất — Một quán ký dịch vụ vào ngày thứ 100 sau khi hết dùng thử. Quán dùng lại bình thường với toàn bộ dữ liệu.

### BR-803 · A8-R04
Người trực, giữ vai trò nền tảng bất kỳ, nhận sự cố và cập nhật (BR-627). Platform Admin đăng trạng thái và lên lịch bảo trì (BR-631, BR-633). Khi có sự cố mà không có Platform Admin, người trực được đăng trạng thái, và nhật ký ghi rõ việc đó. Platform Admin ghi kết quả từng lần khôi phục thử, và một Người duyệt là người khác xác nhận kết quả (BR-630). Quy tắc này mở rộng BR-620.

> **V1**

Nghiệm thu đề xuất — Một nhân viên Hỗ trợ đang trực nhận sự cố lúc 02:40. Kết quả khôi phục thử do Platform Admin ghi vẫn chưa được xác nhận cho đến khi một người khác có vai trò Người duyệt kiểm tra.

### BR-804 · A8-R05
Khi việc khóa vì tranh chấp bắt đầu trong 30 ngày chờ tại BR-601, thời gian chờ tạm dừng. Hết khóa, thời gian chờ chạy tiếp với số ngày còn lại. Trong lúc đó doanh nghiệp vẫn chỉ xem, và thông báo khóa cho mọi bên đã biết nêu số ngày còn lại. Quy tắc này sửa BR-601 và thuộc đợt 3.

> **V1**

Nghiệm thu đề xuất — Việc khóa bắt đầu ngày thứ 20 và kéo dài 30 ngày. Doanh nghiệp đóng sau khi hết khóa 10 ngày, không đóng ngay ngày hết khóa.

### BR-805 · A8-R06
Việc khóa vì tranh chấp hoãn việc đóng do chưa trả phí hoặc hết dùng thử. Doanh nghiệp vẫn chỉ xem, các mốc trong BR-612 và BR-802 tạm dừng và chạy tiếp khi hết khóa. Khoản nợ vẫn còn, và trả nợ thì dùng lại bình thường ngay cả khi đang khóa. Quy tắc này sửa BR-612 và thuộc đợt 3.

> **V1**

Nghiệm thu đề xuất — Việc khóa bắt đầu ngày thứ 15 của thông báo đóng trước 30 ngày. Hết khóa, còn 15 ngày báo trước rồi mới đóng.

### BR-806 · A8-R07
Khi việc khóa vì tranh chấp bắt đầu trong 24 giờ chờ tại BR-622, yêu cầu khôi phục dừng hẳn. Không thêm hoặc gỡ quản trị viên nào. Sau tranh chấp, yêu cầu mới cần đầu mối chủ sở hữu xác nhận lại và hai người duyệt lại. Việc chặn tài khoản bị chiếm theo BR-598 vẫn giữ nguyên. Quy tắc này sửa BR-622 và thuộc đợt 3.

> **V1**

Nghiệm thu đề xuất — Việc khóa bắt đầu khi đã chờ 10 giờ. Yêu cầu cũ không bao giờ hoàn tất, kể cả sau khi hết khóa.

### BR-807 · A8-R08
Doanh nghiệp đang chỉ xem vì quá hạn phí hoặc hết dùng thử được yêu cầu đóng theo BR-599. Doanh nghiệp cũng được làm nốt việc còn lại tại BR-590, nhưng không được bán đơn mới. Từ chối yêu cầu khi đang khóa vì tranh chấp (BR-624) hoặc khi cả doanh nghiệp bị chặn vì bảo mật (BR-598), và hiện lý do. Quy tắc này giữ đúng BR-600, theo đó phí chưa trả không chặn việc đóng, và thuộc đợt 3.

> **V1**

Nghiệm thu đề xuất — Mây Coffee nợ một tháng phí và đang chỉ xem. Doanh nghiệp chuyển hết tồn của CN02 đi, lưu trữ chi nhánh và yêu cầu đóng, còn đơn mới bị từ chối.

### BR-808 · A8-R09
Truy cập khẩn cấp (BR-536) và quyền hỗ trợ do doanh nghiệp cấp (BR-535) tồn tại song song. Mỗi quyền giữ người dùng, phạm vi, thời hạn và nhật ký riêng, và kết thúc quyền này không làm hết quyền kia. Người có cả hai thấy rõ mỗi lần xem đang dùng quyền nào. Doanh nghiệp thấy cả hai và chỉ thu hồi được quyền do mình cấp. Phần này thuộc đợt 3.

> **V1**

Nghiệm thu đề xuất — S01 được cấp quyền xem K01 đến 18:00, còn S02 mở truy cập khẩn cấp vào CN01 đến 16:00. Lúc 16:00 chỉ quyền của S02 kết thúc.

### BR-809 · A1-R10
Trong V1, một doanh nghiệp có tối đa một chủ thể pháp lý và mọi chi nhánh dùng chủ thể đó. Bên bán hàng qua hai công ty dùng hai doanh nghiệp trên nền tảng, mỗi doanh nghiệp có menu, kho, quyền nhân viên và báo cáo riêng. Việc từ chối điều chuyển giữa các chủ thể tại BR-761 chỉ có tác dụng khi Enhance cho phép nhiều chủ thể. Quy tắc này chốt BR-08, BR-11 và BR-544 cho V1.

> **V1** · Một chủ thể pháp lý · **Enhance** · nhiều chủ thể, chọn theo thương hiệu hoặc chi nhánh

Nghiệm thu đề xuất — Mây Coffee đã có công ty A và muốn thêm công ty B cho CN03. V1 từ chối và giải thích rằng công ty B cần một doanh nghiệp riêng.

### BR-810 · A1-R11
Chủ thể đầu tiên áp dụng ngay khi Organization Admin nhập. Khi thay đổi về sau, một Organization Admin đề xuất và một người khác duyệt, trừ trường hợp BR-517. Chủ thể mới áp dụng từ ngày đầu của một tháng được chọn sau đó. Đơn, hóa đơn và các tháng đã khóa sổ giữ chủ thể cũ. Mã số thuế khác luôn là chủ thể mới, không phải sửa chủ thể cũ. Trước khi duyệt, hiện tồn kho, nợ nhà cung cấp và hóa đơn đang chờ còn lại, vì kế toán quyết định bên ngoài hệ thống cách chuyển chúng sang chủ thể mới. Quy tắc này mở rộng BR-12.

> **V1**

Nghiệm thu đề xuất — Ngày 10 tháng 6 Lan đề xuất công ty mới và Nam duyệt để áp dụng từ ngày 1 tháng 7. Đơn ngày 30 tháng 6 thuộc công ty cũ, đơn ngày 1 tháng 7 thuộc công ty mới.

### BR-811 · A1-R12
Chỉ bắt buộc có chủ thể pháp lý khi dùng hóa đơn điện tử (BR-707), thiết lập thuế (BR-710) và khóa sổ tháng (BR-726). Đơn hàng, thanh toán, ca, kho và báo cáo ngày vẫn chạy khi chưa có. Khi thiếu, chức năng bị ảnh hưởng nêu rõ cần gì và ai nhập được. Chủ thể nhập sau không tạo hóa đơn cho các đơn trước đó. Tư vấn thuế xác nhận cách quán xử lý các đơn này. Quy tắc này chốt BR-09.

> **V1**

Nghiệm thu đề xuất — Quán mới bán một tuần khi chưa có chủ thể pháp lý. Đơn và ca vẫn chạy, còn khóa sổ tháng bị từ chối kèm yêu cầu nhập chủ thể.

### BR-812 · A3-R06
Người có quyền mời được sửa người nhận của lời mời chưa ai chấp nhận. Liên kết cũ hết hiệu lực ngay. Khi lời mời có kèm vai trò, lời mời mới được gửi đi, nhưng vai trò chỉ có hiệu lực sau khi Organization Admin xác nhận người nhận mới. Cho Organization Admin thấy thông tin liên hệ cũ và mới ở dạng đã che, cùng người đã sửa. Lời mời đã được chấp nhận thì theo quy trình liên kết nhầm tại BR-325. Quy tắc này mở rộng BR-325 và BR-487 và thuộc đợt 1.

> **V1**

Nghiệm thu đề xuất — HR đổi email trên lời mời làm Branch Manager của Lan sang địa chỉ khác. Người nhận mới kích hoạt được tài khoản nhưng chưa có vai trò cho đến khi Organization Admin xác nhận.

### BR-813 · A3-R07
Phiên đăng nhập bằng MFA là đủ để duyệt hủy món, giảm giá, hoàn tiền, chênh lệch ca và chênh lệch kho tại chi nhánh. Người chỉ có các quyền duyệt này trong số quyền nhạy cảm giữ giới hạn 30 phút không thao tác và tổng cộng 12 giờ. Người có thêm quyền nhạy cảm khác giữ giới hạn chặt hơn tại BR-458. Yêu cầu xác minh riêng khi tự duyệt yêu cầu của mình (BR-517), xuất dữ liệu (BR-511), đổi tài khoản nhận tiền (BR-702) và cấp vai trò hoặc tùy chọn (BR-512). Các việc khác trong BR-512 giữ nguyên. Quy tắc này chốt BR-450, sửa BR-520 và thuộc đợt 1.

> **V1** · Danh sách cố định · **Enhance** · ngưỡng theo số tiền

Nghiệm thu đề xuất — Lan đăng nhập bằng MFA lúc 07:00 và duyệt 20 lần hủy món đến trưa mà không phải nhập thêm mã. Đổi tài khoản nhận tiền lúc trưa thì phải xác minh lại.

### BR-814 · A3-R08
Đặt hồ sơ nhân viên, tài khoản và vai trò, menu và giá, danh sách bàn, thiết lập chi nhánh và thiết lập thương hiệu trong khu vực quản lý của ứng dụng doanh nghiệp (PA-Q02). Mỗi người chỉ thấy chức năng thuộc vai trò của mình, và máy chủ từ chối các chức năng khác (BR-472). HR thấy hồ sơ và phân công nhân viên trong phạm vi, không thấy doanh số. Product Manager thấy menu và giá. Thông báo, thiết lập tài khoản cá nhân và việc chuyển doanh nghiệp nằm ngoài các khu vực và dành cho mọi người. Phần này thuộc đợt 1.

> **V1**

Nghiệm thu đề xuất — Người dùng HR của CN01 mở khu vực quản lý và thấy hồ sơ nhân viên của CN01. Báo cáo bán hàng ngày không hiện, và liên kết trực tiếp đến báo cáo bị từ chối.

### BR-815 · A2-R01
V1 chưa xác minh số điện thoại lẫn email cá nhân. Cả hai là trường bắt buộc (BR-252), chỉ được kiểm tra đúng dạng và được ghi là "chưa xác minh". Người dùng chỉ đăng nhập bằng tên đăng nhập, vì BR-384 chỉ cho dùng thông tin đã xác minh. Liên kết mời được gửi đến email, và người mời cũng sao chép được liên kết. Mã lấy lại mật khẩu và thông báo bảo mật được gửi đến email đã khai báo. Mỗi email chỉ thuộc một tài khoản nghiệp vụ tại một thời điểm, còn hai tài khoản được có cùng số điện thoại. Người kích hoạt bằng email đã có người dùng được yêu cầu đăng nhập bằng tài khoản có sẵn. Khi lời mời được chấp nhận, người mời thấy tên và thời điểm, và thu hồi quyền được ngay (BR-338). Dịch vụ gửi email phục vụ tin về tài khoản, bảo mật và dịch vụ (BR-789), không tính là kết nối nghiệp vụ theo BR-791. Quy tắc này thay BR-328 và BR-329 trong V1 và sửa BR-251, BR-254, BR-316, BR-526, BR-541, BR-619, BR-622 và BR-626. Phần này thuộc đợt 1.

> **V1** · Bắt buộc có số điện thoại và email, chưa xác minh · **Enhance** · xác minh, và đăng nhập bằng số điện thoại hoặc email

Nghiệm thu đề xuất — Lan nhập số điện thoại và email rồi kích hoạt tài khoản mà không cần mã nào. Cả hai hiện là chưa xác minh, và Lan đăng nhập bằng tên đăng nhập.

## 4. Vấn đề còn mở và rủi ro
- [Rà soát A.2](A2-review.md) · BR-622, BR-626 và BR-634 đã chốt việc khôi phục và hạn lời mời. Từng module giao dịch còn phải quy định cách xử lý gửi trùng (BR-462).
- A1-Q08. Chốt quy tắc tự động tạo, duyệt và phát hành lệnh sản xuất tại M29. **Enhance**
- A1-Q07. BR-738, BR-740 và BR-761 đã chốt việc trừ tồn, tồn âm và điều chuyển trong V1. Còn mở cách chọn kho khi cấu hình xung đột. **Enhance**
- A1-Q05. Còn mở vai trò phê duyệt và quy tắc phân bổ doanh thu, trừ kho, hoàn tiền, đối soát, chủ thể khi tách nơi bán và thực hiện. **Enhance**
- A1-Q06. Cần làm rõ cách chọn giữa nhiều địa điểm đủ điều kiện và xử lý đơn hẹn bị ảnh hưởng. Không mặc định có địa điểm chính. **Enhance**
- M44. Làm rõ cách tính phí, quy trình khiếu nại, kiểm tra tuân thủ và ảnh hưởng của đình chỉ đến quyền cấp lại. A1-Q12 xử lý quyền cung ứng liên doanh nghiệp. **Enhance**
- A1-Q03. [Rà soát A.1](A1-review.md) · BR-809–BR-811 đã chốt A1-R10–A1-R12. Nhiều chủ thể pháp lý trong một doanh nghiệp thuộc **Enhance**. Tư vấn thuế phải xác nhận cách xử lý các đơn bán trước khi nhập chủ thể.
- A1-Q10. Làm rõ công thức và hạch toán trong nhóm tài chính. **Enhance**
- [Rà soát A.3](A3-review.md) · BR-516–BR-520 và BR-812–BR-814 đã chốt A3-R01–A3-R08.
- [Rà soát A.4](A4-review.md) · BR-541–BR-542 đã chốt A4-R01–A4-R02. Vai trò hỗ trợ của nền tảng, bằng chứng và tranh chấp chuyển sang A.8.
- [Rà soát A.5](A5-review.md) · Không còn tình huống mở. Món chưa có giá đã duyệt chuyển sang M10.
- [Rà soát A.6](A6-review.md) · BR-586–BR-588 đã chốt A6-R01–A6-R03. Giảm giá, hoàn một phần và ảnh hưởng tồn khi hủy món chuyển sang M13, M20 và M25–M27.
- [Rà soát A.7](A7-review.md) · BR-610–BR-612 đã chốt A7-R01–A7-R03. Mọi hạn lưu tại BR-603, BR-610 và BR-616 cần rà soát pháp lý trước khi phát hành, và điều khoản dịch vụ phải nêu BR-597, BR-600, BR-607, BR-612.
- [Rà soát nhóm B](B-review.md) · BR-669–BR-670 đã chốt B5-R01–B5-R02. Thuế, công thức và báo cáo chuyển sang M21, M26 và M46.
- [Rà soát nhóm C](C-review.md) · BR-690–BR-692 đã chốt C3-R01–C3-R03. Ảnh hưởng tồn và báo cáo chuyển sang M26–M27 và M46.
- Điều kiện phát hành · Tư vấn thuế và nhà cung cấp hóa đơn điện tử phải xác nhận BR-707–BR-712 theo Nghị định 254/2026, trước hết là hệ thống trên trình duyệt có được xem là máy tính tiền hay không. Xem [E.2](modules/E-payments-and-finance/02-taxes-and-invoices.md).
- [Rà soát nhóm D và E](E-review.md) · BR-728–BR-729 đã chốt E4-R01–E4-R02. Tư vấn thuế phải trả lời bốn câu hỏi về hóa đơn nêu tại đó trước khi phát hành.
- [Rà soát nhóm F](F-review.md) · BR-760–BR-762 đã chốt F4-R01–F4-R03. Kế toán hoặc tư vấn thuế phải trả lời các câu hỏi nêu tại đó trước khi phát hành, gồm chứng từ cho hàng chuyển sang công ty khác.
- Điều kiện phát hành · Tư vấn thuế phải xác nhận ai lập hóa đơn cho đơn từ nền tảng giao hàng và theo số tiền nào (BR-770). Xem [H.1](modules/H-digital-sales/01-digital-channels.md).
- [Rà soát nhóm G–J](J-review.md) · BR-799–BR-802 đã chốt J3-R01–J3-R04. Các điều kiện nêu tại đó phải hoàn thành trước khi phát hành.
- [Rà soát A.8](A8-review.md) · BR-634–BR-636 và BR-803–BR-808 đã chốt A8-R01–A8-R09.
- [Tổng kết nhóm A](A-summary.md) tập hợp điều kiện phát hành, việc cần rà soát pháp lý và câu hỏi chuyển sang nhóm khác.
- Điều kiện phát hành · BR-536, BR-620–BR-622 và BR-625 cần ít nhất hai người vận hành nền tảng.
- M50. BR-794–BR-798 đã chốt cách tính và ghi phí dịch vụ. Mức phí là quyết định kinh doanh, vẫn cần có trước đợt 3.
- [Thiết kế kỹ thuật](technical-design.md) · T1-Q01–T1-Q04 đã chốt. Trước khi lưu dữ liệu khách hàng thật, tư vấn pháp lý phải xác nhận quy định về nơi lưu dữ liệu cá nhân, và ít nhất hai người phải truy cập được bản dự phòng của khóa mã hóa.
- [SRS phần 1a](srs/01a-accounts-and-sign-in.md) đã duyệt. Phải chọn dịch vụ gửi email trước khi xây phần 1a (BR-815). T1-Q05–T1-Q06 đã chốt tại [cấu trúc mã nguồn](code-structure.md) và [thiết kế cơ sở dữ liệu](database-design.md).
- [Rà soát A.1](A1-review.md) tách các tình huống còn mở khỏi 243 quyết định đã chốt.
