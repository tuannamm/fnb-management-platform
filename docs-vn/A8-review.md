# Rà soát A.8 · Kiểm soát, bảo mật và quản trị nền tảng

[Thứ tự đọc](README.md) · [Quyết định](modules/A-organization-management/08-audit-security-and-platform.md) · [BRD](BRD.md) · [Phạm vi phát hành](release-scope.md) · [Tổng kết nhóm A](A-summary.md)

Đã ghi nhận đủ ba chủ đề. Bản rà soát phát hiện ba khoảng trống A8-R01–A8-R03. Cả ba đã chốt theo phương án B tại BR-634–BR-636. Cả 24 quyết định đều có phần cần thực hiện cho V1. Đây là rà soát đặc tả. Chưa kiểm thử trên phần mềm.

| Chủ đề | BRD | Chỉ V1 | Chỉ Enhance | Hỗn hợp | Đã loại | Tổng |
|---|---|---:|---:|---:|---:|---:|
| A8-Q01 · Nhật ký kiểm soát | BR-613–BR-619 | 4 | 0 | 3 | 0 | 7 |
| A8-Q02 · Nhân sự nền tảng, khôi phục và tranh chấp | BR-620–BR-626 | 3 | 0 | 4 | 0 | 7 |
| A8-Q03 · Sự cố, sao lưu và phục hồi | BR-627–BR-633 | 4 | 0 | 3 | 0 | 7 |
| A8-R01–R03 · Quyết định từ rà soát | BR-634–BR-636 | 3 | 0 | 0 | 0 | 3 |
| Tổng | BR-613–BR-636 | 14 | 0 | 10 | 0 | 24 |

## Đối chiếu nghiệp vụ

| Quy tắc đối chiếu | Kết quả |
|---|---|
| BR-473, BR-613 | Nhất quán. Đọc một dòng nhật ký không mở được toàn bộ chứng từ hoặc báo cáo. |
| BR-515, BR-617 | Nhất quán. Nhật ký không chứa giá trị cá nhân hoặc hạn chế đầy đủ. |
| BR-535–BR-537, BR-620, BR-625 | Nhất quán. Hỗ trợ chỉ xem, Người duyệt phê duyệt và nền tảng chỉ sửa hỏng hóc do phần mềm. |
| BR-453, BR-626 | Nhất quán. Organization Admin xác nhận đúng người, không đặt lại tài khoản cá nhân. |
| BR-517, BR-620 | Khác nhau có chủ đích. Doanh nghiệp một người được tự xác nhận. Nền tảng luôn cần hai người. |
| BR-582, BR-628–BR-629 | Đã sửa. Sự cố kéo dài của nền tảng nới giới hạn nhập bù. |
| BR-608, BR-630 | Nhất quán. Khôi phục thử cũng áp dụng lại các lần xóa sau đó. |

## Quyết định đã chốt từ rà soát

Mỗi tình huống giữ lại các phương án đã cân nhắc. Quy tắc chính xác nằm trong BRD.

### A8-R01 · Lời mời có hiệu lực bao lâu? (BR-322, BR-326)

BR-322 yêu cầu có hạn nhưng chưa nêu con số. Liên kết cũ gửi đến số điện thoại sau này đổi chủ vẫn là rủi ro.

- **A.** 24 giờ cho mọi người.
- **B.** 7 ngày với vai trò thông thường, 24 giờ với Organization Admin và vai trò nhạy cảm theo BR-508. Gửi lại thì tính hạn mới và hủy liên kết cũ.
- **C.** Đến khi có người dùng.

Đã chốt: **B** (BR-634).

### A8-R02 · Việc khóa khi tranh chấp có bị lạm dụng không? (BR-624)

Bất kỳ ai cũng có thể nhận là chủ để chặn Mây Coffee xuất dữ liệu hoặc đổi quản trị viên, không có ngày kết thúc.

- **A.** Khóa với mọi yêu cầu.
- **B.** Chỉ khóa khi người yêu cầu đưa ra bằng chứng ban đầu theo BR-622. Việc khóa kết thúc sau 30 ngày, trừ khi có bên chứng minh đang thương lượng, khởi kiện hoặc được cơ quan có thẩm quyền xem xét. Mở khóa vẫn cần hai người.
- **C.** Không bao giờ khóa nếu chưa có quyết định của tòa.

Đã chốt: **B** (BR-635).

### A8-R03 · Xây dựng V1 theo thứ tự nào? (mọi quyết định V1)

Riêng nhóm A có 385 quyết định có phần việc V1. Làm xong tất cả rồi mới cho quán đầu tiên dùng sẽ mất nhiều thời gian và chậm nhận phản hồi.

- **A.** Chỉ phát hành V1 khi xong toàn bộ.
- **B.** Xây V1 theo ba đợt. V1 chỉ hoàn tất sau đợt 3, không chuyển gì sang Enhance.
- **C.** Cắt V1 còn đợt 1, phần còn lại chuyển sang Enhance.

| Đợt | Mục tiêu | Nội dung chính |
|---|---|---|
| 1 | Một quán bán được trọn ngày | Thiết lập, tài khoản, MFA, vai trò, menu, giá, đơn hàng, thanh toán, ca, mã hóa, nhật ký, sao lưu |
| 2 | Một chuỗi vận hành nhiều quán | Kho, yêu cầu cấp hàng, nhiều thương hiệu, ủy quyền, điều chuyển giữa các quán, lưu trữ chi nhánh |
| 3 | Nền tảng phục vụ nhiều doanh nghiệp | Quyền hỗ trợ, xuất toàn bộ, tạm ngưng, đóng doanh nghiệp, xóa tự động theo hạn, trang trạng thái |

Đã chốt: **B** (BR-636). Các biện pháp bảo vệ dữ liệu khách hàng thật phải có ngay từ đợt 1. Trước đợt 3, nhân sự nền tảng xử lý yêu cầu xuất, xóa và đóng theo quy trình bằng văn bản cần hai người.

## Tình huống nghiệm thu đề xuất

| Yêu cầu | Tình huống và kết quả mong đợi |
|---|---|
| BR-614 | Một tài khoản nền tảng tìm cách sửa dòng nhật ký. Máy chủ từ chối. |
| BR-620–BR-622 | Một người giữ cả ba vai trò nền tảng và tự hoàn tất việc khôi phục. Hệ thống từ chối. |
| BR-624 | Trong lúc khóa, gán vai trò cho thu ngân mới. Thao tác thành công, còn thêm Organization Admin thì bị từ chối. |
| BR-628–BR-630 | Lần khôi phục thử ghi lại điểm phục hồi và thời gian thực hiện. So sánh cả hai với mục tiêu 15 phút và 4 giờ. |
| BR-631 | Dừng hệ thống chính khi kiểm thử. Trang trạng thái vẫn mở được. |
