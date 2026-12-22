# C.2 — Bàn và phục vụ

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [C.1](01-orders.md) · [A.6](../A-organization-management/06-branch-operations.md)

C.2 thuộc M12 và M15. C.2 không mở lại việc mỗi bàn một đơn đang mở (BR-569), chuyển sang bàn trống (BR-673), mọi nhân viên tại quán dùng chung các đơn đang mở (BR-566) hay danh sách cần làm (BR-568). Sơ đồ bàn, gộp bàn và tách hóa đơn vẫn thuộc Enhance.

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| C2-Q01 | Nhân viên chăm sóc bàn từ lúc khách ngồi đến lúc trả tiền thế nào? | Đã chốt · BR-678–BR-684 |

## C2-Q01 — Bàn và phục vụ · **V1 + Enhance**

Phần việc này thuộc đợt 1.

### C2-Q01.1 — Thông tin một bàn gồm gì?

**B.** Mỗi bàn có tên duy nhất trong chi nhánh, khu vực nếu cần, số chỗ nếu cần và thứ tự hiển thị. Số chỗ chỉ để tham khảo, không chặn việc tạo đơn. Branch Manager quản lý danh sách (BR-569).

> **V1** · Danh sách bàn theo khu vực · **Enhance** · sơ đồ bàn

### C2-Q01.2 — Nhân viên biết bàn nào chờ quá lâu bằng cách nào?

**B.** Với mỗi bàn đang dùng, hiện thời gian từ lúc mở đơn, số món chưa xong, thời gian chờ lâu nhất của các món đó và số tiền chưa trả. Nhân viên được sắp danh sách theo thời gian chờ. Mọi số liệu lấy từ đơn hàng nên không ai phải nhập thêm. Phục vụ thấy số tiền của từng đơn đang mở, không thấy tổng của quán (BR-566).

> **V1** · Thời gian chờ trên danh sách bàn · **Enhance** · chuông báo và chỉ tiêu thời gian

### C2-Q01.3 — Có xác nhận món đã đến tay khách không?

**A.** Chưa có trong V1. Dấu đã xong trong danh sách cần làm (BR-568) là bước cuối của một món. Báo cáo hiện thời gian đến khi làm xong, không gọi đó là thời gian phục vụ.

> **V1** · Chỉ đánh dấu đã xong · **Enhance** · đánh dấu đã mang ra

### C2-Q01.4 — Có phân công bàn cho nhân viên không?

**A.** Chưa có trong V1. Mọi người có vai trò bán hàng tại chi nhánh phục vụ mọi bàn (BR-566), và từng thao tác ghi tên người làm.

> **V1** · Dùng chung bàn · **Enhance** · chia khu vực, bàn giao và khách gọi nhân viên

### C2-Q01.5 — Hai nhóm ngồi chung bàn hoặc một nhóm dùng hai bàn thì sao?

**B.** Branch Manager được thêm bàn phụ như 4A và 4B, mỗi bàn phụ có đơn riêng. Nhóm dùng nhiều bàn có một đơn tại một bàn, kèm ghi chú trên đơn nêu các bàn còn lại. Trong V1, các bàn còn lại vẫn hiện trống, nên danh sách bàn hiện ghi chú của đơn bên cạnh bàn đang dùng.

> **V1**

### C2-Q01.6 — Đổi tên hoặc bỏ bàn thế nào?

**B.** Branch Manager được đổi tên bàn bất cứ lúc nào, đơn cũ giữ tên đã ghi. Chỉ ngừng dùng bàn khi không có đơn đang mở. Chỉ xóa bàn chưa từng được dùng.

> **V1**

### C2-Q01.7 — Khách xem số tiền trước khi trả thế nào?

**B.** Hiện tạm tính của một đơn gồm món, tùy chọn, giảm giá và tổng tiền, ghi rõ "Tạm tính, chưa thanh toán". Màn hình không hiện thông tin của đơn khác. Tạm tính không phải chứng từ đã trả tiền hoặc hóa đơn thuế.

> **V1**
