# F.4 — Kiểm kê và hao hụt

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md) · [F.1](01-materials.md) · [F.2](02-recipes-and-stock-deduction.md) · [F.3](03-purchases-and-replenishment.md)

F.4 thuộc phần kiểm kê của M27. F.4 không mở lại người được kiểm kê (BR-504), tùy chọn duyệt chênh lệch kho (BR-516), hao hụt từ món đã hủy (BR-739), tồn âm khi bán (BR-740) hay chênh lệch điều chuyển (BR-750).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| F4-Q01 | Quán phát hiện và giải thích hàng bị thiếu thế nào? | Đã chốt · BR-752–BR-759 |

## F4-Q01 — Kiểm kê và hao hụt · **V1 + Enhance**

Phần việc này thuộc đợt 2.

### F4-Q01.1 — Kiểm kê hàng nào và khi nào?

**B.** Inventory Staff hoặc Warehouse Manager bắt đầu kiểm toàn bộ hoặc một số loại hàng trong một kho vào bất kỳ lúc nào. Gợi ý hàng tồn âm, hàng dưới mức tối thiểu và hàng lâu chưa kiểm, kèm ngày kiểm gần nhất.

> **V1** · Kiểm toàn bộ và một phần · **Enhance** · lịch kiểm, quét mã vạch và kiểm theo khu vực trong kho

### F4-Q01.2 — Người kiểm có thấy số trên hệ thống không?

**B.** Chỉ sau khi gửi. Khi một người đang có phiếu kiểm mở, ẩn số lượng của các loại hàng đang kiểm với người đó trên mọi màn hình. Phiếu đã gửi không sửa được. Đếm lại thì tạo phiếu mới, và cả hai phiếu nằm trong lịch sử.

> **V1**

### F4-Q01.3 — Có bán hàng trong lúc kiểm được không?

**B.** Có. Mỗi loại hàng được so với số ghi nhận tại lúc nhập số đếm của hàng đó. Lần bán và phiếu nhập sau đó không ảnh hưởng đến kết quả so sánh. Hàng để ở nhiều nơi được nhập thành một số tổng.

> **V1**

### F4-Q01.4 — Khi nào chênh lệch làm thay đổi tồn?

**B.** Sau khi người có tùy chọn duyệt chênh lệch kho duyệt. Người kiểm không được tự duyệt, trừ ngoại lệ tại BR-517. Với từng loại hàng, người duyệt chấp nhận, hoặc từ chối và yêu cầu đếm lại. Việc duyệt cộng hoặc trừ phần chênh lệch, không ghi đè lần bán hay phiếu nhập phát sinh sau khi đếm. Chênh lệch bị từ chối không làm đổi tồn. Giá trị của chênh lệch chỉ hiện cho người có quyền xem giá vốn.

> **V1** · Duyệt mọi chênh lệch · **Enhance** · duyệt theo giá trị

### F4-Q01.5 — Hàng hỏng hoặc đổ ghi thế nào?

**B.** Inventory Staff, Warehouse Manager hoặc Branch Manager lập phiếu hao hụt gồm loại hàng, số lượng và một lý do trong danh sách dưới. Ghi chú và ảnh là tùy chọn. Lời nhắc hạn dùng (BR-733) mở được phiếu hao hụt trực tiếp. Hao hụt từ món đã hủy theo BR-739 và không cần lập thêm phiếu. BR-761 thêm một lý do cho hàng chuyển sang công ty khác.

| Lý do | Ví dụ |
|---|---|
| Hết hạn | 3 hộp sữa quá ngày |
| Hỏng, vỡ | Vỡ 2 chai si rô |
| Đổ, làm sai | Đổ một bình cà phê |
| Pha thử, đào tạo | Nhân viên mới tập pha 5 ly |
| Dùng nội bộ | Nước uống cho nhân viên |

> **V1**

### F4-Q01.6 — Phiếu hao hụt có cần duyệt không?

**B.** Tồn giảm ngay, và người có tùy chọn duyệt chênh lệch kho xem xét sau. Người lập không được tự xem xét, trừ ngoại lệ tại BR-517. Nếu bị từ chối, tồn vẫn giảm và số lượng đó được tính là chênh lệch chưa rõ nguyên nhân. Người lập rút được phiếu ghi nhầm trước khi xem xét, và tồn được trả lại. Hao hụt có thể làm tồn âm vì hàng đã mất thật. Hiện số phiếu chưa xem xét cho người duyệt và trước khi khóa sổ tháng.

> **V1**

### F4-Q01.7 — Hàng không có công thức như khăn giấy tính mức dùng thế nào?

**B.** Product Manager có phạm vi toàn doanh nghiệp được đánh dấu một loại hàng là "tính theo kiểm kê". Khi đếm thấy ít hơn, phần giảm là mức dùng bình thường, không phải hàng mất chưa rõ nguyên nhân. Phần giảm vẫn cần duyệt theo BR-755. Hàng đang nằm trong công thức không được đánh dấu như vậy.

> **V1**

### F4-Q01.8 — Báo cáo sử dụng hiện những gì?

**B.** Với từng loại hàng và kho, hiện các số dưới đây giữa hai lần kiểm, kèm phần chưa rõ nguyên nhân theo số lượng và tỷ lệ trên mức dùng theo công thức. Giá trị tiền chỉ hiện cho người có quyền xem giá vốn. Hiện số món chưa có công thức (BR-737) và số phiếu nhập chưa có giá (BR-745) bên cạnh báo cáo. Hệ thống chỉ nêu chênh lệch, không kết luận nguyên nhân hay người gây ra.

| Sữa tươi tại CN01, ngày 1 đến ngày 8 | Số lượng |
|---|---:|
| Đếm được ngày 1 | 20 lít |
| Nhận thêm | + 60 lít |
| Dùng theo công thức | − 55 lít |
| Hao hụt đã ghi | − 2 lít |
| Số phải còn | 23 lít |
| Đếm được ngày 8 | 20 lít |
| Chưa rõ nguyên nhân | − 3 lít |

> **V1** · Báo cáo giữa hai lần kiểm · **Enhance** · tự cảnh báo hao hụt bất thường

## Quyết định từ rà soát nhóm F · **V1 + Enhance**

Các quyết định này khép những tình huống trong [rà soát nhóm F](../../F-review.md).

### F4-R01 — Kho có số tồn đầu tiên bằng cách nào?

**B.** Lần kiểm kê đầu tiên của kho đặt tồn đầu kỳ. Người có quyền xem giá vốn nhập giá vốn đầu kỳ, và giá còn thiếu được đánh dấu là chưa đầy đủ (BR-742). Lần kiểm này không tạo hàng mua, không tạo nợ và không tạo chênh lệch chưa rõ nguyên nhân. Hàng không có trong phiếu bắt đầu từ 0. Hệ thống bắt đầu trừ tồn khi phiếu được duyệt theo BR-755. Lần bán giữa lúc đếm và lúc duyệt không được trừ, nên hệ thống khuyên đếm sau giờ đóng cửa và duyệt trước giờ mở cửa kế tiếp. Phần việc này thuộc đợt 2.

> **V1**

### F4-R02 — Có được chuyển hàng giữa hai kho khác chủ thể pháp lý không?

**B.** Trong V1 thì không, dưới dạng điều chuyển. Hệ thống từ chối và giải thích lý do, kể cả khi liên kết kho cấp và khi đóng chi nhánh. Công ty nhận lập phiếu nhập hàng với công ty kia là nhà cung cấp (BR-744). Công ty gửi ghi hàng rời kho với một lý do riêng nêu tên công ty nhận, được xem xét theo BR-757, và lập hóa đơn ngoài hệ thống. Quyết định này sửa BR-75 và BR-590. Tư vấn thuế xác nhận chứng từ trước khi phát hành. Phần việc này thuộc đợt 2. BR-809 chỉ cho phép một chủ thể trong V1, nên trường hợp này chỉ phát sinh trong Enhance.

> **V1** · Điều chuyển trong cùng chủ thể pháp lý · **Enhance** · bán nội bộ có hóa đơn riêng

### F4-R03 — Chứng từ được nhập sau khi kiểm kê thì sao?

**B.** Khi một chứng từ kho mang thời điểm trước lần kiểm đã duyệt gần nhất của cùng loại hàng và kho, cảnh báo và hỏi lần kiểm đó đã phản ánh biến động này chưa. Nếu rồi, giữ chứng từ cùng nợ và giá, không đổi tồn, và sửa lại số phải còn cùng chênh lệch chưa rõ nguyên nhân của lần kiểm. Nếu chưa, đổi tồn như thường. Ghi lại câu trả lời và người trả lời. Phần việc này thuộc đợt 2.

> **V1**
