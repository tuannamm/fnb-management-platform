# A.1 — Cấu trúc tổ chức và quyền sở hữu

## A1-Q01 — Tài khoản và doanh nghiệp (đã chốt)

### A1-Q01.1 — Một tài khoản có thể sở hữu và tham gia nhiều doanh nghiệp độc lập không?

**B. Có.** Mỗi doanh nghiệp có vai trò riêng cho từng người. Quyền ở doanh nghiệp này không tự động áp dụng cho doanh nghiệp khác.

### A1-Q01.2 — Ai tạo tài khoản trong doanh nghiệp?

Người dùng phía doanh nghiệp không tự đăng ký. Platform Admin chỉ tạo tài khoản quản trị viên doanh nghiệp (Organization Admin). Quản trị viên doanh nghiệp tạo tài khoản nhân viên trong doanh nghiệp mình.

Việc khởi tạo doanh nghiệp được quy định tại A1-Q02.3. Quan hệ giữa vai trò Organization Admin và Owner vẫn chưa chốt. Đăng ký thành viên của khách hàng là nghiệp vụ riêng.

### A1-Q01.3 — Một người có thể đồng thời là chủ doanh nghiệp này và nhân viên doanh nghiệp khác không?

**A. Có.** Hai vai trò độc lập trên cùng một tài khoản.

Ví dụ, Nam sở hữu Mây Coffee, đồng sở hữu Bếp Nhà với Minh và làm nhân viên tại Lá Tea. Nam dùng một tài khoản cho cả ba nơi. Quyền tại Bếp Nhà không cho phép Minh truy cập Mây Coffee. Tại Lá Tea, Nam chỉ có quyền nhân viên được giao.

## A1-Q02 — Tenant và Organization (đã chốt)

### A1-Q02.1 — Mỗi Tenant có bao nhiêu Organization?

**A.** Mỗi Tenant tương ứng đúng một Organization và ngược lại. Organization là phạm vi cô lập dữ liệu và có thể quản lý nhiều thương hiệu, chi nhánh.

### A1-Q02.2 — Có bắt buộc phải là công ty có tư cách pháp nhân để tạo Organization không?

**B. Không.** Hệ thống hỗ trợ cá nhân kinh doanh, hộ kinh doanh, công ty và các tổ chức kinh doanh khác.

### A1-Q02.3 — Khi khởi tạo có bắt buộc tạo thương hiệu và chi nhánh đầu tiên không?

**C.** Platform Admin có thể tạo Organization trống hoặc thiết lập sẵn thương hiệu và chi nhánh đầu tiên.

### A1-Q02.4 — Các Organization có chung chủ sở hữu có tự động chia sẻ dữ liệu không?

**B. Không.** Dữ liệu mặc định độc lập. Mọi chia sẻ phải được cấp quyền rõ ràng. Ví dụ, dù Mây Coffee và Bếp Nhà có chung chủ, nhân viên quán này không tự động được xem doanh thu quán kia.

## A1-Q03 — Doanh nghiệp và chủ thể pháp lý (đã chốt)

[Bảng thuật ngữ](../../glossary.md) · [BRD](../../BRD.md)

### A1-Q03.1 — Một Organization có thể quản lý bao nhiêu Legal Entity?

**B.** Một doanh nghiệp có thể quản lý nhiều chủ thể kinh doanh. Mỗi chi nhánh có tối đa một chủ thể chính tại một thời điểm.

### A1-Q03.2 — Có bắt buộc khai báo chủ thể khi khởi tạo doanh nghiệp không?

**B.** Có thể bỏ qua khi khởi tạo. Chỉ yêu cầu bổ sung thông tin còn thiếu khi thực hiện nghiệp vụ cần thông tin đó.

### A1-Q03.3 — Ai được tạo và quản lý hồ sơ chủ thể?

**B.** Chỉ Organization Admin của doanh nghiệp tương ứng được tạo và quản lý hồ sơ chủ thể. Riêng vai trò Platform Admin, Owner hoặc quyền xem báo cáo không cấp quyền này.

### A1-Q03.4 — Chi nhánh xác định chủ thể chính theo cấp nào?

**D.** Doanh nghiệp đặt mặc định. Thương hiệu có thể đặt ngoại lệ. Cấu hình riêng của chi nhánh được ghi đè theo quyền và có ưu tiên cao nhất. Chọn chủ thể đã có khác với sửa hồ sơ chủ thể.

### A1-Q03.5 — Chi nhánh đang hoạt động có được thay đổi chủ thể chính không?

**C.** Được thay đổi khi có phê duyệt, hỗ trợ hẹn thời điểm hiệu lực và giữ nguyên chủ thể trên giao dịch, hóa đơn lịch sử.

### A1-Q03.6 — Có phân quyền và báo cáo theo chủ thể không?

**B.** Hỗ trợ cả phân quyền và báo cáo theo chủ thể. Báo cáo chỉ hiển thị dữ liệu trong phạm vi người xem được cấp quyền.

### A1-Q03.7 — Hồ sơ, giấy phép và chứng từ được quản lý thế nào?

**C.** Quản lý tài liệu, thời hạn hiệu lực, lịch sử phiên bản và cảnh báo hết hạn theo từng chủ thể.
