# Phạm vi sản phẩm F&B PRO

> [Phạm vi phát hành](release-scope.md) · Loại bỏ POS và xử lý ngoại tuyến. Thao tác nghiệp vụ cần kết nối mạng. Đã chốt ưu tiên đến J3-R04, A8-R09, A1-R12 và A3-R08. Enhance chỉ xem xét khi cần. Mục đã loại chỉ giữ để tra cứu lịch sử.

Danh mục bao gồm cả ý tưởng nâng cao. Xem ghi chú dưới từng mục BRD để xác định phạm vi V1.

## 7 giao diện dự kiến

Các giao diện phân theo trải nghiệm. V1 gộp chúng thành hai ứng dụng web và trang menu cho khách ([PA-Q02](product-architecture.md)).

- APP-01 Platform Admin dành cho đội ngũ vận hành nền tảng.
- APP-02 Management Portal dành cho chủ doanh nghiệp, quản lý và kế toán.
- APP-03 · Đã loại (POS).
- APP-04 Staff App dành cho nhân viên phục vụ.
- APP-05 Kitchen Display System dành cho bếp và quầy pha chế.
- APP-06 Customer Web/App dành cho khách của quán.
- APP-07 Owner App giúp chủ quán theo dõi từ xa.
- APP-08 Queue Display hiển thị đơn hàng và số thứ tự.

## 14 mô hình có thể kết hợp

- Phục vụ tại chỗ, mua mang đi, giao hàng, khách tự đặt món, đặt tại quầy và nhân viên nhận món tại bàn.
- Buffet theo người và thời gian, khu ẩm thực nhiều quầy, bếp chỉ phục vụ đơn online, cà phê và trà có size, topping và công thức tùy chỉnh.
- Bar mở tab trả sau, tiệm bánh quản lý sản xuất và hạn dùng, nhượng quyền và bếp trung tâm cung ứng cho chi nhánh.

Một quán cà phê có thể bán tại quầy, phục vụ tại bàn, nhận đơn online và bán bánh làm trong ngày.

## A. Tổ chức và quản trị hệ thống

### M01. Doanh nghiệp

> **V1** · Doanh nghiệp, cách ly dữ liệu · **Enhance** · nhiều chủ thể pháp lý, góp vốn, chuyển nhượng và chia sẻ đối tác

- [A1-Q12](modules/A-organization-management/01-business-structure.md) Quản lý quan hệ đã xác nhận, quyền theo phạm vi, dịch vụ đối tác, tồn kho và chứng từ riêng, báo cáo, thu hồi và truy vết. Xem BR-208 đến BR-243. · **Enhance**

- [A1-Q11](modules/A-organization-management/01-business-structure.md) Quản lý chuyển nhượng, phê duyệt, thanh toán, hồ sơ kế nhiệm, phạm vi dữ liệu và bàn giao vận hành. Xem BR-174 đến BR-207. · **Enhance**

- [A1-Q10](modules/A-organization-management/01-business-structure.md) Quản lý góp vốn là tùy chọn. Tách riêng sở hữu, vốn góp, hưởng lợi, biểu quyết và truy cập. Quản lý phạm vi thỏa thuận, định giá, tiến độ góp, phân bổ, giao diện nhà đầu tư, phê duyệt và rút vốn. Xem BR-144 đến BR-173. · **Enhance**

- Thông tin doanh nghiệp, nhiều thương hiệu, pháp nhân, thông tin xuất hóa đơn và cơ cấu tổ chức.
- [A1-Q03](modules/A-organization-management/01-business-structure.md) Chỉ Organization Admin quản lý hồ sơ chủ thể, gồm phiên bản tài liệu, thời hạn và cảnh báo hết hạn. Có thể khai báo sau khi khởi tạo, trước khi nghiệp vụ cần đến. Hỗ trợ phân quyền và báo cáo theo chủ thể. Mỗi chi nhánh có tối đa một chủ thể chính, ưu tiên cấu hình chi nhánh, rồi thương hiệu, rồi doanh nghiệp. Thay đổi cần phê duyệt, cho phép hẹn giờ và bảo toàn lịch sử. · **V1 + Enhance**
- Tài khoản chủ sở hữu và chuyển quyền sở hữu.
- Một tài khoản có thể sở hữu và tham gia nhiều doanh nghiệp với vai trò độc lập, kể cả làm nhân viên ở doanh nghiệp khác. [A1-Q01](modules/A-organization-management/01-business-structure.md)
- Người dùng nghiệp vụ không được tự đăng ký. Platform Admin cấp tài khoản Organization Admin đầu tiên. Doanh nghiệp quản lý việc bổ sung quản trị viên. Organization Admin và người được ủy quyền cụ thể được tạo tài khoản nhân viên trong phạm vi cho phép. (A2-Q03.1–2)
- [A1-Q02](modules/A-organization-management/01-business-structure.md) Một Tenant tương ứng một Organization. Hệ thống hỗ trợ cá nhân, hộ kinh doanh, công ty và tổ chức khác. Platform Admin có thể tạo Organization trống hoặc kèm thương hiệu và chi nhánh đầu tiên. Chia sẻ dữ liệu cần cấp quyền rõ ràng, kể cả khi chung chủ. · **V1**

### M02. Thương hiệu

> **V1** · Tạo thủ công, tên và logo · **Enhance** · mẫu, nhập dữ liệu và giao diện riêng

- [A1-Q04](modules/A-organization-management/01-business-structure.md) Doanh nghiệp có thể sở hữu nhiều thương hiệu độc lập, không giới hạn số lượng. Mỗi chi nhánh phải có thương hiệu. Thương hiệu nháp có thể chưa có chi nhánh. Mỗi thương hiệu thuộc duy nhất một doanh nghiệp. Doanh nghiệp khác chỉ được sử dụng thương hiệu trong phạm vi và thời hạn được cấp quyền nhượng quyền. · **V1 + Enhance**
- Sau khởi tạo, chỉ Organization Admin được tạo thương hiệu. Platform Admin có thể thiết lập thương hiệu đầu tiên khi khởi tạo theo A1-Q02.3. Hỗ trợ tạo mới, sao chép, dùng mẫu và nhập dữ liệu. Brand Admin quản lý một hoặc nhiều thương hiệu được phân công trong doanh nghiệp. Trong cùng doanh nghiệp, dữ liệu thương hiệu mặc định độc lập. Có thể cấu hình chia sẻ theo từng loại dữ liệu.
- Nhận diện thương hiệu, cấu hình từng giao diện, lịch sử, xem trước và khôi phục. Chỉ xóa nháp chưa có dữ liệu, lưu trữ thương hiệu còn lại.

- Tên, logo, slogan, màu sắc, nhận diện, liên hệ và mạng xã hội.
- Chính sách thương hiệu, menu chung, cấu hình vận hành mặc định và chính sách thành viên chung.

### M03. Chi nhánh

> **V1** · Chi nhánh thực, mỗi chi nhánh một địa điểm · **Enhance** · chi nhánh ảo, nhiều địa điểm và điều phối đơn

- [A1-Q06](modules/A-organization-management/01-business-structure.md) Địa điểm do doanh nghiệp quản lý, có thể dùng chung giữa các thương hiệu. Các địa điểm ngang cấp, cấu hình chức năng theo liên kết và cấp quyền tài nguyên riêng. Chi nhánh trực tuyến chỉ cần địa điểm khi nghiệp vụ yêu cầu. · **V1 + Enhance**
- Mỗi địa điểm dùng một địa chỉ chung, cảnh báo khi trùng, hiển thị theo kênh và đối tượng. Khi đóng địa điểm chỉ dừng nghiệp vụ phụ thuộc. Xem BR-45 đến BR-58 về phân quyền, chuyển địa điểm và lưu trữ.

- [A1-Q05](modules/A-organization-management/01-business-structure.md) Chi nhánh vật lý và trực tuyến thuộc một thương hiệu tại một thời điểm. Hỗ trợ nhóm tùy chọn, cấp quyền tạo, quản lý liên thương hiệu cùng doanh nghiệp, hình thức phục vụ, kênh độc lập, ngày kinh doanh và ba lớp trạng thái. · **V1 + Enhance**
- Xem BR-27 đến BR-44 về khởi tạo, lịch hoạt động, điều phối, chuyển đổi có kiểm soát, chuyển thương hiệu và lưu trữ.

- Tạo và quản lý chi nhánh, kể cả nhượng quyền. Thiết lập giờ mở cửa, lịch nghỉ, ngày lễ, khu vực phục vụ, múi giờ và tiền tệ.
- Kế thừa cấu hình thương hiệu, thiết lập ngoại lệ, tạm ngưng nhận đơn hoặc tạm ngưng hoạt động.

### M04. Tài khoản và phân quyền

> **V1** · Mời từng người, đăng nhập tập trung, giới hạn quyền, MFA bắt buộc và mã hóa · **Enhance** · nhập hàng loạt, SSO doanh nghiệp và PIN cá nhân

- [A2-Q07](modules/A-organization-management/02-users-and-identity.md) (BR-456–BR-463) · **V1** · Phiên trực tuyến, đồng bộ tab, hết hạn, đăng xuất, thu hồi, thử lại an toàn và truy vết. **Enhance** · Quản lý thiết bị, tùy chỉnh giới hạn và thông báo tức thời.
- [A2-R01](modules/A-organization-management/02-users-and-identity.md) (BR-815) · **V1** · Số điện thoại và email bắt buộc nhập nhưng chưa xác minh, và người dùng đăng nhập bằng tên đăng nhập. **Enhance** · Xác minh, và đăng nhập bằng số điện thoại hoặc email.

- [A2-Q06](modules/A-organization-management/02-users-and-identity.md) Chính sách mật khẩu, PIN từng doanh nghiệp, MFA, xác thực tăng cường, khôi phục và truy vết. (BR-428–BR-455) · **V1 + Enhance + Đã loại**

- [A2-Q05](modules/A-organization-management/02-users-and-identity.md) Đăng nhập tập trung, quyền ứng dụng và truy vết. Xem ghi chú từng mục về nâng cấp và loại bỏ (BR-378–BR-426). · **V1 + Enhance + Đã loại**

- [A2-Q04](modules/A-organization-management/02-users-and-identity.md) Liên kết, yêu cầu tham gia có phê duyệt, phân công, nguồn quyền, đình chỉ, rời và quay lại doanh nghiệp. (BR-342–BR-377) · **V1 + Enhance**

- [A2-Q03](modules/A-organization-management/02-users-and-identity.md) Cấp tài khoản theo phạm vi, lời mời cá nhân, xác minh bắt buộc số điện thoại cá nhân, kích hoạt, phê duyệt và truy vết. (BR-310–BR-341) · **V1 + Enhance**

- [A2-Q01](modules/A-organization-management/02-users-and-identity.md) Một tài khoản nghiệp vụ cá nhân, bắt buộc số điện thoại cá nhân, hỗ trợ nhiều liên hệ và username duy nhất toàn nền tảng. Liên kết và hồ sơ nhân viên độc lập, liên kết có xác minh, tách tài khoản khách hàng, quản trị đặc quyền và dịch vụ. Xem BR-274 về truy cập thiết bị. (BR-244–BR-275) · **V1 + Enhance**
- [A2-Q02](modules/A-organization-management/02-users-and-identity.md) Quản lý hồ sơ cá nhân, liên kết doanh nghiệp, nhân sự và khách hàng, quyền sửa và hiển thị, cá nhân hóa, lịch sử và yêu cầu dữ liệu. (BR-276–BR-309, BR-427 · Mã hóa thông tin người dùng) · **V1 + Enhance**

- Đăng nhập, đăng xuất, xác thực hai lớp, PIN nhân viên, quản lý thiết bị và phiên đăng nhập.
- [A3-Q01](modules/A-organization-management/03-roles-and-permissions.md) (BR-464–BR-472) · **V1** · Vai trò hệ thống theo phạm vi, tách sở hữu, bàn giao quản trị và kiểm tra quyền ứng dụng. **Enhance** · Vai trò tự tạo, duyệt hai người, gợi ý và xem trước quyền.
- [A3-Q02](modules/A-organization-management/03-roles-and-permissions.md) (BR-473–BR-480) · **V1** · Chín vai trò doanh nghiệp có sẵn, ủy quyền theo phạm vi và tự phục vụ cá nhân giới hạn. Chỉ gán vai trò dùng được. **Enhance** · Vai trò chuyên biệt.
- [A3-Q03](modules/A-organization-management/03-roles-and-permissions.md) (BR-481–BR-489) · **V1** · Tài nguyên, hành động, phạm vi, trường bảo vệ, ủy quyền, tổng hợp đúng phạm vi và điều chuyển. **Enhance** · Quy tắc tùy chỉnh và ủy quyền tạm thời.
- [A3-Q04](modules/A-organization-management/03-roles-and-permissions.md) · [A3-Q05](modules/A-organization-management/03-roles-and-permissions.md) (BR-490–BR-507) · **V1** · Kiểm soát cấp quyền, đình chỉ theo phạm vi và ma trận chín vai trò. **Enhance** · Xem trước hàng loạt, tùy chỉnh duyệt và mẫu xuất.
- [A3-Q06](modules/A-organization-management/03-roles-and-permissions.md) (BR-508–BR-515) · **V1** · Quyền nhạy cảm, mức dữ liệu L1–L4, che tại máy chủ, quy tắc xác thực tăng cường và lịch sử truy cập. **Enhance** · Phân loại tùy chỉnh, xem đầy đủ có phê duyệt và phát hiện bất thường.
- [A3-R01–R05](modules/A-organization-management/03-roles-and-permissions.md) (BR-516–BR-520) · **V1** · Tùy chọn duyệt theo lần gán, ngoại lệ có nhật ký cho doanh nghiệp một người, yêu cầu vai trò khi HR điều chuyển, người duyệt độc lập và một danh mục nhạy cảm dùng chung.
- [A3-R06–R08](modules/A-organization-management/03-roles-and-permissions.md) (BR-812–BR-814) · **V1** · Organization Admin xác nhận khi đổi người nhận lời mời, duyệt hằng ngày sau một lần đăng nhập MFA và một khu vực quản lý theo vai trò. **Enhance** · Ngưỡng xác minh theo số tiền.
- [A4-Q01](modules/A-organization-management/04-data-ownership-and-sharing.md) (BR-521–BR-526) · **V1** · Dữ liệu thuộc doanh nghiệp, cấp quản lý cố định, danh mục nguyên liệu và nhà cung cấp dùng chung, chứng từ hai đầu và một đầu mối chủ sở hữu đã xác minh. **Enhance** · Danh mục riêng theo thương hiệu, đề nghị thêm mục và nhiều chủ sở hữu.
- [A4-Q02](modules/A-organization-management/04-data-ownership-and-sharing.md) (BR-527–BR-533) · **V1** · Chỉ truy cập qua lần gán vai trò, danh bạ chi nhánh cơ bản, tình trạng hàng tại kho, liên hệ khách hàng theo từng đơn và kiểm soát sửa danh mục dùng chung. **Enhance** · Cấu hình chia sẻ, tra tồn, so sánh ẩn danh và hồ sơ khách hàng dùng chung.
- [A4-Q03](modules/A-organization-management/04-data-ownership-and-sharing.md) (BR-534–BR-540) · **V1** · Nền tảng thấy tối thiểu, quyền hỗ trợ có thời hạn, truy cập khẩn cấp cần hai người, xuất CSV toàn bộ có xác nhận và giới hạn việc nền tảng dùng dữ liệu. **Enhance** · Gắn quyền với phiếu yêu cầu, xuất theo lịch và qua API.
- [A4-R01–R02](modules/A-organization-management/04-data-ownership-and-sharing.md) (BR-541–BR-542) · **V1** · Xác nhận dùng một lần của chủ sở hữu và một đơn vị chính cho mỗi nhân viên.
- [A5-Q01](modules/A-organization-management/05-configuration-and-inheritance.md) (BR-543–BR-549) · **V1** · Giá trị chung ở cấp doanh nghiệp và thương hiệu, giá trị riêng ở nơi được phép, giá và món bán theo chi nhánh. **Enhance** · Cấp thiết bị và nhóm chi nhánh, khóa theo doanh nghiệp, mẫu và bảng giá theo giờ hoặc kênh.
- [A5-Q02](modules/A-organization-management/05-configuration-and-inheritance.md) (BR-550–BR-556) · **V1** · Vai trò phụ trách, áp dụng ngay, giữ giá trên đơn, duyệt giá và chủ thể pháp lý, xung đột khi sửa, lịch sử và cấu hình bị khóa. **Enhance** · Lên lịch, tùy chỉnh cấp duyệt và khôi phục cả bộ.
- [A5-Q03](modules/A-organization-management/05-configuration-and-inheritance.md) (BR-557–BR-563) · **V1** · Thiết lập có hướng dẫn, dữ liệu tối thiểu, chủ động kích hoạt, chi nhánh nháp và mặc định cho Việt Nam. **Enhance** · Mẫu, nhập file và môi trường tập.
- [A5-R01](modules/A-organization-management/05-configuration-and-inheritance.md) (BR-564) · **V1** · Ghi đơn trên trình duyệt, xác nhận thanh toán thủ công, ca bán hàng, vai trò Phục vụ và Thu ngân. **Enhance** · Khách tự đặt, cổng thanh toán và giao hàng.
- [A6-Q01](modules/A-organization-management/06-branch-operations.md) (BR-565–BR-571) · **V1** · Quyền Phục vụ và Thu ngân, thời điểm thanh toán, danh sách món cần làm, danh sách bàn và hủy món có duyệt. **Enhance** · Màn hình bếp, in phiếu, sơ đồ bàn và đặt chỗ.
- [A6-Q02](modules/A-organization-management/06-branch-operations.md) (BR-572–BR-578) · **V1** · Mỗi thu ngân một ca và một ngăn tiền, đếm trước khi đối chiếu, xem xét chênh lệch, ghi tiền ra vào và đóng ca thay. **Enhance** · Dùng chung ngăn tiền, ngưỡng, in báo cáo và đối chiếu ngân hàng.
- [A6-Q03](modules/A-organization-management/06-branch-operations.md) (BR-579–BR-585) · **V1** · Trạng thái mở, tạm dừng và đóng, giới hạn khi đóng, đơn nhập bù sau khi mất mạng, thông báo nội bộ và tổng kết ngày. **Enhance** · Trạng thái theo kênh, lịch ngày lễ, người thay thế và khóa ngày.
- [A6-R01–R03](modules/A-organization-management/06-branch-operations.md) (BR-586–BR-588) · **V1** · Khoản thu nhập bù đúng ca, hoàn tiền có duyệt và gợi ý tùy chọn duyệt cho Branch Manager.
- [A7-Q01](modules/A-organization-management/07-lifecycle-management.md) (BR-589–BR-595) · **V1** · Tạm dừng dài ngày, xử lý xong việc trước khi lưu trữ, lịch sử chỉ xem và mở lại có kiểm soát. **Enhance** · Lên lịch hoặc lưu trữ hàng loạt và chuyển chi nhánh giữa thương hiệu.
- [A7-Q02](modules/A-organization-management/07-lifecycle-management.md) (BR-596–BR-602) · **V1** · Tạm ngưng có lý do, báo trước khi chỉ xem, chặn đúng phạm vi khi có sự cố, đóng có xác nhận và chờ 30 ngày. **Enhance** · Nhắc theo gói dịch vụ và chuyển thẳng sang nhà cung cấp khác.
- [A7-Q03](modules/A-organization-management/07-lifecycle-management.md) (BR-603–BR-609) · **V1** · Hạn lưu theo loại bản ghi, xóa thông tin cá nhân của nhân viên đã nghỉ, trả lời yêu cầu xóa, bản sao lưu hết hạn và lệnh giữ lại. Thời hạn chờ rà soát pháp lý. **Enhance** · Thời hạn dài hơn, cổng tự phục vụ và giấy xác nhận đã xóa.
- [A7-R01–R03](modules/A-organization-management/07-lifecycle-management.md) (BR-610–BR-612) · **V1** · Tài khoản cá nhân không dùng, xem lại lệnh giữ lại và đóng doanh nghiệp không thanh toán lâu ngày.

### M05. Nhật ký và kiểm soát

- [A8-Q01](modules/A-organization-management/08-audit-security-and-platform.md) (BR-613–BR-619) · **V1** · Nhật ký theo vai trò và phạm vi, không ai sửa được, danh sách sự kiện cố định, giá trị được che, xuất có kiểm soát và cảnh báo cố định. **Enhance** · Vai trò kiểm soát viên, cảnh báo tự chọn và phát hiện bất thường.

- Lịch sử đăng nhập, thay đổi dữ liệu, sửa giá, hủy món hoặc đơn, hoàn tiền và thao tác nhân viên.
- So sánh dữ liệu trước và sau thay đổi, cảnh báo hành vi bất thường.

## B. Sản phẩm và thực đơn

### M06. Sản phẩm

- [B1-Q01](modules/B-products-and-menus/01-products.md) (BR-637–BR-643) · **V1** · Món chế biến và hàng bán sẵn, mã tự động, danh mục hai cấp, trạng thái món, khai báo dị ứng và liên kết tồn một đổi một. **Enhance** · Bán theo cân hoặc theo giờ, mã vạch, nhiều ngôn ngữ và nhập file.

- Danh mục, danh mục con, món ăn, đồ uống, hàng đóng gói, bán theo trọng lượng hoặc thời gian.
- SKU, mã vạch, ảnh, video, mô tả, thành phần, thông tin dị ứng, đơn vị tính và trạng thái đang bán, hết món hoặc ngừng bán.

### M07. Biến thể và tùy chọn món

- [B2-Q01](modules/B-products-and-menus/02-variants-and-options.md) (BR-644–BR-650) · **V1** · Size có giá riêng, nhóm tùy chọn dùng chung theo thương hiệu, giới hạn lựa chọn, phụ thu cố định, tạm dừng tùy chọn tại quán và ghi chú có dấu dị ứng. **Enhance** · Lựa chọn phụ thuộc nhau, phụ thu theo size và topping miễn phí.

- Size S/M/L, topping, đường, đá, độ cay, độ chín, chọn, thêm hoặc bỏ nguyên liệu.
- Tùy chọn bắt buộc hoặc tự chọn, giới hạn số lượng, phụ thu và phụ thuộc giữa các lựa chọn.

Ví dụ trà sữa truyền thống có size M 35.000đ hoặc L 40.000đ, đường 30%, 50% hoặc 100%, không đá, ít đá hoặc bình thường. Thêm trân châu 5.000đ, pudding 7.000đ hoặc kem cheese 10.000đ.

### M08. Combo và set menu

- [B3-Q01](modules/B-products-and-menus/03-combos.md) (BR-651–BR-656) · **V1** · Combo cố định và theo ô, một giá combo kèm số tiền cộng thêm, chia doanh thu theo giá lẻ, tình trạng theo quán và chế biến theo thành phần. **Enhance** · Combo theo nhóm người hoặc khung giờ, buffet và gợi ý.

- Combo cố định, tự chọn, theo số người hoặc khung giờ và set menu.
- Nâng size, đổi món có phụ thu, giới hạn lựa chọn và phân bổ giá trị cho báo cáo và hoàn tiền.

### M09. Thực đơn

- [B4-Q01](modules/B-products-and-menus/04-menus.md) (BR-657–BR-662) · **V1** · Tìm không dấu, một thứ tự hiển thị theo thương hiệu, hiện lý do tạm dừng, món mới mặc định bán ở mọi quán và trang chỉ xem cho khách. **Enhance** · Giờ bán món, menu theo kênh hoặc khu vực, nhiều ngôn ngữ và thiết kế menu in.

- Nhiều menu theo chi nhánh, thời gian, bữa sáng, trưa, tối, kênh bán và khu vực.
- Đa ngôn ngữ, sắp xếp hiển thị, lên lịch xuất bản, sao chép và quản lý phiên bản.

### M10. Giá bán

- [B5-Q01](modules/B-products-and-menus/05-prices.md) (BR-663–BR-668) · **V1** · Giá đã gồm thuế, số nguyên đồng, cảnh báo khi đổi quá 50%, đổi hàng loạt có xem trước và một giá cho cả hai hình thức phục vụ. **Enhance** · Giá theo hình thức phục vụ, thời giá, nhập file và lên lịch.
- [B5-R01–R02](modules/B-products-and-menus/05-prices.md) (BR-669–BR-670) · **V1** · Kiểm tra giá đặt lần đầu và cảnh báo giá combo lỗi thời.

- Bảng giá mặc định, theo chi nhánh, khung giờ, kênh bán, nhóm khách và ngày lễ.
- Giá mở cho hải sản và món thời giá, lịch sử giá và lịch áp dụng.

## C. Bán hàng và phục vụ

### M11. Đã loại (POS)

### M12. Khu vực và bàn

> **V1** · Danh sách bàn đơn giản, chuyển sang bàn trống · **Enhance** · sơ đồ và gộp bàn (BR-569, BR-673)

- Tầng, phòng, khu vực, sơ đồ kéo thả, hình dạng, sức chứa và trạng thái bàn theo thời gian thực.
- Mở, chuyển, gộp, tách bàn, ghép bàn cho nhóm, đánh dấu cần dọn và phục vụ nhiều nhóm tại một bàn.

Tách tình trạng vật lý, tiến độ phục vụ và lịch đặt bàn. Các nhãn dự kiến gồm trống (Available), đặt trước (Reserved), có khách (Occupied), gọi món (Ordering), dùng bữa (Dining), yêu cầu thanh toán (Payment Requested), chờ dọn (Cleaning) và ngưng dùng (Disabled).

### M13. Đơn hàng

- [C1-Q01](modules/C-sales-and-service/01-orders.md) (BR-671–BR-677) · **V1** · Tách trạng thái đơn, thanh toán và món, số đơn theo ngày, chuyển sang bàn trống, đổi món theo rủi ro, giảm giá có duyệt, không gửi trùng và ghi nhận khách bỏ đi. **Enhance** · Gộp bàn, tách hóa đơn, hẹn giờ chế biến và khuyến mãi.
- [C3-R01–R03](modules/C-sales-and-service/03-reservations-and-specialized-sales.md) (BR-690–BR-692) · **V1** · Đóng đơn tại chỗ đã trả tiền, thanh toán đúng một phiên bản đơn và gọi thêm tại bàn trả trước.

> **V1** · Nhân viên tạo đơn tại chỗ và mang đi · **Enhance** · kênh đặt khác (BR-564)

- Đơn tại bàn, tại quầy, mang đi, giao hàng, đặt trước, QR và đối tác.
- Gọi thêm nhiều lần, chỉnh sửa, hủy món hoặc đơn kèm lý do, tách, gộp và chuyển món giữa các đơn.
- Hẹn giờ chế biến, theo dõi từng món và lưu lịch sử thay đổi.

### M14. Đặt bàn và danh sách chờ

> **Enhance** · Đặt bàn, danh sách chờ và đặt món trước ([C3-Q01](modules/C-sales-and-service/03-reservations-and-specialized-sales.md), BR-685–BR-686)

- Đặt online hoặc qua nhân viên, kiểm tra sức chứa theo giờ, chọn khu vực và bàn, đặt cọc, xác nhận và nhắc lịch.
- Đổi hoặc hủy lịch, check-in, ghi nhận khách không đến, quản lý danh sách chờ, gọi khách khi có bàn và đặt món trước.

### M15. Phục vụ

- [C2-Q01](modules/C-sales-and-service/02-tables-and-floor-service.md) (BR-678–BR-684) · **V1** · Bàn theo khu vực, thời gian chờ lấy từ đơn, bàn phụ, đổi tên an toàn và tạm tính trên màn hình. **Enhance** · Sơ đồ bàn, chuông báo, đánh dấu đã mang ra, phân công bàn và khách gọi nhân viên.

- Phân công và bàn giao bàn, nhận yêu cầu gọi nhân viên, thêm dụng cụ hoặc thanh toán.
- Theo dõi thời gian phục vụ và món chưa lên, xác nhận đã giao món và ghi nhận sự cố.

### M16. Bán hàng đặc thù

> **Enhance** · Buffet, phí theo giờ, màn hình gọi số, tab có đặt cọc và rượu khách gửi ([C3-Q01](modules/C-sales-and-service/03-reservations-and-specialized-sales.md), BR-687–BR-689)

- Buffet theo người lớn và trẻ em, giới hạn thời gian và số món từng lượt, phụ thu đồ ăn thừa.
- Phí phòng theo giờ, dịch vụ theo thời gian, bán theo cân, tab tại bar, rượu khách gửi và số thứ tự nhận món.

## D. Bếp và pha chế

### M17. Màn hình bếp (KDS)

> **V1** · Danh sách món cần làm trên web · **Enhance** · màn hình bếp đầy đủ (BR-568)

- Nhận món theo thời gian thực, nhóm theo đơn, hiển thị bàn, topping và ghi chú.
- Nhận chế biến, đánh dấu hoàn thành, khôi phục món đánh dấu nhầm, báo hết nguyên liệu hoặc không thể làm món.
- Theo dõi thời gian chờ, cảnh báo quá hạn và tổng hợp số lượng món cần làm.

### M18. Điều phối bếp và quầy

- Nhiều trạm, tự động phân theo danh mục hoặc món, nhiều công đoạn cho một món và ưu tiên đơn.
- Điều phối theo trình tự phục vụ, giữ món để làm sau, đồng bộ trạng thái các trạm và quản lý quầy ra món.

Ví dụ bò lúc lắc đến bếp nóng, salad đến bếp lạnh, cà phê sữa đến quầy pha chế và tiramisu đến quầy bánh.

### M19. In ấn

- [D1-Q01](modules/D-kitchen-and-printing/01-preparation-and-printing.md) (BR-693–BR-698) · **V1** · Khu chế biến, cộng món giống nhau, cập nhật trực tiếp, món không làm được, biên nhận từ trình duyệt và bản in lại có ghi rõ. **Enhance** · Chia trạm, phiếu bếp, tem ly và in tự động.

- In hóa đơn, phiếu tạm tính, phiếu bếp, tem ly, tem sản phẩm và phiếu hủy món.
- Tự chọn máy in theo món, kiểm soát in lại, thiết kế mẫu, quản lý hàng đợi và cảnh báo mất kết nối.

## E. Thanh toán và tài chính

### M20. Thanh toán

- [E1-Q01](modules/E-payments-and-finance/01-payments.md) (BR-699–BR-706) · **V1** · Phương thức tự đặt tên xác nhận thủ công, trả kết hợp, tiền thối, mã QR chuyển khoản, bảo vệ tài khoản nhận tiền, sửa có duyệt, khoản chưa nhận được và hoàn một phần. **Enhance** · Cổng thanh toán, tự đối chiếu, tách hóa đơn và đặt cọc.

> **V1** · Xác nhận thủ công tiền mặt và chuyển khoản · **Enhance** · cổng thanh toán, thẻ và ví (BR-564)

- Tiền mặt, chuyển khoản, QR, thẻ ngân hàng, ví điện tử, điểm, thẻ quà tặng và số dư trả trước.
- Trả trước hoặc sau, kết hợp phương thức, trả một phần, chia theo người hoặc món, đặt cọc và tip.
- Hoàn toàn bộ hoặc một phần và đối soát giao dịch.

### M21. Hóa đơn, thuế và phụ phí

- [E2-Q01](modules/E-payments-and-finance/02-taxes-and-invoices.md) (BR-707–BR-713) · **V1** · Hóa đơn điện tử qua một nhà cung cấp khi thanh toán, thông tin người mua theo yêu cầu, cấu hình thuế theo ngày, hóa đơn chờ gửi và điều chỉnh có liên kết. **Enhance** · Nhiều nhà cung cấp, phí phục vụ, phụ thu và kê khai thuế.

- Hóa đơn bán hàng, hóa đơn điện tử, yêu cầu xuất hóa đơn từ khách, điều chỉnh và xử lý sai sót.
- Thuế theo sản phẩm, giá gồm hoặc chưa gồm thuế, phí phục vụ, phụ thu lễ và khu vực, phí đóng gói, giao hàng và quy tắc làm tròn.

Cần xác minh quy định Việt Nam hiện hành khi đặc tả thuế và hóa đơn.

### M22. Ca bán hàng

> **V1** · Mỗi thu ngân một ca có kiểm đếm tiền · **Enhance** · dùng chung ngăn tiền, ngưỡng và in báo cáo (BR-572–BR-578)

- Mở, đóng và bàn giao ca, tiền đầu ca, thu chi, kiểm đếm tiền mặt và đối chiếu doanh thu.
- Ghi nhận thừa thiếu, duyệt chênh lệch, theo dõi đơn chưa trả, chuyển đơn sang ca sau và in báo cáo cuối ca.

### M23. Thu chi

- [E3-Q01](modules/E-payments-and-finance/03-income-and-expenses.md) (BR-714–BR-720) · **V1** · Két chi nhánh và tài khoản ngân hàng, phiếu chi có duyệt, nhóm chỉnh sửa được, bàn giao tiền sau ca, file đính kèm và bút toán đảo. **Enhance** · Bản nháp định kỳ, ngân sách, duyệt theo số tiền và kết nối kế toán.

- Sổ quỹ, phiếu thu chi, danh mục, chi phí cố định, phát sinh và định kỳ.
- Nhiều quỹ, tài khoản ngân hàng, chuyển quỹ, chứng từ đính kèm và phê duyệt.

### M24. Công nợ và đối soát

- [E4-Q01](modules/E-payments-and-finance/04-payables-and-reconciliation.md) (BR-721–BR-727) · **V1** · Nợ nhà cung cấp, trả nhiều hóa đơn, đối chiếu ngân hàng thủ công, kết toán có phí, khóa sổ tháng và file kế toán cố định. **Enhance** · Khách mua nợ, nhắc nợ, tự đối chiếu và kết nối kế toán.
- [E4-R01–R02](modules/E-payments-and-finance/04-payables-and-reconciliation.md) (BR-728–BR-729) · **V1** · Khách chuyển sai số tiền và bộ gợi ý tùy chọn duyệt.

- Công nợ khách hàng và nhà cung cấp, hạn mức ghi nợ, lịch sử thanh toán và nhắc nợ.
- Đối soát ngân hàng, cổng thanh toán, nền tảng giao hàng và doanh thu chi nhánh.

## F. Kho và chuỗi cung ứng

### M25. Nguyên vật liệu

- [F1-Q01](modules/F-inventory-and-supply/01-materials.md) (BR-730–BR-735) · **V1** · Ba loại hàng, quy đổi đơn vị, giá vốn bình quân theo kho, nhắc hạn dùng, tồn tối thiểu và mục tạm. **Enhance** · Bán thành phẩm, theo lô, thu hồi và tự động đặt hàng.

- Nguyên liệu thô, bán thành phẩm, thành phẩm, bao bì và vật tư tiêu hao.
- Đơn vị và quy đổi, giá nhập, giá vốn, mã lô, ngày sản xuất, hạn dùng, tồn tối thiểu và tối đa.

### M26. Công thức và định lượng

- [F2-Q01](modules/F-inventory-and-supply/02-recipes-and-stock-deduction.md) (BR-736–BR-743) · **V1** · Công thức cho size và tùy chọn, trừ tồn khi gửi món, ảnh hưởng tồn khi hủy món, vẫn bán khi số ghi nhận không đủ, giá vốn dự kiến và bao bì theo hình thức phục vụ. **Enhance** · Công thức nhiều cấp hoặc theo chi nhánh, tỷ lệ hao hụt, nguyên liệu thay thế và giá vốn đầy đủ.

- Công thức theo món, size, topping, bán thành phẩm và nhiều cấp. Quản lý phiên bản công thức.
- Định lượng, hao hụt, nguyên liệu thay thế, giá vốn dự kiến, tự ghi nhận tiêu hao và xử lý nguyên liệu khi hủy hoặc làm lại món.

Cà phê sữa M/L lần lượt dùng 25/35 g cà phê, 30/45 ml sữa đặc và 150/200 g đá. Mỗi ly dùng một ly, một nắp và một ống hút.

### M27. Tồn kho

> **V1** · Yêu cầu thủ công, xuất, nhận và đối chiếu chênh lệch · **Enhance** · nhiều nguồn, nhận từng phần, trả hàng và tự động hóa

- [F3-Q01](modules/F-inventory-and-supply/03-purchases-and-replenishment.md) (BR-748–BR-750) · **V1** · Yêu cầu cấp hàng trực tiếp, một lần xuất có hiện phần thiếu và xử lý chênh lệch điều chuyển. **Enhance** · Các bước duyệt và nhiều lần xuất.
- [F4-Q01](modules/F-inventory-and-supply/04-counts-and-losses.md) (BR-752–BR-759) · **V1** · Kiểm toàn bộ và một phần, ẩn số trên hệ thống, duyệt chênh lệch, phiếu hao hụt có lý do, hàng tính theo kiểm kê và báo cáo sử dụng. **Enhance** · Lịch kiểm, mã vạch, duyệt theo giá trị và cảnh báo tự động.
- [F4-R01–R03](modules/F-inventory-and-supply/04-counts-and-losses.md) (BR-760–BR-762) · **V1** · Tồn đầu kỳ, hàng giữa hai chủ thể pháp lý và chứng từ nhập sau kiểm kê. **Enhance** · Bán nội bộ có hóa đơn.

- [A1-Q07](modules/A-organization-management/01-business-structure.md) Quản lý tồn kho là tùy chọn theo chi nhánh. Doanh nghiệp quản lý kho tổng, kho chi nhánh và kho dùng chung. Mỗi kho vật lý thuộc một địa điểm và quản lý hàng của một chủ thể tại một thời điểm. · **V1 + Enhance**
- Chi nhánh yêu cầu kho tổng cấp nguyên liệu qua điều chuyển. Theo dõi phê duyệt, xuất, nhận từng phần và chênh lệch. Mỗi món trừ từ một kho, mặc định theo chi nhánh thực hiện. Xem BR-59 đến BR-88.
- Các kho ngang cấp. Mỗi kho có thể bật nhiều chức năng độc lập và đóng vai trò kho tổng theo quan hệ cung ứng.
- Tạo hoặc liên kết kho khi thiết lập. Cấu hình ưu tiên cung ứng, phạm vi nguyên liệu, lịch, tự động hóa, hạn mức, cấp từng phần, điều phối phần thiếu và trả hàng.

- Nhiều kho mỗi chi nhánh, nhập, xuất, điều chuyển, kiểm kê, điều chỉnh, hủy và ghi nhận hao hụt.
- Theo dõi lô, cảnh báo sắp hết hàng và hết hạn, thẻ kho, lịch sử biến động, tồn lý thuyết và thực tế.

### M28. Mua hàng và nhà cung cấp

> **V1** · Ghi nhận nhập mua · **Enhance** · quy tắc nguồn mua theo nguyên liệu (BR-81)

- [F3-Q01](modules/F-inventory-and-supply/03-purchases-and-replenishment.md) (BR-744–BR-747, BR-751) · **V1** · Phiếu nhập hàng, nhập giá sau, chênh lệch hóa đơn, mua tiền mặt có phiếu chi liên kết, trả hàng nhà cung cấp và sửa phiếu. **Enhance** · Đơn đặt mua, bảng giá và lịch giao.

- Cấu hình quyền mua trực tiếp từ nhà cung cấp theo từng chi nhánh và nguyên liệu. (BR-81)

- Hồ sơ, bảng giá, so sánh giá nhập, đánh giá nhà cung cấp, đề nghị mua, duyệt và đặt hàng.
- Theo dõi lịch giao, nhận từng phần, kiểm tra chất lượng, trả hàng và quản lý chứng từ.

### M29. Sản xuất và bếp trung tâm

> **Enhance** · Đơn vị sản xuất và bếp trung tâm (A1-Q08)

- [A1-Q08](modules/A-organization-management/01-business-structure.md) Đơn vị sản xuất là tùy chọn của doanh nghiệp, phục vụ các thương hiệu và chi nhánh được cấp quyền. Mỗi đơn vị hoạt động tại một địa điểm với một chủ thể pháp lý tại một thời điểm. Có thể lấy nguyên liệu từ nhiều kho được phép. Hàng từ địa điểm khác phải được xác nhận nhận trước khi dùng. Xem BR-89 đến BR-110. · **Enhance**

- Kế hoạch và lệnh sản xuất, sơ chế, bán thành phẩm, sản xuất theo mẻ, đầu vào, đầu ra và tỷ lệ thu hồi.
- Quản lý lô, phân phối tới chi nhánh, truy xuất nguồn gốc và thu hồi lô.

## G. Khách hàng và marketing

### M30. CRM

- [G1-Q01](modules/G-customers-and-marketing/01-customers-and-promotions.md) (BR-763–BR-768) · **V1** · Thông tin khách chỉ nằm trên từng đơn, khiếu nại dùng lý do trên các thao tác đã có. **Enhance** · Hồ sơ, tích điểm, voucher, thẻ trả trước, tin nhắn và khảo sát.

- Hồ sơ, lịch sử mua, sở thích, ngày sinh, ghi chú, phân nhóm, tổng chi tiêu, tần suất quay lại và chi nhánh thường đến.
- Gộp hồ sơ trùng, quản lý đồng ý nhận tin và yêu cầu về dữ liệu cá nhân.

### M31. Thành viên và khách hàng thân thiết

- Đăng ký, thẻ điện tử, QR thành viên, tích điểm, đổi điểm, hết hạn và hoàn điểm khi hoàn tiền theo chính sách.
- Hạng, nâng hạ hạng, quyền lợi, quà sinh nhật, tem điện tử, mua 10 tặng 1 và chính sách liên chi nhánh.

### M32. Khuyến mãi và voucher

- [G1-Q01](modules/G-customers-and-marketing/01-customers-and-promotions.md) (BR-765) · **V1** · Khuyến mãi đơn giản duyệt một lần. **Enhance** · Mã voucher, kết hợp ưu đãi và ngân sách.

- Giảm phần trăm, số tiền cố định, mua X tặng Y, giảm theo tổng đơn hoặc sản phẩm và happy hour.
- Voucher cá nhân hoặc dùng chung, mã khuyến mãi, giới hạn lượt dùng, điều kiện tối thiểu, chi nhánh, kết hợp chương trình, thứ tự ưu tiên và ngân sách.

### M33. Thẻ quà tặng và trả trước

- Phát hành thẻ điện tử hoặc vật lý, nạp tiền, theo dõi số dư, dùng một phần và tặng thẻ.
- Lịch sử giao dịch, khóa và mở khóa, thời hạn và gói mua trước theo lượt.

### M34. Tự động hóa marketing

- Chiến dịch qua email, SMS, Zalo và thông báo đẩy. Chúc mừng sinh nhật và nhắc khách quay lại.
- Ưu đãi theo hành vi, phân nhóm tự động, đo lường hiệu quả và quản lý hủy đăng ký.

### M35. Đánh giá và chăm sóc khách hàng

- Đánh giá món, dịch vụ, chi nhánh, khảo sát sau thanh toán, góp ý và khiếu nại.
- Quản lý yêu cầu hỗ trợ, phân công, theo dõi xử lý và ghi nhận bồi hoàn.

## H. Kênh bán hàng số và White-label

### M36. QR Menu và QR Order

- [H1-Q01](modules/H-digital-sales/01-digital-channels.md) (BR-769–BR-774) · **V1** · Thông tin chi nhánh trên trang menu chỉ để xem, tên và logo thương hiệu. **Enhance** · Đặt món bằng QR trước, sau đó website, ứng dụng khách và giao diện.

- QR theo bàn, chi nhánh hoặc mang đi, menu trên trình duyệt và gọi món không cần tài khoản.
- Nhiều khách cùng bàn, giỏ riêng hoặc chung, gọi thêm, theo dõi món, gọi nhân viên, yêu cầu thanh toán, trả online và xem hóa đơn.
- Quản lý phiên sử dụng bàn và ngăn đặt trái phép từ QR cũ hoặc bị sao chép.

### M37. Website thương hiệu

- Trang chủ, giới thiệu, menu, danh sách chi nhánh, bản đồ, đặt bàn, đặt món, tin tức, khuyến mãi, tuyển dụng và liên hệ.
- Quản lý nội dung, SEO, tên miền riêng và giao diện đa ngôn ngữ.

### M38. Đặt hàng online và giao hàng

- [H1-Q01](modules/H-digital-sales/01-digital-channels.md) (BR-770–BR-771) · **V1** · Nhập tay đơn từ nền tảng. **Enhance** · Kết nối nền tảng và tự giao hàng.

- Chọn chi nhánh, định vị khách, kiểm tra vùng giao, tính phí, giao ngay hoặc hẹn giờ và đặt trước đến lấy.
- Quản lý địa chỉ, theo dõi đơn, phân công tài xế nội bộ, tích hợp vận chuyển, xác nhận giao và xử lý giao thất bại.

### M39. Ứng dụng khách hàng

- Đăng ký, đăng nhập, hồ sơ, thẻ thành viên, điểm thưởng, voucher, lịch sử đơn và đặt lại.
- Món và chi nhánh yêu thích, đặt bàn, đặt món, thông báo, phản hồi và hỗ trợ.

Có thể triển khai qua Web App, PWA, Zalo Mini App, iOS hoặc Android.

### M40. Quản lý White-label

> **V1** · Tên và logo thương hiệu · **Enhance** · giao diện riêng theo ứng dụng (BR-23)

- Logo, favicon, màu sắc, kiểu chữ, chủ đề, kho giao diện, bố cục, banner, tên miền và email thương hiệu.
- Mẫu thông báo, biên nhận và QR, giao diện quản trị và nhận diện di động. Xem trước, công bố và khôi phục phiên bản.

## I. Nhân sự và quản lý chuỗi

### M41. Nhân viên

- [I1-Q01](modules/I-workforce-and-chains/01-workforce-and-chain-operations.md) (BR-775–BR-781) · **V1** · Lịch sử thao tác, chi phí lương và sửa chữa, tổng kết ngày và danh sách việc cần xử lý ở đợt 2. **Enhance** · Lịch làm việc trước, sau đó chấm công, tính lương, đánh giá nhân viên, checklist và thiết bị.

- Hồ sơ, chức vụ, bộ phận, một hoặc nhiều chi nhánh làm việc, trạng thái, hợp đồng và tài liệu.
- Quá trình làm việc, điều chuyển, nghỉ việc và thu hồi quyền truy cập.

### M42. Xếp ca và chấm công

- Tạo ca, xếp lịch, đăng ký và đổi ca, chấm công vào ra theo vị trí hoặc thiết bị.
- Nghỉ phép, đi trễ, về sớm, tăng ca và duyệt bảng công.

### M43. Lương và hiệu suất

- Lương theo giờ, ca hoặc tháng, phụ cấp, thưởng, hoa hồng và chia tip.
- Bảng lương, phiếu lương, KPI và báo cáo hiệu suất nhân viên.

### M44. Chuỗi và nhượng quyền

> **V1** · Quản lý nhiều chi nhánh tự vận hành · **Enhance** · hợp đồng và phí nhượng quyền (A1-Q09)

[A1-Q09](modules/A-organization-management/01-business-structure.md) Nhượng quyền là tùy chọn, dùng thương hiệu gốc theo thỏa thuận hợp lệ. Quản lý riêng phạm vi, kích hoạt chi nhánh, tiêu chuẩn, quyền dữ liệu, cung ứng, phí và kết thúc thỏa thuận. Xem BR-16 và BR-111 đến BR-143. · **Enhance**

- Quản lý tập trung nhiều thương hiệu, chi nhánh trực thuộc, đối tác nhượng quyền và quyền của trụ sở và chi nhánh.
- Đồng bộ menu, giá, công thức, ngoại lệ chi nhánh, phê duyệt thay đổi, theo dõi tiêu chuẩn vận hành, báo cáo hợp nhất và phí nhượng quyền.

### M45. Quy trình vận hành và tài sản

- Checklist mở quán, đóng quán và vệ sinh, kiểm tra chất lượng, quy trình chuẩn (SOP), giao việc và xác nhận bằng ảnh.
- Báo cáo sự cố, quản lý thiết bị và tài sản, lịch bảo trì và theo dõi sửa chữa.

## J. Báo cáo, tích hợp và nền tảng

### M46. Dashboard và báo cáo

- [J1-Q01](modules/J-reporting-integrations-and-platform/01-reporting.md) (BR-782–BR-788) · **V1** · Tiền bán và hoàn tiền mỗi ngày, báo cáo theo món và tổng theo lý do của giảm giá, hủy món và hoàn tiền. Đợt 2 thêm đơn nền tảng, bảng so sánh chi nhánh và chi phí đã duyệt bên cạnh tiền bán. **Enhance** · Bảng điều khiển tùy chỉnh, so với kỳ trước, xếp hạng, cảnh báo tự động, gửi báo cáo định kỳ và tính lãi, lỗ.

- Doanh thu theo ngày, giờ, chi nhánh và kênh bán. Số đơn, giá trị trung bình và tỷ lệ hủy.
- Món bán chạy hoặc chậm, biên lợi nhuận, nhập xuất tồn, hao hụt, thu chi, giá vốn và lợi nhuận.
- Khách mới, quay lại, chi tiêu, doanh số nhân viên, hiệu suất và thời gian làm việc.
- Thời gian chế biến, món trễ, thời gian sử dụng bàn, tỷ lệ lấp đầy, hiệu quả voucher và chương trình.
- So sánh chi nhánh, kiểm soát hủy món, hoàn tiền và sửa giá.
- Dashboard tùy chỉnh, lọc nâng cao, so sánh kỳ trước, xem chi tiết từ tổng hợp, xuất Excel/PDF/CSV, hẹn gửi và theo dõi thời gian thực.

### M47. Thông báo và tự động hóa

- [J2-Q01](modules/J-reporting-integrations-and-platform/02-notifications-integrations-and-devices.md) (BR-789–BR-793, gồm M47–M49) · **V1** · Danh sách thông báo trong ứng dụng với các việc cố định, kết nối hóa đơn điện tử và mọi thiết bị có trình duyệt được hỗ trợ. **Enhance** · Thông báo đẩy qua trình duyệt, SMS và Zalo, quy tắc tùy chỉnh, kết nối thanh toán, giao hàng và kế toán, API công khai và quản lý thiết bị.

- Trung tâm thông báo, tin trong ứng dụng, email, SMS, Zalo và thông báo đẩy.
- Cảnh báo tồn kho, doanh thu bất thường, hủy đơn, chênh lệch tiền, món chậm và nhắc đặt bàn. Cấu hình điều kiện, hành động và xem lịch sử gửi.

### M48. Tích hợp bên thứ ba

Các ứng viên dưới đây cần xác minh API, điều kiện đối tác và quyền truy cập.

- Thanh toán qua VNPay, MoMo, ZaloPay, VietQR và dịch vụ đối soát ngân hàng.
- Giao đồ ăn qua GrabFood, ShopeeFood, beFood và vận chuyển qua Ahamove, GrabExpress.
- Hóa đơn điện tử qua MISA, Viettel, VNPT và kế toán qua MISA, FAST.
- Marketing qua Zalo OA, SMS, email và bản đồ qua Google Maps, Goong.
- Máy in, cân, máy quét, API công khai và webhook.

### M49. Thiết bị và đồng bộ

- Đăng ký và giám sát thiết bị, máy in, màn hình bếp, màn hình khách hàng và mạng nội bộ.
- Lưu cục bộ, đồng bộ khi có mạng, xử lý xung đột, ngăn trùng đơn và giao dịch, quản lý hàng đợi và cảnh báo lỗi đồng bộ.

### M50. Quản trị nền tảng

- [J3-Q01](modules/J-reporting-integrations-and-platform/03-service-plans-and-fees.md) (BR-794–BR-798) · **V1** · Phí tháng cho mỗi chi nhánh đang hoạt động, một gói có mọi chức năng, dùng thử 30 ngày và ghi phí bằng tay. **Enhance** · Nhiều gói, thu phí tự động và phí theo ngày.
- [J3-R01–R04](modules/J-reporting-integrations-and-platform/03-service-plans-and-fees.md) (BR-799–BR-802) · **V1** · Khoản hoàn do nền tảng giao hàng thực hiện, so sánh các chi nhánh của chính người quản lý, file bán hàng khớp với báo cáo và đóng doanh nghiệp sau khi dùng thử không ký.
- [A8-Q02](modules/A-organization-management/08-audit-security-and-platform.md) (BR-620–BR-626) · **V1** · Ba vai trò nền tảng, bổ nhiệm và khôi phục cần hai người, bản chụp giấy tờ giữ ngắn hạn, khóa khi tranh chấp, sửa dữ liệu có kiểm soát và khôi phục tài khoản có hỗ trợ. **Enhance** · Nhóm theo khu vực, quyền tạm thời và xác minh danh tính điện tử.
- [A8-Q03](modules/A-organization-management/08-audit-security-and-platform.md) (BR-627–BR-633) · **V1** · Ba mức sự cố, mục tiêu mất tối đa 15 phút dữ liệu và phục hồi trong 4 giờ, sao lưu tách riêng có khôi phục thử, trang trạng thái, báo lộ dữ liệu và bảo trì có kế hoạch. **Enhance** · Cam kết theo gói, khu vực dự phòng và kiểm thử bảo mật độc lập.
- [A8-R01–R03](modules/A-organization-management/08-audit-security-and-platform.md) (BR-634–BR-636) · **V1** · Hạn của lời mời, giới hạn việc khóa khi tranh chấp và ba đợt xây dựng V1.
- [A8-R04–R09](modules/A-organization-management/08-audit-security-and-platform.md) (BR-803–BR-808) · **V1** · Phân công sự cố và khôi phục thử, khóa vì tranh chấp trong lúc đóng hoặc khôi phục, đóng khi đang bị hạn chế và truy cập khẩn cấp bên cạnh quyền hỗ trợ.

- Đội ngũ nền tảng quản lý tenant, doanh nghiệp, thương hiệu, chi nhánh, tài khoản hệ thống, module, mẫu, tên miền và tích hợp.
- Theo dõi tình trạng hệ thống và lỗi, sao lưu, khôi phục, nhập xuất và quản lý vòng đời dữ liệu tenant.
- Quản lý yêu cầu hỗ trợ. Truy cập hỗ trợ phải được cấp quyền, giới hạn thời gian và lưu nhật ký.

## Yêu cầu xuyên suốt

- Cô lập dữ liệu từng tenant, hỗ trợ nhiều thương hiệu trong một doanh nghiệp và nhiều chi nhánh mỗi thương hiệu.
- Nhiều thiết bị đồng thời, nhiều ngôn ngữ, nhận diện riêng và quy trình cấu hình theo mô hình F&B.
- Vận hành trực tuyến, cập nhật tức thời, giao diện thích ứng máy tính, máy tính bảng, điện thoại và hỗ trợ tiếp cận.
- Truy vết thay đổi và giao dịch, nhập xuất dữ liệu, bảo mật tài khoản, dữ liệu và giao dịch, sao lưu và phục hồi.

### Kế thừa cấu hình

Thứ tự kế thừa đi từ nền tảng đến doanh nghiệp, thương hiệu, chi nhánh rồi thiết bị. Áp dụng cho giá, menu, công thức, khuyến mãi, giao diện và chính sách vận hành.

Khi tăng giá cà phê sữa từ 30.000đ lên 35.000đ, chủ thương hiệu có thể chọn cả 10 chi nhánh hoặc một số nơi, giữ giá riêng, xem trước ảnh hưởng, hẹn giờ áp dụng và khôi phục bảng giá cũ.

## Luồng vận hành

Quản lý độc lập trạng thái đơn, thanh toán và chế biến. Đơn có thể đã trả tiền trước khi làm hoặc đã phục vụ hết nhưng chưa thu tiền.

### FLOW-01. Cà phê trả trước

Khách gọi món, thu ngân tạo đơn và thu tiền. Quầy nhận món, pha chế, báo xong, gọi số nhận món rồi đóng đơn.

### FLOW-02. Nhà hàng trả sau

Khách vào bàn, nhân viên mở bàn và nhận lượt gọi đầu. Bếp chế biến, nhân viên phục vụ và nhận các lượt gọi thêm. Khi khách yêu cầu thanh toán, nhân viên tách hoặc gộp hóa đơn theo nhu cầu, thu tiền rồi dọn bàn.

### FLOW-03. QR tại bàn

Khách quét QR để xác định chi nhánh và phiên bàn, chọn món và gửi yêu cầu. Hệ thống tự xác nhận hoặc nhân viên duyệt. Bếp nhận món, khách theo dõi tiến độ, quán phục vụ và thu tiền theo cấu hình.

### FLOW-04. Đặt online

Khách chọn món, đến lấy hoặc giao hàng và cách thanh toán trên website. Khách, hệ thống hoặc nhân viên chọn chi nhánh theo cấu hình. Mặc định chi nhánh bán thực hiện đơn. Có thể giao chi nhánh khác chế biến, đóng gói, bàn giao hoặc giao hàng. Sau đó hoàn tất và đối soát đơn.

## Cách đặc tả tiếp theo

Đề xuất bắt đầu với M01–M05. Mỗi đặc tả gồm mục tiêu, người tham gia, chức năng, quy tắc nghiệp vụ, luồng sử dụng, trạng thái và chuyển đổi, phân quyền, cấu hình, ngoại lệ, phụ thuộc và tiêu chí nghiệm thu.

## Câu hỏi chưa chốt

- Có cần hệ thống tài khoản kế toán, bút toán kép và báo cáo tài chính chuyên sâu? Đề xuất quản trị nội bộ và tích hợp kế toán chuyên dụng.
- Có mở rộng nhân sự sang tuyển dụng, hợp đồng chuyên sâu, bảo hiểm và tính lương phức tạp? Đề xuất ưu tiên nhân viên, ca, công, lương và hiệu suất F&B.
- M29. Chốt quy tắc tự động tạo, duyệt và phát hành lệnh sản xuất tại M29. · **Enhance**
- Có thêm nhóm AI độc lập? Các ý tưởng gồm hỏi đáp dữ liệu bằng ngôn ngữ tự nhiên, dự báo doanh thu và nguyên liệu, đề xuất nhập hàng, phát hiện thất thoát, tối ưu menu, phân tích phản hồi, tạo menu từ ảnh hoặc PDF, nhận diện hóa đơn nhập hàng và trợ lý vận hành.
