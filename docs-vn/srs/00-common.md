# SRS · Phần chung

[Thứ tự đọc](../README.md) · [Bảng đối chiếu yêu cầu](traceability.md) · [BRD](../BRD.md) · [Thiết kế kỹ thuật](../technical-design.md) · [Ứng dụng](../product-architecture.md)

**Trạng thái: chủ sản phẩm đã duyệt, gồm cả các giá trị tại SRS-0.9.** Dùng nội bộ. Chưa có phần nào được xây dựng hoặc kiểm thử.

## SRS-0.1 — Cách dùng bộ tài liệu

| Tài liệu | Trả lời câu hỏi |
|---|---|
| [BRD](../BRD.md) | Quy tắc nghiệp vụ nào được áp dụng |
| SRS | Người dùng thấy gì, nhập gì và nhận lại gì, theo từng bước |
| [Thiết kế kỹ thuật](../technical-design.md) | Hệ thống được xây thế nào |
| [Bảng đối chiếu yêu cầu](traceability.md) | Phần nào xây và kiểm thử từng quy tắc |

- Phần chung áp dụng cho mọi màn hình và API. Mỗi phần xây dựng 1–9 có SRS riêng, được chủ sản phẩm duyệt cùng mockup trước khi viết mã (T1-Q04). Phần 0 theo phần chung này và thiết kế kỹ thuật.
- SRS dẫn mã BR và không chép lại quy tắc. Khi các tài liệu khác nhau, BRD được ưu tiên. Agent phát hiện mâu thuẫn hoặc thiếu quy tắc thì dừng lại và hỏi.
- Chỉ xây V1. Với BR hỗn hợp, chỉ phần ghi sau **V1** có hiệu lực, dù các câu đầu mô tả nhiều hơn.
- Trước khi viết SRS của một phần, các BR của phần đó được dọn lại: nêu riêng nội dung V1 và bổ sung tình huống nghiệm thu còn thiếu. Không đổi mã, không gộp hay bỏ quy tắc nào.

### Mẫu mô tả một chức năng

| Mục | Nội dung |
|---|---|
| Mã và tên | SRS-5.3 · Thu tiền mặt |
| Quy tắc | Các mã BR |
| Ai làm | Vai trò, tùy chọn duyệt và phạm vi |
| Điều kiện trước | Điều phải đúng từ trước |
| Các bước | Người dùng làm gì và hệ thống trả lời gì |
| Trường nhập | Kiểu, có bắt buộc không, giới hạn |
| Lỗi | Từng trường hợp lỗi, thông báo và điều được giữ nguyên |
| Kết quả | Trạng thái mới, nhật ký và thông báo |
| Kiểm thử | Ví dụ có số cụ thể |

## SRS-0.2 — Người dùng và chức năng của đợt 1

Vai trò luôn đi kèm phạm vi (BR-471). Quyền duyệt là tùy chọn, không phải vai trò (BR-516). Mỗi người chỉ thấy chức năng thuộc vai trò của mình, và máy chủ từ chối mọi chức năng khác (BR-472).

| Chức năng | Ai làm | Quy tắc |
|---|---|---|
| Tạo doanh nghiệp và quản trị viên đầu tiên | Platform Admin | BR-02, BR-06, BR-310 |
| Tài khoản, vai trò, tùy chọn, bảo mật, tài khoản nhận tiền | Organization Admin | BR-473, BR-490, BR-516, BR-702 |
| Hồ sơ và phân công nhân viên | HR | BR-475, BR-542 |
| Lời mời | Organization Admin, hoặc HR có tùy chọn được ủy quyền | BR-311, BR-487, BR-812 |
| Tên và logo thương hiệu | Brand Admin | BR-550 |
| Tạo và kích hoạt chi nhánh | Organization Admin, hoặc Brand Admin có tùy chọn được ủy quyền | BR-34, BR-560 |
| Giờ mở cửa, giờ chốt ngày, hình thức phục vụ, bàn, khu pha chế, tạm dừng | Branch Manager | BR-550, BR-569, BR-583, BR-693 |
| Món, size, tùy chọn, đề xuất giá | Product Manager | BR-477, BR-550 |
| Tạm dừng món, size hoặc tùy chọn tại chi nhánh | Branch Manager | BR-502, BR-648 |
| Tạo đơn, đánh dấu món đã xong | Service Staff, Cashier | BR-565, BR-568 |
| Ca, thanh toán, biên nhận | Cashier | BR-565, BR-573, BR-697 |
| Duyệt giá | Người có tùy chọn duyệt giá | BR-553 |
| Duyệt hủy món, giảm giá, hoàn tiền, chênh lệch ca | Người có tùy chọn tương ứng tại chi nhánh | BR-570, BR-575, BR-587, BR-675 |
| Đánh dấu khoản chưa thu được | Accountant, Branch Manager | BR-705 |
| Tổng kết ngày của chi nhánh | Branch Manager | BR-585, BR-782 |
| Xem báo cáo trên màn hình | Người được xem doanh thu, trong phạm vi | BR-507, BR-530, BR-782 |
| Bật hóa đơn điện tử, chủ thể pháp lý | Organization Admin | BR-10, BR-707 |
| Đề xuất thiết lập thuế, sửa hóa đơn | Accountant | BR-710, BR-712 |

## SRS-0.3 — Hành vi chung của mọi màn hình

| Mã | Hành vi | Quy tắc |
|---|---|---|
| SRS-0.3.1 | Thanh trên cùng hiện doanh nghiệp, chi nhánh và người dùng. Nút chuyển khu vực chỉ hiện khi có nhiều khu vực | PA-Q02 |
| SRS-0.3.2 | Mỗi danh sách và biểu mẫu có năm trạng thái: đang tải, trống kèm việc nên làm tiếp, có nội dung, lỗi kèm nút thử lại, và không có quyền | |
| SRS-0.3.3 | Không hiện chức năng không có quyền. Liên kết trực tiếp đến đó nhận cùng câu trả lời như bản ghi không tồn tại | BR-472, BR-510 |
| SRS-0.3.4 | Khi người khác đã đổi cùng bản ghi, việc lưu bị từ chối. Màn hình hiện giá trị hiện tại, ai đổi và lúc nào, đồng thời giữ nội dung người dùng đã nhập | BR-554 |
| SRS-0.3.5 | Khi mất kết nối, một thanh báo luôn hiện kèm giờ cập nhật cuối. Các nút gửi dữ liệu bị chặn, và không lưu gì để gửi sau | BR-462, BR-582, BR-695 |
| SRS-0.3.6 | Sau lần gửi chưa rõ kết quả, màn hình hỏi máy chủ kết quả của cùng mã thao tác trước, rồi mới cho gửi lại | BR-462, BR-676 |
| SRS-0.3.7 | Thao tác khó hoàn tác nêu đúng đối tượng và số tiền khi hỏi xác nhận. Nút dùng động từ, ví dụ "Hoàn 27.000đ" | |
| SRS-0.3.8 | Trước khi hết phiên, cảnh báo cho phép người dùng ở lại trong giới hạn. Đăng nhập lại xong, người dùng quay về màn hình cũ nếu vẫn còn quyền | BR-458–BR-459 |
| SRS-0.3.9 | Không dùng riêng màu để báo trạng thái. Luôn có chữ hoặc biểu tượng đi kèm | |
| SRS-0.3.10 | Mọi thứ dùng được bằng bàn phím, và mỗi trường có nhãn nhìn thấy được | |

## SRS-0.4 — Nhập và hiển thị

| Loại | Quy tắc |
|---|---|
| Tiền | Số nguyên đồng. Hiện dạng `65.000đ`, có dấu trừ với số âm. Từ chối chữ và số thập phân |
| Ngày giờ | `23/12/2026` và `14:05` theo múi giờ của doanh nghiệp (BR-556). Ghi rõ ngày kinh doanh khi khác ngày trên lịch |
| Văn bản | Bỏ khoảng trắng ở hai đầu. Cho phép chữ tiếng Việt ở mọi nơi, trừ tên đăng nhập |
| Tìm kiếm | Không phân biệt dấu và chữ hoa, chữ thường (BR-657). Số điện thoại, email và tên đăng nhập đã mã hóa chỉ khớp khi nhập đầy đủ (T1-Q02.3) |
| Số điện thoại | Nhập theo cách viết thông thường ở Việt Nam và lưu theo một dạng quốc tế. Hiện dạng che khi không có quyền xem (BR-509–BR-510) |
| Lý do | Bắt buộc khi quy tắc yêu cầu. Chọn từ danh sách cố định trước, có ô nhập tự do cho mục "khác" |
| Trường bắt buộc | Đánh dấu trên nhãn. Lỗi hiện cạnh trường, và có phần tóm tắt khi có nhiều lỗi |

## SRS-0.5 — Lỗi và thông báo

Thông báo cho biết chuyện gì đã xảy ra, điều gì được giữ nguyên và cần làm gì tiếp. Không hiện chi tiết kỹ thuật hoặc tiết lộ dữ liệu bị ẩn có tồn tại. Mỗi lỗi có mã yêu cầu để bộ phận hỗ trợ tra cứu.

| Mã | Khi nào | Thông báo trong ứng dụng | HTTP |
|---|---|---|---:|
| `signed_out` | Phiên đã hết | Phiên làm việc đã hết. Hãy đăng nhập lại để tiếp tục. | 401 |
| `verify_again` | Cần xác minh riêng (BR-511–BR-512) | Hãy xác minh lại để tiếp tục. | 403 |
| `not_found` | Bản ghi không tồn tại hoặc nằm ngoài quyền của người dùng | Không tìm thấy nội dung này hoặc bạn không có quyền xem. | 404 |
| `not_allowed` | Người dùng xem được bản ghi nhưng không được làm thao tác này | Bạn không có quyền thực hiện thao tác này. | 403 |
| `invalid_input` | Trường bị thiếu hoặc sai | Hãy kiểm tra lại các ô được đánh dấu. | 422 |
| `changed` | Bản ghi đã có phiên bản mới hơn | Nội dung vừa được người khác thay đổi. Hãy xem lại trước khi lưu. | 409 |
| `wrong_state` | Trạng thái không còn cho phép thao tác | Không thực hiện được vì trạng thái đã thay đổi. | 409 |
| `repeated_id` | Cùng mã thao tác nhưng khác nội dung | Yêu cầu bị trùng mã. Hãy tải lại trang và thử lại. | 409 |
| `too_many` | Thử quá nhiều lần (BR-422) | Bạn đã thử quá nhiều lần. Hãy chờ rồi thử lại. | 429 |
| `read_only` | Doanh nghiệp đang chỉ xem (BR-597, đợt 3) | Doanh nghiệp đang ở chế độ chỉ xem. | 403 |
| `system_error` | Lỗi khác | Có lỗi xảy ra. Thao tác chưa được xác nhận. Hãy kiểm tra lại trước khi thử lại. | 500 |

Mỗi phần bổ sung thông báo riêng vào bảng này, ví dụ các món đã đổi khi một lần thanh toán bị từ chối (BR-691).

## SRS-0.6 — Yêu cầu chất lượng

| Chủ đề | Yêu cầu | Nguồn | Kiểm tra ở phần |
|---|---|---|---:|
| Tốc độ | 95% yêu cầu được trả lời trong 0,5 giây với 3.000 người dùng giả lập, không mất hoặc trùng đơn nào | T1-Q01.10 | 9 |
| Cập nhật trực tiếp | Danh sách pha chế thay đổi trong 5 giây khi kết nối bình thường | BR-695 | 4 |
| Mất dữ liệu | Tối đa 15 phút | BR-628 | 9 |
| Khôi phục | Đơn hàng, thanh toán và ca hoạt động lại trong 4 giờ | BR-629 | 9 |
| Sao lưu | Liên tục và hằng ngày, được mã hóa, giữ ở nơi khác 30 ngày, khôi phục thử mỗi 90 ngày | BR-608, BR-630 | 9 |
| Cách ly | Không đường API hay truy vấn nào trả về dữ liệu của doanh nghiệp khác | BR-04, T1-Q02.1 | 0 và mọi phần |
| Dữ liệu cá nhân | Bản sao cơ sở dữ liệu không có giá trị cá nhân đọc được | BR-427 | 1 và mọi phần |
| Đăng nhập | MFA cho quyền nhạy cảm, giới hạn phiên theo vai trò | BR-444, BR-458, BR-813 | 1 |
| Nhật ký | Sự kiện quan trọng được ghi cùng thay đổi và không sửa được | BR-614–BR-615 | 0 và mọi phần |
| Màn hình | Dùng được ở 390, 1024 và 1440 px. Nút chính trên màn hình bán hàng cao ít nhất 48 px | PA-Q02.3 | mọi phần |

## SRS-0.7 — Quy ước API

- Một file OpenAPI mô tả mọi đường API. Mỗi đường nêu quyền cần có (T1-Q01).
- Doanh nghiệp lấy từ phiên đăng nhập, không lấy từ nội dung yêu cầu. Chi nhánh nằm trong địa chỉ hoặc nội dung và được kiểm tra theo phạm vi.
- Mọi yêu cầu làm đổi dữ liệu mang mã thao tác (T1-Q02.5). Mọi thay đổi trên bản ghi có sẵn mang phiên bản mà người dùng đã thấy.
- Tiền là số nguyên đồng. Thời gian gửi theo UTC, còn ngày kinh doanh gửi dạng ngày.
- Danh sách trả về theo trang, kèm dấu để lấy trang sau. Chỉ hiện tổng số khi người dùng được xem mọi dòng đã đếm.
- Bỏ qua giá, tổng tiền và quyền do ứng dụng gửi lên. Máy chủ tự tính (BR-668).

## SRS-0.8 — Kiểm thử

- Tên kiểm thử nghiệp vụ bắt đầu bằng mã BR, ví dụ `BR-691 payment is refused after an item is added`.
- Mỗi chức năng được thử với đúng vai trò, sai vai trò, chi nhánh khác và doanh nghiệp khác.
- Dữ liệu mẫu dùng quán "Mây Coffee" với chi nhánh CN01, CN02 và các nhân vật Lan, Nam, Hà. Không dùng người, số điện thoại hoặc tài khoản ngân hàng thật.
- Một phần chỉ xong khi mọi BR của phần đó trong [bảng đối chiếu](traceability.md) có ít nhất một kiểm thử đạt, và các điều kiện khác tại T1-Q04.2 được đáp ứng.
- Mã nguồn được viết theo TDD. [Cách kiểm thử](../tests/README.md) quy định vòng lặp, việc của từng agent và các danh sách test case.

## SRS-0.9 — Giá trị đã chốt

Chưa BR nào quy định các giá trị này. Chủ sản phẩm đã chốt.

| Mã | Chủ đề | Giá trị |
|---|---|---|
| SRS-0.9.1 | Ngôn ngữ của V1 | Chỉ tiếng Việt, mọi câu chữ đặt ở một nơi để thêm ngôn ngữ khác về sau |
| SRS-0.9.2 | Trình duyệt | Hai phiên bản lớn mới nhất của Chrome, Edge và Safari trên máy tính, Android và iPhone |
| SRS-0.9.3 | Giới hạn độ dài | Tên tối đa 100 ký tự, ghi chú món 200, lý do 200, mô tả 1.000 |
| SRS-0.9.4 | Số dòng mỗi trang | 50 |
| SRS-0.9.5 | Cảnh báo trước khi hết phiên | 2 phút |
| SRS-0.9.6 | Ảnh | JPG, PNG hoặc WebP tối đa 5 MB, máy chủ tự giảm kích thước |
| SRS-0.9.7 | Khả năng tiếp cận | WCAG 2.2 mức AA |
| SRS-0.9.8 | Độ lớn của phần 1 | Phần 1 chiếm 202 trong 398 quy tắc của đợt 1. Phần này được tách thành 1a, đăng nhập và tài khoản, và 1b, thành viên, lời mời và vai trò, mỗi phần có SRS và nghiệm thu riêng |
