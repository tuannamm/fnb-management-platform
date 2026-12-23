# A.2 — Người dùng và định danh

> [Phạm vi phát hành](../../release-scope.md) · Loại bỏ POS và xử lý ngoại tuyến. Thao tác nghiệp vụ cần kết nối mạng. Đã chốt ưu tiên đến J3-R04, A8-R09, A1-R12 và A3-R08. Enhance chỉ xem xét khi cần. Mục đã loại chỉ giữ để tra cứu lịch sử.

## A2-Q01 — Mô hình tài khoản và định danh người dùng · **V1 + Enhance**

### A2-Q01.1 — Tài khoản người dùng nghiệp vụ được quản lý ở cấp nào?

**C.** Tài khoản được quản lý tập trung tại Platform và liên kết đến các Organization.

> **V1**

### A2-Q01.2 — Một người có thể sở hữu bao nhiêu tài khoản nghiệp vụ cá nhân?

**B.** Mỗi người sử dụng một tài khoản nghiệp vụ cá nhân xuyên suốt nền tảng, có cơ chế xử lý trường hợp phát sinh tài khoản trùng.

> **V1**

### A2-Q01.3 — Có cần tách User Account và Employee không?

**B.** Có, quản lý hai đối tượng độc lập và cho phép liên kết.

> **V1**

### A2-Q01.4 — Có cần tách Organization Membership thành một khái niệm nghiệp vụ riêng không?

**B.** Có, mỗi quan hệ giữa tài khoản và doanh nghiệp được quản lý độc lập.

> **V1**

### A2-Q01.5 — Một tài khoản có thể có nhiều Membership trong cùng một Organization không?

**C.** Một Membership hiện hành cho mỗi cặp Account và Organization, bên trong có thể chứa nhiều vai trò, phạm vi và lịch sử tham gia.

> **V1**

### A2-Q01.6 — Một Membership có bắt buộc phải liên kết với Employee không?

**B.** Không bắt buộc, tùy bản chất quan hệ với doanh nghiệp.

> **V1**

### A2-Q01.7 — Hệ thống sử dụng thông tin nào làm định danh cố định của tài khoản?

**C.** Mã định danh duy nhất do hệ thống sinh ra, không thay đổi trong suốt vòng đời tài khoản.

> **V1**

### A2-Q01.8 — Hỗ trợ những loại định danh đăng nhập nào?

**C.** Số điện thoại, email, tên đăng nhập và khả năng liên kết nhà cung cấp định danh bên ngoài. Trong V1, BR-815 chỉ cho đăng nhập bằng tên đăng nhập.

> **V1** · Username (BR-815) · **Enhance** · điện thoại, email và nhà cung cấp ngoài

### A2-Q01.9 — Có bắt buộc người dùng phải có số điện thoại cá nhân không?

**A.** Mọi người dùng nghiệp vụ phải có số điện thoại cá nhân.

> **V1**

### A2-Q01.10 — Một tài khoản có thể liên kết nhiều email và số điện thoại không?

**B.** Mỗi tài khoản được có nhiều email và số điện thoại, phân biệt chính, phụ, trạng thái xác minh và mục đích sử dụng.

> **Enhance**

### A2-Q01.11 — Một email hoặc số điện thoại có thể dùng để đăng nhập nhiều tài khoản nghiệp vụ không?

**B.** Mỗi định danh đăng nhập đã được xác minh chỉ liên kết với một tài khoản nghiệp vụ tại một thời điểm. Trong V1, BR-815 áp dụng quy tắc này cho email chưa xác minh.

> **V1**

### A2-Q01.12 — Username có cần duy nhất trên toàn nền tảng không?

**A.** Username phải duy nhất trên toàn nền tảng. Mã nhân viên vẫn theo phạm vi doanh nghiệp tại BR-256.

> **V1**

### A2-Q01.13 — Mã nhân viên có được sử dụng làm định danh đăng nhập không?

**B.** Cho phép sử dụng trong phạm vi doanh nghiệp khi được cấu hình, kết hợp phương thức xác thực phù hợp.

> **Enhance**

### A2-Q01.14 — Khi Organization Admin tạo nhân viên có thông tin trùng với tài khoản hiện hữu, hệ thống xử lý thế nào?

**C.** Tạo hồ sơ nhân viên tại doanh nghiệp và thực hiện quy trình mời liên kết có xác nhận.

> **V1**

### A2-Q01.15 — Organization Admin có được biết người này đã có tài khoản trên nền tảng không?

**C.** Hiển thị kết quả gửi lời mời và trạng thái xử lý trong doanh nghiệp hiện tại, không tiết lộ sự tồn tại của tài khoản toàn cục.

> **V1**

### A2-Q01.16 — Người nhận có được xem thông tin trước khi đồng ý liên kết không?

**B.** Xem tên doanh nghiệp, thương hiệu, chi nhánh, vị trí công việc, phạm vi dự kiến và người gửi lời mời.

> **V1**

### A2-Q01.17 — Khi nhận lời mời liên kết, người dùng có những lựa chọn nào?

**C.** Chấp nhận, từ chối, báo cáo lời mời sai người hoặc yêu cầu xác minh thêm.

> **V1**

### A2-Q01.18 — Nếu người nhận từ chối liên kết, hồ sơ nhân viên được xử lý thế nào?

**B.** Giữ hồ sơ nhân viên tại doanh nghiệp, không kích hoạt liên kết và quyền truy cập.

> **V1**

### A2-Q01.19 — Nếu email và số điện thoại thuộc hai tài khoản hiện hữu khác nhau thì sao?

**C.** Dừng tự động liên kết, đưa vào quy trình xác minh xung đột định danh.

> **V1**

### A2-Q01.20 — Khi số điện thoại cũ đã được nhà mạng cấp cho người khác, hệ thống xử lý thế nào?

**C.** Có quy trình xác minh và giải phóng định danh, bảo vệ tài khoản cũ và cho phép tái sử dụng số khi đủ điều kiện.

> **V1**

### A2-Q01.21 — Có hỗ trợ hợp nhất tài khoản trùng lặp không?

**C.** Có quy trình hợp nhất được kiểm soát, xác minh quyền sở hữu các tài khoản, xử lý xung đột và giữ lịch sử.

> **Enhance**

### A2-Q01.22 — Một nhân viên có thể tồn tại trong hệ thống mà chưa có tài khoản không?

**B.** Có, cho phép quản lý hồ sơ nhân sự, phân công và các nghiệp vụ nội bộ phù hợp trước khi cấp tài khoản.

> **V1**

### A2-Q01.23 — Một nhân viên làm việc tại nhiều chi nhánh cùng doanh nghiệp có cần tạo nhiều hồ sơ Employee không?

**C.** Một hồ sơ nhân sự chính trong doanh nghiệp, hỗ trợ nhiều phân công, vị trí, hợp đồng và đợt làm việc độc lập.

> **V1** · Một hồ sơ và phân công · **Enhance** · nhiều hợp đồng

### A2-Q01.24 — Khi nhân viên nghỉ việc tại một doanh nghiệp, tài khoản được xử lý thế nào?

**C.** Kết thúc quan hệ làm việc và thu hồi quyền liên quan tại doanh nghiệp đó, giữ tài khoản và các quan hệ độc lập còn hợp lệ.

> **V1**

### A2-Q01.25 — Khi nhân viên nghỉ việc rồi quay lại, hệ thống xử lý thế nào?

**C.** Xác minh hồ sơ cũ, ghi nhận đợt làm việc mới, tái liên kết nếu cần và cấp lại quyền theo công việc hiện tại.

> **V1**

### A2-Q01.26 — Khi thông tin cá nhân tại doanh nghiệp thay đổi, có đồng bộ sang tài khoản toàn cục không?

**C.** Quản lý độc lập, cho phép đề nghị cập nhật từng thông tin và yêu cầu xác nhận phù hợp.

> **V1** · Tách thay đổi cục bộ · **Enhance** · yêu cầu cập nhật từng trường

### A2-Q01.27 — Có nên sử dụng chung tài khoản nghiệp vụ và tài khoản khách hàng không?

**C.** Tách tài khoản nghiệp vụ và tài khoản khách hàng về mục đích, quyền và dữ liệu. Cho phép liên kết danh tính có xác minh khi phát sinh nhu cầu.

> **V1** · Tách danh tính khách và nhân viên · **Enhance** · liên kết đã xác minh

### A2-Q01.28 — Cùng một người sử dụng nhiều ứng dụng White-label thì định danh khách hàng được quản lý thế nào?

**C.** Hỗ trợ danh tính đăng nhập dùng chung khi được phép, nhưng tách hồ sơ khách hàng, dữ liệu và quyền lợi theo phạm vi thương hiệu hoặc chương trình thành viên.

> **Enhance**

### A2-Q01.29 — Tài khoản Platform Admin có nên sử dụng chung với tài khoản nghiệp vụ thông thường không?

**B.** Tách tài khoản quản trị Platform đặc quyền khỏi tài khoản nghiệp vụ cá nhân.

> **V1**

### A2-Q01.30 — Có cho phép nhiều nhân viên sử dụng chung một tài khoản không?

**B.** Không cho phép sử dụng chung tài khoản cá nhân. Hỗ trợ thiết bị dùng chung với định danh nhân viên riêng.

> **V1** · Đăng nhập riêng · **Enhance** · bàn giao nhanh trên máy dùng chung

### A2-Q01.31 — Có cấp tài khoản đăng nhập riêng cho thiết bị không?

**A.** Thiết bị không có tài khoản đăng nhập riêng. Nhân viên xác thực để vận hành máy hoặc mở chế độ giới hạn. Màn hình có thể liên kết với phiên đã xác thực. Thiết bị ngoại vi không có giao diện đăng nhập nhận lệnh được phép. (A2-Q05.32–37)

> **V1** · Không cấp tài khoản cho thiết bị · **Enhance** · màn hình giới hạn và ngoại vi

### A2-Q01.32 — Có hỗ trợ tài khoản dịch vụ và tích hợp hệ thống không?

**B.** Có, hỗ trợ Service Account dành cho hệ thống, ứng dụng và đối tác tích hợp, quản lý quyền và vòng đời riêng.

> **Enhance**

#### Ví dụ · Một tài khoản tại hai doanh nghiệp

```text
U01 · Hà
├── Mây Coffee · MC-018 · Thu ngân CN01
└── Lá Tea · LT-042 · Quản lý CN03 và CN04
```

Lá Tea tạo LT-042 và gửi lời mời. Hà xác nhận bằng U01. Lá Tea chỉ thấy dữ liệu lời mời và việc làm của mình. Nếu Hà từ chối, LT-042 vẫn chưa có quyền truy cập. Người mới kích hoạt tài khoản do quản trị viên cấp theo BR-02.

## A2-Q02 — Hồ sơ người dùng · **V1 + Enhance**

### A2-Q02.1 — Hệ thống quản lý hồ sơ người dùng theo mô hình nào?

**C.** Hồ sơ cá nhân toàn nền tảng kết hợp hồ sơ theo từng doanh nghiệp, hồ sơ nhân sự và hồ sơ khách hàng độc lập.

> **V1** · Hồ sơ cá nhân, thành viên và nhân viên · **Enhance** · hồ sơ khách hàng

### A2-Q02.2 — Có cần tạo Membership Profile cho từng Membership không?

**B.** Mỗi liên kết doanh nghiệp có một hồ sơ hiển thị riêng (Membership Profile), kể cả với người không phải nhân viên.

> **V1**

### A2-Q02.3 — Personal Profile bao gồm những nhóm thông tin nào?

**C.** Hỗ trợ thông tin cơ bản, cá nhân, liên hệ, địa chỉ, bản địa hóa, tùy chọn, quyền riêng tư và trạng thái xác minh. Phân biệt trường bắt buộc, tùy chọn và nhạy cảm.

> **V1** · Định danh và liên hệ tối thiểu · **Enhance** · hồ sơ mở rộng

### A2-Q02.4 — Những thông tin nào bắt buộc khi kích hoạt tài khoản nghiệp vụ?

**B.** Yêu cầu tên hiển thị, số điện thoại cá nhân bắt buộc theo BR-252 và chỉ những thông tin khác cần thiết để đăng nhập, xác thực và khôi phục tài khoản.

> **V1**

### A2-Q02.5 — Có cần quản lý mức độ hoàn thiện hồ sơ không?

**C.** Có, phân biệt mức độ hoàn thiện theo từng mục đích sử dụng và yêu cầu nghiệp vụ.

> **Enhance**

### A2-Q02.6 — Có cần phân biệt các loại tên của người dùng không?

**C.** Phân biệt họ tên, tên thường dùng, tên nội bộ, tên trên hồ sơ lao động, tên phục vụ khách và tên khách hàng theo phạm vi. Username dùng để đăng nhập.

> **V1** · Họ tên và tên hiển thị · **Enhance** · tên theo ngữ cảnh khác

### A2-Q02.7 — Họ tên người dùng được lưu theo cấu trúc nào?

**C.** Hỗ trợ họ tên đầy đủ và các thành phần tên tùy chọn, cho phép hiển thị theo ngôn ngữ và nhu cầu sử dụng.

> **V1** · Họ tên · **Enhance** · định dạng theo vùng

### A2-Q02.8 — Tên hiển thị trong doanh nghiệp có bắt buộc duy nhất không?

**C.** Cho phép trùng tên, cảnh báo khi cần và sử dụng thêm mã nhân viên hoặc thông tin phân biệt phù hợp.

> **V1**

### A2-Q02.9 — Người dùng có thể sử dụng ảnh đại diện khác nhau tại từng doanh nghiệp không?

**B.** Có, phân biệt ảnh cá nhân, ảnh làm việc và ảnh hiển thị công khai.

> **Enhance**

### A2-Q02.10 — Doanh nghiệp có quyền kiểm soát tên và ảnh đại diện trong phạm vi doanh nghiệp không?

**C.** Doanh nghiệp cấu hình chính sách đối với tên và ảnh sử dụng trong phạm vi của mình, cho phép tự chỉnh sửa, yêu cầu duyệt hoặc chỉ quản trị viên được sửa.

> **V1** · Admin sửa đúng phạm vi · **Enhance** · luồng tùy chỉnh

### A2-Q02.11 — Khi không có ảnh đại diện thì hiển thị thế nào?

**C.** Hỗ trợ ảnh mặc định, chữ viết tắt, biểu tượng vai trò hoặc cấu hình nhận diện của doanh nghiệp. Không lấy ảnh ngoài phạm vi được phép.

> **V1** · Chữ cái đầu · **Enhance** · biểu tượng thương hiệu

### A2-Q02.12 — Có phân biệt số điện thoại và email theo mục đích sử dụng không?

**C.** Quản lý độc lập theo mục đích, phạm vi, trạng thái xác minh và quyền sử dụng.

> **V1**

### A2-Q02.13 — Có hỗ trợ nhiều địa chỉ cá nhân không?

**B.** Hỗ trợ nhiều địa chỉ theo loại và mục đích sử dụng.

> **Enhance**

### A2-Q02.14 — Có lưu giấy tờ định danh cá nhân trực tiếp trong Personal Profile không?

**C.** Chỉ thu thập khi nghiệp vụ cần, quản lý trong phạm vi hồ sơ bảo mật riêng với quyền truy cập và thời gian lưu trữ phù hợp.

> **Enhance**

### A2-Q02.15 — Thông tin tài khoản ngân hàng được quản lý ở đâu?

**C.** Quản lý theo hồ sơ thanh toán riêng, phân biệt mục đích nhận lương, nhận lợi nhuận, hoàn ứng và các khoản thanh toán khác.

> **Enhance**

### A2-Q02.16 — Có hỗ trợ thông tin người liên hệ khẩn cấp không?

**B.** Quản lý liên hệ khẩn cấp trong hồ sơ nhân sự từng doanh nghiệp.

> **Enhance**

### A2-Q02.17 — Ai được phép chỉnh sửa Personal Profile?

**B.** Người dùng sở hữu tài khoản, các trường đặc biệt phải qua xác minh hoặc quy trình hỗ trợ được kiểm soát.

> **V1**

### A2-Q02.18 — Organization Admin có được chỉnh sửa hồ sơ cá nhân toàn nền tảng của nhân viên không?

**B.** Không, chỉ quản lý hồ sơ thuộc doanh nghiệp của mình và gửi yêu cầu cập nhật khi cần.

> **V1**

### A2-Q02.19 — Khi tham gia doanh nghiệp mới, người dùng có được sử dụng lại thông tin hồ sơ đã có không?

**C.** Cho phép lựa chọn từng trường thông tin được phép chia sẻ, xem trước và xác nhận trước khi tạo bản sao tại doanh nghiệp.

> **Enhance**

### A2-Q02.20 — Khi người dùng cập nhật Personal Profile, các doanh nghiệp có được tự động cập nhật theo không?

**C.** Cho phép đề nghị cập nhật đến các doanh nghiệp được lựa chọn, theo từng trường và chính sách phê duyệt.

> **Enhance**

### A2-Q02.21 — Khi nhân viên đề nghị thay đổi hồ sơ nhân sự, quy trình phê duyệt thế nào?

**C.** Cấu hình theo trường dữ liệu, mức độ nhạy cảm, vai trò người sửa và chính sách doanh nghiệp.

> **Enhance**

### A2-Q02.22 — Khi có nhiều yêu cầu chỉnh sửa cùng một trường thì xử lý thế nào?

**C.** Phát hiện xung đột phiên bản, hiển thị thay đổi và yêu cầu xác nhận lại khi cần.

> **V1**

### A2-Q02.23 — Có hỗ trợ lên lịch thay đổi thông tin hồ sơ không?

**B.** Có, áp dụng cho những trường nghiệp vụ phù hợp, hỗ trợ ngày hiệu lực và lịch sử thay đổi.

> **Enhance**

### A2-Q02.24 — Phạm vi hiển thị thông tin người dùng được quản lý thế nào?

**C.** Cấu hình theo từng trường dữ liệu, đối tượng xem, mục đích và phạm vi được phân quyền.

> **V1** · Giới hạn trường theo quyền · **Enhance** · tùy chỉnh đối tượng xem

### A2-Q02.25 — Có hỗ trợ tính năng danh bạ nhân viên nội bộ không?

**C.** Danh bạ nội bộ có phạm vi theo doanh nghiệp, thương hiệu, chi nhánh, phòng ban và quyền được phép.

> **Enhance**

### A2-Q02.26 — Khách hàng được nhìn thấy thông tin nào của nhân viên?

**C.** Cấu hình theo từng thương hiệu, chi nhánh, kênh bán và giao diện sử dụng.

> **Enhance**

### A2-Q02.27 — Khi thiếu tên hoặc ảnh được phép công khai, hệ thống xử lý thế nào?

**C.** Sử dụng giá trị thay thế đã cấu hình an toàn hoặc ẩn trường thông tin đó.

> **Enhance**

### A2-Q02.28 — Có quản lý tùy chọn cá nhân theo từng tài khoản không?

**C.** Hỗ trợ tùy chọn cá nhân toàn nền tảng và tùy chọn riêng theo doanh nghiệp, ứng dụng hoặc thiết bị khi phù hợp.

> **Enhance**

### A2-Q02.29 — Khi cấu hình cá nhân khác cấu hình doanh nghiệp, ưu tiên thế nào?

**C.** Phân biệt cấu hình bắt buộc của doanh nghiệp, tùy chọn được phép cá nhân hóa và giá trị mặc định.

> **Enhance**

### A2-Q02.30 — Tùy chọn cá nhân có đồng bộ giữa các thiết bị không?

**C.** Đồng bộ theo từng loại tùy chọn, phân biệt cấu hình theo tài khoản, ứng dụng và thiết bị.

> **Enhance**

### A2-Q02.31 — Có lưu lịch sử thay đổi thông tin hồ sơ không?

**C.** Lưu lịch sử theo trường dữ liệu và mức độ nhạy cảm, gồm người thực hiện, thời gian, nguồn thay đổi, phê duyệt và thông tin trước sau phù hợp.

> **V1**

### A2-Q02.32 — Khi người dùng thay đổi tên, dữ liệu giao dịch cũ được hiển thị thế nào?

**C.** Bảo toàn thông tin tại thời điểm phát sinh đối với chứng từ và dữ liệu cần truy vết, cho phép hiển thị tên hiện tại trên các giao diện phù hợp.

> **V1**

### A2-Q02.33 — Khi người dùng rời khỏi doanh nghiệp, hồ sơ được xử lý thế nào?

**C.** Ngừng chia sẻ và cập nhật thông tin cá nhân theo quan hệ đã kết thúc, giữ hồ sơ nghiệp vụ cần thiết theo chính sách lưu trữ và quyền truy cập còn hiệu lực.

> **V1**

### A2-Q02.34 — Có hỗ trợ yêu cầu chỉnh sửa, tải xuống hoặc xóa dữ liệu cá nhân không?

**C.** Xác minh yêu cầu chỉnh sửa, tải xuống hoặc xóa, phân loại dữ liệu, xử lý theo phạm vi trách nhiệm và chính sách lưu trữ áp dụng, thông báo kết quả.

> **V1**

### A2-Q02.35 — Thông tin người dùng phải được lưu trong cơ sở dữ liệu như thế nào?

**Đã chốt.** Mã hóa toàn bộ thông tin người dùng khi lưu trong cơ sở dữ liệu của mọi ứng dụng, bao gồm quản trị viên, nhân viên và khách hàng. Đặc biệt bảo vệ số điện thoại, email, số căn cước công dân (CCCD) và bản chụp giấy tờ nếu có lưu. Áp dụng cùng yêu cầu với dữ liệu lịch sử và bản sao.

> **V1**

Đề xuất triển khai — Mã hóa từng trường có xác thực tính toàn vẹn trước khi lưu. Quản lý khóa riêng. Bảo vệ bản sao lưu và tránh bản rõ trong chỉ mục tìm kiếm và nhật ký. Dùng hàm băm mật khẩu một chiều có salt riêng để đối chiếu mật khẩu và PIN.

#### Ví dụ · Phạm vi hồ sơ

```text
U01 · Hồ sơ cá nhân · Hà
├── Mây Coffee · Membership Profile · Hà
│   └── Nhân viên MC-018 · Nguyễn Thu Hà
└── Lá Tea · Membership Profile · Hà Nguyễn
    └── Nhân viên LT-042 · Tên công khai “Quản lý ca”

Hồ sơ khách hàng · Thu
```

Đổi tên thường dùng tại U01 không tự ghi đè hồ sơ của doanh nghiệp, hồ sơ khách hàng hoặc chứng từ cũ.

## A2-Q03 — Khởi tạo và kích hoạt tài khoản · **V1 + Enhance**

### A2-Q03.1 — Platform Admin có thể tạo bao nhiêu tài khoản Organization Admin khi khởi tạo doanh nghiệp?

**C.** Platform Admin cấp tài khoản Organization Admin đầu tiên. Doanh nghiệp tự quản lý việc bổ sung quản trị viên.

> **V1**

### A2-Q03.2 — Ai có quyền tạo tài khoản nhân viên trong doanh nghiệp?

**C.** Organization Admin và người được ủy quyền cụ thể được tạo tài khoản nhân viên trong phạm vi được giao.

> **V1**

### A2-Q03.3 — Có cho phép người được ủy quyền tạo tài khoản có quyền cao hơn chính họ không?

**C.** Có thể tạo đề nghị nhưng phải được người có thẩm quyền phê duyệt trước khi cấp quyền.

> **V1**

### A2-Q03.4 — Có bắt buộc tạo Employee Profile trước khi cấp tài khoản không?

**C.** Bắt buộc với nhân viên, các đối tượng khác như Owner, Investor hoặc người được ủy quyền có thể sử dụng hồ sơ quan hệ tương ứng.

> **V1** · Nhân viên cần hồ sơ · **Enhance** · loại tham gia mở rộng

### A2-Q03.5 — Có cho phép tạo tài khoản trước ngày nhân viên bắt đầu làm việc không?

**C.** Có thể chuẩn bị tài khoản trước, hoàn thành xác minh và lên lịch hiệu lực quyền truy cập.

> **Enhance**

### A2-Q03.6 — Hệ thống hỗ trợ những phương thức khởi tạo tài khoản nào?

**C.** Hỗ trợ thủ công, hàng loạt, nhập Excel/CSV, cấp từ hồ sơ nhân viên, tích hợp HR và API được phép. Mọi cách đều tuân thủ thẩm quyền và xác minh.

> **V1** · Tạo thủ công và dùng hồ sơ có sẵn · **Enhance** · nhập hàng loạt, HR và API

### A2-Q03.7 — Khi tạo tài khoản nhân viên, quản trị viên cần nhập những thông tin gì?

**C.** Chỉ yêu cầu thông tin tối thiểu theo mục đích gồm tên, doanh nghiệp, hồ sơ quan hệ phù hợp và số điện thoại hoặc email khi gửi lời mời từ xa. BR-815 yêu cầu có email trong V1.

> **V1**

### A2-Q03.8 — Số điện thoại cá nhân bắt buộc tại thời điểm nào?

**C.** Phải có số điện thoại cá nhân trước khi hoàn tất kích hoạt tài khoản nghiệp vụ.

> **V1**

### A2-Q03.9 — Username được tạo như thế nào?

**C.** Hỗ trợ hệ thống gợi ý, quản trị viên đặt hoặc người dùng lựa chọn trong quá trình kích hoạt. Username phải duy nhất toàn nền tảng.

> **V1** · Cấp username duy nhất · **Enhance** · gợi ý và tự chọn

### A2-Q03.10 — Khi tạo hàng loạt tài khoản, nếu có dữ liệu lỗi thì xử lý thế nào?

**C.** Kiểm tra trước, hiển thị kết quả từng dòng, cho phép sửa lỗi và lựa chọn xử lý toàn bộ hoặc các dòng hợp lệ. Không tiết lộ doanh nghiệp khác.

> **Enhance**

### A2-Q03.11 — Hỗ trợ gửi lời mời qua những kênh nào?

**C.** Cấu hình SMS, email, Zalo khi có tích hợp, thông báo trong ứng dụng cho người đã có tài khoản, QR cá nhân và liên kết dùng một lần.

> **V1** · Liên kết mời riêng dùng một lần · **Enhance** · thêm kênh gửi

### A2-Q03.12 — Có hỗ trợ kích hoạt tài khoản trực tiếp tại cửa hàng không?

**B.** Có, hỗ trợ quy trình kích hoạt tại cửa hàng với xác minh người nhận.

> **Enhance**

### A2-Q03.13 — Lời mời kích hoạt có thời hạn bao lâu?

**C.** Cấu hình theo loại lời mời, mức độ đặc quyền và chính sách nền tảng. BR-634 quy định giá trị mặc định.

> **V1** · Bắt buộc hạn lời mời · **Enhance** · tùy chỉnh thời hạn

### A2-Q03.14 — Có cho phép gửi lại lời mời không?

**C.** Có, áp dụng giới hạn gửi lại, vô hiệu hóa thông tin kích hoạt cũ và lưu lịch sử.

> **V1**

### A2-Q03.15 — Có cho phép hủy hoặc thu hồi lời mời chưa được sử dụng không?

**B.** Có, người có thẩm quyền được phép thu hồi và lời mời mất hiệu lực ngay.

> **V1**

### A2-Q03.16 — Khi quản trị viên sửa số điện thoại hoặc email nhận lời mời thì sao?

**B.** Vô hiệu hóa lời mời cũ, kiểm tra lại thông tin và phát hành lời mời mới. Nếu đã chấp nhận, xử lý theo quy trình liên kết sai người. BR-812 quy định lời mời có kèm vai trò.

> **V1**

### A2-Q03.17 — Có cho phép sử dụng một lời mời chung cho nhiều nhân viên không?

**B.** Không, mỗi lời mời cấp tài khoản phải gắn với một người nhận hoặc hồ sơ cụ thể.

> **V1**

### A2-Q03.18 — Ai là người thiết lập mật khẩu ban đầu?

**C.** Người dùng tự thiết lập phương thức xác thực trong quá trình kích hoạt sau khi xác minh.

> **V1**

### A2-Q03.19 — Có bắt buộc xác minh số điện thoại trước khi kích hoạt không?

**B.** Bắt buộc xác minh số điện thoại cá nhân trước khi hoàn tất kích hoạt. BR-815 thay quy tắc này trong V1.

> **V1**

### A2-Q03.20 — Có bắt buộc xác minh email không?

**C.** Bắt buộc xác minh khi email được sử dụng cho đăng nhập, khôi phục hoặc nghiệp vụ yêu cầu email đã xác minh. BR-815 thay quy tắc này trong V1.

> **V1**

### A2-Q03.21 — Quy trình kích hoạt tài khoản mới bao gồm những bước nào?

**C.** Thực hiện các bước phù hợp với loại tài khoản gồm kiểm tra lời mời, xem phạm vi, xác minh, xác nhận tham gia, hoàn thành hồ sơ tối thiểu, thiết lập xác thực, xác nhận điều khoản áp dụng, kích hoạt và kiểm tra quyền.

> **V1**

### A2-Q03.22 — Người đã có tài khoản khi nhận lời mời mới có phải kích hoạt lại tài khoản không?

**B.** Không, đăng nhập tài khoản hiện hữu, xác nhận liên kết và hoàn thành các điều kiện bổ sung của doanh nghiệp nếu có.

> **V1**

### A2-Q03.23 — Có cho phép người dùng tạm dừng và tiếp tục kích hoạt sau không?

**B.** Có, lưu tiến độ các bước phù hợp và yêu cầu xác minh lại những bước đã hết hiệu lực.

> **Enhance**

### A2-Q03.24 — Sau khi kích hoạt tài khoản thành công, người dùng có được truy cập ngay tất cả ứng dụng không?

**B.** Chỉ được truy cập khi Membership, vai trò, phạm vi và điều kiện hiệu lực cho phép.

> **V1**

### A2-Q03.25 — Có cần phê duyệt trước khi cấp tài khoản nhân viên không?

**C.** Cấu hình theo người khởi tạo, loại tài khoản, vai trò dự kiến, phạm vi và mức độ đặc quyền.

> **V1** · Duyệt bắt buộc khi cần · **Enhance** · tùy chỉnh luồng duyệt

### A2-Q03.26 — Có cần quản lý trạng thái lời mời độc lập với trạng thái tài khoản không?

**B.** Quản lý trạng thái lời mời độc lập với trạng thái tài khoản.

> **V1**

### A2-Q03.27 — Lời mời có những trạng thái nào?

**C.** Hỗ trợ nháp, chờ duyệt, sẵn sàng gửi, đã gửi, chờ xác minh, đã chấp nhận, từ chối, hết hạn, thu hồi, gửi thất bại và cần xác minh bổ sung.

> **V1** · Theo dõi gửi, chấp nhận, từ chối, hết hạn và thu hồi · **Enhance** · trạng thái quy trình nâng cao

### A2-Q03.28 — Khi lời mời hết hạn, tài khoản chưa kích hoạt được xử lý thế nào?

**C.** Giữ hồ sơ nghiệp vụ và lịch sử cần thiết, vô hiệu hóa lời mời, cho phép phát hành lại và xử lý hồ sơ chưa kích hoạt theo chính sách lưu trữ.

> **V1**

### A2-Q03.29 — Khi phát hiện lời mời đã được liên kết sai người, hệ thống xử lý thế nào?

**C.** Đình chỉ ngay quyền truy cập liên quan, xác minh sự cố, thu hồi liên kết sai, rà soát hoạt động đã phát sinh và thực hiện liên kết lại có kiểm soát. Giữ các quan hệ hợp lệ không liên quan.

> **V1**

### A2-Q03.30 — Khi nhân viên được tạo tài khoản nhưng không đến nhận việc thì sao?

**C.** Hủy lời mời hoặc thu hồi quyền tại doanh nghiệp, cập nhật trạng thái tuyển dụng và bảo toàn lịch sử cần thiết.

> **V1**

### A2-Q03.31 — Khi người tạo lời mời nghỉ việc trước khi người nhận kích hoạt thì sao?

**C.** Kiểm tra lại căn cứ cấp quyền, thẩm quyền phê duyệt và cho phép chuyển trách nhiệm quản lý lời mời cho người phù hợp.

> **V1**

### A2-Q03.32 — Có quản lý lịch sử toàn bộ quá trình cấp và kích hoạt tài khoản không?

**C.** Lưu lịch sử khởi tạo, phê duyệt, gửi lời mời, gửi lại, xác minh, từ chối, thu hồi, kích hoạt và xử lý ngoại lệ. Không lưu mật khẩu, OTP và bí mật kích hoạt trong nhật ký nghiệp vụ.

> **V1**

```text
Hồ sơ nhân viên
├── Chưa cần truy cập · Chỉ giữ hồ sơ nội bộ
└── Lời mời cá nhân
    ├── Người mới · Xác minh số điện thoại cá nhân và kích hoạt
    ├── Đã có tài khoản · Đăng nhập và xác nhận liên kết
    └── Xung đột định danh · Chờ xác minh
```

HR và quản lý chi nhánh phải được ủy quyền cụ thể. Chức danh không tự cấp quyền tạo tài khoản.

## A2-Q04 — Liên kết và tham gia doanh nghiệp · **V1 + Enhance**

### A2-Q04.1 — Một Membership có thể chứa nhiều loại quan hệ với doanh nghiệp không?

**B.** Cho phép nhiều loại quan hệ cùng tồn tại trong một Membership, quản lý độc lập từng quan hệ.

> **V1**

### A2-Q04.2 — Hệ thống hỗ trợ những loại quan hệ thành viên nào?

**C.** Phân biệt sở hữu, đầu tư, lao động, quản trị, đại diện, hợp tác độc lập, cố vấn và quan hệ khác được cấu hình với vai trò phân quyền.

> **V1** · Nhân viên và quản trị viên · **Enhance** · đối tác và cố vấn

### A2-Q04.3 — Membership có mã định danh riêng không?

**C.** Có mã định danh độc lập, duy nhất và ổn định trong suốt vòng đời liên kết.

> **V1**

### A2-Q04.4 — Hệ thống có hỗ trợ Membership không có quyền truy cập nghiệp vụ không?

**B.** Có, cho phép tồn tại Membership đang chờ phân công hoặc chỉ được sử dụng các chức năng cá nhân được phép.

> **V1**

### A2-Q04.5 — Có giới hạn số lượng doanh nghiệp mà một tài khoản được tham gia không?

**C.** Không đặt giới hạn nghiệp vụ cố định, hỗ trợ kiểm soát nếu phát sinh dấu hiệu bất thường.

> **V1**

### A2-Q04.6 — Membership được tạo tại thời điểm nào?

**C.** Khi tài khoản đã được xác định và người nhận xác nhận tham gia hoặc hoàn tất quy trình xác lập quan hệ hợp lệ.

> **V1**

### A2-Q04.7 — Khi người dùng đã có Membership tại doanh nghiệp và nhận lời mời mới thì sao?

**C.** Sử dụng lại Membership hiện tại, đối chiếu nội dung lời mời và xử lý riêng các quan hệ, phân công hoặc quyền bổ sung.

> **V1**

### A2-Q04.8 — Khi hai người quản lý cùng gửi lời mời trùng nhau thì xử lý thế nào?

**C.** Phát hiện nội dung trùng lặp, sử dụng lại yêu cầu đang tồn tại hoặc cho phép cập nhật có kiểm soát.

> **V1**

### A2-Q04.9 — Người dùng có thể chủ động yêu cầu tham gia doanh nghiệp không?

**C.** Khi doanh nghiệp bật tính năng, người đã có tài khoản nghiệp vụ được gửi yêu cầu qua mã hoặc liên kết do doanh nghiệp cấp. Phải phê duyệt và xác nhận cá nhân. QR không tự cấp quyền.

> **Enhance**

### A2-Q04.10 — Có hỗ trợ liên kết tài khoản với hồ sơ nhân viên đã tồn tại từ trước không?

**B.** Có, xác minh và liên kết với hồ sơ hiện có, giữ lịch sử nhân sự trước khi cấp tài khoản.

> **V1**

### A2-Q04.11 — Khi phát hiện một người có nhiều hồ sơ Employee trong cùng doanh nghiệp, hệ thống xử lý thế nào?

**C.** Cảnh báo trùng lặp, cho người có thẩm quyền xác minh, lựa chọn hồ sơ chính hoặc thực hiện hợp nhất có kiểm soát.

> **V1** · Phát hiện và rà soát trùng · **Enhance** · gộp hồ sơ

### A2-Q04.12 — Một Membership có thể được phân công tại nhiều đơn vị vận hành không?

**C.** Nhiều đơn vị thuộc doanh nghiệp, theo từng phân công và phạm vi được phép.

> **V1**

### A2-Q04.13 — Có cần xác định đơn vị làm việc chính không?

**C.** Cho phép xác định đơn vị làm việc chính theo nhu cầu nghiệp vụ, không bắt buộc cho mọi người và không tự động cấp thêm quyền.

> **Enhance**

### A2-Q04.14 — Có hỗ trợ thời gian hiệu lực riêng cho từng phân công không?

**C.** Có ngày giờ bắt đầu, kết thúc, lịch hiệu lực và hỗ trợ phân công không xác định thời hạn.

> **V1** · Ngày hiệu lực · **Enhance** · lịch tùy chỉnh

### A2-Q04.15 — Có hỗ trợ điều động nhân viên tạm thời sang chi nhánh khác không?

**C.** Hỗ trợ yêu cầu điều động, thời gian, phạm vi công việc, phê duyệt và tự động kết thúc phân công khi hết hạn.

> **Enhance**

### A2-Q04.16 — Khi nhân viên chuyển hẳn sang chi nhánh khác thì sao?

**C.** Kết thúc phân công cũ theo ngày hiệu lực, tạo phân công mới, xử lý quyền liên quan và bảo toàn lịch sử.

> **V1**

### A2-Q04.17 — Có cho phép một người giữ nhiều chức vụ đồng thời không?

**C.** Nhiều chức vụ theo phạm vi và thời gian, hỗ trợ kiểm tra xung đột trách nhiệm.

> **V1**

### A2-Q04.18 — Quyền của một Membership được hình thành từ đâu?

**C.** Hỗ trợ nhiều nguồn cấp quyền, mỗi nguồn có căn cứ, phạm vi và thời gian hiệu lực riêng.

> **V1**

### A2-Q04.19 — Khi một quan hệ tham gia kết thúc, quyền được xử lý thế nào?

**C.** Thu hồi quyền phát sinh từ quan hệ đã kết thúc, đánh giá lại những nguồn quyền còn hiệu lực.

> **V1**

### A2-Q04.20 — Quyền sở hữu hoặc góp vốn có tự động tạo Membership được phép đăng nhập doanh nghiệp không?

**C.** Chỉ tạo hoặc kích hoạt liên kết truy cập khi có nhu cầu, được cấp quyền và hoàn thành xác nhận phù hợp.

> **V1**

### A2-Q04.21 — Người dùng của Organization đối tác có bắt buộc tạo Membership trực tiếp tại doanh nghiệp được phục vụ không?

**C.** Phân biệt quyền truy cập qua quan hệ hợp tác A1-Q12 và Membership trực tiếp. Chỉ tạo Membership trực tiếp khi có căn cứ độc lập hoặc nhu cầu phù hợp được phê duyệt.

> **Enhance**

### A2-Q04.22 — Membership có những trạng thái nào?

**C.** Quản lý chờ duyệt, chờ hiệu lực, đang hoạt động, tạm đình chỉ có thể kích hoạt lại, hết hạn, đã kết thúc, từ chối và hủy trước hiệu lực. Tách trạng thái liên kết khỏi tài khoản, lời mời, quan hệ lao động và phân công.

> **V1** · Chờ, hoạt động, đình chỉ và kết thúc kể cả hết hạn · **Enhance** · chuyển trạng thái theo lịch

### A2-Q04.23 — Có hỗ trợ Membership có thời hạn không?

**C.** Hỗ trợ có thời hạn, không xác định thời hạn và phụ thuộc vào hiệu lực của quan hệ làm căn cứ.

> **V1**

### A2-Q04.24 — Khi Membership hết hạn nhưng còn quan hệ tham gia độc lập có hiệu lực thì sao?

**C.** Phát hiện xung đột trước khi hết hạn, yêu cầu xử lý phạm vi và thời hạn còn hợp lệ, không tự mở rộng quyền vượt quá căn cứ hiện có.

> **V1**

### A2-Q04.25 — Có hỗ trợ tạm đình chỉ một phần quyền của Membership không?

**B.** Có, đình chỉ theo quan hệ, phân công, vai trò, đơn vị hoặc phạm vi nghiệp vụ được phép.

> **V1**

### A2-Q04.26 — Khi Membership bị đình chỉ toàn bộ, người dùng có truy cập được doanh nghiệp khác không?

**B.** Chỉ đình chỉ trong Organization liên quan, giữ các quan hệ hợp lệ tại doanh nghiệp khác.

> **V1**

### A2-Q04.27 — Có hỗ trợ tự động kích hoạt lại Membership sau khi hết thời gian đình chỉ không?

**C.** Cấu hình theo lý do đình chỉ và điều kiện khôi phục, kiểm tra lại các nguồn quyền trước khi kích hoạt. Không khôi phục quyền đã hết hạn.

> **V1** · Kiểm tra quyền trước khi mở lại · **Enhance** · tự động khôi phục

### A2-Q04.28 — Người dùng có được chủ động yêu cầu rời khỏi doanh nghiệp không?

**C.** Được gửi yêu cầu rời khỏi doanh nghiệp, hỗ trợ quy trình xác nhận, xử lý trách nhiệm và bàn giao theo loại quan hệ.

> **Enhance**

### A2-Q04.29 — Khi người dùng rời doanh nghiệp, có cần kiểm tra các nghiệp vụ đang phụ trách không?

**C.** Kiểm tra toàn bộ các phụ thuộc có liên quan theo loại vai trò và phạm vi trách nhiệm. Chuyển công việc tồn đọng mà không buộc giữ quyền của người đã nghỉ.

> **V1**

### A2-Q04.30 — Khi kết thúc Membership, điều gì xảy ra với phiên đăng nhập?

**C.** Thu hồi quyền và vô hiệu hóa các phiên hoặc ngữ cảnh truy cập liên quan đến doanh nghiệp đó, giữ những phiên độc lập còn hợp lệ.

> **V1**

### A2-Q04.31 — Có được phép xóa Membership không?

**C.** Chỉ cho phép xóa bản ghi tạo nhầm chưa phát sinh hiệu lực, quyền truy cập hoặc dữ liệu nghiệp vụ, các trường hợp khác kết thúc và lưu lịch sử theo chính sách.

> **V1**

### A2-Q04.32 — Khi người dùng quay lại doanh nghiệp sau khi Membership đã kết thúc, xử lý thế nào?

**C.** Sử dụng lại định danh Membership phù hợp, ghi nhận đợt tham gia mới, thực hiện xác nhận và cấp lại quyền theo điều kiện hiện tại.

> **V1**

### A2-Q04.33 — Khi một người quay lại làm việc nhưng Membership vẫn còn hiệu lực do là nhà đầu tư thì sao?

**B.** Sử dụng Membership đang tồn tại, bổ sung quan hệ lao động và phân công mới sau khi được xác nhận.

> **Enhance**

### A2-Q04.34 — Ai được xem danh sách doanh nghiệp mà người dùng đang tham gia?

**C.** Người dùng được xem danh sách của mình. Doanh nghiệp chỉ được xem quan hệ thuộc phạm vi của mình. Trường hợp hỗ trợ hoặc kiểm tra đặc biệt cần quyền hợp lệ và lưu lịch sử.

> **V1**

### A2-Q04.35 — Có cần hiển thị danh sách tất cả quan hệ và quyền mà một người đang có trong doanh nghiệp không?

**C.** Hỗ trợ xem tổng hợp quan hệ tham gia, phân công, quyền hiệu lực, nguồn cấp quyền, thời hạn và lý do có quyền theo phạm vi người xem được phép.

> **Enhance**

### A2-Q04.36 — Có lưu lịch sử toàn bộ vòng đời Membership không?

**C.** Lưu lịch sử thiết lập, xác nhận, phân công, thay đổi phạm vi, cấp quyền, đình chỉ, khôi phục, bàn giao, kết thúc và tái tham gia.

> **V1**

#### Ví dụ · Kết thúc một quan hệ

```text
U01 · Hà
├── M01 · Lá Tea
│   ├── LT-042 · Quản lý CN03 đến hết 30/06
│   └── G01 · Báo cáo đầu tư CN03 đã duyệt
└── M02 · Mây Coffee · Thu ngân CN01
```

Từ 01/07, Hà mất quyền duyệt ca CN03. Quyền đầu tư và công việc tại CN01 tiếp tục theo các căn cứ độc lập còn hiệu lực.

## A2-Q05 — Đăng nhập và xác thực · **V1 + Enhance + Đã loại**

### A2-Q05.1 — Hệ thống sử dụng mô hình đăng nhập nào?

**C.** Xác thực tập trung tại Platform, hỗ trợ Single Sign-On (SSO) giữa các ứng dụng được phép. Kiểm tra riêng quyền từng ứng dụng.

> **V1** · Đăng nhập tập trung và kiểm tra quyền ứng dụng · **Enhance** · SSO xuyên ứng dụng

### A2-Q05.2 — Người dùng đăng nhập tại đâu?

**C.** Hỗ trợ cổng đăng nhập chung, trang đăng nhập riêng từng App và trang đăng nhập White-label.

> **V1** · Cổng chung · **Enhance** · trang đăng nhập riêng theo thương hiệu

### A2-Q05.3 — Có bắt buộc chọn Organization trước khi đăng nhập không?

**C.** Tùy điểm truy cập và phương thức đăng nhập. Có thể xác định Organization trước hoặc sau xác thực.

> **V1**

### A2-Q05.4 — Có đăng nhập xuyên ứng dụng White-label không?

**C.** Sử dụng định danh nghiệp vụ tập trung, hỗ trợ SSO có kiểm soát và xác thực lại khi chính sách yêu cầu. Tách định danh khách hàng.

> **Enhance**

### A2-Q05.5 — Tài khoản Platform Admin đăng nhập thế nào?

**B.** Có cổng quản trị riêng, tài khoản đặc quyền riêng, chính sách xác thực và phiên độc lập.

> **V1**

### A2-Q05.6 — Hệ thống hỗ trợ các phương thức đăng nhập nào?

**C.** Hỗ trợ nhiều phương thức xác thực tùy loại tài khoản, ứng dụng và chính sách được phép. Hỗ trợ mật khẩu, OTP, liên kết email, mã nhân viên kèm PIN cá nhân, passkey, xác nhận QR, nhà cung cấp đã liên kết và SSO doanh nghiệp.

> **V1** · Mật khẩu và MFA bắt buộc theo chính sách · **Enhance** · phương thức đăng nhập khác

### A2-Q05.7 — Người dùng có được đăng nhập bằng nhiều số điện thoại hoặc email đã liên kết không?

**C.** Chỉ những định danh đã xác minh và được bật mục đích Login mới được sử dụng.

> **V1**

### A2-Q05.8 — Có hỗ trợ một ô nhập duy nhất cho username, email và số điện thoại không?

**B.** Dùng một ô chung cho username, email hoặc số điện thoại, xử lý định dạng theo quy tắc rõ ràng.

> **V1**

### A2-Q05.9 — Username có được phép trùng định dạng số điện thoại hoặc email không?

**B.** Không cho phép username có định dạng dễ nhầm với email hoặc số điện thoại đăng nhập.

> **V1**

### A2-Q05.10 — Có hỗ trợ đăng nhập không cần mật khẩu (Passwordless) không?

**C.** Hỗ trợ OTP, Passkey, Magic Link hoặc phương thức không mật khẩu khác theo chính sách cho phép.

> **Enhance**

### A2-Q05.11 — Có bắt buộc người dùng phải có mật khẩu truyền thống không?

**B.** Không bắt buộc nếu tài khoản có phương thức xác thực thay thế và khôi phục phù hợp với chính sách. Vẫn bắt buộc số điện thoại cá nhân.

> **Enhance**

### A2-Q05.12 — Có hỗ trợ đăng nhập bằng sinh trắc học không?

**B.** Hỗ trợ thông qua cơ chế xác thực của thiết bị và hệ điều hành, kết hợp phương thức xác thực phù hợp.

> **Enhance**

### A2-Q05.13 — Có cho phép đăng nhập bằng Google, Apple hoặc nhà cung cấp định danh khác không?

**B.** Hỗ trợ các nhà cung cấp được nền tảng cho phép và đã liên kết hợp lệ với tài khoản.

> **Enhance**

### A2-Q05.14 — Nếu người dùng đăng nhập Google lần đầu nhưng chưa có tài khoản nghiệp vụ thì sao?

**C.** Cho phép tiếp tục quy trình kích hoạt nếu có lời mời hợp lệ. Nếu không có lời mời thì không tạo tài khoản.

> **Enhance**

### A2-Q05.15 — Nếu email Google trùng với email tài khoản hiện hữu, hệ thống xử lý thế nào?

**B.** Yêu cầu đăng nhập hoặc xác minh quyền sở hữu tài khoản hiện tại trước khi liên kết.

> **Enhance**

### A2-Q05.16 — Có hỗ trợ doanh nghiệp đăng nhập bằng hệ thống định danh riêng không?

**B.** Hỗ trợ Enterprise SSO cho doanh nghiệp, cấu hình nhà cung cấp định danh, phạm vi và chính sách truy cập.

> **Enhance**

### A2-Q05.17 — Khi doanh nghiệp ngừng cung cấp tài khoản SSO cho nhân viên, tài khoản Platform được xử lý thế nào?

**C.** Ngừng phương thức xác thực và quyền phụ thuộc vào doanh nghiệp đó, giữ những quan hệ và phương thức độc lập còn hợp lệ.

> **Enhance**

### A2-Q05.18 — Khi người dùng chỉ có một Organization hợp lệ, hệ thống xử lý thế nào?

**B.** Tự động vào Organization đó nếu đủ điều kiện, kiểm tra quyền trước khi mở ứng dụng.

> **V1**

### A2-Q05.19 — Khi người dùng có nhiều Organization hợp lệ, hệ thống xử lý thế nào?

**C.** Hỗ trợ lựa chọn Organization, ghi nhớ lựa chọn gần nhất hoặc mặc định theo cấu hình và ngữ cảnh đăng nhập.

> **V1**

### A2-Q05.20 — Người dùng đăng nhập thành công nhưng không có Membership hợp lệ thì sao?

**C.** Cho phép truy cập khu vực cá nhân giới hạn, quản lý hồ sơ, bảo mật và các yêu cầu tham gia được phép.

> **V1**

### A2-Q05.21 — Khi người dùng đăng nhập từ đường dẫn trực tiếp đến một nghiệp vụ thì sao?

**C.** Ghi nhớ đích truy cập hợp lệ, xác thực người dùng và kiểm tra Organization, quyền, trạng thái tài nguyên trước khi mở.

> **V1**

### A2-Q05.22 — Khi người dùng không có quyền truy cập ứng dụng đang đăng nhập thì sao?

**C.** Từ chối truy cập, thông báo phù hợp và cho phép chọn ứng dụng hoặc doanh nghiệp khác mà người dùng có quyền.

> **V1**

### A2-Q05.23 — Có bắt buộc chọn chi nhánh sau khi đăng nhập không?

**C.** Tùy ứng dụng, nhiệm vụ, thiết bị, phạm vi quyền và số lượng chi nhánh hợp lệ.

> **V1**

### A2-Q05.24 — Nhân viên có thể đăng nhập POS bằng phương thức nào?

Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### A2-Q05.25 — Có cho phép đăng nhập bằng mã nhân viên trên cổng Platform chung không?

**C.** Cho phép khi đã xác định Organization và hoàn thành phương thức xác thực phù hợp.

> **Enhance**

### A2-Q05.26 — Có hỗ trợ chuyển đổi nhanh nhân viên trên cùng POS không?

Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### A2-Q05.27 — Khi đổi nhân viên trên POS, các đơn hàng đang mở được xử lý thế nào?

**C.** Cấu hình theo loại đơn, quyền tiếp quản, ca làm việc và quy trình bàn giao, giữ lịch sử người tạo và người tiếp tục xử lý.

> **Enhance**

### A2-Q05.28 — Đăng nhập POS có đồng nghĩa với mở ca thu ngân không?

**C.** Hai nghiệp vụ độc lập nhưng có thể cấu hình hướng dẫn hoặc đề nghị mở ca sau khi đăng nhập.

> **Enhance**

### A2-Q05.29 — Có hỗ trợ khóa nhanh màn hình POS không?

Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### A2-Q05.30 — Khi một nhân viên cần quản lý phê duyệt thao tác trên POS thì xử lý thế nào?

Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### A2-Q05.31 — Khi nội dung giao dịch thay đổi sau khi được duyệt thì sao?

**B.** Hủy hiệu lực phê duyệt nếu nội dung quan trọng đã thay đổi, yêu cầu xác nhận lại.

> **Enhance**

### A2-Q05.32 — Kiosk tự đặt món được kích hoạt sử dụng như thế nào?

**B.** Nhân viên có quyền đăng nhập, chọn chế độ Kiosk. Hệ thống chuyển sang môi trường phục vụ khách có phạm vi giới hạn. Nhân viên xác thực lại khi trở về quản trị.

> **Enhance**

### A2-Q05.33 — Khách đặt món tại Kiosk có bị ghi nhận là nhân viên đã mở Kiosk không?

**B.** Không, phân biệt người mở chế độ Kiosk, thiết bị tiếp nhận, khách đặt hàng và người xử lý đơn nếu có.

> **Enhance**

### A2-Q05.34 — Kitchen Display System đăng nhập như thế nào?

**C.** Nhân viên có quyền mở chế độ màn hình bếp giới hạn, yêu cầu nhận diện cá nhân đối với các hành động cần truy vết.

> **Enhance**

### A2-Q05.35 — Queue Display và Customer Display được sử dụng thế nào?

**B.** Được mở hoặc liên kết từ phiên nhân viên đã xác thực, chỉ hiển thị dữ liệu được phép và không cung cấp quyền quản trị.

> **Enhance**

### A2-Q05.36 — Máy in và thiết bị ngoại vi không có giao diện đăng nhập thì sao?

**B.** Thiết bị nhận lệnh từ ứng dụng hoặc thành phần kết nối được phép, hoạt động trong phạm vi nghiệp vụ đã xác thực và không có tài khoản người dùng riêng.

> **Enhance**

### A2-Q05.37 — Khi nhân viên mở chế độ Kiosk hoặc KDS kết thúc ca thì sao?

**C.** Hỗ trợ bàn giao cho nhân viên có quyền, giới hạn thời gian chuyển tiếp và dừng chế độ hoạt động khi không còn căn cứ hợp lệ.

> **Enhance**

### A2-Q05.38 — Có hỗ trợ hoạt động khi mất Internet không?

Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### A2-Q05.39 — Khi đang đăng nhập và đột ngột mất Internet thì sao?

Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### A2-Q05.40 — Có hỗ trợ đăng nhập Offline khi ứng dụng vừa khởi động lại không?

Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### A2-Q05.41 — Có cho phép đổi nhân viên trên POS khi Offline không?

Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### A2-Q05.42 — Những hành động nào được phép khi Offline?

Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### A2-Q05.43 — Nếu người dùng bị thu hồi quyền trong lúc thiết bị Offline thì sao?

Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### A2-Q05.44 — Khi đăng nhập sai thông tin, hệ thống thông báo thế nào?

**C.** Hiển thị thông báo chung phù hợp trước khi xác minh được danh tính, tránh tiết lộ sự tồn tại của tài khoản.

> **V1**

### A2-Q05.45 — Khi có nhiều lần đăng nhập thất bại thì sao?

**C.** Áp dụng giới hạn thử lại, thời gian chờ, xác minh bổ sung hoặc đình chỉ tạm thời theo mức độ rủi ro.

> **V1**

### A2-Q05.46 — Khi phát hiện đăng nhập bất thường thì sao?

**C.** Đánh giá tình huống và áp dụng biện pháp phù hợp như thông báo, xác thực bổ sung, hạn chế truy cập hoặc đình chỉ tạm thời.

> **V1** · Cảnh báo và xác minh truy cập đáng ngờ · **Enhance** · đánh giá rủi ro thích ứng

### A2-Q05.47 — Có yêu cầu xác thực lại khi thực hiện nghiệp vụ nhạy cảm không?

**C.** Cấu hình xác thực bổ sung theo nghiệp vụ, giá trị giao dịch, vai trò và mức độ rủi ro.

> **V1** · Xác minh thao tác nhạy cảm · **Enhance** · tùy chỉnh ngưỡng

### A2-Q05.48 — Có gửi thông báo khi đăng nhập trên thiết bị mới không?

**C.** Hỗ trợ thông báo theo chính sách bảo mật, loại tài khoản và mức độ rủi ro. Các trường hợp bắt buộc không được tự ý tắt.

> **V1** · Cảnh báo bảo mật bắt buộc · **Enhance** · tùy chỉnh thông báo

### A2-Q05.49 — Có lưu lịch sử đăng nhập và xác thực không?

**C.** Ghi kết quả xác thực để kiểm tra và xử lý sự cố. Loại mật khẩu, PIN, OTP và bí mật xác thực khỏi nhật ký.

> **V1**

## A2-Q06 — Mật khẩu, PIN và MFA · **V1 + Enhance + Đã loại**

### A2-Q06.1 — Ai quy định chính sách mật khẩu?

**C.** Platform quy định mức bảo mật tối thiểu, Organization được phép thiết lập điều kiện nghiêm ngặt hơn.

> **V1** · Áp dụng chính sách Platform · **Enhance** · tùy chỉnh theo doanh nghiệp

### A2-Q06.2 — Một người tham gia nhiều doanh nghiệp dùng bao nhiêu mật khẩu?

**A.** Một mật khẩu chung cho tài khoản Platform nếu có sử dụng mật khẩu. Tài khoản đặc quyền Platform Admin vẫn độc lập.

> **V1**

### A2-Q06.3 — Độ dài mật khẩu tối thiểu là bao nhiêu?

**C.** 15 ký tự khi mật khẩu là yếu tố xác thực duy nhất, cho phép tối thiểu 8 ký tự nếu luôn đi kèm MFA. Hỗ trợ độ dài ít nhất 64 ký tự, khoảng trắng và Unicode.

> **V1**

### A2-Q06.4 — Có bắt buộc phối hợp các loại ký tự không?

**C.** Không bắt buộc. Ưu tiên độ dài, kiểm tra mật khẩu yếu, phổ biến hoặc đã bị lộ.

> **V1**

### A2-Q06.5 — Khi nào bắt buộc đổi mật khẩu?

**C.** Khi có dấu hiệu lộ mật khẩu, sự cố bảo mật hoặc yêu cầu khắc phục hợp lệ. Không ép đổi định kỳ.

> **V1**

### A2-Q06.6 — Có cho phép dán và dùng trình quản lý mật khẩu không?

**C.** Cho phép, kết hợp chính sách bảo vệ thông tin trên thiết bị dùng chung.

> **V1**

### A2-Q06.7 — Admin doanh nghiệp có được xem hoặc đặt mật khẩu nhân viên không?

**C.** Chỉ được khởi tạo quy trình đặt lại mật khẩu trong phạm vi được phép. Người dùng tự thiết lập mật khẩu.

> **V1**

### A2-Q06.8 — Đổi mật khẩu ảnh hưởng đến phiên nào?

**C.** Khi chủ động đổi mật khẩu, cho phép thu hồi phiên khác. Khi đặt lại do quên, thu hồi phiên cũ. Khi nghi bị chiếm tài khoản, thu hồi mọi phiên và yêu cầu xác thực lại.

> **V1**

### A2-Q06.9 — Ứng dụng nào hỗ trợ PIN cá nhân?

**C.** Hỗ trợ PIN cá nhân trên ứng dụng trực tuyến đủ điều kiện cho kiểm kho, bếp và phục vụ tại bàn.

> **Enhance**

### A2-Q06.10 — PIN thuộc phạm vi nào?

**B.** Một PIN cá nhân cho từng Organization, dùng tại các chi nhánh được phân công hợp lệ.

> **Enhance**

### A2-Q06.11 — PIN dài bao nhiêu?

**C.** Tối thiểu 6 chữ số, cho phép cấu hình dài hơn và loại bỏ PIN quá dễ đoán.

> **Enhance**

### A2-Q06.12 — Hai nhân viên có thể trùng PIN không?

**C.** Cho phép trùng khi hệ thống đã xác định riêng danh tính nhân viên trước khi kiểm tra PIN.

> **Enhance**

### A2-Q06.13 — PIN được dùng khi nào?

**C.** Đăng nhập nghiệp vụ đủ điều kiện, mở khóa, chuyển nhân viên và xác nhận thao tác theo chính sách. Có thể yêu cầu xác thực mạnh hơn với thao tác nhạy cảm.

> **Enhance**

### A2-Q06.14 — Quản lý có được biết PIN nhân viên không?

**C.** Chỉ được yêu cầu đặt lại hoặc thu hồi PIN. Nhân viên tự thiết lập PIN mới.

> **Enhance**

### A2-Q06.15 — Nhập sai PIN nhiều lần thì sao?

**C.** Giới hạn số lần thử, tăng thời gian chờ, tạm khóa phương thức PIN và yêu cầu xác thực mạnh hơn khi cần. Đánh giá phạm vi trước khi ảnh hưởng doanh nghiệp khác.

> **Enhance**

### A2-Q06.16 — Có thể dùng PIN khi mất mạng không?

Đã loại khỏi phạm vi. Phương án cũ được giữ trong tài liệu lịch sử.

> **Đã loại**

### A2-Q06.17 — Ai phải dùng MFA?

**C.** Bắt buộc với Platform Admin, Organization Admin, người quản trị phân quyền và quyền tài chính nhạy cảm. Áp dụng theo quyền truy cập dữ liệu HR, nhiệm vụ quản lý, thiết bị và rủi ro thu ngân, chính sách phục vụ và pha chế. Khách hàng tùy chọn hoặc theo rủi ro. BR-508 định nghĩa quyền nhạy cảm (BR-520).

> **V1** · Bắt buộc MFA cho quyền đặc biệt và nhạy cảm · **Enhance** · thêm cấu hình theo vai trò

### A2-Q06.18 — Hỗ trợ phương thức MFA nào?

**C.** Phân loại theo mức bảo mật và điều kiện dùng. Hỗ trợ TOTP, passkey có xác minh người dùng, khóa bảo mật, xác nhận giao dịch qua thông báo và SMS OTP giới hạn theo rủi ro. Chỉ công nhận MFA khi các yếu tố độc lập. Mã khôi phục dùng để lấy lại quyền truy cập.

> **V1** · Passkey xác minh người dùng hoặc khóa bảo mật cho Platform Admin, TOTP kèm mật khẩu cho người đủ điều kiện · **Enhance** · thêm push và SMS

### A2-Q06.19 — Platform Admin phải dùng MFA nào?

**C.** Bắt buộc phương thức chống lừa đảo đăng nhập, chẳng hạn passkey có xác minh người dùng hoặc khóa bảo mật phù hợp.

> **V1**

### A2-Q06.20 — Có thể đăng ký nhiều phương thức MFA không?

**C.** Hỗ trợ nhiều phương thức, có phương thức chính, dự phòng và giới hạn theo chính sách.

> **Enhance**

### A2-Q06.21 — Doanh nghiệp có được tăng yêu cầu MFA không?

**C.** Được tăng mức bảo mật trong phạm vi doanh nghiệp, phải đảm bảo mức tối thiểu của Platform.

> **Enhance**

### A2-Q06.22 — Chuyển doanh nghiệp có cần xác thực lại không?

**C.** Đánh giá mức xác thực hiện tại và yêu cầu xác thực bổ sung nếu chưa đáp ứng chính sách đích.

> **V1**

### A2-Q06.23 — Khi nào cần xác thực tăng cường?

**C.** Cấu hình theo nghiệp vụ, quyền, giá trị giao dịch và rủi ro. Bao gồm đổi định danh đăng nhập, MFA, quyền quản trị, xem CCCD đầy đủ, xuất dữ liệu cá nhân, đổi tài khoản nhận tiền, hoàn tiền lớn, điều chỉnh doanh thu, tồn kho, công nợ, bảo mật hoặc quản trị có ảnh hưởng lớn. BR-813 liệt kê các việc duyệt không cần xác minh riêng.

> **V1** · Xác thực tăng cường cho thao tác nhạy cảm · **Enhance** · tùy chỉnh ngưỡng

### A2-Q06.24 — Mất điện thoại chứa MFA thì sao?

**C.** Sử dụng phương thức dự phòng, mã khôi phục hoặc quy trình xác minh danh tính có kiểm soát (BR-626).

> **V1** · Mã khôi phục dùng một lần và khôi phục có kiểm soát · **Enhance** · thêm phương thức dự phòng

### A2-Q06.25 — Mã khôi phục hoạt động thế nào?

**C.** Nhiều mã dùng một lần, hiển thị khi cấp và vô hiệu hóa mã cũ khi tạo lại.

> **V1**

### A2-Q06.26 — Admin doanh nghiệp có được tắt MFA cá nhân không?

**C.** Chỉ được hỗ trợ quy trình khôi phục trong phạm vi thẩm quyền, không trực tiếp vô hiệu hóa yếu tố xác thực cá nhân toàn Platform.

> **V1**

### A2-Q06.27 — Thay đổi MFA cần điều kiện gì?

**C.** Xác thực lại bằng phương thức đủ mạnh hoặc hoàn thành quy trình khôi phục, gửi thông báo và ghi nhận lịch sử.

> **V1**

### A2-Q06.28 — Lưu lịch sử bảo mật nào?

**C.** Ghi nhận thành công, thất bại, khôi phục, thu hồi và thay đổi chính sách. Loại bỏ mật khẩu, PIN, OTP, mã khôi phục và bí mật xác thực. Mã hóa thông tin cá nhân theo BR-427.

> **V1**

```text
Nam · Tài khoản Platform
├── Mây Coffee · PIN cá nhân · CN01, CN02 khi có phân công hợp lệ
└── Lá Tea · PIN cá nhân riêng · CN03
```

## A2-Q07 — Phiên trực tuyến · **V1 + Enhance**

### A2-Q07.1 — Một tài khoản có được đăng nhập trên nhiều thiết bị cùng lúc không?

**B.** Cho phép nhiều phiên đồng thời, chưa cấu hình giới hạn số phiên theo doanh nghiệp.

> **V1** · Nhiều phiên đồng thời · **Enhance** · Tùy chỉnh số phiên tối đa

### A2-Q07.2 — Khi chuyển doanh nghiệp ở một tab, các tab khác xử lý thế nào?

**A.** Chuyển tất cả tab dùng chung phiên trình duyệt. Cảnh báo nếu đang nhập liệu. Tab cũ phải tải lại và kiểm tra quyền trước khi thao tác. Máy chủ kiểm tra phạm vi doanh nghiệp với từng yêu cầu và chặn gửi nhầm dữ liệu giữa các doanh nghiệp.

> **V1** · Một doanh nghiệp cho các tab cùng phiên · **Enhance** · Mỗi tab chọn doanh nghiệp độc lập

### A2-Q07.3 — Áp dụng thời hạn phiên nào?

**B.** Áp dụng hạn không hoạt động và hạn tối đa theo quyền đang sử dụng. Tải lại dữ liệu tự động không tính là thao tác. Yêu cầu xác thực bổ sung khi cần nếu chuyển sang phạm vi nhạy cảm hơn. BR-508 định nghĩa quyền HR và tài chính nhạy cảm (BR-520).

> **V1** · Mặc định của Platform theo quyền thực tế · **Enhance** · Thời hạn riêng theo doanh nghiệp

| Quyền đang sử dụng | Không hoạt động | Tối đa |
|---|---:|---:|
| Platform Admin | 5 phút | 4 giờ |
| Organization Admin | 15 phút | 8 giờ |
| HR hoặc tài chính có quyền nhạy cảm | 15 phút | 8 giờ |
| Quản lý chi nhánh | 30 phút | 12 giờ |
| Nhân viên thông thường | 30 phút | 12 giờ |

### A2-Q07.4 — Khi hết phiên, hệ thống xử lý thế nào?

**B.** Cảnh báo trước khi hết hạn. Hoạt động chỉ gia hạn thời gian không thao tác. Khi hết hạn phải xác thực lại và kiểm tra quyền trước khi quay lại màn hình cũ. Chỉ giữ nội dung chưa lưu trong bộ nhớ tạm của màn hình khi an toàn. Chỉ khôi phục cho đúng người dùng, đúng doanh nghiệp và còn đủ quyền.

> **V1** · Cảnh báo và quay lại an toàn sau xác thực · **Enhance** · Tự khôi phục bản nháp xuyên thiết bị

### A2-Q07.5 — Người dùng có thể đăng xuất ở phạm vi nào?

**B.** Kết thúc phiên hiện tại hoặc thu hồi tất cả phiên của tài khoản kể cả phiên hiện tại. Giữ quy tắc đổi và đặt lại mật khẩu tại BR-435.

> **V1** · Phiên hiện tại hoặc mọi phiên · **Enhance** · Danh sách thiết bị và thu hồi riêng từng phiên từ xa

### A2-Q07.6 — Thay đổi quyền có hiệu lực khi nào?

**C.** Thu hồi ngay quyền bị ảnh hưởng trên mọi phiên. Máy chủ từ chối ngay yêu cầu tiếp theo thiếu quyền. Giữ các nguồn quyền độc lập. Kiểm tra lại phạm vi chi nhánh và điều kiện trước khi dùng quyền mới. Khóa tài khoản toàn Platform sẽ thu hồi mọi phiên của tài khoản đó.

> **V1** · Máy chủ chặn ngay từ yêu cầu tiếp theo · **Enhance** · Cập nhật màn hình và thông báo thu hồi theo thời gian thực

### A2-Q07.7 — Khi mất kết nối Internet thì sao?

**B.** Thông báo mất kết nối và chặn thao tác cần máy chủ. Khi có mạng, kiểm tra phiên, quyền và kết quả trên máy chủ trước khi thử lại yêu cầu chưa rõ trạng thái. Hiển thị bản ghi đã tạo. Chỉ cho gửi lại an toàn sau khi xác nhận chưa tạo. Không xếp hàng giao dịch ngoại tuyến. BR-676 áp dụng quy tắc này cho bán hàng.

> **V1**

### A2-Q07.8 — Cần lưu sự kiện phiên nào?

**B.** Ghi đăng nhập thành công và thất bại, tạo phiên, xác thực lại, đăng xuất hiện tại và toàn bộ, hết hạn, thu hồi phiên hoặc quyền, chuyển doanh nghiệp và sự kiện bảo mật bất thường. Mã hóa thông tin người dùng theo BR-427. Loại mật khẩu, PIN, OTP và bí mật phiên có thể dùng lại.

> **V1** · Lịch sử sự kiện bảo mật · **Enhance** · Phân tích hành vi, cảnh báo vị trí và đánh giá rủi ro thiết bị nâng cao

```text
Hà · Phiên laptop
├── Tab 1 · Đổi từ Mây Coffee sang Lá Tea
└── Tab 2 · Chặn ghi từ màn hình cũ, tải lại và kiểm tra quyền tại Lá Tea
Hà · Phiên điện thoại · Độc lập đến khi bị đăng xuất hoặc thu hồi quyền liên quan
```

### A2-R01 — V1 có xác minh số điện thoại và email cá nhân không?

**C.** V1 chưa xác minh số điện thoại lẫn email cá nhân. Cả hai là trường bắt buộc (BR-252), chỉ được kiểm tra đúng dạng và được ghi là "chưa xác minh". Người dùng chỉ đăng nhập bằng tên đăng nhập, vì BR-384 chỉ cho dùng thông tin đã xác minh. Liên kết mời được gửi đến email, và người mời cũng sao chép được liên kết. Mã lấy lại mật khẩu và thông báo bảo mật được gửi đến email đã khai báo. Mỗi email chỉ thuộc một tài khoản nghiệp vụ tại một thời điểm, còn hai tài khoản được có cùng số điện thoại. Người kích hoạt bằng email đã có người dùng được yêu cầu đăng nhập bằng tài khoản có sẵn. Khi lời mời được chấp nhận, người mời thấy tên và thời điểm, và thu hồi quyền được ngay (BR-338). Dịch vụ gửi email phục vụ tin về tài khoản, bảo mật và dịch vụ (BR-789), không tính là kết nối nghiệp vụ theo BR-791. Quy tắc này thay BR-328 và BR-329 trong V1 và sửa BR-251, BR-254, BR-316, BR-526, BR-541, BR-619, BR-622 và BR-626. Phần này thuộc đợt 1.

> **V1** · Bắt buộc có số điện thoại và email, chưa xác minh · **Enhance** · xác minh, và đăng nhập bằng số điện thoại hoặc email
