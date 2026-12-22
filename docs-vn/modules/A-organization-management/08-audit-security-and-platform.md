# A.8 — Kiểm soát, bảo mật và quản trị nền tảng

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.8 tập hợp các câu hỏi mà những chủ đề khác để lại cho quản trị nền tảng. A.8 không mở lại nội dung phải loại khỏi nhật ký (BR-463, BR-515), quyền hỗ trợ (BR-535), truy cập khẩn cấp (BR-536) hay việc chặn khi có sự cố (BR-598).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| A8-Q01 | Ghi nhật ký những gì, ai đọc và giữ bao lâu? | Đang thảo luận |
| A8-Q02 | Vai trò nào vận hành nền tảng, xử lý khôi phục và tranh chấp sở hữu thế nào? | Dự kiến |
| A8-Q03 | Xử lý sự cố, sao lưu và phục hồi dịch vụ thế nào? | Dự kiến |

## A8-Q01 — Nhật ký kiểm soát · Đang thảo luận

Các phương án dưới đây là đề xuất. Chưa có nội dung nào là yêu cầu đã chốt.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| A8-Q01.1 | Ai đọc nhật ký của doanh nghiệp? | Mọi quản lý đọc tất cả | Theo phạm vi: Organization Admin đọc quản trị và bảo mật, Branch Manager đọc vận hành của quán | Chỉ nền tảng |
| A8-Q01.2 | Có sửa hoặc xóa được nhật ký không? | Organization Admin được dọn dẹp | Không ai sửa được, chỉ xóa khi hết hạn lưu | Nền tảng được sửa |
| A8-Q01.3 | V1 ghi những sự kiện nào? | Mọi lần bấm | Danh sách cố định các sự kiện quan trọng | Chỉ lỗi |
| A8-Q01.4 | Giữ nhật ký bao lâu? | 90 ngày | 2 năm với truy cập và bảo mật, bằng thời hạn của bản ghi với thay đổi chứng từ | Vĩnh viễn |
| A8-Q01.5 | Nhật ký hiện gì về một thay đổi? | Đầy đủ giá trị cũ và mới | Giá trị cũ và mới, che dữ liệu cá nhân và dữ liệu hạn chế | Chỉ biết có thay đổi |
| A8-Q01.6 | Có xuất được nhật ký không? | Ai xem được thì xuất được | Organization Admin, có xác minh riêng, việc xuất cũng được ghi lại | Không bao giờ |
| A8-Q01.7 | Sự kiện nào gửi cảnh báo? | Không có | Danh sách cố định, gửi thêm cho đầu mối chủ sở hữu khi chỉ có một quản trị viên | Hành vi bất thường do hệ thống tự phát hiện |

**Enhance** · Vai trò kiểm soát viên riêng, lưu bộ lọc, cảnh báo do doanh nghiệp chọn, phát hiện bất thường và gửi nhật ký sang hệ thống khác.
