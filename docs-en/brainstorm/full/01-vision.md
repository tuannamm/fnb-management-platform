# 01-vision — Product vision and six discovery questions

[Contents](README.md) · [02-saas](02-saas.md)

Historical record for human readers. All dialogue is preserved in the original Vietnamese, including earlier proposals that may have changed. See the [current BRD](../../BRD.md) and [decision record](../../modules/A-organization-management/01-business-structure.md) before reusing a rule.

---

## 01 · User

hiện tại tôi và bạn sẽ đóng vai là project manager tech, cto và cùng nhau brainstorm một app quản lý fnb (food and beverage) để có thể cung cấp dịch vụ quản lý nhà hàng, quán nước uống (nói chung là các quán ăn, quán uống) có thể tái sử dụng cho nhiều nhãn hàng khác nhau

---

## 02 · Assistant

Chúng ta sẽ cùng xây dựng sản phẩm này dưới hai góc nhìn **Product Management và CTO**, từ bài toán kinh doanh, trải nghiệm người dùng đến kiến trúc kỹ thuật và khả năng mở rộng.

Tôi đề xuất định hướng ban đầu là một **nền tảng quản lý F&B theo mô hình SaaS, Multi-tenant, hỗ trợ White-label**, có thể triển khai cho nhiều thương hiệu với cùng một codebase.

## 1. Tầm nhìn sản phẩm

Một nền tảng có thể phục vụ nhiều mô hình kinh doanh F&B.

| Mô hình | Nghiệp vụ đặc thù |
|---|---|
| Quán cà phê | Size, topping, công thức pha chế |
| Trà sữa | Tùy chỉnh đường, đá, topping |
| Nhà hàng | Quản lý bàn, đặt bàn, gọi món nhiều lần |
| Quán ăn nhanh | Combo, số thứ tự, thanh toán trước |
| Buffet | Vé theo người, giới hạn thời gian |
| Quán bar | Tab thanh toán, quản lý chai rượu |
| Cloud Kitchen | Đơn online, giao hàng |
| Chuỗi F&B | Quản lý tập trung nhiều chi nhánh |

Mỗi thương hiệu có thể có giao diện, menu, quy trình vận hành và chính sách kinh doanh riêng.

## 2. Cấu trúc quản lý

Tôi đề xuất phân cấp dữ liệu như sau.

```text
Platform
├── Tenant A (Công ty A)
│   ├── Brand A1 (Coffee)
│   │   ├── Chi nhánh Quận 1
│   │   └── Chi nhánh Quận 3
│   └── Brand A2 (Restaurant)
│       └── Chi nhánh Quận 7
│
└── Tenant B (Công ty B)
    └── Brand B1 (Milk Tea)
        ├── Chi nhánh Hà Nội
        └── Chi nhánh Đà Nẵng
```

- **Platform** quản lý toàn bộ hệ thống và khách hàng sử dụng dịch vụ.
- **Tenant** đại diện cho một doanh nghiệp hoặc chủ kinh doanh.
- **Brand** đại diện cho một thương hiệu.
- **Branch** đại diện cho một địa điểm kinh doanh.

Cấu trúc này hỗ trợ cả chủ quán nhỏ lẫn doanh nghiệp sở hữu nhiều thương hiệu.

## 3. Hệ sinh thái ứng dụng

Tôi hình dung sản phẩm có 6 ứng dụng hoặc giao diện chính.

| Ứng dụng | Người sử dụng | Chức năng |
|---|---|---|
| Platform Admin | Chúng ta | Quản lý tenant, gói dịch vụ, cấu hình |
| Management Portal | Chủ quán, quản lý | Quản trị kinh doanh, báo cáo |
| POS | Thu ngân | Bán hàng, thanh toán |
| Staff App | Nhân viên phục vụ | Nhận order, quản lý bàn |
| Kitchen Display System | Bếp, quầy pha chế | Tiếp nhận và xử lý món |
| Customer App | Khách hàng | QR order, đặt món, tích điểm |

Các giao diện có thể dùng chung backend và thành phần giao diện để giảm chi phí phát triển.

## 4. Các module nghiệp vụ

### Nhóm A — Vận hành bán hàng

- Quản lý danh mục, sản phẩm, menu.
- Size, topping, modifier, combo.
- Quản lý khu vực và bàn.
- Đặt bàn trước.
- Order tại bàn, mang đi, giao hàng.
- QR order.
- Chuyển bàn, gộp bàn, tách hóa đơn.
- Quản lý bếp và quầy pha chế.
- Thanh toán nhiều phương thức.
- In hóa đơn, tem và phiếu bếp.
- Quản lý ca, mở ca và đóng ca.

### Nhóm B — Quản lý kho và chi phí

- Nguyên vật liệu.
- Công thức định lượng.
- Tự động trừ kho theo món.
- Nhập kho, xuất kho, kiểm kê.
- Điều chuyển giữa các chi nhánh.
- Nhà cung cấp.
- Quản lý hao hụt.
- Tính giá vốn và lợi nhuận gộp.

### Nhóm C — Quản trị doanh nghiệp

- Nhân viên và phân quyền.
- Chấm công, lịch làm việc.
- Thu chi và dòng tiền.
- Báo cáo doanh thu, lợi nhuận.
- So sánh hiệu quả giữa các chi nhánh.
- Nhật ký thao tác và kiểm soát gian lận.

### Nhóm D — Khách hàng và tăng trưởng

- CRM.
- Membership và loyalty.
- Voucher, khuyến mãi.
- Thẻ trả trước.
- Website đặt món riêng cho thương hiệu.
- Đánh giá và phản hồi khách hàng.
- Tích hợp nền tảng giao đồ ăn.

### Nhóm E — Kinh doanh nền tảng SaaS

- Quản lý khách hàng sử dụng dịch vụ.
- Subscription và billing.
- Gói tính năng.
- Giới hạn theo gói dịch vụ.
- White-label.
- Custom domain.
- Cấu hình và bật tắt module.
- Quản lý tích hợp bên thứ ba.

## 5. Điểm cốt lõi để tái sử dụng cho nhiều thương hiệu

Đây là phần tôi muốn chúng ta đầu tư ngay từ khâu thiết kế.

**Một codebase, nhiều thương hiệu, nhiều quy trình vận hành thông qua cấu hình.**

Ví dụ hai thương hiệu sử dụng chung hệ thống.

| Cấu hình | Coffee A | Restaurant B |
|---|---|---|
| Logo, màu sắc | Riêng | Riêng |
| Quản lý bàn | Tắt | Bật |
| Thanh toán | Trước | Sau |
| QR order | Bật | Bật |
| Topping | Bật | Tắt |
| Đặt bàn | Tắt | Bật |
| Quầy pha chế | Bật | Bật |
| Bếp | Tắt | Bật |
| Phí phục vụ | 0% | 5% |
| Membership | Theo điểm | Theo hạng |

Chúng ta cần thiết kế những thành phần nền tảng sau.

- **Multi-tenancy** để cô lập dữ liệu giữa các doanh nghiệp.
- **Feature flags** để bật tắt tính năng.
- **Theme system** để tùy biến nhận diện thương hiệu.
- **Workflow configuration** để cấu hình quy trình vận hành.
- **RBAC** để phân quyền theo vai trò và phạm vi quản lý.
- **Integration layer** để kết nối dịch vụ bên ngoài.

Tôi sẽ hạn chế tối đa việc viết logic riêng theo tên từng khách hàng. Đây là yếu tố quyết định chi phí bảo trì khi số lượng thương hiệu tăng lên.

## 6. Những nguyên tắc kỹ thuật quan trọng

Ở góc độ CTO, tôi muốn ưu tiên các vấn đề sau trước khi chốt công nghệ.

| Nguyên tắc | Lý do |
|---|---|
| Offline-first cho POS | Quán vẫn bán hàng được khi mất Internet |
| Realtime | Đồng bộ order giữa phục vụ, thu ngân và bếp |
| Data isolation | Ngăn rò rỉ dữ liệu giữa các doanh nghiệp |
| Audit log | Truy vết hủy món, sửa giá, hoàn tiền |
| Idempotency | Tránh tạo trùng đơn hoặc ghi nhận thanh toán hai lần |
| Hardware support | Hỗ trợ máy in nhiệt, máy in tem, ngăn kéo tiền |
| Modular architecture | Dễ phát triển và mở rộng từng nghiệp vụ |
| API-first | Phục vụ nhiều ứng dụng và tích hợp |

Về kiến trúc ban đầu, tôi nghiêng về **Modular Monolith**. Chúng ta có thể giữ chi phí hạ tầng thấp, phát triển nhanh và tách service khi có nhu cầu thực tế.

## 7. Lộ trình sản phẩm đề xuất

| Giai đoạn | Mục tiêu |
|---|---|
| Phase 0 — Discovery | Xác định khách hàng, nghiệp vụ và mô hình kinh doanh |
| Phase 1 — MVP | Có thể vận hành một quán thực tế từ order đến đóng ca |
| Phase 2 — Operations | Hoàn thiện kho, công thức, nhân sự, báo cáo |
| Phase 3 — SaaS | Thương mại hóa, onboarding, subscription, white-label |
| Phase 4 — Growth | CRM, loyalty, online ordering, tích hợp |
| Phase 5 — Enterprise | Chuỗi lớn, franchise, phân tích dữ liệu nâng cao |

Nền tảng multi-tenant cần được thiết kế từ Phase 1, dù tính năng thương mại hóa có thể triển khai sau.

---

## 8. Những quyết định chúng ta cần brainstorm trước

Tôi muốn bắt đầu bằng 6 câu hỏi chiến lược.

**1. Mục đích kinh doanh chính của chúng ta là gì?**

- A. Xây dựng SaaS và bán gói thuê bao cho các quán.
- B. Nhận triển khai phần mềm riêng cho từng thương hiệu.
- C. Xây dựng hệ thống dùng cho các thương hiệu do chúng ta sở hữu.
- D. Kết hợp cả ba.

**2. Khách hàng mục tiêu ban đầu là ai?**

- A. Quán nhỏ, hộ kinh doanh.
- B. Quán quy mô vừa và chuyên nghiệp.
- C. Chuỗi từ 2–20 chi nhánh.
- D. Doanh nghiệp và chuỗi lớn.

**3. Mô hình F&B nào sẽ được ưu tiên làm sản phẩm đầu tiên?**

- A. Cà phê, trà sữa.
- B. Nhà hàng, quán ăn.
- C. Cả đồ ăn và đồ uống ngay từ đầu.

**4. Chúng ta muốn White-label đến mức nào?**

- A. Thay logo, màu sắc và thông tin thương hiệu.
- B. Có website, tên miền và giao diện đặt hàng riêng.
- C. Có cả ứng dụng mobile riêng cho từng thương hiệu.

**5. Thị trường mục tiêu là Việt Nam hay quốc tế?**

Điều này ảnh hưởng đến tiền tệ, ngôn ngữ, thuế, hóa đơn điện tử, thanh toán và tích hợp đối tác.

**6. Chúng ta có quán thực tế để thử nghiệm sản phẩm chưa?**

Nếu có, tôi muốn dùng chính quy trình vận hành của quán đó làm cơ sở thiết kế MVP.

---

**Quan điểm ban đầu của tôi:** Nếu xây dựng sản phẩm để kinh doanh lâu dài, tôi sẽ chọn SaaS kết hợp White-label, ưu tiên thị trường Việt Nam và phân khúc quán độc lập đến chuỗi vừa.

Chúng ta sẽ cùng đi theo trình tự từ **Business Model, Product Requirements, Business Rules, User Flow, System Architecture, Database Design đến Development Roadmap**.

Hiện tại đây là đề xuất để brainstorm. Tôi chưa chốt phạm vi MVP, tech stack hay thay đổi source code. Rủi ro lớn nhất là mở rộng nghiệp vụ quá sớm trước khi xác định khách hàng đầu tiên.

---

[Contents](README.md) · [02-saas](02-saas.md)
