# Rà soát A.1 · Cấu trúc doanh nghiệp và quyền sở hữu

> [Phạm vi phát hành](release-scope.md) · Loại bỏ POS và xử lý ngoại tuyến. Thao tác nghiệp vụ cần kết nối mạng. Đã chốt ưu tiên đến A2-Q07. Enhance chỉ xem xét khi cần. Mục đã loại chỉ giữ để tra cứu lịch sử.

[Quyết định nghiệp vụ](modules/A-organization-management/01-business-structure.md) · [BRD](BRD.md) · [Lộ trình đọc](README.md)

Cả 12 chủ đề đã có quyết định. Đã đối chiếu 243 mã yêu cầu. Chưa thấy căn cứ phải đảo ngược quyết định đã chốt. Các tình huống mở dưới đây là đề xuất thảo luận, chưa phải yêu cầu bổ sung.

## Phạm vi rà soát

| Chủ đề | Yêu cầu | Số lượng | Ưu tiên |
|---|---|---:|---|
| A1-Q01 | BR-01–BR-03 | 3 | **V1** |
| A1-Q02 | BR-04–BR-07 | 4 | **V1** |
| A1-Q03 | BR-08–BR-14 | 7 | **V1 + Enhance** |
| A1-Q04 | BR-15–BR-26 | 12 | **V1 + Enhance** |
| A1-Q05 | BR-27–BR-44 | 18 | **V1 + Enhance** |
| A1-Q06 | BR-45–BR-58 | 14 | **V1 + Enhance** |
| A1-Q07 | BR-59–BR-88 | 30 | **V1 + Enhance** |
| A1-Q08 | BR-89–BR-110 | 22 | **Enhance** |
| A1-Q09 | BR-111–BR-143 | 33 | **Enhance** |
| A1-Q10 | BR-144–BR-173 | 30 | **Enhance** |
| A1-Q11 | BR-174–BR-207 | 34 | **Enhance** |
| A1-Q12 | BR-208–BR-243 | 36 | **Enhance** |

## 1. Ưu tiên khi thảo luận định danh và phân quyền

### R01 · A.2 · Tài khoản đã tồn tại (BR-01, BR-02, BR-226)

**Đã chốt liên kết, lời mời và tư cách tham gia.** [A2-Q01.14–21, A2-Q03–04](modules/A-organization-management/02-users-and-identity.md) (BR-257–BR-264, BR-310–BR-377). Xem phần khôi phục trong [rà soát A.2](A2-review.md) và tình huống gốc bên dưới.

B thêm Hà khi Hà đã làm ở A. Quy tắc tạo tài khoản qua quản trị viên và dùng chung một đăng nhập chưa xác định cách đối chiếu danh tính. Đề xuất B tạo hồ sơ làm việc, Hà xác nhận liên kết bằng tài khoản hiện có và B không thấy thông tin về A. Thử trường hợp nhập nhầm số, số đã đổi chủ và lời mời bị từ chối.

### R02 · A.2/A.3 · Quản trị viên cuối cùng (BR-02, BR-10, BR-164, BR-185, BR-198)

Đổi chủ nhưng doanh nghiệp vẫn tồn tại. Ai thay quản trị viên duy nhất nếu người đó rời đi hoặc mất quyền truy cập? Góp vốn không tự cấp quyền quản trị. Đề xuất xác minh người kế nhiệm hoặc dùng quy trình khôi phục có lưu vết trước khi gỡ quản trị viên cuối cùng. Kiểm tra chủ cũ không giữ quyền đã hết căn cứ.

### R03 · A.3/A.4 · Đình chỉ khẩn cấp (BR-234–BR-237, BR-239, BR-242)

F01 và S01 cùng cho phép xem một báo cáo. Thu hồi riêng F01 vẫn còn S01. Đình chỉ khẩn cấp áp dụng cho F01 hay mọi đường truy cập báo cáo? Đề xuất ghi rõ đối tượng bị đình chỉ. Thử cả hai tình huống với tác vụ xuất theo lịch và phiên đang mở.

## 2. Cần chốt trước khi triển khai nghiệp vụ liên quan

### R04 · A.5 · Chủ thể pháp lý khi nhượng quyền (BR-08–BR-12, BR-16, BR-120, BR-124)

A sở hữu thương hiệu, B vận hành CN03. Nếu chi nhánh không ghi đè, mặc định thương hiệu có thể chọn nhầm chủ thể của A. Đề xuất giới hạn mặc định trong các chủ thể hợp lệ của bên vận hành. Nếu thiếu thì chỉ chặn nghiệp vụ cần chủ thể. Thử đổi theo lịch và tra hóa đơn cũ.

### R05 · A.6/C/E · Đơn tách nơi thực hiện và bàn giao (BR-37, BR-39, BR-57, BR-186, BR-193, BR-199)

CN03 thu tiền trước bàn giao. CN04 giao sau nửa đêm vì một địa điểm đóng cửa. Ngày kinh doanh nào được dùng và ai hoàn tiền? Đề xuất giữ bên bán và tham chiếu thanh toán gốc, ghi nơi thực hiện thực tế và xác nhận trách nhiệm hoàn tiền trước bàn giao. Thử hoàn một phần sau khi chốt kỳ bán.

### R06 · F · Xung đột nguồn xuất (BR-71–BR-73, BR-101, BR-103)

Bột chỉ ở W01, bơ chỉ ở W02. Mỗi món bán cần một kho, lệnh sản xuất có thể dùng nhiều kho. Cần chọn điều chuyển, gợi ý kho đủ điều kiện khác hay dừng bán. Thử món có một nguyên liệu được âm kho và một nguyên liệu bị cấm âm.

### R07 · F/M29 · Nguyên liệu nhận gia công (BR-67, BR-135, BR-219, BR-221, BR-223–BR-225)

B gửi A 20 kg. A dùng 17 kg, hao hụt 1 kg và trả 2 kg. Cần chốt bên ghi nhận giữ hộ, tiêu hao và hao hụt. Đề xuất liên kết từng biến động với chủ hàng và lô. Kiểm tra 20 kg không cùng lúc là tồn khả dụng của hai bên.

### R08 · M44/A.4 · Quyền phụ thuộc (BR-116, BR-141–BR-143, BR-217, BR-236, BR-240–BR-241)

A cho B cấp menu cho C. Khi B bị đình chỉ, cần chốt lúc C ngừng đồng bộ và có thể dùng bản cũ cho đơn trả trước hay không. Thử kích hoạt lại khi thỏa thuận gốc đã hết hạn. Nền tảng không thể bảo đảm xóa tệp đã tải ra ngoài.

### R09 · Tài chính · Thay đổi đồng thời (BR-151, BR-163, BR-171, BR-179, BR-184, BR-204–BR-206)

Lan giữ 25 trong 35 điểm phần trăm để chuyển. Một thay đổi vốn theo lịch làm phần của Lan còn 20 trước khi thực hiện. Kiểm tra lại phát hiện thiếu nhưng chưa rõ bước tiếp. Đề xuất tạm dừng để điều chỉnh và duyệt lại. Kiểm tra không tự chuyển một phần và không sửa kỳ đã chốt.

## 3. Phân biệt các quy tắc dễ nhầm

- BR-16 đã được A1-Q09.1 thay đổi. Chủ sở hữu duy nhất có thể cho phép dùng có giới hạn. Đáp án độc quyền sử dụng cũ chỉ còn giá trị lịch sử.

- BR-41 đổi thương hiệu trong một doanh nghiệp. BR-186 tạo hồ sơ kế nhiệm khi chuyển hoạt động sang doanh nghiệp khác.

- BR-47 và BR-62 cho dùng chung hồ sơ trong một doanh nghiệp. BR-219 cho dùng cùng cơ sở giữa nhiều doanh nghiệp với số dư riêng. BR-223 cho đặt hàng mà không chuyển quyền điều hành bếp.
