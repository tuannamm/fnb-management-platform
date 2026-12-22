# Rà soát nhóm F · Kho và chuỗi cung ứng

[Thứ tự đọc](README.md) · [BRD](BRD.md) · [Phạm vi phát hành](release-scope.md) · [Rà soát nhóm D và E](E-review.md)

Đã ghi nhận đủ các phần của nhóm F. Bản rà soát phát hiện ba khoảng trống F4-R01–F4-R03. Tất cả đã chốt theo phương án B tại BR-760–BR-762. Cả 33 quyết định đều có phần cần thực hiện cho V1. Đây là rà soát đặc tả. Chưa kiểm thử trên phần mềm.

| Phần | BRD | Chỉ V1 | Chỉ Enhance | Hỗn hợp | Đã loại | Tổng |
|---|---|---:|---:|---:|---:|---:|
| [F.1](modules/F-inventory-and-supply/01-materials.md) · Nguyên vật liệu | BR-730–BR-735 | 2 | 0 | 4 | 0 | 6 |
| [F.2](modules/F-inventory-and-supply/02-recipes-and-stock-deduction.md) · Công thức và trừ tồn | BR-736–BR-743 | 5 | 0 | 3 | 0 | 8 |
| [F.3](modules/F-inventory-and-supply/03-purchases-and-replenishment.md) · Nhập mua và cấp hàng | BR-744–BR-751 | 5 | 0 | 3 | 0 | 8 |
| [F.4](modules/F-inventory-and-supply/04-counts-and-losses.md) · Kiểm kê và hao hụt | BR-752–BR-759 | 5 | 0 | 3 | 0 | 8 |
| F4-R01–R03 · Quyết định từ rà soát | BR-760–BR-762 | 2 | 0 | 1 | 0 | 3 |
| Tổng | BR-730–BR-762 | 19 | 0 | 14 | 0 | 33 |

M29, sản xuất và bếp trung tâm, vẫn thuộc Enhance (A1-Q08, BR-89–BR-110). Toàn bộ phần V1 của nhóm F thuộc đợt 2.

## Những gì làm thay đổi tồn

```text
Phiếu nhập hàng ────────┐            ┌── Món được gửi pha chế
Nhận điều chuyển ───────┤            ├── Xuất điều chuyển
Hủy món, chưa làm ──────┼─▶ TỒN ─────┼── Phiếu hao hụt
Kiểm thấy nhiều hơn ────┘            ├── Trả hàng nhà cung cấp
                                     └── Kiểm thấy ít hơn
```

## Ai làm việc gì

| Việc | Người thực hiện | Người duyệt hoặc xem xét |
|---|---|---|
| Phiếu nhập hàng | Inventory Staff, Warehouse Manager | Không cần, sửa phiếu thì cần duyệt |
| Giá mua | Accountant hoặc người có quyền xem giá vốn | Không cần |
| Yêu cầu cấp hàng | Branch Manager, Warehouse Manager | Warehouse Manager của kho cấp |
| Chênh lệch điều chuyển | Bên nhận đếm | Người duyệt chênh lệch kho |
| Chênh lệch kiểm kê | Inventory Staff, Warehouse Manager | Người duyệt chênh lệch kho |
| Phiếu hao hụt | Inventory Staff, Warehouse Manager, Branch Manager | Người duyệt chênh lệch kho, xem xét sau |
| Công thức | Product Manager | Không cần |

## Đối chiếu nghiệp vụ

| Quy tắc đối chiếu | Kết quả |
|---|---|
| BR-73, BR-740 | Nhất quán. Bán hàng tiếp tục kèm cảnh báo, xuất kho và điều chuyển vẫn bị chặn. |
| BR-505, BR-741, BR-745, BR-753 | Nhất quán. Vai trò kho thấy số lượng, không thấy giá hay công thức, và không thấy số hệ thống khi đang kiểm. |
| BR-677, BR-739 | Nhất quán. Món đã làm cho khách bỏ đi là hao hụt trong cả hai quy tắc. |
| BR-715, BR-722, BR-747 | Nhất quán. Một lần mua tạo một phiếu chi hoặc một khoản nợ, không tạo cả hai cho cùng số tiền. |
| BR-726, BR-745, BR-751, BR-757 | Nhất quán. Giá còn thiếu và hao hụt chưa xem xét được liệt kê trước khi khóa sổ, việc sửa về sau mang ngày hiện tại. |
| BR-732, BR-740, BR-745 | Nhất quán. Dùng giá vốn gần nhất đã biết đến khi có giá hoặc tồn dương. |
| BR-739, BR-757 | Nhất quán. Hao hụt từ món đã hủy đã được duyệt và không xem xét lần hai. |

## Quyết định đã chốt từ rà soát

Mỗi tình huống giữ lại các phương án đã cân nhắc. Quy tắc chính xác nằm trong BRD.

### F4-R01 · Kho có số tồn đầu tiên bằng cách nào? (BR-65, BR-740, BR-752)

CN01 đã bán ba tháng mà không theo dõi tồn. Khi bật theo dõi, mọi loại hàng bắt đầu từ 0 và âm ngay sau ly đầu tiên.

- **A.** Bắt đầu từ 0 và nhập hàng đang có như hàng mua.
- **B.** Lần kiểm kê đầu tiên đặt tồn đầu kỳ. Người có quyền xem giá vốn nhập giá vốn đầu kỳ. Việc này không tạo hàng mua, không tạo nợ và không tạo chênh lệch chưa rõ nguyên nhân. Hệ thống bắt đầu trừ tồn khi phiếu kiểm đó được duyệt.
- **C.** Nhập tồn đầu kỳ từ file.

Đã chốt: **B** (BR-760). Phương án A tạo hàng mua và nợ nhà cung cấp không có thật.

### F4-R02 · Có được chuyển hàng giữa hai kho khác chủ thể pháp lý không? (BR-67, BR-75, BR-590)

K01 thuộc công ty A và CN03 thuộc công ty B, cùng một doanh nghiệp trên hệ thống. BR-75 yêu cầu kiểm soát riêng nhưng V1 chưa quy định.

- **A.** Xử lý như mọi lần điều chuyển khác.
- **B.** V1 từ chối và giải thích lý do, kể cả khi liên kết kho cấp và khi đóng chi nhánh. Công ty B ghi hàng từ công ty A như hàng mua từ nhà cung cấp. Bán nội bộ có hóa đơn riêng thuộc Enhance.
- **C.** Làm bán nội bộ có hóa đơn ngay trong V1.

Đã chốt: **B** (BR-761). Hàng đi từ công ty này sang công ty khác thường là một lần bán cần hóa đơn, và tư vấn thuế nên xác nhận điều này.

### F4-R03 · Chứng từ được nhập sau khi kiểm kê thì sao? (BR-744, BR-755)

24 lít sữa tới ngày 7 nhưng không ai ghi. Lần kiểm ngày 8 thấy thừa 24 lít và chênh lệch được duyệt. Phiếu nhập ngày 7 được nhập vào ngày 9, và tồn tăng 24 lít lần thứ hai.

- **A.** Ghi như bình thường và chờ lần kiểm sau phát hiện.
- **B.** Cảnh báo và hỏi hàng đã có trên kệ lúc kiểm chưa. Nếu có, chứng từ giữ nợ và giá, và giải thích cho chênh lệch trước đó thay vì đổi tồn lần nữa. Nếu chưa, tồn thay đổi như thường.
- **C.** Từ chối chứng từ mang ngày trước lần kiểm gần nhất.

Đã chốt: **B** (BR-762). Phương án C khiến nợ nhà cung cấp không được ghi.

## Cần kiểm tra thêm trước khi phát hành

| Chủ đề | Câu hỏi cho kế toán hoặc tư vấn thuế |
|---|---|
| Giá vốn bình quân (BR-732, BR-745) | Phương pháp này, với giá được nhập sau, có phù hợp với sổ sách của doanh nghiệp không? |
| Hao hụt và dùng nội bộ (BR-756) | Cần chứng từ nào để tính là chi phí? |
| Mua chợ không có hóa đơn (BR-747) | Phải giữ bảng kê hay bằng chứng nào? |

## Chuyển sang chủ đề sau

| Chủ đề | Cần quyết định |
|---|---|
| M46 | Lợi nhuận theo món và chi nhánh, dùng giá vốn tại lúc bán. |
| M43 | Văn phòng trung tâm theo dõi kiểm kê và hao hụt của mọi chi nhánh thế nào. |

## Tình huống nghiệm thu đề xuất

| Yêu cầu | Tình huống và kết quả mong đợi |
|---|---|
| BR-738, BR-739 | Một đơn được gửi, hủy với trạng thái chưa làm và được duyệt. Số tồn bằng số trước khi gửi. |
| BR-749, BR-750 | Xin 10 kg, gửi 6 kg, đếm được 5 kg. Chi nhánh tăng 5 kg và 1 kg chờ kết luận. |
| BR-745, BR-505 | Inventory Staff gọi API lấy phiếu nhập. Phản hồi không chứa giá. |
| BR-753 | Người kiểm mở màn hình tồn trong lúc kiểm. Số lượng của hàng đang kiểm bị ẩn. |
