# 01-vision — Tầm nhìn sản phẩm

[Mục lục](README.md) · [02-saas](02-saas.md)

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

- **Multi-tenancy** để cô lập dữ liệu giữa các doanh nghiệp.
- **Feature flags** để bật tắt tính năng.
- **Theme system** để tùy biến nhận diện thương hiệu.
- **Workflow configuration** để cấu hình quy trình vận hành.
- **RBAC** để phân quyền theo vai trò và phạm vi quản lý.
- **Integration layer** để kết nối dịch vụ bên ngoài.

## 6. Những nguyên tắc kỹ thuật quan trọng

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
