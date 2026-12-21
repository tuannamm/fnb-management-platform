# Phạm vi V1 để vận hành thực tế và các nâng cấp tùy chọn

**Đã chốt thay đổi phạm vi.** Loại ứng dụng POS chuyên dụng (APP-03 và M11) và xử lý ngoại tuyến trên mọi ứng dụng. Không đăng nhập, cấp quyền hay ghi giao dịch ngoại tuyến, không lưu giao dịch chờ phát lại. Giữ mã cũ để đối chiếu. Quyết định này thay thế các ví dụ trước và đề xuất A2-Q07 có liên quan.

**Ưu tiên phát hành đề xuất.** V1 là phần cần hoàn thành trước khi đưa các luồng đã chọn vào vận hành. Enhance chỉ xem xét lại nếu có nhu cầu thực tế, chưa cam kết phát triển. Với quyết định có cả hai nhãn, V1 chỉ làm phần ghi rõ dưới nhãn V1. Quy tắc gốc mô tả đích đến nếu triển khai tính năng. Mục đã loại không nằm trong Enhance.

## Cách đọc bản rà soát

Chọn nhóm bên dưới, sau đó xem ghi chú dưới từng câu trả lời trong [A.1](modules/A-organization-management/01-business-structure.md), [A.2](modules/A-organization-management/02-users-and-identity.md) hoặc [BRD](BRD.md). Mỗi quyết định chỉ tính một lần. Tình huống nghiệm thu áp dụng cùng giới hạn. Bản rà soát bao phủ các quyết định đã chốt đến A2-Q06. Các module chưa thảo luận vẫn đang mở.

- V1 phải cách ly doanh nghiệp, giới hạn quyền, lưu lịch sử, áp dụng MFA bắt buộc, thu hồi truy cập và mã hóa toàn bộ thông tin người dùng lưu trữ (BR-427). Dù hoãn thu thập giấy tờ, dữ liệu đã thu vẫn phải được bảo vệ.
- Bắt đầu bằng yêu cầu cấp nguyên liệu thủ công từ chi nhánh đến kho tổng, xuất, nhận và kiểm tra chênh lệch. Cân nhắc tự động hóa khi xử lý thủ công gây chậm trễ.
- Xem lại đơn vị sản xuất, nhượng quyền, góp vốn, chuyển nhượng và chia sẻ với đối tác khi có nghiệp vụ thực tế. Chưa cấp quyền liên doanh nghiệp qua các chức năng này.
- Quản lý đơn hàng trực tuyến, ghi nhận thanh toán và ca làm việc sẽ được xét riêng. Không mặc định phải có máy bán hàng tại quầy. Khi mất mạng nên chặn gửi mới và kiểm tra kết quả trên máy chủ trước khi thử lại giao dịch chưa rõ trạng thái.
- Với A2-Q07, ưu tiên bàn thời hạn phiên trực tuyến, đăng xuất, thu hồi và kết nối lại an toàn. Quản lý tập trung thiết bị và bàn giao kiosk có thể xét sau. Chưa chốt thông số thời hạn hay chính sách thiết bị nào trước đó.

## Thống kê quyết định

| Chủ đề | V1 | Enhance | Tách hai phần | Đã loại |
|---|---:|---:|---:|---:|
| A1-Q01 · Tài khoản | 3 | 0 | 0 | 0 |
| A1-Q02 · Cách ly doanh nghiệp | 4 | 0 | 0 | 0 |
| A1-Q03 · Chủ thể pháp lý | 2 | 1 | 4 | 0 |
| A1-Q04 · Thương hiệu | 7 | 1 | 4 | 0 |
| A1-Q05 · Chi nhánh | 6 | 6 | 6 | 0 |
| A1-Q06 · Địa điểm | 6 | 4 | 4 | 0 |
| A1-Q07 · Kho và cấp hàng | 9 | 10 | 11 | 0 |
| A1-Q08 · Đơn vị sản xuất | 0 | 22 | 0 | 0 |
| A1-Q09 · Nhượng quyền | 0 | 33 | 0 | 0 |
| A1-Q10 · Góp vốn | 0 | 30 | 0 | 0 |
| A1-Q11 · Chuyển nhượng | 0 | 34 | 0 | 0 |
| A1-Q12 · Chia sẻ liên doanh nghiệp | 0 | 36 | 0 | 0 |
| A2-Q01 · Định danh | 21 | 5 | 6 | 0 |
| A2-Q02 · Hồ sơ | 12 | 16 | 7 | 0 |
| A2-Q03 · Kích hoạt | 21 | 4 | 7 | 0 |
| A2-Q04 · Tư cách thành viên | 24 | 7 | 5 | 0 |
| A2-Q05 · Đăng nhập | 14 | 19 | 6 | 10 |
| A2-Q06 · Mật khẩu, PIN và MFA | 13 | 9 | 5 | 1 |
| Tổng | 142 | 237 | 65 | 11 |

## Quyết định đã loại

- Đăng nhập, chuyển nhân viên, khóa và duyệt trên POS · BR-401, BR-403, BR-406, BR-407.
- Truy cập, giao dịch, thu hồi quyền và dùng PIN ngoại tuyến · BR-415–BR-420, BR-443.
- BR-23, BR-426, BR-435 và BR-436 giữ phần áp dụng trực tuyến. Các ví dụ cũ về POS và ngoại tuyến không còn hiệu lực.
