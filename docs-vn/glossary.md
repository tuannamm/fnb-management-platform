# Bảng thuật ngữ F&B PRO

Đây là thuật ngữ dùng trong sản phẩm. Xem [A.1](modules/A-organization-management/01-business-structure.md) để tra quyết định và [BRD](BRD.md) để tra yêu cầu. Ví dụ chỉ dùng để phân biệt khái niệm. Các quan hệ còn mở sẽ được thảo luận sau.

## Cấu trúc kinh doanh
- **Platform (nền tảng)** là toàn bộ hệ thống phục vụ các Tenant.
- **Tenant (không gian dữ liệu)** xác định phạm vi cô lập dữ liệu. Mỗi Tenant tương ứng một Organization và ngược lại (A1-Q02.1).
- **Organization (doanh nghiệp hoặc tổ chức kinh doanh)** là đơn vị được quản trị trong phạm vi đó. Một Organization có thể quản lý nhiều Legal Entity.
- **Legal Entity (chủ thể kinh doanh)** là bên đứng tên giao dịch. Trong sản phẩm, thuật ngữ này bao gồm cả cá nhân và hộ kinh doanh, không mặc định mọi chủ thể đều có tư cách pháp nhân.
- **Brand (thương hiệu)** là tên và hình ảnh khách hàng nhận biết. Quan hệ với Organization sẽ được bàn tại A1-Q04.
- **Branch (chi nhánh)** là đơn vị vận hành. **Location (địa điểm)** là nơi chốn vật lý. Quan hệ giữa hai khái niệm còn mở đến A1-Q06.

Ví dụ, ABC quản lý thương hiệu Mây Coffee. Chi nhánh Quận 1 dùng chủ thể A, chi nhánh Quận 3 dùng chủ thể B. Chỉ biết thương hiệu sẽ chưa xác định được bên đứng tên giao dịch.

## Người dùng và quyền
- **User (người dùng)** là danh tính cá nhân trên hệ thống. **Membership** trong nhóm A là quan hệ tham gia doanh nghiệp. Thành viên chương trình khách hàng thân thiết thuộc M31.
- **Platform Admin (quản trị viên nền tảng)** tạo doanh nghiệp và tài khoản Organization Admin. **Organization Admin (quản trị viên doanh nghiệp)** tạo tài khoản nhân viên và là vai trò duy nhất quản lý hồ sơ chủ thể trong doanh nghiệp.
- **Owner (chủ sở hữu)** thể hiện quan hệ sở hữu. Việc chủ sở hữu có đồng thời được cấp vai trò Organization Admin hay không còn mở đến A.3.

## Cấu hình và quyết định
- **Default (mặc định)** là giá trị ban đầu. **Inheritance (kế thừa)** là dùng giá trị từ cấp trên. **Override (ghi đè)** là đặt giá trị riêng theo quyền. Khi chọn chủ thể chính, ưu tiên chi nhánh, rồi thương hiệu, rồi doanh nghiệp.
- **Approval (phê duyệt)** cho phép thay đổi. **Effective time (thời điểm hiệu lực)** xác định lúc thay đổi đã duyệt bắt đầu áp dụng. Giao dịch trước đó giữ nguyên chủ thể.
- **BRD** là tài liệu yêu cầu nghiệp vụ. **BR-08** là mã yêu cầu, **A1-Q03.1** là mã câu hỏi nguồn của yêu cầu đó, còn **M01** là mã module.
