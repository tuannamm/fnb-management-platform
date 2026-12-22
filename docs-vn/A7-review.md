# Rà soát A.7 · Quản lý vòng đời

[Thứ tự đọc](README.md) · [Quyết định](modules/A-organization-management/07-lifecycle-management.md) · [BRD](BRD.md) · [Phạm vi phát hành](release-scope.md)

Đã ghi nhận đủ ba chủ đề. Bản rà soát phát hiện ba khoảng trống A7-R01–A7-R03. Cả ba đã chốt theo phương án B tại BR-610–BR-612. Cả 24 quyết định đều có phần cần thực hiện cho V1. Các hạn lưu cũng cần rà soát pháp lý trước khi phát hành. Đây là rà soát đặc tả. Chưa kiểm thử trên phần mềm.

| Chủ đề | BRD | Chỉ V1 | Chỉ Enhance | Hỗn hợp | Đã loại | Tổng |
|---|---|---:|---:|---:|---:|---:|
| A7-Q01 · Đóng và lưu trữ đơn vị | BR-589–BR-595 | 5 | 0 | 2 | 0 | 7 |
| A7-Q02 · Tạm ngưng và đóng doanh nghiệp | BR-596–BR-602 | 5 | 0 | 2 | 0 | 7 |
| A7-Q03 · Hạn lưu và xóa dữ liệu | BR-603–BR-609 | 4 | 0 | 3 | 0 | 7 |
| A7-R01–R03 · Quyết định từ rà soát | BR-610–BR-612 | 3 | 0 | 0 | 0 | 3 |
| Tổng | BR-589–BR-612 | 17 | 0 | 7 | 0 | 24 |

## Trình tự đóng doanh nghiệp

```text
Lưu trữ các chi nhánh → mời xuất dữ liệu → Organization Admin yêu cầu → đầu mối chủ sở hữu xác nhận
    → 30 ngày chỉ xem, được hủy → đã đóng
    → khóa 90 ngày, đầu mối được nhận một bản xuất → báo lần cuối → xóa
    → bản sao lưu hết hạn trong 30 ngày tiếp theo
```

## Đối chiếu nghiệp vụ

| Quy tắc đối chiếu | Kết quả |
|---|---|
| BR-267, BR-592, BR-602 | Nhất quán. Đóng chi nhánh hoặc doanh nghiệp chỉ kết thúc quyền tại đó, không ảnh hưởng tài khoản cá nhân. |
| BR-496, BR-594 | Nhất quán. Mở lại không khôi phục quyền cũ. |
| BR-521, BR-597, BR-600 | Nhất quán. Doanh nghiệp sở hữu dữ liệu nên nợ phí không chặn việc xuất. |
| BR-552, BR-604–BR-605 | Nhất quán. Chứng từ cũ giữ giá và tên người thực hiện. |
| BR-532, BR-603 | Nhất quán. Liên hệ khách hàng phục vụ một đơn và được ẩn danh sau 90 ngày. |
| BR-604, BR-607 | Khác nhau có chủ đích. Hạn 10 năm áp dụng khi doanh nghiệp còn là khách hàng. Sau khi đóng, doanh nghiệp tự giữ hồ sơ của mình. |

## Quyết định đã chốt từ rà soát

Mỗi tình huống giữ lại các phương án đã cân nhắc. Quy tắc chính xác nằm trong BRD.

### A7-R01 · Tài khoản cá nhân không ai dùng xử lý ra sao? (BR-267, BR-602, BR-606)

Hà rời mọi doanh nghiệp và không đăng nhập nữa. Tài khoản vẫn giữ số điện thoại, email mà không còn mục đích hoặc ngày kết thúc.

- **A.** Giữ mãi.
- **B.** Người dùng được đóng tài khoản bất cứ lúc nào khi không còn tư cách thành viên nào hiệu lực. Tài khoản không có tư cách thành viên và không đăng nhập trong 24 tháng được báo trước, 30 ngày sau thì xóa. Chứng từ cũ tại các doanh nghiệp vẫn giữ tên và mã riêng.
- **C.** Xóa ngay khi tư cách thành viên cuối cùng kết thúc.

Đã chốt: **B** (BR-610).

### A7-R02 · Lệnh giữ lại kéo dài bao lâu? (BR-609)

Lệnh giữ lại ngừng việc xóa mà không có ngày kết thúc. Một lệnh bị quên sẽ giữ dữ liệu cá nhân mãi mãi.

- **A.** Không giới hạn.
- **B.** Xem lại mỗi lệnh sau 180 ngày. Organization Admin gia hạn kèm lý do. Nếu không ai trả lời sau hai lần nhắc, lệnh kết thúc và việc xóa trở lại bình thường.
- **C.** Tối đa 90 ngày, không gia hạn.

Đã chốt: **B** (BR-611). Lệnh theo yêu cầu của cơ quan có thẩm quyền chỉ kết thúc khi yêu cầu đó kết thúc.

### A7-R03 · Doanh nghiệp không bao giờ thanh toán thì sao? (BR-597, BR-601, BR-607)

Doanh nghiệp quá hạn chuyển sang chỉ xem nhưng không bao giờ đóng. Nền tảng sẽ giữ dữ liệu vô thời hạn.

- **A.** Để nguyên trạng thái chỉ xem.
- **B.** Sau 90 ngày chỉ xem, gửi thông báo đóng trước 30 ngày cho các Organization Admin và đầu mối chủ sở hữu. Nếu vẫn chưa thanh toán, nền tảng đóng doanh nghiệp và áp dụng BR-607. Vẫn xuất được dữ liệu cho đến ngày đóng.
- **C.** Xóa dữ liệu sau 30 ngày kể từ hạn thanh toán.

Đã chốt: **B** (BR-612). Điều khoản dịch vụ phải nêu rõ quy tắc này trước khi phát hành.

## Chuyển sang chủ đề sau

| Chủ đề | Cần quyết định |
|---|---|
| A.8 | Người đọc và hạn lưu nhật ký. Ai của nền tảng được đóng doanh nghiệp theo A7-R03. |
| M25–M27 | Chứng từ kho khi đóng chi nhánh. |
| M50 | Gói dịch vụ, phí, hạn thanh toán và nhắc nhở. |
| Rà soát pháp lý | Mọi thời hạn tại BR-603, hạn trả lời tại BR-606 và điều khoản hợp đồng cho BR-597, BR-600, BR-607. |

## Tình huống nghiệm thu đề xuất

| Yêu cầu | Tình huống và kết quả mong đợi |
|---|---|
| BR-590, BR-591 | Gửi lệnh lưu trữ CN02 qua API khi còn ca đang mở. Máy chủ từ chối và liệt kê ca đó. |
| BR-597 | Gửi đơn mới đến doanh nghiệp đang chỉ xem. Hệ thống từ chối, trong khi thu tiền đơn đang mở vẫn thành công. |
| BR-601–BR-602 | Mở liên kết cũ sau khi đóng. Không hiện dữ liệu hoặc tên doanh nghiệp. |
| BR-605, BR-608 | Khôi phục bản sao lưu tạo trước một lần xóa. Địa chỉ nhà đã xóa không xuất hiện lại. |
| BR-609 | Một ca đang được giữ lại khi hết thời hạn. Ca đó còn nguyên, các ca khác cùng thời gian bị xóa. |
