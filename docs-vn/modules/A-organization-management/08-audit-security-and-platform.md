# A.8 — Kiểm soát, bảo mật và quản trị nền tảng

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.8 tập hợp các câu hỏi mà những chủ đề khác để lại cho quản trị nền tảng. A.8 không mở lại nội dung phải loại khỏi nhật ký (BR-463, BR-515), quyền hỗ trợ (BR-535), truy cập khẩn cấp (BR-536) hay việc chặn khi có sự cố (BR-598).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| A8-Q01 | Ghi nhật ký những gì, ai đọc và giữ bao lâu? | Đã chốt · BR-613–BR-619 |
| A8-Q02 | Vai trò nào vận hành nền tảng, xử lý khôi phục và tranh chấp sở hữu thế nào? | Đang thảo luận |
| A8-Q03 | Xử lý sự cố, sao lưu và phục hồi dịch vụ thế nào? | Dự kiến |

## A8-Q01 — Nhật ký kiểm soát · **V1 + Enhance**

### A8-Q01.1 — Ai đọc nhật ký của doanh nghiệp?

**B.** Hiển thị nhật ký theo vai trò và phạm vi, theo bảng dưới. Đọc được một dòng nhật ký về giao dịch không cấp quyền mở toàn bộ chứng từ hoặc báo cáo. Nhân viên nền tảng chỉ đọc nhật ký của doanh nghiệp qua BR-535 hoặc BR-536.

| Người đọc | Nội dung |
|---|---|
| Organization Admin | Đăng nhập, phân quyền, bảo mật, cấu hình doanh nghiệp, xuất dữ liệu, truy cập của nền tảng |
| Brand Admin | Thay đổi thương hiệu, menu và giá trong phạm vi |
| Branch Manager | Hủy món, hoàn tiền, ca và tạm dừng tại chi nhánh |
| Accountant | Thay đổi chứng từ tài chính trong phạm vi |
| Mỗi người dùng | Hoạt động đăng nhập của chính mình |

> **V1** · Vai trò hiện có theo phạm vi · **Enhance** · vai trò kiểm soát viên riêng

### A8-Q01.2 — Có sửa hoặc xóa được nhật ký không?

**B.** Không ai được sửa hoặc xóa sớm nhật ký, kể cả Organization Admin và nhân viên nền tảng. Đính chính bằng một dòng mới. Nhật ký chỉ tự động bị xóa khi hết hạn lưu, trừ khi đang có lệnh giữ lại.

> **V1**

### A8-Q01.3 — V1 ghi những sự kiện nào?

**B.** Ghi một danh sách cố định các sự kiện quan trọng, theo bảng dưới. Mỗi dòng theo BR-515, nêu người thực hiện, thời gian, phạm vi và kết quả. Từng module bổ sung sự kiện quan trọng của mình vào danh sách.

| Nhóm | Sự kiện |
|---|---|
| Truy cập | Đăng nhập, thất bại, đổi mật khẩu, thêm hoặc xóa MFA |
| Phân quyền | Cấp, thu hồi, đình chỉ, ngoại lệ quản trị viên duy nhất |
| Cấu hình | Giá, món được bán, giờ hoạt động, tiền tệ |
| Tiền | Hủy món, hoàn tiền, chênh lệch ca, tiền ra vào ngăn kéo, tự xác nhận |
| Kho | Điều chỉnh tồn, chênh lệch khi nhận, hao hụt |
| Dữ liệu | Xem trường nhạy cảm, xuất file, xóa theo hạn, lệnh giữ lại |
| Nền tảng | Quyền hỗ trợ, truy cập khẩn cấp, tạm ngưng, đóng |

> **V1**

### A8-Q01.4 — Giữ nhật ký bao lâu?

**B.** Giữ nhật ký truy cập và bảo mật 2 năm. Giữ lịch sử thay đổi của chứng từ bằng thời hạn của chính chứng từ đó theo BR-603. Các thời hạn này cũng chờ rà soát pháp lý. Sau khi doanh nghiệp đóng, nhật ký theo BR-607.

> **V1**

### A8-Q01.5 — Nhật ký hiện gì về một thay đổi?

**B.** Hiện giá trị cũ và mới, che dữ liệu cá nhân và thay dữ liệu L4 bằng ghi chú đã thay đổi. Các ví dụ dưới đây áp dụng cho mọi người đọc. Không lưu giá trị đầy đủ trong nhật ký.

| Thay đổi | Hiển thị |
|---|---|
| Giá bán | 30.000đ → 3.000đ |
| Điện thoại cá nhân | `******6789` → `******1234` |
| CCCD | Đã thay đổi |

> **V1**

### A8-Q01.6 — Có xuất được nhật ký không?

**B.** Chỉ Organization Admin được xuất nhật ký, theo khoảng thời gian đã chọn và có xác minh riêng. File xuất che dữ liệu như trên màn hình và việc xuất cũng được ghi lại. Người đọc khác chỉ xem và lọc trên màn hình.

> **V1** · Xuất file · **Enhance** · gửi nhật ký sang hệ thống khác

### A8-Q01.7 — Sự kiện nào gửi cảnh báo?

**B.** Gửi các cảnh báo cố định dưới đây cho mọi Organization Admin. Khi doanh nghiệp chỉ có một quản trị viên, gửi thêm cho đầu mối chủ sở hữu, vì tài khoản đó có thể là tài khoản bị chiếm. Cảnh báo không chứa dữ liệu kinh doanh. Không ai trong doanh nghiệp tắt được các cảnh báo này.

| Cảnh báo | Ví dụ |
|---|---|
| Quản trị viên | Thêm hoặc gỡ Organization Admin |
| Bảo mật đăng nhập | Xóa MFA hoặc dùng thiết bị mới trên tài khoản quản trị |
| Ngoại lệ | Dùng ngoại lệ quản trị viên duy nhất |
| Thao tác lớn | Yêu cầu xuất toàn bộ hoặc đóng doanh nghiệp |
| Nền tảng | Mở truy cập khẩn cấp |

> **V1** · Cảnh báo cố định · **Enhance** · cảnh báo do doanh nghiệp chọn và phát hiện bất thường

## A8-Q02 — Nhân sự nền tảng, khôi phục và tranh chấp · Đang thảo luận

Các phương án dưới đây là đề xuất. Chưa có nội dung nào là yêu cầu đã chốt.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| A8-Q02.1 | V1 cần những vai trò nền tảng nào? | Một vai trò Platform Admin | Platform Admin, Hỗ trợ và Người duyệt | Vai trò chi tiết cho từng việc |
| A8-Q02.2 | Ai bổ nhiệm nhân sự nền tảng? | Một Platform Admin tự quyết | Platform Admin đề xuất, người khác duyệt | Sửa thẳng trong cơ sở dữ liệu |
| A8-Q02.3 | Khôi phục doanh nghiệp mất quản trị viên duy nhất thế nào? | Gọi điện là đủ | Đầu mối chủ sở hữu xác nhận, bằng chứng khớp, hai người của nền tảng và chờ 24 giờ | Yêu cầu qua email |
| A8-Q02.4 | Có giữ bản chụp giấy tờ tùy thân không? | Giữ vĩnh viễn | Dùng để kiểm tra, xóa 30 ngày sau khi xong việc, chỉ giữ kết quả | Không bao giờ yêu cầu giấy tờ |
| A8-Q02.5 | Hai người cùng nhận là chủ doanh nghiệp thì sao? | Ai yêu cầu trước được trước | Khóa thao tác ảnh hưởng lớn, vẫn cho kinh doanh hằng ngày và chờ bằng chứng pháp lý | Tạm ngưng cả doanh nghiệp |
| A8-Q02.6 | Sửa dữ liệu hỏng do lỗi phần mềm thế nào? | Lập trình viên sửa thẳng cơ sở dữ liệu | Có phương án sửa, người khác duyệt, chạy thử trên bản sao, ghi nhật ký và thông báo | Không bao giờ sửa |
| A8-Q02.7 | Người dùng mất cả điện thoại lẫn mã khôi phục thì sao? | Organization Admin đặt lại | Doanh nghiệp xác nhận đúng người, nền tảng xác minh, chờ 24 giờ rồi đặt lại | Tạo tài khoản mới |

Vai trò nền tảng đề xuất cho A8-Q02.1:

| Vai trò | Được làm | Không được làm |
|---|---|---|
| Platform Admin | Tạo, tạm ngưng và đóng doanh nghiệp theo quy tắc, đề xuất nhân sự | Mặc định xem dữ liệu kinh doanh hoặc tự duyệt yêu cầu của mình |
| Hỗ trợ (Support) | Hướng dẫn người dùng, dùng quyền hỗ trợ được cấp | Sửa dữ liệu kinh doanh, mở truy cập khẩn cấp |
| Người duyệt (Reviewer) | Duyệt truy cập khẩn cấp, khôi phục, sửa dữ liệu và bổ nhiệm nhân sự | Tự duyệt yêu cầu của mình |

Một người được giữ nhiều vai trò, nhưng mọi việc cần duyệt đều phải có hai người khác nhau.

**Enhance** · Nhóm hỗ trợ theo khu vực, quyền tạm thời cho nhân sự, xác minh danh tính điện tử và công cụ quản lý vụ việc.
