# A.3 — Vai trò và phân quyền

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

## A3-Q01 — Mô hình vai trò và phân quyền · **V1 + Enhance**

### A3-Q01.1 — Owner có mặc nhiên là Organization Admin không?

**B.** Owner và Organization Admin độc lập. Một người có thể giữ cả hai tư cách. Chỉ sở hữu doanh nghiệp không tự cấp quyền truy cập.

> **V1**

### A3-Q01.2 — Doanh nghiệp có bao nhiêu quản trị viên?

**B.** Platform Admin tạo Organization Admin đầu tiên. Doanh nghiệp có thể bổ nhiệm thêm. Khuyến khích có người dự phòng nhưng không bắt buộc.

> **V1**

### A3-Q01.3 — Ai được bổ nhiệm thêm quản trị viên?

**B.** Mọi Organization Admin đang hoạt động đều có thể bổ nhiệm thành viên cùng doanh nghiệp sau khi xác thực lại. Kiểm tra MFA bắt buộc và điều kiện trước khi kích hoạt. Thông báo và ghi nhật ký thay đổi.

> **V1** · Xác thực lại · **Enhance** · duyệt hai người

### A3-Q01.4 — Khi nào quản trị viên cuối cùng được chủ động rời quyền?

**A.** Chặn việc rời hoặc gỡ quyền thông thường cho đến khi người thay thế đã kích hoạt và đủ điều kiện. Chỉ gửi lời mời là chưa đủ.

> **V1**

### A3-Q01.5 — Nếu quản trị viên duy nhất bị chiếm tài khoản hoặc mất truy cập thì sao?

**C.** Cho phép khóa khẩn cấp ngay cả với quản trị viên cuối cùng. Hỗ trợ khôi phục ngoại lệ qua Platform sau khi xác minh thẩm quyền và ghi nhật ký. Quy trình này không cho phép Platform Admin tạo tài khoản nhân viên thường.

> **V1**

### A3-Q01.6 — Cấp quyền cho nhân viên theo mô hình nào?

**B.** Gán vai trò do Platform định nghĩa kèm phạm vi rõ ràng cho thành viên doanh nghiệp. Dùng quyền tiêu chuẩn. Hoãn vai trò tự tạo, sao chép, ngoại lệ cá nhân, kế thừa phức tạp, tự động hóa, mẫu theo ngành và sao chép giữa doanh nghiệp.

> **V1** · Vai trò có sẵn theo phạm vi · **Enhance** · vai trò tùy chỉnh và ngoại lệ cá nhân

### A3-Q01.7 — Đổi chức danh có tự cấp quyền không?

**B.** Gán vai trò riêng với chức danh. Đổi chức danh không tự cấp thêm quyền. Đánh giá lại quyền phụ thuộc phân công cũ.

> **V1** · Gán vai trò riêng · **Enhance** · gợi ý theo chức danh

### A3-Q01.8 — Nhiều vai trò đồng thời được xử lý thế nào?

**B.** Xét từng lần gán còn hiệu lực với phạm vi riêng trong doanh nghiệp đang chọn. Chỉ kết hợp quyền hợp lệ cho đúng thao tác và tài nguyên. Không ghép quyền của vai trò này với phạm vi của vai trò khác.

> **V1** · Nhiều vai trò đúng phạm vi · **Enhance** · xem trước quyền thực tế

### A3-Q01.9 — Khi nào người dùng được vào ứng dụng?

**B.** Hiển thị và cho vào ứng dụng khi có ít nhất một chức năng dùng được trong ngữ cảnh hiện tại. Kiểm tra thao tác và phạm vi dữ liệu ở từng yêu cầu, kể cả liên kết trực tiếp và API.

> **V1**

```text
Hà · Mây Coffee
├── HR · CN01
└── Warehouse Manager · K02 (CN02)
```

## A3-Q02 — Danh sách vai trò mặc định · **V1 + Enhance**

Platform Admin dùng tài khoản đặc quyền riêng. Owner là tư cách sở hữu. Cả hai nằm ngoài danh mục vai trò doanh nghiệp. Mỗi thành viên có thể nhận nhiều phân công, mỗi lần gán giữ phạm vi riêng (BR-471).

| Vai trò | Phạm vi có thể gán |
|---|---|
| Organization Admin | Doanh nghiệp |
| Brand Admin | Thương hiệu |
| Branch Manager | Chi nhánh |
| HR | Doanh nghiệp, Thương hiệu, Chi nhánh |
| Product Manager | Doanh nghiệp, Thương hiệu, Chi nhánh |
| Warehouse Manager | Kho |
| Inventory Staff | Kho |
| Accountant | Doanh nghiệp, Thương hiệu, Chi nhánh |
| Report Viewer | Doanh nghiệp, Thương hiệu, Chi nhánh, Kho |

### A3-Q02.1 — Organization Admin có toàn quyền nghiệp vụ không?

**B.** Organization Admin quản lý cấu hình, cơ cấu doanh nghiệp, tài khoản, gán vai trò và bảo mật. Nghiệp vụ khác cần gán thêm vai trò. Không tự cấp quyền xem lương, CCCD đầy đủ hoặc mọi báo cáo.

> **V1**

### A3-Q02.2 — Ai quản lý thương hiệu và chi nhánh?

**B.** Tách Brand Admin và Branch Manager. Brand Admin quản lý thương hiệu được giao, cần ủy quyền rõ ràng để tạo chi nhánh và quản lý địa điểm. Branch Manager vận hành chi nhánh được giao và có thể yêu cầu cấp hàng. Sau khởi tạo chỉ Organization Admin được tạo thương hiệu mới.

> **V1** · Vai trò thương hiệu và chi nhánh · **Enhance** · Regional Manager

### A3-Q02.3 — HR có mặc định được mời nhân viên không?

**B.** HR quản lý hồ sơ và phân công nhân viên. Khởi tạo tài khoản, gửi và gửi lại lời mời cần ủy quyền rõ ràng trong phạm vi được giao. HR không được tự cấp quyền quản trị.

> **V1** · HR kèm ủy quyền đúng phạm vi · **Enhance** · HR Manager và Payroll Officer

### A3-Q02.4 — Ai quản lý kho và ghi nhận nhập xuất?

**B.** Tách Warehouse Manager và Inventory Staff. Quản lý kho xử lý yêu cầu cấp hàng và vận hành kho được giao. Nhân viên kho ghi nhận nhập, xuất và kiểm đếm tại kho được giao. Ghi nhận chênh lệch không tự cấp quyền duyệt.

> **V1** · Quản lý và nhân viên kho · **Enhance** · vai trò mua hàng, kiểm kê và duyệt chuyên biệt

### A3-Q02.5 — Ai quản lý sản phẩm và menu?

**B.** Gán riêng Product Manager để quản lý danh mục, sản phẩm, biến thể, topping, combo và menu. Quyền duyệt giá, xem giá vốn và công thức cần chốt riêng tại module liên quan.

> **V1** · Product Manager · **Enhance** · vai trò riêng cho giá, menu và công thức

### A3-Q02.6 — Ai phụ trách kế toán và xem báo cáo?

**B.** Tách Accountant phụ trách thu chi, công nợ và đối soát với Report Viewer xem báo cáo tổng hợp được phép. Quyền xem không tự cấp quyền xuất hoặc xem dữ liệu cá nhân chi tiết. Tạo khoản chi không tự cấp quyền duyệt.

> **V1** · Kế toán và báo cáo · **Enhance** · Finance Manager và vai trò riêng theo báo cáo

### A3-Q02.7 — Nhân viên có cần vai trò Employee để dùng chức năng cá nhân không?

**B.** Cho phép tự phục vụ giới hạn khi tư cách thành viên đang hoạt động và quan hệ lao động còn hiệu lực. Chỉ truy cập dữ liệu cá nhân của chính mình trong phạm vi được phép, không cần vai trò Employee riêng. Chấm công, lương và nghỉ phép vẫn chờ chốt ở nhóm nhân sự.

> **V1**

### A3-Q02.8 — Khi nào được gán vai trò có sẵn?

**B.** Chỉ cho gán khi có ít nhất một chức năng sử dụng được trong phạm vi dự kiến. Vai trò trong danh mục không kích hoạt module chưa triển khai.

> **V1**

```text
Mây Coffee
├── Nam · Organization Admin + Branch Manager (CN01) + Report Viewer
├── Hà · Inventory Staff (K01)
└── Lan · Branch Manager (CN02)
```

**Enhance** · Marketing Manager, Production Manager, Franchise Manager và Auditor chỉ xem xét khi có quy trình riêng.

## A3-Q03 — Cấu trúc quyền và phạm vi dữ liệu · Đang thảo luận

Chốt mức chi tiết của thao tác, kế thừa phạm vi, quyền xem từng nhóm trường và ủy quyền rõ ràng. Ma trận thao tác và quy tắc tự cấp quyền nhạy cảm vẫn đang mở.
