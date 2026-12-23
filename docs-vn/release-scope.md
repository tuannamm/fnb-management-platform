# Phạm vi V1 để vận hành thực tế và các nâng cấp tùy chọn

**Đã chốt thay đổi phạm vi.** Loại ứng dụng POS chuyên dụng (APP-03 và M11) và xử lý ngoại tuyến trên mọi ứng dụng. Không đăng nhập, cấp quyền hay ghi giao dịch ngoại tuyến, không lưu giao dịch chờ phát lại. Giữ mã cũ để đối chiếu. Quyết định này thay thế các ví dụ trước và đề xuất A2-Q07 có liên quan.

**Đã chốt ưu tiên phát hành.** V1 bắt buộc cho các luồng đã chọn. Enhance chỉ cân nhắc khi cần, chưa cam kết triển khai. Với mục hỗn hợp, chỉ thực hiện phần V1. Mục đã loại nằm ngoài sản phẩm.

## Cách đọc bản rà soát

Xem ưu tiên dưới từng quyết định tại [A.1](modules/A-organization-management/01-business-structure.md), [A.2](modules/A-organization-management/02-users-and-identity.md), [A.3](modules/A-organization-management/03-roles-and-permissions.md), [A.4](modules/A-organization-management/04-data-ownership-and-sharing.md), [A.5](modules/A-organization-management/05-configuration-and-inheritance.md), [A.6](modules/A-organization-management/06-branch-operations.md), [A.7](modules/A-organization-management/07-lifecycle-management.md), [A.8](modules/A-organization-management/08-audit-security-and-platform.md), [B.1](modules/B-products-and-menus/01-products.md), [B.2](modules/B-products-and-menus/02-variants-and-options.md), [B.3](modules/B-products-and-menus/03-combos.md), [B.4](modules/B-products-and-menus/04-menus.md), [B.5](modules/B-products-and-menus/05-prices.md), [C.1](modules/C-sales-and-service/01-orders.md), [C.2](modules/C-sales-and-service/02-tables-and-floor-service.md), [C.3](modules/C-sales-and-service/03-reservations-and-specialized-sales.md), [D.1](modules/D-kitchen-and-printing/01-preparation-and-printing.md), [E.1](modules/E-payments-and-finance/01-payments.md), [E.2](modules/E-payments-and-finance/02-taxes-and-invoices.md), [E.3](modules/E-payments-and-finance/03-income-and-expenses.md), [E.4](modules/E-payments-and-finance/04-payables-and-reconciliation.md), [F.1](modules/F-inventory-and-supply/01-materials.md), [F.2](modules/F-inventory-and-supply/02-recipes-and-stock-deduction.md), [F.3](modules/F-inventory-and-supply/03-purchases-and-replenishment.md), [F.4](modules/F-inventory-and-supply/04-counts-and-losses.md), [G.1](modules/G-customers-and-marketing/01-customers-and-promotions.md), [H.1](modules/H-digital-sales/01-digital-channels.md), [I.1](modules/I-workforce-and-chains/01-workforce-and-chain-operations.md), [J.1](modules/J-reporting-integrations-and-platform/01-reporting.md), [J.2](modules/J-reporting-integrations-and-platform/02-notifications-integrations-and-devices.md), [J.3](modules/J-reporting-integrations-and-platform/03-service-plans-and-fees.md) hoặc [BRD](BRD.md). Mỗi quyết định chỉ tính một lần. Kịch bản nghiệm thu áp dụng cùng ưu tiên. Đã chốt đến J3-R04. Phần danh mục còn lại vẫn mở.

- V1 phải cách ly doanh nghiệp, giới hạn quyền, lưu lịch sử, áp dụng MFA bắt buộc, thu hồi truy cập và mã hóa toàn bộ thông tin người dùng lưu trữ (BR-427). Dù hoãn thu thập giấy tờ, dữ liệu đã thu vẫn phải được bảo vệ.
- Bắt đầu bằng yêu cầu cấp nguyên liệu thủ công từ chi nhánh đến kho tổng, xuất, nhận và kiểm tra chênh lệch. Cân nhắc tự động hóa khi xử lý thủ công gây chậm trễ.
- Xem lại đơn vị sản xuất, nhượng quyền, góp vốn, chuyển nhượng và chia sẻ với đối tác khi có nghiệp vụ thực tế. Chưa cấp quyền liên doanh nghiệp qua các chức năng này.
- V1 ghi đơn trên trình duyệt, xác nhận thanh toán thủ công và có ca bán hàng (BR-564). Không mặc định phải có máy bán hàng tại quầy. Khách tự đặt, cổng thanh toán và giao hàng thuộc Enhance. Khi mất mạng nên chặn gửi mới và kiểm tra kết quả trên máy chủ trước khi thử lại giao dịch chưa rõ trạng thái.
- A2-Q07 đã chốt phiên trực tuyến (BR-456–BR-463). Quản lý thiết bị tập trung và bàn giao kiosk thuộc Enhance.

## Các đợt xây dựng V1

BR-636 quy định thứ tự làm việc trong V1. Đợt sau vẫn thuộc V1, không phải Enhance.

| Đợt | Mục tiêu | Nội dung chính |
|---|---|---|
| 1 | Một quán bán được trọn ngày | Thiết lập, tài khoản, MFA, vai trò, menu, giá, đơn hàng, thanh toán, hóa đơn điện tử, ca, mã hóa, nhật ký, sao lưu · Báo cáo ngày, theo món và theo lý do (BR-782, BR-784, BR-786–BR-787) · Danh sách thông báo (BR-789–BR-790) · Phân công sự cố và khôi phục thử (BR-803) |
| 2 | Một chuỗi vận hành nhiều quán | Kho, yêu cầu cấp hàng, nhiều thương hiệu, combo, trang menu cho khách, đổi giá hàng loạt, thu chi, công nợ, đối soát, ủy quyền, điều chuyển giữa các quán, lưu trữ chi nhánh · Việc cần xử lý liên chi nhánh (BR-779) · Tiền bán nền tảng, so sánh chi nhánh và chi phí bên cạnh tiền bán (BR-783, BR-785, BR-788) · Hoàn tiền trên nền tảng, so sánh các chi nhánh của mình và file khớp báo cáo (BR-799–BR-801) |
| 3 | Nền tảng phục vụ nhiều doanh nghiệp | Quyền hỗ trợ, xuất toàn bộ, tạm ngưng, đóng doanh nghiệp, xóa tự động theo hạn, trang trạng thái · Dùng thử và ghi nhận phí dịch vụ (BR-794–BR-798) · Đóng sau khi hết dùng thử (BR-802) · Khóa vì tranh chấp, đóng và các quyền truy cập song song (BR-804–BR-808) |

Đợt 1 hiển thị tên thương hiệu và logo nếu có trên biên nhận (BR-774). Đợt 2 bổ sung thông tin chi nhánh và nhận diện thương hiệu trên trang menu chỉ để xem (BR-772, BR-774), nhập tay đơn từ nền tảng và đối soát thủ công (BR-770). Kết nối tự động với nền tảng thuộc Enhance.

## Thống kê quyết định

| Chủ đề | V1 | Enhance | Tách hai phần | Đã loại |
|---|---:|---:|---:|---:|
| A1-Q01 · Tài khoản | 3 | 0 | 0 | 0 |
| A1-Q02 · Cách ly doanh nghiệp | 4 | 0 | 0 | 0 |
| A1-Q03 · Chủ thể pháp lý | 2 | 1 | 4 | 0 |
| A1-Q04 · Thương hiệu | 7 | 1 | 4 | 0 |
| A1-Q05 · Chi nhánh | 6 | 6 | 6 | 0 |
| A1-Q06 · Địa điểm | 6 | 4 | 4 | 0 |
| A1-Q07 · Kho và cấp hàng | 9 | 10 | 11 | 0 |
| A1-Q08 · Đơn vị sản xuất | 0 | 22 | 0 | 0 |
| A1-Q09 · Nhượng quyền | 0 | 33 | 0 | 0 |
| A1-Q10 · Góp vốn | 0 | 30 | 0 | 0 |
| A1-Q11 · Chuyển nhượng | 0 | 34 | 0 | 0 |
| A1-Q12 · Chia sẻ liên doanh nghiệp | 0 | 36 | 0 | 0 |
| A1-R10–R12 · Chủ thể pháp lý trong V1 | 2 | 0 | 1 | 0 |
| A2-Q01 · Định danh | 21 | 5 | 6 | 0 |
| A2-Q02 · Hồ sơ | 12 | 16 | 7 | 0 |
| A2-Q03 · Kích hoạt | 21 | 4 | 7 | 0 |
| A2-Q04 · Tư cách thành viên | 24 | 7 | 5 | 0 |
| A2-Q05 · Đăng nhập | 14 | 19 | 6 | 10 |
| A2-Q06 · Mật khẩu, PIN và MFA | 13 | 9 | 5 | 1 |
| A2-Q07 · Phiên trực tuyến | 1 | 0 | 7 | 0 |
| A2-R01 · Xác minh số điện thoại và email | 0 | 0 | 1 | 0 |
| A3-Q01 · Mô hình vai trò và phân quyền | 5 | 0 | 4 | 0 |
| A3-Q02 · Danh sách vai trò mặc định | 3 | 0 | 5 | 0 |
| A3-Q03 · Cấu trúc quyền và phạm vi dữ liệu | 5 | 0 | 4 | 0 |
| A3-Q04 · Cấp quyền, thu hồi và xử lý xung đột quyền | 5 | 0 | 3 | 0 |
| A3-Q05 · Ma trận phân quyền mặc định | 6 | 0 | 4 | 0 |
| A3-Q06 · Truy cập dữ liệu nhạy cảm và xác thực tăng cường | 3 | 0 | 5 | 0 |
| A3-R01–R05 · Quyết định từ rà soát A.3 | 5 | 0 | 0 | 0 |
| A3-R06–R08 · Quyết định trước khi thiết kế | 2 | 0 | 1 | 0 |
| A4-Q01 · Sở hữu dữ liệu và cấp quản lý | 3 | 0 | 3 | 0 |
| A4-Q02 · Chia sẻ giữa thương hiệu và chi nhánh | 3 | 0 | 4 | 0 |
| A4-Q03 · Nền tảng truy cập và xuất dữ liệu | 5 | 0 | 2 | 0 |
| A4-R01–R02 · Quyết định từ rà soát A.4 | 2 | 0 | 0 | 0 |
| A5-Q01 · Kế thừa và giá trị riêng | 3 | 0 | 4 | 0 |
| A5-Q02 · Thay đổi cấu hình | 4 | 0 | 3 | 0 |
| A5-Q03 · Cấu hình V1 và danh sách thiết lập ban đầu | 4 | 0 | 3 | 0 |
| A5-R01 · Phạm vi bán hàng V1 | 0 | 0 | 1 | 0 |
| A6-Q01 · Vai trò bán hàng và luồng phục vụ | 5 | 0 | 2 | 0 |
| A6-Q02 · Ca bán hàng và tiền mặt | 4 | 0 | 3 | 0 |
| A6-Q03 · Trạng thái chi nhánh và gián đoạn | 2 | 0 | 5 | 0 |
| A6-R01–R03 · Quyết định từ rà soát A.6 | 3 | 0 | 0 | 0 |
| A7-Q01 · Đóng và lưu trữ đơn vị | 5 | 0 | 2 | 0 |
| A7-Q02 · Tạm ngưng và đóng doanh nghiệp | 5 | 0 | 2 | 0 |
| A7-Q03 · Hạn lưu và xóa dữ liệu | 4 | 0 | 3 | 0 |
| A7-R01–R03 · Quyết định từ rà soát A.7 | 3 | 0 | 0 | 0 |
| A8-Q01 · Nhật ký kiểm soát | 4 | 0 | 3 | 0 |
| A8-Q02 · Nhân sự nền tảng, khôi phục và tranh chấp | 3 | 0 | 4 | 0 |
| A8-Q03 · Sự cố, sao lưu và phục hồi | 4 | 0 | 3 | 0 |
| A8-R01–R03 · Quyết định từ rà soát A.8 | 3 | 0 | 0 | 0 |
| A8-R04–R09 · Quyết định từ mockup Platform | 6 | 0 | 0 | 0 |
| B1-Q01 · Món và danh mục | 4 | 0 | 3 | 0 |
| B2-Q01 · Size và tùy chọn | 4 | 0 | 3 | 0 |
| B3-Q01 · Combo | 4 | 0 | 2 | 0 |
| B4-Q01 · Hiển thị thực đơn | 4 | 0 | 2 | 0 |
| B5-Q01 · Quy tắc giá bán | 3 | 0 | 3 | 0 |
| B5-R01–R02 · Quyết định từ rà soát nhóm B | 2 | 0 | 0 | 0 |
| C1-Q01 · Vòng đời đơn hàng | 4 | 0 | 3 | 0 |
| C2-Q01 · Bàn và phục vụ | 3 | 0 | 4 | 0 |
| C3-Q01 · Đặt bàn và bán hàng đặc thù | 0 | 5 | 0 | 0 |
| C3-R01–R03 · Quyết định từ rà soát nhóm C | 3 | 0 | 0 | 0 |
| D1-Q01 · Chế biến và in ấn | 4 | 0 | 2 | 0 |
| E1-Q01 · Thanh toán | 4 | 0 | 4 | 0 |
| E2-Q01 · Thuế và hóa đơn | 3 | 0 | 4 | 0 |
| E3-Q01 · Thu chi | 2 | 0 | 5 | 0 |
| E4-Q01 · Công nợ và đối soát | 2 | 0 | 5 | 0 |
| E4-R01–R02 · Quyết định từ rà soát nhóm D và E | 2 | 0 | 0 | 0 |
| F1-Q01 · Nguyên vật liệu | 2 | 0 | 4 | 0 |
| F2-Q01 · Công thức và trừ tồn | 5 | 0 | 3 | 0 |
| F3-Q01 · Nhập mua và cấp hàng | 5 | 0 | 3 | 0 |
| F4-Q01 · Kiểm kê và hao hụt | 5 | 0 | 3 | 0 |
| F4-R01–R03 · Quyết định từ rà soát nhóm F | 2 | 0 | 1 | 0 |
| G1-Q01 · Nhóm G trong V1 | 0 | 4 | 2 | 0 |
| H1-Q01 · Nhóm H trong V1 | 0 | 3 | 3 | 0 |
| I1-Q01 · Nhóm I trong V1 | 1 | 2 | 4 | 0 |
| J1-Q01 · Báo cáo vận hành | 2 | 0 | 5 | 0 |
| J2-Q01 · Thông báo, tích hợp và thiết bị | 0 | 1 | 4 | 0 |
| J3-Q01 · Gói dịch vụ và phí | 2 | 0 | 3 | 0 |
| J3-R01–R04 · Quyết định từ rà soát nhóm G–J | 4 | 0 | 0 | 0 |
| Tổng | 330 | 252 | 222 | 11 |

## Quyết định đã loại

- Đăng nhập, chuyển nhân viên, khóa và duyệt trên POS · BR-401, BR-403, BR-406, BR-407.
- Truy cập, giao dịch, thu hồi quyền và dùng PIN ngoại tuyến · BR-415–BR-420, BR-443.
- BR-23, BR-426, BR-435 và BR-436 giữ phần áp dụng trực tuyến. Các ví dụ cũ về POS và ngoại tuyến không còn hiệu lực.

## Tra cứu phần nâng cấp sau

Ở cột cuối chỉ hoãn phần mang nhãn Enhance. Xem ranh giới cụ thể trong [BRD](BRD.md).

| Chủ đề | Hoãn toàn bộ | V1 + Enhance |
|---|---|---|
| A1-Q01 | — | — |
| A1-Q02 | — | — |
| A1-Q03 | BR-14 | BR-08, BR-11–BR-13 |
| A1-Q04 | BR-24 | BR-16, BR-21–BR-23 |
| A1-Q05 | BR-30, BR-32–BR-33, BR-38, BR-40–BR-41 | BR-29, BR-31, BR-36, BR-39, BR-42–BR-43 |
| A1-Q06 | BR-47, BR-49–BR-50, BR-55 | BR-48, BR-52–BR-53, BR-57 |
| A1-Q07 | BR-60, BR-62, BR-64, BR-66, BR-74, BR-80, BR-83, BR-85–BR-86, BR-88 | BR-61, BR-65, BR-72–BR-73, BR-75–BR-77, BR-79, BR-81–BR-82, BR-84 |
| A1-Q08 | BR-89–BR-110 | — |
| A1-Q09 | BR-111–BR-143 | — |
| A1-Q10 | BR-144–BR-173 | — |
| A1-Q11 | BR-174–BR-207 | — |
| A1-Q12 | BR-208–BR-243 | — |
| A1-R10–R12 | — | BR-809 |
| A2-Q01 | BR-253, BR-256, BR-264, BR-271, BR-275 | BR-251, BR-266, BR-269–BR-270, BR-273–BR-274 |
| A2-Q02 | BR-280, BR-284, BR-288–BR-291, BR-294–BR-296, BR-298, BR-300–BR-305 | BR-276, BR-278, BR-281–BR-282, BR-285–BR-286, BR-299 |
| A2-Q03 | BR-314, BR-319, BR-321, BR-332 | BR-313, BR-315, BR-318, BR-320, BR-322, BR-334, BR-336 |
| A2-Q04 | BR-350, BR-354, BR-356, BR-362, BR-369, BR-374, BR-376 | BR-343, BR-352, BR-355, BR-363, BR-368 |
| A2-Q05 | BR-381, BR-387–BR-394, BR-402, BR-404–BR-405, BR-408–BR-414 | BR-378–BR-379, BR-383, BR-423–BR-425 |
| A2-Q06 | BR-436–BR-442, BR-447–BR-448 | BR-428, BR-444–BR-445, BR-450–BR-451 |
| A2-Q07 | — | BR-456–BR-461, BR-463 |
| A2-R01 | — | BR-815 |
| A3-Q01 | — | BR-466, BR-469–BR-471 |
| A3-Q02 | — | BR-474–BR-478 |
| A3-Q03 | — | BR-483–BR-484, BR-486–BR-487 |
| A3-Q04 | — | BR-490, BR-494, BR-497 |
| A3-Q05 | — | BR-499, BR-501, BR-503, BR-507 |
| A3-Q06 | — | BR-508–BR-510, BR-512, BR-515 |
| A3-R01–R05 | — | — |
| A3-R06–R08 | — | BR-813 |
| A4-Q01 | — | BR-523–BR-524, BR-526 |
| A4-Q02 | — | BR-527, BR-529–BR-530, BR-532 |
| A4-Q03 | — | BR-535, BR-539 |
| A4-R01–R02 | — | — |
| A5-Q01 | — | BR-543–BR-544, BR-547–BR-548 |
| A5-Q02 | — | BR-551, BR-553, BR-555 |
| A5-Q03 | — | BR-557, BR-561, BR-563 |
| A5-R01 | — | BR-564 |
| A6-Q01 | — | BR-568–BR-569 |
| A6-Q02 | — | BR-572, BR-574–BR-575 |
| A6-Q03 | — | BR-579–BR-580, BR-583–BR-585 |
| A6-R01–R03 | — | — |
| A7-Q01 | — | BR-591, BR-595 |
| A7-Q02 | — | BR-597, BR-600 |
| A7-Q03 | — | BR-603, BR-606, BR-609 |
| A7-R01–R03 | — | — |
| A8-Q01 | — | BR-613, BR-618–BR-619 |
| A8-Q02 | — | BR-620–BR-622, BR-626 |
| A8-Q03 | — | BR-627, BR-629–BR-630 |
| A8-R01–R03 | — | — |
| B1-Q01 | — | BR-637–BR-639 |
| B2-Q01 | — | BR-645–BR-647 |
| B3-Q01 | — | BR-651–BR-652 |
| B4-Q01 | — | BR-659, BR-662 |
| B5-Q01 | — | BR-666–BR-668 |
| B5-R01–R02 | — | — |
| C1-Q01 | — | BR-671, BR-673, BR-675 |
| C2-Q01 | — | BR-678–BR-681 |
| C3-Q01 | BR-685–BR-689 | — |
| C3-R01–R03 | — | — |
| D1-Q01 | — | BR-693, BR-697 |
| E1-Q01 | — | BR-699–BR-700, BR-702–BR-703 |
| E2-Q01 | — | BR-707, BR-709–BR-710, BR-713 |
| E3-Q01 | — | BR-714–BR-716, BR-718, BR-720 |
| E4-Q01 | — | BR-721, BR-723–BR-725, BR-727 |
| E4-R01–R02 | — | — |
| F1-Q01 | — | BR-730, BR-732–BR-734 |
| F2-Q01 | — | BR-736, BR-741–BR-742 |
| F3-Q01 | — | BR-744, BR-748–BR-749 |
| F4-Q01 | — | BR-752, BR-755, BR-759 |
| F4-R01–R03 | — | BR-761 |
| G1-Q01 | BR-763–BR-764, BR-766–BR-767 | BR-765, BR-768 |
| H1-Q01 | BR-769, BR-771, BR-773 | BR-770, BR-772, BR-774 |
| I1-Q01 | BR-775–BR-776 | BR-777–BR-778, BR-780–BR-781 |
| J1-Q01 | — | BR-782, BR-785–BR-788 |
| J2-Q01 | BR-792 | BR-789–BR-791, BR-793 |
| J3-Q01 | — | BR-795, BR-797–BR-798 |
