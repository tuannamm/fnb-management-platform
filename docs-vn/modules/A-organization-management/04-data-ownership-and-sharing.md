# A.4 — Quyền sở hữu và chia sẻ dữ liệu

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.4 xét dữ liệu bên trong một doanh nghiệp. Chia sẻ giữa các doanh nghiệp đã chốt tại A1-Q12 (BR-208–BR-243) và vẫn thuộc Enhance. A.4 không mở lại cách ly doanh nghiệp (BR-04, BR-07), tách dữ liệu thương hiệu (BR-21), lọc theo phạm vi (BR-488) hay bàn giao việc dở dang khi có người nghỉ (BR-370).

| Chủ đề | Câu hỏi | Trạng thái |
|---|---|---|
| A4-Q01 | Dữ liệu thuộc về ai và đơn vị nào quản lý từng bản ghi? | Đã chốt · BR-521–BR-526 |
| A4-Q02 | Thương hiệu và chi nhánh trong một doanh nghiệp được chia sẻ gì? | Đã chốt · BR-527–BR-533 |
| A4-Q03 | Khi nào nền tảng được truy cập dữ liệu doanh nghiệp, doanh nghiệp xuất dữ liệu ra sao? | Đã chốt · BR-534–BR-540 |

## A4-Q01 — Sở hữu dữ liệu và cấp quản lý · **V1 + Enhance**

### A4-Q01.1 — Dữ liệu kinh doanh thuộc về ai?

**B.** Doanh nghiệp sở hữu dữ liệu kinh doanh của mình. Mỗi bản ghi có đúng một đơn vị quản lý là doanh nghiệp, thương hiệu, chi nhánh hoặc kho. Người tạo chỉ được lưu để truy vết, không có quyền sở hữu hoặc tiếp tục truy cập. Dữ liệu ở lại đơn vị quản lý khi người tạo chuyển hoặc nghỉ. Hồ sơ cá nhân trên nền tảng theo A2-Q02.

> **V1**

### A4-Q01.2 — Chọn đơn vị quản lý thế nào?

**B.** Nền tảng cố định cấp quản lý cho từng loại bản ghi theo bảng dưới. Người tạo chỉ chọn đơn vị cụ thể trong phạm vi của mình. Hồ sơ nhân viên quản lý ở cấp doanh nghiệp, phân công quyết định HR và quản lý nào được xem. Chi phí văn phòng chỉ hiển thị với lần gán có phạm vi toàn doanh nghiệp. Các module khác phải nêu cấp quản lý của loại bản ghi mới.

| Cấp | Bản ghi |
|---|---|
| Doanh nghiệp | Chủ thể pháp lý, thương hiệu, hồ sơ nhân viên, nguyên liệu, đơn vị tính, nhà cung cấp, chi phí văn phòng |
| Thương hiệu | Sản phẩm, biến thể, menu |
| Chi nhánh | Giờ hoạt động, trạng thái bán món, yêu cầu cấp hàng, thu chi tại quán |
| Kho | Số dư tồn, phiếu nhập, phiếu xuất, kiểm đếm |

> **V1**

### A4-Q01.3 — Nguyên liệu, đơn vị tính và nhà cung cấp lưu ở đâu?

**B.** Dùng một danh mục nguyên liệu, đơn vị tính và nhà cung cấp cho cả doanh nghiệp. Sản phẩm và menu vẫn riêng theo thương hiệu. Đây là ngoại lệ có chủ đích của BR-21 cho riêng ba danh mục này. Dùng mục chung không làm lộ sản phẩm, công thức, giá nhập hoặc tồn kho của thương hiệu khác.

> **V1** · Một danh mục dùng chung · **Enhance** · danh mục khác nhau theo thương hiệu

### A4-Q01.4 — Ai duy trì danh mục dùng chung?

**B.** Product Manager có phạm vi toàn doanh nghiệp quản lý nguyên liệu và đơn vị tính. Quản lý nhà cung cấp là tùy chọn có sẵn do Organization Admin cấp trên đúng lần gán vai trò, theo cơ chế BR-516. Người khác được tìm và dùng mục có sẵn khi vai trò cần đến. Product Manager chỉ có phạm vi thương hiệu hoặc chi nhánh không được sửa mục dùng chung. Tài khoản ngân hàng của nhà cung cấp và giá nhập vẫn là trường được bảo vệ.

> **V1** · Kiểm soát người sửa, mục tạm và gộp mã (BR-735) · **Enhance** · đề nghị từ vai trò khác

### A4-Q01.5 — Chứng từ giữa hai đơn vị do ai quản lý?

**B.** Dùng một chứng từ chung. Bên gửi là đơn vị quản lý, bên nhận được ghi là đơn vị tham gia. Mỗi bên chỉ cập nhật phần của mình và xem được phần của bên kia trên chứng từ đó. Chuyển chênh lệch cho người có tùy chọn duyệt tại BR-516. Dùng chung chứng từ không làm lộ số dư tồn của bên kia (BR-485).

> **V1**

### A4-Q01.6 — V1 có ghi nhận chủ sở hữu không?

**B.** Ghi một chủ sở hữu hoặc người đại diện đã được nền tảng xác minh. Chỉ dùng để liên hệ, khôi phục ngoại lệ theo BR-468, xác nhận bản xuất toàn bộ theo BR-538 và xác nhận đóng doanh nghiệp theo BR-599. Hồ sơ này không cấp quyền truy cập (BR-464). Thay đổi cần xác minh riêng, báo cho người cũ và nền tảng xác nhận trước khi có hiệu lực. BR-622 quy định bằng chứng và BR-624 quy định cách xử lý tranh chấp. Trong V1, nền tảng kiểm tra đầu mối bằng tay và dùng email (BR-815).

> **V1** · Một đầu mối đã xác minh · **Enhance** · nhiều chủ sở hữu và góp vốn (BR-144–BR-147)

## A4-Q02 — Chia sẻ giữa thương hiệu và chi nhánh · **V1 + Enhance**

### A4-Q02.1 — Làm sao để được xem dữ liệu của đơn vị khác?

**B.** Chỉ được xem dữ liệu của đơn vị khác qua lần gán vai trò có phạm vi phù hợp. Quản lý không được tự chia sẻ dữ liệu cho nhau. BR-528, BR-529, BR-531 và chứng từ chung tại BR-525 là những ngoại lệ có sẵn duy nhất giữa các đơn vị. BR-535 và BR-536 quy định truy cập của nền tảng.

> **V1** · Chỉ qua lần gán vai trò · **Enhance** · cấu hình chia sẻ theo loại dữ liệu (BR-21)

### A4-Q02.2 — Chi nhánh thấy gì về chi nhánh khác?

**B.** Thành viên có lần gán vai trò còn hiệu lực xem được danh bạ cơ bản của các chi nhánh trong doanh nghiệp gồm tên, địa chỉ, điện thoại công việc, giờ hoạt động và trạng thái mở hoặc đóng. Danh bạ không có danh sách nhân viên, tồn, doanh thu hoặc đơn hàng. Danh bạ nhân viên tại BR-300 vẫn thuộc Enhance.

> **V1**

### A4-Q02.3 — Chi nhánh thấy gì về tồn của kho cấp hàng?

**B.** Khi lập yêu cầu cấp hàng, chi nhánh thấy còn hoặc hết cho từng nguyên liệu mà kho đó cấp cho mình. Còn nghĩa là số lượng khả dụng lớn hơn 0, không bảo đảm đủ số lượng cần. Kho xác nhận khi xử lý yêu cầu. Số lượng chính xác vẫn bị ẩn (BR-485).

> **V1** · Còn hoặc hết · **Enhance** · tra tồn giữa các chi nhánh

### A4-Q02.4 — Chi nhánh có được so sánh kết quả với nơi khác không?

**A.** Người có phạm vi chi nhánh chỉ xem kết quả của chi nhánh đó. So sánh nhiều quán cần vai trò có phạm vi thương hiệu hoặc doanh nghiệp. V1 không hiện mức trung bình hoặc xếp hạng cho người dùng cấp chi nhánh vì nhóm nhỏ sẽ làm lộ kết quả của quán khác. BR-800 cho phép so sánh các chi nhánh của chính người dùng.

> **V1** · Kết quả của mình · **Enhance** · so sánh ẩn danh khi đủ số chi nhánh

### A4-Q02.5 — Một đơn vị thấy gì về nhân viên cũng làm ở nơi khác?

**B.** Trong cùng doanh nghiệp, quản lý thấy phân công tại đơn vị mình và dấu hiệu còn phân công khác. Đơn vị, vai trò và lịch của phân công kia bị ẩn, trừ khi phạm vi của người xem bao gồm nơi đó. Không hiện dấu hiệu về việc làm tại doanh nghiệp khác (BR-375).

> **V1**

### A4-Q02.6 — Ai được dùng liên hệ khách hàng ghi trên đơn?

**B.** Chỉ thương hiệu và chi nhánh xử lý đơn đó được dùng liên hệ, chỉ để hoàn tất, hỗ trợ và đối soát đơn. Vẫn áp dụng quyền theo vai trò và trường dữ liệu. Không dùng để tiếp thị hoặc chia sẻ cho thương hiệu khác. Hồ sơ khách hàng và đồng ý tiếp thị thuộc nhóm khách hàng.

> **V1** · Theo từng đơn · **Enhance** · hồ sơ khách hàng dùng chung khi khách đồng ý (BR-271, BR-276)

### A4-Q02.7 — Sửa danh mục dùng chung ảnh hưởng nơi đang dùng thế nào?

**B.** Hiện số nơi đang dùng trước khi lưu. Chặn lưu trữ mục đang được dùng. Khóa đơn vị tính gốc của nguyên liệu sau giao dịch đầu tiên, muốn dùng đơn vị gốc khác phải tạo mục mới. Được đổi tên, chứng từ cũ giữ tên đã ghi. Ghi nhật ký mọi thay đổi.

> **V1**

## A4-Q03 — Nền tảng truy cập và xuất dữ liệu · **V1 + Enhance**

### A4-Q03.1 — Platform Admin mặc định thấy gì?

**B.** Platform Admin thấy tên và trạng thái doanh nghiệp, liên hệ quản trị viên và mức sử dụng kỹ thuật như số tài khoản, số chi nhánh, dung lượng và lỗi hệ thống. Mặc định không thấy doanh thu, tồn, nhân viên hoặc khách hàng.

> **V1**

### A4-Q03.2 — Bộ phận hỗ trợ xem dữ liệu kinh doanh thế nào?

**B.** Organization Admin cấp quyền chỉ xem cho một nhân viên hỗ trợ cụ thể, chọn phạm vi và thời hạn tối đa 24 giờ. Quyền tự hết hạn và thu hồi được bất cứ lúc nào. Dữ liệu L4 luôn ẩn. Ghi nhật ký mọi lần xem và cho doanh nghiệp xem lịch sử đó.

> **V1** · Quyền chỉ xem có thời hạn · **Enhance** · gắn với phiếu yêu cầu và bảng theo dõi phiên

### A4-Q03.3 — Nền tảng có được truy cập khẩn cấp khi chưa có đồng ý không?

**B.** Cần hai người khác nhau của nền tảng duyệt, có lý do, phạm vi và thời hạn. Báo cho doanh nghiệp ngay khi mở quyền và ghi nhật ký mọi lần xem. Vẫn áp dụng các giới hạn tại BR-535. Không có ngoại lệ cho một người. Khi nền tảng chỉ có một người đủ điều kiện thì phải chờ doanh nghiệp đồng ý. BR-808 quy định khi đang có quyền hỗ trợ cùng lúc.

> **V1**

### A4-Q03.4 — Bộ phận hỗ trợ có được sửa dữ liệu thay doanh nghiệp không?

**B.** Không. Bộ phận hỗ trợ hướng dẫn, người có quyền của doanh nghiệp tự sửa. Lỗi do phần mềm được sửa bằng quy trình kỹ thuật riêng, có duyệt, có nhật ký và báo cho doanh nghiệp. BR-625 quy định quy trình này.

> **V1**

### A4-Q03.5 — Ai được xuất toàn bộ dữ liệu doanh nghiệp?

**B.** Organization Admin yêu cầu với xác minh riêng, đầu mối chủ sở hữu đã xác minh tại BR-526 xác nhận theo BR-541. Khi hai vai là cùng một người, người đó xác minh riêng, hệ thống báo cho mọi quản trị viên và mở tải sau 24 giờ. Mã hóa file và đặt hạn cho liên kết tải. Mặc định loại dữ liệu L4.

> **V1**

### A4-Q03.6 — Bản xuất toàn bộ gồm gì?

**B.** Cung cấp file CSV theo từng loại bản ghi, có mã ổn định để nối các file và hướng dẫn giải thích từng file, từng cột. Không cung cấp bản sao cơ sở dữ liệu thô.

> **V1** · CSV theo yêu cầu · **Enhance** · xuất theo lịch và qua API

### A4-Q03.7 — Nền tảng có được dùng dữ liệu doanh nghiệp cho mục đích riêng không?

**B.** Chỉ dùng dữ liệu doanh nghiệp để vận hành dịch vụ và lập số tổng ẩn danh không suy ra được doanh nghiệp nào. Bán dữ liệu, tiếp thị và huấn luyện AI cần doanh nghiệp đồng ý riêng. Không công bố số tổng từ nhóm quá nhỏ để ẩn danh. Cần rà soát pháp lý điều khoản dịch vụ trước khi phát hành.

> **V1**

## Quyết định từ rà soát A.4 · **V1**

Các quyết định này khép những tình huống trong [rà soát A.4](../../A4-review.md).

### A4-R01 — Đầu mối chủ sở hữu xác nhận thế nào khi không có tài khoản?

**B.** Gửi xác nhận dùng một lần đến điện thoại hoặc email đã xác minh của đầu mối. Đầu mối được đồng ý hoặc từ chối và không thấy dữ liệu kinh doanh. Yêu cầu hết hạn sau 72 giờ. Trong 24 giờ chờ tại BR-538, mọi quản trị viên nhận được thông báo cũng dừng được bản xuất. Ghi lại mọi phản hồi. Trong V1, BR-815 chỉ dùng email.

> **V1**

### A4-R02 — Ai sửa hồ sơ của nhân viên làm ở nhiều đơn vị?

**B.** Mỗi nhân viên có đúng một đơn vị chính. HR phụ trách đơn vị đó sửa thông tin chung. HR khác chỉ sửa phân công tại đơn vị mình. HR có phạm vi toàn doanh nghiệp sửa được mọi hồ sơ. Phân công đầu tiên là đơn vị chính. Nếu phân công chính kết thúc mà vẫn còn phân công khác, phân công còn hiệu lực lâu nhất trở thành đơn vị chính cho đến khi HR phạm vi toàn doanh nghiệp thay đổi.

> **V1**
