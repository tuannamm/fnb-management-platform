# Rà soát A.5 · Cấu hình và kế thừa

[Thứ tự đọc](README.md) · [Quyết định](modules/A-organization-management/05-configuration-and-inheritance.md) · [BRD](BRD.md) · [Phạm vi phát hành](release-scope.md)

Đã ghi nhận đủ ba chủ đề cùng phạm vi bán hàng V1 tại A5-R01. Cả 22 quyết định đều có phần cần thực hiện cho V1. Bản rà soát không phát hiện tình huống còn mở trong A.5. Đây là rà soát đặc tả. Chưa kiểm thử trên phần mềm.

| Chủ đề | BRD | Chỉ V1 | Chỉ Enhance | Hỗn hợp | Đã loại | Tổng |
|---|---|---:|---:|---:|---:|---:|
| A5-Q01 · Kế thừa và giá trị riêng | BR-543–BR-549 | 3 | 0 | 4 | 0 | 7 |
| A5-Q02 · Thay đổi cấu hình | BR-550–BR-556 | 4 | 0 | 3 | 0 | 7 |
| A5-Q03 · Cấu hình V1 và danh sách thiết lập ban đầu | BR-557–BR-563 | 4 | 0 | 3 | 0 | 7 |
| A5-R01 · Phạm vi bán hàng V1 | BR-564 | 0 | 0 | 1 | 0 | 1 |
| Tổng | BR-543–BR-564 | 11 | 0 | 11 | 0 | 22 |

## Đối chiếu nghiệp vụ

| Quy tắc đối chiếu | Kết quả |
|---|---|
| BR-11, BR-544 | Nhất quán. V1 dùng chủ thể pháp lý của doanh nghiệp. Giá trị riêng theo thương hiệu và chi nhánh vẫn thuộc Enhance. |
| BR-502, BR-549 | Nhất quán. Product Manager quyết định nơi bán món. Branch Manager tạm dừng món. |
| BR-516, BR-548, BR-553 | Nhất quán. Đề xuất giá không đồng nghĩa với duyệt. BR-517 áp dụng cho doanh nghiệp một người. |
| BR-545, BR-551–BR-552 | Nhất quán. Giá chung mới áp dụng ngay, giữ giá riêng và không đổi món đã gọi. |
| BR-37, BR-556 | Nhất quán. Giờ chốt mới không chuyển giao dịch cũ sang ngày kinh doanh khác. |
| BR-44, BR-561 | Nhất quán. Chi nhánh nháp không có giao dịch nên bản nháp chưa dùng vẫn xóa được. |
| BR-537, BR-557 | Nhất quán. Nền tảng hướng dẫn thiết lập, không nhập dữ liệu thay doanh nghiệp. |
| Loại bỏ POS, BR-564 | Nhất quán. Ghi đơn trên trình duyệt cần kết nối mạng. Không đưa trở lại ứng dụng POS chuyên dụng hoặc xử lý ngoại tuyến. |

## Chuyển sang chủ đề sau

| Chủ đề | Cần quyết định |
|---|---|
| A.6 | Quyền của Phục vụ và Thu ngân, ca bán hàng và gián đoạn tại chi nhánh. |
| BR-508 | Ghi nhận thu chi là quyền nhạy cảm. Cần chốt thu ngân nhận tiền có thuộc diện này không (A6-Q01.7). |
| M10 | Món chưa có giá đã duyệt không được gọi. |
| M13, M20, M22 | Chi tiết đơn hàng, thanh toán, hoàn tiền và ca trong phạm vi BR-564. |
| M21 | Thuế và hóa đơn cho bán hàng V1. Cần kiểm tra quy định hiện hành của Việt Nam. |

## Tình huống nghiệm thu đề xuất

| Yêu cầu | Tình huống và kết quả mong đợi |
|---|---|
| BR-545, BR-546 | CN07 có giá riêng bằng giá chung. Giá chung thay đổi và CN07 giữ nguyên cho đến khi chọn dùng giá chung. |
| BR-553–BR-554 | Một đề xuất xuất phát từ giá 30.000đ. Thay đổi khác lên 33.000đ được duyệt trước. Người duyệt phải xem lại trước khi chấp nhận đề xuất cũ. |
| BR-552 | Đơn mở trước khi đổi giá và thanh toán sau đó. Các món giữ giá đã ghi lúc gọi. |
| BR-558–BR-560 | Mọi mục bắt buộc đã đủ. Chi nhánh vẫn là bản nháp cho đến khi người có quyền kích hoạt. |
| BR-561, BR-564 | Gửi đơn đến chi nhánh nháp qua API. Máy chủ từ chối. |
