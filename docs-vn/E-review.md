# Rà soát nhóm D và E · Chế biến, thanh toán và tài chính

[Thứ tự đọc](README.md) · [BRD](BRD.md) · [Phạm vi phát hành](release-scope.md) · [Rà soát nhóm C](C-review.md)

Đã ghi nhận đủ các phần của nhóm D và E. Bản rà soát phát hiện hai khoảng trống E4-R01 và E4-R02. Cả hai đã chốt theo phương án B tại BR-728–BR-729. Cả 37 quyết định đều có phần cần thực hiện cho V1. Đây là rà soát đặc tả. Chưa kiểm thử trên phần mềm.

| Phần | BRD | Chỉ V1 | Chỉ Enhance | Hỗn hợp | Đã loại | Tổng |
|---|---|---:|---:|---:|---:|---:|
| [D.1](modules/D-kitchen-and-printing/01-preparation-and-printing.md) · Chế biến và in ấn | BR-693–BR-698 | 4 | 0 | 2 | 0 | 6 |
| [E.1](modules/E-payments-and-finance/01-payments.md) · Thanh toán | BR-699–BR-706 | 4 | 0 | 4 | 0 | 8 |
| [E.2](modules/E-payments-and-finance/02-taxes-and-invoices.md) · Thuế và hóa đơn | BR-707–BR-713 | 3 | 0 | 4 | 0 | 7 |
| [E.3](modules/E-payments-and-finance/03-income-and-expenses.md) · Thu chi | BR-714–BR-720 | 2 | 0 | 5 | 0 | 7 |
| [E.4](modules/E-payments-and-finance/04-payables-and-reconciliation.md) · Công nợ và đối soát | BR-721–BR-727 | 2 | 0 | 5 | 0 | 7 |
| E4-R01–R02 · Quyết định từ rà soát | BR-728–BR-729 | 2 | 0 | 0 | 0 | 2 |
| Tổng | BR-693–BR-729 | 17 | 0 | 20 | 0 | 37 |

## Đợt xây dựng

| Đợt | Phần việc của nhóm D và E |
|---|---|
| 1 | Danh sách cần làm, biên nhận, thanh toán, hoàn tiền, mã QR chuyển khoản, hóa đơn điện tử, cấu hình thuế, ca (A6-Q02) |
| 2 | Két chi nhánh, phiếu chi, nợ nhà cung cấp, đối chiếu ngân hàng, kết toán, khóa sổ tháng, file kế toán |
| 3 | Không có |

## Đường đi của một khoản thanh toán

```text
Khách trả tiền → ca → hóa đơn điện tử
    ├── Tiền mặt     → ngăn kéo → két của quán → tài khoản ngân hàng
    ├── Chuyển khoản → tài khoản ngân hàng → đối chiếu sao kê
    └── Thẻ          → kết toán có phí → tài khoản ngân hàng
```

## Đối chiếu nghiệp vụ

| Quy tắc đối chiếu | Kết quả |
|---|---|
| BR-574, BR-717, BR-575 | Nhất quán. Tiền đếm được chuyển vào két, mỗi lần bàn giao giữ chênh lệch riêng. |
| BR-699, BR-725 | Nhất quán. Doanh thu giữ đủ số tiền, phí là chi phí riêng. |
| BR-705, BR-724 | Nhất quán. Đối chiếu ngân hàng là lúc phát hiện khoản chuyển không đến. |
| BR-706, BR-712, BR-726 | Nhất quán. Hoàn tiền và điều chỉnh hóa đơn mang ngày hiện tại, không mở lại tháng đã khóa. |
| BR-582, BR-726 | Nhất quán. Chỉ khóa sổ tháng sau khi hết thời gian nhập bù. |
| BR-702, BR-714 | Nhất quán. Tài khoản nhận tiền cũng là quỹ ngân hàng nên chỉ cần một hồ sơ. |
| BR-721–BR-722 | Nhất quán. Một lần mua chỉ tính chi phí một lần, dù trả ngay hay trả sau. |

## Quyết định đã chốt từ rà soát

Mỗi tình huống giữ lại các phương án đã cân nhắc. Quy tắc chính xác nằm trong BRD.

### E4-R01 · Khách chuyển sai số tiền thì sao? (BR-700, BR-703, BR-724)

Đơn 65.000đ. Một khách tự gõ và chuyển 56.000đ, khách khác chuyển 650.000đ.

- **A.** Xác nhận đơn đã trả rồi tự giải quyết với khách.
- **B.** Ghi đúng số tiền đã đến. Khi thiếu, thu phần còn lại bằng phương thức bất kỳ trong cùng lần xác nhận. Khi thừa, ghi 65.000đ là doanh thu và 585.000đ là tiền của khách cần trả lại. Việc trả lại cần duyệt như hoàn tiền tại BR-587 và không làm giảm doanh thu.
- **C.** Từ chối khoản chuyển và yêu cầu khách chuyển lại.

Đã chốt: **B** (BR-728). Mã QR tại BR-702 giúp tránh phần lớn trường hợp này.

### E4-R02 · Cấp nhiều tùy chọn duyệt mà không nhầm lẫn thế nào? (BR-516, BR-588)

Tùy chọn duyệt hiện gồm chênh lệch kho, phiếu chi, giá, xem giá vốn, hủy món, chênh lệch ca, hoàn tiền, giảm giá và cấu hình thuế. Giảm giá được thêm sau BR-588 nên Branch Manager mới không được gợi ý tùy chọn này.

- **A.** Cấp riêng từng tùy chọn.
- **B.** Có hai bộ gợi ý. "Duyệt tại quán" gồm hủy món, giảm giá, hoàn tiền, chênh lệch ca và chênh lệch kho. "Duyệt tài chính" gồm phiếu chi, cấu hình thuế, sửa hóa đơn và mở lại sổ tháng. Organization Admin bỏ được từng tùy chọn trước khi xác nhận. Duyệt giá và xem giá vốn nằm ngoài cả hai bộ.
- **C.** Gộp mọi quyền duyệt thành một.

Đã chốt: **B** (BR-729). Phương án này mở rộng BR-588. Bộ gợi ý chỉ giúp cấp quyền, từng quyền vẫn được lưu và kiểm tra riêng.

## Cần hỏi thêm về pháp lý trước khi phát hành

| Chủ đề | Câu hỏi cho tư vấn thuế |
|---|---|
| Món tặng (BR-675) | Có phải lập hóa đơn cho món đã tặng không? |
| Khách bỏ đi (BR-677) | Có phải nộp thuế cho món đã làm mà không thu được tiền không? |
| Đơn trả trước (BR-708) | Thời điểm lập hóa đơn đúng là lúc thu tiền hay lúc phục vụ? |
| Xin hóa đơn công ty sau khi trả tiền (BR-709) | Áp dụng cách điều chỉnh nào khi khách yêu cầu muộn? |

## Chuyển sang chủ đề sau

| Chủ đề | Cần quyết định |
|---|---|
| M26–M27 | Ảnh hưởng tồn của món đã hủy, món tặng, món chưa trả tiền và món thay thế. |
| M28 | Khi nào hàng đã nhận tạo thành nợ nhà cung cấp, và chênh lệch giữa hóa đơn với hàng. |
| M46 | Báo cáo lãi lỗ tách doanh thu, giá vốn, chi phí và tiền mặt. |

## Tình huống nghiệm thu đề xuất

| Yêu cầu | Tình huống và kết quả mong đợi |
|---|---|
| BR-702 | Đổi tài khoản nhận tiền đang chờ duyệt. Mã QR mới tạo vẫn hiện tài khoản cũ. |
| BR-707, BR-711 | Một đơn được gửi đến nhà cung cấp hai lần do hết thời gian chờ. Chỉ có một hóa đơn. |
| BR-714, BR-717 | Tính lại số dư két từ mọi khoản đã ghi. Kết quả bằng số dư trên màn hình. |
| BR-726 | Gửi phiếu chi mang ngày của tháng đã khóa qua API. Máy chủ từ chối. |
