# Rà soát A.4 · Quyền sở hữu và chia sẻ dữ liệu

[Thứ tự đọc](README.md) · [Quyết định](modules/A-organization-management/04-data-ownership-and-sharing.md) · [BRD](BRD.md) · [Phạm vi phát hành](release-scope.md)

Đã ghi nhận đủ ba chủ đề. Bản rà soát phát hiện hai khoảng trống A4-R01 và A4-R02. Cả hai đã chốt theo phương án B tại BR-541–BR-542. Cả 22 quyết định đều có phần cần thực hiện cho V1. Đây là rà soát đặc tả. Chưa kiểm thử trên phần mềm.

| Chủ đề | BRD | Chỉ V1 | Chỉ Enhance | Hỗn hợp | Đã loại | Tổng |
|---|---|---:|---:|---:|---:|---:|
| A4-Q01 · Sở hữu dữ liệu và cấp quản lý | BR-521–BR-526 | 3 | 0 | 3 | 0 | 6 |
| A4-Q02 · Chia sẻ giữa thương hiệu và chi nhánh | BR-527–BR-533 | 3 | 0 | 4 | 0 | 7 |
| A4-Q03 · Nền tảng truy cập và xuất dữ liệu | BR-534–BR-540 | 5 | 0 | 2 | 0 | 7 |
| A4-R01–R02 · Quyết định từ rà soát | BR-541–BR-542 | 2 | 0 | 0 | 0 | 2 |
| Tổng | BR-521–BR-542 | 13 | 0 | 9 | 0 | 22 |

## Đối chiếu nghiệp vụ

| Quy tắc đối chiếu | Kết quả |
|---|---|
| BR-21, BR-523 | Nhất quán. Ba danh mục dùng chung là ngoại lệ đã nêu rõ. Sản phẩm và menu vẫn riêng theo thương hiệu. |
| BR-485, BR-525, BR-529 | Nhất quán. Chi nhánh thấy chứng từ của mình và dấu hiệu còn hàng, không thấy số dư tồn. |
| BR-526, BR-538 | Đã sửa. BR-526 nay cho phép đầu mối chủ sở hữu xác nhận bản xuất toàn bộ. |
| BR-527, BR-535–BR-536 | Đã sửa. BR-527 nay tách chia sẻ giữa các đơn vị khỏi truy cập của nền tảng. |
| BR-473, BR-506, BR-538 | Nhất quán. Bản xuất toàn bộ có thể vượt quyền của người yêu cầu nên cần bên khác xác nhận. Bản xuất đối soát giữ quy tắc riêng. |
| BR-517, BR-536 | Khác nhau có chủ đích. Doanh nghiệp một người được tự xác nhận việc của mình. Nền tảng không được tự duyệt truy cập dữ liệu của người khác. |

## Quyết định đã chốt từ rà soát

Mỗi tình huống giữ lại các phương án đã cân nhắc. Quy tắc chính xác nằm trong BRD.

### A4-R01 · Đầu mối chủ sở hữu xác nhận thế nào khi không có tài khoản? (BR-464, BR-526, BR-538)

Đầu mối không có quyền truy cập và có thể không có tài khoản, nhưng phải xác nhận bản xuất toàn bộ.

- **A.** Bắt buộc đầu mối có tài khoản trong doanh nghiệp.
- **B.** Gửi xác nhận dùng một lần đến điện thoại hoặc email đã xác minh. Đầu mối được đồng ý hoặc từ chối, không thấy dữ liệu kinh doanh, yêu cầu hết hạn sau 72 giờ. Trong 24 giờ chờ theo BR-538, mọi quản trị viên nhận được thông báo cũng dừng được bản xuất.
- **C.** Nhân viên nền tảng gọi điện cho đầu mối.

Đã chốt: **B** (BR-541).

### A4-R02 · Ai sửa hồ sơ của nhân viên làm ở nhiều đơn vị? (BR-475, BR-522, BR-531)

Hà làm tại CN01 và CN03, mỗi nơi có một HR riêng. Hồ sơ nhân viên dùng chung nên CN01 sửa thì CN03 cũng bị ảnh hưởng.

- **A.** HR có phạm vi tại bất kỳ phân công nào cũng được sửa mọi thứ.
- **B.** Mỗi nhân viên có một đơn vị chính. HR phụ trách đơn vị đó sửa thông tin chung. HR khác chỉ sửa phân công tại đơn vị mình.
- **C.** Chỉ HR có phạm vi toàn doanh nghiệp được sửa.

Đã chốt: **B** (BR-542). HR có phạm vi toàn doanh nghiệp vẫn sửa được mọi hồ sơ.

## Chuyển sang chủ đề sau

| Chủ đề | Cần quyết định |
|---|---|
| A.7 | Hạn lưu và xuất dữ liệu khi doanh nghiệp đóng. |
| A.8 | Vai trò hỗ trợ của nền tảng, danh sách người duyệt, bằng chứng và tranh chấp về đầu mối chủ sở hữu, sửa dữ liệu kỹ thuật và người đọc nhật ký. |
| M25 | Nhân viên kho đề nghị thêm nguyên liệu còn thiếu thế nào khi Product Manager vắng mặt. |
| Rà soát pháp lý | Điều khoản dịch vụ, nghĩa vụ về dữ liệu cá nhân và sự đồng ý trước khi phát hành (BR-540). |

## Tình huống nghiệm thu đề xuất

| Yêu cầu | Tình huống và kết quả mong đợi |
|---|---|
| BR-522, BR-527 | Accountant phạm vi CN01 tìm tiền thuê văn phòng. Không có kết quả và số tổng không bao gồm khoản đó. |
| BR-525, BR-529 | CN01 mở phiếu điều chuyển từ K01. Thấy 10 kg đã xuất trên chứng từ đó, không có số dư K01 trên màn hình hoặc phản hồi API. |
| BR-535 | Quyền hỗ trợ 4 giờ bị thu hồi sau 1 giờ. Yêu cầu kế tiếp bị từ chối. |
| BR-536 | Một nhân viên nền tảng duyệt truy cập khẩn cấp hai lần từ hai phiên. Hệ thống từ chối vì cả hai lần do cùng một người. |
| BR-538 | Quản trị viên và đầu mối chủ sở hữu là cùng một người. Hệ thống từ chối tải trước khi đủ 24 giờ. |
