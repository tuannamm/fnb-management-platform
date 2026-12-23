# Thiết kế kỹ thuật · Đợt 1

[Thứ tự đọc](README.md) · [BRD](BRD.md) · [Phạm vi phát hành](release-scope.md) · [Ứng dụng](product-architecture.md)

Tài liệu này ghi các lựa chọn kỹ thuật. Tài liệu không thêm yêu cầu nghiệp vụ, và BRD luôn được ưu tiên. Quyết định ở đây mang mã T và không tính vào số quyết định BR. Chưa có phần nào được xây dựng hoặc kiểm thử.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| T1-Q01 | Đợt 1 dùng công nghệ nào? | Đã chốt |
| T1-Q02 | Kiến trúc bảo vệ dữ liệu và quyền thế nào? | Đang thảo luận |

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

## T1-Q02 — Bảo vệ dữ liệu và quyền · Đang thảo luận

Các phương án dưới đây là đề xuất và chưa được chốt.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| T1-Q02.1 | Cách ly các doanh nghiệp thế nào? (BR-04) | Chỉ lọc trong mã nguồn | Mỗi giao dịch khai báo doanh nghiệp, và phân quyền theo dòng của PostgreSQL chặn các dòng khác. Tài khoản của ứng dụng không bỏ qua được. Nhân sự nền tảng dùng kết nối riêng | Mỗi doanh nghiệp một schema |
| T1-Q02.2 | Kiểm tra quyền ở đâu? (BR-471–BR-472) | Trong từng hàm | Một bộ kiểm tra chung đọc vai trò và phạm vi hiện tại từ cơ sở dữ liệu ở mỗi yêu cầu, sau đó truy vấn chỉ trả về dòng trong phạm vi | Lưu quyền trong mã đăng nhập |
| T1-Q02.3 | Mã hóa thông tin người dùng thế nào? (BR-427) | Chỉ mã hóa ổ đĩa | Mã hóa ổ đĩa và mã hóa từng trường cá nhân. Khóa nằm ngoài cơ sở dữ liệu và bản sao lưu. Số điện thoại, email và tên đăng nhập có dấu vân tay tạo bằng khóa để tra chính xác | Mã hóa mọi trường ở mọi bảng |
| T1-Q02.4 | Bảo vệ nhật ký thế nào? (BR-614–BR-615) | Bảng nhật ký thông thường | Ghi nhật ký trong cùng giao dịch với thay đổi. Tài khoản của ứng dụng chỉ thêm và đọc được. Một tài khoản riêng xóa khi hết hạn lưu | Dịch vụ nhật ký riêng |
| T1-Q02.5 | Xử lý việc gửi trùng thế nào? (BR-462, BR-676) | Khóa nút bấm | Ứng dụng gửi một mã cho mỗi thao tác. Cơ sở dữ liệu giữ mã đó là duy nhất và trả lại kết quả đầu tiên | So nội dung các yêu cầu gần đây |
| T1-Q02.6 | Sao lưu thế nào? (BR-608, BR-628–BR-630) | Mỗi đêm một bản | Sao chép liên tục các thay đổi của cơ sở dữ liệu và mỗi ngày một bản đầy đủ, được mã hóa tại nhà cung cấp hoặc địa điểm khác, giữ 30 ngày và khôi phục thử mỗi 90 ngày | Chỉ một máy dự phòng |
