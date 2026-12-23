# Thiết kế kỹ thuật · Đợt 1

[Thứ tự đọc](README.md) · [BRD](BRD.md) · [Phạm vi phát hành](release-scope.md) · [Ứng dụng](product-architecture.md)

Tài liệu này ghi các lựa chọn kỹ thuật. Tài liệu không thêm yêu cầu nghiệp vụ, và BRD luôn được ưu tiên. Quyết định ở đây mang mã T và không tính vào số quyết định BR. Chưa có phần nào được xây dựng hoặc kiểm thử.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| T1-Q01 | Đợt 1 dùng công nghệ nào? | Đã chốt |
| T1-Q02 | Kiến trúc bảo vệ dữ liệu và quyền thế nào? | Đã chốt |
| T1-Q03 | Tổ chức dữ liệu cho bán hàng thế nào? | Đang thảo luận |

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

## T1-Q03 — Mô hình dữ liệu cho bán hàng · Đang thảo luận

Các phương án dưới đây là đề xuất và chưa được chốt.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| T1-Q03.1 | Dòng món trong đơn lưu gì? (BR-552, BR-650) | Chỉ liên kết đến món | Tên, size, tùy chọn, giá và phần giảm giá tại lúc thêm món, kèm liên kết đến món | Sao chép toàn bộ menu |
| T1-Q03.2 | Giữ các lần sửa đơn thế nào? (BR-674, BR-691) | Ghi đè lên đơn | Đơn hiện tại có số phiên bản, kèm lịch sử chỉ được thêm vào | Chỉ lưu danh sách sự kiện rồi dựng lại đơn |
| T1-Q03.3 | Ghi tiền thế nào? (BR-700, BR-704–BR-706) | Một số tiền đã trả trên đơn | Mỗi khoản thanh toán, hoàn tiền và sửa sai là một dòng riêng, liên kết với dòng trước. Không sửa hay xóa số tiền | Sổ kế toán kép đầy đủ |
| T1-Q03.4 | Tính số tiền phải có của ca thế nào? (BR-574, BR-586) | Một số dư thay đổi theo từng đơn | Tính từ các khoản của ca. Khi đóng ca, lưu số đếm và số phải có, còn đơn nhập bù tạo một lần tính mới | Thu ngân tự nhập |
| T1-Q03.5 | Lưu giá thế nào? (BR-545–BR-555) | Một giá trên món | Giá thương hiệu và giá riêng của chi nhánh là các dòng riêng, có người đề xuất, người duyệt và thời điểm áp dụng. Không sửa dòng cũ | Mỗi chi nhánh một bảng giá đầy đủ |
| T1-Q03.6 | Đánh số bản ghi và đơn thế nào? (BR-672) | Một số tăng dần cho tất cả | Mã nội bộ ngẫu nhiên sắp theo thời gian, mã đơn cố định cho người đọc và số trong ngày của từng chi nhánh | Chỉ dùng số trong ngày |
| T1-Q03.7 | Lưu thời gian thế nào? (BR-37, BR-556, BR-582) | Giờ địa phương | Thời điểm chính xác theo UTC, kèm ngày kinh doanh được tính một lần và lưu trên mỗi đơn, khoản thanh toán và khoản hoàn | Tính lại ngày kinh doanh cho mỗi báo cáo |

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
