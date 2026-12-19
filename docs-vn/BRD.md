# F&B PRO — Tài liệu yêu cầu nghiệp vụ (BRD)
**Bản nháp 0.1.** [Sơ đồ đọc tài liệu](README.md) · [Biên bản quyết định](modules/A-organization-management/01-business-structure.md)

## 1. Nhu cầu kinh doanh
Quán độc lập, chuỗi và đơn vị nhượng quyền cần quản lý nhiều thương hiệu trên cùng nền tảng. Một người có thể quản lý quán này và làm việc cho quán khác. Quyền truy cập phải phù hợp với doanh nghiệp đang thao tác. Doanh nghiệp cần tự tạo tài khoản nhân viên mà không phải nhờ đội vận hành nền tảng.

## 2. Phạm vi và các bên liên quan
[Phạm vi PRO](product-scope.md) đề xuất 8 giao diện và [50 module](modules/README.md). Chỉ các quyết định ở mục 3 đã được xác nhận trong BRD này. Giá và phân gói sẽ được xem xét sau.
- A–B. Quản trị viên nền tảng và doanh nghiệp thiết lập tổ chức, quyền truy cập, sản phẩm và thực đơn.
- C–E. Khách, phục vụ, thu ngân, bếp và kế toán theo dõi đơn từ lúc gọi món đến chế biến, thanh toán và đối soát.
- F. Bộ phận mua hàng, kho và sản xuất theo dõi nguồn cung, công thức, tồn kho và hao hụt.
- G–H. Khách và đội marketing sử dụng chương trình thành viên, đặt món QR và cửa hàng số mang nhận diện riêng.
- I–J. Chủ doanh nghiệp, quản lý và đội vận hành nền tảng theo dõi nhân sự, chi nhánh, báo cáo, tích hợp và thiết bị.

## 3. Yêu cầu đã chốt và tình huống nghiệm thu đề xuất
Các tình huống minh họa kết quả mong đợi. Chưa có kiểm thử trên phần mềm.

### BR-01 · A1-Q01.1
Một tài khoản có thể sở hữu và tham gia nhiều doanh nghiệp độc lập. Kiểm tra Nam dùng cùng tài khoản cho Mây Coffee và Bếp Nhà mà không cần tài khoản thứ hai.

### BR-02 · A1-Q01.2
Người dùng phía doanh nghiệp không tự đăng ký. Platform Admin chỉ tạo tài khoản quản trị viên doanh nghiệp. Quản trị viên doanh nghiệp tạo tài khoản nhân viên trong doanh nghiệp mình.
Kiểm tra Platform Admin tạo được quản trị viên Mây Coffee nhưng không thể trực tiếp tạo thu ngân. Quản trị viên này tạo được thu ngân tại Mây Coffee và không thể tạo tại Bếp Nhà nếu chưa được cấp quyền riêng.

### BR-03 · A1-Q01.3
Vai trò độc lập theo doanh nghiệp. Kiểm tra Nam là chủ Mây Coffee và thu ngân tại Lá Tea chỉ có quyền thu ngân khi làm việc tại Lá Tea.

### BR-04 · A1-Q02.1
Tenant và Organization tương ứng một-một. Kiểm tra doanh nghiệp độc lập thứ hai có Tenant riêng dù cùng quản trị viên.

### BR-05 · A1-Q02.2
Hỗ trợ cá nhân, hộ kinh doanh, công ty và các tổ chức kinh doanh khác. Kiểm tra khi tạo Organization cho hộ kinh doanh, hệ thống không bắt buộc chọn loại hình công ty.

### BR-06 · A1-Q02.3
Platform Admin chọn tạo Organization trống hoặc thiết lập sẵn thương hiệu và chi nhánh đầu tiên. Kiểm tra cách thứ nhất không tạo thương hiệu hay chi nhánh, cách thứ hai tạo một thương hiệu có một chi nhánh.

### BR-07 · A1-Q02.4
Chia sẻ giữa các doanh nghiệp cần cấp quyền rõ ràng. Kiểm tra nhân viên Mây Coffee không thể xem doanh thu Bếp Nhà chỉ vì hai quán có chung chủ.

## 4. Vấn đề còn mở và rủi ro
- A1-Q03. Doanh nghiệp liên hệ thế nào với chủ thể pháp lý và đơn vị xuất hóa đơn? Loại hình kinh doanh chưa đủ để xác định quan hệ này.
- A.3. Cần xác định Organization Admin và Owner có trùng nhau không và ai được cấp quyền sở hữu. Đồng nhất hai vai trò quá sớm có thể cấp thừa quyền.
- A1-Q12. Cần xác định ai được duyệt chia sẻ, phạm vi dữ liệu và cách thu hồi quyền. Trong lúc chưa chốt, dữ liệu vẫn tách biệt.
