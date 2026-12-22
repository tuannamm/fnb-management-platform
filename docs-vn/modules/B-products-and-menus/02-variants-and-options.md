# B.2 — Biến thể và tùy chọn món

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [B.1](01-products.md)

B.2 thuộc M07. B.2 không mở lại việc duyệt giá và giá riêng theo chi nhánh (BR-548, BR-553), giữ giá trên món đã gọi (BR-552) hay hủy món sau khi gửi (BR-570). Nguyên liệu cho từng size và topping thuộc M26.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| B2-Q01 | Size, topping và các lựa chọn khác hoạt động thế nào? | Đã chốt · BR-644–BR-650 |

## B2-Q01 — Size và tùy chọn · **V1 + Enhance**

Phần việc này thuộc đợt 1.

### B2-Q01.1 — Phân biệt size và tùy chọn thế nào?

**B.** Size thuộc một món và có giá riêng. Món không có size thì chỉ có một giá. Tùy chọn thay đổi cách làm món. Báo cáo đếm riêng size và tùy chọn bên trong món.

> **V1**

### B2-Q01.2 — Có dùng lại nhóm tùy chọn không?

**B.** Nhóm tùy chọn thuộc một thương hiệu và gắn được vào nhiều món. Từng món được bỏ bớt một số tùy chọn trong nhóm. Không dùng chung tùy chọn và phụ thu giữa các thương hiệu (BR-523).

> **V1** · Nhóm dùng chung theo thương hiệu · **Enhance** · ảnh cho tùy chọn

### B2-Q01.3 — Giới hạn lựa chọn thế nào?

**B.** Mỗi nhóm có số tối thiểu, tối đa và lựa chọn mặc định nếu cần. Nhân viên chưa gửi được món khi nhóm bắt buộc chưa đủ, máy chủ cũng kiểm tra các giới hạn này. Chỉ được chọn một tùy chọn nhiều lần khi nhóm cho phép.

> **V1** · Giới hạn theo nhóm · **Enhance** · lựa chọn phụ thuộc nhau

### B2-Q01.4 — Tính giá size và tùy chọn thế nào?

**B.** Mỗi size có giá riêng. Tùy chọn có thể cộng một số tiền cố định từ 0đ trở lên, giống nhau ở mọi món và size dùng tùy chọn đó. Giá size và phụ thu cần duyệt theo BR-553 và được có giá trị riêng tại chi nhánh (BR-548). Bảng dưới là ví dụ một ly.

| Lựa chọn | Số tiền |
|---|---:|
| Size L | 40.000đ |
| 50% đường, ít đá | 0đ |
| Trân châu | 5.000đ |
| Kem cheese | 10.000đ |
| Tổng | 55.000đ |

> **V1** · Phụ thu cố định · **Enhance** · phụ thu theo size và topping miễn phí

### B2-Q01.5 — Một tùy chọn hết tại quán thì sao?

**B.** Branch Manager được tạm dừng và mở lại một tùy chọn hoặc một size tại quán, giống như với món tại BR-502. Khi nhóm bắt buộc không còn đủ lựa chọn, món không gọi được tại quán đó cho đến khi có lại. Lựa chọn mặc định đang tạm dừng không được tự chọn, nhân viên phải chọn mục khác.

> **V1**

### B2-Q01.6 — Ghi yêu cầu riêng của khách thế nào?

**B.** Cho ghi chú ngắn theo từng món, hiện trong danh sách cần làm. Ghi chú không bao giờ đổi giá. Dấu dị ứng riêng hiện nổi bật trong danh sách và trên món. Tùy chọn cũng khai báo chất gây dị ứng theo BR-642, nhân viên thấy kết quả của món cùng các tùy chọn đã chọn. Ghi chú có hạn lưu như liên hệ trên đơn tại BR-603.

> **V1**

### B2-Q01.7 — Sửa nhóm tùy chọn sau khi đã bán thì sao?

**B.** Đơn cũ giữ tên và số tiền đã ghi của tùy chọn (BR-552). Trước khi lưu, hiện số món đang dùng nhóm. Tùy chọn hoặc size đã bán chỉ được ngừng dùng, không được xóa.

> **V1**
