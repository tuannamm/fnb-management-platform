# Bảng đối chiếu yêu cầu · V1

[SRS phần chung](00-common.md) · [BRD](../BRD.md) · [Thiết kế kỹ thuật](../technical-design.md)

Mỗi BR có phần việc V1 xuất hiện ở đây đúng một lần, trong phần mà quy tắc được xây và kiểm thử lần đầu. Các phần sau vẫn phải tuân theo. Nội dung quy tắc nằm trong [BRD](../BRD.md). BR ghi **hỗn hợp** có cả phần Enhance, và chỉ xây phần V1. Cột cuối nêu các test case của những phần đã có danh sách ([cách kiểm thử](../tests/README.md)).

| Phần | Nội dung | Chỉ V1 | Hỗn hợp | Tổng |
|---|---|---:|---:|---:|
| 0 | Nền móng | 13 | 6 | 19 |
| 1a | Tài khoản và đăng nhập | 63 | 40 | 103 |
| 1b | Thành viên, lời mời và vai trò | 74 | 25 | 99 |
| 2 | Thương hiệu, chi nhánh và bàn | 22 | 24 | 46 |
| 3 | Menu và giá | 16 | 13 | 29 |
| 4 | Đơn hàng và pha chế | 13 | 11 | 24 |
| 5 | Ca, thanh toán và biên nhận | 13 | 10 | 23 |
| 6 | Duyệt, sửa sai và thông báo | 10 | 10 | 20 |
| 7 | Báo cáo và tổng kết ngày | 1 | 8 | 9 |
| 8 | Chủ thể pháp lý, thuế và hóa đơn điện tử | 7 | 9 | 16 |
| 9 | Sẵn sàng cho quán thật | 7 | 3 | 10 |
| S2 | Đợt 2 | 61 | 52 | 113 |
| S3 | Đợt 3 | 30 | 11 | 41 |
| Tổng | | 330 | 222 | 552 |

## Phần 0 · Nền móng

| BR | Quyết định | Câu hỏi | Loại | Test |
|---|---|---|---|---|
| BR-04 | A1-Q02.1 | Mỗi Tenant có bao nhiêu Organization? | V1 | TC-0.01, TC-0.02, TC-0.03, TC-0.04, TC-0.05, TC-0.06 |
| BR-07 | A1-Q02.4 | Các Organization có chung chủ sở hữu có tự động chia sẻ dữ liệu không? | V1 | TC-0.07 |
| BR-427 | A2-Q02.35 | Thông tin người dùng phải được lưu trong cơ sở dữ liệu như thế nào? | V1 | TC-0.17, TC-0.18, TC-0.19, TC-0.20 |
| BR-462 | A2-Q07.7 | Khi mất kết nối Internet thì sao? | V1 | TC-0.24, TC-0.25, TC-0.26, TC-0.27 |
| BR-471 | A3-Q01.8 | Nhiều vai trò đồng thời được xử lý thế nào? | hỗn hợp | TC-0.13 |
| BR-472 | A3-Q01.9 | Khi nào người dùng được vào ứng dụng? | V1 | TC-0.11, TC-0.12, TC-0.15 |
| BR-481 | A3-Q03.1 | Đơn vị quyền là gì? | V1 | TC-0.11 |
| BR-482 | A3-Q03.2 | Quyền tạo, sửa và xóa có độc lập không? | V1 | TC-0.14 |
| BR-483 | A3-Q03.3 | Hành động nào phải tách quyền? | hỗn hợp | TC-0.14 |
| BR-488 | A3-Q03.8 | Lọc phạm vi dữ liệu ở bước nào? | V1 | TC-0.09 |
| BR-510 | A3-Q06.3 | Hệ thống che dữ liệu ở đâu? | hỗn hợp | TC-0.16 |
| BR-515 | A3-Q06.8 | Ghi nhật ký gì khi truy cập dữ liệu nhạy cảm? | hỗn hợp | TC-0.23 |
| BR-521 | A4-Q01.1 | Dữ liệu kinh doanh thuộc về ai? | V1 | TC-0.01, TC-0.10 |
| BR-522 | A4-Q01.2 | Chọn đơn vị quản lý thế nào? | V1 | TC-0.08 |
| BR-527 | A4-Q02.1 | Làm sao để được xem dữ liệu của đơn vị khác? | hỗn hợp | TC-0.08 |
| BR-614 | A8-Q01.2 | Có sửa hoặc xóa được nhật ký không? | V1 | TC-0.21 |
| BR-615 | A8-Q01.3 | V1 ghi những sự kiện nào? | V1 | TC-0.22 |
| BR-636 | A8-R03 | Xây dựng V1 theo thứ tự nào? | V1 | TC-0.29 |
| BR-793 | J2-Q01.5 | Có phải đăng ký thiết bị không? | hỗn hợp | TC-0.28 |

## Phần 1a · Tài khoản và đăng nhập

| BR | Quyết định | Câu hỏi | Loại | Test |
|---|---|---|---|---|
| BR-01 | A1-Q01.1 | Một tài khoản có thể sở hữu và tham gia nhiều doanh nghiệp độc lập không? | V1 | TC-1a.32 |
| BR-02 | A1-Q01.2 | Ai tạo tài khoản trong doanh nghiệp? | V1 | TC-1a.12 |
| BR-05 | A1-Q02.2 | Có bắt buộc phải là công ty có tư cách pháp nhân để tạo Organization không? | V1 | TC-1a.09 |
| BR-06 | A1-Q02.3 | Khi khởi tạo có bắt buộc tạo thương hiệu và chi nhánh đầu tiên không? | V1 | TC-1a.09, TC-1a.10, TC-1a.11 |
| BR-244 | A2-Q01.1 | Tài khoản người dùng nghiệp vụ được quản lý ở cấp nào? | V1 | TC-1a.98 |
| BR-245 | A2-Q01.2 | Một người có thể sở hữu bao nhiêu tài khoản nghiệp vụ cá nhân? | V1 | TC-1a.36 |
| BR-250 | A2-Q01.7 | Hệ thống sử dụng thông tin nào làm định danh cố định của tài khoản? | V1 | TC-1a.98 |
| BR-251 | A2-Q01.8 | Hỗ trợ những loại định danh đăng nhập nào? | hỗn hợp | TC-1a.37 |
| BR-252 | A2-Q01.9 | Có bắt buộc người dùng phải có số điện thoại cá nhân không? | V1 | TC-1a.26 |
| BR-254 | A2-Q01.11 | Một email hoặc số điện thoại có thể dùng để đăng nhập nhiều tài khoản nghiệp vụ không? | V1 | TC-1a.15, TC-1a.36, TC-1a.101 |
| BR-255 | A2-Q01.12 | Username có cần duy nhất trên toàn nền tảng không? | V1 | TC-1a.16 |
| BR-263 | A2-Q01.20 | Khi số điện thoại cũ đã được nhà mạng cấp cho người khác, hệ thống xử lý thế nào? | V1 | TC-1a.101 |
| BR-270 | A2-Q01.27 | Có nên sử dụng chung tài khoản nghiệp vụ và tài khoản khách hàng không? | hỗn hợp | TC-1a.50 |
| BR-272 | A2-Q01.29 | Tài khoản Platform Admin có nên sử dụng chung với tài khoản nghiệp vụ thông thường không? | V1 | TC-1a.01, TC-1a.50 |
| BR-273 | A2-Q01.30 | Có cho phép nhiều nhân viên sử dụng chung một tài khoản không? | hỗn hợp | TC-1a.49 |
| BR-274 | A2-Q01.31 | Có cấp tài khoản đăng nhập riêng cho thiết bị không? | hỗn hợp | TC-1a.49 |
| BR-276 | A2-Q02.1 | Hệ thống quản lý hồ sơ người dùng theo mô hình nào? | hỗn hợp | TC-1a.99 |
| BR-278 | A2-Q02.3 | Personal Profile bao gồm những nhóm thông tin nào? | hỗn hợp | TC-1a.99 |
| BR-279 | A2-Q02.4 | Những thông tin nào bắt buộc khi kích hoạt tài khoản nghiệp vụ? | V1 | TC-1a.28 |
| BR-281 | A2-Q02.6 | Có cần phân biệt các loại tên của người dùng không? | hỗn hợp | TC-1a.28 |
| BR-282 | A2-Q02.7 | Họ tên người dùng được lưu theo cấu trúc nào? | hỗn hợp | TC-1a.28 |
| BR-286 | A2-Q02.11 | Khi không có ảnh đại diện thì hiển thị thế nào? | hỗn hợp | TC-1a.102 |
| BR-287 | A2-Q02.12 | Có phân biệt số điện thoại và email theo mục đích sử dụng không? | V1 | TC-1a.39 |
| BR-292 | A2-Q02.17 | Ai được phép chỉnh sửa Personal Profile? | V1 | TC-1a.100 |
| BR-306 | A2-Q02.31 | Có lưu lịch sử thay đổi thông tin hồ sơ không? | V1 | TC-1a.100 |
| BR-310 | A2-Q03.1 | Platform Admin có thể tạo bao nhiêu tài khoản Organization Admin khi khởi tạo doanh nghiệp? | V1 | TC-1a.12 |
| BR-316 | A2-Q03.7 | Khi tạo tài khoản nhân viên, quản trị viên cần nhập những thông tin gì? | V1 | TC-1a.13 |
| BR-317 | A2-Q03.8 | Số điện thoại cá nhân bắt buộc tại thời điểm nào? | V1 | TC-1a.26 |
| BR-318 | A2-Q03.9 | Username được tạo như thế nào? | hỗn hợp | TC-1a.16 |
| BR-320 | A2-Q03.11 | Hỗ trợ gửi lời mời qua những kênh nào? | hỗn hợp | TC-1a.18 |
| BR-322 | A2-Q03.13 | Lời mời kích hoạt có thời hạn bao lâu? | hỗn hợp | TC-1a.18, TC-1a.19 |
| BR-323 | A2-Q03.14 | Có cho phép gửi lại lời mời không? | V1 | TC-1a.21, TC-1a.22 |
| BR-324 | A2-Q03.15 | Có cho phép hủy hoặc thu hồi lời mời chưa được sử dụng không? | V1 | TC-1a.23 |
| BR-326 | A2-Q03.17 | Có cho phép sử dụng một lời mời chung cho nhiều nhân viên không? | V1 | TC-1a.24, TC-1a.25 |
| BR-327 | A2-Q03.18 | Ai là người thiết lập mật khẩu ban đầu? | V1 | TC-1a.29 |
| BR-328 | A2-Q03.19 | Có bắt buộc xác minh số điện thoại trước khi kích hoạt không? | V1 | TC-1a.27 |
| BR-329 | A2-Q03.20 | Có bắt buộc xác minh email không? | V1 | TC-1a.38 |
| BR-330 | A2-Q03.21 | Quy trình kích hoạt tài khoản mới bao gồm những bước nào? | V1 | TC-1a.30, TC-1a.31 |
| BR-331 | A2-Q03.22 | Người đã có tài khoản khi nhận lời mời mới có phải kích hoạt lại tài khoản không? | V1 | TC-1a.32, TC-1a.33 |
| BR-335 | A2-Q03.26 | Có cần quản lý trạng thái lời mời độc lập với trạng thái tài khoản không? | V1 | TC-1a.32 |
| BR-336 | A2-Q03.27 | Lời mời có những trạng thái nào? | hỗn hợp | TC-1a.34, TC-1a.35 |
| BR-337 | A2-Q03.28 | Khi lời mời hết hạn, tài khoản chưa kích hoạt được xử lý thế nào? | V1 | TC-1a.34 |
| BR-378 | A2-Q05.1 | Hệ thống sử dụng mô hình đăng nhập nào? | hỗn hợp | TC-1a.46 |
| BR-379 | A2-Q05.2 | Người dùng đăng nhập tại đâu? | hỗn hợp | TC-1a.46 |
| BR-380 | A2-Q05.3 | Có bắt buộc chọn Organization trước khi đăng nhập không? | V1 | TC-1a.62 |
| BR-382 | A2-Q05.5 | Tài khoản Platform Admin đăng nhập thế nào? | V1 | TC-1a.01 |
| BR-383 | A2-Q05.6 | Hệ thống hỗ trợ các phương thức đăng nhập nào? | hỗn hợp | TC-1a.46 |
| BR-384 | A2-Q05.7 | Người dùng có được đăng nhập bằng nhiều số điện thoại hoặc email đã liên kết không? | V1 | TC-1a.39 |
| BR-385 | A2-Q05.8 | Có hỗ trợ một ô nhập duy nhất cho username, email và số điện thoại không? | V1 | TC-1a.37 |
| BR-386 | A2-Q05.9 | Username có được phép trùng định dạng số điện thoại hoặc email không? | V1 | TC-1a.17 |
| BR-395 | A2-Q05.18 | Khi người dùng chỉ có một Organization hợp lệ, hệ thống xử lý thế nào? | V1 | TC-1a.61 |
| BR-396 | A2-Q05.19 | Khi người dùng có nhiều Organization hợp lệ, hệ thống xử lý thế nào? | V1 | TC-1a.62 |
| BR-397 | A2-Q05.20 | Người dùng đăng nhập thành công nhưng không có Membership hợp lệ thì sao? | V1 | TC-1a.63 |
| BR-398 | A2-Q05.21 | Khi người dùng đăng nhập từ đường dẫn trực tiếp đến một nghiệp vụ thì sao? | V1 | TC-1a.47 |
| BR-399 | A2-Q05.22 | Khi người dùng không có quyền truy cập ứng dụng đang đăng nhập thì sao? | V1 | TC-1a.64 |
| BR-421 | A2-Q05.44 | Khi đăng nhập sai thông tin, hệ thống thông báo thế nào? | V1 | TC-1a.40, TC-1a.91 |
| BR-422 | A2-Q05.45 | Khi có nhiều lần đăng nhập thất bại thì sao? | V1 | TC-1a.41, TC-1a.42, TC-1a.43 |
| BR-423 | A2-Q05.46 | Khi phát hiện đăng nhập bất thường thì sao? | hỗn hợp | TC-1a.44 |
| BR-424 | A2-Q05.47 | Có yêu cầu xác thực lại khi thực hiện nghiệp vụ nhạy cảm không? | hỗn hợp | TC-1a.82 |
| BR-425 | A2-Q05.48 | Có gửi thông báo khi đăng nhập trên thiết bị mới không? | hỗn hợp | TC-1a.106, TC-1a.107 |
| BR-426 | A2-Q05.49 | Có lưu lịch sử đăng nhập và xác thực không? | V1 | TC-1a.48 |
| BR-428 | A2-Q06.1 | Ai quy định chính sách mật khẩu? | hỗn hợp | TC-1a.93 |
| BR-429 | A2-Q06.2 | Một người tham gia nhiều doanh nghiệp dùng bao nhiêu mật khẩu? | V1 | TC-1a.93 |
| BR-430 | A2-Q06.3 | Độ dài mật khẩu tối thiểu là bao nhiêu? | V1 | TC-1a.85, TC-1a.86 |
| BR-431 | A2-Q06.4 | Có bắt buộc phối hợp các loại ký tự không? | V1 | TC-1a.87 |
| BR-432 | A2-Q06.5 | Khi nào bắt buộc đổi mật khẩu? | V1 | TC-1a.88 |
| BR-433 | A2-Q06.6 | Có cho phép dán và dùng trình quản lý mật khẩu không? | V1 | TC-1a.45 |
| BR-434 | A2-Q06.7 | Admin doanh nghiệp có được xem hoặc đặt mật khẩu nhân viên không? | V1 | TC-1a.29, TC-1a.92 |
| BR-435 | A2-Q06.8 | Đổi mật khẩu ảnh hưởng đến phiên nào? | V1 | TC-1a.89, TC-1a.90, TC-1a.94 |
| BR-444 | A2-Q06.17 | Ai phải dùng MFA? | hỗn hợp | TC-1a.31, TC-1a.51, TC-1a.60 |
| BR-445 | A2-Q06.18 | Hỗ trợ phương thức MFA nào? | hỗn hợp | TC-1a.02, TC-1a.52, TC-1a.53 |
| BR-446 | A2-Q06.19 | Platform Admin phải dùng MFA nào? | V1 | TC-1a.02, TC-1a.03 |
| BR-449 | A2-Q06.22 | Chuyển doanh nghiệp có cần xác thực lại không? | V1 | TC-1a.83 |
| BR-450 | A2-Q06.23 | Khi nào cần xác thực tăng cường? | hỗn hợp | TC-1a.82 |
| BR-451 | A2-Q06.24 | Mất điện thoại chứa MFA thì sao? | hỗn hợp | TC-1a.57, TC-1a.94 |
| BR-452 | A2-Q06.25 | Mã khôi phục hoạt động thế nào? | V1 | TC-1a.54, TC-1a.55, TC-1a.56 |
| BR-453 | A2-Q06.26 | Admin doanh nghiệp có được tắt MFA cá nhân không? | V1 | TC-1a.58, TC-1a.95 |
| BR-454 | A2-Q06.27 | Thay đổi MFA cần điều kiện gì? | V1 | TC-1a.59 |
| BR-455 | A2-Q06.28 | Lưu lịch sử bảo mật nào? | V1 | TC-1a.48, TC-1a.56 |
| BR-456 | A2-Q07.1 | Một tài khoản có được đăng nhập trên nhiều thiết bị cùng lúc không? | hỗn hợp | TC-1a.67 |
| BR-457 | A2-Q07.2 | Khi chuyển doanh nghiệp ở một tab, các tab khác xử lý thế nào? | hỗn hợp | TC-1a.65, TC-1a.66 |
| BR-458 | A2-Q07.3 | Áp dụng thời hạn phiên nào? | hỗn hợp | TC-1a.68, TC-1a.69, TC-1a.70, TC-1a.71, TC-1a.72 |
| BR-459 | A2-Q07.4 | Khi hết phiên, hệ thống xử lý thế nào? | hỗn hợp | TC-1a.73, TC-1a.74 |
| BR-460 | A2-Q07.5 | Người dùng có thể đăng xuất ở phạm vi nào? | hỗn hợp | TC-1a.75 |
| BR-461 | A2-Q07.6 | Thay đổi quyền có hiệu lực khi nào? | hỗn hợp | TC-1a.76 |
| BR-463 | A2-Q07.8 | Cần lưu sự kiện phiên nào? | hỗn hợp | TC-1a.48 |
| BR-465 | A3-Q01.2 | Doanh nghiệp có bao nhiêu quản trị viên? | V1 | TC-1a.12 |
| BR-511 | A3-Q06.4 | Xác thực thế nào khi xuất file đối soát L3? | V1 | TC-1a.78, TC-1a.79 |
| BR-512 | A3-Q06.5 | Có dùng lại xác minh khi đổi quyền quản trị hoặc MFA không? | hỗn hợp | TC-1a.80 |
| BR-513 | A3-Q06.6 | Chuyển sang quyền có hạn phiên ngắn hơn thì sao? | V1 | TC-1a.77 |
| BR-514 | A3-Q06.7 | Quyền bị thu hồi trong lúc đang xác minh thì sao? | V1 | TC-1a.81 |
| BR-520 | A3-R05 | Một nhãn nhạy cảm có dùng chung cho mọi kiểm soát không? | V1 | TC-1a.51 |
| BR-526 | A4-Q01.6 | V1 có ghi nhận chủ sở hữu không? | hỗn hợp | TC-1a.14 |
| BR-534 | A4-Q03.1 | Platform Admin mặc định thấy gì? | V1 | TC-1a.08 |
| BR-613 | A8-Q01.1 | Ai đọc nhật ký của doanh nghiệp? | hỗn hợp | TC-1a.104 |
| BR-617 | A8-Q01.5 | Nhật ký hiện gì về một thay đổi? | V1 | TC-1a.105 |
| BR-618 | A8-Q01.6 | Có xuất được nhật ký không? | hỗn hợp | TC-1a.105 |
| BR-619 | A8-Q01.7 | Sự kiện nào gửi cảnh báo? | hỗn hợp | TC-1a.106 |
| BR-620 | A8-Q02.1 | V1 cần những vai trò nền tảng nào? | hỗn hợp | TC-1a.04, TC-1a.97 |
| BR-621 | A8-Q02.2 | Ai bổ nhiệm nhân sự nền tảng? | hỗn hợp | TC-1a.04, TC-1a.05, TC-1a.06, TC-1a.07 |
| BR-626 | A8-Q02.7 | Người dùng mất cả điện thoại lẫn mã khôi phục thì sao? | hỗn hợp | TC-1a.95, TC-1a.96, TC-1a.97 |
| BR-634 | A8-R01 | Lời mời có hiệu lực bao lâu? | V1 | TC-1a.18, TC-1a.19, TC-1a.20 |
| BR-815 | A2-R01 | V1 có xác minh số điện thoại cá nhân không? | hỗn hợp | TC-1a.13, TC-1a.14, TC-1a.15, TC-1a.24, TC-1a.27, TC-1a.36, TC-1a.37, TC-1a.38, TC-1a.39, TC-1a.103 |

## Phần 1b · Thành viên, lời mời và vai trò

| BR | Quyết định | Câu hỏi | Loại | Test |
|---|---|---|---|---|
| BR-03 | A1-Q01.3 | Một người có thể đồng thời là chủ doanh nghiệp này và nhân viên doanh nghiệp khác không? | V1 |  |
| BR-246 | A2-Q01.3 | Có cần tách User Account và Employee không? | V1 |  |
| BR-247 | A2-Q01.4 | Có cần tách Organization Membership thành một khái niệm nghiệp vụ riêng không? | V1 |  |
| BR-248 | A2-Q01.5 | Một tài khoản có thể có nhiều Membership trong cùng một Organization không? | V1 |  |
| BR-249 | A2-Q01.6 | Một Membership có bắt buộc phải liên kết với Employee không? | V1 |  |
| BR-257 | A2-Q01.14 | Khi Organization Admin tạo nhân viên có thông tin trùng với tài khoản hiện hữu, hệ thống xử lý thế nào? | V1 |  |
| BR-258 | A2-Q01.15 | Organization Admin có được biết người này đã có tài khoản trên nền tảng không? | V1 |  |
| BR-259 | A2-Q01.16 | Người nhận có được xem thông tin trước khi đồng ý liên kết không? | V1 |  |
| BR-260 | A2-Q01.17 | Khi nhận lời mời liên kết, người dùng có những lựa chọn nào? | V1 |  |
| BR-261 | A2-Q01.18 | Nếu người nhận từ chối liên kết, hồ sơ nhân viên được xử lý thế nào? | V1 |  |
| BR-262 | A2-Q01.19 | Nếu email và số điện thoại thuộc hai tài khoản hiện hữu khác nhau thì sao? | V1 |  |
| BR-265 | A2-Q01.22 | Một nhân viên có thể tồn tại trong hệ thống mà chưa có tài khoản không? | V1 |  |
| BR-266 | A2-Q01.23 | Một nhân viên làm việc tại nhiều chi nhánh cùng doanh nghiệp có cần tạo nhiều hồ sơ Employee không? | hỗn hợp |  |
| BR-267 | A2-Q01.24 | Khi nhân viên nghỉ việc tại một doanh nghiệp, tài khoản được xử lý thế nào? | V1 |  |
| BR-268 | A2-Q01.25 | Khi nhân viên nghỉ việc rồi quay lại, hệ thống xử lý thế nào? | V1 |  |
| BR-269 | A2-Q01.26 | Khi thông tin cá nhân tại doanh nghiệp thay đổi, có đồng bộ sang tài khoản toàn cục không? | hỗn hợp |  |
| BR-277 | A2-Q02.2 | Có cần tạo Membership Profile cho từng Membership không? | V1 |  |
| BR-283 | A2-Q02.8 | Tên hiển thị trong doanh nghiệp có bắt buộc duy nhất không? | V1 |  |
| BR-285 | A2-Q02.10 | Doanh nghiệp có quyền kiểm soát tên và ảnh đại diện trong phạm vi doanh nghiệp không? | hỗn hợp |  |
| BR-293 | A2-Q02.18 | Organization Admin có được chỉnh sửa hồ sơ cá nhân toàn nền tảng của nhân viên không? | V1 |  |
| BR-297 | A2-Q02.22 | Khi có nhiều yêu cầu chỉnh sửa cùng một trường thì xử lý thế nào? | V1 |  |
| BR-299 | A2-Q02.24 | Phạm vi hiển thị thông tin người dùng được quản lý thế nào? | hỗn hợp |  |
| BR-307 | A2-Q02.32 | Khi người dùng thay đổi tên, dữ liệu giao dịch cũ được hiển thị thế nào? | V1 |  |
| BR-311 | A2-Q03.2 | Ai có quyền tạo tài khoản nhân viên trong doanh nghiệp? | V1 |  |
| BR-312 | A2-Q03.3 | Có cho phép người được ủy quyền tạo tài khoản có quyền cao hơn chính họ không? | V1 |  |
| BR-313 | A2-Q03.4 | Có bắt buộc tạo Employee Profile trước khi cấp tài khoản không? | hỗn hợp |  |
| BR-315 | A2-Q03.6 | Hệ thống hỗ trợ những phương thức khởi tạo tài khoản nào? | hỗn hợp |  |
| BR-325 | A2-Q03.16 | Khi quản trị viên sửa số điện thoại hoặc email nhận lời mời thì sao? | V1 |  |
| BR-333 | A2-Q03.24 | Sau khi kích hoạt tài khoản thành công, người dùng có được truy cập ngay tất cả ứng dụng không? | V1 |  |
| BR-334 | A2-Q03.25 | Có cần phê duyệt trước khi cấp tài khoản nhân viên không? | hỗn hợp |  |
| BR-338 | A2-Q03.29 | Khi phát hiện lời mời đã được liên kết sai người, hệ thống xử lý thế nào? | V1 |  |
| BR-339 | A2-Q03.30 | Khi nhân viên được tạo tài khoản nhưng không đến nhận việc thì sao? | V1 |  |
| BR-340 | A2-Q03.31 | Khi người tạo lời mời nghỉ việc trước khi người nhận kích hoạt thì sao? | V1 |  |
| BR-341 | A2-Q03.32 | Có quản lý lịch sử toàn bộ quá trình cấp và kích hoạt tài khoản không? | V1 |  |
| BR-342 | A2-Q04.1 | Một Membership có thể chứa nhiều loại quan hệ với doanh nghiệp không? | V1 |  |
| BR-343 | A2-Q04.2 | Hệ thống hỗ trợ những loại quan hệ thành viên nào? | hỗn hợp |  |
| BR-344 | A2-Q04.3 | Membership có mã định danh riêng không? | V1 |  |
| BR-345 | A2-Q04.4 | Hệ thống có hỗ trợ Membership không có quyền truy cập nghiệp vụ không? | V1 |  |
| BR-346 | A2-Q04.5 | Có giới hạn số lượng doanh nghiệp mà một tài khoản được tham gia không? | V1 |  |
| BR-347 | A2-Q04.6 | Membership được tạo tại thời điểm nào? | V1 |  |
| BR-348 | A2-Q04.7 | Khi người dùng đã có Membership tại doanh nghiệp và nhận lời mời mới thì sao? | V1 |  |
| BR-349 | A2-Q04.8 | Khi hai người quản lý cùng gửi lời mời trùng nhau thì xử lý thế nào? | V1 |  |
| BR-351 | A2-Q04.10 | Có hỗ trợ liên kết tài khoản với hồ sơ nhân viên đã tồn tại từ trước không? | V1 |  |
| BR-352 | A2-Q04.11 | Khi phát hiện một người có nhiều hồ sơ Employee trong cùng doanh nghiệp, hệ thống xử lý thế nào? | hỗn hợp |  |
| BR-353 | A2-Q04.12 | Một Membership có thể được phân công tại nhiều đơn vị vận hành không? | V1 |  |
| BR-355 | A2-Q04.14 | Có hỗ trợ thời gian hiệu lực riêng cho từng phân công không? | hỗn hợp |  |
| BR-357 | A2-Q04.16 | Khi nhân viên chuyển hẳn sang chi nhánh khác thì sao? | V1 |  |
| BR-358 | A2-Q04.17 | Có cho phép một người giữ nhiều chức vụ đồng thời không? | V1 |  |
| BR-359 | A2-Q04.18 | Quyền của một Membership được hình thành từ đâu? | V1 |  |
| BR-360 | A2-Q04.19 | Khi một quan hệ tham gia kết thúc, quyền được xử lý thế nào? | V1 |  |
| BR-361 | A2-Q04.20 | Quyền sở hữu hoặc góp vốn có tự động tạo Membership được phép đăng nhập doanh nghiệp không? | V1 |  |
| BR-363 | A2-Q04.22 | Membership có những trạng thái nào? | hỗn hợp |  |
| BR-364 | A2-Q04.23 | Có hỗ trợ Membership có thời hạn không? | V1 |  |
| BR-365 | A2-Q04.24 | Khi Membership hết hạn nhưng còn quan hệ tham gia độc lập có hiệu lực thì sao? | V1 |  |
| BR-366 | A2-Q04.25 | Có hỗ trợ tạm đình chỉ một phần quyền của Membership không? | V1 |  |
| BR-367 | A2-Q04.26 | Khi Membership bị đình chỉ toàn bộ, người dùng có truy cập được doanh nghiệp khác không? | V1 |  |
| BR-368 | A2-Q04.27 | Có hỗ trợ tự động kích hoạt lại Membership sau khi hết thời gian đình chỉ không? | hỗn hợp |  |
| BR-370 | A2-Q04.29 | Khi người dùng rời doanh nghiệp, có cần kiểm tra các nghiệp vụ đang phụ trách không? | V1 |  |
| BR-371 | A2-Q04.30 | Khi kết thúc Membership, điều gì xảy ra với phiên đăng nhập? | V1 |  |
| BR-372 | A2-Q04.31 | Có được phép xóa Membership không? | V1 |  |
| BR-373 | A2-Q04.32 | Khi người dùng quay lại doanh nghiệp sau khi Membership đã kết thúc, xử lý thế nào? | V1 |  |
| BR-375 | A2-Q04.34 | Ai được xem danh sách doanh nghiệp mà người dùng đang tham gia? | V1 |  |
| BR-377 | A2-Q04.36 | Có lưu lịch sử toàn bộ vòng đời Membership không? | V1 |  |
| BR-464 | A3-Q01.1 | Owner có mặc nhiên là Organization Admin không? | V1 |  |
| BR-466 | A3-Q01.3 | Ai được bổ nhiệm thêm quản trị viên? | hỗn hợp |  |
| BR-467 | A3-Q01.4 | Khi nào quản trị viên cuối cùng được chủ động rời quyền? | V1 |  |
| BR-468 | A3-Q01.5 | Nếu quản trị viên duy nhất bị chiếm tài khoản hoặc mất truy cập thì sao? | V1 |  |
| BR-469 | A3-Q01.6 | Cấp quyền cho nhân viên theo mô hình nào? | hỗn hợp |  |
| BR-470 | A3-Q01.7 | Đổi chức danh có tự cấp quyền không? | hỗn hợp |  |
| BR-473 | A3-Q02.1 | Organization Admin có toàn quyền nghiệp vụ không? | V1 |  |
| BR-474 | A3-Q02.2 | Ai quản lý thương hiệu và chi nhánh? | hỗn hợp |  |
| BR-475 | A3-Q02.3 | HR có mặc định được mời nhân viên không? | hỗn hợp |  |
| BR-479 | A3-Q02.7 | Nhân viên có cần vai trò Employee để dùng chức năng cá nhân không? | V1 |  |
| BR-480 | A3-Q02.8 | Khi nào được gán vai trò có sẵn? | V1 |  |
| BR-484 | A3-Q03.4 | Phạm vi thương hiệu bao gồm chi nhánh mới không? | hỗn hợp |  |
| BR-486 | A3-Q03.6 | Xem hồ sơ có thấy mọi trường không? | hỗn hợp |  |
| BR-487 | A3-Q03.7 | Ủy quyền được quản lý thế nào? | hỗn hợp |  |
| BR-490 | A3-Q04.1 | Ai được gán vai trò nghiệp vụ cho người khác? | hỗn hợp |  |
| BR-491 | A3-Q04.2 | Organization Admin có được tự gán vai trò không? | V1 |  |
| BR-492 | A3-Q04.3 | Nếu đã có cùng vai trò và phạm vi đang hiệu lực thì sao? | V1 |  |
| BR-493 | A3-Q04.4 | Điều chuyển ảnh hưởng đến phạm vi thế nào? | V1 |  |
| BR-494 | A3-Q04.5 | Nếu vẫn còn quyền sau khi thu hồi thì sao? | hỗn hợp |  |
| BR-495 | A3-Q04.6 | Ưu tiên nào áp dụng khi đình chỉ khẩn cấp? | V1 |  |
| BR-496 | A3-Q04.7 | Gỡ đình chỉ thế nào? | V1 |  |
| BR-498 | A3-Q05.1 | Organization Admin được xem gì khi quản lý tài khoản? | V1 |  |
| BR-500 | A3-Q05.3 | Branch Manager xem được gì về nhân viên? | V1 |  |
| BR-501 | A3-Q05.4 | HR được xem liên hệ nào? | hỗn hợp |  |
| BR-508 | A3-Q06.1 | Vai trò nào được xem là nhạy cảm khi tự gán? | hỗn hợp |  |
| BR-509 | A3-Q06.2 | HR liên hệ thế nào khi chỉ có thông tin cá nhân đã che? | hỗn hợp |  |
| BR-516 | A3-R01 | Ai giữ quyền duyệt trong V1? | V1 |  |
| BR-517 | A3-R02 | Doanh nghiệp một người hoàn tất nghiệp vụ cần duyệt độc lập thế nào? | V1 |  |
| BR-518 | A3-R03 | Vai trò xử lý ra sao khi HR điều chuyển nhân viên? | V1 |  |
| BR-519 | A3-R04 | Giữ tính độc lập của quản trị viên thứ hai thế nào? | V1 |  |
| BR-531 | A4-Q02.5 | Một đơn vị thấy gì về nhân viên cũng làm ở nơi khác? | V1 |  |
| BR-542 | A4-R02 | Ai sửa hồ sơ của nhân viên làm ở nhiều đơn vị? | V1 |  |
| BR-588 | A6-R03 | Chi nhánh mới có người duyệt bằng cách nào? | V1 |  |
| BR-729 | E4-R02 | Cấp nhiều tùy chọn duyệt mà không nhầm lẫn thế nào? | V1 |  |
| BR-812 | A3-R06 | Ai được đổi người nhận của lời mời đã gắn vai trò? | V1 |  |
| BR-814 | A3-R08 | Hồ sơ nhân viên, menu, tài khoản và thiết lập nằm ở đâu? | V1 |  |

## Phần 2 · Thương hiệu, chi nhánh và bàn

| BR | Quyết định | Câu hỏi | Loại | Test |
|---|---|---|---|---|
| BR-16 | A1-Q04.2 | Ai được sở hữu và sử dụng thương hiệu? | hỗn hợp |  |
| BR-17 | A1-Q04.3 | Các thương hiệu được tổ chức thế nào? | V1 |  |
| BR-18 | A1-Q04.4 | Doanh nghiệp chỉ có một quán có cần thương hiệu không? | V1 |  |
| BR-22 | A1-Q04.8 | Có những cách nào để tạo thương hiệu? | hỗn hợp |  |
| BR-23 | A1-Q04.9 | Phạm vi tùy biến nhận diện thương hiệu gồm những giao diện nào? | hỗn hợp |  |
| BR-25 | A1-Q04.11 | Có thể tạo thương hiệu trước khi có chi nhánh không? | V1 |  |
| BR-27 | A1-Q05.1 | Một thương hiệu có bao nhiêu chi nhánh? | V1 |  |
| BR-28 | A1-Q05.2 | Một chi nhánh thuộc bao nhiêu thương hiệu? | V1 |  |
| BR-29 | A1-Q05.3 | Thương hiệu online bán thế nào? | hỗn hợp |  |
| BR-31 | A1-Q05.5 | Có bao nhiêu hình thức phục vụ? | hỗn hợp |  |
| BR-34 | A1-Q05.8 | Ai tạo chi nhánh sau khởi tạo? | V1 |  |
| BR-36 | A1-Q05.10 | Cấu hình thời gian thế nào? | hỗn hợp |  |
| BR-37 | A1-Q05.11 | Xác định ngày kinh doanh thế nào? | V1 |  |
| BR-42 | A1-Q05.16 | Theo dõi trạng thái nào? | hỗn hợp |  |
| BR-43 | A1-Q05.17 | Tạo chi nhánh thế nào? | hỗn hợp |  |
| BR-45 | A1-Q06.1 | Location có phải đối tượng độc lập không? | V1 |  |
| BR-46 | A1-Q06.2 | Danh mục địa điểm thuộc cấp nào? | V1 |  |
| BR-48 | A1-Q06.4 | Một chi nhánh vật lý có thể liên kết bao nhiêu địa điểm? | hỗn hợp |  |
| BR-51 | A1-Q06.7 | Có quản lý điểm bàn giao bên trong địa điểm không? | V1 |  |
| BR-52 | A1-Q06.8 | Các địa điểm có được trùng địa chỉ không? | hỗn hợp |  |
| BR-53 | A1-Q06.9 | Ai có thể xem địa chỉ? | hỗn hợp |  |
| BR-54 | A1-Q06.10 | Ai được tạo và quản lý địa điểm? | V1 |  |
| BR-56 | A1-Q06.12 | Dùng chung địa điểm có tự động dùng chung tài nguyên không? | V1 |  |
| BR-57 | A1-Q06.13 | Khi địa điểm ngừng hoạt động thì xử lý thế nào? | hỗn hợp |  |
| BR-400 | A2-Q05.23 | Có bắt buộc chọn chi nhánh sau khi đăng nhập không? | V1 |  |
| BR-499 | A3-Q05.2 | Ai quản lý giờ hoạt động của từng chi nhánh? | hỗn hợp |  |
| BR-528 | A4-Q02.2 | Chi nhánh thấy gì về chi nhánh khác? | V1 |  |
| BR-543 | A5-Q01.1 | V1 hỗ trợ những cấp nào? | hỗn hợp |  |
| BR-544 | A5-Q01.2 | Cấu hình nào được có giá trị riêng ở cấp dưới? | hỗn hợp |  |
| BR-547 | A5-Q01.5 | Chi nhánh mới nhận giá trị nào? | hỗn hợp |  |
| BR-550 | A5-Q02.1 | Ai được đổi cấu hình? | V1 |  |
| BR-551 | A5-Q02.2 | Thay đổi áp dụng khi nào? | hỗn hợp |  |
| BR-554 | A5-Q02.5 | Hai người cùng sửa một cấu hình thì sao? | V1 |  |
| BR-555 | A5-Q02.6 | Khôi phục giá trị cũ thế nào? | hỗn hợp |  |
| BR-556 | A5-Q02.7 | Cấu hình nào bị khóa sau khi có giao dịch? | V1 |  |
| BR-557 | A5-Q03.1 | Thiết lập doanh nghiệp mới thế nào? | hỗn hợp |  |
| BR-558 | A5-Q03.2 | Phải có gì trước khi kích hoạt chi nhánh? | V1 |  |
| BR-559 | A5-Q03.3 | Thiếu dữ liệu bắt buộc thì sao? | V1 |  |
| BR-560 | A5-Q03.4 | Ai kích hoạt chi nhánh? | V1 |  |
| BR-561 | A5-Q03.5 | Tập dùng trước khi mở thế nào? | hỗn hợp |  |
| BR-562 | A5-Q03.6 | Dữ liệu bắt buộc bị xóa sau đó thì sao? | V1 |  |
| BR-563 | A5-Q03.7 | V1 gợi ý sẵn giá trị nào? | hỗn hợp |  |
| BR-579 | A6-Q03.1 | V1 cần những trạng thái vận hành nào? | hỗn hợp |  |
| BR-580 | A6-Q03.2 | Trạng thái có theo giờ hoạt động không? | hỗn hợp |  |
| BR-678 | C2-Q01.1 | Thông tin một bàn gồm gì? | hỗn hợp |  |
| BR-683 | C2-Q01.6 | Đổi tên hoặc bỏ bàn thế nào? | V1 |  |

## Phần 3 · Menu và giá

| BR | Quyết định | Câu hỏi | Loại | Test |
|---|---|---|---|---|
| BR-477 | A3-Q02.5 | Ai quản lý sản phẩm và menu? | hỗn hợp |  |
| BR-502 | A3-Q05.5 | Ai xử lý món hết hàng tại một quán? | V1 |  |
| BR-503 | A3-Q05.6 | Product Manager xử lý món ngừng kinh doanh thế nào? | hỗn hợp |  |
| BR-545 | A5-Q01.3 | Giá trị riêng ra sao khi giá trị chung thay đổi? | V1 |  |
| BR-546 | A5-Q01.4 | Chi nhánh quay về giá trị chung thế nào? | V1 |  |
| BR-548 | A5-Q01.6 | Giá bán theo chi nhánh đặt thế nào? | hỗn hợp |  |
| BR-549 | A5-Q01.7 | Chọn món bán theo chi nhánh thế nào? | V1 |  |
| BR-553 | A5-Q02.4 | Thay đổi nào cần duyệt? | hỗn hợp |  |
| BR-637 | B1-Q01.1 | V1 hỗ trợ những loại món nào? | hỗn hợp |  |
| BR-638 | B1-Q01.2 | Món cần có thông tin gì? | hỗn hợp |  |
| BR-639 | B1-Q01.3 | Đặt mã món thế nào? | hỗn hợp |  |
| BR-640 | B1-Q01.4 | Tổ chức danh mục thế nào? | V1 |  |
| BR-641 | B1-Q01.5 | Món có những trạng thái nào? | V1 |  |
| BR-642 | B1-Q01.6 | Thông tin dị ứng xử lý ra sao? | V1 |  |
| BR-644 | B2-Q01.1 | Phân biệt size và tùy chọn thế nào? | V1 |  |
| BR-645 | B2-Q01.2 | Có dùng lại nhóm tùy chọn không? | hỗn hợp |  |
| BR-646 | B2-Q01.3 | Giới hạn lựa chọn thế nào? | hỗn hợp |  |
| BR-647 | B2-Q01.4 | Tính giá size và tùy chọn thế nào? | hỗn hợp |  |
| BR-648 | B2-Q01.5 | Một tùy chọn hết tại quán thì sao? | V1 |  |
| BR-650 | B2-Q01.7 | Sửa nhóm tùy chọn sau khi đã bán thì sao? | V1 |  |
| BR-658 | B4-Q01.2 | Ai quyết định thứ tự hiển thị? | V1 |  |
| BR-659 | B4-Q01.3 | Có giới hạn giờ bán của món không? | hỗn hợp |  |
| BR-661 | B4-Q01.5 | Món mới bán ở chi nhánh nào? | V1 |  |
| BR-663 | B5-Q01.1 | Giá hiển thị đã gồm thuế chưa? | V1 |  |
| BR-664 | B5-Q01.2 | Số tiền nào hợp lệ? | V1 |  |
| BR-665 | B5-Q01.3 | Phát hiện thay đổi bất thường thế nào? | V1 |  |
| BR-667 | B5-Q01.5 | Giá tại chỗ và mang đi có khác nhau không? | hỗn hợp |  |
| BR-668 | B5-Q01.6 | V1 có hỗ trợ món thời giá không? | hỗn hợp |  |
| BR-669 | B5-R01 | Phát hiện giá nhập sai lần đầu thế nào? | V1 |  |

## Phần 4 · Đơn hàng và pha chế

| BR | Quyết định | Câu hỏi | Loại | Test |
|---|---|---|---|---|
| BR-39 | A1-Q05.13 | Có tách nơi bán và thực hiện không? | hỗn hợp |  |
| BR-532 | A4-Q02.6 | Ai được dùng liên hệ khách hàng ghi trên đơn? | hỗn hợp |  |
| BR-552 | A5-Q02.3 | Đơn đang mở xử lý thế nào khi giá đổi? | V1 |  |
| BR-564 | A5-R01 | V1 có ghi nhận bán hàng không? | hỗn hợp |  |
| BR-565 | A6-Q01.1 | Thu ngân có được tạo đơn không? | V1 |  |
| BR-566 | A6-Q01.2 | Phục vụ thấy những đơn nào? | V1 |  |
| BR-568 | A6-Q01.4 | Quầy pha chế biết phải làm món gì bằng cách nào? | hỗn hợp |  |
| BR-569 | A6-Q01.5 | V1 quản lý bàn thế nào? | hỗn hợp |  |
| BR-581 | A6-Q03.3 | Việc gì vẫn làm được khi quán tạm dừng hoặc đóng? | V1 |  |
| BR-649 | B2-Q01.6 | Ghi yêu cầu riêng của khách thế nào? | V1 |  |
| BR-657 | B4-Q01.1 | Nhân viên tìm món thế nào? | V1 |  |
| BR-660 | B4-Q01.4 | Món không gọi được hiển thị ra sao? | V1 |  |
| BR-671 | C1-Q01.1 | Thể hiện trạng thái đơn thế nào? | hỗn hợp |  |
| BR-672 | C1-Q01.2 | Đánh số đơn thế nào? | V1 |  |
| BR-673 | C1-Q01.3 | Khách đổi sang bàn khác được không? | hỗn hợp |  |
| BR-676 | C1-Q01.6 | Gửi đơn hai lần thì sao? | V1 |  |
| BR-679 | C2-Q01.2 | Nhân viên biết bàn nào chờ quá lâu bằng cách nào? | hỗn hợp |  |
| BR-680 | C2-Q01.3 | Có xác nhận món đã đến tay khách không? | hỗn hợp |  |
| BR-681 | C2-Q01.4 | Có phân công bàn cho nhân viên không? | hỗn hợp |  |
| BR-682 | C2-Q01.5 | Hai nhóm ngồi chung bàn hoặc một nhóm dùng hai bàn thì sao? | V1 |  |
| BR-693 | D1-Q01.1 | Tách quầy pha chế và bếp thế nào? | hỗn hợp |  |
| BR-694 | D1-Q01.2 | Gom món trên danh sách thế nào? | V1 |  |
| BR-695 | D1-Q01.3 | Món mới xuất hiện thế nào? | V1 |  |
| BR-696 | D1-Q01.4 | Món không làm được thì sao? | V1 |  |

## Phần 5 · Ca, thanh toán và biên nhận

| BR | Quyết định | Câu hỏi | Loại | Test |
|---|---|---|---|---|
| BR-567 | A6-Q01.3 | Khách trả tiền khi nào? | V1 |  |
| BR-571 | A6-Q01.7 | Nhận tiền có phải quyền nhạy cảm theo BR-508 không? | V1 |  |
| BR-572 | A6-Q02.1 | Ca thuộc về ai? | hỗn hợp |  |
| BR-573 | A6-Q02.2 | Khi nào phải mở ca? | V1 |  |
| BR-574 | A6-Q02.3 | Kiểm đếm tiền khi đóng ca thế nào? | hỗn hợp |  |
| BR-576 | A6-Q02.5 | Đơn chưa trả khi đóng ca thì sao? | V1 |  |
| BR-577 | A6-Q02.6 | Có được lấy hoặc thêm tiền vào ngăn kéo giữa ca không? | V1 |  |
| BR-578 | A6-Q02.7 | Thu ngân quên đóng ca thì sao? | V1 |  |
| BR-684 | C2-Q01.7 | Khách xem số tiền trước khi trả thế nào? | V1 |  |
| BR-690 | C3-R01 | Nhân viên quên đánh dấu món đã xong thì sao? | V1 |  |
| BR-691 | C3-R02 | Đơn thay đổi trong lúc đang thu tiền thì sao? | V1 |  |
| BR-692 | C3-R03 | Khách gọi thêm tại bàn trả trước thế nào? | V1 |  |
| BR-697 | D1-Q01.5 | V1 in những gì? | hỗn hợp |  |
| BR-698 | D1-Q01.6 | In lại biên nhận thế nào? | V1 |  |
| BR-699 | E1-Q01.1 | V1 ghi nhận những phương thức nào? | hỗn hợp |  |
| BR-700 | E1-Q01.2 | Một đơn trả bằng nhiều phương thức được không? | hỗn hợp |  |
| BR-701 | E1-Q01.3 | Hệ thống có hỗ trợ tính tiền thối không? | V1 |  |
| BR-702 | E1-Q01.4 | V1 có hiện mã QR chuyển khoản không? | hỗn hợp |  |
| BR-703 | E1-Q01.5 | Kiểm tra chuyển khoản thế nào? | hỗn hợp |  |
| BR-713 | E2-Q01.7 | V1 có phí phục vụ và phụ thu ngày lễ không? | hỗn hợp |  |
| BR-723 | E4-Q01.3 | Khách có được mua nợ không? | hỗn hợp |  |
| BR-728 | E4-R01 | Khách chuyển sai số tiền thì sao? | V1 |  |
| BR-774 | H1-Q01.6 | Thương hiệu đổi được giao diện đến mức nào? | hỗn hợp |  |

## Phần 6 · Duyệt, sửa sai và thông báo

| BR | Quyết định | Câu hỏi | Loại | Test |
|---|---|---|---|---|
| BR-497 | A3-Q04.8 | Người tạo có được duyệt giao dịch của mình không? | hỗn hợp |  |
| BR-570 | A6-Q01.6 | Ai được hủy món? | V1 |  |
| BR-575 | A6-Q02.4 | Tiền bị lệch thì xử lý ra sao? | hỗn hợp |  |
| BR-582 | A6-Q03.4 | Mất mạng thì xử lý thế nào? | V1 |  |
| BR-583 | A6-Q03.5 | Ai được biết khi quán tạm dừng ngoài kế hoạch? | hỗn hợp |  |
| BR-584 | A6-Q03.6 | Ai duyệt khi Branch Manager vắng mặt? | hỗn hợp |  |
| BR-586 | A6-R01 | Khoản tiền mặt nhập bù tính vào ca nào? | V1 |  |
| BR-587 | A6-R02 | Ai hoàn tiền cho đơn đã trả? | V1 |  |
| BR-589 | A7-Q01.1 | Đóng cửa dài ngày thì dùng trạng thái nào? | V1 |  |
| BR-674 | C1-Q01.4 | Đổi món sau khi gửi thế nào? | V1 |  |
| BR-675 | C1-Q01.5 | Giảm giá và tặng món thế nào? | hỗn hợp |  |
| BR-677 | C1-Q01.7 | Khách bỏ đi không trả tiền thì sao? | V1 |  |
| BR-704 | E1-Q01.6 | Chọn sai phương thức thì sửa thế nào? | V1 |  |
| BR-705 | E1-Q01.7 | Đã xác nhận nhưng không nhận được tiền thì sao? | V1 |  |
| BR-706 | E1-Q01.8 | Hoàn một phần thế nào? | V1 |  |
| BR-768 | G1-Q01.6 | Đánh giá và khiếu nại xử lý thế nào? | hỗn hợp |  |
| BR-778 | I1-Q01.4 | V1 có hiện kết quả của từng nhân viên không? | hỗn hợp |  |
| BR-789 | J2-Q01.1 | Thông báo nghiệp vụ hiện ở đâu? | hỗn hợp |  |
| BR-790 | J2-Q01.2 | Việc nào thì gửi thông báo? | hỗn hợp |  |
| BR-813 | A3-R07 | Người duyệt phải xác minh lại bao lâu một lần trong giờ bán? | hỗn hợp | TC-1a.69, TC-1a.70, TC-1a.84 |

## Phần 7 · Báo cáo và tổng kết ngày

| BR | Quyết định | Câu hỏi | Loại | Test |
|---|---|---|---|---|
| BR-478 | A3-Q02.6 | Ai phụ trách kế toán và xem báo cáo? | hỗn hợp |  |
| BR-507 | A3-Q05.10 | Report Viewer có quyền gì? | hỗn hợp |  |
| BR-530 | A4-Q02.4 | Chi nhánh có được so sánh kết quả với nơi khác không? | hỗn hợp |  |
| BR-585 | A6-Q03.7 | Ngày kinh doanh kết thúc thế nào? | hỗn hợp |  |
| BR-780 | I1-Q01.6 | V1 có checklist mở và đóng quán không? | hỗn hợp |  |
| BR-782 | J1-Q01.1 | Mỗi ngày chủ quán xem gì? | hỗn hợp |  |
| BR-784 | J1-Q01.3 | Hoàn tiền tính vào ngày nào? | V1 |  |
| BR-786 | J1-Q01.5 | Có báo cáo theo món không? | hỗn hợp |  |
| BR-787 | J1-Q01.6 | Theo dõi giảm giá, hủy món và hoàn tiền thế nào? | hỗn hợp |  |

## Phần 8 · Chủ thể pháp lý, thuế và hóa đơn điện tử

| BR | Quyết định | Câu hỏi | Loại | Test |
|---|---|---|---|---|
| BR-08 | A1-Q03.1 | Một Organization có thể quản lý bao nhiêu Legal Entity? | hỗn hợp |  |
| BR-09 | A1-Q03.2 | Có bắt buộc khai báo chủ thể khi khởi tạo doanh nghiệp không? | V1 |  |
| BR-10 | A1-Q03.3 | Ai được tạo và quản lý hồ sơ chủ thể? | V1 |  |
| BR-11 | A1-Q03.4 | Chi nhánh xác định chủ thể chính theo cấp nào? | hỗn hợp |  |
| BR-12 | A1-Q03.5 | Chi nhánh đang hoạt động có được thay đổi chủ thể chính không? | hỗn hợp |  |
| BR-13 | A1-Q03.6 | Có phân quyền và báo cáo theo chủ thể không? | hỗn hợp |  |
| BR-707 | E2-Q01.1 | V1 lập hóa đơn điện tử thế nào? | hỗn hợp |  |
| BR-708 | E2-Q01.2 | Lập hóa đơn khi nào? | V1 |  |
| BR-709 | E2-Q01.3 | Xử lý thông tin người mua thế nào? | hỗn hợp |  |
| BR-710 | E2-Q01.4 | Quản lý mức thuế thế nào? | hỗn hợp |  |
| BR-711 | E2-Q01.5 | Nhà cung cấp bị gián đoạn thì sao? | V1 |  |
| BR-712 | E2-Q01.6 | Hóa đơn xử lý thế nào sau khi hoàn tiền hoặc sai sót? | V1 |  |
| BR-791 | J2-Q01.3 | V1 kết nối với dịch vụ bên ngoài nào? | hỗn hợp |  |
| BR-809 | A1-R10 | V1 cho phép mấy chủ thể pháp lý? | hỗn hợp |  |
| BR-810 | A1-R11 | Ai duyệt việc đổi chủ thể pháp lý? | V1 |  |
| BR-811 | A1-R12 | Việc nào bắt buộc có chủ thể pháp lý? | V1 |  |

## Phần 9 · Sẵn sàng cho quán thật

| BR | Quyết định | Câu hỏi | Loại | Test |
|---|---|---|---|---|
| BR-540 | A4-Q03.7 | Nền tảng có được dùng dữ liệu doanh nghiệp cho mục đích riêng không? | V1 |  |
| BR-608 | A7-Q03.6 | Bản sao lưu thì sao? | V1 |  |
| BR-625 | A8-Q02.6 | Sửa dữ liệu hỏng do lỗi phần mềm thế nào? | V1 |  |
| BR-627 | A8-Q03.1 | Phân loại sự cố thế nào? | hỗn hợp |  |
| BR-628 | A8-Q03.2 | Trường hợp xấu nhất được mất bao nhiêu dữ liệu gần nhất? | V1 |  |
| BR-629 | A8-Q03.3 | Bao lâu thì phải bán hàng lại được? | hỗn hợp |  |
| BR-630 | A8-Q03.4 | Bảo vệ bản sao lưu thế nào? | hỗn hợp |  |
| BR-632 | A8-Q03.6 | Lộ dữ liệu cá nhân thì sao? | V1 |  |
| BR-633 | A8-Q03.7 | Bảo trì định kỳ vào lúc nào? | V1 |  |
| BR-803 | A8-R04 | Vai trò nền tảng nào xử lý sự cố, bảo trì và khôi phục thử? | V1 |  |

## Đợt 2

| BR | Quyết định | Câu hỏi | Loại | Test |
|---|---|---|---|---|
| BR-15 | A1-Q04.1 | Một doanh nghiệp có thể sở hữu bao nhiêu thương hiệu? | V1 |  |
| BR-19 | A1-Q04.5 | Sau khởi tạo, ai được tạo thương hiệu? | V1 |  |
| BR-20 | A1-Q04.6 | Một Brand Admin có thể quản lý nhiều thương hiệu không? | V1 |  |
| BR-21 | A1-Q04.7 | Các thương hiệu chia sẻ dữ liệu thế nào? | hỗn hợp |  |
| BR-26 | A1-Q04.12 | Khi nào được xóa vĩnh viễn thương hiệu? | V1 |  |
| BR-35 | A1-Q05.9 | Branch Manager quản lý phạm vi nào? | V1 |  |
| BR-44 | A1-Q05.18 | Khi nào được xóa chi nhánh? | V1 |  |
| BR-58 | A1-Q06.14 | Khi nào được xóa vĩnh viễn địa điểm? | V1 |  |
| BR-59 | A1-Q07.1 | Kho thuộc cấp quản lý nào? | V1 |  |
| BR-61 | A1-Q07.3 | Một chi nhánh dùng được bao nhiêu kho? | hỗn hợp |  |
| BR-63 | A1-Q07.5 | Kho vật lý liên kết với địa điểm thế nào? | V1 |  |
| BR-65 | A1-Q07.7 | Chi nhánh có bắt buộc có kho riêng không? | hỗn hợp |  |
| BR-67 | A1-Q07.9 | Một kho có quản lý hàng cho nhiều chủ thể kinh doanh không? | V1 |  |
| BR-68 | A1-Q07.10 | Ai được tạo và quản lý kho? | V1 |  |
| BR-69 | A1-Q07.11 | Một thủ kho có thể quản lý nhiều kho không? | V1 |  |
| BR-70 | A1-Q07.12 | Phân quyền kho chi tiết đến đâu? | V1 |  |
| BR-71 | A1-Q07.13 | Một món có thể trừ nguyên liệu từ nhiều kho không? | V1 |  |
| BR-72 | A1-Q07.14 | Khi nơi bán và nơi thực hiện khác nhau, dùng kho nào? | hỗn hợp |  |
| BR-73 | A1-Q07.15 | Xử lý thiếu nguyên liệu thế nào? | hỗn hợp |  |
| BR-75 | A1-Q07.17 | Hỗ trợ điều chuyển theo những hướng nào? | hỗn hợp |  |
| BR-76 | A1-Q07.18 | Kiểm soát điều chuyển kho thế nào? | hỗn hợp |  |
| BR-77 | A1-Q07.19 | Theo dõi những trạng thái tồn nào? | hỗn hợp |  |
| BR-78 | A1-Q07.20 | Khi nào được xóa kho? | V1 |  |
| BR-79 | A1-Q07.21 | Khi tạo chi nhánh có bật quản lý kho, thiết lập kho thế nào? | hỗn hợp |  |
| BR-81 | A1-Q07.23 | Chi nhánh có được mua trực tiếp từ nhà cung cấp bên ngoài không? | hỗn hợp |  |
| BR-82 | A1-Q07.24 | Tạo yêu cầu cấp hàng nội bộ bằng cách nào? | hỗn hợp |  |
| BR-84 | A1-Q07.26 | Khi kho tổng không đủ hàng thì xử lý thế nào? | hỗn hợp |  |
| BR-87 | A1-Q07.29 | Có tạo cấp kho tổng riêng biệt không? | V1 |  |
| BR-476 | A3-Q02.4 | Ai quản lý kho và ghi nhận nhập xuất? | hỗn hợp |  |
| BR-485 | A3-Q03.5 | Chi nhánh nhận hàng được xem gì? | V1 |  |
| BR-489 | A3-Q03.9 | Ai có quyền chuyển dữ liệu giữa hai phạm vi? | V1 |  |
| BR-504 | A3-Q05.7 | Warehouse Manager có trực tiếp ghi nhận nhập xuất không? | V1 |  |
| BR-505 | A3-Q05.8 | Inventory Staff được tra cứu gì? | V1 |  |
| BR-506 | A3-Q05.9 | Accountant được xuất gì? | V1 |  |
| BR-523 | A4-Q01.3 | Nguyên liệu, đơn vị tính và nhà cung cấp lưu ở đâu? | hỗn hợp |  |
| BR-524 | A4-Q01.4 | Ai duy trì danh mục dùng chung? | hỗn hợp |  |
| BR-525 | A4-Q01.5 | Chứng từ giữa hai đơn vị do ai quản lý? | V1 |  |
| BR-529 | A4-Q02.3 | Chi nhánh thấy gì về tồn của kho cấp hàng? | hỗn hợp |  |
| BR-533 | A4-Q02.7 | Sửa danh mục dùng chung ảnh hưởng nơi đang dùng thế nào? | V1 |  |
| BR-590 | A7-Q01.2 | Phải xử lý gì trước khi lưu trữ chi nhánh? | V1 |  |
| BR-591 | A7-Q01.3 | Ai được lưu trữ chi nhánh? | hỗn hợp |  |
| BR-592 | A7-Q01.4 | Quyền của nhân viên tại quán đó ra sao? | V1 |  |
| BR-593 | A7-Q01.5 | Ai xem được dữ liệu của chi nhánh đã lưu trữ? | V1 |  |
| BR-594 | A7-Q01.6 | Chi nhánh đã lưu trữ mở lại thế nào? | V1 |  |
| BR-595 | A7-Q01.7 | Lưu trữ thương hiệu thế nào? | hỗn hợp |  |
| BR-643 | B1-Q01.7 | Hàng bán sẵn liên quan đến tồn kho thế nào? | V1 |  |
| BR-651 | B3-Q01.1 | V1 hỗ trợ những combo nào? | hỗn hợp |  |
| BR-652 | B3-Q01.2 | Một ô lựa chọn gồm gì? | hỗn hợp |  |
| BR-653 | B3-Q01.3 | Tính giá combo thế nào? | V1 |  |
| BR-654 | B3-Q01.4 | Chia doanh thu cho từng món thế nào? | V1 |  |
| BR-655 | B3-Q01.5 | Một thành phần hết hàng thì sao? | V1 |  |
| BR-656 | B3-Q01.6 | Chế biến và hủy combo thế nào? | V1 |  |
| BR-662 | B4-Q01.6 | Khách có xem được menu trong V1 không? | hỗn hợp |  |
| BR-666 | B5-Q01.4 | Đổi giá nhiều món cùng lúc thế nào? | hỗn hợp |  |
| BR-670 | B5-R02 | Phát hiện giá combo lỗi thời thế nào? | V1 |  |
| BR-714 | E3-Q01.1 | V1 theo dõi những quỹ nào? | hỗn hợp |  |
| BR-715 | E3-Q01.2 | Ai lập và duyệt phiếu chi? | hỗn hợp |  |
| BR-716 | E3-Q01.3 | Phân nhóm chi phí thế nào? | hỗn hợp |  |
| BR-717 | E3-Q01.4 | Tiền mặt đi đâu sau khi đóng ca? | V1 |  |
| BR-718 | E3-Q01.5 | Có bắt buộc chứng từ kèm theo không? | hỗn hợp |  |
| BR-719 | E3-Q01.6 | Sửa phiếu sai thế nào? | V1 |  |
| BR-720 | E3-Q01.7 | V1 có chi phí định kỳ như tiền thuê nhà không? | hỗn hợp |  |
| BR-721 | E4-Q01.1 | V1 có theo dõi nợ nhà cung cấp không? | hỗn hợp |  |
| BR-722 | E4-Q01.2 | Trả nợ nhà cung cấp thế nào? | V1 |  |
| BR-724 | E4-Q01.4 | Đối chiếu chuyển khoản với ngân hàng thế nào? | hỗn hợp |  |
| BR-725 | E4-Q01.5 | Xử lý phí thẻ và ví thế nào? | hỗn hợp |  |
| BR-726 | E4-Q01.6 | Có khóa sổ tháng không? | V1 |  |
| BR-727 | E4-Q01.7 | V1 cung cấp file nào cho kế toán? | hỗn hợp |  |
| BR-730 | F1-Q01.1 | V1 theo dõi những loại hàng nào? | hỗn hợp |  |
| BR-731 | F1-Q01.2 | Quy đổi đơn vị mua thế nào? | V1 |  |
| BR-732 | F1-Q01.3 | Tính giá vốn thế nào? | hỗn hợp |  |
| BR-733 | F1-Q01.4 | V1 có theo dõi hạn dùng không? | hỗn hợp |  |
| BR-734 | F1-Q01.5 | Kho biết hàng sắp hết bằng cách nào? | hỗn hợp |  |
| BR-735 | F1-Q01.6 | Hàng giao đến chưa có trong danh mục thì sao? | V1 |  |
| BR-736 | F2-Q01.1 | Những gì có công thức? | hỗn hợp |  |
| BR-737 | F2-Q01.2 | Món nào cũng phải có công thức không? | V1 |  |
| BR-738 | F2-Q01.3 | Trừ tồn khi nào? | V1 |  |
| BR-739 | F2-Q01.4 | Hủy món đã gửi thì tồn kho ra sao? | V1 |  |
| BR-740 | F2-Q01.5 | Số ghi nhận không đủ khi đang bán thì sao? | V1 |  |
| BR-741 | F2-Q01.6 | Đổi công thức thì sao? | hỗn hợp |  |
| BR-742 | F2-Q01.7 | V1 có hiện giá vốn của món không? | hỗn hợp |  |
| BR-743 | F2-Q01.8 | Ly mang đi xử lý thế nào? | V1 |  |
| BR-744 | F3-Q01.1 | Ghi nhận hàng mua thế nào? | hỗn hợp |  |
| BR-745 | F3-Q01.2 | Ai nhập giá mua? | V1 |  |
| BR-746 | F3-Q01.3 | Hóa đơn lệch với hàng thì sao? | V1 |  |
| BR-747 | F3-Q01.4 | Mua chợ bằng tiền mặt ghi thế nào? | V1 |  |
| BR-748 | F3-Q01.5 | Yêu cầu cấp hàng có cần duyệt tại chi nhánh không? | hỗn hợp |  |
| BR-749 | F3-Q01.6 | Kho tổng không đủ hàng thì sao? | hỗn hợp |  |
| BR-750 | F3-Q01.7 | Chi nhánh nhận ít hơn số đã gửi thì sao? | V1 |  |
| BR-751 | F3-Q01.8 | Trả hàng nhà cung cấp và phiếu nhập sai xử lý thế nào? | V1 |  |
| BR-752 | F4-Q01.1 | Kiểm kê hàng nào và khi nào? | hỗn hợp |  |
| BR-753 | F4-Q01.2 | Người kiểm có thấy số trên hệ thống không? | V1 |  |
| BR-754 | F4-Q01.3 | Có bán hàng trong lúc kiểm được không? | V1 |  |
| BR-755 | F4-Q01.4 | Khi nào chênh lệch làm thay đổi tồn? | hỗn hợp |  |
| BR-756 | F4-Q01.5 | Hàng hỏng hoặc đổ ghi thế nào? | V1 |  |
| BR-757 | F4-Q01.6 | Phiếu hao hụt có cần duyệt không? | V1 |  |
| BR-758 | F4-Q01.7 | Hàng không có công thức như khăn giấy tính mức dùng thế nào? | V1 |  |
| BR-759 | F4-Q01.8 | Báo cáo sử dụng hiện những gì? | hỗn hợp |  |
| BR-760 | F4-R01 | Kho có số tồn đầu tiên bằng cách nào? | V1 |  |
| BR-761 | F4-R02 | Có được chuyển hàng giữa hai kho khác chủ thể pháp lý không? | hỗn hợp |  |
| BR-762 | F4-R03 | Chứng từ được nhập sau khi kiểm kê thì sao? | V1 |  |
| BR-765 | G1-Q01.3 | Khuyến mãi như happy hour xử lý thế nào? | hỗn hợp |  |
| BR-770 | H1-Q01.2 | Đơn GrabFood và ShopeeFood ghi thế nào? | hỗn hợp |  |
| BR-772 | H1-Q01.4 | V1 có website thương hiệu không? | hỗn hợp |  |
| BR-777 | I1-Q01.3 | V1 có tính lương không? | hỗn hợp |  |
| BR-779 | I1-Q01.5 | Người quản lý nhiều chi nhánh thấy việc cần quyết định bằng cách nào? | V1 |  |
| BR-781 | I1-Q01.7 | V1 có quản lý thiết bị và sửa chữa không? | hỗn hợp |  |
| BR-783 | J1-Q01.2 | Đơn nền tảng được tính thế nào? | V1 |  |
| BR-785 | J1-Q01.4 | So sánh chi nhánh thế nào? | hỗn hợp |  |
| BR-788 | J1-Q01.7 | V1 có hiện lãi, lỗ không? | hỗn hợp |  |
| BR-799 | J3-R01 | Nền tảng giao hàng hủy hoặc hoàn tiền một đơn thì sao? | V1 |  |
| BR-800 | J3-R02 | Người quản lý hai chi nhánh có so sánh được không? | V1 |  |
| BR-801 | J3-R03 | File bán hàng có khớp với báo cáo bán hàng không? | V1 |  |

## Đợt 3

| BR | Quyết định | Câu hỏi | Loại | Test |
|---|---|---|---|---|
| BR-308 | A2-Q02.33 | Khi người dùng rời khỏi doanh nghiệp, hồ sơ được xử lý thế nào? | V1 |  |
| BR-309 | A2-Q02.34 | Có hỗ trợ yêu cầu chỉnh sửa, tải xuống hoặc xóa dữ liệu cá nhân không? | V1 |  |
| BR-535 | A4-Q03.2 | Bộ phận hỗ trợ xem dữ liệu kinh doanh thế nào? | hỗn hợp |  |
| BR-536 | A4-Q03.3 | Nền tảng có được truy cập khẩn cấp khi chưa có đồng ý không? | V1 |  |
| BR-537 | A4-Q03.4 | Bộ phận hỗ trợ có được sửa dữ liệu thay doanh nghiệp không? | V1 |  |
| BR-538 | A4-Q03.5 | Ai được xuất toàn bộ dữ liệu doanh nghiệp? | V1 |  |
| BR-539 | A4-Q03.6 | Bản xuất toàn bộ gồm gì? | hỗn hợp |  |
| BR-541 | A4-R01 | Đầu mối chủ sở hữu xác nhận thế nào khi không có tài khoản? | V1 |  |
| BR-596 | A7-Q02.1 | Khi nào nền tảng được tạm ngưng doanh nghiệp? | V1 |  |
| BR-597 | A7-Q02.2 | Tạm ngưng vì quá hạn phí diễn ra thế nào? | hỗn hợp |  |
| BR-598 | A7-Q02.3 | Khi có sự cố bảo mật thì sao? | V1 |  |
| BR-599 | A7-Q02.4 | Ai được đóng doanh nghiệp? | V1 |  |
| BR-600 | A7-Q02.5 | Phải làm gì trước khi đóng? | hỗn hợp |  |
| BR-601 | A7-Q02.6 | Có thời gian chờ không? | V1 |  |
| BR-602 | A7-Q02.7 | Tài khoản của nhân viên ra sao? | V1 |  |
| BR-603 | A7-Q03.1 | Ai quyết định giữ dữ liệu bao lâu? | hỗn hợp |  |
| BR-604 | A7-Q03.2 | Giữ chứng từ tài chính bao lâu khi doanh nghiệp còn hoạt động? | V1 |  |
| BR-605 | A7-Q03.3 | Dữ liệu của nhân viên đã nghỉ ra sao? | V1 |  |
| BR-606 | A7-Q03.4 | Ai xử lý yêu cầu xóa dữ liệu của một người? | hỗn hợp |  |
| BR-607 | A7-Q03.5 | Dữ liệu của doanh nghiệp đã đóng ra sao? | V1 |  |
| BR-609 | A7-Q03.7 | Việc xóa thực hiện thế nào? | hỗn hợp |  |
| BR-610 | A7-R01 | Tài khoản cá nhân không ai dùng xử lý ra sao? | V1 |  |
| BR-611 | A7-R02 | Lệnh giữ lại kéo dài bao lâu? | V1 |  |
| BR-612 | A7-R03 | Doanh nghiệp không bao giờ thanh toán thì sao? | V1 |  |
| BR-616 | A8-Q01.4 | Giữ nhật ký bao lâu? | V1 |  |
| BR-622 | A8-Q02.3 | Khôi phục doanh nghiệp mất quản trị viên duy nhất thế nào? | hỗn hợp |  |
| BR-623 | A8-Q02.4 | Có giữ bản chụp giấy tờ tùy thân không? | V1 |  |
| BR-624 | A8-Q02.5 | Hai người cùng nhận là chủ doanh nghiệp thì sao? | V1 |  |
| BR-631 | A8-Q03.5 | Báo cho doanh nghiệp khi ngừng dịch vụ thế nào? | V1 |  |
| BR-635 | A8-R02 | Việc khóa khi tranh chấp có bị lạm dụng không? | V1 |  |
| BR-794 | J3-Q01.1 | Phí tính theo gì? | V1 |  |
| BR-795 | J3-Q01.2 | V1 có mấy gói? | hỗn hợp |  |
| BR-796 | J3-Q01.3 | Có dùng thử không? | V1 |  |
| BR-797 | J3-Q01.4 | Thu phí thế nào? | hỗn hợp |  |
| BR-798 | J3-Q01.5 | Chi nhánh nào bị tính phí? | hỗn hợp |  |
| BR-802 | J3-R04 | Dùng thử xong mà không ký dịch vụ thì sao? | V1 |  |
| BR-804 | A8-R05 | Thời gian chờ đóng ra sao khi khóa vì tranh chấp? | V1 |  |
| BR-805 | A8-R06 | Khóa vì tranh chấp có hoãn việc đóng do chưa trả phí không? | V1 |  |
| BR-806 | A8-R07 | Yêu cầu khôi phục quản trị viên ra sao khi khóa vì tranh chấp? | V1 |  |
| BR-807 | A8-R08 | Doanh nghiệp đang bị hạn chế có được yêu cầu đóng không? | V1 |  |
| BR-808 | A8-R09 | Truy cập khẩn cấp có thay quyền hỗ trợ đã cấp không? | V1 |  |
