# Rà soát A.2 · Người dùng và định danh

[Thứ tự đọc](README.md) · [Quyết định](modules/A-organization-management/02-users-and-identity.md) · [BRD](BRD.md) · [Phạm vi phát hành](release-scope.md)

Đã ghi nhận đủ bảy chủ đề. Có thể chuyển sang A.3. Trong 220 quyết định, 149 có phần cần thực hiện cho V1. Đây là rà soát đặc tả. Chưa kiểm thử trên phần mềm.

| Chủ đề | BRD | Chỉ V1 | Chỉ Enhance | Hỗn hợp | Đã loại | Tổng |
|---|---|---:|---:|---:|---:|---:|
| A2-Q01 · Định danh | BR-244–BR-275 | 21 | 5 | 6 | 0 | 32 |
| A2-Q02 · Hồ sơ | BR-276–BR-309, BR-427 | 12 | 16 | 7 | 0 | 35 |
| A2-Q03 · Kích hoạt | BR-310–BR-341 | 21 | 4 | 7 | 0 | 32 |
| A2-Q04 · Tư cách thành viên | BR-342–BR-377 | 24 | 7 | 5 | 0 | 36 |
| A2-Q05 · Đăng nhập | BR-378–BR-426 | 14 | 19 | 6 | 10 | 49 |
| A2-Q06 · Mật khẩu, PIN và MFA | BR-428–BR-455 | 13 | 9 | 5 | 1 | 28 |
| A2-Q07 · Phiên trực tuyến | BR-456–BR-463 | 1 | 0 | 7 | 0 | 8 |
| Tổng | BR-244–BR-463 | 106 | 60 | 43 | 11 | 220 |

## Luồng V1

```text
Platform Admin → quản trị viên đầu tiên của doanh nghiệp → mời nhân viên
    → xác minh điện thoại cá nhân và xác nhận liên kết tài khoản
    → kiểm tra tư cách thành viên, vai trò, phạm vi và MFA bắt buộc
    → phiên trực tuyến → kiểm tra quyền từng yêu cầu
    → đình chỉ hoặc thu hồi đúng phạm vi → giữ lịch sử truy vết
```

## Đối chiếu nghiệp vụ và tình huống nghiệm thu đề xuất

| Chủ đề | Tình huống và kết quả mong đợi |
|---|---|
| A2-Q01 · BR-245, BR-257–BR-263 | Người nhận lời mời đã làm tại doanh nghiệp khác. Xác nhận liên kết mà không tiết lộ doanh nghiệp đó. Nếu định danh xung đột thì dừng liên kết tự động. |
| A2-Q02 · BR-269, BR-289, BR-427 | Sửa điện thoại nội bộ không đổi số đăng nhập. Có thể hoãn thu thập giấy tờ. Phải mã hóa toàn bộ thông tin người dùng đã lưu, kể cả liên hệ, lịch sử, bản sao và CCCD nếu có. |
| A2-Q03 · BR-310–BR-311, BR-320, BR-328, BR-333 | Người được ủy quyền mời nhân viên đúng phạm vi. Nhận lời mời qua email vẫn phải xác minh điện thoại cá nhân trước khi kích hoạt. Tài khoản đã kích hoạt nhưng chưa có vai trò hiệu lực không vào được ứng dụng nghiệp vụ. |
| A2-Q04 · BR-359–BR-360, BR-367, BR-371, BR-461 | Kết thúc một phân công thì gỡ quyền từ phân công đó trên mọi phiên, giữ các quyền độc lập hợp lệ. Chấm dứt tư cách thành viên ở A vẫn giữ quyền tại B. |
| A2-Q05 · BR-378, BR-382, BR-398 | Liên kết trực tiếp không được vượt quyền ứng dụng hoặc mở cổng đặc quyền bằng phiên nghiệp vụ. Đăng nhập tập trung thuộc V1. SSO xuyên ứng dụng thuộc Enhance. |
| A2-Q06 · BR-383, BR-435, BR-444–BR-446, BR-449, BR-460 | Chủ động đổi mật khẩu có thể thu hồi các phiên khác. Đăng xuất toàn bộ kết thúc cả phiên hiện tại. Vẫn phải xác thực mạnh khi dùng quyền đặc biệt dù hoãn phương thức đăng nhập bổ sung. |
| A2-Q07 · BR-456–BR-463 | Hà sửa dữ liệu A trong khi tab khác chuyển sang B. Chặn ghi từ màn hình cũ. Nếu mất phản hồi, tra cứu yêu cầu gốc đúng doanh nghiệp trước khi thử lại. Không lưu giao dịch ngoại tuyến. |

## Vấn đề cần chốt trước khi vận hành

Các câu hỏi sau dành cho những lượt rà soát tiếp theo. Chưa thay đổi yêu cầu đã duyệt.

| Ưu tiên | Cần quyết định | Rủi ro cần tránh |
|---|---|---|
| Mở đầu A.3 · BR-02, BR-310–BR-312, BR-361 | Owner khác Organization Admin thế nào? Ai chỉ định người kế nhiệm hoặc xử lý khi mất quản trị viên cuối cùng? | Tự có quyền nhờ sở hữu hoặc doanh nghiệp mất quyền quản trị. |
| A.3 · BR-334, BR-359–BR-360, BR-366 | Ai được cấp và duyệt từng vai trò? Ưu tiên hạn chế nào khi nhiều nguồn quyền chồng lấn hoặc cần đình chỉ khẩn cấp? | Tự nâng quyền hoặc tiếp tục truy cập qua vai trò khác. |
| A.3 · BR-444, BR-449, BR-458 | Quyền HR và tài chính nào là nhạy cảm? Khi chuyển sang quyền nghiêm ngặt hơn, tính thời gian đã dùng của phiên ra sao? | Phiên nhân viên kéo dài vượt giới hạn của quyền nhạy cảm. |
| Kích hoạt và khôi phục · BR-263, BR-322, BR-328, BR-451–BR-453 | Chọn hạn lời mời, kênh xác minh và người chịu trách nhiệm khôi phục khi mất cả điện thoại lẫn mã dự phòng. | Người nhận lại số điện thoại cũ chiếm tài khoản. |
| Dữ liệu và nhật ký · BR-309, BR-427, BR-463 | Xác định hạn lưu, người được đọc nhật ký và quyền giải mã theo mục đích. | Lộ dữ liệu nhạy cảm qua nhật ký hoặc giữ dữ liệu vô thời hạn. |
| Module giao dịch · BR-462 | Từng nghiệp vụ nhận diện yêu cầu đã gửi và xử lý kết quả chưa rõ bằng cách nào? | Tạo trùng phiếu kho hoặc thanh toán. |

Mốc cảnh báo trước hai phút là ví dụ khi brainstorm. Yêu cầu đã chốt là cảnh báo trước khi hết hạn. Các tình huống trên không cần quản trị từng thiết bị, POS hay xử lý ngoại tuyến.
