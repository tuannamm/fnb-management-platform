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

## A2-Q03 — Khởi tạo và kích hoạt tài khoản

### A2-Q03.1 — Platform Admin có thể tạo bao nhiêu tài khoản Organization Admin khi khởi tạo doanh nghiệp?

**C.** Platform Admin cấp tài khoản Organization Admin đầu tiên. Doanh nghiệp tự quản lý việc bổ sung quản trị viên.

### A2-Q03.2 — Ai có quyền tạo tài khoản nhân viên trong doanh nghiệp?

**C.** Organization Admin và người được ủy quyền cụ thể được tạo tài khoản nhân viên trong phạm vi được giao.

### A2-Q03.3 — Có cho phép người được ủy quyền tạo tài khoản có quyền cao hơn chính họ không?

**C.** Có thể tạo đề nghị nhưng phải được người có thẩm quyền phê duyệt trước khi cấp quyền.

### A2-Q03.4 — Có bắt buộc tạo Employee Profile trước khi cấp tài khoản không?

**C.** Bắt buộc với nhân viên, các đối tượng khác như Owner, Investor hoặc người được ủy quyền có thể sử dụng hồ sơ quan hệ tương ứng.

### A2-Q03.5 — Có cho phép tạo tài khoản trước ngày nhân viên bắt đầu làm việc không?

**C.** Có thể chuẩn bị tài khoản trước, hoàn thành xác minh và lên lịch hiệu lực quyền truy cập.

### A2-Q03.6 — Hệ thống hỗ trợ những phương thức khởi tạo tài khoản nào?

**C.** Hỗ trợ thủ công, hàng loạt, nhập Excel/CSV, cấp từ hồ sơ nhân viên, tích hợp HR và API được phép. Mọi cách đều tuân thủ thẩm quyền và xác minh.

### A2-Q03.7 — Khi tạo tài khoản nhân viên, quản trị viên cần nhập những thông tin gì?

**C.** Chỉ yêu cầu thông tin tối thiểu theo mục đích gồm tên, doanh nghiệp, hồ sơ quan hệ phù hợp và số điện thoại hoặc email khi gửi lời mời từ xa.

### A2-Q03.8 — Số điện thoại cá nhân bắt buộc tại thời điểm nào?

**C.** Phải có số điện thoại cá nhân trước khi hoàn tất kích hoạt tài khoản nghiệp vụ.

### A2-Q03.9 — Username được tạo như thế nào?

**C.** Hỗ trợ hệ thống gợi ý, quản trị viên đặt hoặc người dùng lựa chọn trong quá trình kích hoạt. Username phải duy nhất toàn nền tảng.

### A2-Q03.10 — Khi tạo hàng loạt tài khoản, nếu có dữ liệu lỗi thì xử lý thế nào?

**C.** Kiểm tra trước, hiển thị kết quả từng dòng, cho phép sửa lỗi và lựa chọn xử lý toàn bộ hoặc các dòng hợp lệ. Không tiết lộ doanh nghiệp khác.

### A2-Q03.11 — Hỗ trợ gửi lời mời qua những kênh nào?

**C.** Cấu hình SMS, email, Zalo khi có tích hợp, thông báo trong ứng dụng cho người đã có tài khoản, QR cá nhân và liên kết dùng một lần.

### A2-Q03.12 — Có hỗ trợ kích hoạt tài khoản trực tiếp tại cửa hàng không?

**B.** Có, hỗ trợ quy trình kích hoạt tại cửa hàng với xác minh người nhận.

### A2-Q03.13 — Lời mời kích hoạt có thời hạn bao lâu?

**C.** Cấu hình theo loại lời mời, mức độ đặc quyền và chính sách nền tảng.

### A2-Q03.14 — Có cho phép gửi lại lời mời không?

**C.** Có, áp dụng giới hạn gửi lại, vô hiệu hóa thông tin kích hoạt cũ và lưu lịch sử.

### A2-Q03.15 — Có cho phép hủy hoặc thu hồi lời mời chưa được sử dụng không?

**B.** Có, người có thẩm quyền được phép thu hồi và lời mời mất hiệu lực ngay.

### A2-Q03.16 — Khi quản trị viên sửa số điện thoại hoặc email nhận lời mời thì sao?

**B.** Vô hiệu hóa lời mời cũ, kiểm tra lại thông tin và phát hành lời mời mới. Nếu đã chấp nhận, xử lý theo quy trình liên kết sai người.

### A2-Q03.17 — Có cho phép sử dụng một lời mời chung cho nhiều nhân viên không?

**B.** Không, mỗi lời mời cấp tài khoản phải gắn với một người nhận hoặc hồ sơ cụ thể.

### A2-Q03.18 — Ai là người thiết lập mật khẩu ban đầu?

**C.** Người dùng tự thiết lập phương thức xác thực trong quá trình kích hoạt sau khi xác minh.

### A2-Q03.19 — Có bắt buộc xác minh số điện thoại trước khi kích hoạt không?

**B.** Bắt buộc xác minh số điện thoại cá nhân trước khi hoàn tất kích hoạt.

### A2-Q03.20 — Có bắt buộc xác minh email không?

**C.** Bắt buộc xác minh khi email được sử dụng cho đăng nhập, khôi phục hoặc nghiệp vụ yêu cầu email đã xác minh.

### A2-Q03.21 — Quy trình kích hoạt tài khoản mới bao gồm những bước nào?

**C.** Thực hiện các bước phù hợp với loại tài khoản gồm kiểm tra lời mời, xem phạm vi, xác minh, xác nhận tham gia, hoàn thành hồ sơ tối thiểu, thiết lập xác thực, xác nhận điều khoản áp dụng, kích hoạt và kiểm tra quyền.

### A2-Q03.22 — Người đã có tài khoản khi nhận lời mời mới có phải kích hoạt lại tài khoản không?

**B.** Không, đăng nhập tài khoản hiện hữu, xác nhận liên kết và hoàn thành các điều kiện bổ sung của doanh nghiệp nếu có.

### A2-Q03.23 — Có cho phép người dùng tạm dừng và tiếp tục kích hoạt sau không?

**B.** Có, lưu tiến độ các bước phù hợp và yêu cầu xác minh lại những bước đã hết hiệu lực.

### A2-Q03.24 — Sau khi kích hoạt tài khoản thành công, người dùng có được truy cập ngay tất cả ứng dụng không?

**B.** Chỉ được truy cập khi Membership, vai trò, phạm vi và điều kiện hiệu lực cho phép.

### A2-Q03.25 — Có cần phê duyệt trước khi cấp tài khoản nhân viên không?

**C.** Cấu hình theo người khởi tạo, loại tài khoản, vai trò dự kiến, phạm vi và mức độ đặc quyền.

### A2-Q03.26 — Có cần quản lý trạng thái lời mời độc lập với trạng thái tài khoản không?

**B.** Quản lý trạng thái lời mời độc lập với trạng thái tài khoản.

### A2-Q03.27 — Lời mời có những trạng thái nào?

**C.** Hỗ trợ nháp, chờ duyệt, sẵn sàng gửi, đã gửi, chờ xác minh, đã chấp nhận, từ chối, hết hạn, thu hồi, gửi thất bại và cần xác minh bổ sung.

### A2-Q03.28 — Khi lời mời hết hạn, tài khoản chưa kích hoạt được xử lý thế nào?

**C.** Giữ hồ sơ nghiệp vụ và lịch sử cần thiết, vô hiệu hóa lời mời, cho phép phát hành lại và xử lý hồ sơ chưa kích hoạt theo chính sách lưu trữ.

### A2-Q03.29 — Khi phát hiện lời mời đã được liên kết sai người, hệ thống xử lý thế nào?

**C.** Đình chỉ ngay quyền truy cập liên quan, xác minh sự cố, thu hồi liên kết sai, rà soát hoạt động đã phát sinh và thực hiện liên kết lại có kiểm soát. Giữ các quan hệ hợp lệ không liên quan.

### A2-Q03.30 — Khi nhân viên được tạo tài khoản nhưng không đến nhận việc thì sao?

**C.** Hủy lời mời hoặc thu hồi quyền tại doanh nghiệp, cập nhật trạng thái tuyển dụng và bảo toàn lịch sử cần thiết.

### A2-Q03.31 — Khi người tạo lời mời nghỉ việc trước khi người nhận kích hoạt thì sao?

**C.** Kiểm tra lại căn cứ cấp quyền, thẩm quyền phê duyệt và cho phép chuyển trách nhiệm quản lý lời mời cho người phù hợp.

### A2-Q03.32 — Có quản lý lịch sử toàn bộ quá trình cấp và kích hoạt tài khoản không?

**C.** Lưu lịch sử khởi tạo, phê duyệt, gửi lời mời, gửi lại, xác minh, từ chối, thu hồi, kích hoạt và xử lý ngoại lệ. Không lưu mật khẩu, OTP và bí mật kích hoạt trong nhật ký nghiệp vụ.

```text
Hồ sơ nhân viên
├── Chưa cần truy cập · Chỉ giữ hồ sơ nội bộ
└── Lời mời cá nhân
    ├── Người mới · Xác minh số điện thoại cá nhân và kích hoạt
    ├── Đã có tài khoản · Đăng nhập và xác nhận liên kết
    └── Xung đột định danh · Chờ xác minh
```

HR và quản lý chi nhánh phải được ủy quyền cụ thể. Chức danh không tự cấp quyền tạo tài khoản.

## A2-Q04 — Liên kết và tham gia doanh nghiệp

### A2-Q04.1 — Một Membership có thể chứa nhiều loại quan hệ với doanh nghiệp không?

**B.** Cho phép nhiều loại quan hệ cùng tồn tại trong một Membership, quản lý độc lập từng quan hệ.

### A2-Q04.2 — Hệ thống hỗ trợ những loại quan hệ thành viên nào?

**C.** Phân biệt sở hữu, đầu tư, lao động, quản trị, đại diện, hợp tác độc lập, cố vấn và quan hệ khác được cấu hình với vai trò phân quyền.

### A2-Q04.3 — Membership có mã định danh riêng không?

**C.** Có mã định danh độc lập, duy nhất và ổn định trong suốt vòng đời liên kết.

### A2-Q04.4 — Hệ thống có hỗ trợ Membership không có quyền truy cập nghiệp vụ không?

**B.** Có, cho phép tồn tại Membership đang chờ phân công hoặc chỉ được sử dụng các chức năng cá nhân được phép.

### A2-Q04.5 — Có giới hạn số lượng doanh nghiệp mà một tài khoản được tham gia không?

**C.** Không đặt giới hạn nghiệp vụ cố định, hỗ trợ kiểm soát nếu phát sinh dấu hiệu bất thường.

### A2-Q04.6 — Membership được tạo tại thời điểm nào?

**C.** Khi tài khoản đã được xác định và người nhận xác nhận tham gia hoặc hoàn tất quy trình xác lập quan hệ hợp lệ.

### A2-Q04.7 — Khi người dùng đã có Membership tại doanh nghiệp và nhận lời mời mới thì sao?

**C.** Sử dụng lại Membership hiện tại, đối chiếu nội dung lời mời và xử lý riêng các quan hệ, phân công hoặc quyền bổ sung.

### A2-Q04.8 — Khi hai người quản lý cùng gửi lời mời trùng nhau thì xử lý thế nào?

**C.** Phát hiện nội dung trùng lặp, sử dụng lại yêu cầu đang tồn tại hoặc cho phép cập nhật có kiểm soát.

### A2-Q04.9 — Người dùng có thể chủ động yêu cầu tham gia doanh nghiệp không?

**C.** Khi doanh nghiệp bật tính năng, người đã có tài khoản nghiệp vụ được gửi yêu cầu qua mã hoặc liên kết do doanh nghiệp cấp. Phải phê duyệt và xác nhận cá nhân. QR không tự cấp quyền.

### A2-Q04.10 — Có hỗ trợ liên kết tài khoản với hồ sơ nhân viên đã tồn tại từ trước không?

**B.** Có, xác minh và liên kết với hồ sơ hiện có, giữ lịch sử nhân sự trước khi cấp tài khoản.

### A2-Q04.11 — Khi phát hiện một người có nhiều hồ sơ Employee trong cùng doanh nghiệp, hệ thống xử lý thế nào?

**C.** Cảnh báo trùng lặp, cho người có thẩm quyền xác minh, lựa chọn hồ sơ chính hoặc thực hiện hợp nhất có kiểm soát.

### A2-Q04.12 — Một Membership có thể được phân công tại nhiều đơn vị vận hành không?

**C.** Nhiều đơn vị thuộc doanh nghiệp, theo từng phân công và phạm vi được phép.

### A2-Q04.13 — Có cần xác định đơn vị làm việc chính không?

**C.** Cho phép xác định đơn vị làm việc chính theo nhu cầu nghiệp vụ, không bắt buộc cho mọi người và không tự động cấp thêm quyền.

### A2-Q04.14 — Có hỗ trợ thời gian hiệu lực riêng cho từng phân công không?

**C.** Có ngày giờ bắt đầu, kết thúc, lịch hiệu lực và hỗ trợ phân công không xác định thời hạn.

### A2-Q04.15 — Có hỗ trợ điều động nhân viên tạm thời sang chi nhánh khác không?

**C.** Hỗ trợ yêu cầu điều động, thời gian, phạm vi công việc, phê duyệt và tự động kết thúc phân công khi hết hạn.

### A2-Q04.16 — Khi nhân viên chuyển hẳn sang chi nhánh khác thì sao?

**C.** Kết thúc phân công cũ theo ngày hiệu lực, tạo phân công mới, xử lý quyền liên quan và bảo toàn lịch sử.

### A2-Q04.17 — Có cho phép một người giữ nhiều chức vụ đồng thời không?

**C.** Nhiều chức vụ theo phạm vi và thời gian, hỗ trợ kiểm tra xung đột trách nhiệm.

### A2-Q04.18 — Quyền của một Membership được hình thành từ đâu?

**C.** Hỗ trợ nhiều nguồn cấp quyền, mỗi nguồn có căn cứ, phạm vi và thời gian hiệu lực riêng.

### A2-Q04.19 — Khi một quan hệ tham gia kết thúc, quyền được xử lý thế nào?

**C.** Thu hồi quyền phát sinh từ quan hệ đã kết thúc, đánh giá lại những nguồn quyền còn hiệu lực.

### A2-Q04.20 — Quyền sở hữu hoặc góp vốn có tự động tạo Membership được phép đăng nhập doanh nghiệp không?

**C.** Chỉ tạo hoặc kích hoạt liên kết truy cập khi có nhu cầu, được cấp quyền và hoàn thành xác nhận phù hợp.

### A2-Q04.21 — Người dùng của Organization đối tác có bắt buộc tạo Membership trực tiếp tại doanh nghiệp được phục vụ không?

**C.** Phân biệt quyền truy cập qua quan hệ hợp tác A1-Q12 và Membership trực tiếp. Chỉ tạo Membership trực tiếp khi có căn cứ độc lập hoặc nhu cầu phù hợp được phê duyệt.

### A2-Q04.22 — Membership có những trạng thái nào?

**C.** Quản lý chờ duyệt, chờ hiệu lực, đang hoạt động, tạm đình chỉ có thể kích hoạt lại, hết hạn, đã kết thúc, từ chối và hủy trước hiệu lực. Tách trạng thái liên kết khỏi tài khoản, lời mời, quan hệ lao động và phân công.

### A2-Q04.23 — Có hỗ trợ Membership có thời hạn không?

**C.** Hỗ trợ có thời hạn, không xác định thời hạn và phụ thuộc vào hiệu lực của quan hệ làm căn cứ.

### A2-Q04.24 — Khi Membership hết hạn nhưng còn quan hệ tham gia độc lập có hiệu lực thì sao?

**C.** Phát hiện xung đột trước khi hết hạn, yêu cầu xử lý phạm vi và thời hạn còn hợp lệ, không tự mở rộng quyền vượt quá căn cứ hiện có.

### A2-Q04.25 — Có hỗ trợ tạm đình chỉ một phần quyền của Membership không?

**B.** Có, đình chỉ theo quan hệ, phân công, vai trò, đơn vị hoặc phạm vi nghiệp vụ được phép.

### A2-Q04.26 — Khi Membership bị đình chỉ toàn bộ, người dùng có truy cập được doanh nghiệp khác không?

**B.** Chỉ đình chỉ trong Organization liên quan, giữ các quan hệ hợp lệ tại doanh nghiệp khác.

### A2-Q04.27 — Có hỗ trợ tự động kích hoạt lại Membership sau khi hết thời gian đình chỉ không?

**C.** Cấu hình theo lý do đình chỉ và điều kiện khôi phục, kiểm tra lại các nguồn quyền trước khi kích hoạt. Không khôi phục quyền đã hết hạn.

### A2-Q04.28 — Người dùng có được chủ động yêu cầu rời khỏi doanh nghiệp không?

**C.** Được gửi yêu cầu rời khỏi doanh nghiệp, hỗ trợ quy trình xác nhận, xử lý trách nhiệm và bàn giao theo loại quan hệ.

### A2-Q04.29 — Khi người dùng rời doanh nghiệp, có cần kiểm tra các nghiệp vụ đang phụ trách không?

**C.** Kiểm tra toàn bộ các phụ thuộc có liên quan theo loại vai trò và phạm vi trách nhiệm. Chuyển công việc tồn đọng mà không buộc giữ quyền của người đã nghỉ.

### A2-Q04.30 — Khi kết thúc Membership, điều gì xảy ra với phiên đăng nhập?

**C.** Thu hồi quyền và vô hiệu hóa các phiên hoặc ngữ cảnh truy cập liên quan đến doanh nghiệp đó, giữ những phiên độc lập còn hợp lệ.

### A2-Q04.31 — Có được phép xóa Membership không?

**C.** Chỉ cho phép xóa bản ghi tạo nhầm chưa phát sinh hiệu lực, quyền truy cập hoặc dữ liệu nghiệp vụ, các trường hợp khác kết thúc và lưu lịch sử theo chính sách.

### A2-Q04.32 — Khi người dùng quay lại doanh nghiệp sau khi Membership đã kết thúc, xử lý thế nào?

**C.** Sử dụng lại định danh Membership phù hợp, ghi nhận đợt tham gia mới, thực hiện xác nhận và cấp lại quyền theo điều kiện hiện tại.

### A2-Q04.33 — Khi một người quay lại làm việc nhưng Membership vẫn còn hiệu lực do là nhà đầu tư thì sao?

**B.** Sử dụng Membership đang tồn tại, bổ sung quan hệ lao động và phân công mới sau khi được xác nhận.

### A2-Q04.34 — Ai được xem danh sách doanh nghiệp mà người dùng đang tham gia?

**C.** Người dùng được xem danh sách của mình. Doanh nghiệp chỉ được xem quan hệ thuộc phạm vi của mình. Trường hợp hỗ trợ hoặc kiểm tra đặc biệt cần quyền hợp lệ và lưu lịch sử.

### A2-Q04.35 — Có cần hiển thị danh sách tất cả quan hệ và quyền mà một người đang có trong doanh nghiệp không?

**C.** Hỗ trợ xem tổng hợp quan hệ tham gia, phân công, quyền hiệu lực, nguồn cấp quyền, thời hạn và lý do có quyền theo phạm vi người xem được phép.

### A2-Q04.36 — Có lưu lịch sử toàn bộ vòng đời Membership không?

**C.** Lưu lịch sử thiết lập, xác nhận, phân công, thay đổi phạm vi, cấp quyền, đình chỉ, khôi phục, bàn giao, kết thúc và tái tham gia.

#### Ví dụ · Kết thúc một quan hệ

```text
U01 · Hà
├── M01 · Lá Tea
│   ├── LT-042 · Quản lý CN03 đến hết 30/06
│   └── G01 · Báo cáo đầu tư CN03 đã duyệt
└── M02 · Mây Coffee · Thu ngân CN01
```

Từ 01/07, Hà mất quyền duyệt ca CN03. Quyền đầu tư và công việc tại CN01 tiếp tục theo các căn cứ độc lập còn hiệu lực.
