# A.2 — Người dùng và định danh

## A2-Q01 — Mô hình tài khoản và định danh người dùng

### A2-Q01.1 — Tài khoản người dùng nghiệp vụ được quản lý ở cấp nào?

**C.** Tài khoản được quản lý tập trung tại Platform và liên kết đến các Organization.

### A2-Q01.2 — Một người có thể sở hữu bao nhiêu tài khoản nghiệp vụ cá nhân?

**B.** Mỗi người sử dụng một tài khoản nghiệp vụ cá nhân xuyên suốt nền tảng, có cơ chế xử lý trường hợp phát sinh tài khoản trùng.

### A2-Q01.3 — Có cần tách User Account và Employee không?

**B.** Có, quản lý hai đối tượng độc lập và cho phép liên kết.

### A2-Q01.4 — Có cần tách Organization Membership thành một khái niệm nghiệp vụ riêng không?

**B.** Có, mỗi quan hệ giữa tài khoản và doanh nghiệp được quản lý độc lập.

### A2-Q01.5 — Một tài khoản có thể có nhiều Membership trong cùng một Organization không?

**C.** Một Membership hiện hành cho mỗi cặp Account và Organization, bên trong có thể chứa nhiều vai trò, phạm vi và lịch sử tham gia.

### A2-Q01.6 — Một Membership có bắt buộc phải liên kết với Employee không?

**B.** Không bắt buộc, tùy bản chất quan hệ với doanh nghiệp.

### A2-Q01.7 — Hệ thống sử dụng thông tin nào làm định danh cố định của tài khoản?

**C.** Mã định danh duy nhất do hệ thống sinh ra, không thay đổi trong suốt vòng đời tài khoản.

### A2-Q01.8 — Hỗ trợ những loại định danh đăng nhập nào?

**C.** Số điện thoại, email, tên đăng nhập và khả năng liên kết nhà cung cấp định danh bên ngoài.

### A2-Q01.9 — Có bắt buộc người dùng phải có số điện thoại cá nhân không?

**A.** Mọi người dùng nghiệp vụ phải có số điện thoại cá nhân.

### A2-Q01.10 — Một tài khoản có thể liên kết nhiều email và số điện thoại không?

**B.** Mỗi tài khoản được có nhiều email và số điện thoại, phân biệt chính, phụ, trạng thái xác minh và mục đích sử dụng.

### A2-Q01.11 — Một email hoặc số điện thoại có thể dùng để đăng nhập nhiều tài khoản nghiệp vụ không?

**B.** Mỗi định danh đăng nhập đã được xác minh chỉ liên kết với một tài khoản nghiệp vụ tại một thời điểm.

### A2-Q01.12 — Username có cần duy nhất trên toàn nền tảng không?

**A.** Username phải duy nhất trên toàn nền tảng. Mã nhân viên vẫn theo phạm vi doanh nghiệp tại BR-256.

### A2-Q01.13 — Mã nhân viên có được sử dụng làm định danh đăng nhập không?

**B.** Cho phép sử dụng trong phạm vi doanh nghiệp khi được cấu hình, kết hợp phương thức xác thực phù hợp.

### A2-Q01.14 — Khi Organization Admin tạo nhân viên có thông tin trùng với tài khoản hiện hữu, hệ thống xử lý thế nào?

**C.** Tạo hồ sơ nhân viên tại doanh nghiệp và thực hiện quy trình mời liên kết có xác nhận.

### A2-Q01.15 — Organization Admin có được biết người này đã có tài khoản trên nền tảng không?

**C.** Hiển thị kết quả gửi lời mời và trạng thái xử lý trong doanh nghiệp hiện tại, không tiết lộ sự tồn tại của tài khoản toàn cục.

### A2-Q01.16 — Người nhận có được xem thông tin trước khi đồng ý liên kết không?

**B.** Xem tên doanh nghiệp, thương hiệu, chi nhánh, vị trí công việc, phạm vi dự kiến và người gửi lời mời.

### A2-Q01.17 — Khi nhận lời mời liên kết, người dùng có những lựa chọn nào?

**C.** Chấp nhận, từ chối, báo cáo lời mời sai người hoặc yêu cầu xác minh thêm.

### A2-Q01.18 — Nếu người nhận từ chối liên kết, hồ sơ nhân viên được xử lý thế nào?

**B.** Giữ hồ sơ nhân viên tại doanh nghiệp, không kích hoạt liên kết và quyền truy cập.

### A2-Q01.19 — Nếu email và số điện thoại thuộc hai tài khoản hiện hữu khác nhau thì sao?

**C.** Dừng tự động liên kết, đưa vào quy trình xác minh xung đột định danh.

### A2-Q01.20 — Khi số điện thoại cũ đã được nhà mạng cấp cho người khác, hệ thống xử lý thế nào?

**C.** Có quy trình xác minh và giải phóng định danh, bảo vệ tài khoản cũ và cho phép tái sử dụng số khi đủ điều kiện.

### A2-Q01.21 — Có hỗ trợ hợp nhất tài khoản trùng lặp không?

**C.** Có quy trình hợp nhất được kiểm soát, xác minh quyền sở hữu các tài khoản, xử lý xung đột và giữ lịch sử.

### A2-Q01.22 — Một nhân viên có thể tồn tại trong hệ thống mà chưa có tài khoản không?

**B.** Có, cho phép quản lý hồ sơ nhân sự, phân công và các nghiệp vụ nội bộ phù hợp trước khi cấp tài khoản.

### A2-Q01.23 — Một nhân viên làm việc tại nhiều chi nhánh cùng doanh nghiệp có cần tạo nhiều hồ sơ Employee không?

**C.** Một hồ sơ nhân sự chính trong doanh nghiệp, hỗ trợ nhiều phân công, vị trí, hợp đồng và đợt làm việc độc lập.

### A2-Q01.24 — Khi nhân viên nghỉ việc tại một doanh nghiệp, tài khoản được xử lý thế nào?

**C.** Kết thúc quan hệ làm việc và thu hồi quyền liên quan tại doanh nghiệp đó, giữ tài khoản và các quan hệ độc lập còn hợp lệ.

### A2-Q01.25 — Khi nhân viên nghỉ việc rồi quay lại, hệ thống xử lý thế nào?

**C.** Xác minh hồ sơ cũ, ghi nhận đợt làm việc mới, tái liên kết nếu cần và cấp lại quyền theo công việc hiện tại.

### A2-Q01.26 — Khi thông tin cá nhân tại doanh nghiệp thay đổi, có đồng bộ sang tài khoản toàn cục không?

**C.** Quản lý độc lập, cho phép đề nghị cập nhật từng thông tin và yêu cầu xác nhận phù hợp.

### A2-Q01.27 — Có nên sử dụng chung tài khoản nghiệp vụ và tài khoản khách hàng không?

**C.** Tách tài khoản nghiệp vụ và tài khoản khách hàng về mục đích, quyền và dữ liệu. Cho phép liên kết danh tính có xác minh khi phát sinh nhu cầu.

### A2-Q01.28 — Cùng một người sử dụng nhiều ứng dụng White-label thì định danh khách hàng được quản lý thế nào?

**C.** Hỗ trợ danh tính đăng nhập dùng chung khi được phép, nhưng tách hồ sơ khách hàng, dữ liệu và quyền lợi theo phạm vi thương hiệu hoặc chương trình thành viên.

### A2-Q01.29 — Tài khoản Platform Admin có nên sử dụng chung với tài khoản nghiệp vụ thông thường không?

**B.** Tách tài khoản quản trị Platform đặc quyền khỏi tài khoản nghiệp vụ cá nhân.

### A2-Q01.30 — Có cho phép nhiều nhân viên sử dụng chung một tài khoản không?

**B.** Không cho phép sử dụng chung tài khoản cá nhân. Hỗ trợ thiết bị dùng chung với định danh nhân viên riêng.

### A2-Q01.31 — Có cấp tài khoản đăng nhập riêng cho thiết bị không?

**A.** Không cấp tài khoản đăng nhập riêng cho thiết bị. Mọi thiết bị phải đăng nhập bằng tài khoản nhân viên.

### A2-Q01.32 — Có hỗ trợ tài khoản dịch vụ và tích hợp hệ thống không?

**B.** Có, hỗ trợ Service Account dành cho hệ thống, ứng dụng và đối tác tích hợp, quản lý quyền và vòng đời riêng.

#### Ví dụ · Một tài khoản tại hai doanh nghiệp

```text
U01 · Hà
├── Mây Coffee · MC-018 · Thu ngân CN01
└── Lá Tea · LT-042 · Quản lý CN03 và CN04
```

Lá Tea tạo LT-042 và gửi lời mời. Hà xác nhận bằng U01. Lá Tea chỉ thấy dữ liệu lời mời và việc làm của mình. Nếu Hà từ chối, LT-042 vẫn chưa có quyền truy cập. Người mới kích hoạt tài khoản do quản trị viên cấp theo BR-02.

## A2-Q02 — Hồ sơ người dùng

### A2-Q02.1 — Hệ thống quản lý hồ sơ người dùng theo mô hình nào?

**C.** Hồ sơ cá nhân toàn nền tảng kết hợp hồ sơ theo từng doanh nghiệp, hồ sơ nhân sự và hồ sơ khách hàng độc lập.

### A2-Q02.2 — Có cần tạo Membership Profile cho từng Membership không?

**B.** Mỗi liên kết doanh nghiệp có một hồ sơ hiển thị riêng (Membership Profile), kể cả với người không phải nhân viên.

### A2-Q02.3 — Personal Profile bao gồm những nhóm thông tin nào?

**C.** Hỗ trợ thông tin cơ bản, cá nhân, liên hệ, địa chỉ, bản địa hóa, tùy chọn, quyền riêng tư và trạng thái xác minh. Phân biệt trường bắt buộc, tùy chọn và nhạy cảm.

### A2-Q02.4 — Những thông tin nào bắt buộc khi kích hoạt tài khoản nghiệp vụ?

**B.** Yêu cầu tên hiển thị, số điện thoại cá nhân bắt buộc theo BR-252 và chỉ những thông tin khác cần thiết để đăng nhập, xác thực và khôi phục tài khoản.

### A2-Q02.5 — Có cần quản lý mức độ hoàn thiện hồ sơ không?

**C.** Có, phân biệt mức độ hoàn thiện theo từng mục đích sử dụng và yêu cầu nghiệp vụ.

### A2-Q02.6 — Có cần phân biệt các loại tên của người dùng không?

**C.** Phân biệt họ tên, tên thường dùng, tên nội bộ, tên trên hồ sơ lao động, tên phục vụ khách và tên khách hàng theo phạm vi. Username dùng để đăng nhập.

### A2-Q02.7 — Họ tên người dùng được lưu theo cấu trúc nào?

**C.** Hỗ trợ họ tên đầy đủ và các thành phần tên tùy chọn, cho phép hiển thị theo ngôn ngữ và nhu cầu sử dụng.

### A2-Q02.8 — Tên hiển thị trong doanh nghiệp có bắt buộc duy nhất không?

**C.** Cho phép trùng tên, cảnh báo khi cần và sử dụng thêm mã nhân viên hoặc thông tin phân biệt phù hợp.

### A2-Q02.9 — Người dùng có thể sử dụng ảnh đại diện khác nhau tại từng doanh nghiệp không?

**B.** Có, phân biệt ảnh cá nhân, ảnh làm việc và ảnh hiển thị công khai.

### A2-Q02.10 — Doanh nghiệp có quyền kiểm soát tên và ảnh đại diện trong phạm vi doanh nghiệp không?

**C.** Doanh nghiệp cấu hình chính sách đối với tên và ảnh sử dụng trong phạm vi của mình, cho phép tự chỉnh sửa, yêu cầu duyệt hoặc chỉ quản trị viên được sửa.

### A2-Q02.11 — Khi không có ảnh đại diện thì hiển thị thế nào?

**C.** Hỗ trợ ảnh mặc định, chữ viết tắt, biểu tượng vai trò hoặc cấu hình nhận diện của doanh nghiệp. Không lấy ảnh ngoài phạm vi được phép.

### A2-Q02.12 — Có phân biệt số điện thoại và email theo mục đích sử dụng không?

**C.** Quản lý độc lập theo mục đích, phạm vi, trạng thái xác minh và quyền sử dụng.

### A2-Q02.13 — Có hỗ trợ nhiều địa chỉ cá nhân không?

**B.** Hỗ trợ nhiều địa chỉ theo loại và mục đích sử dụng.

### A2-Q02.14 — Có lưu giấy tờ định danh cá nhân trực tiếp trong Personal Profile không?

**C.** Chỉ thu thập khi nghiệp vụ cần, quản lý trong phạm vi hồ sơ bảo mật riêng với quyền truy cập và thời gian lưu trữ phù hợp.

### A2-Q02.15 — Thông tin tài khoản ngân hàng được quản lý ở đâu?

**C.** Quản lý theo hồ sơ thanh toán riêng, phân biệt mục đích nhận lương, nhận lợi nhuận, hoàn ứng và các khoản thanh toán khác.

### A2-Q02.16 — Có hỗ trợ thông tin người liên hệ khẩn cấp không?

**B.** Quản lý liên hệ khẩn cấp trong hồ sơ nhân sự từng doanh nghiệp.

### A2-Q02.17 — Ai được phép chỉnh sửa Personal Profile?

**B.** Người dùng sở hữu tài khoản, các trường đặc biệt phải qua xác minh hoặc quy trình hỗ trợ được kiểm soát.

### A2-Q02.18 — Organization Admin có được chỉnh sửa hồ sơ cá nhân toàn nền tảng của nhân viên không?

**B.** Không, chỉ quản lý hồ sơ thuộc doanh nghiệp của mình và gửi yêu cầu cập nhật khi cần.

### A2-Q02.19 — Khi tham gia doanh nghiệp mới, người dùng có được sử dụng lại thông tin hồ sơ đã có không?

**C.** Cho phép lựa chọn từng trường thông tin được phép chia sẻ, xem trước và xác nhận trước khi tạo bản sao tại doanh nghiệp.

### A2-Q02.20 — Khi người dùng cập nhật Personal Profile, các doanh nghiệp có được tự động cập nhật theo không?

**C.** Cho phép đề nghị cập nhật đến các doanh nghiệp được lựa chọn, theo từng trường và chính sách phê duyệt.

### A2-Q02.21 — Khi nhân viên đề nghị thay đổi hồ sơ nhân sự, quy trình phê duyệt thế nào?

**C.** Cấu hình theo trường dữ liệu, mức độ nhạy cảm, vai trò người sửa và chính sách doanh nghiệp.

### A2-Q02.22 — Khi có nhiều yêu cầu chỉnh sửa cùng một trường thì xử lý thế nào?

**C.** Phát hiện xung đột phiên bản, hiển thị thay đổi và yêu cầu xác nhận lại khi cần.

### A2-Q02.23 — Có hỗ trợ lên lịch thay đổi thông tin hồ sơ không?

**B.** Có, áp dụng cho những trường nghiệp vụ phù hợp, hỗ trợ ngày hiệu lực và lịch sử thay đổi.

### A2-Q02.24 — Phạm vi hiển thị thông tin người dùng được quản lý thế nào?

**C.** Cấu hình theo từng trường dữ liệu, đối tượng xem, mục đích và phạm vi được phân quyền.

### A2-Q02.25 — Có hỗ trợ tính năng danh bạ nhân viên nội bộ không?

**C.** Danh bạ nội bộ có phạm vi theo doanh nghiệp, thương hiệu, chi nhánh, phòng ban và quyền được phép.

### A2-Q02.26 — Khách hàng được nhìn thấy thông tin nào của nhân viên?

**C.** Cấu hình theo từng thương hiệu, chi nhánh, kênh bán và giao diện sử dụng.

### A2-Q02.27 — Khi thiếu tên hoặc ảnh được phép công khai, hệ thống xử lý thế nào?

**C.** Sử dụng giá trị thay thế đã cấu hình an toàn hoặc ẩn trường thông tin đó.

### A2-Q02.28 — Có quản lý tùy chọn cá nhân theo từng tài khoản không?

**C.** Hỗ trợ tùy chọn cá nhân toàn nền tảng và tùy chọn riêng theo doanh nghiệp, ứng dụng hoặc thiết bị khi phù hợp.

### A2-Q02.29 — Khi cấu hình cá nhân khác cấu hình doanh nghiệp, ưu tiên thế nào?

**C.** Phân biệt cấu hình bắt buộc của doanh nghiệp, tùy chọn được phép cá nhân hóa và giá trị mặc định.

### A2-Q02.30 — Tùy chọn cá nhân có đồng bộ giữa các thiết bị không?

**C.** Đồng bộ theo từng loại tùy chọn, phân biệt cấu hình theo tài khoản, ứng dụng và thiết bị.

### A2-Q02.31 — Có lưu lịch sử thay đổi thông tin hồ sơ không?

**C.** Lưu lịch sử theo trường dữ liệu và mức độ nhạy cảm, gồm người thực hiện, thời gian, nguồn thay đổi, phê duyệt và thông tin trước sau phù hợp.

### A2-Q02.32 — Khi người dùng thay đổi tên, dữ liệu giao dịch cũ được hiển thị thế nào?

**C.** Bảo toàn thông tin tại thời điểm phát sinh đối với chứng từ và dữ liệu cần truy vết, cho phép hiển thị tên hiện tại trên các giao diện phù hợp.

### A2-Q02.33 — Khi người dùng rời khỏi doanh nghiệp, hồ sơ được xử lý thế nào?

**C.** Ngừng chia sẻ và cập nhật thông tin cá nhân theo quan hệ đã kết thúc, giữ hồ sơ nghiệp vụ cần thiết theo chính sách lưu trữ và quyền truy cập còn hiệu lực.

### A2-Q02.34 — Có hỗ trợ yêu cầu chỉnh sửa, tải xuống hoặc xóa dữ liệu cá nhân không?

**C.** Xác minh yêu cầu chỉnh sửa, tải xuống hoặc xóa, phân loại dữ liệu, xử lý theo phạm vi trách nhiệm và chính sách lưu trữ áp dụng, thông báo kết quả.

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
