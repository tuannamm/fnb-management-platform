# Rà soát A.6 · Mô hình vận hành chi nhánh

[Thứ tự đọc](README.md) · [Quyết định](modules/A-organization-management/06-branch-operations.md) · [BRD](BRD.md) · [Phạm vi phát hành](release-scope.md)

Đã ghi nhận đủ ba chủ đề. Cả 21 quyết định đều có phần cần thực hiện cho V1. Ba tình huống A6-R01–A6-R03 cần quyết định. Đây là rà soát đặc tả. Chưa kiểm thử trên phần mềm.

| Chủ đề | BRD | Chỉ V1 | Chỉ Enhance | Hỗn hợp | Đã loại | Tổng |
|---|---|---:|---:|---:|---:|---:|
| A6-Q01 · Vai trò bán hàng và luồng phục vụ | BR-565–BR-571 | 5 | 0 | 2 | 0 | 7 |
| A6-Q02 · Ca bán hàng và tiền mặt | BR-572–BR-578 | 4 | 0 | 3 | 0 | 7 |
| A6-Q03 · Trạng thái chi nhánh và gián đoạn | BR-579–BR-585 | 2 | 0 | 5 | 0 | 7 |
| Tổng | BR-565–BR-585 | 11 | 0 | 10 | 0 | 21 |

## Một ngày làm việc trong V1

```text
Quán mở theo giờ hoạt động → thu ngân mở ca
    → nhân viên tạo đơn → pha chế làm món → thu ngân xác nhận thanh toán
    → thu ngân đếm tiền và đóng ca → người có quyền duyệt xem xét chênh lệch
    → giờ chốt → tổng kết ngày
```

## Đối chiếu nghiệp vụ

| Quy tắc đối chiếu | Kết quả |
|---|---|
| BR-508, BR-571, BR-577 | Nhất quán. Nhận tiền là quyền thông thường. Tiền ngoài đơn vẫn phải qua người duyệt. |
| BR-458, BR-513, BR-516 | Nhất quán. Branch Manager có tùy chọn duyệt phải dùng MFA. Hạn 15 phút và 8 giờ áp dụng khi dùng các tùy chọn đó, không áp dụng cho việc khác. |
| BR-552, BR-582 | Nhất quán. Đơn nhập bù dùng giá có hiệu lực lúc khách gọi món. |
| BR-37, BR-578, BR-582 | Nhất quán. Doanh thu theo thời điểm thanh toán thực tế, không theo lúc đóng ca. |
| BR-567, BR-581 | Nhất quán. Quán tạm dừng từ chối món mới nhưng vẫn thu tiền đơn cũ. |
| Loại bỏ ngoại tuyến, BR-582 | Nhất quán. Giấy thay thiết bị khi mất mạng. Không lưu gì để gửi sau. |

## Cần quyết định

Các khuyến nghị dưới đây là đề xuất, chưa thay đổi yêu cầu đã chốt.

### A6-R01 · Khoản tiền mặt nhập bù tính vào ca nào? (BR-574, BR-582)

Nam nhận 60.000đ tiền mặt lúc 19:20 khi mất mạng. Hà nhập bù đơn lúc 20:15 trong ca của Hà. Ngăn tiền của Nam thừa 60.000đ, ngăn tiền của Hà thiếu 60.000đ.

- **A.** Chấp nhận cả hai chênh lệch và giải thích trong lý do.
- **B.** Đơn nhập bù ghi rõ thu ngân đã nhận tiền và tính vào ca của người đó. Nếu ca đã đóng, tính lại chênh lệch và gửi xem xét lại.
- **C.** Chỉ thu ngân đã nhận tiền mới được nhập bù.

Khuyến nghị: **B**. Phương án này sẽ sửa dòng ca trong BR-582.

### A6-R02 · Ai hoàn tiền cho đơn đã trả? (BR-567, BR-570–BR-571)

Khách mang đi trả tiền trước nên làm sai món thường phải hoàn tiền. BR-571 xếp hoàn tiền là quyền nhạy cảm, nhưng chưa có vai trò hoặc tùy chọn nào cho việc này.

- **A.** Thu ngân nào cũng tự hoàn được.
- **B.** Thu ngân yêu cầu hoàn tiền kèm lý do, người có tùy chọn duyệt hoàn tiền mới duyệt. Tiền mặt trừ vào ca đang mở của người yêu cầu. Khoản thanh toán gốc vẫn giữ trong lịch sử.
- **C.** Chỉ Accountant hoàn tiền.

Khuyến nghị: **B**. M20 quy định hoàn một phần và chuyển khoản lại cho khách.

### A6-R03 · Chi nhánh mới có người duyệt bằng cách nào? (BR-516, BR-558, BR-584)

Gán Branch Manager không kèm tùy chọn duyệt nào. Chi nhánh mới có thể mở cửa mà không ai duyệt được việc hủy món, chênh lệch ca hoặc hoàn tiền.

- **A.** Chỉ dựa vào cảnh báo tại BR-584.
- **B.** Khi gán Branch Manager, hệ thống gợi ý bộ tùy chọn duyệt hủy món, chênh lệch ca và hoàn tiền. Organization Admin xác nhận hoặc bỏ từng mục. Danh sách thiết lập cũng báo chi nhánh chưa có người duyệt.
- **C.** Tự động gộp các tùy chọn này vào Branch Manager.

Khuyến nghị: **B**. Việc cấp quyền vẫn là chủ động theo BR-516.

## Chuyển sang chủ đề sau

| Chủ đề | Cần quyết định |
|---|---|
| M13 | Giảm giá, món tặng và đổi món sau khi đã gửi. |
| M20 | Hoàn một phần, chọn sai phương thức thanh toán và chuyển khoản chưa nhận được. |
| M22 | In hoặc xuất báo cáo ca. |
| M25–M27 | Ảnh hưởng đến tồn khi hủy món đã làm. |
| Tài chính | Khóa kỳ kế toán và chuyển tiền ra vào đã duyệt thành phiếu chi. |

## Tình huống nghiệm thu đề xuất

| Yêu cầu | Tình huống và kết quả mong đợi |
|---|---|
| BR-567, BR-570 | Đơn mang đi chưa trả tiền. Món không vào danh sách cần làm. |
| BR-572–BR-573 | Nam mở ca thứ hai khi ca đầu còn mở. Hệ thống từ chối. |
| BR-574 | Gọi API xem số phải có trước khi gửi số đếm được. Máy chủ không trả về. |
| BR-581 | Gửi món gọi thêm đến quán đang tạm dừng bằng cách gọi thẳng API. Máy chủ từ chối. |
| BR-582 | Đơn nhập bù ghi ngày cách đây ba ngày. Hệ thống từ chối. |
