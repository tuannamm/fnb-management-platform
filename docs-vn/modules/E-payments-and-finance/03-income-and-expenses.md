# E.3 — Thu chi

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [E.1](01-payments.md) · [A.6](../A-organization-management/06-branch-operations.md)

E.3 thuộc M23. E.3 không mở lại thanh toán bán hàng (BR-699–BR-706), tiền ra vào ngăn kéo trong ca (BR-577), tùy chọn duyệt phiếu chi (BR-516), đơn vị quản lý từng chứng từ (BR-522) hay thời hạn giữ chứng từ (BR-604). Khoản nợ nhà cung cấp thuộc E.4.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| E3-Q01 | Quán ghi nhận tiền chi và tiền nhận ngoài bán hàng thế nào? | Đã chốt · BR-714–BR-720 |

## E3-Q01 — Thu chi · **V1 + Enhance**

Phần việc này thuộc đợt 2. Trong đợt 1, tiền lấy khỏi ngăn kéo được ghi và xem xét theo BR-577.

### E3-Q01.1 — V1 theo dõi những quỹ nào?

**B.** Theo dõi một két cho mỗi chi nhánh và các tài khoản ngân hàng của doanh nghiệp. Số dư quỹ được tính từ các khoản đã ghi, như ví dụ dưới đây. Chuyển quỹ là chứng từ riêng, không tính vào thu hoặc chi. Số dư ngân hàng trong hệ thống là số tính ra và được đối chiếu với sao kê theo BR-724.

| Két CN01 trong ngày | Số tiền |
|---|---:|
| Đầu ngày | 1.200.000đ |
| Nhận từ các ca đã đóng | + 6.000.000đ |
| Mua rau, trái cây | − 700.000đ |
| Chuyển vào tài khoản ngân hàng | − 1.500.000đ |
| Cuối ngày | 5.000.000đ |

> **V1** · Két chi nhánh và tài khoản ngân hàng · **Enhance** · nhiều két trong một quán và kết nối phần mềm kế toán

### E3-Q01.2 — Ai lập và duyệt phiếu chi?

**B.** Accountant hoặc Branch Manager lập phiếu chi, thu khác và chuyển quỹ trong phạm vi của mình. Người khác có tùy chọn duyệt phiếu chi duyệt (BR-516), trừ ngoại lệ tại BR-517. Số dư quỹ chỉ đổi sau khi được duyệt. Chứng từ nêu quỹ, nhóm, số tiền, ngày, người nhận và lý do.

> **V1** · Một bước duyệt · **Enhance** · duyệt theo số tiền

### E3-Q01.3 — Phân nhóm chi phí thế nào?

**B.** Bắt đầu với các nhóm dưới đây. Accountant có phạm vi toàn doanh nghiệp được thêm, đổi tên hoặc ngừng dùng một nhóm. Chứng từ cũ giữ tên nhóm đã ghi. Nhóm lương chỉ hiện tổng tiền, chi tiết lương của từng người là dữ liệu L4 (BR-510).

| Nhóm chi có sẵn | Nhóm thu khác có sẵn |
|---|---|
| Nguyên liệu mua lẻ | Bán phế liệu |
| Thuê mặt bằng | Nhà cung cấp hoàn tiền |
| Điện, nước, internet | Góp thêm vốn |
| Lương và phụ cấp | Khác |
| Sửa chữa, dụng cụ | |
| Tiếp thị | |
| Khác | |

> **V1** · Nhóm chỉnh sửa được · **Enhance** · ngân sách theo nhóm

### E3-Q01.4 — Tiền mặt đi đâu sau khi đóng ca?

**B.** Khi đóng ca, thu ngân ghi số tiền để lại cho ca sau. Phần tiền đếm được còn lại chuyển vào két của quán, theo số đếm được chứ không theo số phải có (BR-574). Branch Manager hoặc người giữ két khác xác nhận số đã nhận. Nếu số nhận khác, ghi là chênh lệch bàn giao và xem xét như chênh lệch ca (BR-575). Khi một người làm cả hai việc, ghi rõ việc bàn giao chưa được xác nhận độc lập.

> **V1**

### E3-Q01.5 — Có bắt buộc chứng từ kèm theo không?

**B.** Cho đính kèm ảnh và PDF trên mọi chứng từ. Hiện "thiếu chứng từ" cho người duyệt và trong danh sách của Accountant khi chưa có file. Người duyệt quyết định có chấp nhận hay không. Xem file đính kèm là dữ liệu L3 và giữ bằng thời hạn của chứng từ (BR-604).

> **V1** · Đính kèm thủ công · **Enhance** · đọc hóa đơn từ ảnh

### E3-Q01.6 — Sửa phiếu sai thế nào?

**B.** Sửa hoặc xóa tự do khi chứng từ chưa được duyệt. Sau khi duyệt, sửa bằng bút toán đảo có duyệt riêng rồi lập chứng từ mới. Liên kết cả ba chứng từ. Bút toán đảo mang ngày lập của nó.

> **V1**

### E3-Q01.7 — V1 có chi phí định kỳ như tiền thuê nhà không?

**A.** Không. Accountant nhập từng lần và được sao chép một chứng từ cũ thành bản nháp mới. Bản sao không kèm file đính kèm và cần được duyệt riêng.

> **V1** · Sao chép chứng từ cũ · **Enhance** · bản nháp theo lịch
