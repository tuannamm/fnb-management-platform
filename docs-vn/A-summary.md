# Tổng kết nhóm A · Tổ chức và quản trị

[Thứ tự đọc](README.md) · [BRD](BRD.md) · [Phạm vi phát hành](release-scope.md) · [Bảng thuật ngữ](glossary.md)

Nhóm A đã ghi nhận đủ 8 phần với 649 quyết định, trong đó 401 quyết định có phần việc V1. Bản tổng kết này không thêm yêu cầu mới. Quy tắc chính xác nằm trong BRD. Chưa có phần mềm nào được xây dựng hoặc kiểm thử.

## Quyết định theo từng phần

| Phần | BRD | Chỉ V1 | Chỉ Enhance | Hỗn hợp | Đã loại | Tổng | Rà soát |
|---|---|---:|---:|---:|---:|---:|---|
| A.1 · Cấu trúc tổ chức | BR-01–BR-243, BR-809–BR-811 | 39 | 177 | 30 | 0 | 246 | [A.1](A1-review.md) |
| A.2 · Người dùng và định danh | BR-244–BR-463, BR-815 | 106 | 60 | 44 | 11 | 221 | [A.2](A2-review.md) |
| A.3 · Vai trò và phân quyền | BR-464–BR-520, BR-812–BR-814 | 34 | 0 | 26 | 0 | 60 | [A.3](A3-review.md) |
| A.4 · Sở hữu và chia sẻ dữ liệu | BR-521–BR-542 | 13 | 0 | 9 | 0 | 22 | [A.4](A4-review.md) |
| A.5 · Cấu hình và kế thừa | BR-543–BR-564 | 11 | 0 | 11 | 0 | 22 | [A.5](A5-review.md) |
| A.6 · Vận hành chi nhánh | BR-565–BR-588 | 14 | 0 | 10 | 0 | 24 | [A.6](A6-review.md) |
| A.7 · Quản lý vòng đời | BR-589–BR-612 | 17 | 0 | 7 | 0 | 24 | [A.7](A7-review.md) |
| A.8 · Kiểm soát, bảo mật và nền tảng | BR-613–BR-636, BR-803–BR-808 | 20 | 0 | 10 | 0 | 30 | [A.8](A8-review.md) |
| Tổng | BR-01–BR-636, BR-803–BR-815 | 254 | 237 | 147 | 11 | 649 | |

## V1 làm được gì

```text
Nền tảng tạo doanh nghiệp → quản trị viên đăng nhập bằng MFA → thiết lập có hướng dẫn
    → thương hiệu, menu và giá → kích hoạt chi nhánh → mời nhân viên với vai trò đúng phạm vi
    → thu ngân mở ca → nhân viên ghi đơn → xác nhận thanh toán thủ công
    → đóng ca có đếm tiền → tổng kết ngày
    → chi nhánh yêu cầu cấp hàng → kho xuất → chi nhánh nhận
```

## Nguyên tắc chính

| Nguyên tắc | Tham chiếu |
|---|---|
| Mỗi doanh nghiệp được cách ly và sở hữu dữ liệu của mình | BR-04, BR-521 |
| Vai trò luôn đi kèm phạm vi, các vai trò khác nhau không mở rộng cho nhau | BR-471 |
| Có quyền, chứng minh danh tính và được người khác duyệt là ba bước kiểm tra riêng | BR-508, BR-511, BR-516 |
| Không ai tự duyệt yêu cầu của mình, trừ doanh nghiệp một người và phải ghi rõ | BR-517 |
| Dữ liệu cá nhân được mã hóa, máy chủ chỉ trả giá trị được phép | BR-427, BR-510 |
| Dùng theo giá trị chung, không sao chép | BR-543–BR-549 |
| Bán hàng cần kết nối mạng. Đơn ghi giấy được nhập bù và đánh dấu rõ | BR-564, BR-582 |
| Không viết lại lịch sử | BR-552, BR-614 |

## Ngoài phạm vi V1

- Đơn vị sản xuất, nhượng quyền, góp vốn, chuyển nhượng và chia sẻ giữa các doanh nghiệp (A1-Q08–A1-Q12).
- Khách tự đặt món, cổng thanh toán, giao hàng, màn hình bếp và in phiếu.
- Vai trò tự tạo, tùy chỉnh cấp duyệt, lên lịch thay đổi và phát hiện bất thường.
- Ứng dụng POS chuyên dụng và xử lý ngoại tuyến đã bị loại khỏi sản phẩm.

## Điều kiện trước khi phát hành

| Điều kiện | Nguồn |
|---|---|
| Ít nhất hai người vận hành nền tảng đủ điều kiện và có lịch trực | BR-620, BR-627 |
| Rà soát pháp lý về hạn lưu, yêu cầu xóa, báo lộ dữ liệu và nghĩa vụ với dữ liệu cá nhân | BR-603, BR-606, BR-616, BR-632 |
| Điều khoản dịch vụ về tạm ngưng, đóng, xuất và sử dụng dữ liệu | BR-540, BR-597, BR-600, BR-607, BR-612 |
| Xác nhận kỹ thuật cho mục tiêu 15 phút và 4 giờ, kèm một lần khôi phục thử thành công | BR-628–BR-630 |
| Tư vấn thuế và nhà cung cấp xác nhận quy định thuế, hóa đơn điện tử, gồm việc hệ thống trên trình duyệt có đủ điều kiện hay không | BR-707–BR-712 |

## Câu hỏi chuyển sang nhóm khác

| Nhóm | Câu hỏi |
|---|---|
| B · M06–M10 | Cấu trúc giá, món chưa có giá đã duyệt, tùy chọn món và combo |
| C · M12–M13 | Giảm giá, món tặng, đổi món đã gửi, tách và gộp đơn |
| E · M20–M24 | Hoàn một phần, chọn sai phương thức thanh toán, chuyển khoản chưa nhận được, khóa kỳ kế toán, trường được xuất |
| F · M25–M29 | Thời điểm trừ tồn, xung đột nguồn xuất, ngưỡng duyệt, ảnh hưởng tồn khi hủy món |
| J · M46, M50 | Danh sách báo cáo kèm mức dữ liệu, gói dịch vụ và phí |
| Mọi module | Tùy chọn duyệt, thao tác nhạy cảm, gửi trùng, cấp quản lý bản ghi, sự kiện nhật ký và hạn lưu |

## Trạng thái

Mọi chủ đề của nhóm A đã được chốt. Các tình huống R04–R09 trong [rà soát A.1](A1-review.md) vẫn mở vì phụ thuộc vào nhóm sau hoặc phần Enhance. A8-R01–A8-R03 đã chốt tại BR-634–BR-636, trong đó BR-636 quy định các đợt xây dựng V1. Các điều kiện trước khi phát hành và câu hỏi ở trên vẫn cần xử lý.

Nhóm tiếp theo: [B — Sản phẩm, thực đơn và giá](modules/B-products-and-menus/01-products.md). Đơn hàng, ca và kho đều phụ thuộc vào món và giá.
