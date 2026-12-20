# PA-Q01 — Phân chia hệ sinh thái ứng dụng

## 1. Khi HR tuyển một thu ngân, họ cần mở mấy ứng dụng?

Hà phụ trách nhân sự tại Lá Tea. Hà cần tạo hồ sơ cho Nam, phân công Nam vào CN03 và theo dõi xem Nam đã kích hoạt tài khoản để dùng POS chưa.

| Công việc | Nơi thực hiện trong mô hình tách ứng dụng | Người thực hiện |
|---|---|---|
| Tạo hồ sơ nhân viên, ghi nhận ngày bắt đầu | Nhân sự | Hà |
| Đề nghị cấp tài khoản cho Nam | Nhân sự | Hà |
| Tạo tài khoản hoặc gửi lời mời liên kết | Quản lý người dùng | Organization Admin |
| Xem trạng thái yêu cầu của Nam | Nhân sự | Hà |
| Đăng nhập và bán hàng tại CN03 | POS | Nam |

Hà có thể hoàn thành phần việc của mình trong một ứng dụng. Trạng thái “Đã kích hoạt” có thể hiện ngay trên hồ sơ nhân viên mà không cần cho Hà xem các tài khoản khác, lịch sử đăng nhập hay thông tin khôi phục của Nam.

Nếu Hà đồng thời là Organization Admin, Hà có thể được mở cả hai ứng dụng. Quyền tạo tài khoản đến từ vai trò quản trị đã chốt ở BR-02. Ví dụ HR được ủy quyền tạo tài khoản trong phần thảo luận trước chưa thay đổi BR-02.

## 2. Ba cách chia ứng dụng

| Phương án | Trải nghiệm của Hà | Đánh đổi |
|---|---|---|
| A. Một ứng dụng quản trị, nhiều mục chức năng | Mở mục Nhân sự và các mục được cấp quyền | Ít chuyển màn hình nhưng menu dễ dài khi kiêm nhiều vai trò. |
| B. Mỗi module là một ứng dụng | Chuyển giữa hồ sơ nhân viên, tài khoản, phân công và báo cáo | Ranh giới rõ theo module nhưng một việc có thể phải mở nhiều app. |
| C. Mỗi ứng dụng phục vụ một nhóm công việc, dùng chung module | Hoàn thành tuyển dụng trong Nhân sự, quản trị viên xử lý yêu cầu trong Quản lý người dùng | Cần xác định rõ nơi nào được sửa dữ liệu gốc và nơi nào chỉ xem hoặc gửi yêu cầu. |

## 3. Một đơn hàng qua bốn ứng dụng

```text
Đơn DH-1024 · CN03
├── Staff App · Ghi món và gửi bếp
├── KDS       · Xác nhận chế biến và báo món sẵn sàng
├── POS       · Thu tiền và in phiếu
└── Quản lý   · Tra cứu và xử lý ngoại lệ theo quyền
```

Bếp cần thấy món, số lượng và ghi chú chế biến. Thu ngân cần thấy số tiền và trạng thái thanh toán. Hai màn hình dùng chung mã đơn DH-1024, mỗi bên chỉ nhận dữ liệu cần cho công việc.

## 4. Khi nào nên tách ứng dụng riêng?

| Tình huống | Hướng phân chia để thảo luận |
|---|---|
| Thu ngân dùng máy bán hàng theo ca, cần thao tác nhanh và in phiếu | Tách POS |
| Bếp theo dõi danh sách món liên tục trên màn hình cố định | Tách KDS |
| Kế toán và quản lý cùng xem báo cáo với chỉ số khác nhau | Dùng chung chức năng báo cáo, giới hạn chỉ số và phạm vi |
| Chủ quán vừa quản lý nhân sự vừa quản lý kho | Có thể mở hai khu vực nghiệp vụ trong cùng cổng quản trị |
| Nhà đầu tư chỉ xem các báo cáo đã duyệt | Có thể dùng một khu vực riêng trong cổng hiện có |

Một ô trong danh sách ứng dụng có thể mở một khu vực trong cùng website hoặc một ứng dụng được cài riêng. Quyết định về giao diện chưa buộc đội phát triển phải tách dự án mã nguồn, cơ sở dữ liệu hay dịch vụ phía máy chủ.

## Earlier discussion · illustrative options

Tuy nhiên, theo định hướng hiện tại, mỗi App có thể sử dụng nhiều Module và một Module có thể phục vụ nhiều App.

# 1. Kiến trúc tổng thể đang hướng đến

```text
F&B Management Platform
│
├── Applications
│   ├── APP-01 · Platform Admin
│   ├── APP-02 · Management Portal
│   ├── APP-03 · POS
│   ├── APP-04 · Staff App
│   ├── APP-05 · Kitchen Display System
│   ├── APP-06 · Customer Web/App
│   ├── APP-07 · Owner App
│   └── APP-08 · Queue Display
│
├── Business Modules
│   ├── A · Organization & Administration
│   ├── B · Products & Menus
│   ├── C · Sales & Service
│   ├── D · Kitchen & Production Service
│   ├── E · Payments & Finance
│   ├── F · Inventory & Supply Chain
│   ├── G · Customer & Marketing
│   ├── H · Digital Sales & White-label
│   ├── I · Workforce & Chains
│   └── J · Reporting & Integrations
│
└── Shared Platform Services
    ├── Authentication
    ├── Authorization
    ├── Tenant Management
    ├── Configuration
    ├── Notifications
    ├── Audit Logs
    └── Integrations
```

Hiện tại tài liệu đang đề xuất **8 giao diện ứng dụng, 10 nhóm nghiệp vụ và 50 module**. Số lượng ứng dụng triển khai thực tế vẫn chưa chốt.

# 2. Phân biệt App và Module

| Khái niệm | Ý nghĩa |
|---|---|
| Platform | Toàn bộ nền tảng cung cấp dịch vụ |
| App | Ứng dụng phục vụ một nhóm người dùng hoặc mục đích sử dụng |
| Module | Nhóm chức năng giải quyết một nghiệp vụ |
| Feature | Chức năng cụ thể trong module |
| Shared Service | Dịch vụ nền tảng được sử dụng chung |

Ví dụ một nhân viên thu ngân sử dụng POS App thì có thể cần đến rất nhiều module.

```text
POS App
│
├── M04 · Tài khoản và phân quyền
├── M06 · Sản phẩm
├── M07 · Tùy chọn sản phẩm
├── M08 · Combo
├── M09 · Menu
├── M10 · Bảng giá
├── Quản lý đơn hàng
├── Quản lý bàn
├── Thanh toán
├── Khuyến mãi
├── Khách hàng
├── Quản lý ca
└── In hóa đơn
```

Ngược lại, một module quản lý đơn hàng có thể được nhiều ứng dụng sử dụng.

```text
Order Management Module
│
├── POS App
│   └── Tạo đơn và thanh toán
│
├── Staff App
│   └── Gọi món và cập nhật đơn
│
├── Kitchen Display System
│   └── Tiếp nhận và chế biến
│
├── Customer App
│   └── Đặt món và theo dõi đơn
│
├── Management Portal
│   └── Quản lý và tra cứu đơn
│
└── Owner App
    └── Theo dõi tình hình kinh doanh
```

Tất cả cùng làm việc với một đơn hàng theo phạm vi quyền của mình.

| Mã | Application | Người sử dụng |
|---|---|---|
| APP-01 | Platform Admin | Quản trị nền tảng |
| APP-02 | Management Portal | Quản trị doanh nghiệp |
| APP-03 | POS App | Thu ngân |
| APP-04 | Staff App | Nhân viên phục vụ |
| APP-05 | Kitchen Display System | Bếp, quầy pha chế |
| APP-06 | Customer Web/App | Khách hàng |
| APP-07 | Owner App | Chủ doanh nghiệp |
| APP-08 | Queue Display | Màn hình gọi số |
| APP-09 | **Warehouse App** | Thủ kho, nhân viên kho |
| APP-10 | **Production App** | Bếp trung tâm, xưởng sản xuất |
| APP-11 | **HR & Employee App** | Nhân sự, nhân viên |
| APP-12 | **Self-service Kiosk** | Khách tự đặt món |
| APP-13 | **Customer Display** | Màn hình đối diện khách tại POS |
| APP-14 | **Delivery App** | Nhân viên giao hàng |
| APP-15 | **Partner Portal** | Nhà cung cấp, đối tác |
| APP-16 | **Franchise Portal** | Đối tác nhượng quyền |
| APP-17 | **Investor Portal** | Nhà đầu tư, người góp vốn |

Đây là danh sách đề xuất về mặt chức năng. Một số ứng dụng có thể được tích hợp dưới dạng workspace trong cùng một sản phẩm.

```text
F&B Platform
│
├── Platform Administration
│   └── Platform Admin Portal
│
├── Business Super App
│   ├── Management Workspace
│   ├── Owner Workspace
│   ├── Finance Workspace
│   ├── HR Workspace
│   ├── Inventory Workspace
│   ├── Production Workspace
│   ├── Franchise Workspace
│   └── Investor Workspace
│
├── Operational Apps
│   ├── POS App
│   ├── Staff App
│   ├── Warehouse App
│   ├── Delivery App
│   └── Production App
│
├── Dedicated Device Apps
│   ├── Kitchen Display System
│   ├── Queue Display
│   ├── Customer Display
│   └── Self-service Kiosk
│
├── Customer Applications
│   ├── White-label Website
│   ├── White-label Mobile App
│   ├── QR Ordering Web
│   └── Loyalty App
│
└── Shared Business Modules
    └── 50+ Modules
```

Ví dụ chủ doanh nghiệp có thể truy cập một Business Super App duy nhất để quản lý toàn bộ doanh nghiệp. Nhân viên kho chỉ cần ứng dụng chuyên biệt phục vụ nhập, xuất, kiểm kê và quét mã hàng.

Tất cả vẫn sử dụng chung nền tảng, quy tắc nghiệp vụ, dữ liệu được phân quyền và hệ thống định danh đã brainstorm.

| Mã đề xuất | Chủ đề |
|---|---|
| PA-Q01 | Phân chia hệ sinh thái ứng dụng |
| PA-Q02 | Danh sách ứng dụng và phạm vi chức năng |
| PA-Q03 | Quan hệ giữa App, Module và Feature |
| PA-Q04 | Nền tảng triển khai Web, Mobile, Desktop, Tablet |
| PA-Q05 | Super App và ứng dụng chuyên biệt |
| PA-Q06 | White-label theo từng ứng dụng |
| PA-Q07 | Định danh và đăng nhập xuyên ứng dụng |
| PA-Q08 | Phân quyền truy cập ứng dụng |
| PA-Q09 | Đồng bộ dữ liệu giữa các ứng dụng |
| PA-Q10 | Quản lý phiên bản và phát hành ứng dụng |

Ví dụ nhân viên có role HR đăng nhập vào hệ thống, họ chỉ nhìn thấy và truy cập được những ứng dụng đã được cấp quyền.

## 1. Ví dụ giao diện sau khi đăng nhập

```text
F&B Platform — App Launcher
│
├── Nguyễn Văn Nam · Organization Admin
│   ├── ✅ Organization Management
│   ├── ✅ User Management
│   ├── ✅ HR Management
│   ├── ✅ Inventory Management
│   ├── ✅ Finance Management
│   └── ✅ Reports
│
├── Nguyễn Thị Hà · HR
│   ├── ✅ User Management
│   └── ✅ HR Management
│
├── Trần Văn Minh · Warehouse Manager
│   ├── ✅ Inventory Management
│   └── ✅ Purchasing Management
│
└── Lê Văn An · Cashier
    └── ✅ POS
```

Những ứng dụng không được cấp quyền sẽ không xuất hiện trên giao diện và không thể truy cập trực tiếp bằng URL.

## 2. Phân quyền nên có nhiều cấp

| Cấp | Phạm vi | Ví dụ |
|---|---|---|
| 1. Application | Ứng dụng được truy cập | HR App |
| 2. Module | Module được sử dụng | Employee Management |
| 3. Feature | Chức năng được sử dụng | Hồ sơ nhân viên |
| 4. Action | Hành động được phép | View, Create, Update, Delete |
| 5. Data Scope | Phạm vi dữ liệu | Chỉ nhân viên tại miền Nam |

Ví dụ cụ thể với nhân viên HR:

```text
HR Role
│
├── User Management App
│   ├── Danh sách người dùng    ✅
│   ├── Xem hồ sơ              ✅
│   ├── Tạo tài khoản          ✅ Nếu được ủy quyền
│   ├── Khóa tài khoản nội bộ  ✅ Nếu được ủy quyền
│   └── Phân quyền Admin       ❌
│
└── HR Management App
    ├── Hồ sơ nhân viên        ✅
    ├── Hợp đồng lao động      ✅
    ├── Chấm công              ✅
    ├── Quản lý nghỉ phép      ✅
    ├── Tính lương             ❌
    └── Phê duyệt bảng lương   ❌
```

## 3. Cần phân biệt User Management và HR Management

| User Management | HR Management |
|---|---|
| Quản lý tài khoản | Quản lý nhân sự |
| Kích hoạt tài khoản | Hồ sơ lao động |
| Quản lý quyền truy cập | Hợp đồng |
| Khóa quyền truy cập | Chấm công |
| Quản lý Membership | Nghỉ phép |
| Vai trò người dùng | Tiền lương |
| Lịch sử đăng nhập theo quyền | Đánh giá hiệu suất |

Hai ứng dụng này có thể liên kết với nhau thông qua Employee Profile và User Account mà chúng ta vừa chốt tại A2-Q01.

## 4. Một người có thể có nhiều Role và nhiều App

```text
User Account
└── Organization A
    ├── Role: HR Manager
    │   ├── HR Management App
    │   └── User Management App
    │
    └── Role: Finance Manager
        ├── Finance App
        └── Reporting App
```

Cùng một tài khoản, khi chuyển sang Organization B, người dùng có thể chỉ được truy cập POS nếu được giao vai trò thu ngân tại đó.

Tương tự Google Workspace hoặc Microsoft 365 về cách truy cập các ứng dụng.

```text
                 F&B Platform
                       │
                  Single Login
                       │
              Select Organization
                       │
                  App Launcher
                       │
        ┌──────────────┼──────────────┐
        │              │              │
      HR App       Finance App    Inventory App
        │              │              │
    Authorized     Authorized     Authorized
     Modules        Modules        Modules
```

**Một tài khoản, một lần đăng nhập, nhiều ứng dụng, phân quyền độc lập theo từng doanh nghiệp.**
