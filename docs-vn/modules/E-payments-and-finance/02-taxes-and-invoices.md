# E.2 — Thuế và hóa đơn

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [E.1](01-payments.md)

E.2 thuộc M21. E.2 không mở lại giá đã gồm thuế (BR-663), biên nhận (BR-697), chủ thể pháp lý của chi nhánh (BR-08–BR-12) hay hoàn tiền (BR-706).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| E2-Q01 | V1 lập hóa đơn hợp pháp và tách thuế thế nào? | Đã chốt · BR-707–BR-713 |

## Các điểm pháp lý đã tra cứu ngày 2026-12-22

Luật sư hoặc tư vấn thuế phải xác nhận mọi điểm dưới đây trước khi phát hành.

- Nghị định 254/2026/NĐ-CP về hóa đơn điện tử có hiệu lực từ 2026-07-01 ([Sở Tư pháp Bắc Ninh](https://stp.bacninh.gov.vn/news/-/details/184511/toan-van-nghi-inh-so-2542026n-cp-ve-hoa-on-ien-tu-chung-tu-ien-tu-135167814)). Nghị định được dẫn là thay thế Nghị định 123/2020 và 70/2025. Chưa đọc được chính điều khoản bãi bỏ.
- Điều 6.1(c) nêu ăn uống và nhà hàng trong nhóm bán trực tiếp dùng hóa đơn điện tử từ máy tính tiền. Điều 6.1(d) áp dụng cho hộ kinh doanh có doanh thu năm trên 1 tỷ đồng ([văn bản nghị định](https://lawplayer.com/vn/act/vn-congbao-469957)). Chưa rõ điểm (c) có áp dụng cho hộ ăn uống dưới mức đó hay không.
- Điều 3.4 mô tả máy tính tiền là một thiết bị điện tử hoặc nhiều thiết bị kết hợp bằng giải pháp công nghệ thông tin. Chưa xác nhận được phần mềm chạy trên trình duyệt có đủ điều kiện hay không.
- Mức giảm thuế GTGT từ 10% xuống 8% được dẫn là hết hạn ngày 2026-12-31, chưa tìm thấy văn bản gia hạn ([Thư Viện Pháp Luật](https://thuvienphapluat.vn/ma-so-thue/bai-viet/nam-2027-co-con-ap-dung-muc-thue-suat-thue-gtgt-8-nua-khong-240170.html)).
- Hộ kinh doanh ăn uống được dẫn là nộp 3% thuế GTGT và 1,5% thuế TNCN trên doanh thu, với mức miễn 1 tỷ đồng mỗi năm ([TAF](https://taf.vn/thue-ho-kinh-doanh-2026.html)). Nguồn cũ hơn ghi 500 triệu đồng.

## E2-Q01 — Thuế và hóa đơn · **V1 + Enhance**

Phần việc này thuộc đợt 1.

### E2-Q01.1 — V1 lập hóa đơn điện tử thế nào?

**B.** Kết nối với một nhà cung cấp hóa đơn điện tử. Doanh nghiệp tự ký hợp đồng với nhà cung cấp và đăng ký chủ thể pháp lý của mình (BR-08–BR-09), nền tảng gửi dữ liệu bán hàng thay doanh nghiệp. Organization Admin bật chức năng cho từng chủ thể pháp lý sau khi xác định nghĩa vụ cùng tư vấn thuế. Khi tắt, hiện rõ là không lập hóa đơn. Trước khi phát hành, xác nhận với nhà cung cấp và tư vấn thuế rằng hệ thống chạy trên trình duyệt đáp ứng quy định hiện hành.

> **V1** · Một nhà cung cấp · **Enhance** · nhiều nhà cung cấp

### E2-Q01.2 — Lập hóa đơn khi nào?

**B.** Tự động lập hóa đơn khi xác nhận thanh toán, một lần cho mỗi đơn đã trả tiền. Dùng món, giảm giá và số tiền đã ghi trên đơn. Biên nhận (BR-697) hiện thêm mã tra cứu hóa đơn khi có. Tư vấn thuế xác nhận thời điểm lập chính xác, nhất là khi khách trả tiền trước lúc được phục vụ.

> **V1**

### E2-Q01.3 — Xử lý thông tin người mua thế nào?

**B.** Mặc định lập hóa đơn bán cho người tiêu dùng, ghi theo cách quy định yêu cầu. Khi khách cần hóa đơn công ty, thu ngân nhập mã số thuế, tên, địa chỉ và email trước khi xác nhận thanh toán. Chỉ thu thập các trường hóa đơn cần, không dùng cho việc khác và giữ cùng hóa đơn (BR-604).

> **V1** · Thu ngân nhập · **Enhance** · người mua tự nhập thông tin

### E2-Q01.4 — Quản lý mức thuế thế nào?

**B.** Lưu cấu hình thuế cho từng chủ thể pháp lý gồm phương pháp tính, mức thuế của từng nhóm và ngày áp dụng. Gán mỗi món, tùy chọn và thành phần combo vào một nhóm thuế. Accountant đề xuất, người khác có tùy chọn duyệt tương ứng duyệt, trừ ngoại lệ tại BR-517. Mức mới áp dụng từ ngày bắt đầu và không đổi hóa đơn đã lập. Giá trên menu giữ nguyên khi mức thuế đổi, vì đã gồm thuế (BR-663).

| Từ ngày | Nhóm "Đồ ăn uống" | Ghi chú |
|---|---:|---|
| 2025-07-01 | 8% | Ví dụ minh họa, cần kiểm tra |
| 2027-01-01 | 10% | Nếu mức giảm không được gia hạn |

> **V1** · Cấu hình thuế theo ngày · **Enhance** · tự động kê khai thuế

### E2-Q01.5 — Nhà cung cấp bị gián đoạn thì sao?

**B.** Vẫn bán hàng. Hóa đơn chờ trên máy chủ và được gửi lại tự động, không tạo trùng (BR-676). Accountant thấy danh sách hóa đơn đang chờ hoặc bị từ chối kèm lý do. Cảnh báo cho Accountant và Organization Admin khi hóa đơn gần đến hạn theo quy định. Hàng chờ này nằm trên máy chủ, không phải xử lý ngoại tuyến.

> **V1**

### E2-Q01.6 — Hóa đơn xử lý thế nào sau khi hoàn tiền hoặc sai sót?

**B.** Không xóa hóa đơn đã lập. Lập hóa đơn điều chỉnh hoặc thay thế qua nhà cung cấp, liên kết với hóa đơn gốc và khoản hoàn tiền hoặc lý do. Khoản hoàn tiền đã duyệt tự chuẩn bị chứng từ này. Các sửa đổi khác do Accountant yêu cầu và người khác duyệt, trừ ngoại lệ tại BR-517. Tư vấn thuế xác nhận từng trường hợp cần loại chứng từ nào.

> **V1**

### E2-Q01.7 — V1 có phí phục vụ và phụ thu ngày lễ không?

**A.** Không. Khách trả theo giá trên menu sau khi trừ giảm giá. Quán muốn thu thêm vào ngày lễ thì đổi giá trước, ví dụ theo BR-666.

> **V1** · Chỉ theo giá menu · **Enhance** · phí phục vụ và phụ thu
