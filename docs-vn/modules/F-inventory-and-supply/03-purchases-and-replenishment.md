# F.3 — Nhập mua và cấp hàng

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [F.1](01-materials.md) · [F.2](02-recipes-and-stock-deduction.md) · [E.4](../E-payments-and-finance/04-payables-and-reconciliation.md)

F.3 thuộc M28 và phần cấp hàng của M27. F.3 không mở lại yêu cầu cấp hàng thủ công (BR-82), một chứng từ điều chuyển dùng chung (BR-525), việc ẩn số lượng của kho cấp (BR-529), giá nhập được bảo vệ (BR-505, BR-524), nợ nhà cung cấp (BR-721–BR-722), mục tạm (BR-735) hay các tuyến điều chuyển trong V1 (BR-75). Quy tắc cấp hàng theo nguyên liệu, lịch và đặt hàng tự động vẫn thuộc Enhance (BR-81–BR-83).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| F3-Q01 | Hàng từ nhà cung cấp và kho tổng về quán thế nào? | Đã chốt · BR-744–BR-751 |

## F3-Q01 — Nhập mua và cấp hàng · **V1 + Enhance**

Phần việc này thuộc đợt 2.

### F3-Q01.1 — Ghi nhận hàng mua thế nào?

**B.** Inventory Staff hoặc Warehouse Manager lập phiếu nhập khi hàng tới, gồm nhà cung cấp, loại hàng, số lượng, kho nhận và ngày. Không cần đơn đặt trước. Hạn dùng (BR-733) và ảnh hóa đơn (BR-718) là tùy chọn. Tồn tăng khi phiếu được xác nhận, và phiếu đã xác nhận không sửa được (BR-751). Mua chợ không cần tên nhà cung cấp.

> **V1** · Phiếu nhập hàng · **Enhance** · đơn đặt mua có duyệt, bảng giá, đánh giá nhà cung cấp và lịch giao

### F3-Q01.2 — Ai nhập giá mua?

**B.** Vai trò kho nhập số lượng và tồn tăng ngay. Accountant hoặc người khác có quyền xem giá vốn (BR-516) nhập giá theo hóa đơn sau. Người có cả hai quyền nhập một lần. Trong lúc chờ, dùng giá vốn gần nhất đã biết và đánh dấu là tạm tính. Khi có giá, tính lại bình quân cho số lượng còn trong kho và hiện phần ảnh hưởng của số lượng đã dùng thành một khoản chênh lệch giá riêng. Lần bán cũ không đổi. Liệt kê các phiếu chưa có giá, kể cả trước khi khóa sổ tháng.

| Thời điểm | Việc | Tồn sữa | Giá vốn mỗi lít |
|---|---|---:|---:|
| Trước đó | Còn 6 lít trong kho | 6 lít | 30.000đ |
| 8:00 | Nhận 24 lít, chưa có giá | 30 lít | 30.000đ, tạm tính |
| 17:00 | Nhập giá 32.000đ, chưa dùng lít nào | 30 lít | 31.600đ |

> **V1**

### F3-Q01.3 — Hóa đơn lệch với hàng thì sao?

**B.** Tồn và nợ tính theo số lượng thực nhận. Người nhập hóa đơn ghi số lượng trên hóa đơn, và phần lệch vào danh sách của nhà cung cấp đó. Phần lệch được xử lý xong khi nhà cung cấp giao bù bằng một phiếu nhập mới hoặc sửa hóa đơn. Hàng giao nhiều hơn hóa đơn áp dụng cùng quy tắc. Hàng không đặt hoặc hàng hỏng mà nhân viên từ chối thì không ghi là đã nhận.

> **V1**

### F3-Q01.4 — Mua chợ bằng tiền mặt ghi thế nào?

**B.** Đánh dấu phiếu nhập đã trả tiền kèm số tiền và quỹ. Hệ thống tạo một phiếu chi liên kết chờ duyệt (BR-715). Chỉ người được lập phiếu chi mới đánh dấu đã trả tiền. Khi tiền lấy từ ngăn kéo của ca đang mở, liên kết với khai báo của thu ngân (BR-577) thay vì tính thêm lần nữa. Hàng vào tồn ngay, còn tiền chỉ ra khỏi quỹ sau khi duyệt. Nếu phiếu chi bị từ chối, hàng vẫn trong tồn và phiếu nhập trở lại trạng thái chưa trả.

> **V1**

### F3-Q01.5 — Yêu cầu cấp hàng có cần duyệt tại chi nhánh không?

**B.** Không. Branch Manager hoặc Warehouse Manager của kho chi nhánh gửi yêu cầu trực tiếp. Warehouse Manager của kho cấp quyết định gửi bao nhiêu và được từ chối kèm lý do. Chi nhánh rút được yêu cầu khi hàng chưa xuất.

> **V1** · Kho cấp quyết định · **Enhance** · các bước duyệt do từng doanh nghiệp cấu hình

### F3-Q01.6 — Kho tổng không đủ hàng thì sao?

**B.** Gửi phần đang có trong một lần xuất, hiện phần thiếu của từng loại hàng và đóng yêu cầu. Chi nhánh thấy phần thiếu và tạo được yêu cầu mới từ đó bằng một thao tác. Kho cấp không cam kết phần còn lại.

> **V1** · Một lần xuất, hiện phần thiếu · **Enhance** · nhiều lần xuất và lấy từ kho khác (BR-84)

### F3-Q01.7 — Chi nhánh nhận ít hơn số đã gửi thì sao?

**B.** Chỉ cộng số lượng đếm được cho chi nhánh. Phần còn lại vẫn là đang chuyển đến khi người có tùy chọn duyệt chênh lệch kho chọn kết luận, như ví dụ gửi 6 kg và đếm được 5 kg. Người gửi và người nhận của lần điều chuyển đó không được tự kết luận, trừ ngoại lệ tại BR-517. Khi nhận nhiều hơn số đã gửi, cộng đúng số đã gửi và để người duyệt xử lý phần thừa.

| Kết luận | Tồn kho |
|---|---|
| Bên gửi đã gửi thiếu | 1 kg về lại kho gửi |
| Mất hoặc hỏng trên đường | Ghi 1 kg là hao hụt của kho gửi |
| Bên nhận đếm sai | Cộng 1 kg cho kho nhận |

> **V1**

### F3-Q01.8 — Trả hàng nhà cung cấp và phiếu nhập sai xử lý thế nào?

**B.** Lập chứng từ liên kết có lý do và được người có tùy chọn duyệt chênh lệch kho duyệt. Phiếu nhập gốc giữ nguyên. Tồn và nợ giảm theo giá của phiếu đó. Khi đã trả hết nợ, số tiền trở thành khoản trừ vào hóa đơn sau hoặc khoản nhà cung cấp hoàn lại (BR-716). Trả hàng phải còn đủ tồn. Sửa phiếu nhập sai có thể làm tồn âm và khi đó theo danh sách tại BR-740. Với tháng đã khóa, chứng từ mang ngày hiện tại (BR-726).

> **V1**
