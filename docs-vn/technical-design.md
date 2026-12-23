# Thiết kế kỹ thuật · Đợt 1

[Thứ tự đọc](README.md) · [BRD](BRD.md) · [Phạm vi phát hành](release-scope.md) · [Ứng dụng](product-architecture.md)

Tài liệu này ghi các lựa chọn kỹ thuật. Tài liệu không thêm yêu cầu nghiệp vụ, và BRD luôn được ưu tiên. Quyết định ở đây mang mã T và không tính vào số quyết định BR. Chưa có phần nào được xây dựng hoặc kiểm thử.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| T1-Q01 | Đợt 1 dùng công nghệ nào? | Đã chốt |
| T1-Q02 | Kiến trúc bảo vệ dữ liệu và quyền thế nào? | Đã chốt |
| T1-Q03 | Tổ chức dữ liệu cho bán hàng thế nào? | Đã chốt |
| T1-Q04 | Xây dựng đợt 1 thế nào? | Đã chốt |
| T1-Q05 | [Tổ chức mã nguồn thế nào?](code-structure.md) | Đã chốt |
| T1-Q06 | [Tổ chức cơ sở dữ liệu thế nào?](database-design.md) | Đã chốt |
| T1-Q07 | [Kiểm thử mã nguồn thế nào?](tests/README.md) | Đã chốt |

## Giả định

Chủ sản phẩm xây dựng sản phẩm chủ yếu cùng các agent AI. Các điểm dưới đây hiện chưa biết.

| Chưa biết | Giả định | Cần trước khi |
|---|---|---|
| Nơi đặt máy chủ | Tại Việt Nam | Có dữ liệu khách hàng thật |
| Chi phí | Thấp nhất mà vẫn đạt giới hạn mất 15 phút dữ liệu và khôi phục trong 4 giờ (BR-628–BR-629) | Chọn nhà cung cấp |
| Ngày dùng thử và quán đầu tiên | Chưa đặt ngày. Dùng thử khi đợt 1 qua hết kiểm tra | Có quán đồng ý |

## T1-Q01 — Công nghệ cho đợt 1 (đã chốt)

| Mã | Chủ đề | Quyết định |
|---|---|---|
| T1-Q01.1 | Ngôn ngữ và khung | Go với Gin cho máy chủ. React và TypeScript cho hai ứng dụng web (PA-Q02) |
| T1-Q01.2 | Cấu trúc máy chủ | Một monolith chia module, không dùng microservices |
| T1-Q01.3 | Cơ sở dữ liệu | Một PostgreSQL dùng chung. Cách ly doanh nghiệp ở cả mã nguồn lẫn cơ sở dữ liệu (BR-04) |
| T1-Q01.4 | Đăng nhập và MFA | Thư viện Go chuyên dụng cho băm mật khẩu, TOTP và passkey. Phiên lưu trong PostgreSQL. Luồng mời, kích hoạt và khôi phục được viết theo quy tắc BR và cần rà soát bảo mật riêng trước khi có người dùng thật |
| T1-Q01.5 | Nơi đặt máy chủ | Nhà cung cấp tại Việt Nam, đóng gói bằng Docker để chuyển được nơi khác. Tư vấn pháp lý xác nhận quy định về dữ liệu cá nhân. Chưa so sánh nhà cung cấp và giá |
| T1-Q01.6 | Mã nguồn | Cùng kho với tài liệu này |
| T1-Q01.7 | Truy vấn dữ liệu | File SQL với sqlc và pgx |
| T1-Q01.8 | Mô tả API | Một file OpenAPI, sinh mã cho Go và TypeScript |
| T1-Q01.9 | Việc chạy nền | River trên PostgreSQL. Việc như gửi hóa đơn được lưu trong cùng giao dịch với khoản thanh toán |
| T1-Q01.10 | Tăng tải | Lộ trình và bài thử tải bên dưới |

### Quy ước được kiểm tra tự động

- Mỗi module có ba lớp cố định: nhận yêu cầu, nghiệp vụ và dữ liệu. Module sở hữu bảng của mình, module khác dùng hàm công khai và không đọc bảng.
- Phụ thuộc giữa các module theo hướng đã khai báo. Thanh toán được gọi đơn hàng, còn đơn hàng không gọi thanh toán.
- Mỗi đường API khai báo quyền cần có. Đường thiếu khai báo làm kiểm thử báo lỗi.
- Tiền được lưu bằng số nguyên đồng, không dùng số thập phân.
- Mỗi kiểm thử nghiệp vụ ghi mã BR mà nó kiểm tra.
- Việc gọi dịch vụ bên ngoài chạy nền và không làm chậm việc bán.

### Lộ trình tăng tải

| Bước | Dấu hiệu | Việc cần làm |
|---|---|---|
| 1 | Khởi đầu | Một máy chủ ứng dụng và một PostgreSQL |
| 2 | Máy chủ ứng dụng gần hết CPU, hoặc một máy hỏng không được làm dừng việc bán | Hai hoặc ba bản sau bộ cân bằng tải |
| 3 | Truy vấn chậm dần | Tối ưu chỉ mục và SQL, sau đó tăng cấu hình máy cơ sở dữ liệu |
| 4 | Báo cáo làm chậm việc bán | Bản sao chỉ đọc cho báo cáo |
| 5 | Bảng đơn hàng quá lớn | Chia bảng theo thời gian |
| 6 | Một phần vẫn làm chậm việc bán | Tách phần đó thành dịch vụ |

Bốn quy tắc áp dụng từ ngày đầu: máy chủ không giữ trạng thái riêng, mọi bảng nghiệp vụ và chỉ mục bắt đầu bằng mã doanh nghiệp, máy chủ chủ động báo thay đổi cho danh sách pha chế (BR-695), và danh sách luôn chia trang còn báo cáo luôn giới hạn khoảng thời gian.

Trước khi mở ra nhiều quán, hệ thống phải qua bài thử tải với 3.000 người dùng giả lập cùng lúc. 95% yêu cầu được trả lời trong 0,5 giây, và không đơn nào bị mất hoặc trùng.

## T1-Q02 — Bảo vệ dữ liệu và quyền (đã chốt)

### T1-Q02.1 — Cách ly giữa các doanh nghiệp (BR-04)

Mọi bảng nghiệp vụ có mã doanh nghiệp. Mỗi giao dịch khai báo doanh nghiệp trước truy vấn đầu tiên, và phân quyền theo dòng của PostgreSQL chặn dòng của doanh nghiệp khác. Khi chưa khai báo doanh nghiệp, truy vấn không trả về gì. Tài khoản của ứng dụng không sở hữu bảng và không được bỏ qua các quy tắc này. Tài khoản cá nhân và phiên đăng nhập thuộc nền tảng và có quy tắc riêng, vì một người có thể làm cho nhiều doanh nghiệp. Nhân sự nền tảng dùng kết nối riêng với quyền riêng (BR-534–BR-536).

Kiểm tra: kiểm thử tự động tìm cách đọc và sửa dữ liệu của doanh nghiệp khác qua mọi đường API và trực tiếp trong cơ sở dữ liệu.

### T1-Q02.2 — Kiểm tra quyền (BR-471–BR-472)

Một bộ kiểm tra chung chạy trước mọi đường API. Bộ này đọc phiên, vai trò, phạm vi và tùy chọn từ cơ sở dữ liệu ở mỗi yêu cầu, nên quyền bị thu hồi hết tác dụng ngay ở yêu cầu kế tiếp. Sau đó truy vấn chỉ trả về dòng trong phạm vi, trước khi đếm hoặc tính tổng (BR-488). Giao diện ẩn chức năng không có quyền, nhưng chỉ máy chủ quyết định.

### T1-Q02.3 — Mã hóa thông tin người dùng (BR-427, BR-510)

Mã hóa ổ đĩa và mã hóa từng trường cá nhân trước khi lưu. Khóa nằm ngoài cơ sở dữ liệu và bản sao lưu. Mỗi giá trị ghi phiên bản khóa đã dùng, để đổi khóa mà không phải dừng hệ thống. Số điện thoại, email và tên đăng nhập có thêm dấu vân tay tạo bằng khóa để đăng nhập, tra chính xác và phát hiện trùng. Khi tìm theo một phần tên, máy chủ chỉ giải mã danh sách nhân viên của một doanh nghiệp.

Mất khóa là mất dữ liệu cá nhân. Phải có bản dự phòng của khóa cất riêng, với ít nhất hai người truy cập được, trước khi lưu dữ liệu khách hàng thật.

### T1-Q02.4 — Nhật ký (BR-515, BR-613–BR-617)

Lưu dòng nhật ký trong cùng giao dịch với thay đổi, để không có cái này mà thiếu cái kia. Lần thử bị từ chối được lưu riêng. Tài khoản của ứng dụng chỉ thêm và đọc được. Một tài khoản khác, chỉ dùng cho việc xóa theo lịch, xóa các dòng đã hết hạn lưu (BR-609, BR-616).

### T1-Q02.5 — Gửi trùng (BR-462, BR-676)

Ứng dụng tạo một mã cho mỗi thao tác và giữ nguyên mã đó khi gửi lại. Cơ sở dữ liệu giữ mã này là duy nhất trong doanh nghiệp và lưu cùng kết quả trong một giao dịch. Lần gửi lại nhận kết quả đầu tiên. Cùng mã nhưng khác nội dung thì bị từ chối.

### T1-Q02.6 — Sao lưu (BR-608, BR-628–BR-630)

Sao chép liên tục các thay đổi của cơ sở dữ liệu và mỗi ngày tạo một bản đầy đủ. Mã hóa các bản sao và lưu ở nhà cung cấp khác hoặc địa điểm khác, với quyền truy cập riêng. Xóa sau 30 ngày. Mỗi 90 ngày khôi phục thử một bản, áp dụng lại các lần xóa sau đó, rồi ghi thời gian thực hiện và dữ liệu lấy lại được. Cảnh báo khi thay đổi được sao chép gần nhất đã cũ hơn 5 phút.

## T1-Q03 — Mô hình dữ liệu cho bán hàng (đã chốt)

### T1-Q03.1 — Dòng món (BR-552, BR-650, BR-675)

Dòng món lưu tên món, size, tùy chọn đã chọn, giá và phần giảm giá của dòng tại lúc thêm, kèm liên kết đến món, size và tùy chọn để làm báo cáo. Đổi tên hoặc giá về sau không làm đổi dòng món. Dòng món không lưu giá vốn.

### T1-Q03.2 — Sửa đơn (BR-671, BR-674, BR-691)

Bảng đơn giữ đơn hiện tại với số phiên bản tăng sau mỗi lần sửa. Một lịch sử riêng nhận một dòng cho mỗi lần sửa, gồm người, thời gian, lý do và người duyệt, và các dòng này không bị sửa. Lần sửa hoặc thanh toán nêu phiên bản mà người đó đã thấy, và máy chủ từ chối khi đã có phiên bản mới hơn.

### T1-Q03.3 — Tiền (BR-700, BR-704–BR-706, BR-728)

Mỗi khoản thanh toán, phần thanh toán, khoản hoàn và khoản sửa sai là một dòng riêng với số tiền nguyên dương và loại. Khoản hoàn hoặc sửa sai liên kết với dòng trước. Không sửa hay xóa dòng nào. Trạng thái của đơn, như đã hoàn một phần, được tính từ các dòng này. Đây không phải sổ kế toán. Sổ sách chính thức vẫn làm bằng phần mềm kế toán qua file CSV (BR-727).

### T1-Q03.4 — Tiền trong ca (BR-574, BR-577, BR-586)

Tính số tiền phải có từ tiền đầu ca, tiền mặt thu được, tiền mặt hoàn lại và tiền ra vào trong ca. Khi đóng ca, lưu số đếm, số phải có và chênh lệch. Đơn nhập bù hoặc việc sửa phương thức thanh toán thêm một lần tính mới và giữ lần trước, và chênh lệch được xem xét lại.

### T1-Q03.5 — Giá (BR-545–BR-555, BR-647)

Giá thương hiệu và giá riêng của chi nhánh là các dòng riêng cho từng size hoặc tùy chọn, kèm người đề xuất, người duyệt, trạng thái và thời điểm áp dụng. Dòng đã duyệt không bị sửa. Giá mới kết thúc dòng trước, và bỏ giá riêng thì chi nhánh quay về giá thương hiệu. Người duyệt thấy khi giá hiện tại đã đổi so với lúc đề xuất (BR-554).

### T1-Q03.6 — Mã định danh (BR-639, BR-672)

Mỗi dòng có mã nội bộ ngẫu nhiên sắp theo thời gian (UUID phiên bản 7). Người dùng thấy mã đơn cố định, duy nhất trong doanh nghiệp, và số ngắn trong ngày. Số trong ngày do một bộ đếm riêng của mỗi chi nhánh và ngày kinh doanh cấp, trong cùng giao dịch tạo đơn, nên hai đơn không bao giờ trùng số.

### T1-Q03.7 — Thời gian (BR-37, BR-556, BR-582)

Lưu thời điểm chính xác theo UTC. Lưu ngày kinh doanh dưới dạng ngày trên mỗi đơn, khoản thanh toán, khoản hoàn và ca, được tính một lần theo giờ chốt đang áp dụng. Đơn nhập bù lưu cả thời điểm thực tế và thời điểm nhập. Báo cáo đọc ngày kinh doanh đã lưu và không tính lại.

```text
Món ── Size ── Giá (thương hiệu hoặc chi nhánh)
  │
  └─ Nhóm tùy chọn ── Tùy chọn

Bàn ── Đơn ── Dòng món ── Tùy chọn đã chọn
        │
        ├── Lịch sử đơn
        ├── Thanh toán ── Phần thanh toán (tiền mặt, chuyển khoản) ── Hoàn tiền
        │                      │
        │                     Ca ── Tiền ra vào, số đếm
        └── Hóa đơn điện tử
```

## T1-Q04 — Xây dựng đợt 1 (đã chốt)

| Mã | Chủ đề | Quyết định |
|---|---|---|
| T1-Q04.1 | Thứ tự làm | Mười phần theo thứ tự bên dưới. Mỗi phần chạy được từ màn hình đến cơ sở dữ liệu |
| T1-Q04.2 | Khi nào xong | Mỗi BR của phần đó có kiểm thử tự động, kiểm thử cách ly và phân quyền đạt, màn hình dùng được ở 390, 1024 và 1440 px, và chủ sản phẩm đã bấm thử và đồng ý |
| T1-Q04.3 | Các agent | Một agent điều phối chia phần thành việc nhỏ. Mỗi việc có nhánh riêng, và một agent khác rà soát trước khi gộp. Tối đa ba việc chạy cùng lúc |
| T1-Q04.4 | Màn hình | Chủ sản phẩm duyệt mockup trước mỗi phần có màn hình mới. Bắt đầu từ mockup Platform và bán hàng đã có. Phần 0 không cần mockup |
| T1-Q04.5 | Hóa đơn điện tử (BR-707–BR-712) | Làm cuối trong các chức năng, có ranh giới rõ. Câu hỏi cho tư vấn thuế và nhà cung cấp được gửi trước khi làm đến phần 8, càng sớm càng tốt |
| T1-Q04.6 | Yêu cầu chi tiết | SRS phần chung trước, sau đó mỗi phần xây dựng một SRS, được duyệt trước khi viết mã phần đó. Các BR của phần đó được dọn cùng lúc ([SRS](srs/00-common.md)) |
| T1-Q04.7 | Kiểm thử trước | TDD cho mọi mã nguồn. Test case của một phần được viết cùng SRS, và kiểm thử phải có trước và thất bại trước khi viết mã (T1-Q07) |

Một phần chỉ bắt đầu khi chủ sản phẩm đã nghiệm thu các phần mà nó cần. Việc xây dựng chỉ dùng dữ liệu giả. Dữ liệu khách hàng thật phải chờ phần 9 và các điều kiện phát hành trong [BRD](BRD.md).

| Phần | Nội dung | Thử được gì sau đó |
|---|---|---|
| 0 | Kho mã, kiểm tra tự động, cơ sở dữ liệu có cách ly, kiểm tra quyền, nhật ký, khung của hai ứng dụng | Ứng dụng trống chạy được và mọi kiểm tra đạt |
| 1a | Nhân sự nền tảng, doanh nghiệp, quản trị viên đầu tiên, đăng nhập, MFA, khôi phục | Platform Admin tạo quán và quản trị viên của quán đăng nhập được |
| 1b | Thành viên, hồ sơ nhân viên, lời mời nhân viên, vai trò, tùy chọn | Quản trị viên mời nhân viên kèm vai trò |
| 2 | Thương hiệu, chi nhánh, giờ mở cửa, bàn, danh sách thiết lập | Chi nhánh đi từ bản nháp đến hoạt động |
| 3 | Món, size, tùy chọn, giá có duyệt | Menu với giá đã duyệt |
| 4 | Đơn hàng và danh sách pha chế | Nhân viên ghi món tại bàn và bếp đánh dấu xong |
| 5 | Ca, thanh toán, mã QR, biên nhận | Thu ngân mở ca, thu tiền và đóng ca |
| 6 | Hủy món, giảm giá, hoàn tiền, chênh lệch ca, đơn nhập bù, thông báo | Quản lý duyệt từ danh sách thông báo |
| 7 | Báo cáo ngày, theo món và theo lý do, tổng kết ngày | Chủ quán xem số liệu trong ngày |
| 8 | Chủ thể pháp lý, thiết lập thuế, hóa đơn điện tử | Đơn đã trả tạo một hóa đơn |
| 9 | Sao lưu, khôi phục thử, rà soát bảo mật, thử tải, phân công sự cố | Hệ thống sẵn sàng cho quán thật |
