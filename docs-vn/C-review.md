# Rà soát nhóm C · Bán hàng và phục vụ

[Thứ tự đọc](README.md) · [BRD](BRD.md) · [Phạm vi phát hành](release-scope.md) · [Rà soát nhóm B](B-review.md)

Đã ghi nhận đủ ba phần. Bản rà soát phát hiện ba khoảng trống C3-R01–C3-R03. Cả ba đã chốt theo phương án B tại BR-690–BR-692. Trong 22 quyết định, 17 quyết định có phần việc V1 và tất cả thuộc đợt 1. Đây là rà soát đặc tả. Chưa kiểm thử trên phần mềm.

| Phần | BRD | Chỉ V1 | Chỉ Enhance | Hỗn hợp | Đã loại | Tổng |
|---|---|---:|---:|---:|---:|---:|
| [C.1](modules/C-sales-and-service/01-orders.md) · Vòng đời đơn hàng | BR-671–BR-677 | 4 | 0 | 3 | 0 | 7 |
| [C.2](modules/C-sales-and-service/02-tables-and-floor-service.md) · Bàn và phục vụ | BR-678–BR-684 | 3 | 0 | 4 | 0 | 7 |
| [C.3](modules/C-sales-and-service/03-reservations-and-specialized-sales.md) · Đặt bàn và bán hàng đặc thù | BR-685–BR-689 | 0 | 5 | 0 | 0 | 5 |
| C3-R01–R03 · Quyết định từ rà soát | BR-690–BR-692 | 3 | 0 | 0 | 0 | 3 |
| Tổng | BR-671–BR-692 | 10 | 5 | 7 | 0 | 22 |

## Đối chiếu nghiệp vụ

| Quy tắc đối chiếu | Kết quả |
|---|---|
| BR-566, BR-679, BR-681 | Nhất quán. Ai cũng phục vụ mọi bàn và thấy số tiền từng đơn, không thấy tổng của quán. |
| BR-570, BR-674, BR-677 | Nhất quán. Mọi thay đổi làm giảm tiền sau khi gửi đều cần duyệt. |
| BR-575, BR-675, BR-677 | Nhất quán. Giảm giá và khách bỏ đi được ghi riêng nên không bị hiểu là thiếu tiền mặt. |
| BR-587, BR-671, BR-675 | Nhất quán. Sau khi trả tiền, chỉ hoàn tiền mới làm đổi số tiền đã nhận. |
| BR-462, BR-676 | Nhất quán. Gửi lặp lại trả về kết quả đầu tiên. |
| BR-569, BR-673, BR-682 | Nhất quán. Một đơn chuyển bàn được, bàn phụ tách các nhóm khách. |

## Quyết định đã chốt từ rà soát

Mỗi tình huống giữ lại các phương án đã cân nhắc. Quy tắc chính xác nằm trong BRD.

### C3-R01 · Nhân viên quên đánh dấu món đã xong thì sao? (BR-568–BR-569, BR-671)

Đơn chỉ đóng khi mọi món đã xong. Bàn 3 đã ăn, trả tiền và ra về, nhưng còn một món chưa được đánh dấu. Đơn vẫn mở và bàn không nhận khách mới được.

- **A.** Chờ đến khi có người đánh dấu.
- **B.** Khi đơn tại chỗ được trả tiền, hỏi thu ngân đã phục vụ đủ món chưa. Trả lời có thì đánh dấu các món còn lại đã xong và đóng đơn. Ghi rõ là xác nhận lúc thanh toán để không làm sai thời gian chế biến. Đơn mang đi vẫn chờ dấu đã xong thật.
- **C.** Đóng mọi đơn ngay khi trả tiền.

Đã chốt: **B** (BR-690).

### C3-R02 · Đơn thay đổi trong lúc đang thu tiền thì sao? (BR-676, BR-684)

Nam báo bàn 9 tổng 65.000đ. Trong lúc Nam đếm tiền, Hà gọi thêm bánh 25.000đ cho bàn đó. Sau đó Nam xác nhận đã nhận tiền.

- **A.** Cả đơn thành đã trả và mất tiền bánh.
- **B.** Mỗi lần thanh toán xác nhận đúng một phiên bản và số tiền. Nếu đơn đã đổi kể từ khi hiện số tiền, từ chối xác nhận và hiện tổng mới kèm món vừa đổi.
- **C.** Khóa đơn ngay khi mở tạm tính.

Đã chốt: **B** (BR-691). Khóa đơn sẽ làm kẹt bàn khi có người quên đóng màn hình tạm tính.

### C3-R03 · Khách gọi thêm tại bàn trả trước thế nào? (BR-567, BR-569, BR-673)

Một số quán thu tiền trước cả với khách ngồi tại chỗ. Bàn 4 đã trả tiền hai ly cà phê đang làm và muốn gọi thêm bánh. Mỗi bàn chỉ có một đơn đang mở nên hệ thống từ chối.

- **A.** Chờ làm xong cà phê.
- **B.** Cho tạo đơn mới tại bàn khi mọi đơn đang mở ở đó đã trả tiền. Bàn trống trở lại khi tất cả các đơn đã đóng.
- **C.** Cho nhiều lần thanh toán trên một đơn.

Đã chốt: **B** (BR-692). Phương án này sửa BR-569 và giữ quy tắc mỗi đơn một lần thanh toán.

## Chuyển sang chủ đề sau

| Chủ đề | Cần quyết định |
|---|---|
| M17–M19 | Khu chế biến, biên nhận và in ấn. |
| M20 | Trả một đơn bằng cả tiền mặt và chuyển khoản, hoàn một phần và chuyển khoản chưa nhận được. |
| M26–M27 | Ảnh hưởng tồn của món đã hủy, món tặng và món chưa trả tiền. |
| M46 | Báo cáo giảm giá, món tặng và khách bỏ đi theo nhân viên. |

## Tình huống nghiệm thu đề xuất

| Yêu cầu | Tình huống và kết quả mong đợi |
|---|---|
| BR-671 | Mở lại đơn đã đóng qua API. Máy chủ từ chối. |
| BR-673 | Hai nhân viên cùng lúc chuyển hai đơn sang bàn 9. Một đơn thành công, đơn kia bị từ chối. |
| BR-675 | Gửi mức giảm 120% qua API. Máy chủ từ chối. |
| BR-676 | Gửi cùng một khoản thanh toán năm lần. Chỉ có một khoản. |
