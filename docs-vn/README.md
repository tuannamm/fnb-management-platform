# F&B PRO — Bắt đầu từ đây

> [Phạm vi phát hành](release-scope.md) · Loại bỏ POS và xử lý ngoại tuyến. Thao tác nghiệp vụ cần kết nối mạng. Đã chốt ưu tiên đến J3-R04, A8-R09, A1-R12 và A3-R08. Enhance chỉ xem xét khi cần. Mục đã loại chỉ giữ để tra cứu lịch sử.

**Phần 0 đã nằm trên `main`. Tiếp theo: chủ sản phẩm duyệt [mockup phần 1a](../mockups/part-1a/README.md).** [SRS phần 1a](srs/01a-accounts-and-sign-in.md) · [Cấu trúc mã nguồn](code-structure.md) · [Thiết kế cơ sở dữ liệu](database-design.md) · [SRS](srs/00-common.md) · [Bảng đối chiếu yêu cầu](srs/traceability.md) · Không còn câu hỏi nghiệp vụ V1 nào đang mở. [Thiết kế kỹ thuật](technical-design.md) · [Phạm vi phát hành](release-scope.md) · [Rà soát A.3](A3-review.md) · [Rà soát A.1](A1-review.md) · [Rà soát A.8](A8-review.md) · [Ứng dụng](product-architecture.md) · [Rà soát nhóm G–J](J-review.md) · [J.3](modules/J-reporting-integrations-and-platform/03-service-plans-and-fees.md) · [J.2](modules/J-reporting-integrations-and-platform/02-notifications-integrations-and-devices.md) · [J.1](modules/J-reporting-integrations-and-platform/01-reporting.md) · [I.1](modules/I-workforce-and-chains/01-workforce-and-chain-operations.md) · [H.1](modules/H-digital-sales/01-digital-channels.md) · [Rà soát nhóm F](F-review.md) · [G.1](modules/G-customers-and-marketing/01-customers-and-promotions.md) · [F.4](modules/F-inventory-and-supply/04-counts-and-losses.md) · [F.3](modules/F-inventory-and-supply/03-purchases-and-replenishment.md) · [F.2](modules/F-inventory-and-supply/02-recipes-and-stock-deduction.md) · [F.1](modules/F-inventory-and-supply/01-materials.md) · [Rà soát nhóm D và E](E-review.md) · [E.4](modules/E-payments-and-finance/04-payables-and-reconciliation.md) · [E.3](modules/E-payments-and-finance/03-income-and-expenses.md) · [E.2](modules/E-payments-and-finance/02-taxes-and-invoices.md) · [E.1](modules/E-payments-and-finance/01-payments.md) · [D.1](modules/D-kitchen-and-printing/01-preparation-and-printing.md) · [Rà soát nhóm C](C-review.md) · [C.3](modules/C-sales-and-service/03-reservations-and-specialized-sales.md) · [C.2](modules/C-sales-and-service/02-tables-and-floor-service.md) · [C.1](modules/C-sales-and-service/01-orders.md) · [Rà soát nhóm B](B-review.md) · [B.5](modules/B-products-and-menus/05-prices.md) · [B.4](modules/B-products-and-menus/04-menus.md) · [B.3](modules/B-products-and-menus/03-combos.md) · [B.2](modules/B-products-and-menus/02-variants-and-options.md) · [B.1](modules/B-products-and-menus/01-products.md) · [Tổng kết nhóm A](A-summary.md) · [Rà soát A.8](A8-review.md) · [A.8](modules/A-organization-management/08-audit-security-and-platform.md) · [Rà soát A.7](A7-review.md) · [A.7](modules/A-organization-management/07-lifecycle-management.md) · [Rà soát A.6](A6-review.md) · [A.6](modules/A-organization-management/06-branch-operations.md) · [Rà soát A.5](A5-review.md) · [A.5](modules/A-organization-management/05-configuration-and-inheritance.md) · [Rà soát A.4](A4-review.md) · [A.4](modules/A-organization-management/04-data-ownership-and-sharing.md) · [Rà soát A.3](A3-review.md) · [A.3](modules/A-organization-management/03-roles-and-permissions.md) · [Rà soát A.2](A2-review.md) · [A.2](modules/A-organization-management/02-users-and-identity.md) · [A.1](modules/A-organization-management/01-business-structure.md) · [Rà soát A.1](A1-review.md)

Dành riêng cho người tra cứu. Đọc [phân tích nghiệp vụ](brainstorm/full/README.md) hoặc mở [bảng quyết định đã chốt](brainstorm/A1-Q01-Q05.md). Agent bỏ qua cả hai khi làm việc thường ngày.

[Bảng thuật ngữ và ví dụ phân biệt](glossary.md)

## Thứ tự đọc lần đầu
0. Bắt đầu với [BRD](BRD.md) để hiểu mục tiêu, yêu cầu đã chốt và tiêu chí nghiệm thu đề xuất.
1. Đọc [Phạm vi sản phẩm](product-scope.md) để hiểu tổng thể sản phẩm, người dùng và luồng vận hành.
2. Đọc [danh mục module](modules/README.md) gồm 10 nhóm và 49 module còn lại.
3. Đọc [A.1 — Cấu trúc tổ chức và quyền sở hữu](modules/A-organization-management/01-business-structure.md) để xem các câu hỏi và câu trả lời đã chốt. Sau đó đi theo thứ tự thảo luận đề xuất bên dưới.

## Sơ đồ tư duy về thứ tự thảo luận
```mermaid
mindmap
  root((F&B PRO))
    01 Nền tảng
      A M01–M05 Tổ chức và quản trị
      B M06–M10 Sản phẩm, thực đơn và giá
    02 Vòng đời đơn hàng
      C M12–M16 Bán hàng và phục vụ
      D M17–M19 Bếp, pha chế và in ấn
      E M20–M24 Thanh toán và tài chính
    03 Cung ứng
      F M25–M29 Kho và chuỗi cung ứng
    04 Trải nghiệm khách hàng
      G M30–M35 Khách hàng và marketing
      H M36–M40 Kênh bán hàng số và White-label
    05 Vận hành chuỗi và nền tảng
      I M41–M45 Nhân sự và quản lý chuỗi
      J M46–M50 Báo cáo, tích hợp và nền tảng
```

Đọc lần lượt từ 01 đến 05, theo thứ tự A–J. Khi thảo luận nhóm A, tham khảo thêm M40, M44 và M50 về nhận diện thương hiệu, nhượng quyền và quản trị nền tảng.

## Lộ trình thảo luận nhóm A
- A.1 Cấu trúc tổ chức và quyền sở hữu
  - A1-Q01 Tài khoản và doanh nghiệp — đã chốt · **V1**
  - A1-Q02 Tenant và Organization — đã chốt · **V1**
  - A1-Q03 Doanh nghiệp và chủ thể pháp lý — đã chốt · **V1 + Enhance** · đã chốt A1-R10–A1-R12 (BR-809–BR-811)
  - A1-Q04 Doanh nghiệp và thương hiệu — đã chốt · **V1 + Enhance**
  - A1-Q05 Thương hiệu và chi nhánh — đã chốt · **V1 + Enhance**
  - A1-Q06 Địa điểm vật lý và chi nhánh — đã chốt · **V1 + Enhance**
  - A1-Q07 Kho tổng, kho chi nhánh, cấp và trả hàng — đã chốt (BR-59–BR-88) · **V1 + Enhance**
  - A1-Q08 Bếp trung tâm và đơn vị sản xuất — đã chốt (BR-89–BR-110) · **Enhance**
  - A1-Q09 Nhượng quyền thương hiệu — đã chốt (BR-16, BR-111–BR-143) · **Enhance**
  - A1-Q10 Đồng sở hữu và góp vốn — đã chốt (BR-144–BR-173) · **Enhance**
  - A1-Q11 Chuyển nhượng quyền sở hữu — đã chốt (BR-174–BR-207) · **Enhance**
  - A1-Q12 Chia sẻ tài nguyên giữa các doanh nghiệp — đã chốt (BR-208–BR-243) · **Enhance**
- A.2 Người dùng và danh tính
  - [A2-Q01](modules/A-organization-management/02-users-and-identity.md) Mô hình tài khoản và định danh người dùng — đã chốt (BR-244–BR-275) · **V1 + Enhance**
  - [A2-Q02](modules/A-organization-management/02-users-and-identity.md) Hồ sơ người dùng — đã chốt (BR-276–BR-309, BR-427 · Mã hóa thông tin người dùng) · **V1 + Enhance**
  - [A2-Q03](modules/A-organization-management/02-users-and-identity.md) Khởi tạo và kích hoạt tài khoản — đã chốt (BR-310–BR-341) · **V1 + Enhance**
  - [A2-Q04](modules/A-organization-management/02-users-and-identity.md) Liên kết và tham gia doanh nghiệp — đã chốt (BR-342–BR-377) · **V1 + Enhance**
  - [A2-Q05](modules/A-organization-management/02-users-and-identity.md) Đăng nhập và xác thực — đã chốt (BR-274, BR-378–BR-426) · **V1 + Enhance + Đã loại**
  - [A2-Q06](modules/A-organization-management/02-users-and-identity.md) Mật khẩu, PIN và MFA — đã chốt (BR-428–BR-455) · **V1 + Enhance + Đã loại**
  - [A2-Q07](modules/A-organization-management/02-users-and-identity.md) Phiên trực tuyến — đã chốt (BR-456–BR-463) · **V1 + Enhance**
- [A.3](modules/A-organization-management/03-roles-and-permissions.md) Vai trò và phân quyền
  - A3-Q01 Mô hình vai trò và phân quyền · đã chốt (BR-464–BR-472) · **V1 + Enhance**
  - A3-Q02 Danh sách vai trò mặc định · đã chốt (BR-473–BR-480) · **V1 + Enhance**
  - A3-Q03 Cấu trúc quyền và phạm vi dữ liệu · đã chốt (BR-481–BR-489) · **V1 + Enhance**
  - A3-Q04 Cấp quyền, thu hồi và xử lý xung đột quyền · đã chốt (BR-490–BR-497) · **V1 + Enhance**
  - A3-Q05 Ma trận phân quyền mặc định · đã chốt (BR-498–BR-507) · **V1 + Enhance**
  - A3-Q06 Truy cập dữ liệu nhạy cảm và xác thực tăng cường · đã chốt (BR-508–BR-515) · **V1 + Enhance**
  - [Rà soát A.3](A3-review.md) · đã chốt A3-R01–A3-R08 (BR-516–BR-520, BR-812–BR-814) · **V1 + Enhance**
- [A.4](modules/A-organization-management/04-data-ownership-and-sharing.md) Quyền sở hữu và chia sẻ dữ liệu
  - A4-Q01 Sở hữu dữ liệu và cấp quản lý · đã chốt (BR-521–BR-526) · **V1 + Enhance**
  - A4-Q02 Chia sẻ giữa thương hiệu và chi nhánh · đã chốt (BR-527–BR-533) · **V1 + Enhance**
  - A4-Q03 Nền tảng truy cập và xuất dữ liệu · đã chốt (BR-534–BR-540) · **V1 + Enhance**
  - [Rà soát A.4](A4-review.md) · đã chốt A4-R01–A4-R02 (BR-541–BR-542) · **V1**
- [A.5](modules/A-organization-management/05-configuration-and-inheritance.md) Cấu hình và kế thừa
  - A5-Q01 Kế thừa và giá trị riêng · đã chốt (BR-543–BR-549) · **V1 + Enhance**
  - A5-Q02 Thay đổi cấu hình · đã chốt (BR-550–BR-556) · **V1 + Enhance**
  - A5-Q03 Cấu hình V1 và danh sách thiết lập ban đầu · đã chốt (BR-557–BR-563) · **V1 + Enhance**
  - [Rà soát A.5](A5-review.md) · đã chốt A5-R01 phạm vi bán hàng V1 (BR-564) · **V1 + Enhance**
- [A.6](modules/A-organization-management/06-branch-operations.md) Mô hình vận hành chi nhánh
  - A6-Q01 Vai trò bán hàng và luồng phục vụ · đã chốt (BR-565–BR-571) · **V1 + Enhance**
  - A6-Q02 Ca bán hàng và tiền mặt · đã chốt (BR-572–BR-578) · **V1 + Enhance**
  - A6-Q03 Trạng thái chi nhánh và gián đoạn · đã chốt (BR-579–BR-585) · **V1 + Enhance**
  - [Rà soát A.6](A6-review.md) · đã chốt A6-R01–A6-R03 (BR-586–BR-588) · **V1**
- [A.7](modules/A-organization-management/07-lifecycle-management.md) Quản lý vòng đời
  - A7-Q01 Đóng và lưu trữ đơn vị · đã chốt (BR-589–BR-595) · **V1 + Enhance**
  - A7-Q02 Tạm ngưng và đóng doanh nghiệp · đã chốt (BR-596–BR-602) · **V1 + Enhance**
  - A7-Q03 Hạn lưu và xóa dữ liệu · đã chốt (BR-603–BR-609) · **V1 + Enhance**
  - [Rà soát A.7](A7-review.md) · đã chốt A7-R01–A7-R03 (BR-610–BR-612) · **V1**
- [A.8](modules/A-organization-management/08-audit-security-and-platform.md) Kiểm soát, bảo mật và quản trị nền tảng
  - A8-Q01 Nhật ký kiểm soát · đã chốt (BR-613–BR-619) · **V1 + Enhance**
  - A8-Q02 Nhân sự nền tảng, khôi phục và tranh chấp · đã chốt (BR-620–BR-626) · **V1 + Enhance**
  - A8-Q03 Sự cố, sao lưu và phục hồi · đã chốt (BR-627–BR-633) · **V1 + Enhance**
  - [Rà soát A.8](A8-review.md) · đã chốt A8-R01–A8-R09 (BR-634–BR-636, BR-803–BR-808) · **V1**
- [Tổng kết nhóm A](A-summary.md)

## Lộ trình thảo luận nhóm B
- [B.1](modules/B-products-and-menus/01-products.md) Sản phẩm (M06)
  - B1-Q01 Món và danh mục · đã chốt (BR-637–BR-643) · **V1 + Enhance**
- [B.2](modules/B-products-and-menus/02-variants-and-options.md) Biến thể và tùy chọn món (M07)
  - B2-Q01 Size và tùy chọn · đã chốt (BR-644–BR-650) · **V1 + Enhance**
- [B.3](modules/B-products-and-menus/03-combos.md) Combo và set menu (M08)
  - B3-Q01 Combo · đã chốt (BR-651–BR-656) · **V1 + Enhance**
- [B.4](modules/B-products-and-menus/04-menus.md) Thực đơn (M09)
  - B4-Q01 Hiển thị thực đơn · đã chốt (BR-657–BR-662) · **V1 + Enhance**
- [B.5](modules/B-products-and-menus/05-prices.md) Giá bán (M10)
  - B5-Q01 Quy tắc giá bán · đã chốt (BR-663–BR-668) · **V1 + Enhance**
- [Rà soát nhóm B](B-review.md) · đã chốt B5-R01–B5-R02 (BR-669–BR-670) · **V1**

## Lộ trình thảo luận nhóm C
- [C.1](modules/C-sales-and-service/01-orders.md) Đơn hàng (M13)
  - C1-Q01 Vòng đời đơn hàng · đã chốt (BR-671–BR-677) · **V1 + Enhance**
- [C.2](modules/C-sales-and-service/02-tables-and-floor-service.md) Bàn và phục vụ (M12, M15)
  - C2-Q01 Bàn và phục vụ · đã chốt (BR-678–BR-684) · **V1 + Enhance**
- [C.3](modules/C-sales-and-service/03-reservations-and-specialized-sales.md) Đặt bàn và bán hàng đặc thù (M14, M16)
  - C3-Q01 Đặt bàn và bán hàng đặc thù · đã chốt (BR-685–BR-689) · **Enhance**
- [Rà soát nhóm C](C-review.md) · đã chốt C3-R01–C3-R03 (BR-690–BR-692) · **V1**

## Lộ trình thảo luận nhóm D
- [D.1](modules/D-kitchen-and-printing/01-preparation-and-printing.md) Chế biến và in ấn (M17–M19)
  - D1-Q01 Chế biến và in ấn · đã chốt (BR-693–BR-698) · **V1 + Enhance**

## Lộ trình thảo luận nhóm E
- [E.1](modules/E-payments-and-finance/01-payments.md) Thanh toán (M20)
  - E1-Q01 Thanh toán · đã chốt (BR-699–BR-706) · **V1 + Enhance**
- [E.2](modules/E-payments-and-finance/02-taxes-and-invoices.md) Thuế và hóa đơn (M21)
  - E2-Q01 Thuế và hóa đơn · đã chốt (BR-707–BR-713) · **V1 + Enhance**
- [E.3](modules/E-payments-and-finance/03-income-and-expenses.md) Thu chi (M23)
  - E3-Q01 Thu chi · đã chốt (BR-714–BR-720) · **V1 + Enhance**
- [E.4](modules/E-payments-and-finance/04-payables-and-reconciliation.md) Công nợ và đối soát (M24)
  - E4-Q01 Công nợ và đối soát · đã chốt (BR-721–BR-727) · **V1 + Enhance**
- M22 Ca bán hàng · đã chốt tại A6-Q02 (BR-572–BR-578)
- [Rà soát nhóm D và E](E-review.md) · đã chốt E4-R01–E4-R02 (BR-728–BR-729) · **V1**

## Lộ trình thảo luận nhóm F
- [F.1](modules/F-inventory-and-supply/01-materials.md) Nguyên vật liệu (M25)
  - F1-Q01 Nguyên vật liệu · đã chốt (BR-730–BR-735) · **V1 + Enhance**
- [F.2](modules/F-inventory-and-supply/02-recipes-and-stock-deduction.md) Công thức và trừ tồn (M26, M27)
  - F2-Q01 Công thức và trừ tồn · đã chốt (BR-736–BR-743) · **V1 + Enhance**
- [F.3](modules/F-inventory-and-supply/03-purchases-and-replenishment.md) Nhập mua và cấp hàng (M27, M28)
  - F3-Q01 Nhập mua và cấp hàng · đã chốt (BR-744–BR-751) · **V1 + Enhance**
- [F.4](modules/F-inventory-and-supply/04-counts-and-losses.md) Kiểm kê và hao hụt (M27)
  - F4-Q01 Kiểm kê và hao hụt · đã chốt (BR-752–BR-759) · **V1 + Enhance**
- M29 Sản xuất và bếp trung tâm · đã chốt tại A1-Q08 (BR-89–BR-110) · **Enhance**
- [Rà soát nhóm F](F-review.md) · đã chốt F4-R01–F4-R03 (BR-760–BR-762) · **V1 + Enhance**

## Lộ trình thảo luận nhóm G
- [G.1](modules/G-customers-and-marketing/01-customers-and-promotions.md) Khách hàng, tích điểm, khuyến mãi, thẻ trả trước, tin nhắn và đánh giá (M30–M35)
  - G1-Q01 Nhóm G trong V1 · đã chốt (BR-763–BR-768) · **V1 + Enhance**

## Lộ trình thảo luận nhóm H
- [H.1](modules/H-digital-sales/01-digital-channels.md) Đặt món bằng QR, website, giao hàng, ứng dụng khách và giao diện thương hiệu (M36–M40)
  - H1-Q01 Nhóm H trong V1 · đã chốt (BR-769–BR-774) · **V1 + Enhance**

## Lộ trình thảo luận nhóm I
- [I.1](modules/I-workforce-and-chains/01-workforce-and-chain-operations.md) Xếp ca, chấm công, lương, vận hành chuỗi và thiết bị (M41–M45)
  - I1-Q01 Nhóm I trong V1 · đã chốt (BR-775–BR-781) · **V1 + Enhance**

## Lộ trình thảo luận nhóm J
- [J.1](modules/J-reporting-integrations-and-platform/01-reporting.md) Báo cáo vận hành (M46)
  - J1-Q01 Báo cáo vận hành · đã chốt (BR-782–BR-788) · **V1 + Enhance**
- [J.2](modules/J-reporting-integrations-and-platform/02-notifications-integrations-and-devices.md) Thông báo, tích hợp và thiết bị (M47–M49)
  - J2-Q01 Thông báo, tích hợp và thiết bị trong V1 · đã chốt (BR-789–BR-793) · **V1 + Enhance**
- [J.3](modules/J-reporting-integrations-and-platform/03-service-plans-and-fees.md) Gói dịch vụ và phí (M50)
  - J3-Q01 Gói dịch vụ và phí trong V1 · đã chốt (BR-794–BR-798) · **V1 + Enhance**
- [Rà soát nhóm G–J](J-review.md) · đã chốt J3-R01–J3-R04 (BR-799–BR-802) · **V1**

[Ứng dụng](product-architecture.md) · PA-Q02 Ứng dụng trong V1 · đã chốt · **V1 + Enhance**

[Thiết kế kỹ thuật](technical-design.md) · T1-Q01 Công nghệ cho đợt 1 · đã chốt · T1-Q02 Bảo vệ dữ liệu và quyền · đã chốt · T1-Q03 Mô hình dữ liệu cho bán hàng · đã chốt · T1-Q04 Xây dựng đợt 1 · đã chốt

[SRS](srs/00-common.md) · Phần chung · đã duyệt · [Bảng đối chiếu yêu cầu](srs/traceability.md) · mỗi phần xây dựng sẽ có SRS riêng

Đã duyệt · [SRS phần 1a](srs/01a-accounts-and-sign-in.md) · [Cấu trúc mã nguồn](code-structure.md) · [Thiết kế cơ sở dữ liệu](database-design.md)

[Cách kiểm thử](tests/README.md) · đã chốt TDD · test case [phần 0](tests/part-0.md) và [phần 1a](tests/part-1a.md) · bản nháp chờ duyệt
