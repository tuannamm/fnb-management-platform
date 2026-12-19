# 04-roadmap — Lộ trình phân tích nghiệp vụ

[Mục lục](README.md) · [03-pro](03-pro.md) · [A1-Q01](A1-Q01.md)

# 1. Thứ tự brainstorm đề xuất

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

## A.1 — Business Structure & Ownership

**Cấu trúc tổ chức và quyền sở hữu.**

## A.2 — User & Identity

**Danh tính và tài khoản người dùng.**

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
