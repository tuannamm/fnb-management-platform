# 03-pro — PRO scope, 50 modules and service flows

[Contents](README.md) · [02-saas](02-saas.md) · [04-roadmap](04-roadmap.md)

Historical record for human readers. All dialogue is preserved in the original Vietnamese, including earlier proposals that may have changed. See the [current BRD](../../BRD.md) and [decision record](../../modules/A-organization-management/01-business-structure.md) before reusing a rule.

---

## 05 · User

chúng ta khoan nãy quan tâm đến cách kinh doanh và lợi nhuận từ app

hiện tại chúng ta cần vạch rõ các chức năng cần có trong hệ thống trong phiên bản PRO đầy đủ nhất, sau đó khi đã hoàn thành toàn bộ chức năng thì chúng ta sẽ tiến hành đến phân loại chức năng theo gói sau

---

## 06 · Assistant

Chúng ta sẽ thống nhất cách tiếp cận **Product-first, định nghĩa toàn bộ chức năng của phiên bản PRO trước, phân loại gói dịch vụ sau**.

Ở giai đoạn này, PRO được hiểu là phiên bản có đầy đủ năng lực của hệ thống. Chúng ta chưa đặt giới hạn về tính năng theo gói, số lượng chi nhánh, nhân viên hay đơn hàng.

Tôi đề xuất xây dựng một **Master Feature Map** (bản đồ chức năng tổng thể) trước khi đi vào đặc tả nghiệp vụ từng module.

# 1. Tổng quan hệ sinh thái sản phẩm

Tôi hình dung hệ thống gồm 8 ứng dụng phục vụ các nhóm người dùng khác nhau.

| ID | Ứng dụng | Đối tượng sử dụng |
|---|---|---|
| APP-01 | Platform Admin | Đội ngũ vận hành nền tảng của chúng ta |
| APP-02 | Management Portal | Chủ doanh nghiệp, quản lý, kế toán |
| APP-03 | POS | Thu ngân, nhân viên bán hàng |
| APP-04 | Staff App | Nhân viên phục vụ |
| APP-05 | Kitchen Display System | Bếp, quầy pha chế |
| APP-06 | Customer Web/App | Khách hàng của quán |
| APP-07 | Owner App | Chủ quán theo dõi kinh doanh từ xa |
| APP-08 | Queue Display | Màn hình hiển thị đơn hàng và số thứ tự |

Đây là phân chia theo trải nghiệm sử dụng. Chúng ta có thể quyết định sau về việc gộp các ứng dụng khi triển khai kỹ thuật.

# 2. Các mô hình kinh doanh cần hỗ trợ

Chúng ta cần thiết kế hệ thống đủ linh hoạt để một thương hiệu có thể sử dụng đồng thời nhiều mô hình.

| Mô hình | Nghiệp vụ cần hỗ trợ |
|---|---|
| Dine-in | Phục vụ tại bàn |
| Takeaway | Mua mang đi |
| Delivery | Giao hàng |
| Self-service | Khách tự đặt món |
| Counter service | Đặt món tại quầy |
| Table service | Nhân viên nhận món tại bàn |
| Buffet | Tính tiền theo người, thời gian |
| Food court | Nhiều quầy bán hàng |
| Cloud kitchen | Bếp phục vụ đơn online |
| Coffee & Tea | Size, topping, tùy chỉnh công thức |
| Bar & Pub | Mở tab, thanh toán cuối buổi |
| Bakery | Quản lý sản xuất, hạn sử dụng |
| Franchise | Quản lý nhượng quyền |
| Central Kitchen | Bếp trung tâm cung ứng cho chi nhánh |

Ví dụ, một quán cà phê có thể vừa bán tại quầy, vừa phục vụ tại bàn, vừa nhận đơn online và bán bánh sản xuất trong ngày.

# 3. Master Feature Map — PRO Edition

Tôi chia toàn bộ hệ thống thành **10 nhóm nghiệp vụ với 50 module** để chúng ta quản lý phạm vi và lần lượt brainstorm chi tiết.

---

# NHÓM A — Tổ chức và quản trị hệ thống

## M01. Quản lý doanh nghiệp

- Quản lý thông tin doanh nghiệp.
- Quản lý nhiều thương hiệu.
- Quản lý thông tin pháp nhân.
- Quản lý thông tin xuất hóa đơn.
- Quản lý cơ cấu tổ chức.
- Quản lý tài khoản chủ sở hữu.
- Chuyển quyền sở hữu doanh nghiệp.

## M02. Quản lý thương hiệu

- Tên thương hiệu, logo, slogan.
- Màu sắc và nhận diện thương hiệu.
- Thông tin liên hệ, mạng xã hội.
- Chính sách thương hiệu.
- Menu dùng chung.
- Cấu hình vận hành mặc định.
- Chính sách thành viên dùng chung.

## M03. Quản lý chi nhánh

- Tạo và quản lý chi nhánh.
- Giờ mở cửa, đóng cửa.
- Lịch nghỉ và ngày lễ.
- Khu vực phục vụ.
- Thiết lập múi giờ, tiền tệ.
- Cấu hình riêng từng chi nhánh.
- Kế thừa cấu hình từ thương hiệu.
- Tạm ngưng nhận đơn.
- Tạm ngưng hoạt động.
- Quản lý chi nhánh nhượng quyền.

## M04. Tài khoản và phân quyền

- Đăng nhập, đăng xuất.
- Xác thực hai lớp.
- Đăng nhập nhân viên bằng PIN.
- Quản lý vai trò.
- Tạo vai trò tùy chỉnh.
- Phân quyền theo chức năng và thao tác.
- Phân quyền theo thương hiệu, chi nhánh.
- Phân quyền xem dữ liệu tài chính.
- Quản lý thiết bị và phiên đăng nhập.
- Phê duyệt thao tác nhạy cảm.

## M05. Nhật ký và kiểm soát hoạt động

- Lịch sử đăng nhập.
- Nhật ký thay đổi dữ liệu.
- Lịch sử sửa giá.
- Lịch sử hủy món, hủy đơn.
- Lịch sử hoàn tiền.
- Lịch sử thao tác nhân viên.
- Cảnh báo hành vi bất thường.
- Tra cứu dữ liệu trước và sau thay đổi.

---

# NHÓM B — Sản phẩm và thực đơn

## M06. Quản lý sản phẩm

- Danh mục và danh mục con.
- Món ăn, đồ uống.
- Sản phẩm đóng gói.
- Sản phẩm bán theo trọng lượng.
- Sản phẩm bán theo thời gian.
- Mã SKU, barcode.
- Hình ảnh, video, mô tả.
- Thành phần và thông tin dị ứng.
- Đơn vị tính.
- Trạng thái đang bán, hết món, ngừng bán.

## M07. Biến thể và tùy chọn món

- Size S, M, L.
- Topping.
- Mức đường, đá.
- Mức cay.
- Độ chín.
- Lựa chọn thành phần.
- Thêm hoặc loại bỏ nguyên liệu.
- Tùy chọn bắt buộc hoặc không bắt buộc.
- Giới hạn số lượng lựa chọn.
- Giá cộng thêm.
- Tùy chọn phụ thuộc lẫn nhau.

Ví dụ một sản phẩm.

```text
Trà sữa truyền thống
├── Size
│   ├── M                 35.000đ
│   └── L                 40.000đ
├── Đường
│   ├── 30%
│   ├── 50%
│   └── 100%
├── Đá
│   ├── Không đá
│   ├── Ít đá
│   └── Bình thường
└── Topping
    ├── Trân châu         +5.000đ
    ├── Pudding           +7.000đ
    └── Kem cheese       +10.000đ
```

## M08. Combo và set menu

- Combo cố định.
- Combo cho phép lựa chọn món.
- Combo theo số lượng người.
- Set menu.
- Nâng cấp size trong combo.
- Đổi món có phụ thu.
- Giới hạn lựa chọn.
- Combo theo khung giờ.
- Phân bổ giá trị combo cho báo cáo và hoàn tiền.

## M09. Quản lý thực đơn

- Nhiều thực đơn.
- Thực đơn theo chi nhánh.
- Thực đơn theo thời gian.
- Thực đơn sáng, trưa, tối.
- Thực đơn theo kênh bán.
- Thực đơn theo khu vực.
- Thực đơn đa ngôn ngữ.
- Sắp xếp thứ tự hiển thị.
- Lên lịch xuất bản.
- Sao chép và quản lý phiên bản thực đơn.

## M10. Quản lý giá bán

- Bảng giá mặc định.
- Giá riêng theo chi nhánh.
- Giá theo khung giờ.
- Giá theo kênh bán hàng.
- Giá theo nhóm khách hàng.
- Giá theo ngày lễ.
- Giá mở cho hải sản, món thời giá.
- Lịch sử thay đổi giá.
- Lên lịch áp dụng bảng giá.

---

# NHÓM C — Bán hàng và phục vụ

Đây là nhóm nghiệp vụ trung tâm của hệ thống.

## M11. POS bán hàng

- Tìm kiếm và chọn món.
- Quét mã sản phẩm.
- Tạo đơn hàng.
- Tùy chỉnh món.
- Ghi chú từng món và toàn đơn.
- Thay đổi số lượng.
- Lưu đơn tạm.
- Mở nhiều đơn đồng thời.
- Áp dụng khuyến mãi.
- Gắn khách hàng vào đơn.
- Gửi món xuống bếp.
- Thanh toán.
- In hóa đơn.
- Bán hàng khi mất Internet theo phạm vi được hỗ trợ.

## M12. Quản lý khu vực và bàn

- Quản lý tầng.
- Quản lý phòng.
- Quản lý khu vực.
- Thiết kế sơ đồ bàn bằng kéo thả.
- Cấu hình hình dạng và sức chứa bàn.
- Trạng thái bàn theo thời gian thực.
- Mở bàn.
- Chuyển bàn.
- Gộp bàn.
- Tách bàn.
- Ghép bàn cho nhóm khách.
- Đánh dấu bàn cần dọn.
- Quản lý nhiều nhóm khách trên cùng một bàn.

Các trạng thái bàn dự kiến gồm:

| Trạng thái | Ý nghĩa |
|---|---|
| Available | Bàn trống |
| Reserved | Đã đặt trước |
| Occupied | Đang có khách |
| Ordering | Đang gọi món |
| Dining | Đang dùng bữa |
| Payment Requested | Khách yêu cầu thanh toán |
| Cleaning | Chờ dọn bàn |
| Disabled | Tạm ngưng sử dụng |

Khi đặc tả chi tiết, chúng ta cần tách trạng thái vật lý của bàn, trạng thái phục vụ và lịch đặt bàn để tránh xung đột.

## M13. Quản lý đơn hàng

- Đơn tại bàn.
- Đơn tại quầy.
- Đơn mang đi.
- Đơn giao hàng.
- Đơn đặt trước.
- Đơn QR.
- Đơn từ đối tác.
- Gọi thêm món nhiều lần.
- Chỉnh sửa đơn.
- Hủy món và hủy đơn.
- Tách đơn, gộp đơn.
- Chuyển món giữa các đơn.
- Đặt thời gian chế biến.
- Theo dõi trạng thái từng món.
- Lịch sử thay đổi đơn.
- Quản lý lý do hủy.

## M14. Đặt bàn và danh sách chờ

- Đặt bàn trực tuyến.
- Nhân viên tạo đặt bàn.
- Kiểm tra sức chứa theo thời gian.
- Chọn khu vực, bàn.
- Đặt cọc.
- Xác nhận đặt bàn.
- Nhắc lịch.
- Thay đổi hoặc hủy lịch.
- Check-in khách.
- Quản lý khách không đến.
- Danh sách chờ.
- Gọi khách khi có bàn.
- Đặt món trước khi đến.

## M15. Quản lý phục vụ

- Phân công nhân viên theo bàn.
- Nhận yêu cầu từ khách.
- Gọi nhân viên.
- Yêu cầu thêm dụng cụ.
- Yêu cầu thanh toán.
- Theo dõi thời gian phục vụ.
- Theo dõi món chưa lên.
- Xác nhận đã giao món.
- Bàn giao bàn giữa nhân viên.
- Ghi nhận sự cố phục vụ.

## M16. Nghiệp vụ bán hàng đặc thù

- Buffet theo đầu người.
- Buffet người lớn, trẻ em.
- Giới hạn thời gian dùng buffet.
- Giới hạn số lượng món mỗi lượt.
- Phụ thu đồ ăn thừa.
- Tính phí phòng theo giờ.
- Tính phí dịch vụ theo thời gian.
- Bán hàng theo cân.
- Quản lý tab tại bar.
- Quản lý rượu khách gửi lại.
- Quản lý số thứ tự nhận món.

---

# NHÓM D — Bếp và pha chế

## M17. Kitchen Display System (KDS)

- Nhận món theo thời gian thực.
- Phân loại món theo đơn.
- Hiển thị thông tin bàn.
- Hiển thị topping và ghi chú.
- Nhận chế biến.
- Đánh dấu hoàn thành.
- Báo hết nguyên liệu.
- Báo không thể thực hiện món.
- Theo dõi thời gian chờ.
- Cảnh báo món quá hạn.
- Khôi phục món đánh dấu nhầm.
- Tổng hợp số lượng món cần làm.

## M18. Điều phối bếp và quầy

- Quản lý nhiều trạm chế biến.
- Phân luồng món tự động.
- Phân luồng theo danh mục.
- Phân luồng theo từng món.
- Một món qua nhiều công đoạn.
- Ưu tiên đơn hàng.
- Điều phối món theo trình tự phục vụ.
- Giữ món và yêu cầu chế biến sau.
- Đồng bộ trạng thái giữa các trạm.
- Quản lý quầy ra món.

Ví dụ một đơn hàng gồm:

| Món | Trạm xử lý |
|---|---|
| Bò lúc lắc | Bếp nóng |
| Salad | Bếp lạnh |
| Cà phê sữa | Quầy pha chế |
| Bánh tiramisu | Quầy bánh |

## M19. Quản lý in ấn

- In hóa đơn thanh toán.
- In phiếu tạm tính.
- In phiếu bếp.
- In tem ly.
- In tem sản phẩm.
- In phiếu hủy món.
- Tự động chọn máy in theo món.
- In lại có kiểm soát.
- Thiết kế mẫu in.
- Quản lý hàng đợi in.
- Cảnh báo máy in mất kết nối.

---

# NHÓM E — Thanh toán và tài chính

## M20. Thanh toán

- Tiền mặt.
- Chuyển khoản ngân hàng.
- QR thanh toán.
- Thẻ ngân hàng.
- Ví điện tử.
- Điểm thành viên.
- Thẻ quà tặng.
- Số dư trả trước.
- Thanh toán trước hoặc sau.
- Thanh toán nhiều phương thức.
- Thanh toán một phần.
- Chia tiền theo người.
- Chia tiền theo món.
- Nhận tiền cọc.
- Tiền tip.
- Hoàn tiền toàn phần hoặc một phần.
- Đối soát giao dịch.

## M21. Hóa đơn, thuế và phụ phí

- Hóa đơn bán hàng.
- Hóa đơn điện tử.
- Yêu cầu xuất hóa đơn từ khách hàng.
- Cấu hình thuế theo sản phẩm.
- Giá đã bao gồm hoặc chưa bao gồm thuế.
- Phí phục vụ.
- Phụ thu ngày lễ.
- Phụ thu theo khu vực.
- Phí đóng gói.
- Phí giao hàng.
- Quy tắc làm tròn.
- Điều chỉnh và xử lý sai sót hóa đơn.

Các quy tắc thuế và hóa đơn tại Việt Nam sẽ cần được xác minh theo quy định hiện hành khi đặc tả module.

## M22. Quản lý ca bán hàng

- Mở ca, đóng ca.
- Tiền đầu ca.
- Bàn giao ca.
- Thu chi trong ca.
- Kiểm đếm tiền mặt.
- Đối chiếu doanh thu.
- Ghi nhận tiền thừa, thiếu.
- Theo dõi đơn chưa thanh toán.
- Xử lý đơn chuyển ca.
- In báo cáo cuối ca.
- Phê duyệt chênh lệch.

## M23. Quản lý thu chi

- Sổ quỹ.
- Phiếu thu, phiếu chi.
- Danh mục thu chi.
- Chi phí cố định.
- Chi phí phát sinh.
- Chi phí định kỳ.
- Quản lý nhiều quỹ.
- Tài khoản ngân hàng.
- Chuyển tiền giữa các quỹ.
- Đính kèm chứng từ.
- Quy trình phê duyệt.

## M24. Công nợ và đối soát

- Công nợ khách hàng.
- Công nợ nhà cung cấp.
- Hạn mức ghi nợ.
- Lịch sử thanh toán.
- Nhắc nợ.
- Đối soát ngân hàng.
- Đối soát cổng thanh toán.
- Đối soát nền tảng giao hàng.
- Đối soát doanh thu chi nhánh.

---

# NHÓM F — Kho và chuỗi cung ứng

## M25. Quản lý nguyên vật liệu

- Nguyên liệu thô.
- Bán thành phẩm.
- Thành phẩm.
- Bao bì và vật tư tiêu hao.
- Đơn vị tính.
- Quy đổi đơn vị.
- Giá nhập.
- Giá vốn.
- Mã lô hàng.
- Ngày sản xuất, hạn sử dụng.
- Ngưỡng tồn kho tối thiểu và tối đa.

## M26. Công thức và định lượng

Đây là một trong những module quan trọng nhất với ngành F&B.

- Công thức từng món.
- Công thức theo size.
- Công thức topping.
- Công thức bán thành phẩm.
- Công thức nhiều cấp.
- Định lượng nguyên liệu.
- Tỷ lệ hao hụt.
- Nguyên liệu thay thế.
- Tính giá vốn dự kiến.
- Phiên bản công thức.
- Tự động ghi nhận tiêu hao.
- Xử lý nguyên liệu khi hủy hoặc làm lại món.

Ví dụ:

| Nguyên liệu | Cà phê sữa M | Cà phê sữa L |
|---|---:|---:|
| Cà phê | 25g | 35g |
| Sữa đặc | 30ml | 45ml |
| Đá | 150g | 200g |
| Ly | 1 | 1 |
| Nắp | 1 | 1 |
| Ống hút | 1 | 1 |

## M27. Quản lý tồn kho

- Nhiều kho trên một chi nhánh.
- Nhập kho.
- Xuất kho.
- Điều chuyển kho.
- Kiểm kê.
- Điều chỉnh tồn kho.
- Hủy nguyên liệu.
- Ghi nhận hao hụt.
- Theo dõi tồn kho theo lô.
- Cảnh báo sắp hết hàng.
- Cảnh báo hết hạn.
- Thẻ kho.
- Lịch sử biến động kho.
- Tồn kho lý thuyết và thực tế.

## M28. Mua hàng và nhà cung cấp

- Hồ sơ nhà cung cấp.
- Bảng giá nhà cung cấp.
- Đề nghị mua hàng.
- Duyệt mua hàng.
- Đơn đặt hàng.
- Nhận hàng từng phần.
- Kiểm tra chất lượng.
- Trả hàng.
- Quản lý chứng từ.
- Theo dõi lịch giao hàng.
- So sánh giá nhập.
- Đánh giá nhà cung cấp.

## M29. Sản xuất và bếp trung tâm

- Kế hoạch sản xuất.
- Lệnh sản xuất.
- Sơ chế nguyên liệu.
- Sản xuất bán thành phẩm.
- Sản xuất theo mẻ.
- Ghi nhận đầu vào và đầu ra.
- Theo dõi tỷ lệ thu hồi.
- Quản lý lô sản xuất.
- Phân phối đến chi nhánh.
- Truy xuất nguồn gốc.
- Thu hồi lô hàng.

---

# NHÓM G — Khách hàng và marketing

## M30. CRM

- Hồ sơ khách hàng.
- Lịch sử mua hàng.
- Sở thích.
- Ngày sinh.
- Ghi chú.
- Phân nhóm khách hàng.
- Tổng chi tiêu.
- Tần suất quay lại.
- Chi nhánh thường sử dụng.
- Gộp hồ sơ trùng.
- Quản lý sự đồng ý nhận thông tin.
- Quản lý yêu cầu liên quan đến dữ liệu cá nhân.

## M31. Membership và Loyalty

- Đăng ký thành viên.
- Thẻ thành viên điện tử.
- Mã QR thành viên.
- Tích điểm.
- Đổi điểm.
- Hết hạn điểm.
- Hạng thành viên.
- Nâng và hạ hạng.
- Quyền lợi theo hạng.
- Quà sinh nhật.
- Tem tích lũy điện tử.
- Mua 10 tặng 1.
- Chính sách liên chi nhánh.
- Hoàn điểm khi hoàn tiền theo chính sách.

## M32. Khuyến mãi và voucher

- Giảm theo phần trăm.
- Giảm số tiền cố định.
- Mua X tặng Y.
- Giảm theo tổng đơn.
- Giảm theo sản phẩm.
- Happy hour.
- Voucher cá nhân.
- Voucher dùng chung.
- Mã khuyến mãi.
- Giới hạn lượt sử dụng.
- Điều kiện tối thiểu.
- Giới hạn theo chi nhánh.
- Kết hợp nhiều chương trình.
- Thứ tự ưu tiên khuyến mãi.
- Giới hạn ngân sách chương trình.

## M33. Gift Card và trả trước

- Phát hành thẻ quà tặng.
- Thẻ điện tử và thẻ vật lý.
- Nạp tiền.
- Quản lý số dư.
- Sử dụng từng phần.
- Tặng thẻ.
- Lịch sử giao dịch.
- Khóa và mở khóa.
- Quản lý thời hạn.
- Gói mua trước theo số lượt sử dụng.

## M34. Marketing Automation

- Chiến dịch marketing.
- Email.
- SMS.
- Zalo.
- Push notification.
- Chúc mừng sinh nhật.
- Nhắc khách hàng quay lại.
- Khuyến mãi theo hành vi.
- Phân nhóm khách hàng tự động.
- Đo lường hiệu quả chiến dịch.
- Quản lý hủy đăng ký nhận tin.

## M35. Đánh giá và chăm sóc khách hàng

- Đánh giá món ăn.
- Đánh giá dịch vụ.
- Đánh giá chi nhánh.
- Khảo sát sau thanh toán.
- Góp ý và khiếu nại.
- Quản lý yêu cầu hỗ trợ.
- Phân công xử lý.
- Theo dõi tiến độ xử lý.
- Ghi nhận biện pháp bồi hoàn.

---

# NHÓM H — Kênh bán hàng số và White-label

## M36. QR Menu và QR Order

- QR riêng từng bàn.
- QR riêng từng chi nhánh.
- QR mang đi.
- Menu trên trình duyệt.
- Gọi món không cần tài khoản.
- Nhiều khách cùng gọi món tại một bàn.
- Giỏ hàng cá nhân hoặc dùng chung.
- Gọi thêm món.
- Theo dõi trạng thái món.
- Gọi nhân viên.
- Yêu cầu thanh toán.
- Thanh toán trực tuyến.
- Xem hóa đơn.
- Quản lý phiên sử dụng bàn.
- Ngăn đặt món trái phép từ mã QR cũ hoặc bị sao chép.

## M37. Website thương hiệu

- Trang chủ.
- Giới thiệu thương hiệu.
- Menu.
- Danh sách chi nhánh.
- Bản đồ.
- Đặt bàn.
- Đặt món.
- Tin tức.
- Khuyến mãi.
- Tuyển dụng.
- Liên hệ.
- Quản lý nội dung.
- SEO.
- Tên miền riêng.
- Giao diện đa ngôn ngữ.

## M38. Đặt hàng online và giao hàng

- Chọn chi nhánh.
- Xác định vị trí khách hàng.
- Kiểm tra phạm vi giao hàng.
- Tính phí giao hàng.
- Đặt giao ngay hoặc hẹn giờ.
- Đặt trước và đến lấy.
- Quản lý địa chỉ.
- Theo dõi đơn hàng.
- Phân công tài xế nội bộ.
- Tích hợp đơn vị vận chuyển.
- Xác nhận giao hàng.
- Xử lý giao hàng thất bại.

## M39. Customer App

- Đăng ký, đăng nhập.
- Hồ sơ cá nhân.
- Thẻ thành viên.
- Điểm thưởng.
- Voucher.
- Lịch sử đơn hàng.
- Đặt lại đơn cũ.
- Món yêu thích.
- Chi nhánh yêu thích.
- Đặt bàn.
- Đặt món.
- Thông báo.
- Phản hồi và hỗ trợ.

Các kênh triển khai có thể gồm Web App, PWA, Zalo Mini App và ứng dụng iOS/Android.

## M40. White-label Management

- Logo, favicon.
- Bộ màu thương hiệu.
- Typography.
- Theme.
- Kho giao diện.
- Tùy chỉnh bố cục.
- Banner.
- Custom domain.
- Email thương hiệu.
- Mẫu thông báo.
- Mẫu hóa đơn.
- Mẫu QR.
- Giao diện POS.
- Giao diện quản trị.
- Nhận diện ứng dụng mobile.
- Xem trước và xuất bản cấu hình.
- Khôi phục phiên bản trước.

---

# NHÓM I — Nhân sự và quản lý chuỗi

## M41. Quản lý nhân viên

- Hồ sơ nhân viên.
- Chức vụ.
- Bộ phận.
- Chi nhánh làm việc.
- Nhân viên làm nhiều chi nhánh.
- Trạng thái làm việc.
- Hợp đồng và tài liệu.
- Quá trình làm việc.
- Điều chuyển nhân viên.
- Nghỉ việc và thu hồi quyền truy cập.

## M42. Xếp ca và chấm công

- Tạo ca làm việc.
- Xếp lịch.
- Đăng ký ca.
- Đổi ca.
- Chấm công vào, ra.
- Chấm công theo vị trí hoặc thiết bị.
- Nghỉ phép.
- Đi trễ, về sớm.
- Tăng ca.
- Phê duyệt bảng công.

## M43. Lương và hiệu suất

- Lương theo giờ.
- Lương theo ca.
- Lương tháng.
- Phụ cấp.
- Thưởng.
- Hoa hồng.
- Phân bổ tiền tip.
- Bảng lương.
- Phiếu lương.
- KPI nhân viên.
- Báo cáo hiệu suất.

## M44. Quản lý chuỗi và nhượng quyền

- Quản lý nhiều thương hiệu tập trung.
- Quản lý chi nhánh trực thuộc.
- Quản lý đối tác nhượng quyền.
- Phân quyền giữa trụ sở và chi nhánh.
- Đồng bộ menu.
- Đồng bộ giá bán.
- Đồng bộ công thức.
- Cấu hình ngoại lệ từng chi nhánh.
- Phê duyệt thay đổi.
- Theo dõi tiêu chuẩn vận hành.
- Báo cáo hợp nhất.
- Quản lý phí nhượng quyền.

## M45. Quy trình vận hành và tài sản

- Checklist mở quán, đóng quán.
- Checklist vệ sinh.
- Kiểm tra chất lượng.
- Quản lý SOP.
- Phân công công việc.
- Xác nhận hoàn thành bằng hình ảnh.
- Báo cáo sự cố.
- Quản lý thiết bị và tài sản.
- Lịch bảo trì.
- Theo dõi sửa chữa.

---

# NHÓM J — Báo cáo, tích hợp và nền tảng

## M46. Dashboard và báo cáo

Đây là nơi chủ doanh nghiệp theo dõi toàn bộ tình hình kinh doanh.

| Nhóm báo cáo | Chỉ số |
|---|---|
| Doanh thu | Theo ngày, giờ, chi nhánh, kênh bán |
| Đơn hàng | Số đơn, giá trị trung bình, tỷ lệ hủy |
| Sản phẩm | Món bán chạy, bán chậm, biên lợi nhuận |
| Kho | Nhập, xuất, tồn, hao hụt |
| Tài chính | Thu chi, giá vốn, lợi nhuận |
| Khách hàng | Khách mới, khách quay lại, chi tiêu |
| Nhân viên | Doanh số, hiệu suất, thời gian làm việc |
| Bếp | Thời gian chế biến, món trễ |
| Bàn | Thời gian sử dụng, tỷ lệ lấp đầy |
| Marketing | Hiệu quả voucher, chương trình |
| Chuỗi | So sánh hiệu quả chi nhánh |
| Kiểm soát | Hủy món, hoàn tiền, sửa giá |

Bổ sung các khả năng:

- Dashboard tùy chỉnh.
- Bộ lọc nâng cao.
- So sánh kỳ trước.
- Xem chi tiết từ số liệu tổng hợp.
- Xuất Excel, PDF, CSV.
- Lên lịch gửi báo cáo.
- Theo dõi theo thời gian thực.

## M47. Thông báo và tự động hóa

- Trung tâm thông báo.
- Thông báo trong ứng dụng.
- Email, SMS, Zalo, push notification.
- Cảnh báo tồn kho.
- Cảnh báo doanh thu bất thường.
- Cảnh báo hủy đơn.
- Cảnh báo chênh lệch tiền.
- Cảnh báo món chế biến chậm.
- Nhắc lịch đặt bàn.
- Thiết lập điều kiện và hành động tự động.
- Lịch sử gửi thông báo.

## M48. Tích hợp bên thứ ba

Danh sách đối tác và dịch vụ tiềm năng cần nghiên cứu khả năng tích hợp.

| Nhóm | Đối tác hoặc dịch vụ dự kiến |
|---|---|
| Thanh toán | VNPay, MoMo, ZaloPay, VietQR |
| Ngân hàng | Dịch vụ đối soát giao dịch ngân hàng |
| Giao đồ ăn | GrabFood, ShopeeFood, beFood |
| Vận chuyển | Ahamove, GrabExpress |
| Hóa đơn điện tử | MISA, Viettel, VNPT |
| Kế toán | MISA, FAST |
| Marketing | Zalo OA, SMS, Email |
| Bản đồ | Google Maps, Goong |
| Thiết bị | Máy in, cân, máy quét, POS |
| Hệ thống khác | Public API, Webhook |

Khả năng tích hợp thực tế còn phụ thuộc API, điều kiện đối tác và phạm vi quyền truy cập được cấp.

## M49. Quản lý thiết bị và đồng bộ dữ liệu

- Đăng ký thiết bị.
- Quản lý máy POS.
- Quản lý máy in.
- Quản lý màn hình bếp.
- Quản lý màn hình khách hàng.
- Quản lý kết nối mạng nội bộ.
- Theo dõi trạng thái thiết bị.
- Lưu dữ liệu cục bộ.
- Đồng bộ khi có Internet.
- Xử lý xung đột dữ liệu.
- Ngăn đơn và giao dịch trùng.
- Quản lý hàng đợi đồng bộ.
- Cảnh báo lỗi đồng bộ.

## M50. Platform Administration

Đây là khu vực dành riêng cho đội ngũ phát triển và vận hành nền tảng của chúng ta.

- Quản lý tenant.
- Quản lý doanh nghiệp.
- Quản lý thương hiệu.
- Quản lý chi nhánh.
- Quản lý tài khoản hệ thống.
- Cấu hình module.
- Quản lý template.
- Quản lý domain.
- Quản lý tích hợp.
- Theo dõi tình trạng hệ thống.
- Theo dõi lỗi.
- Quản lý sao lưu và khôi phục.
- Quản lý nhập và xuất dữ liệu.
- Quản lý yêu cầu hỗ trợ.
- Truy cập hỗ trợ có cấp quyền, giới hạn thời gian và lưu nhật ký.
- Quản lý vòng đời dữ liệu của tenant.

---

# 4. Tổng hợp phạm vi PRO

| Nhóm | Nghiệp vụ | Module |
|---|---|---:|
| A | Tổ chức và quản trị hệ thống | 5 |
| B | Sản phẩm và thực đơn | 5 |
| C | Bán hàng và phục vụ | 6 |
| D | Bếp và pha chế | 3 |
| E | Thanh toán và tài chính | 5 |
| F | Kho và chuỗi cung ứng | 5 |
| G | Khách hàng và marketing | 6 |
| H | Kênh bán hàng số và White-label | 5 |
| I | Nhân sự và quản lý chuỗi | 5 |
| J | Báo cáo, tích hợp và nền tảng | 5 |
| **Tổng** | **10 nhóm nghiệp vụ** | **50** |

# 5. Các yêu cầu xuyên suốt hệ thống

Ngoài 50 module trên, chúng ta cần thống nhất những yêu cầu áp dụng cho toàn bộ sản phẩm.

| Yêu cầu | Mục tiêu |
|---|---|
| Multi-tenant | Cô lập dữ liệu từng doanh nghiệp |
| Multi-brand | Một doanh nghiệp sở hữu nhiều thương hiệu |
| Multi-branch | Một thương hiệu quản lý nhiều chi nhánh |
| Multi-device | Nhiều thiết bị hoạt động đồng thời |
| Multi-language | Hỗ trợ nhiều ngôn ngữ |
| White-label | Tùy biến nhận diện thương hiệu |
| Realtime | Đồng bộ trạng thái vận hành tức thời |
| Offline-first | Duy trì nghiệp vụ thiết yếu khi mất mạng |
| Responsive | Sử dụng trên desktop, tablet, mobile |
| Auditability | Truy vết thay đổi và giao dịch |
| Data portability | Cho phép nhập và xuất dữ liệu |
| Accessibility | Đảm bảo khả năng tiếp cận |
| Security | Bảo mật tài khoản, dữ liệu và giao dịch |
| Backup & Recovery | Sao lưu và phục hồi dữ liệu |
| Configurability | Điều chỉnh quy trình theo từng mô hình F&B |

## Nguyên tắc kế thừa cấu hình

Tôi muốn chúng ta đặc biệt chú trọng cơ chế kế thừa cấu hình.

```text
Platform
    │
    └── Organization
            │
            └── Brand
                    │
                    └── Branch
                            │
                            └── Device
```

Ví dụ một thương hiệu có 10 chi nhánh. Chủ thương hiệu thay đổi giá cà phê sữa từ 30.000đ thành 35.000đ.

Hệ thống cần cho phép:

- Áp dụng cho toàn bộ 10 chi nhánh.
- Chỉ áp dụng cho các chi nhánh được chọn.
- Giữ nguyên giá riêng của một số chi nhánh.
- Lên lịch thay đổi giá.
- Xem trước những chi nhánh chịu ảnh hưởng.
- Khôi phục bảng giá cũ.

Cơ chế tương tự có thể áp dụng cho menu, công thức, khuyến mãi, giao diện và chính sách vận hành.

# 6. Các luồng nghiệp vụ cần thiết kế độc lập

Một vấn đề tôi muốn chúng ta thống nhất ngay từ đầu là hệ thống phải hỗ trợ nhiều quy trình bán hàng.

### Flow 01 — Quán cà phê thanh toán trước

```text
Khách gọi món
    ↓
Thu ngân tạo đơn
    ↓
Thanh toán
    ↓
Quầy pha chế nhận món
    ↓
Hoàn thành
    ↓
Gọi số nhận món
    ↓
Đóng đơn
```

### Flow 02 — Nhà hàng thanh toán sau

```text
Khách vào bàn
    ↓
Nhân viên mở bàn
    ↓
Gọi món lần 1
    ↓
Bếp chế biến
    ↓
Phục vụ món
    ↓
Gọi thêm món nhiều lần
    ↓
Yêu cầu thanh toán
    ↓
Tách hoặc gộp hóa đơn
    ↓
Thanh toán
    ↓
Dọn bàn
```

### Flow 03 — QR Order tại bàn

```text
Khách quét QR
    ↓
Xác định chi nhánh và phiên sử dụng bàn
    ↓
Khách chọn món
    ↓
Gửi yêu cầu đặt món
    ↓
Xác nhận tự động hoặc nhân viên duyệt
    ↓
Bếp nhận món
    ↓
Khách theo dõi trạng thái
    ↓
Phục vụ và thanh toán theo cấu hình
```

### Flow 04 — Đặt hàng online

```text
Khách truy cập website
    ↓
Chọn chi nhánh
    ↓
Chọn món
    ↓
Chọn giao hàng hoặc đến lấy
    ↓
Xác nhận đơn và phương thức thanh toán
    ↓
Chi nhánh tiếp nhận
    ↓
Chế biến và đóng gói
    ↓
Giao hàng hoặc khách nhận món
    ↓
Hoàn thành và đối soát
```

Điểm quan trọng là trạng thái đơn hàng, trạng thái thanh toán và trạng thái chế biến phải được quản lý độc lập.

Một đơn hàng có thể đã thanh toán nhưng chưa chế biến. Một đơn khác có thể đã phục vụ toàn bộ món nhưng chưa thanh toán.

# 7. Cách chúng ta tiếp tục brainstorm

Tôi đề xuất coi danh sách trên là **Product Scope v0.1**. Mỗi module sẽ được phân tích theo cùng một cấu trúc.

| Nội dung | Mục đích |
|---|---|
| Overview | Module giải quyết vấn đề gì? |
| Actors | Ai sử dụng? |
| Features | Có những chức năng gì? |
| Business Rules | Quy tắc nghiệp vụ cụ thể là gì? |
| User Flow | Người dùng thực hiện như thế nào? |
| State Machine | Đối tượng có những trạng thái nào? |
| Permissions | Ai được phép thực hiện thao tác nào? |
| Configuration | Những gì có thể tùy chỉnh? |
| Edge Cases | Xử lý ngoại lệ như thế nào? |
| Dependencies | Phụ thuộc module nào? |
| Acceptance Criteria | Điều kiện để công nhận chức năng hoàn thành? |

Sau khi thống nhất, chúng ta có thể lưu tài liệu vào repository theo cấu trúc sau.

```text
docs/
├── product/
│   ├── vision.md
│   ├── product-scope.md
│   ├── feature-map.md
│   ├── glossary.md
│   └── user-roles.md
├── modules/
│   ├── M01-organization/
│   ├── M02-brand/
│   ├── M03-branch/
│   ├── ...
│   └── M50-platform-admin/
├── business-flows/
├── business-rules/
├── requirements/
└── architecture/
```

---

# 8. Những vấn đề cần chúng ta thống nhất tiếp theo

Trước khi phân tích sâu từng module, tôi muốn cùng bạn chốt ranh giới sản phẩm ở 5 điểm.

**1. Phạm vi quản lý doanh nghiệp**

Chúng ta có muốn một tài khoản chủ sở hữu có thể quản lý nhiều doanh nghiệp độc lập, mỗi doanh nghiệp lại sở hữu nhiều thương hiệu và chi nhánh không?

Tôi đề xuất có.

**2. Phạm vi tài chính và kế toán**

Chúng ta muốn quản lý thu chi, công nợ, giá vốn và lợi nhuận nội bộ đến mức nào? Có xây dựng cả nghiệp vụ kế toán chuyên sâu như hệ thống tài khoản, bút toán kép và báo cáo tài chính không?

Tôi đề xuất tập trung vào quản trị tài chính nội bộ và hỗ trợ tích hợp phần mềm kế toán chuyên dụng.

**3. Phạm vi nhân sự**

Chúng ta có muốn phát triển đầy đủ hệ thống HRM, bao gồm tuyển dụng, hợp đồng, bảo hiểm và nghiệp vụ tiền lương chuyên sâu không?

Tôi đề xuất ưu tiên quản lý nhân viên, xếp ca, chấm công, lương và hiệu suất phục vụ F&B.

**4. Phạm vi White-label**

Chúng ta có muốn mọi giao diện, bao gồm cả POS, ứng dụng nhân viên, quản trị, website và ứng dụng khách hàng đều có khả năng thay đổi nhận diện thương hiệu không?

Tôi đề xuất có, với mức tùy biến riêng cho từng giao diện.

**5. Phạm vi AI**

Chúng ta có muốn bổ sung một nhóm chức năng AI độc lập trong phiên bản PRO không? Ví dụ:

- Hỏi đáp dữ liệu kinh doanh bằng ngôn ngữ tự nhiên.
- Dự báo doanh thu.
- Dự báo nhu cầu nguyên vật liệu.
- Đề xuất nhập hàng.
- Phát hiện thất thoát bất thường.
- Đề xuất tối ưu menu.
- Phân tích phản hồi khách hàng.
- Tạo menu từ ảnh hoặc PDF.
- Nhận diện hóa đơn nhập hàng.
- Trợ lý vận hành cho chủ quán.

---

Theo tôi, sau khi chốt phạm vi tổng thể, **nghiệp vụ đầu tiên chúng ta nên đào sâu là cấu trúc doanh nghiệp, thương hiệu, chi nhánh, người dùng và phân quyền (M01–M05)**. Đây là nền tảng quyết định cách 45 module còn lại tổ chức và chia sẻ dữ liệu.

Bản hiện tại là đề xuất chức năng cấp cao, chưa phải đặc tả nghiệp vụ hoàn chỉnh. Tôi chưa tạo tài liệu trong repository, chưa viết code và chưa phân loại bất kỳ chức năng nào theo gói dịch vụ.

---

## 07 · User

1. trước tiên bạn hãy lưu lại toàn bộ danh sách chức năng trên vào docs-vn để chúng ta brainstorm tiếp
2. tạo thêm 1 folder docs-en và tạo rule cho toàn bộ agent chỉ quan tâm và đọc docs trong docs-en
3. khi cập nhật docs thì phải cập nhật cả docs-en và cả docs-vn

---

## 08 · Assistant

Đã lưu toàn bộ phạm vi chức năng **F&B Management Platform — PRO Edition v0.1** bằng tiếng Việt và tiếng Anh.

## 1. Cấu trúc tài liệu

```text
fnb-management-platform/
├── AGENTS.md
├── docs-en/
│   └── product-scope.md
└── docs-vn/
    └── product-scope.md
```

| File | Mục đích |
|---|---|
| [AGENTS.md](../../../AGENTS.md) | Quy tắc áp dụng cho toàn bộ agent |
| [docs-vn/product-scope.md](../../../docs-vn/product-scope.md) | Tài liệu tiếng Việt để chúng ta brainstorm và review |
| [docs-en/product-scope.md](../../../docs-en/product-scope.md) | Tài liệu tiếng Anh để agent sử dụng |

## 2. Nội dung đã lưu

- 8 ứng dụng và giao diện sử dụng.
- 14 mô hình kinh doanh F&B.
- 10 nhóm nghiệp vụ.
- 50 module chức năng từ M01 đến M50.
- Các yêu cầu xuyên suốt hệ thống.
- Cơ chế kế thừa cấu hình.
- 4 luồng vận hành chính.
- Cấu trúc đặc tả nghiệp vụ.
- 5 vấn đề cần brainstorm tiếp.

## 3. Quy tắc dành cho toàn bộ agent

Đã thiết lập trong `AGENTS.md` tại thư mục gốc.

- Agent chỉ đọc và sử dụng tài liệu trong `docs-en/` làm ngữ cảnh.
- Agent không sử dụng `docs-vn/` làm ngữ cảnh phân tích.
- Mọi thay đổi tài liệu phải cập nhật đồng thời hai ngôn ngữ.
- Hai thư mục phải có cấu trúc, tên file, mã module và nội dung nghiệp vụ tương ứng.
- Việc thêm, đổi tên hoặc xóa tài liệu phải được đồng bộ.
- Agent phải kiểm tra tính đồng bộ trước khi hoàn thành công việc.

## 4. Kết quả kiểm tra

| Hạng mục | Kết quả |
|---|---|
| Cấu trúc thư mục tương ứng | Đạt |
| 222 cặp nội dung song ngữ khi tạo | Đạt |
| 50 mã module liên tục | Đạt |
| 10 nhóm nghiệp vụ | Đạt |
| 8 mã ứng dụng | Đạt |
| 4 mã luồng vận hành | Đạt |
| Số dòng mỗi tài liệu | 365 |

**Trạng thái hiện tại:** Product Scope v0.1 — Draft.

Chưa commit Git, chưa triển khai source code và chưa phân loại tính năng theo gói. Quy tắc đồng bộ hiện được thực thi qua `AGENTS.md`, chưa có cơ chế CI tự động kiểm tra bản dịch.

---

[Contents](README.md) · [02-saas](02-saas.md) · [04-roadmap](04-roadmap.md)
