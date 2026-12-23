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

**C.** Cho phép khóa khẩn cấp ngay cả với quản trị viên cuối cùng. Hỗ trợ khôi phục ngoại lệ qua Platform sau khi xác minh thẩm quyền và ghi nhật ký. Quy trình này không cho phép Platform Admin tạo tài khoản nhân viên thường. BR-526 ghi nhận người cần xác minh và BR-622 quy định các bước.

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

BR-564 bổ sung hai vai trò bán hàng theo phạm vi chi nhánh là Phục vụ (Service Staff) và Thu ngân (Cashier). BR-565–BR-571 quy định quyền của hai vai trò này.

### A3-Q02.1 — Organization Admin có toàn quyền nghiệp vụ không?

**B.** Organization Admin quản lý cấu hình, cơ cấu doanh nghiệp, tài khoản, gán vai trò và bảo mật. Nghiệp vụ khác cần gán thêm vai trò. Không tự cấp quyền xem lương, CCCD đầy đủ hoặc mọi báo cáo.

> **V1**

### A3-Q02.2 — Ai quản lý thương hiệu và chi nhánh?

**B.** Tách Brand Admin và Branch Manager. Brand Admin quản lý thương hiệu được giao, cần ủy quyền rõ ràng để tạo chi nhánh và quản lý địa điểm. Branch Manager vận hành chi nhánh được giao và có thể yêu cầu cấp hàng. Sau khởi tạo chỉ Organization Admin được tạo thương hiệu mới.

> **V1** · Vai trò thương hiệu và chi nhánh · **Enhance** · Regional Manager

### A3-Q02.3 — HR có mặc định được mời nhân viên không?

**B.** HR quản lý hồ sơ và phân công nhân viên. BR-542 quy định ai sửa hồ sơ của người làm ở nhiều đơn vị. Khởi tạo tài khoản, gửi và gửi lại lời mời cần ủy quyền rõ ràng trong phạm vi được giao. HR không được tự cấp quyền quản trị.

> **V1** · HR kèm ủy quyền đúng phạm vi · **Enhance** · HR Manager và Payroll Officer

### A3-Q02.4 — Ai quản lý kho và ghi nhận nhập xuất?

**B.** Tách Warehouse Manager và Inventory Staff. Quản lý kho xử lý yêu cầu cấp hàng và vận hành kho được giao. Nhân viên kho ghi nhận nhập, xuất và kiểm đếm tại kho được giao. Ghi nhận chênh lệch không tự cấp quyền duyệt.

> **V1** · Quản lý và nhân viên kho · **Enhance** · vai trò mua hàng, kiểm kê và duyệt chuyên biệt

### A3-Q02.5 — Ai quản lý sản phẩm và menu?

**B.** Gán riêng Product Manager để quản lý danh mục, sản phẩm, biến thể, topping, combo và menu. BR-524 bổ sung nguyên liệu và đơn vị tính dùng chung ở phạm vi doanh nghiệp. Quyền duyệt giá, xem giá vốn và công thức cần chốt riêng tại module liên quan. BR-741 quy định về công thức.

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

## A3-Q03 — Cấu trúc quyền và phạm vi dữ liệu · **V1 + Enhance**

### A3-Q03.1 — Đơn vị quyền là gì?

**B.** Xác định quyền theo tài nguyên và hành động, dùng chung giữa ứng dụng, màn hình và API. Tên kỹ thuật chỉ là minh họa.

> **V1**

### A3-Q03.2 — Quyền tạo, sửa và xóa có độc lập không?

**B.** Kiểm tra riêng từng quyền và áp dụng ràng buộc vòng đời, nghiệp vụ ngay cả khi có quyền.

> **V1**

### A3-Q03.3 — Hành động nào phải tách quyền?

**C.** Chỉ tạo quyền phù hợp với tài nguyên. Tách xem, tạo, sửa, xóa, lưu trữ, duyệt, từ chối, hủy và xuất dữ liệu. Chốt hành động chuyên biệt tại module tương ứng.

> **V1** · Tách hành động · **Enhance** · tùy chỉnh ngưỡng và cấp duyệt

### A3-Q03.4 — Phạm vi thương hiệu bao gồm chi nhánh mới không?

**A.** Áp dụng phân công theo thương hiệu cho dữ liệu phù hợp của chi nhánh hiện tại và mới thuộc thương hiệu đó trong giới hạn vai trò. Muốn giới hạn ở một số chi nhánh cố định thì gán theo chi nhánh. Không suy ra quyền vận hành kho từ quyền thương hiệu hoặc chi nhánh.

> **V1** · Kế thừa theo thương hiệu · **Enhance** · ngoại lệ tùy chỉnh

### A3-Q03.5 — Chi nhánh nhận hàng được xem gì?

**B.** Chi nhánh xem yêu cầu cấp hàng của mình và trạng thái xử lý. Thao tác kho cần phạm vi kho phù hợp. Quan hệ cấp hàng không tự cho phép xem toàn bộ tồn hoặc xuất hàng. BR-529 chỉ hiện còn hoặc hết.

> **V1**

### A3-Q03.6 — Xem hồ sơ có thấy mọi trường không?

**B.** Dùng nhóm trường có sẵn cho dữ liệu cơ bản, liên hệ, định danh, ngân hàng và lương thưởng. Ẩn, che hoặc hiển thị theo quyền và phạm vi. Kiểm tra riêng quyền xem đầy đủ, áp dụng xác thực tăng cường và truy vết khi cần. Vẫn áp dụng BR-427.

> **V1** · Nhóm trường có sẵn · **Enhance** · tùy chỉnh nhóm và cách che

### A3-Q03.7 — Ủy quyền được quản lý thế nào?

**B.** Chỉ Organization Admin được cấp hoặc thu hồi tùy chọn có sẵn trên từng lần gán vai trò. HR có thể được ủy quyền tạo tài khoản, gửi và gửi lại lời mời nhân viên. Brand Admin có hai tùy chọn riêng để tạo chi nhánh và quản lý địa điểm. Giới hạn trong phạm vi được gán. Cấm tự ủy quyền và ủy quyền tiếp. Thu hồi lần gán thì gỡ cả ủy quyền phụ thuộc. Ghi người thực hiện, người nhận, phạm vi và thời điểm. BR-812 quy định việc đổi người nhận của lời mời có kèm vai trò.

> **V1** · Ủy quyền theo lần gán · **Enhance** · ủy quyền tạm thời và tự hết hạn

### A3-Q03.8 — Lọc phạm vi dữ liệu ở bước nào?

**A.** Giới hạn bản ghi trước khi đếm, tổng hợp và phân trang trên danh sách, tìm kiếm, bộ lọc, dashboard, báo cáo, file xuất và API.

> **V1**

### A3-Q03.9 — Ai có quyền chuyển dữ liệu giữa hai phạm vi?

**B.** Kiểm tra quyền chuyển tại nơi đi và quyền nhận tại nơi đến theo từng bước. Có thể do hai người khác nhau thực hiện. Từng module quyết định một người đủ quyền có được làm cả hai bước hay không.

> **V1**

```text
Hà · Mây Coffee
├── HR · CN01 · Được ủy quyền mời
└── HR · CN02 · Không được ủy quyền mời
```

**Enhance** · Mô phỏng thay đổi hàng loạt và quy tắc điều kiện phức tạp.

## A3-Q04 — Cấp quyền, thu hồi và xử lý xung đột quyền · **V1 + Enhance**

### A3-Q04.1 — Ai được gán vai trò nghiệp vụ cho người khác?

**A.** Chỉ Organization Admin gán và thu hồi vai trò nghiệp vụ trong doanh nghiệp. Việc mời nhân viên theo BR-487 không cấp quyền quản lý vai trò.

> **V1** · Chỉ Admin · **Enhance** · phân cấp gán vai trò

### A3-Q04.2 — Organization Admin có được tự gán vai trò không?

**C.** Vai trò thông thường cần xác thực lại và ghi nhật ký. Vai trò nhạy cảm cần quản trị viên khác đủ điều kiện duyệt. Chỉ quản trị viên duy nhất được dùng ngoại lệ với MFA, lý do, nhật ký và thông báo bảo mật. Cấm gỡ hoặc đình chỉ quản trị viên khác để lách duyệt. Không được tự ủy quyền. Không được bỏ qua duyệt giao dịch, trừ ngoại lệ tại BR-517. BR-519 giới hạn người được duyệt và thời điểm dùng ngoại lệ.

> **V1**

### A3-Q04.3 — Nếu đã có cùng vai trò và phạm vi đang hiệu lực thì sao?

**B.** Giữ lần gán và ủy quyền hiện tại, báo trùng và không tạo mới. Cho phép phạm vi khác có giao nhau kèm cảnh báo. Cấp lại vai trò đã thu hồi tạo lần gán mới và giữ lịch sử.

> **V1**

### A3-Q04.4 — Điều chuyển ảnh hưởng đến phạm vi thế nào?

**C.** Kết thúc phân công cũ và kích hoạt phân công mới cùng thời điểm. Giữ lịch sử và thu hồi ủy quyền phụ thuộc lần gán cũ. Xét riêng ủy quyền mới. Kiêm nhiệm cần bổ sung phân công. BR-518 quy định điều chuyển do HR khởi tạo.

> **V1**

### A3-Q04.5 — Nếu vẫn còn quyền sau khi thu hồi thì sao?

**B.** Thông báo lần gán đã kết thúc và quyền còn lại, chỉ nêu nguồn độc lập trong phạm vi người thao tác được xem. Không tự gỡ nguồn khác.

> **V1** · Nguồn còn lại · **Enhance** · mô phỏng hàng loạt

### A3-Q04.6 — Ưu tiên nào áp dụng khi đình chỉ khẩn cấp?

**B.** Đình chỉ chặn mọi nguồn trong đúng phạm vi bị nhắm tới. Kiểm tra khóa tài khoản Platform, đình chỉ tư cách thành viên, đình chỉ phạm vi và đình chỉ lần gán trước khi xét quyền còn lại. Đình chỉ một lần gán chỉ chặn nguồn đó. Giữ phạm vi và doanh nghiệp không bị ảnh hưởng.

> **V1**

### A3-Q04.7 — Gỡ đình chỉ thế nào?

**B.** Chỉ bỏ giới hạn tương ứng. Kiểm tra lại tư cách thành viên, quan hệ lao động, phân công, ủy quyền, thời hạn và các đình chỉ còn lại. Không khôi phục quyền đã thu hồi hoặc kết thúc. Ghi nhật ký cấp, sửa, thu hồi, đình chỉ và khôi phục.

> **V1**

### A3-Q04.8 — Người tạo có được duyệt giao dịch của mình không?

**B.** Áp dụng quy tắc cố định từng nghiệp vụ. Khi cần duyệt độc lập, chặn tự duyệt dù kiêm nhiệm và cần người khác đủ quyền duyệt trước khi hoàn tất, trừ ngoại lệ tại BR-517. Từng module chốt giao dịch áp dụng.

> **V1** · Quy tắc cố định · **Enhance** · tùy chỉnh cấp duyệt

```text
Đang hiệu lực → Đình chỉ → Kiểm tra lại → Mở khi đủ điều kiện
Đang hiệu lực → Thu hồi hoặc kết thúc → Cần lần gán mới
```

**Enhance** · Phân công thay thế, tự hết hạn quyền tạm thời, rà soát định kỳ và tùy chỉnh xung đột. Kiểm tra hiệu lực phân công hiện có vẫn thuộc V1.

## A3-Q05 — Ma trận phân quyền mặc định · **V1 + Enhance**

### A3-Q05.1 — Organization Admin được xem gì khi quản lý tài khoản?

**A.** Hiển thị tên, mã nhân viên nếu có, đơn vị, trạng thái tài khoản và kích hoạt, vai trò, phạm vi và định danh đăng nhập đã che. Không tự mở hồ sơ HR chi tiết, địa chỉ cá nhân, CCCD đầy đủ, ngân hàng hoặc lương.

> **V1**

### A3-Q05.2 — Ai quản lý giờ hoạt động của từng chi nhánh?

**B.** Branch Manager sửa giờ và tạm ngừng phục vụ tại chi nhánh. Brand Admin xem giờ và trạng thái vận hành trong phạm vi. Quản lý hồ sơ địa điểm là nghiệp vụ riêng theo BR-487.

> **V1** · Giờ từng quán · **Enhance** · lịch hàng loạt

### A3-Q05.3 — Branch Manager xem được gì về nhân viên?

**B.** Hiển thị danh sách tại chi nhánh, mã nhân viên, chức danh và liên hệ công việc. Không dùng liên hệ cá nhân thay cho liên hệ công việc bị thiếu. Không mặc định sửa hồ sơ HR hoặc thay đổi lương.

> **V1**

### A3-Q05.4 — HR được xem liên hệ nào?

**B.** Hiển thị đầy đủ liên hệ công việc, che liên hệ cá nhân. Không mặc định xem CCCD đầy đủ, ngân hàng hoặc lương. Nhập thông tin để gửi lời mời không cấp quyền đọc lại đầy đủ.

> **V1** · Che liên hệ cá nhân · **Enhance** · xem đầy đủ theo mục đích

### A3-Q05.5 — Ai xử lý món hết hàng tại một quán?

**B.** Branch Manager được tạm dừng và mở bán lại tại quán, không sửa menu chung hoặc vượt trạng thái ngừng kinh doanh ở cấp cao hơn. BR-549 quy định chi nhánh nào được bán món. Product Manager quản lý menu trong phạm vi.

> **V1**

### A3-Q05.6 — Product Manager xử lý món ngừng kinh doanh thế nào?

**B.** Được tạo, sửa và lưu trữ sản phẩm trong phạm vi. Không xóa vĩnh viễn, xem giá vốn hoặc tự có quyền duyệt giá. Giá và công thức chốt tại module liên quan.

> **V1** · Lưu trữ · **Enhance** · xóa nháp và quản lý phiên bản

### A3-Q05.7 — Warehouse Manager có trực tiếp ghi nhận nhập xuất không?

**B.** Được nhập, xuất và kiểm đếm tại kho được giao mà không phải gán thêm Inventory Staff. Duyệt chênh lệch vẫn là thao tác riêng.

> **V1**

### A3-Q05.8 — Inventory Staff được tra cứu gì?

**B.** Được xem tồn và lịch sử số lượng nhập xuất tại kho được giao. Không xem giá vốn hoặc giá nhập. Xem số lượng không cấp quyền xem giá trị tồn kho. BR-741 hiện phần trừ do bán hàng theo tổng mỗi ngày. BR-753 ẩn số lượng với người đang kiểm kê.

> **V1**

### A3-Q05.9 — Accountant được xuất gì?

**B.** Được xuất file đối soát thu, chi, công nợ và dữ liệu đối soát đúng phạm vi và trường được phép. Kiểm tra quyền xuất riêng với quyền xem. Loại hồ sơ nhân viên, CCCD, tài khoản đăng nhập và toàn bộ danh sách khách hàng. Bảng lương chưa chốt. BR-727 liệt kê các file.

> **V1**

### A3-Q05.10 — Report Viewer có quyền gì?

**A.** Chỉ lọc và xem tổng hợp được phép trên màn hình. Không mặc định xuất file hay xem chứng từ gốc. Quyền từ vai trò khác giữ phạm vi riêng.

> **V1** · Tổng hợp trên màn hình · **Enhance** · mẫu xuất được duyệt

### V1 · Quyền mặc định theo vai trò

| Vai trò | Mặc định | Điều kiện bổ sung hoặc giới hạn |
|---|---|---|
| Organization Admin | Cơ cấu, chủ thể pháp lý, tài khoản, vai trò, bảo mật | Nghiệp vụ vận hành cần vai trò riêng |
| Brand Admin | Quản lý thương hiệu được giao, xem giờ chi nhánh và sản phẩm | Tạo chi nhánh và quản lý địa điểm cần ủy quyền BR-487 |
| Branch Manager | Giờ hoạt động, danh sách nhân viên, trạng thái bán tại quán, yêu cầu cấp hàng | Không gán vai trò hoặc tự có quyền kho |
| HR | Hồ sơ nhân viên và phân công | Mời tài khoản cần ủy quyền |
| Product Manager | Sản phẩm, biến thể và menu | Không xóa vĩnh viễn hoặc tự có quyền duyệt giá |
| Warehouse Manager | Yêu cầu cấp hàng và vận hành kho | Duyệt là quyền riêng |
| Inventory Staff | Số lượng, nhập xuất và kiểm đếm | Không xem giá vốn hoặc tự duyệt chênh lệch |
| Accountant | Chứng từ tài chính, đối soát và xuất theo phạm vi | Không xuất toàn bộ dữ liệu cá nhân |
| Report Viewer | Tổng hợp đã lọc | Không xuất hoặc xem chứng từ gốc |

Tự phục vụ theo BR-479 vẫn độc lập. Áp dụng BR-481–BR-489 cho từng yêu cầu. **Enhance** · Mẫu vai trò và trường tùy chỉnh, so sánh quyền, xem trước và phân công hàng loạt.

## A3-Q06 — Truy cập dữ liệu nhạy cảm và xác thực tăng cường · **V1 + Enhance**

### A3-Q06.1 — Vai trò nào được xem là nhạy cảm khi tự gán?

**B.** Xét theo quyền nhạy cảm thực sự đi kèm lần gán trong phạm vi đó. Quyền nhạy cảm gồm xem đầy đủ thông tin cá nhân, bảng lương, giá vốn, báo cáo tài chính toàn doanh nghiệp, ghi nhận thu chi, xuất dữ liệu tài chính, quản lý tài khoản và cấp hoặc thu hồi quyền. Xác nhận nhận tiền cho đơn bán hàng tại chi nhánh được giao không phải quyền nhạy cảm (BR-571). Organization Admin và Accountant luôn nhạy cảm. Inventory Staff là thông thường. Product Manager là thông thường nếu không có quyền giá vốn hoặc duyệt giá. Brand Admin, Branch Manager, HR, Warehouse Manager và Report Viewer xét theo quyền, dữ liệu và phạm vi được giao. Áp dụng BR-491 khi tự gán quyền nhạy cảm và BR-520 cho MFA, hạn phiên và việc cấp quyền.

> **V1** · Danh mục quyền nhạy cảm do nền tảng định nghĩa · **Enhance** · quy định nghiêm ngặt hơn theo doanh nghiệp

### A3-Q06.2 — HR liên hệ thế nào khi chỉ có thông tin cá nhân đã che?

**B.** Giữ thông tin đã che. HR được ủy quyền theo BR-487 có thể dùng thao tác gửi lại lời mời có sẵn, hệ thống tự gửi mà không tiết lộ giá trị đầy đủ. Quyền gửi và quyền đọc được kiểm tra riêng. V1 không có chức năng gọi điện hoặc nhắn tin nội bộ.

> **V1** · Che liên hệ và gửi lại lời mời · **Enhance** · xem đầy đủ theo mục đích có phê duyệt

### A3-Q06.3 — Hệ thống che dữ liệu ở đâu?

**A.** Máy chủ chỉ trả giá trị người dùng được phép xem. Dùng bốn mức L1–L4 do nền tảng định nghĩa dưới đây. Áp dụng thống nhất cho web, ứng dụng di động, API, tìm kiếm, báo cáo, file xuất, thông báo và nhật ký. Kết quả tìm kiếm, bộ lọc và thông báo lỗi không được làm lộ trường bị ẩn. BR-427 vẫn áp dụng cho mọi thông tin người dùng lưu trữ, bất kể mức phân loại. Mật khẩu, PIN, OTP và bí mật xác thực theo A2-Q06.

| Mức | Ý nghĩa | Ví dụ |
|---|---|---|
| L1 | Công khai | Tên thương hiệu, menu công khai, hình ảnh sản phẩm |
| L2 | Nội bộ | Mã nhân viên, chức danh, lịch nội bộ, số lượng tồn |
| L3 | Bảo mật | Điện thoại và email cá nhân, doanh thu, công nợ, giá nhập |
| L4 | Hạn chế đặc biệt | CCCD, tài khoản ngân hàng cá nhân, bảng lương, giấy tờ định danh |

| Trường | Hiển thị giới hạn |
|---|---|
| Điện thoại | `******6789` |
| Email | `n***@example.com` |
| CCCD, tài khoản ngân hàng, lương, địa chỉ nhà | Ẩn hoàn toàn |
| Ngày sinh | Ẩn nếu nghiệp vụ không cần |

> **V1** · Phân loại cố định và che tại máy chủ · **Enhance** · phân loại và quy tắc che tùy chỉnh

### A3-Q06.4 — Xác thực thế nào khi xuất file đối soát L3?

**C.** Yêu cầu MFA và cho dùng lại tối đa 5 phút tính từ lúc xác minh thành công. Chỉ dùng lại khi cùng tài khoản, phiên, doanh nghiệp, phạm vi dữ liệu và nhóm nghiệp vụ, mức dữ liệu không tăng, không có thay đổi quyền hoặc sự kiện bảo mật liên quan. Xuất thêm file không gia hạn. Lần đăng nhập đầu phiên không được tính. Thao tác L4 nếu có sau này phải xác minh từng lần.

> **V1**

### A3-Q06.5 — Có dùng lại xác minh khi đổi quyền quản trị hoặc MFA không?

**A.** Xác minh riêng từng thay đổi và gắn kết quả với đúng nội dung đó. Áp dụng khi đổi mật khẩu, điện thoại hoặc email đăng nhập, thêm hoặc xóa MFA, bổ nhiệm Organization Admin, thu hồi quyền quản trị, tự gán vai trò nhạy cảm theo BR-491, cấp vai trò hoặc tùy chọn nhạy cảm cho bất kỳ ai (BR-520), đổi cấu hình bảo mật và xem CCCD đầy đủ nếu được phép. Hoàn tiền, điều chỉnh doanh thu, tài khoản nhận tiền và điều chỉnh tồn kho do từng module chốt theo BR-450. BR-702 quy định tài khoản nhận chuyển khoản của khách.

> **V1** · Danh mục cố định · **Enhance** · chính sách theo doanh nghiệp, giá trị và rủi ro

### A3-Q06.6 — Chuyển sang quyền có hạn phiên ngắn hơn thì sao?

**B.** Giữ mốc đăng nhập ban đầu, áp giới hạn nghiêm ngặt hơn theo BR-458 và yêu cầu xác thực lại để tạo phiên mới nếu đã quá hạn. Xác minh cho một giao dịch không đặt lại thời hạn tối đa. Khi chuyển sang phạm vi ít nhạy cảm hơn, kiểm tra lại quyền với dữ liệu đã mở ở phạm vi cũ.

> **V1**

### A3-Q06.7 — Quyền bị thu hồi trong lúc đang xác minh thì sao?

**B.** Kiểm tra lại quyền hiện tại sau khi xác minh và trước khi thực thi. Từ chối nếu tư cách thành viên bị đình chỉ, phiên bị thu hồi, tài khoản bị khóa, phạm vi hoặc ủy quyền đã đổi, hoặc nội dung quan trọng của giao dịch đã đổi. Kiểm tra lại lần nữa trước khi cho tải file đã tạo.

> **V1**

### A3-Q06.8 — Ghi nhật ký gì khi truy cập dữ liệu nhạy cảm?

**B.** Ghi cả lần được phép, bị từ chối và xác minh thất bại. Gồm người thực hiện, doanh nghiệp, phạm vi, vai trò sử dụng, tài nguyên, hành động, mức dữ liệu, thời gian, kết quả xác minh, kết quả nghiệp vụ, lý do từ chối và mã yêu cầu. Không ghi mật khẩu, PIN, OTP, mã khôi phục, giá trị phiên có thể dùng lại, số CCCD hoặc tài khoản ngân hàng đầy đủ, nội dung bảng lương, nội dung file đã xuất hay thông tin cá nhân dạng rõ không cần thiết. BR-613 và BR-616 quy định người đọc và hạn lưu nhật ký.

> **V1** · Lịch sử truy cập không chứa giá trị nhạy cảm · **Enhance** · bảng giám sát và phát hiện bất thường

**Enhance** · Xác thực thích ứng, cấp quyền tạm thời, duyệt nhiều cấp và ngăn thất thoát dữ liệu.

## Quyết định từ rà soát A.3 · **V1**

Năm quyết định này khép các khoảng trống trong [rà soát A.3](../../A3-review.md).

### A3-R01 — Ai giữ quyền duyệt trong V1?

**B.** Organization Admin được cấp tùy chọn duyệt và xem giá vốn có sẵn trên đúng lần gán vai trò. Mỗi tùy chọn giới hạn trong phạm vi lần gán và kết thúc cùng lần gán. Từng module liệt kê tùy chọn và vai trò đủ điều kiện, tối thiểu gồm chênh lệch kho, phiếu chi, giá và xem giá vốn. BR-570 bổ sung hủy món và BR-575 bổ sung chênh lệch ca. BR-587 bổ sung hoàn tiền và BR-588 gợi ý tùy chọn cho Branch Manager. BR-675 bổ sung giảm giá. BR-729 có các bộ gợi ý. Xem các tùy chọn này là quyền nhạy cảm theo BR-508. Tự cấp cho mình theo quy tắc tự gán quyền nhạy cảm tại BR-491, không thuộc lệnh cấm tự ủy quyền tại BR-487. Vai trò duyệt chuyên biệt vẫn thuộc Enhance.

> **V1**

### A3-R02 — Doanh nghiệp một người hoàn tất nghiệp vụ cần duyệt độc lập thế nào?

**B.** Khi không có người duyệt nào khác đủ điều kiện, người có quyền duyệt được tự xác nhận giao dịch của mình bằng MFA và lý do. Giao dịch và nhật ký phải ghi rõ chưa được duyệt độc lập. Từng module có thể loại trừ giao dịch cụ thể. Ngoại lệ chấm dứt khi có người duyệt khác đủ điều kiện. Quyết định này sửa BR-491 và BR-497.

> **V1**

### A3-R03 — Vai trò xử lý ra sao khi HR điều chuyển nhân viên?

**B.** HR lên lịch điều chuyển trong phạm vi được giao, hệ thống gửi yêu cầu cấp vai trò đến Organization Admin. Vai trò gắn với phân công cũ kết thúc đúng ngày hiệu lực. Vai trò mới chỉ bắt đầu khi được duyệt và không sớm hơn ngày đó. Cảnh báo HR và Organization Admin khi yêu cầu còn chờ. HR không có thêm quyền cấp vai trò. Quyết định này bổ sung BR-493 cho điều chuyển do HR khởi tạo.

> **V1**

### A3-R04 — Giữ tính độc lập của quản trị viên thứ hai thế nào?

**B.** Quản trị viên được người yêu cầu bổ nhiệm trong 24 giờ gần nhất không được duyệt việc tự gán quyền nhạy cảm của người đó. Khóa ngoại lệ quản trị viên duy nhất tại BR-491 trong 24 giờ sau khi người yêu cầu đình chỉ hoặc gỡ quản trị viên khác. Thông báo cho mọi quản trị viên của doanh nghiệp trong cả hai trường hợp, kể cả người bị đình chỉ hoặc bị gỡ. Đình chỉ khẩn cấp vẫn có hiệu lực ngay theo BR-468.

> **V1**

### A3-R05 — Một nhãn nhạy cảm có dùng chung cho mọi kiểm soát không?

**B.** Dùng danh mục BR-508 cho MFA bắt buộc theo BR-444, hạn 15 phút không hoạt động và tối đa 8 giờ tại BR-458, và xác minh riêng theo BR-512 mỗi lần cấp vai trò hoặc tùy chọn nhạy cảm cho bất kỳ ai. HR không có quyền nhạy cảm giữ hạn phiên của nhân viên thông thường. HR được ủy quyền quản lý tài khoản dùng hạn của quyền nhạy cảm. Platform Admin giữ hạn nghiêm ngặt hơn. BR-813 quy định giới hạn cho việc duyệt tại chi nhánh.

> **V1**

### A3-R06 — Ai được đổi người nhận của lời mời đã gắn vai trò?

**B.** Người có quyền mời được sửa người nhận của lời mời chưa ai chấp nhận. Liên kết cũ hết hiệu lực ngay. Khi lời mời có kèm vai trò, lời mời mới được gửi đi, nhưng vai trò chỉ có hiệu lực sau khi Organization Admin xác nhận người nhận mới. Cho Organization Admin thấy thông tin liên hệ cũ và mới ở dạng đã che, cùng người đã sửa. Lời mời đã được chấp nhận thì theo quy trình liên kết nhầm tại BR-325. Quy tắc này mở rộng BR-325 và BR-487 và thuộc đợt 1.

> **V1**

### A3-R07 — Người duyệt phải xác minh lại bao lâu một lần trong giờ bán?

**B.** Phiên đăng nhập bằng MFA là đủ để duyệt hủy món, giảm giá, hoàn tiền, chênh lệch ca và chênh lệch kho tại chi nhánh. Người chỉ có các quyền duyệt này trong số quyền nhạy cảm giữ giới hạn 30 phút không thao tác và tổng cộng 12 giờ. Người có thêm quyền nhạy cảm khác giữ giới hạn chặt hơn tại BR-458. Yêu cầu xác minh riêng khi tự duyệt yêu cầu của mình (BR-517), xuất dữ liệu (BR-511), đổi tài khoản nhận tiền (BR-702) và cấp vai trò hoặc tùy chọn (BR-512). Các việc khác trong BR-512 giữ nguyên. Quy tắc này chốt BR-450, sửa BR-520 và thuộc đợt 1.

> **V1** · Danh sách cố định · **Enhance** · ngưỡng theo số tiền

### A3-R08 — Hồ sơ nhân viên, menu, tài khoản và thiết lập nằm ở đâu?

**B.** Đặt hồ sơ nhân viên, tài khoản và vai trò, menu và giá, danh sách bàn, thiết lập chi nhánh và thiết lập thương hiệu trong khu vực quản lý của ứng dụng doanh nghiệp (PA-Q02). Mỗi người chỉ thấy chức năng thuộc vai trò của mình, và máy chủ từ chối các chức năng khác (BR-472). HR thấy hồ sơ và phân công nhân viên trong phạm vi, không thấy doanh số. Product Manager thấy menu và giá. Thông báo, thiết lập tài khoản cá nhân và việc chuyển doanh nghiệp nằm ngoài các khu vực và dành cho mọi người. Phần này thuộc đợt 1.

> **V1**
