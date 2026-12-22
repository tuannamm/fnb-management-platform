# E.2 — Thuế và hóa đơn

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [E.1](01-payments.md)

E.2 thuộc M21. E.2 không mở lại giá đã gồm thuế (BR-663), biên nhận (BR-697), chủ thể pháp lý của chi nhánh (BR-08–BR-12) hay hoàn tiền (BR-706).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| E2-Q01 | V1 lập hóa đơn hợp pháp và tách thuế thế nào? | Đang thảo luận |

## Các điểm pháp lý đã tra cứu ngày 2026-12-22

Luật sư hoặc tư vấn thuế phải xác nhận mọi điểm dưới đây trước khi phát hành.

- Nghị định 254/2026/NĐ-CP về hóa đơn điện tử có hiệu lực từ 2026-07-01 ([Sở Tư pháp Bắc Ninh](https://stp.bacninh.gov.vn/news/-/details/184511/toan-van-nghi-inh-so-2542026n-cp-ve-hoa-on-ien-tu-chung-tu-ien-tu-135167814)). Nghị định được dẫn là thay thế Nghị định 123/2020 và 70/2025. Chưa đọc được chính điều khoản bãi bỏ.
- Điều 6.1(c) nêu ăn uống và nhà hàng trong nhóm bán trực tiếp dùng hóa đơn điện tử từ máy tính tiền. Điều 6.1(d) áp dụng cho hộ kinh doanh có doanh thu năm trên 1 tỷ đồng ([văn bản nghị định](https://lawplayer.com/vn/act/vn-congbao-469957)). Chưa rõ điểm (c) có áp dụng cho hộ ăn uống dưới mức đó hay không.
- Điều 3.4 mô tả máy tính tiền là một thiết bị điện tử hoặc nhiều thiết bị kết hợp bằng giải pháp công nghệ thông tin. Chưa xác nhận được phần mềm chạy trên trình duyệt có đủ điều kiện hay không.
- Mức giảm thuế GTGT từ 10% xuống 8% được dẫn là hết hạn ngày 2026-12-31, chưa tìm thấy văn bản gia hạn ([Thư Viện Pháp Luật](https://thuvienphapluat.vn/ma-so-thue/bai-viet/nam-2027-co-con-ap-dung-muc-thue-suat-thue-gtgt-8-nua-khong-240170.html)).
- Hộ kinh doanh ăn uống được dẫn là nộp 3% thuế GTGT và 1,5% thuế TNCN trên doanh thu, với mức miễn 1 tỷ đồng mỗi năm ([TAF](https://taf.vn/thue-ho-kinh-doanh-2026.html)). Nguồn cũ hơn ghi 500 triệu đồng.

## E2-Q01 — Thuế và hóa đơn · Đang thảo luận

Các phương án dưới đây là đề xuất. Chưa có nội dung nào là yêu cầu đã chốt. Đề xuất xếp phần việc này vào đợt 1, vì quán bắt buộc lập hóa đơn sẽ không dùng được V1 trọn ngày nếu thiếu.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| E2-Q01.1 | V1 lập hóa đơn điện tử thế nào? | Không lập, quán nhập lại từng đơn ở phần mềm khác | Kết nối với một nhà cung cấp hóa đơn điện tử | Nền tảng tự trở thành nhà cung cấp |
| E2-Q01.2 | Lập hóa đơn khi nào? | Gộp một lần vào cuối tháng | Tự động khi xác nhận thanh toán | Chỉ khi khách yêu cầu |
| E2-Q01.3 | Xử lý thông tin người mua thế nào? | Luôn bắt buộc | Mặc định bán cho người tiêu dùng, nhập thông tin trước khi thanh toán nếu khách yêu cầu | Không bao giờ ghi |
| E2-Q01.4 | Quản lý mức thuế thế nào? | Cố định trong phần mềm | Cấu hình theo chủ thể pháp lý gồm phương pháp, mức thuế, ngày áp dụng và nhóm thuế của từng món | Nhập cho từng đơn |
| E2-Q01.5 | Nhà cung cấp bị gián đoạn thì sao? | Ngừng bán | Vẫn bán, hóa đơn chờ trên máy chủ và được gửi lại, có danh sách và cảnh báo | Bỏ qua hóa đơn |
| E2-Q01.6 | Hóa đơn xử lý thế nào sau khi hoàn tiền hoặc sai sót? | Xóa | Lập hóa đơn điều chỉnh hoặc thay thế liên kết với hóa đơn gốc qua nhà cung cấp | Không làm gì |
| E2-Q01.7 | V1 có phí phục vụ và phụ thu ngày lễ không? | Không | Cộng phần trăm vào hóa đơn | Quy tắc theo ngày và khu vực |

**Enhance** · Nhiều nhà cung cấp, phí phục vụ và phụ thu, tự động kê khai thuế và người mua tự nhập thông tin.
