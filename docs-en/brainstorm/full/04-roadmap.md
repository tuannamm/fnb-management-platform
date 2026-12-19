# 04-roadmap — Discussion sequence and the eight parts of group A

[Contents](README.md) · [03-pro](03-pro.md) · [A1-Q01](A1-Q01.md)

Historical record for human readers. All dialogue is preserved in the original Vietnamese, including earlier proposals that may have changed. See the [current BRD](../../BRD.md) and [decision record](../../modules/A-organization-management/01-business-structure.md) before reusing a rule.

---

## 09 · User

theo bạn, tiếp theo chúng ta cần brainstorm nghiệp vụ cho nhóm nào trước?

---

## 10 · Assistant

Tôi đề xuất chúng ta bắt đầu với **nhóm A — Tổ chức và quản trị hệ thống (M01–M05)**, nhưng trước khi đi vào từng module, chúng ta cần thống nhất mô hình tổ chức và cách hệ thống vận hành ở cấp độ tổng thể.

Đây là quyết định có ảnh hưởng lớn nhất đến khả năng tái sử dụng nền tảng cho nhiều thương hiệu sau này.

# 1. Thứ tự brainstorm đề xuất

Tôi sẽ sắp xếp theo mức độ phụ thuộc nghiệp vụ giữa các nhóm.

| Thứ tự | Nhóm | Module | Nội dung |
|---:|---|---|---|
| 1 | **A** | M01–M05 | Tổ chức, tài khoản và phân quyền |
| 2 | **B** | M06–M10 | Sản phẩm, thực đơn và giá bán |
| 3 | **C** | M11–M16 | Bán hàng, đơn hàng và phục vụ |
| 4 | **D** | M17–M19 | Bếp, pha chế và in ấn |
| 5 | **E** | M20–M24 | Thanh toán, hóa đơn và tài chính |
| 6 | **F** | M25–M29 | Kho, công thức và chuỗi cung ứng |
| 7 | **G** | M30–M35 | Khách hàng và marketing |
| 8 | **H** | M36–M40 | Kênh bán hàng số và White-label |
| 9 | **I** | M41–M45 | Nhân sự và quản lý chuỗi |
| 10 | **J** | M46–M50 | Báo cáo, tích hợp và nền tảng |

Riêng **M40 (White-label), M44 (Quản lý chuỗi) và M50 (Platform Administration)**, chúng ta sẽ phân tích một phần ngay trong nhóm A vì có sự phụ thuộc trực tiếp.

# 2. Tại sao nên bắt đầu từ nhóm A?

Giả sử chúng ta đang phục vụ một khách hàng có cấu trúc như sau.

```text
Công ty ABC
│
├── Thương hiệu Mây Coffee
│   ├── Chi nhánh Quận 1
│   ├── Chi nhánh Quận 3
│   └── Chi nhánh Bình Thạnh
│
├── Thương hiệu Lá Tea
│   ├── Chi nhánh Quận 7
│   └── Chi nhánh Thủ Đức
│
├── Thương hiệu Bếp Nhà
│   └── Chi nhánh Quận 2
│
├── Kho tổng
└── Bếp trung tâm
```

Ngay lập tức, chúng ta sẽ gặp hàng loạt câu hỏi nghiệp vụ ảnh hưởng đến các module khác.

| Câu hỏi | Module bị ảnh hưởng |
|---|---|
| Hai thương hiệu có được dùng chung nguyên liệu không? | Kho |
| Một nhân viên có thể làm việc cho hai thương hiệu không? | Nhân sự |
| Khách hàng có thể tích điểm liên thương hiệu không? | Loyalty |
| Chi nhánh có được tự thay đổi giá bán không? | Giá bán |
| Kho tổng có thể cấp hàng cho nhiều thương hiệu không? | Chuỗi cung ứng |
| Ai được xem lợi nhuận toàn doanh nghiệp? | Báo cáo |
| Chi nhánh nhượng quyền có được xem công thức gốc không? | Công thức |
| Một thương hiệu có thể thuộc nhiều pháp nhân không? | Hóa đơn |
| Chi nhánh có thể tự tạo món riêng không? | Thực đơn |
| Chủ doanh nghiệp có thể chuyển nhượng một thương hiệu không? | Quản trị |

Nếu chưa giải quyết những câu hỏi này, chúng ta rất dễ phải thiết kế lại nghiệp vụ của các module sau.

# 3. Tôi đề xuất chia nhóm A thành 8 buổi brainstorm

## A.1 — Business Structure & Ownership

**Cấu trúc tổ chức và quyền sở hữu.**

Đây là chủ đề đầu tiên chúng ta nên thảo luận.

- Platform là gì?
- Tenant là gì?
- Organization là gì?
- Legal Entity là gì?
- Brand là gì?
- Branch là gì?
- Một tài khoản có thể sở hữu bao nhiêu doanh nghiệp?
- Một thương hiệu thuộc về ai?
- Một chi nhánh thuộc về ai?
- Kho tổng và bếp trung tâm nằm ở cấp nào?
- Mô hình nhượng quyền được tổ chức như thế nào?
- Chuyển nhượng quyền sở hữu được xử lý ra sao?

## A.2 — User & Identity

**Danh tính và tài khoản người dùng.**

- Tài khoản dùng chung toàn nền tảng hay riêng từng doanh nghiệp?
- Một người có thể vừa là chủ quán vừa là nhân viên quán khác không?
- Nhân viên có bắt buộc có email hoặc số điện thoại không?
- Nhân viên đăng nhập bằng PIN như thế nào?
- Một người có thể làm việc ở nhiều chi nhánh không?
- Tài khoản khách hàng và nhân viên có liên kết không?
- Xử lý nhân viên nghỉ việc thế nào?
- Quản lý thiết bị và phiên đăng nhập ra sao?

## A.3 — Role & Permission

**Vai trò và phân quyền.**

- Vai trò mặc định.
- Vai trò tùy chỉnh.
- Phạm vi truy cập dữ liệu.
- Phân quyền theo hành động.
- Phân quyền theo chi nhánh.
- Phân quyền theo thương hiệu.
- Phân quyền theo ca làm việc.
- Phân quyền xem giá vốn và lợi nhuận.
- Quy trình yêu cầu quản lý phê duyệt.
- Quy tắc xử lý khi một người có nhiều vai trò.

## A.4 — Data Ownership & Sharing

**Quyền sở hữu và chia sẻ dữ liệu.**

Đây là phần tôi đánh giá rất quan trọng đối với sản phẩm Multi-tenant.

Ví dụ, chúng ta cần thống nhất dữ liệu nào thuộc cấp nào.

| Dữ liệu | Cấp quản lý đề xuất |
|---|---|
| Thông tin doanh nghiệp | Organization |
| Thông tin pháp nhân | Legal Entity |
| Nhận diện thương hiệu | Brand |
| Thực đơn | Brand |
| Công thức | Brand |
| Giá bán | Brand và Branch |
| Nguyên vật liệu | Organization hoặc Brand |
| Tồn kho | Warehouse |
| Đơn hàng | Branch |
| Bàn | Branch |
| Ca bán hàng | Branch |
| Nhân viên | Organization |
| Khách hàng | Brand hoặc Organization |
| Điểm thành viên | Loyalty Program |
| Hóa đơn | Legal Entity và Branch |
| Báo cáo | Theo phạm vi được phân quyền |

Bảng này mới là giả thuyết để thảo luận. Chúng ta cần quyết định cụ thể quyền tạo, sửa, sử dụng và chia sẻ từng loại dữ liệu.

## A.5 — Configuration & Inheritance

**Cấu hình và cơ chế kế thừa.**

```text
Platform Defaults
        │
Organization Settings
        │
Brand Settings
        │
Branch Settings
        │
Device Settings
```

Mỗi cấu hình cần xác định:

- Có được kế thừa không?
- Có được ghi đè không?
- Cấp trên có thể khóa cấu hình không?
- Thay đổi có hiệu lực ngay hay theo lịch?
- Có cần phê duyệt không?
- Có thể khôi phục phiên bản cũ không?
- Xử lý ngoại lệ như thế nào?

Ví dụ:

| Cấu hình | Brand | Branch có thể ghi đè? |
|---|---|---|
| Logo | Mặc định | Có thể khóa |
| Giá bán | Mặc định | Có |
| Công thức | Mặc định | Theo quyền |
| Giờ mở cửa | Mặc định | Có |
| Phương thức thanh toán | Mặc định | Có |
| Chính sách tích điểm | Mặc định | Có thể khóa |
| Menu | Mặc định | Theo quyền |
| Phí phục vụ | Mặc định | Có |

## A.6 — Branch & Operating Model

**Cấu hình mô hình vận hành chi nhánh.**

Một thương hiệu có thể có nhiều chi nhánh hoạt động hoàn toàn khác nhau.

| Cấu hình | Chi nhánh A | Chi nhánh B | Chi nhánh C |
|---|---|---|---|
| Mô hình | Coffee shop | Kiosk | Restaurant |
| Quản lý bàn | Có | Không | Có |
| Thanh toán trước | Có | Có | Không |
| Thanh toán sau | Không | Không | Có |
| QR Order | Có | Có | Có |
| Bếp | Không | Không | Có |
| Quầy pha chế | Có | Có | Có |
| Đặt bàn | Không | Không | Có |
| Giao hàng | Có | Có | Có |
| Kho riêng | Có | Có | Có |

Tôi muốn hệ thống cho phép kết hợp nhiều phương thức vận hành trong cùng một chi nhánh, thậm chí cùng một thời điểm.

## A.7 — Lifecycle Management

**Vòng đời của các đối tượng trong hệ thống.**

- Khởi tạo doanh nghiệp.
- Thiết lập thương hiệu.
- Khai trương chi nhánh.
- Sao chép cấu hình từ chi nhánh có sẵn.
- Tạm ngưng hoạt động.
- Đóng cửa vĩnh viễn.
- Mở lại chi nhánh.
- Chuyển giao quyền sở hữu.
- Chuyển chi nhánh sang thương hiệu khác.
- Lưu trữ dữ liệu lịch sử.
- Xuất dữ liệu.
- Xử lý yêu cầu xóa dữ liệu.

Đặc biệt, việc đóng một chi nhánh không được làm mất lịch sử kinh doanh, giao dịch hay dữ liệu phục vụ đối soát.

## A.8 — Audit, Security & Platform Governance

**Kiểm soát, bảo mật và quản trị nền tảng.**

- Nhật ký hoạt động.
- Phân loại thao tác nhạy cảm.
- Quy trình phê duyệt.
- Kiểm soát truy cập.
- Phát hiện hành vi bất thường.
- Quyền truy cập của đội ngũ vận hành nền tảng.
- Quy trình hỗ trợ khách hàng.
- Truy cập hỗ trợ có thời hạn.
- Theo dõi thay đổi cấu hình.
- Sao lưu và phục hồi dữ liệu.

# 4. Kết quả cần đạt sau khi brainstorm nhóm A

Tôi muốn sau khi hoàn thành nhóm A, chúng ta có đủ tài liệu để bất kỳ developer hoặc AI agent nào cũng hiểu thống nhất cách hệ thống hoạt động.

```text
docs-vn/
└── modules/
    └── A-organization-management/
        ├── 00-overview.md
        ├── 01-business-structure.md
        ├── 02-user-identity.md
        ├── 03-role-permission.md
        ├── 04-data-ownership.md
        ├── 05-configuration-inheritance.md
        ├── 06-branch-operation.md
        ├── 07-lifecycle-management.md
        └── 08-audit-security.md
```

`docs-en/` sẽ có cấu trúc tương ứng.

Mỗi quyết định nghiệp vụ cần phân biệt rõ:

- **Confirmed** — Đã thống nhất.
- **Proposed** — Đang đề xuất.
- **Open Question** — Chưa quyết định.
- **Out of Scope** — Chủ động loại khỏi phạm vi.

Điều này giúp agent tránh tự suy diễn những nghiệp vụ mà chúng ta chưa thống nhất.

---

# 5. Chủ đề đầu tiên — A.1 Business Structure & Ownership

Tôi muốn bắt đầu bằng việc kiểm tra mô hình tổ chức ban đầu mà chúng ta đã đề xuất.

```text
Platform
└── Tenant
    └── Organization
        └── Brand
            └── Branch
```

Ở góc độ CTO, tôi nhận thấy mô hình này cần được xem xét kỹ hơn vì chúng ta còn có pháp nhân, nhượng quyền, kho tổng, bếp trung tâm và trường hợp nhiều thương hiệu cùng kinh doanh tại một địa điểm.

Tôi đề xuất chúng ta phân biệt các khái niệm sau trước khi quyết định quan hệ giữa chúng.

| Khái niệm | Ý nghĩa |
|---|---|
| Platform | Toàn bộ nền tảng do chúng ta vận hành |
| Tenant | Không gian dữ liệu độc lập của khách hàng |
| Organization | Tổ chức kinh doanh |
| Legal Entity | Chủ thể pháp lý |
| Brand | Thương hiệu |
| Location | Địa điểm vật lý |
| Branch | Đơn vị kinh doanh |
| Warehouse | Kho hàng |
| Kitchen | Đơn vị sản xuất |
| User | Danh tính người dùng |
| Membership | Quan hệ giữa người dùng và tổ chức |

**Tôi chưa muốn mặc định tất cả các đối tượng này đều phải nằm trong một cây phân cấp cứng.** Chúng ta nên kiểm chứng bằng các tình huống kinh doanh thực tế trước.

Tôi đề xuất buổi brainstorm tiếp theo tập trung hoàn toàn vào A.1, bắt đầu từ quán độc lập, sau đó mở rộng lần lượt sang chuỗi cửa hàng, đa thương hiệu, nhượng quyền, bếp trung tâm và mô hình nhiều thương hiệu dùng chung địa điểm.

Hiện tại tôi chưa cập nhật tài liệu vì đây mới là đề xuất thứ tự brainstorm, chưa phải quyết định nghiệp vụ đã được hai bên thống nhất.

---

## 11 · User

trước tiên, bạn liệt kê tất cả các nhóm module vào docs giúp tôi nhé

---

## 12 · User

Continue where you left off. Retry with the same models you were using, including for subagents.

---

## 13 · Assistant

Đã tạo mục lục song ngữ cho toàn bộ **10 nhóm nghiệp vụ và 50 module**.

- [docs-vn/modules/README.md](../../../docs-vn/modules/README.md) — Tiếng Việt.
- [docs-en/modules/README.md](../../../docs-en/modules/README.md) — Tiếng Anh.

| Nhóm | Nghiệp vụ | Module | Số lượng |
|---|---|---|---:|
| A | Tổ chức và quản trị hệ thống | M01–M05 | 5 |
| B | Sản phẩm và thực đơn | M06–M10 | 5 |
| C | Bán hàng và phục vụ | M11–M16 | 6 |
| D | Bếp và pha chế | M17–M19 | 3 |
| E | Thanh toán và tài chính | M20–M24 | 5 |
| F | Kho và chuỗi cung ứng | M25–M29 | 5 |
| G | Khách hàng và marketing | M30–M35 | 6 |
| H | Kênh bán hàng số và White-label | M36–M40 | 5 |
| I | Nhân sự và quản lý chuỗi | M41–M45 | 5 |
| J | Báo cáo, tích hợp và nền tảng | M46–M50 | 5 |
| | **Tổng cộng** | | **50** |

Mỗi nhóm trong tài liệu đều có danh sách tên và mã module tương ứng.

**Kiểm tra đã đạt:** Hai đường dẫn tài liệu, hai liên kết đến Product Scope, 10 nhóm, 50 mã module liên tục và cấu trúc song ngữ đồng nhất.

Chưa tạo đặc tả riêng cho từng nhóm vì chúng ta sẽ brainstorm và thống nhất nghiệp vụ lần lượt. Chưa commit Git.

---

[Contents](README.md) · [03-pro](03-pro.md) · [A1-Q01](A1-Q01.md)
