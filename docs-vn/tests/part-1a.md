# Test case · Phần 1a · Tài khoản và đăng nhập

[Cách kiểm thử](README.md) · [Bảng đối chiếu yêu cầu](../srs/traceability.md) · [SRS phần 1a](../srs/01a-accounts-and-sign-in.md)

**Trạng thái: bản nháp chờ chủ sản phẩm duyệt.** Chưa viết hoặc chạy kiểm thử nào.

107 test case bao phủ đủ 103 quy tắc của phần này.

## Nhân sự nền tảng · SRS-1a.1–1a.2

| Test | Quy tắc | Mức | Cho trước | Khi | Thì |
|---|---|---|---|---|---|
| TC-1a.01 | BR-272, BR-382 | API | Một phiên nghiệp vụ đang mở | Gọi một đường API của nền tảng | Bị từ chối và không trả về dữ liệu doanh nghiệp nào |
| TC-1a.02 | BR-445, BR-446 | API | Tài khoản nền tảng chưa có passkey | Đăng nhập bằng mật khẩu và mã TOTP | Bị từ chối |
| TC-1a.03 | BR-446 | Trình duyệt | Tài khoản nền tảng đã có passkey | Người dùng xác nhận bằng passkey | Danh sách doanh nghiệp mở ra |
| TC-1a.04 | BR-620, BR-621 | API | Một người giữ cả ba vai trò nền tảng | Người đó đề xuất một vai trò rồi tự duyệt | Việc duyệt bị từ chối |
| TC-1a.05 | BR-621 | API | Một yêu cầu cấp vai trò đang chờ | Một Người duyệt khác duyệt | Quyền có hiệu lực khi được duyệt và nhật ký ghi cả hai tên |
| TC-1a.06 | BR-621 | API | Một vai trò nền tảng bị gỡ | Người đó gửi yêu cầu kế tiếp | Bị từ chối, và mọi phiên nền tảng đã kết thúc |
| TC-1a.07 | BR-621 | Cơ sở dữ liệu | Đã có hai tài khoản nền tảng | Chạy lại lệnh triển khai | Lệnh dừng mà không tạo tài khoản |
| TC-1a.08 | BR-534 | API | Mây Coffee có chi nhánh và doanh số | Platform Admin mở doanh nghiệp này | Trả về tên, trạng thái, liên hệ và số lượng, không có trường doanh thu |

## Tạo doanh nghiệp · SRS-1a.3

| Test | Quy tắc | Mức | Cho trước | Khi | Thì |
|---|---|---|---|---|---|
| TC-1a.09 | BR-05, BR-06 | API | Chỉ nhập các trường bắt buộc | Tạo một hộ kinh doanh | Chưa có thương hiệu và chi nhánh nào |
| TC-1a.10 | BR-06 | API | Đã nhập tên thương hiệu và chi nhánh đầu tiên | Tạo doanh nghiệp | Có một thương hiệu và một chi nhánh bản nháp |
| TC-1a.11 | BR-06 | API | Chỉ nhập tên thương hiệu | Gửi biểu mẫu | Bị từ chối và không tạo gì |
| TC-1a.12 | BR-02, BR-310, BR-465 | API | Doanh nghiệp mới có một quản trị viên | Platform Admin tìm cách tạo thu ngân | Bị từ chối |
| TC-1a.13 | BR-316, BR-815 | API | Quản trị viên có số điện thoại nhưng không có email | Gửi biểu mẫu | Bị từ chối tại ô email |
| TC-1a.14 | BR-526, BR-815 | API | Đã nhập đầu mối chủ sở hữu | Tạo doanh nghiệp | Đầu mối không có quyền truy cập và hiện là chưa được kiểm tra |
| TC-1a.15 | BR-254, BR-815 | API | Email được mời thuộc một tài khoản đang hoạt động | Tạo doanh nghiệp | Câu trả lời giống như với email chưa ai dùng |
| TC-1a.16 | BR-318, BR-255 | API | "lan.mc" đã có ở doanh nghiệp khác | Cấp lại tên này | Bị từ chối, có thông báo tại ô tên đăng nhập |
| TC-1a.17 | BR-386 | Đơn vị | Các tên "0912345678", "ha@moc", "1lan", "lan" và "Lan.mc" | Kiểm tra từng tên | Tất cả bị từ chối, còn "lan.mc" được chấp nhận |

## Kích hoạt · SRS-1a.4–1a.5

| Test | Quy tắc | Mức | Cho trước | Khi | Thì |
|---|---|---|---|---|---|
| TC-1a.18 | BR-320, BR-322, BR-634 | API | Lời mời làm quản trị viên đã gửi 23 giờ 59 phút | Mở liên kết | Mở được |
| TC-1a.19 | BR-322, BR-634 | API | Chính lời mời đó đã được 24 giờ 1 phút | Mở liên kết | Bị từ chối với thông báo chung về liên kết |
| TC-1a.20 | BR-634 | Đơn vị | Một lời mời có cả vai trò thường và vai trò nhạy cảm | Tính thời hạn | 24 giờ |
| TC-1a.21 | BR-323 | API | Lời mời được gửi lại | Mở liên kết đầu tiên | Bị từ chối, còn liên kết thứ hai dùng được |
| TC-1a.22 | BR-323 | API | Lời mời đã được gửi lại 5 lần trong 24 giờ | Gửi lại lần thứ sáu | Bị từ chối kèm thời điểm được thử lại |
| TC-1a.23 | BR-324 | API | Lời mời đã bị thu hồi | Mở liên kết sau đó một giây | Bị từ chối |
| TC-1a.24 | BR-326, BR-815 | API | Người khác đã dùng liên kết của Lan | Lan mở liên kết | Bị từ chối kèm lời khuyên hỏi người mời, và người mời thấy tên cùng thời điểm chấp nhận |
| TC-1a.25 | BR-326 | API | Hai người cùng mở một liên kết | Cả hai cùng hoàn tất | Một tài khoản được kích hoạt, người kia bị từ chối |
| TC-1a.26 | BR-252, BR-317 | API | Ô số điện thoại để trống | Hoàn tất kích hoạt | Bị từ chối tại ô số điện thoại |
| TC-1a.27 | BR-328, BR-815 | API | Đã nhập số điện thoại và email | Hoàn tất kích hoạt | Tài khoản hoạt động mà không cần mã, và cả hai hiện là chưa xác minh |
| TC-1a.28 | BR-279, BR-282, BR-281 | API | Chỉ nhập các ô bắt buộc của hồ sơ | Hoàn tất kích hoạt | "Nguyễn Thu Hà" và "Hà" được lưu đúng như đã nhập |
| TC-1a.29 | BR-327, BR-434 | API | Đã hoàn tất kích hoạt | Tìm trong câu trả lời, nhật ký và tin gửi đi | Không nơi nào có mật khẩu |
| TC-1a.30 | BR-330 | API | Người dùng dừng lại sau bước đặt mật khẩu | Thử đăng nhập | Bị từ chối, và liên kết còn hạn cho làm tiếp về sau |
| TC-1a.31 | BR-330, BR-444 | Trình duyệt | Vai trò là Organization Admin | Người dùng bỏ qua MFA | Không hoàn tất kích hoạt được |
| TC-1a.32 | BR-331, BR-335, BR-01 | API | Hà đã có tài khoản tại Mây Coffee | Hà đăng nhập và chấp nhận Lá Tea | Một tài khoản có hai quan hệ thành viên và mật khẩu không đổi |
| TC-1a.33 | BR-331 | API | Nam đang đăng nhập | Nam chấp nhận lời mời gửi cho Hà | Bị từ chối, có lựa chọn báo sai người nhận |
| TC-1a.34 | BR-336, BR-337 | API | Một lời mời hết hạn | Quản trị viên mở danh sách | Trạng thái là hết hạn và tài khoản ở nơi khác vẫn hoạt động |
| TC-1a.35 | BR-336 | API | Dịch vụ email từ chối một thư | Quản trị viên mở danh sách | Lời mời cho biết gửi không thành công |
| TC-1a.36 | BR-245, BR-254, BR-815 | API | Hà có một tài khoản đang hoạt động | Kích hoạt tài khoản thứ hai cùng email | Bị từ chối kèm yêu cầu đăng nhập bằng tài khoản có sẵn |

## Đăng nhập · SRS-1a.6

| Test | Quy tắc | Mức | Cho trước | Khi | Thì |
|---|---|---|---|---|---|
| TC-1a.37 | BR-251, BR-385, BR-815 | API | Tài khoản "ha.nguyen" có email và số điện thoại | Đăng nhập bằng "Ha.Nguyen", email và số điện thoại | Cách đầu được, hai cách sau nhận thông báo chung |
| TC-1a.38 | BR-329, BR-815 | API | Email của Hà đã được đổi | Bắt đầu khôi phục bằng tên đăng nhập | Mã chỉ được gửi đến email mới |
| TC-1a.39 | BR-287, BR-384, BR-815 | Cơ sở dữ liệu | Đã lưu số điện thoại và email | Đọc các liên hệ | Không liên hệ nào được đánh dấu đã xác minh hay được dùng để đăng nhập |
| TC-1a.40 | BR-421 | API | Một tên không tồn tại và một mật khẩu sai | Thử mỗi trường hợp 50 lần | Thông báo giống nhau và thời gian trung bình lệch dưới 50 ms |
| TC-1a.41 | BR-422 | API | Mật khẩu đã sai 5 lần | Gửi ngay mật khẩu đúng | Bị từ chối và phải chờ 1 phút, sau đó đăng nhập được |
| TC-1a.42 | BR-422 | Đơn vị | Tiếp tục nhập sai | Tính thời gian chờ | 1, 2, 4, 8, 15 và 15 phút |
| TC-1a.43 | BR-422 | API | Tài khoản đang phải chờ | Bắt đầu khôi phục qua email | Khôi phục được |
| TC-1a.44 | BR-423 | API | Hà đăng nhập trên thiết bị mới | Đăng nhập thành công | Một thông báo đến email đã khai báo |
| TC-1a.45 | BR-433 | Trình duyệt | Mật khẩu đã được dán và cho hiện | Rời trang rồi mở lại | Ô mật khẩu trống và ở dạng ẩn |
| TC-1a.46 | BR-378, BR-379, BR-383 | Trình duyệt | Đang mở địa chỉ của ứng dụng doanh nghiệp | Xem trang đăng nhập | Có một biểu mẫu, không có nhà cung cấp ngoài, liên kết email hay PIN |
| TC-1a.47 | BR-398 | Trình duyệt | Đã mở liên kết đến một trang trước khi đăng nhập | Đăng nhập thành công | Trang đó mở ra nếu có quyền, nếu không thì hiện thông báo |
| TC-1a.48 | BR-426, BR-455, BR-463 | API | Đăng nhập sai rồi đăng nhập đúng | Đọc nhật ký | Có cả hai lần, không có mật khẩu hay mã |
| TC-1a.49 | BR-273, BR-274 | API | Hai người lần lượt dùng một máy tính bảng | Mỗi người thực hiện một thao tác | Nhật ký ghi đúng người ở từng lần |
| TC-1a.50 | BR-270, BR-272 | API | Một khách gọi địa chỉ đăng ký | Yêu cầu đến máy chủ | Trả lời `not_found`, vì không có chức năng này |

## MFA · SRS-1a.7

| Test | Quy tắc | Mức | Cho trước | Khi | Thì |
|---|---|---|---|---|---|
| TC-1a.51 | BR-444, BR-520 | API | Lan vừa được cấp một tùy chọn nhạy cảm | Yêu cầu kế tiếp đến | Phải thiết lập trước khi vào chức năng được bảo vệ |
| TC-1a.52 | BR-445 | API | Đã bắt đầu thiết lập | Nhập sai mã | MFA vẫn chưa bật |
| TC-1a.53 | BR-445 | API | Một mã TOTP đã dùng | Dùng lại mã đó khi còn hiệu lực | Bị từ chối |
| TC-1a.54 | BR-452 | API | Có một bộ 10 mã khôi phục | Dùng một mã hai lần | Lần đầu được, lần sau bị từ chối |
| TC-1a.55 | BR-452 | API | Đã tạo bộ mã mới | Dùng một mã chưa dùng của bộ cũ | Bị từ chối |
| TC-1a.56 | BR-452, BR-455 | Cơ sở dữ liệu | Đã tạo mã khôi phục | Đọc cơ sở dữ liệu | Chỉ lưu giá trị một chiều |
| TC-1a.57 | BR-451 | Trình duyệt | Mất ứng dụng TOTP | Dùng một mã khôi phục | Người dùng đăng nhập được và biết còn bao nhiêu mã |
| TC-1a.58 | BR-453 | API | Lan là quản trị viên | Lan tìm cách gỡ MFA của Hà | Không có đường API nào cho việc này, và lời gọi bị từ chối |
| TC-1a.59 | BR-454 | API | Hà thay ứng dụng TOTP | Thay đổi được lưu | Ứng dụng cũ ngừng hoạt động và có thông báo gửi đi |
| TC-1a.60 | BR-444 | API | Vai trò yêu cầu MFA | Người dùng gỡ MFA | Bị từ chối, còn thay MFA thì được |

## Doanh nghiệp và phiên · SRS-1a.8, 1a.10

| Test | Quy tắc | Mức | Cho trước | Khi | Thì |
|---|---|---|---|---|---|
| TC-1a.61 | BR-395 | Trình duyệt | Nam thuộc một doanh nghiệp | Nam đăng nhập | Doanh nghiệp mở ra mà không phải chọn |
| TC-1a.62 | BR-380, BR-396 | Trình duyệt | Lần trước Hà dùng Lá Tea | Hà đăng nhập | Lá Tea mở ra và có thể chọn Mây Coffee |
| TC-1a.63 | BR-397 | API | Quan hệ thành viên cuối cùng của Hà đã kết thúc | Hà đăng nhập | Hồ sơ và bảo mật dùng được, mọi đường API nghiệp vụ bị từ chối |
| TC-1a.64 | BR-399 | Trình duyệt | Hà mở liên kết đến khu vực không có quyền | Trang được tải | Hiện thông báo kèm lối đến khu vực được phép |
| TC-1a.65 | BR-457 | API | Đang sửa dở một nội dung tại Mây Coffee | Phiên chuyển sang Lá Tea rồi nội dung được gửi | Bị từ chối và không doanh nghiệp nào thay đổi |
| TC-1a.66 | BR-457 | Trình duyệt | Một tab có nội dung chưa lưu | Tab khác chuyển doanh nghiệp | Tab đầu cảnh báo và phải tải lại |
| TC-1a.67 | BR-456 | API | Hà đang đăng nhập trên laptop | Hà đăng nhập trên điện thoại | Cả hai phiên đều dùng được |
| TC-1a.68 | BR-458 | Đơn vị | Quản trị viên ngừng thao tác đã 14:59, 15:00 và 15:01 phút | Kiểm tra phiên | Còn mở, đã hết, đã hết |
| TC-1a.69 | BR-458, BR-813 | Đơn vị | Một người chỉ có các tùy chọn duyệt tại chi nhánh | Tính giới hạn | 30 phút và 12 giờ |
| TC-1a.70 | BR-458, BR-813 | Đơn vị | Người đó có thêm vai trò Accountant | Tính giới hạn | 15 phút và 8 giờ |
| TC-1a.71 | BR-458 | API | Suốt 31 phút chỉ có việc tự cập nhật | Lần tự cập nhật kế tiếp đến | Phiên đã kết thúc |
| TC-1a.72 | BR-458 | API | Một phiên được dùng liên tục | Vượt tổng thời gian | Phiên kết thúc |
| TC-1a.73 | BR-459 | Trình duyệt | Còn 2 phút | Người dùng chọn "Ở lại" | Giới hạn không thao tác tính lại, tổng thời gian giữ nguyên |
| TC-1a.74 | BR-459 | Trình duyệt | Phiên hết hạn khi màn hình đang có nội dung nhập dở | Người khác đăng nhập | Nội dung đó không còn |
| TC-1a.75 | BR-460 | API | Có hai phiên đang mở | Dùng "Đăng xuất" rồi "Đăng xuất mọi nơi" | Đầu tiên một phiên kết thúc, sau đó là tất cả |
| TC-1a.76 | BR-461 | API | Quan hệ thành viên tại Mây Coffee kết thúc | Các yêu cầu kế tiếp đến | Mây Coffee bị từ chối và Lá Tea vẫn dùng được |
| TC-1a.77 | BR-513 | API | Nam đã đăng nhập 9 giờ với vai trò nhân viên | Nam mở chức năng quản trị | Phải đăng nhập lại |

## Xác minh riêng · SRS-1a.9

| Test | Quy tắc | Mức | Cho trước | Khi | Thì |
|---|---|---|---|---|---|
| TC-1a.78 | BR-511 | API | Một lần xuất dữ liệu được xác minh lúc 09:00 | Xuất tiếp lúc 09:04:59 và 09:05:01 | Lần đầu được, lần sau cần mã mới |
| TC-1a.79 | BR-511 | API | Đã xác minh cho CN01 | Dùng cho CN02 | Bị từ chối |
| TC-1a.80 | BR-512 | API | Đã xác minh việc bổ nhiệm Nam | Yêu cầu lại ghi tên Hà | Bị từ chối |
| TC-1a.81 | BR-514 | API | Một quyền bị thu hồi giữa lúc nhập mã và lúc thực hiện | Thao tác được chạy | Bị từ chối và không lưu gì |
| TC-1a.82 | BR-424, BR-450 | API | Danh sách cố định các thao tác cần xác minh | Gọi từng thao tác khi chưa xác minh | Mỗi thao tác trả lời `verify_again` |
| TC-1a.83 | BR-449 | API | Phiên chưa có MFA | Mở trang quản lý vai trò | Phải xác minh trước |
| TC-1a.84 | BR-813 | API | Lan đăng nhập bằng MFA lúc 07:00 | Lan duyệt 20 lần hủy món đến trưa | Không phải nhập thêm mã nào |

## Mật khẩu và khôi phục · SRS-1a.11, 1a.13

| Test | Quy tắc | Mức | Cho trước | Khi | Thì |
|---|---|---|---|---|---|
| TC-1a.85 | BR-430 | Đơn vị | Mật khẩu 14, 15, 128 và 129 ký tự khi không có MFA | Kiểm tra từng mật khẩu | Từ chối, chấp nhận, chấp nhận, từ chối |
| TC-1a.86 | BR-430 | Đơn vị | Mật khẩu 8 ký tự | Kiểm tra khi có và không có MFA | Chấp nhận và từ chối |
| TC-1a.87 | BR-431 | Đơn vị | "123456789012345" và "ba con meo uong tra" | Kiểm tra từng mật khẩu | Từ chối và chấp nhận |
| TC-1a.88 | BR-432 | API | Một mật khẩu bị đánh dấu là đã lộ | Người dùng đăng nhập | Phải đặt mật khẩu mới trước khi làm việc khác |
| TC-1a.89 | BR-435 | API | Có hai phiên đang mở | Đổi mật khẩu và chọn kết thúc các phiên khác | Chỉ còn phiên hiện tại |
| TC-1a.90 | BR-435 | API | Có hai phiên đang mở | Đặt lại mật khẩu đã quên | Cả hai phiên kết thúc |
| TC-1a.91 | BR-421 | API | Một tên không tồn tại và một tên có thật | Bắt đầu khôi phục cho từng tên | Câu trả lời giống nhau và chỉ một email được gửi |
| TC-1a.92 | BR-434 | API | Lan bắt đầu việc đặt lại cho Hà | Đọc câu trả lời và nhật ký | Cả hai không có mã, và mã chỉ đến Hà |
| TC-1a.93 | BR-428, BR-429 | API | Hà làm việc tại hai doanh nghiệp | Đổi mật khẩu | Mật khẩu mới dùng được ở cả hai, và không doanh nghiệp nào có quy định riêng |
| TC-1a.94 | BR-451, BR-435 | API | Đang có MFA | Đặt lại chỉ bằng mã email | Bị từ chối cho đến khi có mã MFA hoặc mã khôi phục |
| TC-1a.95 | BR-626, BR-453 | API | Một yêu cầu khôi phục đã được duyệt | Mới qua 23 giờ 59 phút | Chưa đổi được cách đăng nhập |
| TC-1a.96 | BR-626 | API | Một yêu cầu khôi phục đang chờ | Người dùng phản đối qua email cũ | Yêu cầu dừng lại và cách đăng nhập giữ nguyên |
| TC-1a.97 | BR-626, BR-620 | API | Bộ phận Hỗ trợ đã kiểm tra danh tính | Chính người đó phê duyệt | Bị từ chối |

## Hồ sơ, lịch sử và cảnh báo · SRS-1a.12, 1a.14

| Test | Quy tắc | Mức | Cho trước | Khi | Thì |
|---|---|---|---|---|---|
| TC-1a.98 | BR-244, BR-250 | API | Hà đổi tên và email | Đọc tài khoản | Mã tài khoản không đổi |
| TC-1a.99 | BR-276, BR-278 | API | HR sửa hồ sơ nhân viên | Đọc hồ sơ cá nhân | Không đổi, và không có ô địa chỉ hay CCCD |
| TC-1a.100 | BR-292, BR-306 | API | Hà đổi email sau khi xác minh riêng | Thay đổi được lưu | Email cũ nhận thông báo, và lịch sử hiện giá trị đã che |
| TC-1a.101 | BR-263, BR-254 | API | Email mới thuộc về Nam | Hà nhập email đó | Bị từ chối mà không nêu tài khoản nào |
| TC-1a.102 | BR-286 | Trình duyệt | Tài khoản chưa có ảnh | Hiện thanh trên cùng | Có chữ cái đầu của tên hiển thị |
| TC-1a.103 | BR-815 | API | Hai người ở Mây Coffee có cùng số điện thoại | Tạo người thứ hai | Tạo được kèm cảnh báo, và không nêu doanh nghiệp nào khác |
| TC-1a.104 | BR-613 | API | Lan là Branch Manager | Lan mở lịch sử bảo mật của doanh nghiệp | Bị từ chối, còn lịch sử của mình vẫn mở được |
| TC-1a.105 | BR-617, BR-618 | API | Organization Admin xuất nhật ký | Đọc file | Số điện thoại và email đã che, và chính việc xuất cũng được ghi lại |
| TC-1a.106 | BR-619, BR-425 | API | Quản trị viên duy nhất thay MFA | Thay đổi được lưu | Quản trị viên và đầu mối chủ sở hữu được báo, không kèm dữ liệu kinh doanh |
| TC-1a.107 | BR-425 | Trình duyệt | Người dùng mở phần thiết lập | Tìm trong danh sách thông báo | Không tắt được thông báo bảo mật |
