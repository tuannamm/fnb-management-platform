# Rà soát A.3 · Vai trò và phân quyền

[Thứ tự đọc](README.md) · [Quyết định](modules/A-organization-management/03-roles-and-permissions.md) · [BRD](BRD.md) · [Phạm vi phát hành](release-scope.md)

Đã ghi nhận đủ sáu chủ đề. Bản rà soát phát hiện năm khoảng trống A3-R01–A3-R05, đã chốt theo phương án B tại BR-516–BR-520. Lần rà trước khi thiết kế phát hiện thêm ba khoảng trống A3-R06–A3-R08, đã chốt theo phương án B tại BR-812–BR-814. Cả 60 quyết định đều có phần cần thực hiện cho V1. BR-517 sửa BR-491 và BR-497. Đây là rà soát đặc tả. Chưa kiểm thử trên phần mềm.

| Chủ đề | BRD | Chỉ V1 | Chỉ Enhance | Hỗn hợp | Đã loại | Tổng |
|---|---|---:|---:|---:|---:|---:|
| A3-Q01 · Mô hình vai trò và phân quyền | BR-464–BR-472 | 5 | 0 | 4 | 0 | 9 |
| A3-Q02 · Danh sách vai trò mặc định | BR-473–BR-480 | 3 | 0 | 5 | 0 | 8 |
| A3-Q03 · Cấu trúc quyền và phạm vi dữ liệu | BR-481–BR-489 | 5 | 0 | 4 | 0 | 9 |
| A3-Q04 · Cấp quyền, thu hồi và xử lý xung đột quyền | BR-490–BR-497 | 5 | 0 | 3 | 0 | 8 |
| A3-Q05 · Ma trận phân quyền mặc định | BR-498–BR-507 | 6 | 0 | 4 | 0 | 10 |
| A3-Q06 · Truy cập dữ liệu nhạy cảm và xác thực tăng cường | BR-508–BR-515 | 3 | 0 | 5 | 0 | 8 |
| A3-R01–R05 · Quyết định từ rà soát | BR-516–BR-520 | 5 | 0 | 0 | 0 | 5 |
| A3-R06–R08 · Quyết định trước khi thiết kế | BR-812–BR-814 | 2 | 0 | 1 | 0 | 3 |
| Tổng | BR-464–BR-520, BR-812–BR-814 | 34 | 0 | 26 | 0 | 60 |

## Luồng kiểm tra quyền V1

```text
Yêu cầu → phiên hợp lệ với quyền đang dùng
    → tư cách thành viên còn hiệu lực và không bị đình chỉ
    → vai trò và ủy quyền bao phủ hành động, phạm vi
    → xác thực tăng cường nếu cần
    → kiểm tra lại quyền hiện tại và điều kiện nghiệp vụ
    → duyệt độc lập nếu module yêu cầu
    → chỉ trả trường được phép → ghi kết quả
```

## Đối chiếu nghiệp vụ

| Quy tắc đối chiếu | Kết quả |
|---|---|
| BR-464, BR-473, BR-478 | Nhất quán. Sở hữu không tự cấp quyền. Chủ sở hữu cần vai trò để quản trị hoặc xem báo cáo. |
| BR-466, BR-491 | Nhất quán. Bổ nhiệm người khác cần xác thực lại. Tự gán quyền nhạy cảm cần quản trị viên khác. A3-R04 xét trường hợp kết hợp cả hai. |
| BR-467, BR-468, BR-495 | Nhất quán. Rời vai trò thông thường cần người kế nhiệm. Đình chỉ khẩn cấp không phải chờ. |
| BR-471, BR-484, BR-506–BR-507 | Nhất quán. Quyền từ các lần gán khác nhau không mở rộng phạm vi của nhau. |
| BR-486, BR-501, BR-509–BR-510 | Nhất quán. Chỉ MFA không làm lộ giá trị đã che. |
| BR-458, BR-461, BR-513–BR-514 | Nhất quán. Hạn phiên theo quyền đang dùng và kiểm tra lại quyền trước khi thực thi. |
| BR-463, BR-496, BR-515 | Nhất quán. Ghi thay đổi và truy cập mà không chứa giá trị nhạy cảm. |

## Quyết định đã chốt từ rà soát

Mỗi tình huống giữ lại các phương án đã cân nhắc. Quy tắc chính xác nằm trong BRD.

### A3-R01 · Ai giữ quyền duyệt trong V1? (BR-476–BR-478, BR-503–BR-504)

Chín vai trò có thể tạo hoặc ghi nhận. Không vai trò nào mặc định được duyệt chênh lệch kho, phiếu chi hoặc giá, còn vai trò duyệt chuyên biệt thuộc Enhance. Phiếu thiếu 1 kg sẽ treo mãi vì không ai duyệt được. Cũng chưa có vai trò nào được ghi rõ quyền xem giá vốn.

- **A.** Đưa các vai trò duyệt chuyên biệt vào V1.
- **B.** Organization Admin cấp tùy chọn duyệt và xem giá vốn có sẵn trên đúng lần gán vai trò, tương tự cách ủy quyền tại BR-487. Từng module liệt kê vai trò đủ điều kiện.
- **C.** Mặc định cho Organization Admin mọi quyền duyệt.

Đã chốt: **B** (BR-516). Vẫn giữ chín vai trò. C mâu thuẫn với BR-473.

### A3-R02 · Doanh nghiệp một người hoàn tất nghiệp vụ cần duyệt độc lập thế nào? (BR-465, BR-491, BR-497)

BR-465 cho phép chỉ có một quản trị viên. BR-497 chặn tự duyệt và BR-491 không cho ngoại lệ với giao dịch. Chủ quán tự vận hành một mình không thể hoàn tất giao dịch cần duyệt.

- **A.** Chặn đến khi có người thứ hai đủ điều kiện.
- **B.** Khi không có người duyệt nào khác đủ điều kiện, cho tự xác nhận bằng MFA, lý do và nhật ký ghi rõ "chưa được duyệt độc lập". Từng module có thể loại trừ giao dịch cụ thể.
- **C.** Cho doanh nghiệp tắt duyệt độc lập.

Đã chốt: **B** (BR-517). Phương án này sửa BR-491 và BR-497. Ngoại lệ chấm dứt khi có người duyệt khác đủ điều kiện.

### A3-R03 · Vai trò xử lý ra sao khi HR điều chuyển nhân viên? (BR-475, BR-489–BR-490, BR-493)

HR được đổi phân công nhưng chỉ Organization Admin được cấp vai trò. BR-493 yêu cầu kết thúc vai trò cũ và mở vai trò mới cùng lúc. HR chuyển Lan từ CN01 sang CN02 nhưng chưa ai cấp vai trò tại CN02.

- **A.** HR chuyển nguyên vai trò sang chi nhánh mới.
- **B.** HR lên lịch điều chuyển, hệ thống gửi yêu cầu cấp vai trò đến Organization Admin. Vai trò gắn với phân công cũ kết thúc đúng ngày hiệu lực. Vai trò mới chỉ bắt đầu khi được duyệt, HR được cảnh báo nếu còn chờ.
- **C.** Chỉ Organization Admin được điều chuyển nhân viên có vai trò.

Đã chốt: **B** (BR-518). HR không có thêm quyền cấp vai trò.

### A3-R04 · Giữ tính độc lập của quản trị viên thứ hai thế nào? (BR-466, BR-491)

Lan và Nam là quản trị viên. Lan bổ nhiệm Hà, sau đó Hà duyệt cho Lan làm Accountant. Hoặc Lan đình chỉ Nam rồi dùng ngoại lệ quản trị viên duy nhất. BR-491 cấm cách thứ hai nhưng chưa có kiểm tra để phát hiện.

- **A.** Chỉ dựa vào nhật ký và thông báo.
- **B.** Quản trị viên được người yêu cầu bổ nhiệm trong 24 giờ gần nhất không được duyệt cho người đó. Khóa ngoại lệ quản trị viên duy nhất trong 24 giờ sau khi người yêu cầu đình chỉ hoặc gỡ một quản trị viên khác. Thông báo cho mọi quản trị viên trong cả hai trường hợp.
- **C.** Bắt buộc hai người duyệt mọi lần bổ nhiệm quản trị viên trong V1.

Đã chốt: **B** (BR-519). C kéo phần Enhance của BR-466 vào V1.

### A3-R05 · Một nhãn nhạy cảm có dùng chung cho mọi kiểm soát không? (BR-444, BR-458, BR-491, BR-508, BR-512)

BR-508 định nghĩa quyền nhạy cảm cho việc tự gán. BR-444 và BR-458 nhắc tài chính và HR nhạy cảm nhưng chưa dẫn đến danh mục đó. BR-512 nêu bổ nhiệm quản trị viên nhưng chưa nêu việc cấp Accountant cho người khác.

- **A.** Lập danh mục riêng cho từng kiểm soát.
- **B.** Dùng danh mục BR-508 cho MFA bắt buộc, hạn 15 phút không hoạt động và tối đa 8 giờ, và xác minh riêng mỗi lần cấp vai trò nhạy cảm cho bất kỳ ai.
- **C.** Xem mọi vai trò là nhạy cảm.

Đã chốt: **B** (BR-520). HR không có quyền nhạy cảm giữ hạn phiên của nhân viên thông thường. HR được ủy quyền quản lý tài khoản dùng hạn của quyền nhạy cảm. Platform Admin giữ hạn nghiêm ngặt hơn.

## Chuyển sang chủ đề sau

| Chủ đề | Cần quyết định |
|---|---|
| A.4 | Ghi nhận sở hữu tách khỏi quyền truy cập (BR-464). |
| A.8 | Chọn người đọc và hạn lưu nhật ký (BR-515). Làm rõ bằng chứng khôi phục qua nền tảng (BR-468). |
| Tài khoản · BR-325–BR-328 | Người được ủy quyền có thể chuyển lời mời đang chờ sang điện thoại của mình. Chốt cách kiểm tra và thông báo khi đổi người nhận sau khi đã gán vai trò. |
| Tài chính | Chọn trường khách hàng được có trong file xuất công nợ (BR-506). |
| Báo cáo | Lập danh sách báo cáo V1 kèm mức dữ liệu để phân loại Report Viewer (BR-507–BR-508). |
| Module giao dịch | Đánh dấu thao tác cần duyệt độc lập hoặc xác thực tăng cường (BR-450, BR-497, BR-512). |

## Tình huống nghiệm thu đề xuất

| Yêu cầu | Tình huống và kết quả mong đợi |
|---|---|
| BR-471, BR-506–BR-507 | Hà là Accountant tại CN01 và Report Viewer của Brand A. Xuất CN01 thành công. Xuất CN02 bị từ chối, kể cả khi gọi thẳng API. |
| BR-495–BR-496 | Đình chỉ truy cập CN01 khi Lan cũng có quyền Brand A. CN01 bị chặn, CN02 vẫn dùng được. Gỡ đình chỉ không khôi phục vai trò đã bị thu hồi trong thời gian đó. |
| BR-509–BR-510 | HR gửi lại lời mời. Phản hồi API, tìm kiếm và nhật ký đều không lộ số đầy đủ. |
| BR-511, BR-514 | File được tạo lúc 09:04, vai trò bị thu hồi lúc 09:05. Lần tải lúc 09:06 bị từ chối. |
| BR-512 | Nội dung bổ nhiệm bị đổi sau khi xác minh. Máy chủ từ chối và ghi lại. |
| BR-513 | Phiên nhân viên đã 9 giờ mở Organization Admin. Xác thực lại tạo phiên mới. Xác minh một lần xuất file thì không. |

## Tình huống đã chốt trước khi thiết kế

Việc rà các câu hỏi chuyển giữa các nhóm cho thấy ba câu chưa có quy tắc nào trả lời. Tất cả đã chốt theo phương án B. Quy tắc chính xác nằm tại BR-812–BR-814.

| Mã | Câu hỏi | A | B | C |
|---|---|---|---|---|
| A3-R06 | Ai được đổi người nhận của lời mời đã gắn vai trò? (BR-325, BR-487) | Mọi người có quyền mời | Người có quyền mời được sửa, nhưng vai trò đi kèm phải chờ Organization Admin xác nhận người nhận mới. Liên kết cũ hết hiệu lực ngay | Chỉ Organization Admin |
| A3-R07 | Người duyệt phải xác minh lại bao lâu một lần trong giờ bán? (BR-450, BR-458, BR-520) | Mỗi lần duyệt | Đăng nhập bằng MFA là đủ để duyệt hủy món, giảm giá, hoàn tiền, chênh lệch ca và chênh lệch kho tại chi nhánh, với giới hạn 30 phút và 12 giờ. Tự duyệt yêu cầu của mình, xuất dữ liệu, tài khoản nhận tiền và cấp vai trò vẫn phải xác minh riêng | Khi vượt số tiền doanh nghiệp tự chọn |
| A3-R08 | Hồ sơ nhân viên, menu, tài khoản và thiết lập nằm ở đâu trong ứng dụng doanh nghiệp? (PA-Q02) | Mỗi vai trò một khu vực | Trong khu vực quản lý, mỗi người chỉ thấy chức năng thuộc vai trò của mình. HR thấy hồ sơ nhân viên và không thấy doanh số | Trong một ứng dụng thiết lập riêng |
