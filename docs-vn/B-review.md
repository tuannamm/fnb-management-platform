# Rà soát nhóm B · Sản phẩm, thực đơn và giá

[Thứ tự đọc](README.md) · [BRD](BRD.md) · [Phạm vi phát hành](release-scope.md) · [Tổng kết nhóm A](A-summary.md)

Đã ghi nhận đủ năm phần. Bản rà soát phát hiện hai khoảng trống B5-R01 và B5-R02. Cả hai đã chốt theo phương án B tại BR-669–BR-670. Cả 34 quyết định đều có phần cần thực hiện cho V1. Đây là rà soát đặc tả. Chưa kiểm thử trên phần mềm.

| Phần | BRD | Chỉ V1 | Chỉ Enhance | Hỗn hợp | Đã loại | Tổng |
|---|---|---:|---:|---:|---:|---:|
| [B.1](modules/B-products-and-menus/01-products.md) · Món và danh mục | BR-637–BR-643 | 4 | 0 | 3 | 0 | 7 |
| [B.2](modules/B-products-and-menus/02-variants-and-options.md) · Size và tùy chọn | BR-644–BR-650 | 4 | 0 | 3 | 0 | 7 |
| [B.3](modules/B-products-and-menus/03-combos.md) · Combo | BR-651–BR-656 | 4 | 0 | 2 | 0 | 6 |
| [B.4](modules/B-products-and-menus/04-menus.md) · Hiển thị thực đơn | BR-657–BR-662 | 4 | 0 | 2 | 0 | 6 |
| [B.5](modules/B-products-and-menus/05-prices.md) · Quy tắc giá bán | BR-663–BR-668 | 3 | 0 | 3 | 0 | 6 |
| B5-R01–R02 · Quyết định từ rà soát | BR-669–BR-670 | 2 | 0 | 0 | 0 | 2 |
| Tổng | BR-637–BR-670 | 21 | 0 | 13 | 0 | 34 |

## Đợt xây dựng

| Đợt | Phần việc của nhóm B |
|---|---|
| 1 | Món, danh mục, size, tùy chọn, thông tin dị ứng, màn hình ghi đơn, giá và cảnh báo |
| 2 | Liên kết tồn cho hàng bán sẵn (BR-643), combo (BR-651–BR-656), trang menu cho khách (BR-662), đổi giá hàng loạt (BR-666), cảnh báo giá combo lỗi thời (BR-670) |
| 3 | Không có |

## Đối chiếu nghiệp vụ

| Quy tắc đối chiếu | Kết quả |
|---|---|
| BR-502, BR-549, BR-641, BR-648, BR-655, BR-660 | Nhất quán. Món, size, tùy chọn và combo theo cùng một quy tắc về việc gọi được hay không, máy chủ kiểm tra lại. |
| BR-547, BR-661 | Nhất quán. Chi nhánh mới bán menu chung ngay từ đầu. |
| BR-548, BR-553, BR-647, BR-653, BR-665 | Nhất quán. Mọi giá đều cần duyệt, thay đổi bất thường cần xác nhận riêng. |
| BR-552, BR-650, BR-654 | Nhất quán. Đơn giữ tên, giá và doanh thu combo đã chia. |
| BR-587, BR-656 | Nhất quán. Thành phần combo bị thiếu được hoàn theo phần đã ghi. |
| BR-510, BR-642, BR-662 | Nhất quán. Trang cho khách chỉ có dữ liệu công khai và hiện "chưa khai báo" khi không rõ thông tin dị ứng. |

## Quyết định đã chốt từ rà soát

Mỗi tình huống giữ lại các phương án đã cân nhắc. Quy tắc chính xác nằm trong BRD.

### B5-R01 · Phát hiện giá nhập sai lần đầu thế nào? (BR-638, BR-665)

BR-665 so giá mới với giá hiện tại. Món mới chưa có giá hiện tại, nên gõ 3.500đ thay vì 35.000đ sẽ không có cảnh báo.

- **A.** Dựa vào người duyệt.
- **B.** Với giá đặt lần đầu, hiện giá thấp nhất và cao nhất trong cùng danh mục. Cảnh báo khi giá mới thấp hơn một nửa giá thấp nhất hoặc cao hơn gấp đôi giá cao nhất, cũng cần xác nhận riêng.
- **C.** Mọi giá đặt lần đầu cần thêm người duyệt thứ hai.

Đã chốt: **B** (BR-669). Khi danh mục chưa có giá nào khác, hiện rõ là không có gì để so sánh.

### B5-R02 · Phát hiện giá combo lỗi thời thế nào? (BR-653, BR-666)

Tăng giá cà phê sữa không làm đổi combo sáng. Giảm giá lẻ thậm chí có thể khiến combo đắt hơn mua từng món.

- **A.** Product Manager tự nhớ kiểm tra.
- **B.** Khi giá một thành phần đổi, liệt kê các combo bị ảnh hưởng và báo cho Product Manager. Cảnh báo khi combo bằng hoặc đắt hơn tổng các món rẻ nhất được phép khi mua lẻ.
- **C.** Tự động đổi giá combo.

Đã chốt: **B** (BR-670). Phần này thuộc đợt 2 cùng với combo.

## Chuyển sang chủ đề sau

| Chủ đề | Cần quyết định |
|---|---|
| M13 | Giảm giá, món tặng và thay đổi sau khi gửi. |
| M21 | Thuế suất, đối tượng chịu thuế và cách ghi hóa đơn. |
| M26 | Nguyên liệu cho từng size, tùy chọn và thành phần combo. |
| M46 | Báo cáo theo món, size, tùy chọn và danh mục. |

## Tình huống nghiệm thu đề xuất

| Yêu cầu | Tình huống và kết quả mong đợi |
|---|---|
| BR-641, BR-660 | Món bị tạm dừng khi Nam đang ghi đơn. Hệ thống từ chối khi gửi và nêu tên món. |
| BR-646 | Đơn gửi qua API có hai size cho một ly. Máy chủ từ chối. |
| BR-654 | Cộng các phần doanh thu combo của 1.000 đơn ngẫu nhiên. Mỗi tổng bằng đúng giá combo. |
| BR-661 | Tạo chi nhánh mới. Quán bán mọi món, trừ những món Product Manager loại ra sau đó. |
