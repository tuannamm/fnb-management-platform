# A.1 — Cấu trúc tổ chức và quyền sở hữu

> [Phạm vi phát hành](../../release-scope.md) · Loại bỏ POS và xử lý ngoại tuyến. Thao tác nghiệp vụ cần kết nối mạng. Đã chốt ưu tiên đến J3-R04, A8-R09, A1-R12 và A3-R08. Enhance chỉ xem xét khi cần. Mục đã loại chỉ giữ để tra cứu lịch sử.

## A1-Q01 — Tài khoản và doanh nghiệp (đã chốt) · **V1**

```text
Nam (User)
├── ABC F&B      ── Owner
└── Lá Tea       ── Nhân viên

Platform Admin
└── Cấp tài khoản Organization Admin đầu tiên
    └── Organization Admin hoặc người được ủy quyền tạo tài khoản nhân viên theo phạm vi
```

### A1-Q01.1 — Một tài khoản có thể sở hữu và tham gia nhiều doanh nghiệp độc lập không?

**B. Có.** Mỗi doanh nghiệp có vai trò riêng cho từng người. Quyền ở doanh nghiệp này không tự động áp dụng cho doanh nghiệp khác.

> **V1**

### A1-Q01.2 — Ai tạo tài khoản trong doanh nghiệp?

Người dùng nghiệp vụ không được tự đăng ký. Platform Admin cấp tài khoản Organization Admin đầu tiên. Doanh nghiệp quản lý việc bổ sung quản trị viên. Organization Admin và người được ủy quyền cụ thể được tạo tài khoản nhân viên trong phạm vi cho phép. (A2-Q03.1–2)

> **V1**

Việc tạo doanh nghiệp thuộc A1-Q02.3. Sở hữu và quản trị độc lập (BR-464). Đăng ký khách hàng là quy trình riêng.

### A1-Q01.3 — Một người có thể đồng thời là chủ doanh nghiệp này và nhân viên doanh nghiệp khác không?

**A. Có.** Hai vai trò độc lập trên cùng một tài khoản.

> **V1**

Ví dụ, Nam sở hữu Mây Coffee, đồng sở hữu Bếp Nhà với Minh và làm nhân viên tại Lá Tea. Nam dùng một tài khoản cho cả ba nơi. Quyền tại Bếp Nhà không cho phép Minh truy cập Mây Coffee. Tại Lá Tea, Nam chỉ có quyền nhân viên được giao.

## A1-Q02 — Tenant và Organization (đã chốt) · **V1**

```text
Platform
├── Tenant 01 = Organization ABC F&B
│   ├── Mây Coffee
│   │   └── Chi nhánh 01
│   └── Bếp Nhà
└── Tenant 02 = Organization XYZ
    └── Trống khi khởi tạo
```

### A1-Q02.1 — Mỗi Tenant có bao nhiêu Organization?

**A.** Mỗi Tenant tương ứng đúng một Organization và ngược lại. Organization là phạm vi cô lập dữ liệu và có thể quản lý nhiều thương hiệu, chi nhánh.

> **V1**

### A1-Q02.2 — Có bắt buộc phải là công ty có tư cách pháp nhân để tạo Organization không?

**B. Không.** Hệ thống hỗ trợ cá nhân kinh doanh, hộ kinh doanh, công ty và các tổ chức kinh doanh khác.

> **V1**

### A1-Q02.3 — Khi khởi tạo có bắt buộc tạo thương hiệu và chi nhánh đầu tiên không?

**C.** Platform Admin có thể tạo Organization trống hoặc thiết lập sẵn thương hiệu và chi nhánh đầu tiên.

> **V1**

### A1-Q02.4 — Các Organization có chung chủ sở hữu có tự động chia sẻ dữ liệu không?

**B. Không.** Dữ liệu mặc định độc lập. Mọi chia sẻ phải được cấp quyền rõ ràng. Ví dụ, dù Mây Coffee và Bếp Nhà có chung chủ, nhân viên quán này không tự động được xem doanh thu quán kia.

> **V1**

## A1-Q03 — Doanh nghiệp và chủ thể pháp lý (đã chốt) · **V1 + Enhance**

```text
ABC F&B (mặc định LE-01)
├── Chủ thể kinh doanh
│   ├── LE-01
│   ├── LE-02
│   └── LE-03
├── Mây Coffee
│   ├── Chi nhánh 01 ── LE-01 (kế thừa)
│   └── Chi nhánh 02 ── LE-02 (chi nhánh ghi đè)
└── Bếp Nhà (LE-03)
    └── Chi nhánh 03 ── LE-03 (thương hiệu ghi đè)
```

[Bảng thuật ngữ](../../glossary.md) · [BRD](../../BRD.md)

### A1-Q03.1 — Một Organization có thể quản lý bao nhiêu Legal Entity?

**B.** Một doanh nghiệp có thể quản lý nhiều chủ thể kinh doanh. Mỗi chi nhánh có tối đa một chủ thể chính tại một thời điểm. BR-809 cho phép một chủ thể trong V1.

> **V1** · Một chủ thể khi cần · **Enhance** · nhiều chủ thể

### A1-Q03.2 — Có bắt buộc khai báo chủ thể khi khởi tạo doanh nghiệp không?

**B.** Có thể bỏ qua khi khởi tạo. Chỉ yêu cầu bổ sung thông tin còn thiếu khi thực hiện nghiệp vụ cần thông tin đó. BR-811 liệt kê các nghiệp vụ đó.

> **V1**

### A1-Q03.3 — Ai được tạo và quản lý hồ sơ chủ thể?

**B.** Chỉ Organization Admin của doanh nghiệp tương ứng được tạo và quản lý hồ sơ chủ thể. Riêng vai trò Platform Admin, Owner hoặc quyền xem báo cáo không cấp quyền này.

> **V1**

### A1-Q03.4 — Chi nhánh xác định chủ thể chính theo cấp nào?

**D.** Doanh nghiệp đặt mặc định. Thương hiệu có thể đặt ngoại lệ. Cấu hình riêng của chi nhánh được ghi đè theo quyền và có ưu tiên cao nhất. Chọn chủ thể đã có khác với sửa hồ sơ chủ thể. Trong V1, BR-809 chỉ cho phép chủ thể mặc định của doanh nghiệp.

> **V1** · Dùng mặc định doanh nghiệp · **Enhance** · ghi đè theo thương hiệu và chi nhánh

### A1-Q03.5 — Chi nhánh đang hoạt động có được thay đổi chủ thể chính không?

**C.** Được thay đổi khi có phê duyệt, hỗ trợ hẹn thời điểm hiệu lực và giữ nguyên chủ thể trên giao dịch, hóa đơn lịch sử. BR-810 quy định việc duyệt và ngày áp dụng.

> **V1** · Giữ lịch sử và chặn đổi chưa duyệt · **Enhance** · hẹn lịch thay đổi

### A1-Q03.6 — Có phân quyền và báo cáo theo chủ thể không?

**B.** Hỗ trợ cả phân quyền và báo cáo theo chủ thể. Báo cáo chỉ hiển thị dữ liệu trong phạm vi người xem được cấp quyền.

> **V1** · Giới hạn quyền và báo cáo · **Enhance** · báo cáo nhiều chủ thể

### A1-Q03.7 — Hồ sơ, giấy phép và chứng từ được quản lý thế nào?

**C.** Quản lý tài liệu, thời hạn hiệu lực, lịch sử phiên bản và cảnh báo hết hạn theo từng chủ thể.

> **Enhance**

### A1-R10 — V1 cho phép mấy chủ thể pháp lý?

**B.** Trong V1, một doanh nghiệp có tối đa một chủ thể pháp lý và mọi chi nhánh dùng chủ thể đó. Bên bán hàng qua hai công ty dùng hai doanh nghiệp trên nền tảng, mỗi doanh nghiệp có menu, kho, quyền nhân viên và báo cáo riêng. Việc từ chối điều chuyển giữa các chủ thể tại BR-761 chỉ có tác dụng khi Enhance cho phép nhiều chủ thể. Quy tắc này chốt BR-08, BR-11 và BR-544 cho V1.

> **V1** · Một chủ thể pháp lý · **Enhance** · nhiều chủ thể, chọn theo thương hiệu hoặc chi nhánh

### A1-R11 — Ai duyệt việc đổi chủ thể pháp lý?

**B.** Chủ thể đầu tiên áp dụng ngay khi Organization Admin nhập. Khi thay đổi về sau, một Organization Admin đề xuất và một người khác duyệt, trừ trường hợp BR-517. Chủ thể mới áp dụng từ ngày đầu của một tháng được chọn sau đó. Đơn, hóa đơn và các tháng đã khóa sổ giữ chủ thể cũ. Mã số thuế khác luôn là chủ thể mới, không phải sửa chủ thể cũ. Trước khi duyệt, hiện tồn kho, nợ nhà cung cấp và hóa đơn đang chờ còn lại, vì kế toán quyết định bên ngoài hệ thống cách chuyển chúng sang chủ thể mới. Quy tắc này mở rộng BR-12.

> **V1**

### A1-R12 — Việc nào bắt buộc có chủ thể pháp lý?

**B.** Chỉ bắt buộc có chủ thể pháp lý khi dùng hóa đơn điện tử (BR-707), thiết lập thuế (BR-710) và khóa sổ tháng (BR-726). Đơn hàng, thanh toán, ca, kho và báo cáo ngày vẫn chạy khi chưa có. Khi thiếu, chức năng bị ảnh hưởng nêu rõ cần gì và ai nhập được. Chủ thể nhập sau không tạo hóa đơn cho các đơn trước đó. Tư vấn thuế xác nhận cách quán xử lý các đơn này. Quy tắc này chốt BR-09.

> **V1**

## A1-Q04 — Doanh nghiệp và thương hiệu (đã chốt) · **V1 + Enhance**

```text
ABC F&B
├── Mây Coffee
│   ├── Chi nhánh 01
│   └── Chi nhánh 02
├── Bếp Nhà
│   └── Chi nhánh 03
└── Lá Online (nháp, chưa có chi nhánh)

Brand Admin (Minh)
├── Mây Coffee
└── Bếp Nhà
```

### A1-Q04.1 — Một doanh nghiệp có thể sở hữu bao nhiêu thương hiệu?

**B.** Một doanh nghiệp có thể sở hữu nhiều thương hiệu, không giới hạn số lượng ở cấp nghiệp vụ.

> **V1**

### A1-Q04.2 — Ai được sở hữu và sử dụng thương hiệu?

**A1-Q09.1 · C.** Mỗi thương hiệu thuộc duy nhất một doanh nghiệp. Doanh nghiệp khác chỉ được sử dụng thương hiệu trong phạm vi và thời hạn được cấp quyền nhượng quyền.

> **V1** · Một doanh nghiệp sở hữu · **Enhance** · nhượng quyền

> Quyết định cũ đã được thay thế — **A.** Mỗi thương hiệu thuộc đúng một doanh nghiệp. Chỉ doanh nghiệp đó được sử dụng thương hiệu.

### A1-Q04.3 — Các thương hiệu được tổ chức thế nào?

**A.** Các thương hiệu độc lập, ngang cấp. Không tổ chức theo thương hiệu mẹ, thương hiệu con hay nhóm thương hiệu.

> **V1**

### A1-Q04.4 — Doanh nghiệp chỉ có một quán có cần thương hiệu không?

**A.** Mọi chi nhánh đều phải thuộc một thương hiệu, kể cả khi doanh nghiệp chỉ có một quán.

> **V1**

### A1-Q04.5 — Sau khởi tạo, ai được tạo thương hiệu?

**B.** Sau khởi tạo, chỉ Organization Admin được tạo thương hiệu. Platform Admin có thể thiết lập thương hiệu đầu tiên khi khởi tạo theo A1-Q02.3.

> **V1**

### A1-Q04.6 — Một Brand Admin có thể quản lý nhiều thương hiệu không?

**C.** Có. Brand Admin quản lý một hoặc nhiều thương hiệu được phân công trong doanh nghiệp.

> **V1**

### A1-Q04.7 — Các thương hiệu chia sẻ dữ liệu thế nào?

**C.** Trong cùng doanh nghiệp, dữ liệu thương hiệu mặc định độc lập. Có thể cấu hình chia sẻ theo từng loại dữ liệu. BR-523 giữ nguyên liệu, đơn vị tính và nhà cung cấp trong một danh mục của doanh nghiệp.

> **V1** · Tách dữ liệu thương hiệu · **Enhance** · cấu hình chia sẻ

### A1-Q04.8 — Có những cách nào để tạo thương hiệu?

**D.** Hỗ trợ tạo mới, sao chép, dùng mẫu và nhập dữ liệu.

> **V1** · Tạo thủ công · **Enhance** · sao chép, mẫu và nhập dữ liệu

### A1-Q04.9 — Phạm vi tùy biến nhận diện thương hiệu gồm những giao diện nào?

**C.** Mỗi thương hiệu có thể cấu hình riêng giao diện quản trị, nhân viên, website và khách hàng.

> **V1** · Tên và logo thương hiệu · **Enhance** · giao diện riêng cho từng ứng dụng

### A1-Q04.10 — Có thể đổi tên và nhận diện thương hiệu không?

**C.** Cho phép đổi tên và nhận diện, lưu phiên bản, xem trước, hẹn lịch áp dụng và khôi phục phiên bản cũ.

> **Enhance**

### A1-Q04.11 — Có thể tạo thương hiệu trước khi có chi nhánh không?

**A.** Có. Thương hiệu có thể tồn tại ở trạng thái nháp khi chưa có chi nhánh. Lý do là thương hiệu có thể kinh doanh online trước khi mở cửa hàng vật lý.

> **V1**

### A1-Q04.12 — Khi nào được xóa vĩnh viễn thương hiệu?

**C.** Chỉ được xóa vĩnh viễn bản nháp chưa phát sinh dữ liệu nghiệp vụ. Các trường hợp khác chỉ được lưu trữ.

> **V1**

## A1-Q05 — Thương hiệu và chi nhánh (đã chốt) · **V1 + Enhance**

```text
Mây Coffee
├── Online Store (Virtual)
│   ├── Website
│   └── Mobile App
└── Quận 1 (Physical)
    ├── Website
    └── QR Order

Đơn #1001
├── Sales Channel       Website
├── Selling Branch      Online Store
├── Fulfillment Branch  Quận 1
└── Service Mode        Delivery
```

Ví dụ điều phối theo cấu hình. Thương hiệu có thể bán online mà chưa mở cửa hàng vật lý. Website là kênh bán. Chi nhánh trực tuyến ghi nhận giao dịch và có thể giao chi nhánh vật lý làm món.

### A1-Q05.1 — Một thương hiệu có bao nhiêu chi nhánh?

**B.** Một thương hiệu có thể có nhiều chi nhánh, không giới hạn ở cấp nghiệp vụ.

> **V1**

### A1-Q05.2 — Một chi nhánh thuộc bao nhiêu thương hiệu?

**A.** Mỗi chi nhánh thuộc đúng một thương hiệu tại một thời điểm.

> **V1**

### A1-Q05.3 — Thương hiệu online bán thế nào?

**B.** Hỗ trợ chi nhánh vật lý và trực tuyến, mỗi giao dịch bán thuộc một chi nhánh.

> **V1** · Gắn giao dịch với chi nhánh thực · **Enhance** · chi nhánh ảo

### A1-Q05.4 — Bật bán online khi chưa có chi nhánh thế nào?

**C.** Cho chọn tự tạo hoặc thiết lập thủ công chi nhánh trực tuyến khi kích hoạt.

> **Enhance**

### A1-Q05.5 — Có bao nhiêu hình thức phục vụ?

**B.** Cho phép bật tắt độc lập nhiều hình thức phục vụ.

> **V1** · Tại chỗ và mang đi · **Enhance** · hình thức khác

### A1-Q05.6 — Nhận đơn qua bao nhiêu kênh?

**B.** Hỗ trợ nhiều kênh với cấu hình và trạng thái riêng.

> **Enhance**

### A1-Q05.7 — Phân nhóm thế nào?

**C.** Cho phép một chi nhánh thuộc nhiều nhóm tùy chọn.

> **Enhance**

### A1-Q05.8 — Ai tạo chi nhánh sau khởi tạo?

**B.** Organization Admin và Brand Admin được cấp quyền.

> **V1**

### A1-Q05.9 — Branch Manager quản lý phạm vi nào?

**C.** Quản lý nhiều chi nhánh được giao thuộc nhiều thương hiệu trong cùng doanh nghiệp.

> **V1**

### A1-Q05.10 — Cấu hình thời gian thế nào?

**C.** Cấu hình theo ngày, khung giờ, kênh, hình thức phục vụ, ngày lễ, xuyên đêm và đặt trước.

> **V1** · Lịch mở cửa theo tuần · **Enhance** · lịch theo kênh, ngày đặc biệt và đặt trước

### A1-Q05.11 — Xác định ngày kinh doanh thế nào?

**B.** Cho phép cấu hình mốc kết thúc ngày kinh doanh riêng mỗi chi nhánh. Mốc mới áp dụng từ ngày kinh doanh kế tiếp (BR-556).

> **V1**

### A1-Q05.12 — Ai điều phối đơn online?

**C.** Cho phép cấu hình khách chọn, hệ thống tự động và nhân viên điều phối.

> **Enhance**

### A1-Q05.13 — Có tách nơi bán và thực hiện không?

**B.** Mặc định cùng chi nhánh, cho phép tách chi nhánh bán và thực hiện theo quy trình cấu hình.

> **V1** · Cùng chi nhánh xử lý · **Enhance** · chi nhánh khác thực hiện

### A1-Q05.14 — Đổi loại chi nhánh được không?

**C.** Cho chuyển hai chiều vật lý và trực tuyến sau kiểm tra điều kiện, phê duyệt và giữ lịch sử.

> **Enhance**

### A1-Q05.15 — Có chuyển thương hiệu không?

**C.** Cho chuyển trong cùng doanh nghiệp với phê duyệt, hẹn lịch, kiểm tra dữ liệu liên quan và giữ lịch sử.

> **Enhance**

### A1-Q05.16 — Theo dõi trạng thái nào?

**C.** Tách trạng thái quản trị, vận hành và từng kênh bán.

> **V1** · Trạng thái chi nhánh · **Enhance** · trạng thái riêng theo kênh

### A1-Q05.17 — Tạo chi nhánh thế nào?

**C.** Tạo mới, sao chép, dùng mẫu hoặc nhập dữ liệu.

> **V1** · Tạo thủ công · **Enhance** · sao chép, mẫu và nhập dữ liệu

### A1-Q05.18 — Khi nào được xóa chi nhánh?

**C.** Chỉ xóa vĩnh viễn bản nháp chưa có dữ liệu nghiệp vụ, các trường hợp khác chỉ lưu trữ.

> **V1**

## A1-Q06 — Địa điểm vật lý và chi nhánh (đã chốt) · **V1 + Enhance**

```text
ABC F&B
├── Mây Coffee · M01
│   ├── L01 · Nhận hàng và chế biến
│   └── L02 · Chế biến và giao hàng
└── Lá Tea · T01
    └── L01 · Chế biến
```

L01 là một hồ sơ dùng chung. Với M01, L01 và L02 ngang cấp. Chức năng được xác định theo từng liên kết. Việc dùng chung địa điểm không cấp quyền dùng bếp hay kho.

### A1-Q06.1 — Location có phải đối tượng độc lập không?

**B.** Location là đối tượng độc lập có thể tái sử dụng.

> **V1**

### A1-Q06.2 — Danh mục địa điểm thuộc cấp nào?

**A.** Organization quản lý danh mục địa điểm.

> **V1**

### A1-Q06.3 — Chi nhánh nào được dùng chung địa điểm?

**C.** Nhiều chi nhánh thuộc nhiều thương hiệu trong cùng doanh nghiệp được dùng chung địa điểm.

> **Enhance**

### A1-Q06.4 — Một chi nhánh vật lý có thể liên kết bao nhiêu địa điểm?

**C.** Chi nhánh vật lý được liên kết nhiều địa điểm ngang cấp, không phân biệt chính phụ.

> **V1** · Một địa điểm cho chi nhánh thực · **Enhance** · nhiều địa điểm

### A1-Q06.5 — Khi nào chi nhánh trực tuyến cần địa điểm?

**B.** Chi nhánh trực tuyến không bắt buộc có địa điểm khi khởi tạo. Chỉ yêu cầu địa điểm thực tế khi nghiệp vụ cần.

> **Enhance**

### A1-Q06.6 — Một địa điểm có thể có nhiều chức năng không?

**B.** Cho phép nhiều chức năng đồng thời, cấu hình theo từng liên kết giữa chi nhánh và địa điểm.

> **Enhance**

### A1-Q06.7 — Có quản lý điểm bàn giao bên trong địa điểm không?

**A.** Chỉ dùng địa chỉ chung của địa điểm. Không quản lý riêng các điểm bàn giao bên trong.

> **V1**

### A1-Q06.8 — Các địa điểm có được trùng địa chỉ không?

**C.** Cho phép trùng địa chỉ. Cảnh báo và gợi ý dùng lại địa điểm hiện có trước khi tạo mới.

> **V1** · Cho phép trùng địa chỉ · **Enhance** · gợi ý dùng lại

### A1-Q06.9 — Ai có thể xem địa chỉ?

**C.** Cấu hình hiển thị theo đối tượng và kênh cho khách hàng, nhân viên, tài xế, nhà cung cấp và hệ thống nội bộ.

> **V1** · Giới hạn người xem địa chỉ · **Enhance** · cấu hình chi tiết theo kênh

### A1-Q06.10 — Ai được tạo và quản lý địa điểm?

**B.** Organization Admin và Brand Admin được cấp quyền có thể tạo và quản lý địa điểm.

> **V1**

### A1-Q06.11 — Chi nhánh có thể chuyển địa điểm không?

**C.** Cho phép chuyển địa điểm có phê duyệt, hẹn lịch hiệu lực, kiểm tra đơn liên quan và bảo toàn lịch sử.

> **Enhance**

### A1-Q06.12 — Dùng chung địa điểm có tự động dùng chung tài nguyên không?

**B.** Chỉ chia sẻ thông tin địa điểm. Tài nguyên được quản lý và cấp quyền riêng.

> **V1**

### A1-Q06.13 — Khi địa điểm ngừng hoạt động thì xử lý thế nào?

**B.** Mỗi địa điểm có lịch và trạng thái riêng. Chỉ dừng nghiệp vụ phụ thuộc địa điểm đó. Các kênh có thể phục vụ từ nơi khác vẫn hoạt động.

> **V1** · Dừng nghiệp vụ bị ảnh hưởng · **Enhance** · phục vụ từ nơi khác

### A1-Q06.14 — Khi nào được xóa vĩnh viễn địa điểm?

**C.** Chỉ xóa vĩnh viễn địa điểm chưa từng sử dụng và chưa có dữ liệu nghiệp vụ. Các trường hợp khác chỉ được lưu trữ sau khi xử lý liên kết đang hoạt động.

> **V1**

## A1-Q07 — Kho tổng và kho chi nhánh (đã chốt) · **V1 + Enhance**

Ví dụ cấp nguyên liệu nội bộ trong cùng một chủ thể. Chi nhánh đặt nguyên liệu từ kho tổng bằng yêu cầu điều chuyển. Yêu cầu này khác với đơn mua hàng của nhà cung cấp và nghiệp vụ trừ nguyên liệu khi làm món.

```text
ABC F&B
├── W04 · Kho tổng (L02)
│   ├── Cấp hàng cho W01
│   └── Cấp hàng cho W02
├── M01 · Chi nhánh 01
│   └── W01 · Kho pha chế (L01)
└── M02 · Chi nhánh 02
    └── W02 · Kho pha chế (L03)
```

M01 yêu cầu 10 kg cà phê từ W04. Sau bước duyệt nếu có, W04 xuất 10 kg. W01 nhận 8 kg. Nếu còn đợt giao, 2 kg còn lại vẫn đang chuyển. Nếu bên giao đã giao xong, đưa 2 kg vào xử lý chênh lệch. Khi pha món từ W01, trừ nguyên liệu tại W01, không trừ lần nữa ở W04.

Ví dụ trước đây trừ hai kho cho cùng một ly đã bị loại theo A1-Q07.13. Cấu hình nguồn tại A1-Q07.14 phải cho ra một kho duy nhất cho mỗi món. Các món khác nhau trong một đơn có thể dùng các kho khác nhau.

### A1-Q07.1 — Kho thuộc cấp quản lý nào?

**C.** Organization quản lý kho và cấp quyền sử dụng cho từng đơn vị.

> **V1**

### A1-Q07.2 — Một doanh nghiệp có thể có bao nhiêu kho tổng?

**B.** Cho phép nhiều kho tổng theo khu vực hoặc nhu cầu vận hành.

> **Enhance**

### A1-Q07.3 — Một chi nhánh dùng được bao nhiêu kho?

**C.** Chi nhánh có thể dùng nhiều kho ngang cấp. Nguồn trừ tồn do cấu hình nghiệp vụ xác định.

> **V1** · Một kho xuất cho mỗi chi nhánh · **Enhance** · nhiều kho xuất

### A1-Q07.4 — Nhiều chi nhánh có được dùng chung kho không?

**C.** Các chi nhánh thuộc nhiều thương hiệu trong cùng doanh nghiệp có thể dùng chung kho theo quyền.

> **Enhance**

### A1-Q07.5 — Kho vật lý liên kết với địa điểm thế nào?

**A.** Mỗi kho vật lý thuộc một Location. Một Location có thể có nhiều kho.

> **V1**

### A1-Q07.6 — Có quản lý khu vực lưu trữ trong kho không?

**B.** Cho phép thiết lập khu vực lưu trữ tùy chọn trong kho.

> **Enhance**

### A1-Q07.7 — Chi nhánh có bắt buộc có kho riêng không?

**C.** Không. Chi nhánh có thể hoạt động mà không bật quản lý tồn kho. Khi bật, có thể dùng kho riêng hoặc kho chung theo quyền.

> **V1** · Tùy chọn quản lý tồn kho tại chi nhánh · **Enhance** · kho dùng chung

### A1-Q07.8 — Chi nhánh trực tuyến dùng kho nào?

**C.** Chi nhánh trực tuyến có thể dùng kho riêng, kho chung hoặc kho của đơn vị thực hiện.

> **Enhance**

### A1-Q07.9 — Một kho có quản lý hàng cho nhiều chủ thể kinh doanh không?

**A.** Mỗi kho chỉ quản lý hàng thuộc một chủ thể kinh doanh tại một thời điểm.

> **V1**

### A1-Q07.10 — Ai được tạo và quản lý kho?

**C.** Organization Admin và người được cấp quyền quản lý kho tương ứng.

> **V1**

### A1-Q07.11 — Một thủ kho có thể quản lý nhiều kho không?

**C.** Warehouse Manager có thể quản lý nhiều kho được phân công.

> **V1**

### A1-Q07.12 — Phân quyền kho chi tiết đến đâu?

**B.** Phân quyền riêng cho từng thao tác kho.

> **V1**

### A1-Q07.13 — Một món có thể trừ nguyên liệu từ nhiều kho không?

**A.** Không. Toàn bộ nguyên liệu của một món phải được trừ từ cùng một kho.

> **V1**

### A1-Q07.14 — Khi nơi bán và nơi thực hiện khác nhau, dùng kho nào?

**C.** Mặc định theo chi nhánh thực hiện. Cho phép cấu hình nguồn khác theo nguyên liệu và nghiệp vụ thực tế, tuân thủ nguyên tắc một món trừ từ một kho.

> **V1** · Trừ kho chi nhánh · **Enhance** · quy tắc chọn kho

### A1-Q07.15 — Xử lý thiếu nguyên liệu thế nào?

**C.** Cấu hình chặn, cảnh báo hoặc cho phép tồn âm theo quyền, theo từng kho và nguyên liệu.

> **V1** · Chặn xuất kho và điều chuyển, cảnh báo khi bán (BR-740) · **Enhance** · cấu hình tồn âm

### A1-Q07.16 — Có thể giữ trước những loại hàng nào?

**C.** Cho giữ trước nguyên vật liệu và thành phẩm theo nghiệp vụ.

> **Enhance**

### A1-Q07.17 — Hỗ trợ điều chuyển theo những hướng nào?

**C.** Cho phép điều chuyển giữa các kho được cấp quyền cùng doanh nghiệp, kể cả kho ngang cấp. Áp dụng kiểm soát riêng khi khác chủ thể.

> **V1** · Chuyển từ kho tổng về chi nhánh và chuyển tồn khỏi chi nhánh khi đóng quán (BR-590), trong cùng chủ thể pháp lý (BR-761) · **Enhance** · tuyến khác

### A1-Q07.18 — Kiểm soát điều chuyển kho thế nào?

**C.** Hỗ trợ yêu cầu cấp hàng, phê duyệt theo cấu hình, xuất, vận chuyển, nhận từng phần, xử lý chênh lệch và hoàn tất.

> **V1** · Yêu cầu, xuất, nhận và đối chiếu chênh lệch · **Enhance** · duyệt tùy chỉnh và nhận từng phần

### A1-Q07.19 — Theo dõi những trạng thái tồn nào?

**C.** Theo dõi tồn thực tế, khả dụng, giữ trước, đang chuyển, chờ kiểm tra, hư hỏng và hết hạn.

> **V1** · Tồn thực tế, khả dụng và đang chuyển · **Enhance** · trạng thái khác

### A1-Q07.20 — Khi nào được xóa kho?

**C.** Chỉ xóa vĩnh viễn kho chưa phát sinh dữ liệu nghiệp vụ. Các trường hợp khác phải xử lý tồn, chứng từ và liên kết trước khi lưu trữ.

> **V1**

### A1-Q07.21 — Khi tạo chi nhánh có bật quản lý kho, thiết lập kho thế nào?

**C.** Cho phép chọn tự động tạo kho mới hoặc liên kết kho hiện có theo quyền.

> **V1** · Gắn kho có sẵn · **Enhance** · tự tạo kho

### A1-Q07.22 — Chi nhánh được cấu hình những kho tổng nào để cấp hàng?

**C.** Cấu hình nhiều kho tổng cung ứng cho từng chi nhánh, có thứ tự ưu tiên và phạm vi nguyên liệu.

> **Enhance**

### A1-Q07.23 — Chi nhánh có được mua trực tiếp từ nhà cung cấp bên ngoài không?

**C.** Cấu hình quyền mua trực tiếp từ nhà cung cấp theo từng chi nhánh và nguyên liệu.

> **V1** · Ghi nhận nhập mua · **Enhance** · quy tắc nguồn mua theo nguyên liệu

### A1-Q07.24 — Tạo yêu cầu cấp hàng nội bộ bằng cách nào?

**C.** Hỗ trợ tạo thủ công, gợi ý số lượng, tự tạo phiếu nháp và tự gửi yêu cầu.

> **V1** · Yêu cầu cấp hàng thủ công · **Enhance** · gợi ý và tự động hóa

### A1-Q07.25 — Có hỗ trợ đặt hàng định kỳ không?

**B.** Hỗ trợ đặt hàng theo ngày, tuần, tháng hoặc các ngày cụ thể trong tuần.

> **Enhance**

### A1-Q07.26 — Khi kho tổng không đủ hàng thì xử lý thế nào?

**C.** Cho cấp một phần, giữ phần thiếu để cấp bổ sung hoặc điều phối từ kho tổng khác đủ điều kiện.

> **V1** · Ghi nhận phần thiếu · **Enhance** · cấp nhiều đợt hoặc chuyển nguồn

### A1-Q07.27 — Hạn mức yêu cầu cấp hàng được áp dụng thế nào?

**C.** Cấu hình hạn mức theo chi nhánh, nguyên liệu và thời gian. Vượt hạn mức phải được phê duyệt.

> **Enhance**

### A1-Q07.28 — Chi nhánh có được trả nguyên liệu về kho tổng không?

**B.** Cho phép trả hàng về kho tổng, ghi nhận lý do, tình trạng nguyên liệu, kiểm tra chất lượng và xác nhận nhận lại.

> **Enhance**

#### Ví dụ quan hệ cung ứng

```text
W01 · Kho chi nhánh
├── Cà phê  ── CW01 (1), CW02 (2)
└── Trái cây ── Nhà cung cấp địa phương nếu được phép
```

Các số thể hiện thứ tự ưu tiên cấp hàng. Liên kết cung ứng xác định nơi W01 yêu cầu bổ sung nguyên liệu. Kho trừ tồn cho từng món vẫn theo A1-Q07.13–14.

### A1-Q07.29 — Có tạo cấp kho tổng riêng biệt không?

**B.** Không, tất cả Warehouse ngang cấp, kho tổng được xác định thông qua chức năng và quan hệ cung ứng.

> **V1**

### A1-Q07.30 — Một Warehouse có thể đảm nhiệm nhiều chức năng đồng thời không?

**B.** Cho phép một kho có nhiều chức năng, cấu hình độc lập theo nhu cầu vận hành.

> **Enhance**

```text
W01 ── cấp hàng cho W02
  └── phục vụ bán hàng tại CN01
W02 ── phục vụ bán hàng tại CN02
```

W01 và W02 ngang cấp. Đường nối thể hiện chức năng và quan hệ cung ứng.

## A1-Q08 — Bếp trung tâm và đơn vị sản xuất · **Enhance**

### A1-Q08.1 — Có bắt buộc doanh nghiệp phải tạo đơn vị sản xuất không?

**C.** Hoàn toàn tùy chọn theo nhu cầu quản lý sản xuất.

> **Enhance**

### A1-Q08.2 — Đơn vị sản xuất được quản lý ở cấp nào?

**C.** Thuộc Organization và liên kết với các Brand, Branch được phép phục vụ.

> **Enhance**

### A1-Q08.3 — Bếp trung tâm có phải một loại đối tượng riêng biệt không?

**B.** Sử dụng chung Production Unit, phân biệt bằng chức năng và phạm vi phục vụ.

> **Enhance**

### A1-Q08.4 — Một doanh nghiệp có thể có bao nhiêu đơn vị sản xuất?

**C.** Nhiều đơn vị, tùy nhu cầu vận hành.

> **Enhance**

### A1-Q08.5 — Có hỗ trợ đơn vị sản xuất ngay tại chi nhánh không?

**B.** Hỗ trợ cả bếp trung tâm độc lập và đơn vị sản xuất tại chi nhánh.

> **Enhance**

### A1-Q08.6 — Một Production Unit có thể phục vụ nhiều thương hiệu không?

**B.** Nhiều thương hiệu thuộc cùng doanh nghiệp, theo phạm vi được cấp quyền.

> **Enhance**

### A1-Q08.7 — Một Production Unit có thể hoạt động tại bao nhiêu địa điểm vật lý?

**A.** Một địa điểm tại một thời điểm.

> **Enhance**

### A1-Q08.8 — Một địa điểm có thể chứa nhiều Production Unit không?

**B.** Có, mỗi đơn vị được quản lý độc lập.

> **Enhance**

### A1-Q08.9 — Production Unit liên kết với chủ thể pháp lý như thế nào?

**C.** Có một chủ thể pháp lý chịu trách nhiệm tại một thời điểm, hỗ trợ thay đổi và lưu lịch sử.

> **Enhance**

### A1-Q08.10 — Production Unit có được trực tiếp bán hàng không?

**B.** Hoạt động bán hàng được thực hiện thông qua Branch liên kết, kể cả khi cùng địa điểm.

> **Enhance**

### A1-Q08.11 — Production Unit có bắt buộc phải có kho riêng không?

**C.** Có thể tạo kho riêng hoặc sử dụng kho hiện có được cấp quyền.

> **Enhance**

### A1-Q08.12 — Một Production Unit có thể liên kết bao nhiêu kho?

**C.** Nhiều kho, cấu hình theo mục đích sử dụng.

> **Enhance**

### A1-Q08.13 — Một lệnh sản xuất có thể lấy nguyên liệu từ nhiều kho không?

**B.** Được lấy từ nhiều kho đã cấp quyền, ghi nhận nguồn xuất theo từng nguyên liệu.

> **Enhance**

### A1-Q08.14 — Kết quả sản xuất được nhập vào đâu?

**C.** Cho phép cấu hình kho nhận theo sản phẩm và lệnh sản xuất, có thể trùng kho nguyên liệu.

> **Enhance**

### A1-Q08.15 — Nếu kho nguyên liệu nằm tại địa điểm khác với đơn vị sản xuất thì xử lý thế nào?

**B.** Phải điều chuyển và xác nhận nhận hàng trước khi đưa vào sản xuất.

> **Enhance**

### A1-Q08.16 — Hệ thống cho phép sản xuất những loại hàng hóa nào?

**C.** Nguyên liệu đã sơ chế, bán thành phẩm, thành phẩm và sản phẩm đóng gói.

> **Enhance**

### A1-Q08.17 — Các đơn vị sản xuất có thể cung ứng cho nhau không?

**B.** Được phép cung ứng cho cả chi nhánh và đơn vị sản xuất khác thông qua kho.

> **Enhance**

### A1-Q08.18 — Một chi nhánh có thể nhận sản phẩm từ nhiều đơn vị sản xuất không?

**C.** Nhiều đơn vị, cấu hình theo sản phẩm, phạm vi cung ứng và độ ưu tiên.

> **Enhance**

### A1-Q08.19 — Nhu cầu sản xuất được hình thành từ đâu?

**C.** Thủ công, yêu cầu cấp hàng, kế hoạch định kỳ, mức tồn và dự báo nhu cầu.

> **Enhance**

### A1-Q08.20 — Có cho phép một nhân viên làm việc tại nhiều đơn vị sản xuất không?

**B.** Cho phép nhiều đơn vị, phân quyền riêng theo từng đơn vị và nghiệp vụ.

> **Enhance**

### A1-Q08.21 — Khi một Production Unit tạm ngừng hoạt động, hệ thống xử lý thế nào?

**C.** Dừng phát hành lệnh sản xuất mới tại đơn vị đó, xử lý riêng các lệnh đang thực hiện và cho phép điều phối sang đơn vị khác đủ điều kiện.

> **Enhance**

### A1-Q08.22 — Có cho phép xóa đơn vị sản xuất không?

**C.** Chỉ xóa bản nháp chưa phát sinh dữ liệu nghiệp vụ. Các trường hợp còn lại sử dụng ngừng hoạt động hoặc lưu trữ và giữ lịch sử.

> **Enhance**

#### Ví dụ luồng hàng tại L01

```text
W01 · Kho khô ──┐
                ├── PU01 · Xưởng bánh ── W03 · Kho thành phẩm
W02 · Kho lạnh ─┘                        ├── CN01 · Bán hàng
                                         └── PU02 · Chế biến tiếp
```

Một lệnh sản xuất có thể lấy từ W01 và W02. Mỗi món bán tại CN01 vẫn trừ từ một kho theo A1-Q07.13. Nguyên liệu từ địa điểm khác phải được điều chuyển và xác nhận nhận hàng trước khi sử dụng.

## A1-Q09 — Nhượng quyền thương hiệu · **Enhance**

### A1-Q09.1 — Hệ thống sử dụng mô hình nhượng quyền nào?

**C.** Một thương hiệu gốc, cho phép cấp quyền sử dụng cho Organization khác.

> **Enhance**

### A1-Q09.2 — Có bắt buộc mọi doanh nghiệp sử dụng chức năng nhượng quyền không?

**B.** Nhượng quyền hoàn toàn tùy chọn.

> **Enhance**

### A1-Q09.3 — Một doanh nghiệp có thể đồng thời là bên nhượng quyền và bên nhận quyền không?

**B.** Một doanh nghiệp có thể vừa nhượng quyền vừa nhận quyền tùy theo thương hiệu và thỏa thuận.

> **Enhance**

### A1-Q09.4 — Một doanh nghiệp có thể nhận nhượng quyền từ nhiều chủ thương hiệu không?

**C.** Nhiều thương hiệu từ nhiều doanh nghiệp khác nhau.

> **Enhance**

### A1-Q09.5 — Một thương hiệu có thể đồng thời có chi nhánh tự vận hành và chi nhánh nhượng quyền không?

**B.** Một thương hiệu có thể có cả chi nhánh tự vận hành và nhượng quyền. Ghi nhận hình thức vận hành từng chi nhánh.

> **Enhance**

### A1-Q09.6 — Có hỗ trợ nhượng quyền thứ cấp không?

**C.** Chỉ cho nhượng quyền thứ cấp khi được cấp quyền rõ ràng, giới hạn phạm vi, thời gian và số cấp trong quyền gốc.

> **Enhance**

### A1-Q09.7 — Có bắt buộc tạo Franchise Agreement trên hệ thống không?

**B.** Có, phải tồn tại thỏa thuận hợp lệ trước khi kích hoạt quyền nhượng quyền.

> **Enhance**

### A1-Q09.8 — Một thỏa thuận có thể bao gồm bao nhiêu thương hiệu?

**C.** Một thỏa thuận khung có thể chứa nhiều nhóm điều khoản, mỗi nhóm quản lý một thương hiệu độc lập.

> **Enhance**

### A1-Q09.9 — Một thỏa thuận có thể áp dụng cho bao nhiêu chi nhánh?

**C.** Một hoặc nhiều chi nhánh, cho phép bổ sung trong thời gian hiệu lực theo điều kiện đã cấu hình.

> **Enhance**

### A1-Q09.10 — Có quản lý chủ thể pháp lý tham gia thỏa thuận không?

**C.** Lưu doanh nghiệp, chủ thể pháp lý ký kết của từng bên, người đại diện, hồ sơ đính kèm, phiên bản và lịch sử thay đổi.

> **Enhance**

### A1-Q09.11 — Có giới hạn phạm vi nhượng quyền không?

**C.** Cấu hình theo thương hiệu, địa lý, số lượng chi nhánh, loại hình kinh doanh, kênh bán và thời gian.

> **Enhance**

### A1-Q09.12 — Có hỗ trợ nhượng quyền độc quyền theo khu vực không?

**C.** Cấu hình cảnh báo, chặn hoặc duyệt ngoại lệ khi phạm vi độc quyền chồng lấn theo điều khoản.

> **Enhance**

### A1-Q09.13 — Khi mở chi nhánh nhượng quyền mới, ai có quyền phê duyệt?

**C.** Cấu hình theo thỏa thuận, cho phép tự kích hoạt trong phạm vi hoặc yêu cầu phê duyệt. Luôn kiểm tra giới hạn.

> **Enhance**

### A1-Q09.14 — Ai quản lý hoạt động hằng ngày của chi nhánh nhượng quyền?

**C.** Bên nhận quyền quản lý chính, bên nhượng quyền có các quyền giám sát hoặc can thiệp được cấp cụ thể.

> **Enhance**

### A1-Q09.15 — Ai quản lý nhân viên của chi nhánh nhượng quyền?

**C.** Bên nhận quyền tạo và quản lý, bên nhượng quyền có thể được cấp quyền kiểm tra đào tạo, chứng nhận và tuân thủ.

> **Enhance**

### A1-Q09.16 — Chủ thương hiệu được kiểm soát những nội dung nào?

**C.** Cấu hình quyền kiểm soát độc lập cho từng nhóm nghiệp vụ.

> **Enhance**

### A1-Q09.17 — Các tiêu chuẩn của thương hiệu được áp dụng thế nào?

**C.** Mỗi tiêu chuẩn có chính sách riêng gồm bắt buộc, điều chỉnh trong giới hạn, yêu cầu phê duyệt, khuyến nghị hoặc tự quản lý.

> **Enhance**

### A1-Q09.18 — Khi chủ thương hiệu cập nhật tiêu chuẩn, hệ thống đồng bộ thế nào?

**C.** Hỗ trợ phiên bản, ngày hiệu lực, phạm vi áp dụng, xác nhận triển khai và ngoại lệ được duyệt.

> **Enhance**

### A1-Q09.19 — Chi nhánh nhượng quyền có được bán sản phẩm riêng không?

**C.** Thỏa thuận có thể cấm, cho phép hoặc yêu cầu duyệt sản phẩm riêng.

> **Enhance**

### A1-Q09.20 — Bên nhượng quyền được xem dữ liệu nào của bên nhận quyền?

**C.** Mặc định không chia sẻ. Cấp quyền chi tiết theo thương hiệu, chi nhánh, loại dữ liệu, hành động và thời gian.

> **Enhance**

### A1-Q09.21 — Bên nhượng quyền có được xem thông tin chi tiết khách hàng không?

**C.** Mặc định chỉ xem dữ liệu tổng hợp khi được cấp quyền báo cáo. Truy cập thông tin định danh cần phạm vi cho phép riêng và đáp ứng điều kiện xử lý dữ liệu áp dụng.

> **Enhance**

### A1-Q09.22 — Chương trình thành viên được quản lý ở cấp nào?

**C.** Hỗ trợ chương trình riêng, chương trình toàn thương hiệu và kết hợp cả hai.

> **Enhance**

### A1-Q09.23 — Báo cáo doanh thu toàn thương hiệu được tổng hợp thế nào?

**C.** Cho phép xem riêng và tổng hợp các chi nhánh tự vận hành, nhượng quyền và toàn mạng lưới theo quyền truy cập, tránh tính trùng.

> **Enhance**

### A1-Q09.24 — Bên nhận quyền có bắt buộc nhập nguyên liệu từ bên nhượng quyền không?

**C.** Cấu hình nghĩa vụ nhập hàng theo nguyên liệu, nhóm nguyên liệu, sản phẩm và thỏa thuận.

> **Enhance**

### A1-Q09.25 — Khi chi nhánh nhượng quyền đặt hàng từ kho của doanh nghiệp khác, hệ thống xử lý thế nào?

**C.** Hỗ trợ nhiều hình thức cung ứng theo quan hệ được thiết lập, gồm mua bán, ký gửi hoặc hình thức được cấu hình phù hợp. Theo dõi riêng chứng từ và tồn kho của từng bên.

> **Enhance**

### A1-Q09.26 — Bên nhận quyền có thể tự tổ chức kho tổng và bếp trung tâm riêng không?

**C.** Bên nhận quyền có thể tổ chức kho tổng và bếp trung tâm riêng trong phạm vi tiêu chuẩn thương hiệu và thỏa thuận.

> **Enhance**

### A1-Q09.27 — Hệ thống có quản lý phí nhượng quyền không?

**C.** Hỗ trợ nhiều loại phí, công thức và chu kỳ tính phí.

> **Enhance**

### A1-Q09.28 — Có quản lý đối soát và công nợ nhượng quyền không?

**C.** Hỗ trợ kỳ đối soát, xác nhận hai bên, điều chỉnh, khiếu nại, công nợ và lịch sử thanh toán.

> **Enhance**

### A1-Q09.29 — Thỏa thuận nhượng quyền có những trạng thái nào?

**C.** Hỗ trợ bản nháp, chờ phê duyệt, đã phê duyệt, chờ hiệu lực, đang hiệu lực, tạm đình chỉ có thể kích hoạt lại, hết hạn, chấm dứt trước hạn, bị từ chối và đã hủy trước hiệu lực.

> **Enhance**

### A1-Q09.30 — Có quản lý gia hạn và thay đổi điều khoản không?

**C.** Hỗ trợ phụ lục, phiên bản, gia hạn, ngày hiệu lực và lưu lịch sử đầy đủ.

> **Enhance**

### A1-Q09.31 — Khi phát sinh vi phạm tại một chi nhánh, phạm vi đình chỉ được xác định thế nào?

**C.** Cho phép đình chỉ theo chi nhánh, chức năng, thương hiệu hoặc thỏa thuận tùy phạm vi được phép.

> **Enhance**

### A1-Q09.32 — Khi thỏa thuận hết hiệu lực hoặc chấm dứt, chi nhánh được xử lý thế nào?

**C.** Thu hồi quyền sử dụng thương hiệu, xử lý các nghiệp vụ còn tồn đọng, bảo toàn lịch sử và cho phép chuyển sang thương hiệu hợp lệ khác.

> **Enhance**

### A1-Q09.33 — Dữ liệu sau khi kết thúc nhượng quyền được xử lý thế nào?

**C.** Giữ lịch sử theo chính sách lưu trữ, thu hồi quyền truy cập vận hành và giới hạn quyền tra cứu phục vụ đối soát, kiểm tra hoặc nghĩa vụ còn tồn tại.

> **Enhance**

#### Ví dụ vận hành

```text
A · Mây Group
├── M01 · Mây Coffee (CN01, CN02)
└── F01 · B được dùng M01 tại CN03 và CN04

B · An Phú
├── CN03, CN04 · M01 theo F01
└── CN05 · B01 thuộc B
```

B vận hành cả ba chi nhánh. F01 không cấp quyền trên CN05. Quyền xem báo cáo bán hàng không cấp quyền truy cập kho hay biến B thành đồng sở hữu M01.

## A1-Q10 — Đồng sở hữu và góp vốn · **Enhance**

### A1-Q10.1 — Có bắt buộc doanh nghiệp phải sử dụng chức năng quản lý góp vốn không?

**B.** Quản lý góp vốn là tùy chọn, có thể kích hoạt khi cần.

> **Enhance**

### A1-Q10.2 — Một doanh nghiệp có thể có nhiều chủ sở hữu không?

**B.** Mỗi doanh nghiệp có thể có nhiều chủ sở hữu.

> **Enhance**

### A1-Q10.3 — Hệ thống quản lý sở hữu và góp vốn theo mô hình nào?

**C.** Tách hồ sơ sở hữu và thỏa thuận góp vốn, cho phép xác định phạm vi riêng.

> **Enhance**

### A1-Q10.4 — Những đối tượng nào có thể tham gia góp vốn?

**C.** Cá nhân, hộ kinh doanh, doanh nghiệp và các bên tham gia khác, kể cả khi chưa có tài khoản trên hệ thống.

> **Enhance**

### A1-Q10.5 — Có bắt buộc người góp vốn phải có tài khoản đăng nhập không?

**B.** Người góp vốn không bắt buộc có tài khoản. Cho phép liên kết tài khoản sau khi có nhu cầu truy cập.

> **Enhance**

### A1-Q10.6 — Hệ thống cho phép góp vốn vào những phạm vi nào?

**C.** Hỗ trợ phạm vi độc lập theo doanh nghiệp, chủ thể pháp lý, thương hiệu, chi nhánh, nhóm chi nhánh, kho, đơn vị sản xuất và dự án.

> **Enhance**

### A1-Q10.7 — Một thỏa thuận góp vốn có thể bao gồm nhiều đối tượng không?

**C.** Một thỏa thuận có thể bao gồm nhiều đối tượng với phạm vi và nguyên tắc phân bổ riêng.

> **Enhance**

### A1-Q10.8 — Một chi nhánh có thể tồn tại nhiều thỏa thuận góp vốn đồng thời không?

**C.** Một chi nhánh có thể có nhiều thỏa thuận đồng thời nhưng phải kiểm soát phạm vi, thứ tự phân bổ và quyền lợi chồng lấn.

> **Enhance**

### A1-Q10.9 — Có hỗ trợ nhiều doanh nghiệp cùng góp vốn vào một hoạt động kinh doanh không?

**C.** Có thể tạo Organization mới hoặc quản lý bằng thỏa thuận hợp tác với một đơn vị vận hành được xác định.

> **Enhance**

### A1-Q10.10 — Hỗ trợ những hình thức góp vốn nào?

**C.** Phân loại tiền, thiết bị, hàng hóa, quyền sử dụng tài sản, tài sản trí tuệ, công sức và đóng góp khác theo bản chất và thỏa thuận.

> **Enhance**

### A1-Q10.11 — Tài sản đóng góp được định giá như thế nào?

**C.** Ghi nhận giá trị đề xuất, giá trị được phê duyệt, phương pháp định giá, hồ sơ chứng minh và lịch sử điều chỉnh.

> **Enhance**

### A1-Q10.12 — Có hỗ trợ góp vốn nhiều đợt không?

**C.** Hỗ trợ nhiều đợt, lịch góp vốn, thời hạn, số tiền còn thiếu, nhắc hạn và trạng thái quá hạn.

> **Enhance**

### A1-Q10.13 — Khi người góp vốn chưa góp đủ, quyền lợi được tính như thế nào?

**C.** Cấu hình quyền lợi khi chưa góp đủ theo thỏa thuận, bao gồm điều kiện kích hoạt.

> **Enhance**

### A1-Q10.14 — Có bắt buộc xác nhận giao dịch góp vốn không?

**C.** Hỗ trợ quy trình xác nhận một hoặc nhiều bên, chứng từ đính kèm, đối chiếu và lịch sử phê duyệt.

> **Enhance**

### A1-Q10.15 — Tỷ lệ sở hữu được xác định như thế nào?

**C.** Tính tỷ lệ sở hữu theo vốn thực góp, vốn cam kết hoặc tỷ lệ độc lập theo hồ sơ sở hữu.

> **Enhance**

### A1-Q10.16 — Có bắt buộc tỷ lệ chia lợi nhuận bằng tỷ lệ sở hữu không?

**B.** Cấu hình tỷ lệ chia lợi nhuận độc lập với tỷ lệ sở hữu.

> **Enhance**

### A1-Q10.17 — Hệ thống kiểm soát tổng tỷ lệ như thế nào?

**C.** Kiểm soát riêng theo từng loại quyền, phạm vi và thời gian hiệu lực. Cho phép phần chưa phân bổ hoặc giữ lại khi phù hợp.

> **Enhance**

### A1-Q10.18 — Có hỗ trợ phân chia lợi nhuận theo nhiều phương pháp không?

**C.** Hỗ trợ nhiều phương pháp và thứ tự phân bổ lợi nhuận.

> **Enhance**

### A1-Q10.19 — Khi kinh doanh thua lỗ, hệ thống xử lý phân bổ như thế nào?

**C.** Cấu hình riêng nguyên tắc phân bổ lỗ, hạn mức, điều kiện và xử lý lỗ lũy kế theo thỏa thuận.

> **Enhance**

### A1-Q10.20 — Khi tỷ lệ thay đổi giữa kỳ, áp dụng phương pháp nào?

**C.** Khi thay đổi giữa kỳ, cho phép cấu hình theo ngày, kết quả thực tế từng giai đoạn, tỷ lệ cuối kỳ hoặc quy tắc đã phê duyệt.

> **Enhance**

### A1-Q10.21 — Người góp vốn có tự động nhận quyền quản trị hệ thống không?

**C.** Góp vốn không tự động cấp quyền quản trị. Quyền truy cập và quyền quản trị được cấp riêng.

> **Enhance**

### A1-Q10.22 — Có cần giao diện riêng dành cho nhà đầu tư không?

**C.** Có không gian dành riêng cho nhà đầu tư trong hệ thống, có thể tích hợp vào Owner App hoặc Management Portal.

> **Enhance**

### A1-Q10.23 — Người góp vốn được phép xem những dữ liệu nào?

**C.** Cấu hình quyền xem theo phạm vi đầu tư, loại dữ liệu, mức độ chi tiết, hành động và thời gian.

> **Enhance**

### A1-Q10.24 — Có hỗ trợ biểu quyết giữa các chủ sở hữu và bên góp vốn không?

**C.** Hỗ trợ nhiều cơ chế biểu quyết tùy thỏa thuận.

> **Enhance**

### A1-Q10.25 — Những nghiệp vụ nào có thể yêu cầu phê duyệt từ các bên góp vốn?

**C.** Cấu hình phê duyệt của các bên góp vốn theo nghiệp vụ, phạm vi, giá trị giao dịch và điều kiện.

> **Enhance**

### A1-Q10.26 — Có bắt buộc tạo thỏa thuận góp vốn khi quản lý nhiều bên tham gia không?

**B.** Có, cần hồ sơ thỏa thuận hoặc hồ sơ sở hữu làm căn cứ ghi nhận quyền lợi.

> **Enhance**

### A1-Q10.27 — Thỏa thuận góp vốn có những trạng thái nào?

**C.** Hỗ trợ bản nháp, chờ phê duyệt, đã phê duyệt, chờ hiệu lực, đang hiệu lực, tạm đình chỉ có thể kích hoạt lại, hết hạn, chấm dứt trước hạn, hoàn thành, từ chối và hủy trước hiệu lực.

> **Enhance**

### A1-Q10.28 — Có cho phép thay đổi vốn góp và tỷ lệ sở hữu trong quá trình hoạt động không?

**C.** Hỗ trợ tăng vốn, giảm vốn, điều chỉnh tỷ lệ, bổ sung thành viên, phiên bản, phê duyệt và ngày hiệu lực. Bảo toàn dữ liệu kỳ đã chốt.

> **Enhance**

### A1-Q10.29 — Có quản lý việc rút vốn và kết thúc hợp tác không?

**C.** Hỗ trợ yêu cầu rút vốn, phê duyệt, xác định giá trị, nghĩa vụ còn lại, lịch thanh toán và hoàn tất.

> **Enhance**

### A1-Q10.30 — Khi người góp vốn rời khỏi thỏa thuận, dữ liệu được xử lý thế nào?

**C.** Kết thúc quyền lợi theo ngày hiệu lực, thu hồi quyền truy cập liên quan, giữ lịch sử và cho phép tra cứu giới hạn phục vụ đối soát.

> **Enhance**

#### Ví dụ phạm vi đầu tư

```text
An Phú
├── CN03 · G01
│   ├── An Phú · Cam kết và đã góp 600 triệu đồng
│   ├── Lan · Cam kết 400 triệu, đã góp 200 triệu đồng
│   └── Minh · Quản lý chi nhánh
└── CN04 · Ngoài phạm vi G01
```

Lan chiếm 40% vốn cam kết và 25% vốn thực góp. Nếu tỷ lệ hưởng lợi 35% đã có hiệu lực, Lan được phân bổ 35 triệu trong 100 triệu đồng đã duyệt chia. Theo dõi riêng khoản thực trả. G01 không tự cấp quyền xem CN04 hay thay đổi chủ thương hiệu và quyền nhượng quyền.

## A1-Q11 — Chuyển nhượng quyền sở hữu · **Enhance**

### A1-Q11.1 — Có hỗ trợ chức năng chuyển nhượng quyền sở hữu không?

**C.** Tùy chọn quản lý toàn bộ quy trình từ đề nghị, phê duyệt, xác nhận, bàn giao đến hoàn tất.

> **Enhance**

### A1-Q11.2 — Hệ thống hỗ trợ chuyển nhượng những đối tượng nào?

**C.** Hỗ trợ chuyển phần sở hữu doanh nghiệp và chủ thể pháp lý, thương hiệu, chi nhánh, quyền vận hành và tài sản kho, đơn vị sản xuất, vốn góp, quyền hưởng lợi, biểu quyết, nhượng quyền và phần tham gia dự án theo điều kiện từng loại.

> **Enhance**

### A1-Q11.3 — Có hỗ trợ chuyển nhượng một phần không?

**B.** Hỗ trợ toàn bộ hoặc một phần đối với các quyền có thể phân chia.

> **Enhance**

### A1-Q11.4 — Hỗ trợ những hình thức chuyển giao nào?

**C.** Hỗ trợ mua bán, tặng cho, thừa kế, tái cơ cấu, chuyển giao nội bộ và các hình thức được phép khác.

> **Enhance**

### A1-Q11.5 — Có hỗ trợ một giao dịch chuyển nhượng cho nhiều người nhận không?

**C.** Hỗ trợ nhiều bên chuyển và nhiều bên nhận, xác định phần chuyển của từng bên.

> **Enhance**

### A1-Q11.6 — Các quyền có bắt buộc chuyển đồng thời không?

**C.** Xác định riêng từng quyền được chuyển, quyền được giữ lại và nghĩa vụ đi kèm.

> **Enhance**

### A1-Q11.7 — Hệ thống cho phép nhập giá trị chuyển nhượng theo cách nào?

**C.** Theo giá trị vốn, số đơn vị sở hữu, điểm phần trăm trên tổng quyền hoặc tỷ lệ trên phần đang nắm giữ. Hiển thị trước và sau chuyển để xác nhận.

> **Enhance**

### A1-Q11.8 — Có cho phép chuyển nhượng khi chưa góp đủ vốn cam kết không?

**C.** Theo điều kiện thỏa thuận, yêu cầu xác định bên tiếp tục chịu nghĩa vụ và phê duyệt khi cần.

> **Enhance**

### A1-Q11.9 — Khi giá chuyển nhượng khác giá trị vốn góp ban đầu, hệ thống xử lý thế nào?

**C.** Quản lý độc lập giá trị vốn gốc, giá trị được định giá, giá chuyển nhượng và số tiền thực thanh toán.

> **Enhance**

### A1-Q11.10 — Có hỗ trợ quyền ưu tiên mua của các thành viên hiện hữu không?

**C.** Cấu hình theo thỏa thuận, danh sách người có quyền ưu tiên, thời hạn phản hồi và điều kiện thực hiện.

> **Enhance**

### A1-Q11.11 — Ngăn chặn việc chuyển nhượng vượt quá phần quyền đang nắm giữ thế nào?

**B.** Giữ phần quyền khi gửi phê duyệt và kiểm tra lại trước khi thực hiện. Bản nháp chưa giữ quyền. Giải phóng khi hủy, từ chối hoặc hết hạn.

> **Enhance**

### A1-Q11.12 — Khi chuyển toàn bộ quyền sở hữu doanh nghiệp, có tạo Organization mới không?

**C.** Giữ Organization nếu đơn vị kinh doanh tiếp tục tồn tại và chỉ thay đổi chủ sở hữu. Tạo Organization mới hoặc sử dụng Organization nhận hiện có khi chuyển hoạt động sang doanh nghiệp khác.

> **Enhance**

### A1-Q11.13 — Khi chuyển nhượng chi nhánh sang Organization khác, hệ thống xử lý hồ sơ chi nhánh thế nào?

**B.** Đóng hồ sơ hoạt động cũ, tạo hồ sơ Branch kế nhiệm tại Organization nhận và liên kết bằng hồ sơ bàn giao.

> **Enhance**

### A1-Q11.14 — Có cho phép người nhận tiếp tục sử dụng thương hiệu cũ không?

**C.** Chỉ cho phép khi người nhận sở hữu thương hiệu hoặc có quyền sử dụng hợp lệ.

> **Enhance**

### A1-Q11.15 — Khi chuyển nhượng toàn bộ thương hiệu, các chi nhánh và thỏa thuận liên quan được xử lý thế nào?

**C.** Lập danh sách phụ thuộc và xác định phương án xử lý riêng cho từng chi nhánh, thỏa thuận, quyền sử dụng và dữ liệu liên quan trước khi chuyển. Mỗi thương hiệu chỉ có một chủ sở hữu tại một thời điểm.

> **Enhance**

### A1-Q11.16 — Khi chuyển nhượng cửa hàng đang hoạt động theo mô hình Franchise thì sao?

**C.** Kiểm tra điều khoản chuyển giao, phê duyệt của bên có thẩm quyền và xác lập quyền sử dụng hợp lệ cho bên nhận trước khi tiếp tục hoạt động dưới thương hiệu đó.

> **Enhance**

### A1-Q11.17 — Có cần chức năng quản lý danh sách bàn giao không?

**C.** Hỗ trợ mẫu bàn giao theo loại giao dịch, bổ sung hạng mục, người phụ trách, chứng từ, trạng thái và xác nhận hai bên.

> **Enhance**

### A1-Q11.18 — Hàng tồn kho được bàn giao như thế nào?

**C.** Chốt tồn sổ, kiểm kê thực tế, ghi nhận chênh lệch và xác nhận số lượng, giá trị, lô, hạn sử dụng được bàn giao.

> **Enhance**

### A1-Q11.19 — Khi kho được dùng chung cho nhiều chi nhánh thì sao?

**C.** Chỉ bàn giao các mặt hàng và số lượng được xác định thuộc phạm vi chuyển nhượng.

> **Enhance**

### A1-Q11.20 — Đơn hàng chưa hoàn thành tại thời điểm chuyển nhượng được xử lý thế nào?

**C.** Cho phép cấu hình theo từng nhóm đơn, xác định bên thực hiện, bên chịu trách nhiệm tài chính và phương án đối soát.

> **Enhance**

### A1-Q11.21 — Công nợ và nghĩa vụ tài chính được xử lý thế nào?

**C.** Phân loại từng khoản, xác nhận bên chịu trách nhiệm, điều kiện chuyển giao, số dư và hồ sơ liên quan.

> **Enhance**

### A1-Q11.22 — Nhân viên của chi nhánh chuyển nhượng được xử lý thế nào?

**C.** Giữ hồ sơ lịch sử tại doanh nghiệp cũ, kết thúc phân công liên quan và thiết lập quan hệ làm việc, quyền truy cập mới khi được xác nhận. Giữ các phân công độc lập.

> **Enhance**

### A1-Q11.23 — Bên nhận được truy cập dữ liệu kinh doanh lịch sử đến mức nào?

**C.** Mặc định tách biệt, chỉ bàn giao phạm vi dữ liệu được phép, có thể là báo cáo tổng hợp hoặc dữ liệu chi tiết đã được phê duyệt.

> **Enhance**

### A1-Q11.24 — Dữ liệu khách hàng và chương trình thành viên được xử lý thế nào?

**C.** Xử lý theo chủ thể quản lý chương trình, phạm vi quyền sử dụng dữ liệu, điều kiện áp dụng và trách nhiệm đối với quyền lợi khách hàng.

> **Enhance**

### A1-Q11.25 — Hệ thống có được chuyển giao tài khoản đăng nhập và mật khẩu không?

**B.** Bên nhận sử dụng tài khoản của mình, được cấp quyền mới. Thu hồi các quyền cũ thuộc phạm vi bàn giao và thiết lập lại các quyền truy cập tích hợp cần thiết. Không bàn giao mật khẩu cá nhân.

> **Enhance**

### A1-Q11.26 — Báo cáo lịch sử sau chuyển nhượng được hiển thị thế nào?

**C.** Giữ nguyên dữ liệu theo chủ thể và thời điểm phát sinh, hỗ trợ báo cáo liên tục theo cửa hàng khi người xem có đủ quyền.

> **Enhance**

### A1-Q11.27 — Ai có quyền khởi tạo giao dịch chuyển nhượng?

**C.** Chủ thể có quyền chuyển nhượng hoặc người được ủy quyền theo phạm vi, kết hợp kiểm tra quyền sở hữu và điều kiện giao dịch.

> **Enhance**

### A1-Q11.28 — Giao dịch chuyển nhượng cần những bên nào phê duyệt?

**C.** Cấu hình theo loại giao dịch, bên chuyển, bên nhận, đồng sở hữu, bên nhượng quyền và các bên có thẩm quyền liên quan.

> **Enhance**

### A1-Q11.29 — Có hỗ trợ lên lịch chuyển nhượng không?

**C.** Hỗ trợ chuyển ngay, lên lịch hoặc hiệu lực khi hoàn thành các điều kiện tiên quyết, đồng thời kiểm tra lại trước khi thực hiện.

> **Enhance**

### A1-Q11.30 — Có quản lý thanh toán giá trị chuyển nhượng không?

**C.** Hỗ trợ đặt cọc, nhiều đợt thanh toán, công nợ, điều kiện thanh toán, chứng từ và xác nhận hoàn tất.

> **Enhance**

### A1-Q11.31 — Giao dịch chuyển nhượng có những trạng thái nào?

**C.** Hỗ trợ bản nháp, chờ xác nhận, chờ duyệt, đã duyệt, chờ đủ điều kiện, chờ thời điểm hiệu lực, đang thực hiện, đã chuyển quyền, hoàn tất, từ chối, hủy, hết hạn, tạm dừng và thất bại. Bỏ qua bước không áp dụng.

> **Enhance**

### A1-Q11.32 — Nếu chuyển nhượng thất bại giữa quá trình thực hiện thì sao?

**C.** Bảo đảm phần thay đổi quyền sở hữu cốt lõi được thực hiện nhất quán, cho phép khôi phục hoặc xử lý bù các bước liên quan, ghi nhận lỗi và hỗ trợ tiếp tục có kiểm soát.

> **Enhance**

### A1-Q11.33 — Có cho phép hủy giao dịch chuyển nhượng không?

**C.** Cho phép hủy trước hiệu lực theo điều kiện. Sau hiệu lực phải thực hiện giao dịch điều chỉnh hoặc chuyển ngược có phê duyệt và giữ lịch sử.

> **Enhance**

### A1-Q11.34 — Có cho phép xóa giao dịch chuyển nhượng không?

**C.** Chỉ cho phép xóa bản nháp chưa phát sinh phê duyệt, chứng từ, thanh toán hoặc dữ liệu nghiệp vụ. Các giao dịch còn lại phải giữ lịch sử.

> **Enhance**

#### Ví dụ · Chỉ chuyển quyền hưởng lợi G01

```text
30/06 · An Phú 65% · Lan 35% · Hà 0%
01/07 · An Phú 65% · Lan 25% · Hà 10%
```

Lan chuyển 10 điểm phần trăm. Nếu chuyển 10% phần đang giữ thì chỉ chuyển 3,5 điểm. Trong ví dụ này, khoản phân bổ tháng 6 và nghĩa vụ góp vốn còn thiếu vẫn thuộc Lan.

## A1-Q12 — Chia sẻ tài nguyên giữa các doanh nghiệp · **Enhance**

### A1-Q12.1 — Có hỗ trợ chia sẻ tài nguyên giữa các Organization không?

**C.** Hỗ trợ giữa các Organization có quan hệ hợp tác hợp lệ và được cấp quyền cụ thể.

> **Enhance**

### A1-Q12.2 — Có cần tạo hồ sơ quan hệ hợp tác giữa hai doanh nghiệp không?

**B.** Có, tạo hồ sơ quan hệ hợp tác trước khi chia sẻ tài nguyên.

> **Enhance**

### A1-Q12.3 — Hỗ trợ những loại quan hệ hợp tác nào?

**C.** Hỗ trợ độc lập các quan hệ nhượng quyền, nhà cung cấp, khách hàng, phân phối, sản xuất, lưu kho, vận chuyển, đầu tư, quản lý, hợp tác kinh doanh và loại khác được cấu hình.

> **Enhance**

### A1-Q12.4 — Hai doanh nghiệp có thể đồng thời tồn tại nhiều quan hệ hợp tác không?

**B.** Có thể có nhiều quan hệ, quản lý độc lập.

> **Enhance**

### A1-Q12.5 — Ai có quyền thiết lập quan hệ hợp tác?

**C.** Organization Admin hoặc người được ủy quyền theo phạm vi, hỗ trợ quy trình phê duyệt của hai bên.

> **Enhance**

### A1-Q12.6 — Có cần xác nhận của cả hai doanh nghiệp không?

**B.** Hai bên phải xác nhận trước khi quan hệ hợp tác có hiệu lực. Cho phép dùng lại xác nhận phù hợp từ thỏa thuận đã duyệt.

> **Enhance**

### A1-Q12.7 — Hệ thống hỗ trợ chia sẻ những loại tài nguyên nào?

**C.** Áp dụng chính sách riêng cho quyền dùng thương hiệu, menu, sản phẩm, công thức, nguyên liệu, giá, dịch vụ kho và sản xuất, thông tin địa điểm, thiết bị, nhà cung cấp, dữ liệu khách hàng, thành viên, khuyến mãi, quy trình, đào tạo, báo cáo, chứng từ và đơn hàng. Mặc định không chia sẻ.

> **Enhance**

### A1-Q12.8 — Các hình thức chia sẻ tài nguyên được hỗ trợ như thế nào?

**C.** Hỗ trợ xem, tham chiếu, sao chép, đồng bộ, yêu cầu dịch vụ, thực hiện theo ủy quyền và xuất dữ liệu tùy tài nguyên.

> **Enhance**

### A1-Q12.9 — Phạm vi chia sẻ được cấu hình ở cấp nào?

**C.** Theo Organization, Brand, Branch, nhóm chi nhánh, tài nguyên cụ thể, trường dữ liệu, hành động và thời gian.

> **Enhance**

### A1-Q12.10 — Có cho phép bên nhận chia sẻ tài nguyên cho bên thứ ba không?

**C.** Mặc định không cho phép, chỉ được chia sẻ tiếp khi có quyền rõ ràng và giới hạn theo phạm vi quyền gốc.

> **Enhance**

### A1-Q12.11 — Khi tài nguyên gốc được cập nhật, bên nhận sẽ nhận thay đổi như thế nào?

**C.** Cấu hình theo từng tài nguyên, hỗ trợ đồng bộ tự động, theo lịch, chờ xác nhận hoặc giữ phiên bản hiện tại. Lưu phiên bản và thời điểm áp dụng.

> **Enhance**

### A1-Q12.12 — Có cho phép hai doanh nghiệp cùng sử dụng một Warehouse không?

**C.** Cho phép sử dụng chung dịch vụ và cơ sở vật lý, quản lý riêng quyền sở hữu hàng hóa, số dư tồn và chứng từ của từng doanh nghiệp.

> **Enhance**

### A1-Q12.13 — Khi đặt hàng từ kho của doanh nghiệp khác, bên mua được xem số lượng tồn nào?

**C.** Bên bán cấu hình thông tin được công bố cho từng đối tác. Có thể ẩn tồn, hiện tình trạng còn hàng, giới hạn đặt, lượng có thể cam kết hoặc chi tiết được phép.

> **Enhance**

### A1-Q12.14 — Giao dịch hàng hóa giữa hai doanh nghiệp được quản lý thế nào?

**C.** Tạo giao dịch liên doanh nghiệp, liên kết các chứng từ riêng của từng bên.

> **Enhance**

### A1-Q12.15 — Có hỗ trợ bảng giá riêng cho từng doanh nghiệp đối tác không?

**C.** Hỗ trợ nhiều bảng giá theo đối tác, sản phẩm, sản lượng, khu vực, thời gian và điều kiện hợp tác.

> **Enhance**

### A1-Q12.16 — Doanh nghiệp có được sử dụng bếp trung tâm của doanh nghiệp khác không?

**C.** Hỗ trợ đặt sản xuất, gia công hoặc mua bán thành phẩm thông qua quan hệ cung ứng được thiết lập. Bên cung ứng quản lý bếp.

> **Enhance**

### A1-Q12.17 — Nguyên liệu dùng để gia công có thể thuộc bên nào?

**C.** Hỗ trợ nguyên liệu do bên sản xuất cung cấp, bên đặt hàng cung cấp hoặc kết hợp cả hai. Theo dõi riêng quyền sở hữu, sử dụng, hao hụt, thành phẩm và nguyên liệu dư.

> **Enhance**

### A1-Q12.18 — Có hỗ trợ truy xuất nguồn gốc giữa các doanh nghiệp không?

**C.** Liên kết lô hàng và chứng từ liên doanh nghiệp, chia sẻ thông tin cần thiết phục vụ truy xuất, kiểm tra chất lượng và thu hồi sản phẩm.

> **Enhance**

### A1-Q12.19 — Có hỗ trợ một nhân viên làm việc cho nhiều doanh nghiệp không?

**C.** Một tài khoản có thể được liên kết với nhiều doanh nghiệp, mỗi doanh nghiệp quản lý hồ sơ làm việc, vai trò và quyền hạn độc lập.

> **Enhance**

### A1-Q12.20 — Có cho phép một doanh nghiệp cung cấp dịch vụ quản lý vận hành cho doanh nghiệp khác không?

**C.** Có, cấp quyền quản lý theo hợp đồng, phạm vi nghiệp vụ, chi nhánh và thời gian.

> **Enhance**

### A1-Q12.21 — Có hỗ trợ chia sẻ hoặc cho thuê thiết bị giữa các doanh nghiệp không?

**C.** Quản lý chủ sở hữu, bên sử dụng, thời gian, tình trạng, trách nhiệm bảo trì và bàn giao thiết bị.

> **Enhance**

### A1-Q12.22 — Khi hai doanh nghiệp có chung chủ sở hữu, dữ liệu có tự động được tổng hợp không?

**C.** Cho phép tổng hợp khi người xem có quyền phù hợp tại từng doanh nghiệp và được phép sử dụng dữ liệu cho báo cáo đó.

> **Enhance**

### A1-Q12.23 — Báo cáo liên doanh nghiệp được hỗ trợ ở mức nào?

**C.** Cấu hình theo từng chỉ số, nguồn dữ liệu, phạm vi, kỳ báo cáo và mức chi tiết. Phân biệt bán cho khách cuối và giao dịch giữa các bên trong phạm vi báo cáo để tránh tính trùng.

> **Enhance**

### A1-Q12.24 — Dữ liệu khách hàng được chia sẻ như thế nào?

**C.** Mặc định không chia sẻ, chỉ cho phép theo mục đích, phạm vi, trường dữ liệu, thời gian và điều kiện xử lý dữ liệu phù hợp.

> **Enhance**

### A1-Q12.25 — Có phân biệt quyền xem dữ liệu và quyền xuất dữ liệu không?

**B.** Quản lý độc lập quyền xem, tải xuống, sao chép, in, đồng bộ và xuất dữ liệu.

> **Enhance**

### A1-Q12.26 — Có hỗ trợ giới hạn dữ liệu nhạy cảm không?

**C.** Cho phép giới hạn theo trường dữ liệu, che một phần thông tin, ẩn danh hoặc chỉ cung cấp số liệu tổng hợp.

> **Enhance**

### A1-Q12.27 — Quyền truy cập liên doanh nghiệp được xác định như thế nào?

**C.** Kết hợp quyền cá nhân, quyền của doanh nghiệp đối tác, phạm vi tài nguyên và điều kiện hiệu lực.

> **Enhance**

### A1-Q12.28 — Khi người dùng có nhiều vai trò tại nhiều Organization, quyền được áp dụng thế nào?

**B.** Áp dụng quyền theo Organization và vai trò đang sử dụng, không cộng dồn quyền giữa các doanh nghiệp.

> **Enhance**

### A1-Q12.29 — Có bắt buộc quản lý thời gian hiệu lực của quyền chia sẻ không?

**C.** Hỗ trợ quyền có thời hạn, không xác định thời hạn, theo lịch hoặc theo thời gian hiệu lực của thỏa thuận gốc. Quyền phụ thuộc không vượt thời hạn của thỏa thuận gốc.

> **Enhance**

### A1-Q12.30 — Khi nhiều nguồn cấp quyền cùng tồn tại, hệ thống xử lý thế nào?

**C.** Đánh giá từng nguồn quyền độc lập, kiểm tra giới hạn bắt buộc và nguồn quyền còn hiệu lực cho từng hành động.

> **Enhance**

### A1-Q12.31 — Quan hệ hợp tác có những trạng thái nào?

**C.** Hỗ trợ nháp, chờ đối tác xác nhận, chờ duyệt, chờ hiệu lực, đang hiệu lực, tạm đình chỉ có thể kích hoạt lại, hết hạn, chấm dứt, từ chối và hủy trước hiệu lực. Theo dõi trạng thái từng quyền riêng.

> **Enhance**

### A1-Q12.32 — Có cho phép thu hồi một phần quyền chia sẻ không?

**B.** Có thể thu hồi từng tài nguyên, nhóm tài nguyên, hành động, chi nhánh hoặc người được cấp quyền.

> **Enhance**

### A1-Q12.33 — Khi quan hệ hợp tác hết hạn, các nghiệp vụ đang thực hiện được xử lý thế nào?

**C.** Dừng nghiệp vụ mới, giữ quyền xử lý giới hạn cho các giao dịch tồn đọng, đối soát, hoàn trả và nghĩa vụ liên quan.

> **Enhance**

### A1-Q12.34 — Khi quyền chia sẻ bị thu hồi, dữ liệu đã sao chép được xử lý thế nào?

**C.** Xử lý theo chính sách của từng tài nguyên, có thể ngừng đồng bộ, ngừng sử dụng, yêu cầu xóa, lưu trữ giới hạn hoặc tiếp tục sử dụng phiên bản được phép. Phân biệt bản sao trên nền tảng và bản đã xuất ra ngoài.

> **Enhance**

### A1-Q12.35 — Có hỗ trợ đình chỉ khẩn cấp quyền chia sẻ không?

**B.** Có, cho phép người có thẩm quyền đình chỉ ngay theo phạm vi, ghi nhận lý do và thực hiện rà soát sau đó.

> **Enhance**

### A1-Q12.36 — Có bắt buộc lưu lịch sử hoạt động chia sẻ tài nguyên không?

**C.** Lưu lịch sử đầy đủ đối với việc cấp, sửa, sử dụng, từ chối, xuất dữ liệu, chia sẻ tiếp, đình chỉ và thu hồi quyền. Ghi người thực hiện, doanh nghiệp đang sử dụng và sở hữu tài nguyên, tài nguyên, nguồn quyền, hành động, thời điểm, kết quả và lý do khi cần.

> **Enhance**

#### Ví dụ · Hai quyền độc lập

```text
Mây Group + An Phú
├── F01 · Mây Group được xem doanh thu ngày của CN03
└── S01 · An Phú được đặt cà phê
    ├── CN03 · Cà phê và sốt
    └── CN04 · Chỉ cà phê
```

Cả hai quyền đều không áp dụng cho CN05. Nhận hàng không làm lộ toàn bộ tồn kho của nhà cung cấp.
