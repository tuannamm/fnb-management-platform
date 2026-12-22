# F.2 — Công thức và trừ tồn

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [F.1](01-materials.md) · [B.2](../B-products-and-menus/02-variants-and-options.md)

F.2 thuộc M26 và phần bán hàng của M27. F.2 không mở lại việc mỗi món trừ từ một kho (BR-71–BR-72), hàng bán sẵn liên kết tồn (BR-643), thành phần combo (BR-656), người xem giá vốn (BR-505, BR-516) hay theo dõi tồn là tùy chọn của từng chi nhánh (BR-65). F2-Q01.5 sửa BR-73 cho việc bán hàng.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| F2-Q01 | Bán một món làm thay đổi tồn kho thế nào? | Đã chốt · BR-736–BR-743 |

## F2-Q01 — Công thức và trừ tồn · **V1 + Enhance**

Phần việc này thuộc đợt 2.

### F2-Q01.1 — Những gì có công thức?

**B.** Mỗi size của món có thể có công thức, món không có size thì có một công thức. Tùy chọn có dùng nguyên liệu được khai định lượng riêng và cộng vào công thức. Tùy chọn như ít đá không cần khai. Combo trừ tồn theo từng thành phần (BR-656). Hàng bán sẵn dùng liên kết tại BR-643 và không cần công thức.

> **V1** · Size và tùy chọn · **Enhance** · công thức nhiều cấp, tỷ lệ hao hụt và nguyên liệu thay thế

### F2-Q01.2 — Món nào cũng phải có công thức không?

**B.** Không. Món chưa có công thức vẫn bán được và không trừ tồn. Liệt kê các món này cho Product Manager và hiện số lượng món đó bên cạnh số tồn, để không ai hiểu nhầm số tồn là đầy đủ. Chi nhánh không theo dõi tồn kho (BR-65) thì không trừ gì dù món đã có công thức.

> **V1**

### F2-Q01.3 — Trừ tồn khi nào?

**B.** Trừ tồn của món pha chế khi món được gửi pha chế. Với đơn trả tiền trước, đó là lúc xác nhận thanh toán (BR-567). Trừ hàng bán sẵn khi nhân viên gửi đơn, hoặc khi xác nhận thanh toán nếu trước đó chưa gửi. Mỗi món chỉ trừ một lần từ nguồn tồn của chi nhánh (BR-61, BR-71). Dấu đã xong không trừ tồn.

> **V1**

### F2-Q01.4 — Hủy món đã gửi thì tồn kho ra sao?

**B.** Người yêu cầu hủy cho biết món đã làm chưa, và người duyệt thấy câu trả lời này (BR-570). Với hàng bán sẵn, câu hỏi là hàng còn bán lại được không. Món đã đánh dấu xong luôn được tính là đã làm. Tồn chỉ thay đổi khi việc hủy được duyệt. Bảng dưới nêu từng tình huống.

| Tình huống | Tồn kho |
|---|---|
| Hủy, chưa làm | Trả lại |
| Hủy, đã làm | Ghi là hao hụt |
| Đổi từ M sang L, chưa làm | Trả lại M và trừ L |
| Tặng món | Vẫn trừ, ghi là món tặng |
| Khách bỏ đi không trả tiền, món đã làm | Ghi là hao hụt |
| Hoàn tiền | Riêng việc này không đổi tồn |
| Làm lại món | Trừ thêm một lần |

> **V1**

### F2-Q01.5 — Số ghi nhận không đủ khi đang bán thì sao?

**B.** Vẫn bán và cảnh báo nhân viên bằng tên loại hàng, không kèm số lượng. Tồn có thể âm. Liệt kê hàng tồn âm cho Branch Manager và Warehouse Manager đến khi phiếu nhập còn thiếu hoặc lần kiểm kê điều chỉnh lại. Khi tồn không dương, dùng giá vốn gần nhất đã biết. Xuất kho và điều chuyển vẫn bị chặn khi thiếu tồn. Khi hàng thật sự hết, Branch Manager tạm dừng món (BR-502). Quyết định này sửa BR-73.

> **V1**

### F2-Q01.6 — Đổi công thức thì sao?

**B.** Công thức mới áp dụng cho món được gửi sau khi lưu. Lần bán cũ giữ định lượng đã dùng. Lịch sử ghi ai đổi, khi nào, giá trị trước và sau. Product Manager lập công thức trong phạm vi của mình. Chỉ Product Manager đúng phạm vi và người có quyền xem giá vốn thấy định lượng. Vai trò kho thấy phần trừ do bán hàng dưới dạng một số tổng mỗi ngày cho từng loại hàng, để lịch sử không làm lộ công thức.

> **V1** · Một công thức cho cả thương hiệu · **Enhance** · công thức theo chi nhánh

### F2-Q01.7 — V1 có hiện giá vốn của món không?

**B.** Hiện giá vốn dự kiến và tỷ lệ trên giá bán, chỉ cho người có quyền xem giá vốn (BR-516). Dùng giá bình quân tại nguồn tồn của chi nhánh được chọn (BR-732), như ví dụ dưới. Ghi rõ số này chưa gồm lương, mặt bằng và điện nước. Khi một loại hàng chưa có giá vốn, đánh dấu kết quả là chưa đầy đủ, không tính là 0đ.

| Cà phê sữa M, mang đi | Định lượng | Giá vốn |
|---|---:|---:|
| Cà phê hạt | 25 g | 5.000đ |
| Sữa đặc | 30 ml | 1.800đ |
| Đá | 150 g | 300đ |
| Ly, nắp, ống hút | 1 bộ | 1.200đ |
| Giá vốn dự kiến | | 8.300đ |
| Tỷ lệ trên giá bán 30.000đ | | khoảng 28% |

> **V1** · Giá vốn dự kiến · **Enhance** · giá vốn đầy đủ gồm chi phí chung, và cảnh báo món không còn lãi

### F2-Q01.8 — Ly mang đi xử lý thế nào?

**B.** Mỗi dòng công thức áp dụng cho tại chỗ, mang đi hoặc cả hai, mặc định là cả hai. Hình thức phục vụ của đơn lúc gửi món quyết định dòng nào được trừ.

> **V1**
