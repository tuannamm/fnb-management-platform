# Test case · Phần 0 · Nền móng

[Cách kiểm thử](README.md) · [Bảng đối chiếu yêu cầu](../srs/traceability.md) · [Thiết kế kỹ thuật](../technical-design.md)

**Trạng thái: mọi test case đều có kiểm thử đạt. Chủ sản phẩm đã nghiệm thu phần 0 và phần này đã nằm trên `main`.**

29 test case bao phủ đủ 19 quy tắc của phần này.

## Cách ly và phạm vi

| Test | Quy tắc | Mức | Cho trước | Khi | Thì |
|---|---|---|---|---|---|
| TC-0.01 | BR-04, BR-521 | Cơ sở dữ liệu | Mây Coffee và Lá Tea mỗi nơi có một bản ghi | Tài khoản của ứng dụng đọc khi khai báo Mây Coffee | Chỉ trả về bản ghi của Mây Coffee |
| TC-0.02 | BR-04 | Cơ sở dữ liệu | Chưa khai báo doanh nghiệp | Đọc một bảng nghiệp vụ bất kỳ | Không trả về dòng nào |
| TC-0.03 | BR-04 | Cơ sở dữ liệu | Đã khai báo Mây Coffee | Sửa hoặc xóa bản ghi của Lá Tea theo mã | Không dòng nào thay đổi |
| TC-0.04 | BR-04 | Cơ sở dữ liệu | Đã khai báo Mây Coffee | Thêm dòng ghi doanh nghiệp là Lá Tea | Cơ sở dữ liệu từ chối |
| TC-0.05 | BR-04 | Cơ sở dữ liệu | Bản ghi cha thuộc Lá Tea | Một dòng của Mây Coffee liên kết đến đó | Cơ sở dữ liệu từ chối liên kết |
| TC-0.06 | BR-04 | Cơ sở dữ liệu | Một kết nối vừa phục vụ Mây Coffee | Cùng kết nối đó phục vụ Lá Tea | Không thấy gì của Mây Coffee |
| TC-0.07 | BR-07 | API | Nam sở hữu Mây Coffee và Bếp Nhà | Nam đang làm việc ở Mây Coffee và hỏi bản ghi của Bếp Nhà | Trả lời `not_found` |
| TC-0.08 | BR-522, BR-527 | API | Bản ghi do CN01 quản lý | Người có phạm vi CN02 hỏi bản ghi đó | Trả lời `not_found` |
| TC-0.09 | BR-488 | API | CN01 có 12 bản ghi, CN02 có 8 | Người có phạm vi CN01 lấy danh sách và tổng số | 12 dòng và tổng là 12 |
| TC-0.10 | BR-521 | Cơ sở dữ liệu | Lan đã tạo một bản ghi rồi nghỉ việc | Đọc bản ghi đó | Bản ghi vẫn thuộc đơn vị cũ và ghi Lan là người tạo |

## Quyền

| Test | Quy tắc | Mức | Cho trước | Khi | Thì |
|---|---|---|---|---|---|
| TC-0.11 | BR-472, BR-481 | Đơn vị | Một đường API được đăng ký mà thiếu quyền | Chạy kiểm tra | Kiểm tra báo lỗi và nêu tên đường đó |
| TC-0.12 | BR-472 | API | Người dùng không có quyền với một đường API | Gọi thẳng đường đó | Bị từ chối, dù màn hình đã ẩn chức năng |
| TC-0.13 | BR-471 | API | Người dùng được xem tại CN01 và được sửa tại CN02 | Người đó sửa bản ghi của CN01 | Bị từ chối, vì quyền của hai vai trò không bao giờ được ghép |
| TC-0.14 | BR-482, BR-483 | API | Vai trò được xem và sửa nhưng không được duyệt | Gọi thao tác duyệt | Bị từ chối với `not_allowed` |
| TC-0.15 | BR-472 | API | Một quyền bị thu hồi khi phiên đang mở | Yêu cầu kế tiếp đến | Bị từ chối mà không cần đăng nhập lại |
| TC-0.16 | BR-510 | API | Người dùng không được xem số điện thoại | Lấy bản ghi qua API | Câu trả lời chỉ có giá trị đã che |

## Mã hóa

| Test | Quy tắc | Mức | Cho trước | Khi | Thì |
|---|---|---|---|---|---|
| TC-0.17 | BR-427 | Cơ sở dữ liệu | Đã lưu tên, số điện thoại và email thử nghiệm | Xuất toàn bộ cơ sở dữ liệu | Không đọc được giá trị nào |
| TC-0.18 | BR-427 | Đơn vị | Một giá trị được mã hóa bằng khóa phiên bản 1 | Phiên bản 2 trở thành khóa hiện hành | Giá trị cũ vẫn mở được và giá trị mới dùng phiên bản 2 |
| TC-0.19 | BR-427 | Đơn vị | Cùng một email được lưu hai lần | So hai giá trị đã mã hóa | Chúng khác nhau, còn dấu vân tay giống nhau |
| TC-0.20 | BR-427 | Đơn vị | Một giá trị đã mã hóa bị chuyển sang bản ghi khác | Mở giá trị đó | Không mở được |

## Nhật ký

| Test | Quy tắc | Mức | Cho trước | Khi | Thì |
|---|---|---|---|---|---|
| TC-0.21 | BR-614 | Cơ sở dữ liệu | Đã có một dòng nhật ký | Tài khoản của ứng dụng sửa hoặc xóa dòng đó | Cơ sở dữ liệu từ chối cả hai |
| TC-0.22 | BR-615 | Cơ sở dữ liệu | Một thay đổi được lưu cùng dòng nhật ký | Lưu nhật ký bị lỗi | Thay đổi cũng không được lưu |
| TC-0.23 | BR-515 | API | Một yêu cầu bị từ chối | Đọc nhật ký | Có người, vai trò, thao tác và lý do, không có giá trị đã gửi |

## Gửi trùng và kết nối

| Test | Quy tắc | Mức | Cho trước | Khi | Thì |
|---|---|---|---|---|---|
| TC-0.24 | BR-462 | API | Thao tác đã lưu nhưng mất câu trả lời | Gửi lại cùng mã thao tác | Nhận kết quả đầu tiên và chỉ có một bản ghi |
| TC-0.25 | BR-462 | API | Một mã thao tác đã dùng | Gửi mã đó với nội dung khác | Bị từ chối với `repeated_id` |
| TC-0.26 | BR-462 | Cơ sở dữ liệu | Cùng một mã đến hai lần đúng một lúc | Cả hai cùng chạy | Chỉ có một bản ghi và cả hai nhận cùng kết quả |
| TC-0.27 | BR-462 | Trình duyệt | Mất kết nối | Người dùng bấm lưu | Việc gửi bị chặn, thanh báo hiện giờ cập nhật cuối và không lưu gì trên thiết bị |

## Ứng dụng

| Test | Quy tắc | Mức | Cho trước | Khi | Thì |
|---|---|---|---|---|---|
| TC-0.28 | BR-793 | Trình duyệt | Trình duyệt thuộc danh sách tại SRS-0.9.2 | Mở hai ứng dụng trống ở 390, 1024 và 1440 px | Khung ứng dụng dùng được mà không cần đăng ký thiết bị |
| TC-0.29 | BR-636 | API | Một chức năng của đợt 2 chưa được xây | Gọi địa chỉ của chức năng đó | Trả lời `not_found` |
