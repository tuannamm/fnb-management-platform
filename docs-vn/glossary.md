# Bảng thuật ngữ F&B PRO

> [Phạm vi phát hành](release-scope.md) · Loại bỏ POS và xử lý ngoại tuyến. Thao tác nghiệp vụ cần kết nối mạng. Đã chốt ưu tiên đến J3-R04, A8-R09, A1-R12 và A3-R08. Enhance chỉ xem xét khi cần. Mục đã loại chỉ giữ để tra cứu lịch sử.

Đây là thuật ngữ dùng trong sản phẩm. Xem [A.1](modules/A-organization-management/01-business-structure.md) để tra quyết định và [BRD](BRD.md) để tra yêu cầu. Ví dụ chỉ dùng để phân biệt khái niệm. Các quan hệ còn mở sẽ được thảo luận sau.

## Cấu trúc kinh doanh
- **Platform (nền tảng)** là toàn bộ hệ thống phục vụ các Tenant.
- **Tenant (không gian dữ liệu)** xác định phạm vi cô lập dữ liệu. Mỗi Tenant tương ứng một Organization và ngược lại (A1-Q02.1).
- **Organization (doanh nghiệp hoặc tổ chức kinh doanh)** là đơn vị được quản trị trong phạm vi đó. Một Organization có thể quản lý nhiều Legal Entity.
- **Legal Entity (chủ thể kinh doanh)** là bên đứng tên giao dịch. Trong sản phẩm, thuật ngữ này bao gồm cả cá nhân và hộ kinh doanh, không mặc định mọi chủ thể đều có tư cách pháp nhân.
- **Thương hiệu** là nhận diện khách hàng biết đến. Các thương hiệu ngang cấp. Mỗi chi nhánh thuộc một thương hiệu tại một thời điểm. Mỗi thương hiệu thuộc duy nhất một doanh nghiệp. Doanh nghiệp khác chỉ được sử dụng thương hiệu trong phạm vi và thời hạn được cấp quyền nhượng quyền. (A1-Q04, A1-Q09)
- **Branch (chi nhánh)** là đơn vị vận hành. **Location (địa điểm)** là nơi vật lý độc lập do doanh nghiệp quản lý. Nhiều chi nhánh có thể dùng chung một địa điểm. Các địa điểm của một chi nhánh ngang cấp (A1-Q06).
- **Address (địa chỉ)** mô tả địa điểm. Nhiều địa điểm có thể trùng địa chỉ. Không quản lý riêng điểm bàn giao bên trong.
- **Liên kết chi nhánh – địa điểm** xác định các chức năng chi nhánh dùng tại đó, ví dụ chế biến hoặc nhận hàng. Quyền sử dụng tài nguyên được quản lý riêng.

Ví dụ, ABC quản lý thương hiệu Mây Coffee. Chi nhánh Quận 1 dùng chủ thể A, chi nhánh Quận 3 dùng chủ thể B. Chỉ biết thương hiệu sẽ chưa xác định được bên đứng tên giao dịch.

## Vận hành thương hiệu

- **Brand Admin (quản trị viên thương hiệu)** quản lý các thương hiệu được phân công. **Organization Admin** tạo thương hiệu sau khởi tạo.
- **Brand Identity (nhận diện thương hiệu)** gồm tên, logo, màu sắc và kiểu chữ. **White-label** cho phép áp dụng nhận diện riêng trên từng giao diện.
- **Brand Configuration (cấu hình thương hiệu)** quy định cách vận hành. **Brand Template (mẫu thương hiệu)** cung cấp cấu hình ban đầu dùng lại được. Sao chép lấy nguồn từ thương hiệu có sẵn. Chia sẻ quy định quyền dùng chung dữ liệu.
- **Draft (bản nháp)** là thương hiệu đang thiết lập, có thể chưa có chi nhánh. **Archive (lưu trữ)** giữ thương hiệu và lịch sử. Chỉ được xóa vĩnh viễn bản nháp chưa có dữ liệu nghiệp vụ.

## Vận hành chi nhánh

- **Physical Branch** vận hành tại địa điểm vật lý. **Virtual Branch** bán online mà không cần cửa hàng đón khách. Bếp giao hàng có thể có địa điểm vật lý nhưng không có bàn khách.
- **Sales Channel (kênh bán)** là nơi nhận đơn, ví dụ website. **Service Mode (hình thức phục vụ)** là cách khách nhận món, ví dụ giao hàng.
- **Selling Branch** ghi nhận bán hàng. **Fulfillment Branch** thực hiện và bàn giao đơn. **Fulfillment Location** là địa điểm thực tế. **Order Routing** là điều phối đơn về chi nhánh.
- **Branch Group** là nhóm chi nhánh tùy chọn. **Branch Manager** quản lý chi nhánh được giao, có thể thuộc nhiều thương hiệu cùng doanh nghiệp.
- **Operating Hours** là giờ hoạt động. **Service Area** là vùng phục vụ. **Business Date** là ngày kinh doanh theo mốc riêng của chi nhánh, vẫn giữ thời điểm giao dịch thực.
- **Lifecycle Status** là trạng thái quản trị, **Operational Status** là tình trạng phục vụ hiện tại và **Channel Status** là trạng thái nhận đơn từng kênh.

## Kho và cấp nguyên liệu

- **Chức năng kho** xác định kho có thể làm gì. **Quan hệ cung ứng** xác định kho nào cấp hàng cho kho nào. Một kho có thể vừa là kho chi nhánh vừa là kho tổng. Hai vai trò này không tạo cấp quản lý.

- **Ưu tiên cung ứng** là thứ tự xét các kho đủ điều kiện cho từng chi nhánh và nguyên liệu. **Lượng còn thiếu cần cấp** là phần chưa được cung ứng. **Chênh lệch giao nhận** là phần lệch giữa lượng đã xuất và thực nhận.
- **Bổ sung hàng tự động** có thể gợi ý số lượng, tạo nháp hoặc gửi yêu cầu. **Hạn mức cấp hàng** là ngưỡng mà khi vượt phải có phê duyệt.

- **Warehouse (kho)** theo dõi số lượng và biến động hàng tại địa điểm vật lý. **Storage Area (khu vực lưu trữ)** là phần tùy chọn bên trong kho. **Warehouse Manager (thủ kho)** quản lý các kho được giao.
- **Kho tổng** cấp hàng cho các kho khác. **Kho chi nhánh** phục vụ chi nhánh. **Kho dùng chung** có một số dư cho nhiều đơn vị được cấp quyền.
- **Yêu cầu cấp hàng** ghi nhận nhu cầu nguyên liệu. **Điều chuyển** chuyển hàng giữa các kho. **Đơn mua hàng** đặt hàng từ nhà cung cấp. **Tiêu hao** ghi nhận nguyên liệu dùng để chế biến.
- **On-hand** là tồn thực tế. **Available** là tồn khả dụng. **Reserved** là hàng giữ trước. **In-transit** là hàng đã xuất chưa nhận. **Quarantine**, **Damaged** và **Expired** lần lượt là hàng chờ kiểm tra, hư hỏng và hết hạn.

## Người dùng và quyền
- **User (người dùng)** là danh tính cá nhân trên hệ thống. **Membership** trong nhóm A là quan hệ tham gia doanh nghiệp. Thành viên chương trình khách hàng thân thiết thuộc M31.
- Người dùng nghiệp vụ không được tự đăng ký. Platform Admin cấp tài khoản Organization Admin đầu tiên. Doanh nghiệp quản lý việc bổ sung quản trị viên. Organization Admin và người được ủy quyền cụ thể được tạo tài khoản nhân viên trong phạm vi cho phép. (A2-Q03.1–2) Chỉ Organization Admin quản lý hồ sơ chủ thể pháp lý (BR-10).
- **Owner** biểu thị tư cách sở hữu. **Organization Admin** là vai trò quản trị được cấp độc lập (BR-464).

## Cấu hình và quyết định
- **Default (mặc định)** là giá trị ban đầu. **Inheritance (kế thừa)** là dùng giá trị từ cấp trên. **Override (ghi đè)** là đặt giá trị riêng theo quyền. Khi chọn chủ thể chính, ưu tiên chi nhánh, rồi thương hiệu, rồi doanh nghiệp.
- **Approval (phê duyệt)** cho phép thay đổi. **Effective time (thời điểm hiệu lực)** xác định lúc thay đổi đã duyệt bắt đầu áp dụng. Giao dịch trước đó giữ nguyên chủ thể.
- **BRD** là tài liệu yêu cầu nghiệp vụ. **BR-08** là mã yêu cầu, **A1-Q03.1** là mã câu hỏi nguồn của yêu cầu đó, còn **M01** là mã module.

## Bếp trung tâm và đơn vị sản xuất

- **Đơn vị sản xuất** là bộ phận chịu trách nhiệm làm ra sản phẩm. **Bếp trung tâm** là đơn vị sản xuất phục vụ các điểm khác. **Địa điểm** cho biết nơi sản xuất, **kho** theo dõi tồn và **chi nhánh** phụ trách bán hàng.
- **Nhu cầu sản xuất** cho biết cần làm gì. **Lệnh sản xuất** xác định sản lượng dự kiến. **Mẻ sản xuất** ghi nhận từng lần làm và lượng thực thu. Lệnh 100 L chia thành bốn mẻ thu được 25, 25, 25 và 23 L thì tổng thực thu là 98 L.
- **Bán thành phẩm** như sốt được dùng để chế biến tiếp. **Thành phẩm** như bánh quy đóng gói đã sẵn sàng để bán.

## Nhượng quyền thương hiệu

- **Chủ thương hiệu** quản lý thương hiệu gốc. **Bên nhượng quyền** cấp quyền cho **bên nhận quyền**. Bên nhận quyền được phép **nhượng quyền thứ cấp** trong giới hạn được cấp mà không trở thành chủ thương hiệu.
- **Thỏa thuận nhượng quyền** ghi nhận các bên, chủ thể ký, điều khoản và phạm vi. **Đơn vị vận hành** quản lý chi nhánh. Chủ thể pháp lý phụ trách chi nhánh có thể khác chủ thể ký.
- **Doanh số toàn mạng lưới** chỉ tính mỗi giao dịch một lần. **Royalty** là phí nhượng quyền tính theo thỏa thuận, tách biệt với phí nền tảng.

## Đồng sở hữu và góp vốn

- **Chủ sở hữu** có phần sở hữu được ghi nhận. **Bên góp vốn** cam kết đóng góp vào một phạm vi cụ thể, có thể không có tài khoản và không sở hữu doanh nghiệp.
- **Vốn cam kết** là mức đã hứa góp. **Vốn thực góp** là giá trị đã góp. **Vốn còn thiếu** là phần cam kết chưa hoàn thành.
- **Quyền hưởng lợi** xác định phần được hưởng. **Đã phân bổ** là khoản đã xác định cho từng bên, **đã trả** là khoản đã thanh toán. **Quyền biểu quyết** quy định cách tham gia quyết định. **Quyền truy cập** xác định thao tác của tài khoản và được cấp riêng.

## Chuyển nhượng quyền sở hữu

- **Bên chuyển** chuyển các quyền xác định cho **bên nhận**. **Giữ quyền** dành riêng phần quyền trong thời gian xét duyệt, chưa làm thay đổi chủ sở hữu.
- **Có hiệu lực** nghĩa là quyền đã chuyển. **Hoàn tất** nghĩa là đã bàn giao và xử lý xong nghĩa vụ liên quan.
- **Chi nhánh kế nhiệm** là hồ sơ mới tại doanh nghiệp nhận, liên kết với chi nhánh cũ để truy vết. Liên kết này không tự cấp quyền xem lịch sử.

## Chia sẻ tài nguyên giữa các doanh nghiệp

- **Quan hệ hợp tác** ghi nhận cách hai doanh nghiệp hợp tác. **Quyền chia sẻ** cho phép thao tác cụ thể trên tài nguyên. Xác nhận quan hệ không tự cấp quyền toàn bộ.
- **Kho dùng chung** trong một doanh nghiệp có thể dùng chung số dư. **Dùng chung cơ sở kho** giữa các doanh nghiệp vẫn tách sở hữu hàng, số dư và chứng từ.
- **Lượng có thể cam kết** là lượng nhà cung ứng có thể hứa giao cho đối tác, có thể khác tồn nội bộ. **Chia sẻ tiếp** là cấp quyền giới hạn cho bên thứ ba trong phạm vi quyền gốc cho phép.

## A2-Q01 — Mô hình tài khoản và định danh người dùng

- **Người dùng** là cá nhân. **Tài khoản nghiệp vụ** có mã cố định. **Định danh đăng nhập** như email đã xác minh có thể thay đổi. Số liên hệ không tự cấp quyền đăng nhập hay khôi phục.
- **Liên kết doanh nghiệp** nối tài khoản với một doanh nghiệp. **Hồ sơ nhân viên** lưu lịch sử làm việc tại đó. **Vai trò** cấp quyền theo phạm vi. Nhà đầu tư có thể có liên kết mà không phải nhân viên. Nhân viên có thể có hồ sơ khi chưa có tài khoản.
- **Hồ sơ khách hàng** chứa dữ liệu theo thương hiệu hoặc chương trình. **Tư cách thành viên tích điểm** quản lý quyền lợi khách độc lập với quyền làm việc.
- **Đăng ký thiết bị** giúp quản lý máy. Thiết bị dùng tài khoản đăng nhập riêng của từng nhân viên. **Tài khoản dịch vụ** dùng cho tích hợp.

## A2-Q02 — Hồ sơ người dùng

- **Personal Profile** là hồ sơ cá nhân của chủ tài khoản. **Membership Profile** mô tả người đó tại từng doanh nghiệp, kể cả người không phải nhân viên. **Employee Profile** quản lý quan hệ lao động. **Customer Profile** thuộc phạm vi thương hiệu hoặc chương trình.
- **Username** duy nhất toàn nền tảng. **Mã nhân viên** theo doanh nghiệp. Tên hiển thị có thể trùng. Ngoài số điện thoại cá nhân bắt buộc, có thể thêm số khác. Liên hệ, đăng nhập và khôi phục là các mục đích riêng.

## PA-Q01 · Ứng dụng

**Ứng dụng** là nơi người dùng mở để làm việc. **Module** nhóm các chức năng nghiệp vụ. **App Launcher** là màn hình liệt kê các ứng dụng được phép theo doanh nghiệp đang chọn. Quyền mở ứng dụng không tự cấp mọi thao tác bên trong. **Khu vực làm việc** là một phần của ứng dụng cho doanh nghiệp, như bán hàng hoặc kho (PA-Q02).

## A2-Q03 — Khởi tạo và kích hoạt tài khoản

**Khởi tạo** chuẩn bị tài khoản cho một người cụ thể. **Lời mời** yêu cầu xác nhận. **Kích hoạt** đưa tài khoản vào sử dụng. **Quyền truy cập thực tế** còn phụ thuộc vào liên kết, vai trò, phạm vi và thời điểm.

## A2-Q04 — Liên kết và tham gia doanh nghiệp

- **Lời mời** do doanh nghiệp gửi. **Yêu cầu tham gia** do người đã có tài khoản gửi và cần phê duyệt. Cả hai đều không tự cấp quyền.
- **Quan hệ tham gia** cho biết căn cứ tham gia. **Đợt tham gia** ghi nhận khoảng thời gian. **Chức vụ** là vị trí công việc. **Phân công** xác định nhiệm vụ, đơn vị và lịch hiệu lực.
- **Vai trò** nhóm các quyền. **Quyền** cho phép thao tác. **Phạm vi dữ liệu** giới hạn các bản ghi liên quan. **Nguồn cấp quyền** giải thích căn cứ có quyền.

## A2-Q02.35 — Thông tin người dùng khi lưu trữ

- **Mã hóa** bảo vệ giá trị lưu trữ và cho phép giải mã đúng quyền. **Che dữ liệu** ẩn một phần giá trị hiển thị. Màn hình đã che số chưa chứng minh dữ liệu lưu trữ đã được mã hóa.
- **Băm mật khẩu** tạo giá trị đối chiếu một chiều. **Salt** là giá trị ngẫu nhiên riêng cho mỗi bản ghi đối chiếu. **CCCD** là căn cước công dân.

## A2-Q05 — Đăng nhập và xác thực

- **Xác thực** kiểm tra danh tính. **Phân quyền** xác định thao tác được phép. **Đăng nhập một lần (SSO)** dùng lại kết quả xác thực giữa ứng dụng được phép, từng ứng dụng vẫn kiểm tra quyền.
- **Đổi người thao tác** thay người vận hành. **Phê duyệt giao dịch** chỉ duyệt yêu cầu cụ thể, không chuyển vai trò của người duyệt.
- **Chế độ giới hạn** chỉ mở các chức năng đã chỉ định sau khi nhân viên xác thực.

## A2-Q06 — Mật khẩu, PIN và MFA

- **Mật khẩu** thuộc tài khoản Platform. **PIN cá nhân** thuộc phạm vi một doanh nghiệp. Mã nhân viên giúp xác định người dùng.
- **MFA** kết hợp các loại yếu tố độc lập. Mật khẩu và PIN đều là điều người dùng biết. **Xác thực tăng cường (step-up)** nâng mức xác thực khi phiên hiện tại chưa đủ điều kiện.
- **TOTP** là mật khẩu dùng một lần theo thời gian. **Passkey** sử dụng thông tin xác thực bằng khóa mật mã. Khi đánh giá MFA cần xét việc xác minh người dùng. **Mã khôi phục** giúp lấy lại quyền truy cập một lần.

## Ưu tiên phát hành

**V1** cần để vận hành thực tế. **Enhance** là phần có thể xem xét sau. **Đã loại** nằm ngoài sản phẩm. Mục hỗn hợp ghi phần V1 trước.

## A2-Q07 — Phiên trực tuyến

**Phiên** biểu thị một lần đăng nhập đã xác thực. **Quyền tại doanh nghiệp** phụ thuộc phân quyền còn hiệu lực. **Hạn không hoạt động** tính từ thao tác gần nhất. **Hạn tối đa** giới hạn tổng thời gian phiên. **Thu hồi** chấm dứt quyền trước hạn.

**Ngữ cảnh doanh nghiệp** xác định doanh nghiệp đang chọn trên các tab cùng phiên. **Đăng xuất mọi nơi** kết thúc mọi phiên của tài khoản. **Thu hồi theo phạm vi** gỡ quyền bị ảnh hưởng trên các phiên và giữ quyền độc lập. **Chưa rõ kết quả** nghĩa là mất phản hồi và cần kiểm tra máy chủ trước khi thử lại.

## A3-Q01 — Mô hình vai trò và phân quyền

**RBAC** nhóm quyền theo vai trò. **Vai trò hệ thống** do Platform định nghĩa. **Gán vai trò** liên kết thành viên với vai trò và phạm vi. **Chức danh** mô tả công việc và không tự cấp quyền. **Vai trò tùy chỉnh** do doanh nghiệp định nghĩa và thuộc Enhance.

## A3-Q02 — Danh sách vai trò mặc định

**Danh mục vai trò** liệt kê vai trò có sẵn. **Gán vai trò** áp dụng vai trò cho thành viên trong phạm vi cụ thể. **Ủy quyền** cho phép thực hiện thêm trách nhiệm xác định như mời nhân viên. Xem BR-487. **Tự phục vụ cá nhân** cho nhân viên đủ điều kiện truy cập thông tin của chính mình trong phạm vi cho phép mà không cấp quyền HR.

## A3-Q03 — Cấu trúc quyền và phạm vi dữ liệu

**Tài nguyên** là đối tượng của **hành động**. **Phạm vi** giới hạn bản ghi. **Quyền xem trường** giới hạn giá trị trong từng bản ghi. **Self** chỉ bao gồm dữ liệu của chính mình đủ điều kiện. **Ủy quyền** bổ sung thẩm quyền có sẵn cho đúng lần gán và phạm vi đó.

## A3-Q04 · A3-Q05

**Thu hồi** kết thúc một nguồn quyền. **Đình chỉ** tạm chặn mọi nguồn đúng đối tượng bị đình chỉ. **Quyền thực tế** là phần còn lại sau khi xét nguồn và giới hạn. **Tự gán** là nhận vai trò cho chính mình. **Tự ủy quyền** là tự thêm thẩm quyền được ủy quyền và bị cấm. **Duyệt độc lập** cần người khác đủ điều kiện. **Ma trận mặc định** mô tả từng vai trò trước khi kết hợp phân công. **Trạng thái phục vụ tại chi nhánh** điều khiển bán tại quán độc lập với định nghĩa sản phẩm chung.

## A3-Q06 — Truy cập dữ liệu nhạy cảm

**Mức dữ liệu** L1–L4 xếp thông tin thành công khai, nội bộ, bảo mật hoặc hạn chế đặc biệt. **Che** chỉ hiện một phần giá trị. **Ẩn** không trả về giá trị. **Mã hóa** bảo vệ dữ liệu lưu trữ và không quyết định ai được xem. **Xác thực tăng cường** yêu cầu xác minh mạnh hơn hoặc mới hơn trước một thao tác. **Khoảng hiệu lực xác thực tăng cường** là thời gian giới hạn được dùng lại kết quả trong cùng ngữ cảnh. Xác minh chứng minh danh tính, không cấp quyền và không thay **duyệt độc lập**. **Quyền nhạy cảm** là quyền nằm trong danh mục tại BR-508. Vai trò là nhạy cảm khi lần gán có quyền như vậy.

## A3-R01–R05 — Quyết định từ rà soát

**Tùy chọn duyệt** là quyền duyệt hoặc xem giá vốn có sẵn, gắn với một lần gán vai trò. **Ủy quyền** theo BR-487 chỉ gồm mời nhân viên, tạo chi nhánh và quản lý địa điểm, không bao giờ được tự cấp. **Tự xác nhận** cho người duyệt duy nhất đủ điều kiện hoàn tất giao dịch của mình và luôn ghi rõ chưa được duyệt độc lập. Khác với **duyệt độc lập** cần một người khác.

## A4-Q01 — Sở hữu dữ liệu

**Sở hữu dữ liệu** cho biết dữ liệu thuộc doanh nghiệp nào. **Đơn vị quản lý** là doanh nghiệp, thương hiệu, chi nhánh hoặc kho duy nhất chịu trách nhiệm với bản ghi. **Đơn vị tham gia** cùng dùng một chứng từ nhưng không quản lý chứng từ đó. **Quyền truy cập** cho biết ai được xem hoặc sửa. **Danh mục dùng chung** chứa nguyên liệu, đơn vị tính và nhà cung cấp cho cả doanh nghiệp. **Đầu mối chủ sở hữu đã xác minh** chỉ dùng để liên hệ, khôi phục và xác nhận bản xuất toàn bộ hoặc việc đóng doanh nghiệp. Đầu mối này không có quyền truy cập (BR-464, BR-526, BR-538, BR-599).

## A4-Q02 — Chia sẻ trong doanh nghiệp

**Danh bạ chi nhánh** liệt kê thông tin cơ bản của quán, không có nhân viên hoặc kết quả kinh doanh. **Dấu hiệu còn hàng** chỉ cho biết còn hoặc hết và không cam kết số lượng. Khác với **trạng thái phục vụ tại chi nhánh** dùng để bật hoặc dừng bán món. **Dấu hiệu phân công khác** cho biết nhân viên còn phân công khác trong cùng doanh nghiệp mà không nêu nơi nào. **Liên hệ trên đơn** là thông tin khách ghi cho một đơn, không phải **hồ sơ khách hàng**. **Đơn vị tính gốc** là đơn vị dùng để lưu tồn của nguyên liệu.

## A4-Q03 — Nền tảng truy cập

**Quyền hỗ trợ** là quyền chỉ xem do doanh nghiệp cấp cho một nhân viên hỗ trợ cụ thể trong thời gian giới hạn. **Truy cập khẩn cấp** mở khi chưa có đồng ý, cần hai người của nền tảng duyệt và luôn báo cho doanh nghiệp. **Bản xuất đối soát** gồm chứng từ tài chính được phép trong một phạm vi (BR-506). **Bản xuất toàn bộ** gồm dữ liệu cả doanh nghiệp và cần xác nhận theo BR-538.

## A5-Q01 — Kế thừa

**Giá trị chung** được đặt ở cấp trên và các cấp dưới dùng theo. **Giá trị riêng** thay thế giá trị chung tại một cấp và được giữ khi giá trị chung thay đổi. **Dùng theo** nghĩa là thay đổi sau này của giá trị chung tự áp dụng. **Sao chép** chỉ lấy giá trị một lần và không theo thay đổi sau này. V1 dùng theo, không sao chép. **Không bán tại quán** nghĩa là Product Manager không chọn món cho chi nhánh đó. **Tạm dừng** nghĩa là Branch Manager tạm ngừng bán. **Đơn vị chính** là đơn vị có HR được sửa thông tin chung của nhân viên (BR-542). Khác với **đơn vị quản lý** của bản ghi, với hồ sơ nhân viên là doanh nghiệp.

## A5-Q02 — Thay đổi cấu hình

**Cấu hình** là giá trị điều khiển cách doanh nghiệp, thương hiệu hoặc chi nhánh vận hành. **Đề xuất** là thay đổi đang chờ duyệt và chưa có hiệu lực. **Giá đã ghi** là giá lưu trên món trong đơn tại lúc gọi. **Khôi phục** dùng lại giá trị cũ bằng một thay đổi mới. **Cấu hình bị khóa** không đổi được nữa.

## A5-Q03 · A5-R01 — Thiết lập và bán hàng V1

**Danh sách thiết lập** liệt kê dữ liệu bắt buộc và tùy chọn để mở quán. **Kích hoạt** là thao tác chủ động cho phép chi nhánh nháp vận hành. **Phục vụ** (Service Staff) ghi món, **Thu ngân** (Cashier) nhận tiền. Thu ngân cũng được ghi món (BR-565). **Xác nhận thanh toán thủ công** nghĩa là nhân viên xác nhận đã nhận tiền, hệ thống không đối chiếu với ngân hàng. **Đơn bán hàng** là đơn của khách, khác với **yêu cầu cấp hàng** hoặc **đơn mua hàng**.

## A6-Q01 — Luồng phục vụ

**Đơn đang mở** là đơn chưa trả tiền hoặc chưa hủy. **Gửi món** chuyển món vào **danh sách cần làm**, nơi hiện những món quán còn phải làm. **Bỏ món** diễn ra trước khi gửi. **Hủy món** diễn ra sau khi gửi và cần duyệt. **Hoàn tiền** là trả lại tiền đã nhận và là quyền nhạy cảm. **Danh sách bàn** ghi tên các bàn của quán và cho biết bàn trống hoặc đang dùng.

## A6-Q02 — Ca bán hàng

**Ca bán hàng** gồm các khoản thanh toán của một thu ngân với một ngăn tiền. Khác với **lịch làm việc** dùng để xếp giờ làm của nhân viên. **Tiền đầu ca** là tiền có sẵn trong ngăn kéo lúc mở ca. **Số phải có** được tính từ các khoản đã ghi. **Số đếm được** là tiền thu ngân đếm thực tế. **Chênh lệch** bằng số đếm được trừ số phải có. **Tiền ra vào ngăn kéo** là khai báo của ca, chưa phải **phiếu chi**.

## A6-Q03 — Trạng thái chi nhánh

**Tạm dừng** ở cấp chi nhánh nghĩa là cả quán tạm ngừng nhận đơn. Khác với tạm dừng một món (BR-502). **Đóng** nghĩa là ngoài giờ hoạt động hoặc đóng sớm. **Lưu trữ** nghĩa là chi nhánh đã ngừng kinh doanh và vẫn giữ lịch sử. **Đơn nhập bù** là đơn ghi giấy lúc mất mạng và nhập lại sau đó. Đây không phải **xử lý ngoại tuyến**, tức lưu đơn trên thiết bị, đã bị loại khỏi sản phẩm. **Tổng kết ngày** liệt kê kết quả và việc chưa xong, không khóa dữ liệu.

## A7-Q01 — Đóng đơn vị

**Tạm dừng dài ngày** giữ nguyên chi nhánh, nhân viên và tồn kho trong thời gian đóng cửa nhiều tuần hoặc nhiều tháng. **Lưu trữ** kết thúc kinh doanh tại chi nhánh hoặc thương hiệu và giữ lịch sử ở dạng chỉ xem. **Xóa** loại bỏ bản nháp chưa từng dùng. **Mở lại** đưa chi nhánh đã lưu trữ về bản nháp kèm lịch sử. Lưu trữ chi nhánh kết thúc quyền tại đó, không chấm dứt **quan hệ làm việc**.

## A7-Q02 — Tạm ngưng và đóng doanh nghiệp

**Tạm ngưng doanh nghiệp** giới hạn cả doanh nghiệp vì một trong các lý do tại BR-596 và gỡ được. **Chỉ xem** cho phép xem và xuất dữ liệu, không tạo đơn hoặc chứng từ mới. **Thời gian chờ** là 30 ngày từ khi yêu cầu đóng được xác nhận đến khi đóng hẳn. **Doanh nghiệp đã đóng** không còn người dùng nào có quyền truy cập. Tạm ngưng doanh nghiệp khác với **đình chỉ quyền của một người** (BR-495) và **tạm dừng chi nhánh** (BR-579).

## A7-Q03 — Hạn lưu và xóa

**Hạn lưu** cho biết một loại bản ghi được giữ bao lâu. **Xóa** loại bỏ dữ liệu. **Ẩn danh** giữ bản ghi và bỏ phần nhận diện được một người. **Lệnh giữ lại** ngừng xóa các bản ghi cụ thể vì tranh chấp hoặc yêu cầu hợp pháp. **Thời gian khóa** là 90 ngày sau khi đóng, khi không ai trong doanh nghiệp còn quyền truy cập. **Lưu trữ** chi nhánh giữ lại lịch sử, không phải là xóa.

## A8-Q01 — Nhật ký kiểm soát

**Nhật ký kiểm soát** ghi ai làm gì, khi nào, ở đâu và kết quả ra sao. **Lịch sử thay đổi** cho biết một bản ghi đã đổi thế nào và được giữ bằng thời hạn của bản ghi đó. **Cảnh báo** báo ngay cho người liên quan về một sự kiện. **Dòng đính chính** giải thích một dòng trước đó mà không sửa dòng đó. Nhật ký khác với **báo cáo** dùng để tổng hợp kết quả kinh doanh.

## A8-Q02 — Nhân sự nền tảng và tranh chấp

**Platform Admin** vận hành nền tảng, khác với **Organization Admin** quản trị một doanh nghiệp. **Hỗ trợ (Support)** giúp người dùng bằng quyền do doanh nghiệp cấp. **Người duyệt (Reviewer)** duyệt yêu cầu của người khác trong nền tảng. **Khôi phục doanh nghiệp** cấp quản trị viên mới cho doanh nghiệp (BR-622). **Khôi phục tài khoản** giúp một người đăng nhập lại (BR-626). **Khóa khi tranh chấp** chặn thao tác ảnh hưởng lớn, khác với **tạm ngưng doanh nghiệp** giới hạn kinh doanh hằng ngày (BR-597). **Sửa dữ liệu** khắc phục hỏng hóc do phần mềm gây ra.

## A8-Q03 — Sự cố và phục hồi

**Sự cố** là lỗi hoặc sự kiện bảo mật ngoài kế hoạch. **Bảo trì** có kế hoạch trước. **Mục tiêu mất dữ liệu** (RPO) là khoảng dữ liệu gần nhất dài nhất có thể bị mất. **Mục tiêu thời gian phục hồi** (RTO) là thời gian dài nhất trước khi bán hàng lại được. **Bản sao lưu** là bản riêng dùng để khôi phục dữ liệu. **Hệ thống dự phòng** chạy song song với hệ thống chính và thuộc Enhance. **Phục hồi dữ liệu** khác với **khôi phục doanh nghiệp** và **khôi phục tài khoản**, vốn liên quan đến quyền truy cập.

## A8-R03 · B1-Q01 — Đợt xây dựng và món

**Đợt xây dựng** sắp thứ tự công việc trong V1 (BR-636). **Enhance** là phần tùy chọn sau V1. **Món** là thứ khách gọi được. **Món chế biến** được làm khi khách gọi. **Hàng bán sẵn** được bán nguyên như khi nhập, ví dụ nước đóng chai. **Nguyên liệu** dùng để làm món và thuộc danh mục dùng chung (BR-523). **Danh mục** nhóm các món cho nhân viên và khách.

## B1-Q01 · B2-Q01 — Thông tin món và tùy chọn

**Ngừng kinh doanh** nghĩa là thương hiệu không còn bán món ở đâu. Khác với **không bán tại quán** và **tạm dừng**, vốn chỉ thuộc một chi nhánh. **Chưa khai báo** nghĩa là chưa ai ghi thông tin dị ứng, không có nghĩa là không có chất gây dị ứng. **Size** là phiên bản của món có giá riêng. **Tùy chọn** thay đổi cách làm món, ví dụ ít đá. **Nhóm tùy chọn** gom các tùy chọn liên quan. **Topping** là tùy chọn thường có tính thêm tiền. **Phụ thu** là số tiền một tùy chọn cộng thêm.

## B3-Q01 — Combo

**Combo** bán nhiều món cùng nhau với một giá. **Ô lựa chọn** là một vị trí trong combo, ví dụ đồ uống, kèm các món khách được chọn. **Thành phần** là món đã chọn cho một ô. **Phân bổ doanh thu** chia giá combo cho các thành phần để lập báo cáo và hoàn tiền. Combo khác với **nhóm tùy chọn** vốn chỉ thay đổi một món.

## B4-Q01 — Hiển thị thực đơn

**Thực đơn** là mọi thứ một thương hiệu bán, sắp theo danh mục. **Màn hình ghi đơn** dành cho nhân viên ghi món. **Trang menu cho khách** để khách đọc thực đơn, không nhận đơn. Khác với **khách tự đặt món** thuộc Enhance (BR-564). **Giờ bán món** giới hạn thời gian gọi được một món, khác với **giờ hoạt động** của chi nhánh. Phần này thuộc Enhance (BR-659).

## B5-Q01 — Giá bán

**Giá hiển thị** là giá khách thấy trên menu. **Giá đã ghi** được lưu trên đơn (BR-552). **Thời giá** thay đổi thường xuyên theo nguồn hàng, ví dụ hải sản. **Đổi giá hàng loạt** đề xuất giá mới cho nhiều món cùng lúc. **Giảm giá** làm giảm số tiền trên một đơn, không đổi giá món, và thuộc M13, M32.

## C1-Q01 — Đơn hàng

**Đơn đang soạn** chỉ có trên màn hình của người ghi. **Đơn đang mở** đã được gửi và chưa xong. **Đã đóng** nghĩa là đã trả tiền và hoàn tất. **Đã hủy** nghĩa là kết thúc mà không bán hàng. **Số đơn** ngắn, dùng để gọi khách. **Mã đơn** cố định và duy nhất. **Món tặng** được cho khách kèm lý do, có duyệt và vẫn ghi giá gốc. **Khách bỏ đi** là khách rời quán mà không trả tiền.

## C2-Q01 — Bàn và phục vụ

**Khu vực** nhóm các bàn, ví dụ tầng một hoặc sân vườn. **Thời gian chờ** tính từ lúc gửi món. **Đã mang ra** nghĩa là món đã đến tay khách, khác với **đã xong** nghĩa là đã làm xong. **Tạm tính** hiện tổng tiền hiện tại trước khi thanh toán. Đây không phải **biên nhận** chứng minh đã trả tiền, cũng không phải **hóa đơn** thuế.

## C3-Q01 — Đặt bàn và bán hàng đặc thù

**Đặt bàn** giữ một bàn cho thời điểm sau này. **Danh sách chờ** xếp hàng cho khách đã có mặt. **Đặt món trước** yêu cầu làm món cho giờ sau. **Màn hình gọi số** hiện số đơn cho khách đang chờ. **Tab tại bar** là đơn đang mở được trả tiền khi ra về. **Rượu khách gửi** thuộc về khách và để lại quán. Tất cả thuộc Enhance, trừ việc trả đơn đang mở khi ra về (BR-685–BR-689).

## D1-Q01 — Chế biến và in ấn

**Khu chế biến** là nơi làm món, ví dụ quầy pha chế hoặc bếp. **Trạm** trong màn hình bếp thuộc Enhance, có thêm điều phối và nhiều công đoạn. **Phiếu bếp** là tờ in cho bếp. **Biên nhận** chứng minh đơn đã trả tiền, không phải **hóa đơn** thuế (M21). **In lại** là in thêm bản của cùng một biên nhận.

## E1-Q01 — Thanh toán

**Phương thức thanh toán** là cách khách trả tiền, ví dụ tiền mặt hoặc chuyển khoản. **Trả kết hợp** dùng nhiều phương thức cho một đơn. **Tiền thối** là phần tiền mặt trả lại từ số khách đưa, khác với **hoàn tiền** là trả lại tiền của một lần bán. **Mã QR chuyển khoản** điền sẵn tài khoản, số tiền và mã đơn, không chứng minh tiền đã đến. **Cổng thanh toán** tự xác nhận thanh toán và thuộc Enhance (BR-564). **Tài khoản nhận tiền** là tài khoản ngân hàng khách chuyển đến. **Khoản chưa thu** là khoản đã xác nhận nhưng tiền không đến.

## E2-Q01 — Thuế và hóa đơn

**Hóa đơn điện tử** là hóa đơn thuế hợp pháp ở dạng điện tử. **Hóa đơn điện tử từ máy tính tiền** được tạo tại nơi bán và gửi dữ liệu đến cơ quan thuế. **Nhà cung cấp hóa đơn điện tử** là đơn vị phát hành và truyền hóa đơn. **Biên nhận** (BR-697) chỉ chứng minh đã trả tiền. **Hóa đơn điều chỉnh** sửa một hóa đơn trước đó. **Cấu hình thuế** nêu phương pháp và mức thuế của một chủ thể pháp lý từ một ngày nhất định.

## E3-Q01 — Thu chi

**Quỹ** là nơi giữ tiền, ví dụ két của quán hoặc tài khoản ngân hàng. **Ngăn tiền** thuộc một ca (BR-572), khác với **két của quán**. **Phiếu chi** ghi tiền đã chi. **Thu khác** là tiền nhận ngoài bán hàng, ví dụ bán phế liệu. **Chuyển quỹ** đưa tiền giữa các quỹ, không phải thu hoặc chi. **Bút toán đảo** hủy một chứng từ bằng bút toán ngược lại.

## E4-Q01 — Công nợ và đối soát

**Nợ nhà cung cấp** là tiền quán còn phải trả cho hàng hóa hoặc dịch vụ. **Trả nợ nhà cung cấp** thanh toán một phần hoặc toàn bộ một hay nhiều khoản nợ. **Đối chiếu ngân hàng** so các khoản chuyển đã ghi với sao kê. **Khoản kết toán** là số tiền ngân hàng hoặc ví trả về sau khi trừ **phí**. **Khóa sổ tháng** ngừng thay đổi chứng từ của tháng đó. Khác với **tổng kết ngày** (BR-585) vốn không khóa gì.

## F1-Q01 — Nguyên vật liệu

**Hàng tồn kho** gồm nguyên liệu, bao bì và vật tư, hàng bán sẵn. **Bán thành phẩm** được sơ chế trước, ví dụ trân châu đã nấu. **Đơn vị tính gốc** dùng để lưu tồn (BR-533). **Đơn vị mua** là cách nhà cung cấp bán, ví dụ thùng. **Quy đổi** cho biết một đơn vị mua có bao nhiêu đơn vị gốc. **Giá vốn bình quân** chia đều giá nhập cho mọi đơn vị trong kho. **Tồn tối thiểu** là mức mà dưới đó kho nên nhập thêm. **Mục tạm** là loại hàng Product Manager chưa xác nhận. **Tiền của khách cần trả lại** là phần khách chuyển thừa, không phải doanh thu.

## F2-Q01 — Công thức và trừ tồn

**Công thức** liệt kê các loại hàng và định lượng cho một đơn vị món. **Dòng công thức** là một loại hàng trong đó. **Trừ tồn** làm giảm số dư vì đã làm hoặc bán món. **Tồn lý thuyết** là kết quả của các biến động đã ghi, **tồn thực tế** có được khi kiểm đếm. **Tồn âm** nghĩa là số ghi nhận nhỏ hơn 0. **Giá vốn dự kiến** là giá vốn của công thức theo giá bình quân hiện tại, chưa gồm lương và mặt bằng. **Hao hụt** là hàng đã dùng hoặc hỏng mà không bán được.

## F3-Q01 — Nhập mua và cấp hàng

**Phiếu nhập hàng** ghi những gì nhà cung cấp đã giao. **Đơn đặt mua** là yêu cầu gửi nhà cung cấp trước khi giao. **Yêu cầu cấp hàng** xin hàng từ kho khác trong cùng doanh nghiệp. **Điều chuyển** đưa hàng giữa hai kho và không phải nhập mua. **Đang chuyển** là đã gửi nhưng chưa nhận. **Trả hàng nhà cung cấp** là gửi hàng lại cho nhà cung cấp. **Giá vốn tạm tính** là giá vốn gần nhất đã biết, dùng đến khi có giá trên hóa đơn.

## F4-Q01 — Kiểm kê và hao hụt

**Kiểm kê** so hàng trên kệ với số ghi nhận. **Kiểm toàn bộ** gồm mọi loại hàng trong kho, **kiểm một phần** gồm các loại hàng được chọn. **Chênh lệch kho** là số đếm được trừ số ghi nhận. **Điều chỉnh tồn** đưa số ghi nhận về số đếm được. **Hao hụt đã ghi** có lý do rõ ràng, **chênh lệch chưa rõ nguyên nhân** thì không. Hàng **tính theo kiểm kê** không có công thức, mức dùng bình thường được biết khi kiểm.

## G1-Q01 — Khách hàng và khuyến mãi

**Hồ sơ khách hàng** nối nhiều đơn với một người, khác với thông tin liên hệ giữ trên một đơn (BR-532). **Điểm** là quyền lợi khách tích lũy và đổi. **Khuyến mãi** là mức giảm được duyệt trước, còn **giảm giá** tại BR-675 được duyệt cho từng đơn. **Voucher** là mã để nhận khuyến mãi. **Tiền trả trước** là tiền khách đã trả để dùng sau, chưa phải doanh thu. **Đồng ý nhận tin** là sự cho phép riêng để gửi ưu đãi. **Tồn đầu kỳ** (BR-760) là số hàng đếm được lần đầu của một kho.

## H1-Q01 — Kênh bán hàng số

**Kênh bán** là nơi phát sinh đơn, ví dụ nhân viên tại quán hoặc nền tảng giao hàng. **Nền tảng giao hàng** là ứng dụng của công ty khác nhận đơn và thu tiền của khách, ví dụ GrabFood. **Đặt món bằng QR** cho khách gửi đơn từ điện thoại, còn trang menu cho khách (BR-662) chỉ để xem. **Phí nền tảng** là phần nền tảng giao hàng giữ lại. **Chênh lệch giá trên nền tảng** là tổng tiền trên nền tảng trừ giá tại quán.

## I1-Q01 — Nhân sự và vận hành chuỗi

**Lịch làm việc** cho biết giờ dự kiến. **Chấm công** ghi giờ làm thực tế. **Ca bán hàng** theo dõi tiền của một thu ngân (BR-572). **Tính lương** xác định tiền trả cho từng người. **Danh sách việc cần xử lý** chỉ hiện việc người dùng có quyền xử lý tại các chi nhánh được phép (BR-779).

## J1-Q01 — Báo cáo vận hành

**Tiền bán sau giảm giá** là tổng tiền khách đã trả cho các đơn, trước khi trừ hoàn tiền. **Tiền bán sau hoàn** trừ các khoản hoàn ghi nhận trong ngày (BR-784). **Khoản chưa thu được** đã được xác nhận thanh toán nhưng tiền không về (BR-705). Khoản này vẫn nằm trong tiền bán và được hiện riêng. **Tiền thực nhận khi đối soát** là số nền tảng hoặc ngân hàng chuyển sau khi trừ phí, không phải tiền bán. **Chi phí đã duyệt** hiện bên cạnh tiền bán không cho ra **lợi nhuận** (BR-788).

## J2-Q01 — Thông báo, tích hợp và thiết bị

**Thông báo** cho một người biết có việc cần xử lý tại chi nhánh (BR-790), khác với **cảnh báo** bảo mật (BR-619). **Danh sách việc cần xử lý** (BR-779) gom việc đang mở của các chi nhánh, còn thông báo cho biết từng việc vừa xảy ra. **Tích hợp** là trao đổi dữ liệu với hệ thống của công ty khác. **API công khai** cho phần mềm khác đọc hoặc ghi dữ liệu, và **webhook** gửi dữ liệu đến phần mềm khác khi có sự kiện. V1 không có cả hai (BR-792).

## J3-Q01 — Gói dịch vụ và phí

**Gói dịch vụ** cho biết doanh nghiệp được dùng chức năng nào. V1 có một gói (BR-795). **Phí dịch vụ** là tiền doanh nghiệp trả cho đơn vị vận hành nền tảng theo mỗi chi nhánh được tính (BR-794). Khoản này khác với **phí nền tảng** mà nền tảng giao hàng giữ lại (BR-770). **Dùng thử** là 30 ngày đầu không mất phí (BR-796). **Thỏa thuận dịch vụ** là hợp đồng làm căn cứ bắt đầu thu phí. **Chi nhánh được tính phí** là chi nhánh đang hoạt động vào ngày đầu tháng, kể cả khi tạm dừng (BR-798).

## T1-Q01 — Thuật ngữ kỹ thuật

**Monolith chia module** là một chương trình được chia thành các phần có ranh giới rõ. **Microservices** là nhiều chương trình nhỏ trao đổi qua mạng. **Module** trong mã nguồn đi theo mảng nghiệp vụ, không trùng với module trong danh mục như M20. **Phân quyền theo dòng** giúp chính cơ sở dữ liệu từ chối các dòng của doanh nghiệp khác. **Bài thử tải** đo hệ thống bằng người dùng giả lập.

## SRS — Tài liệu yêu cầu

**BRD** chứa các quy tắc nghiệp vụ. **SRS** mô tả từng chức năng hoạt động thế nào với người dùng. **Bảng đối chiếu yêu cầu** gắn mỗi quy tắc V1 với phần xây và kiểm thử nó. Quy tắc **hỗn hợp** có cả phần V1 và phần Enhance.

## TDD — Thuật ngữ kiểm thử

**TDD** (phát triển dẫn dắt bằng kiểm thử) là viết kiểm thử thất bại trước, rồi viết ít mã nhất để đạt, sau đó làm gọn mã. **Test case** mô tả một tình huống và kết quả mong đợi. **Kiểm thử** là chương trình kiểm tra tình huống đó. **Tình huống nghiệm thu** trong BRD cho thấy ý định của quy tắc, và một hoặc nhiều test case làm rõ chính xác.
