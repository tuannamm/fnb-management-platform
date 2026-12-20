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

**B.** Không bắt buộc nếu người dùng có phương thức đăng nhập và khôi phục phù hợp khác.

### A2-Q01.10 — Một tài khoản có thể liên kết nhiều email và số điện thoại không?

**B.** Cho phép nhiều email và số điện thoại, phân biệt thông tin chính, phụ, trạng thái xác minh và mục đích sử dụng.

### A2-Q01.11 — Một email hoặc số điện thoại có thể dùng để đăng nhập nhiều tài khoản nghiệp vụ không?

**B.** Mỗi định danh đăng nhập đã được xác minh chỉ liên kết với một tài khoản nghiệp vụ tại một thời điểm.

### A2-Q01.12 — Username có cần duy nhất trên toàn nền tảng không?

**C.** Hỗ trợ cả username toàn nền tảng và username nội bộ theo Organization, phân biệt rõ phạm vi đăng nhập.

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

### A2-Q01.31 — Có hỗ trợ tài khoản dành cho thiết bị không?

**B.** Có, thiết bị có định danh riêng, phạm vi hoạt động và trạng thái độc lập với tài khoản người dùng.

### A2-Q01.32 — Có hỗ trợ tài khoản dịch vụ và tích hợp hệ thống không?

**B.** Có, hỗ trợ Service Account dành cho hệ thống, ứng dụng và đối tác tích hợp, quản lý quyền và vòng đời riêng.

#### Ví dụ · Một tài khoản tại hai doanh nghiệp

```text
U01 · Hà
├── Mây Coffee · MC-018 · Thu ngân CN01
└── Lá Tea · LT-042 · Quản lý CN03 và CN04
```

Lá Tea tạo LT-042 và gửi lời mời. Hà xác nhận bằng U01. Lá Tea chỉ thấy dữ liệu lời mời và việc làm của mình. Nếu Hà từ chối, LT-042 vẫn chưa có quyền truy cập. Người mới kích hoạt tài khoản do quản trị viên cấp theo BR-02.
