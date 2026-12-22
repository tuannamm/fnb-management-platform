# Rà soát nhóm G–J · Khách hàng, bán hàng số, chuỗi, báo cáo và nền tảng

[Thứ tự đọc](README.md) · [BRD](BRD.md) · [Phạm vi phát hành](release-scope.md) · [Rà soát nhóm F](F-review.md)

Đã ghi nhận đủ các chủ đề của nhóm G đến J. Bản rà soát phát hiện bốn khoảng trống J3-R01–J3-R04. Tất cả đã chốt theo phương án B tại BR-799–BR-802. Trong 40 quyết định, 30 quyết định có phần cần thực hiện cho V1. Đây là rà soát đặc tả. Chưa kiểm thử trên phần mềm.

| Phần | BRD | Chỉ V1 | Chỉ Enhance | Hỗn hợp | Đã loại | Tổng |
|---|---|---:|---:|---:|---:|---:|
| [G.1](modules/G-customers-and-marketing/01-customers-and-promotions.md) · Khách hàng và khuyến mãi | BR-763–BR-768 | 0 | 4 | 2 | 0 | 6 |
| [H.1](modules/H-digital-sales/01-digital-channels.md) · Kênh bán số | BR-769–BR-774 | 0 | 3 | 3 | 0 | 6 |
| [I.1](modules/I-workforce-and-chains/01-workforce-and-chain-operations.md) · Nhân sự và vận hành chuỗi | BR-775–BR-781 | 1 | 2 | 4 | 0 | 7 |
| [J.1](modules/J-reporting-integrations-and-platform/01-reporting.md) · Báo cáo vận hành | BR-782–BR-788 | 2 | 0 | 5 | 0 | 7 |
| [J.2](modules/J-reporting-integrations-and-platform/02-notifications-integrations-and-devices.md) · Thông báo, tích hợp và thiết bị | BR-789–BR-793 | 0 | 1 | 4 | 0 | 5 |
| [J.3](modules/J-reporting-integrations-and-platform/03-service-plans-and-fees.md) · Gói dịch vụ và phí | BR-794–BR-798 | 2 | 0 | 3 | 0 | 5 |
| J3-R01–R04 · Quyết định từ rà soát | BR-799–BR-802 | 4 | 0 | 0 | 0 | 4 |
| Tổng | BR-763–BR-802 | 9 | 10 | 21 | 0 | 40 |

## Kiểm tra tính nhất quán

| Quy tắc được so sánh | Kết quả |
|---|---|
| BR-582, BR-585, BR-784 | Nhất quán. Đơn nhập bù cập nhật ngày bán, còn khoản hoàn tính vào ngày hoàn. |
| BR-726, BR-784 | Nhất quán. Khoản hoàn sau khi khóa sổ tháng được tính vào tháng hiện tại. |
| BR-728, BR-784, BR-787 | Nhất quán. Trả lại tiền khách chuyển thừa không phải là hoàn tiền bán và không nằm trong số liệu hoàn tiền. |
| BR-573, BR-770 | Nhất quán. Đơn nền tảng cũng cần ca đang mở và không vào két. |
| BR-779, BR-790 | Nhất quán. Thông báo thuộc đợt 1 và một chi nhánh, còn danh sách liên chi nhánh thuộc đợt 2. |
| BR-583, BR-589, BR-798 | Nhất quán. Chi nhánh tạm dừng dài ngày vẫn đang hoạt động nên vẫn được tính phí. |
| BR-596, BR-597, BR-796 | Đã sửa đổi. Hết dùng thử mà chưa ký dịch vụ là một lý do nữa để chuyển sang chỉ xem. |
| BR-600, BR-797 | Nhất quán. Phí chưa trả không chặn việc xuất dữ liệu hay đóng doanh nghiệp. |

## Quyết định đã chốt từ rà soát

Mỗi tình huống giữ lại các phương án đã cân nhắc. Quy tắc chính xác nằm trong BRD.

### J3-R01 · Nền tảng giao hàng hủy hoặc hoàn tiền một đơn thì sao? (BR-706, BR-770)

Nam đã nhập đơn GrabFood 50.000đ và đơn được tính là đã thanh toán. Sau đó GrabFood hủy đơn và trả tiền cho khách. Theo quy tắc hiện tại, tiền hoàn phải ra khỏi két hoặc tài khoản ngân hàng, dù quán chưa từng giữ số tiền này.

- **A.** Không làm gì và để chênh lệch hiện ra khi đối soát.
- **B.** Ghi khoản hoàn với phương thức là nền tảng, kèm lý do và người duyệt theo BR-587. Tiền bán giảm vào ngày hoàn, két và tài khoản ngân hàng không đổi, số tiền chờ đối soát giảm theo. Thu ngân cho biết món đã làm hay chưa để tồn kho theo BR-739.
- **C.** Xóa đơn.

Đã chốt: **B** (BR-799).

### J3-R02 · Người quản lý hai chi nhánh có so sánh được không? (BR-530, BR-785)

Lan quản lý CN01 và CN02 bằng hai phân công chi nhánh. Lan mở được số liệu của từng chi nhánh, nhưng bảng so sánh đòi vai trò có phạm vi thương hiệu hoặc doanh nghiệp.

- **A.** Giữ nguyên quy tắc. Lan mở từng chi nhánh.
- **B.** Cho người được xem doanh thu ở từ hai chi nhánh trở lên thấy bảng, với đúng các chi nhánh đó. Tổng chỉ gồm các chi nhánh này và được ghi rõ như vậy. Không hiện trung bình hay xếp hạng.
- **C.** Cấp cho Lan vai trò cấp thương hiệu.

Đã chốt: **B** (BR-800).

### J3-R03 · File bán hàng có khớp với báo cáo bán hàng không? (BR-727, BR-782, BR-783)

File bán hàng có đơn, món, giảm giá, thuế và chi nhánh. File chưa có kênh bán, mã đơn nền tảng và chênh lệch giá. Kế toán không thể cộng lại ra đúng tổng trong báo cáo.

- **A.** Giữ nguyên file và giải thích phần chênh lệch.
- **B.** Thêm kênh bán, mã đơn nền tảng và chênh lệch giá trên nền tảng vào file bán hàng, thêm ngày hoàn vào file thanh toán. Khi đó tổng của một kỳ bằng với báo cáo.
- **C.** Làm một file riêng cho đơn nền tảng.

Đã chốt: **B** (BR-801).

### J3-R04 · Dùng thử xong mà không ký dịch vụ thì sao? (BR-612, BR-796)

Một quán dùng thử 30 ngày, không ký và không quay lại. Quán chuyển sang chỉ xem, nhưng BR-612 chỉ đóng doanh nghiệp còn nợ phí.

- **A.** Để chỉ xem, không giới hạn thời gian.
- **B.** Theo các mốc của BR-612: 90 ngày chỉ xem, thông báo đóng trước 30 ngày, rồi đóng theo BR-607. Vẫn xuất được dữ liệu đến ngày đóng, và ký dịch vụ trước ngày đó thì dùng lại bình thường.
- **C.** Xóa dữ liệu ngay khi hết dùng thử.

Đã chốt: **B** (BR-802).

## Điều kiện trước khi phát hành

| Chủ đề | Người phải xác nhận |
|---|---|
| Hóa đơn cho đơn nền tảng giao hàng (BR-770) | Tư vấn thuế |
| Hóa đơn của đơn vị vận hành nền tảng cho phí dịch vụ (BR-797) | Kế toán của đơn vị vận hành nền tảng |
| Điều khoản dịch vụ về dùng thử, phí, thông báo và đóng doanh nghiệp (BR-597, BR-612, BR-796, BR-802) | Tư vấn pháp lý |
| Mức phí dịch vụ (BR-794) | Chủ sản phẩm |

## Tình huống nghiệm thu đề xuất

| Yêu cầu | Tình huống và kết quả mong đợi |
|---|---|
| BR-782, BR-786 | Trong ngày có combo, giảm giá và hoàn tiền, báo cáo theo món cộng lại bằng tiền bán sau giảm giá. |
| BR-488, BR-785 | Lan ở CN01 gọi API so sánh cho CN02. Máy chủ từ chối và không để lộ tổng nào. |
| BR-789, BR-790 | Người có quyền duyệt hoàn tiền bị thu hồi vai trò. Thông báo không còn mở được đơn. |
| BR-597, BR-797 | Phí quá hạn nhưng chưa gửi thông báo. Không chi nhánh nào chuyển sang chỉ xem. |
