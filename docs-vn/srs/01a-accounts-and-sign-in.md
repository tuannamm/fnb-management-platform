# SRS · Phần 1a · Tài khoản và đăng nhập

[SRS phần chung](00-common.md) · [Bảng đối chiếu yêu cầu](traceability.md) · [BRD](../BRD.md) · [Thiết kế cơ sở dữ liệu](../database-design.md) · [Test case](../tests/part-1a.md)

**Trạng thái: chủ sản phẩm đã duyệt, gồm cả SRS-1a.15.** Chưa có phần nào được xây dựng hoặc kiểm thử. Mockup của các màn hình này còn phải được duyệt trước khi viết mã (T1-Q04.4). Thành viên, lời mời nhân viên và vai trò nằm ở phần 1b.

## Mục tiêu

Nhân sự nền tảng đăng nhập an toàn và tạo doanh nghiệp. Quản trị viên đầu tiên kích hoạt tài khoản, đăng nhập, thiết lập MFA và khôi phục được quyền truy cập. Xong phần này, quản trị viên vào được ứng dụng doanh nghiệp còn trống.

## Trạng thái

```text
Tài khoản    đã mời ──▶ hoạt động ──▶ bị khóa ──▶ hoạt động
                                  └──▶ đã đóng

Lời mời      đã gửi ──▶ đã chấp nhận
              ├──▶ đã từ chối
              ├──▶ hết hạn ──▶ gửi lại (liên kết mới)
              └──▶ đã thu hồi

Phiên        đang mở ──▶ đã kết thúc (đăng xuất, hết hạn chờ, hết tổng thời gian, bị thu hồi)
```

## SRS-1a.1 — Nhân sự nền tảng đăng nhập

- **Quy tắc:** BR-272, BR-382, BR-445, BR-446, BR-458.
- **Điều kiện trước:** người dùng có tài khoản nền tảng đang hoạt động, đã đăng ký passkey hoặc khóa bảo mật.
- **Các bước:** mở địa chỉ riêng của Platform Admin, nhập tên đăng nhập, xác nhận bằng passkey hoặc khóa, thấy danh sách doanh nghiệp.
- **Lỗi:** tài khoản nghiệp vụ nhận thông báo đăng nhập chung. Mất khóa thì theo SRS-1a.13 với một Người duyệt khác.
- **Kết quả:** một phiên riêng, 5 phút không thao tác và tổng cộng 4 giờ. Phiên này không mở được ứng dụng doanh nghiệp.
- **Kiểm thử:** phiên nghiệp vụ gọi một đường API của nền tảng và bị từ chối.

## SRS-1a.2 — Vai trò nền tảng

- **Quy tắc:** BR-534, BR-620, BR-621.
- **Ai làm:** Platform Admin đề xuất, một Người duyệt là người khác duyệt.
- **Các bước:** nhập tên, số điện thoại, email và vai trò. Người duyệt xem yêu cầu rồi duyệt hoặc từ chối kèm lý do. Người được bổ nhiệm nhận lời mời và đăng ký passkey hoặc khóa.
- **Lỗi:** người đề xuất không duyệt được. Khi chưa có người thứ hai, hệ thống nêu rõ điều đó.
- **Kết quả:** quyền có hiệu lực khi được duyệt. Gỡ vai trò thì mọi phiên nền tảng của người đó kết thúc.
- **Hai tài khoản đầu tiên:** tạo khi triển khai bằng một lệnh có ghi tên cả hai và người duyệt. Lệnh ngừng hoạt động khi đã có hai tài khoản.
- **Kiểm thử:** một người giữ cả ba vai trò tự đề xuất và tự duyệt. Hệ thống từ chối.

## SRS-1a.3 — Tạo doanh nghiệp

- **Quy tắc:** BR-815, BR-02, BR-05, BR-06, BR-310, BR-316, BR-465, BR-526, BR-534, BR-634.
- **Ai làm:** Platform Admin.
- **Trường nhập:**

| Trường | Bắt buộc | Giới hạn |
|---|:---:|---|
| Tên doanh nghiệp | Có | 100 ký tự |
| Loại hình | Có | Cá nhân, hộ kinh doanh, công ty, khác |
| Thương hiệu và chi nhánh đầu tiên | Không | Nhập cả hai tên hoặc bỏ trống cả hai |
| Đầu mối chủ sở hữu: tên, số điện thoại, email | Có | Người được mô tả tại BR-526 |
| Quản trị viên đầu tiên: họ tên, số điện thoại, email | Có | Cả hai đúng dạng, chưa xác minh (BR-815) |
| Tên đăng nhập của quản trị viên | Có | SRS-1a.15 |

- **Các bước:** nhập dữ liệu, xem lại phần tóm tắt, tạo. Hệ thống tạo doanh nghiệp, thương hiệu và chi nhánh đầu tiên ở dạng bản nháp nếu có nhập tên, và lời mời.
- **Lỗi:** tên đăng nhập đã có người dùng thì báo rõ. Khi email đã thuộc một tài khoản, màn hình chỉ báo đã tạo lời mời (BR-258), và người đó chấp nhận bằng tài khoản có sẵn.
- **Kết quả:** doanh nghiệp chưa có quản trị viên hoạt động cho đến khi lời mời được chấp nhận. Danh sách hiện trạng thái này. Platform Admin thấy tên, trạng thái, liên hệ của quản trị viên và số liệu kỹ thuật, không thấy dữ liệu kinh doanh.
- **Kiểm thử:** tạo có và không có chi nhánh đầu tiên. Kết quả là một thương hiệu với một chi nhánh bản nháp, hoặc không có gì.

## SRS-1a.4 — Kích hoạt tài khoản mới

- **Quy tắc:** BR-252, BR-279, BR-317, BR-318, BR-320, BR-322, BR-324, BR-326, BR-327, BR-328, BR-330, BR-430, BR-431, BR-444, BR-634, BR-815.
- **Điều kiện trước:** liên kết còn hạn, chưa dùng và chưa bị thu hồi.
- **Các bước:**
  1. Mở liên kết. Thấy doanh nghiệp, vai trò, người mời và tên đăng nhập.
  2. Chấp nhận, từ chối hoặc báo "Không phải tôi".
  3. Kiểm tra số điện thoại và email, sửa nếu cần. Không gửi mã (BR-815).
  4. Nhập họ tên và tên hiển thị.
  5. Đặt mật khẩu.
  6. Thiết lập MFA khi vai trò yêu cầu (SRS-1a.7).
  7. Đồng ý điều khoản sử dụng và hoàn tất.
- **Lỗi:** liên kết hết hạn, đã dùng hoặc bị thu hồi cho cùng một thông báo và khuyên xin người mời gửi lại. Khi email thuộc tài khoản khác, màn hình yêu cầu đăng nhập bằng tài khoản đó (SRS-1a.5).
- **Kết quả:** tài khoản, quan hệ thành viên và vai trò cùng có hiệu lực. Bỏ dở trước đó thì không có gì được kích hoạt. Người mời thấy ai đã chấp nhận, lúc nào, và thu hồi quyền được ngay.
- **Rủi ro chấp nhận trong V1:** ai giữ liên kết còn hạn đều kích hoạt được. Thời hạn ngắn, liên kết dùng một lần và thông tin cho người mời giúp giảm rủi ro này.
- **Kiểm thử:** người khác đã dùng liên kết. Lan mở thì bị từ chối, và người mời thấy lời mời đã được chấp nhận.

## SRS-1a.5 — Chấp nhận bằng tài khoản có sẵn

- **Quy tắc:** BR-245, BR-331, BR-335.
- **Các bước:** mở liên kết, chọn "Tôi đã có tài khoản", đăng nhập, xem lời mời, chấp nhận hoặc từ chối.
- **Lỗi:** tài khoản đang đăng nhập không mang email được mời. Hệ thống từ chối và cho báo sai người nhận.
- **Kết quả:** thêm một quan hệ thành viên. Mật khẩu, MFA và các doanh nghiệp khác không đổi.
- **Kiểm thử:** Hà đang làm ở Mây Coffee và chấp nhận Lá Tea. Một tài khoản có hai quan hệ thành viên.

## SRS-1a.6 — Đăng nhập ứng dụng doanh nghiệp

- **Quy tắc:** BR-251, BR-254, BR-255, BR-378, BR-379, BR-383, BR-384, BR-385, BR-386, BR-398, BR-421, BR-422, BR-423, BR-426, BR-429, BR-433, BR-463, BR-815.
- **Trường nhập:** tên đăng nhập, và ô mật khẩu có nút hiện và dán.
- **Các bước:** nhập cả hai. Khi có MFA, nhập mã 6 số hoặc mã khôi phục. Tiếp tục ở SRS-1a.8.
- **Lỗi:** tài khoản không tồn tại và mật khẩu sai cho cùng một thông báo, "Thông tin đăng nhập không đúng.", trong thời gian gần như nhau. Sai quá nhiều lần thì màn hình cho biết phải chờ bao lâu. Tài khoản bị khóa cũng nhận thông báo đó, còn chủ tài khoản được báo qua email.
- **Kết quả:** một phiên mới. Đăng nhập từ thiết bị mới sẽ gửi thông báo. Liên kết hợp lệ đã mở trước khi đăng nhập được mở tiếp nếu có quyền.
- **Kiểm thử:** `Ha.Nguyen` và `ha.nguyen` mở cùng một tài khoản. Email và số điện thoại nhận thông báo chung.

## SRS-1a.7 — Thiết lập MFA và mã khôi phục

- **Quy tắc:** BR-444, BR-445, BR-449, BR-451, BR-452, BR-454, BR-455, BR-520.
- **Các bước:** xác nhận mật khẩu, quét mã bằng ứng dụng TOTP hoặc nhập khóa, nhập mã hiện tại, lưu các mã khôi phục và xác nhận đã lưu.
- **Lỗi:** nhập sai mã thì không có gì thay đổi. Mã đã dùng bị từ chối.
- **Kết quả:** chủ tài khoản được báo. Mã khôi phục chỉ hiện một lần. Bộ mới làm bộ cũ mất hiệu lực. MFA mà vai trò yêu cầu chỉ thay được, không gỡ được.
- **Khi vai trò vừa cần MFA:** yêu cầu kế tiếp mở phần thiết lập trước khi vào chức năng được bảo vệ.
- **Kiểm thử:** mã chưa dùng thuộc bộ đã bị thay thì bị từ chối.

## SRS-1a.8 — Chọn và chuyển doanh nghiệp

- **Quy tắc:** BR-01, BR-380, BR-395, BR-396, BR-397, BR-399, BR-457, BR-461, BR-513.
- **Các bước:** chỉ có một doanh nghiệp dùng được thì mở ngay. Có nhiều thì mở nơi dùng lần trước, và thanh trên cùng cho chọn nơi khác.
- **Khi chuyển:** mọi tab của phiên cùng chuyển. Tab đang có nội dung chưa lưu sẽ cảnh báo trước. Tab cũ phải tải lại trước thao tác kế tiếp.
- **Khi không còn doanh nghiệp nào:** người dùng chỉ thấy hồ sơ cá nhân, bảo mật và lời mời.
- **Lỗi:** giới hạn thời gian chặt hơn ở doanh nghiệp mới có thể yêu cầu đăng nhập lại.
- **Kiểm thử:** nội dung sửa cho Mây Coffee được gửi sau khi đã chuyển sang Lá Tea. Máy chủ từ chối.

## SRS-1a.9 — Xác minh riêng

- **Quy tắc:** BR-424, BR-449, BR-450, BR-511, BR-512, BR-514, BR-813.
- **Các bước:** người dùng chọn một thao tác thuộc danh sách cố định. Cửa sổ nêu đúng thao tác và yêu cầu mã MFA, hoặc passkey với nhân sự nền tảng. Sau đó thao tác được thực hiện.
- **Dùng lại:** các lần xuất dữ liệu cùng nhóm và phạm vi được dùng lại trong 5 phút. Thay đổi về tài khoản hoặc quyền phải xác minh từng lần.
- **Lỗi:** khi nội dung, quyền hoặc phiên đã thay đổi trong lúc đó, máy chủ từ chối và không lưu gì. Người chưa có MFA phải thiết lập trước.
- **Kiểm thử:** đổi người được bổ nhiệm sau khi xác minh. Hệ thống từ chối.

## SRS-1a.10 — Giới hạn phiên và đăng xuất

- **Quy tắc:** BR-273, BR-274, BR-435, BR-456, BR-458, BR-459, BR-460, BR-461, BR-513, BR-813.
- **Hành vi:** quyền nghiêm ngặt nhất đang có quyết định giới hạn. Việc tự cập nhật không tính là thao tác. Cảnh báo hiện trước khi hết hạn, và "Ở lại" chỉ gia hạn phần không thao tác.
- **Đăng xuất:** "Đăng xuất" kết thúc phiên này. "Đăng xuất mọi nơi" kết thúc tất cả, gồm cả phiên này, sau khi xác nhận.
- **Khi hết hạn:** đăng nhập lại ngay tại màn hình đó. Nội dung đang nhập chỉ được giữ cho cùng người, cùng doanh nghiệp và cùng quyền.
- **Kiểm thử:** màn hình pha chế chỉ tự cập nhật sẽ hết hạn chờ và yêu cầu đăng nhập.

## SRS-1a.11 — Đổi hoặc lấy lại mật khẩu

- **Quy tắc:** BR-329, BR-421, BR-425, BR-428, BR-430, BR-431, BR-432, BR-434, BR-435, BR-451.
- **Đổi mật khẩu:** xác minh theo SRS-1a.9, hoặc bằng mật khẩu hiện tại khi tài khoản chưa có MFA, nhập mật khẩu mới và chọn có kết thúc các phiên khác không.
- **Quên mật khẩu:** nhập tên đăng nhập. Câu trả lời luôn là "Nếu tài khoản tồn tại, mã đã được gửi." Nhập mã gửi đến email đã khai báo, rồi mã MFA hoặc mã khôi phục nếu có MFA, rồi mật khẩu mới. Mọi phiên trước đó kết thúc.
- **Do quản trị viên bắt đầu:** quản trị viên chỉ bấm gửi. Mã đến thẳng người dùng.
- **Kết quả:** thông báo đến email đã khai báo.
- **Kiểm thử:** người đọc được email nhưng không có mã MFA thì không hoàn tất được.

## SRS-1a.12 — Hồ sơ cá nhân và thông tin đăng nhập

- **Quy tắc:** BR-244, BR-250, BR-263, BR-270, BR-276, BR-278, BR-281, BR-282, BR-286, BR-287, BR-292, BR-306, BR-454, BR-815.
- **Trường nhập:** họ tên, tên hiển thị và số điện thoại đổi được ngay. Email và mật khẩu phải xác minh. Tên đăng nhập chỉ để xem.
- **Đổi email:** xác minh riêng, nhập giá trị mới và lưu. Email cũ nhận thông báo.
- **Lỗi:** khi giá trị mới thuộc tài khoản khác, màn hình báo không dùng được và đưa cách nhận hỗ trợ. Không nêu tài khoản nào.
- **Kết quả:** lịch sử hiện giá trị đã che. Hồ sơ tại các doanh nghiệp giữ tên riêng của mình (BR-276).
- **Kiểm thử:** đổi email. Địa chỉ cũ nhận thông báo, và mã kế tiếp được gửi đến địa chỉ mới.

## SRS-1a.13 — Khôi phục có hỗ trợ

- **Quy tắc:** BR-323, BR-337, BR-451, BR-453, BR-454, BR-620, BR-626.
- **Điều kiện trước:** người dùng không còn ứng dụng MFA lẫn mã khôi phục.
- **Các bước:** Organization Admin chỉ xác nhận người này đang làm việc tại đó. Bộ phận Hỗ trợ kiểm tra danh tính và ghi loại giấy tờ. Người duyệt phê duyệt. Hệ thống báo đến email cũ rồi chờ 24 giờ. Sau đó người dùng đặt lại cách đăng nhập.
- **Lỗi:** có người phản đối trong lúc chờ thì yêu cầu dừng lại, và không có gì khác bị khóa.
- **Kết quả:** mọi phiên trước đó kết thúc. Phần 1a không lưu bản chụp giấy tờ, nhân sự chỉ ghi loại, người kiểm tra, ngày và kết quả.
- **Kiểm thử:** Hà thật phản đối từ email cũ. Cách đăng nhập giữ nguyên.

## SRS-1a.14 — Lịch sử bảo mật và cảnh báo

- **Quy tắc:** BR-425, BR-426, BR-455, BR-463, BR-613, BR-617, BR-618, BR-619.
- **Lịch sử của mình:** mỗi người thấy các lần đăng nhập, thất bại, thay đổi và đăng xuất của tài khoản mình.
- **Doanh nghiệp:** Organization Admin lọc theo thời gian, người và sự kiện, và xuất file sau khi xác minh riêng.
- **Cảnh báo:** danh sách cố định tại BR-619 được gửi đến mọi quản trị viên, và đến đầu mối chủ sở hữu khi chỉ có một quản trị viên.
- **Không bao giờ hiện:** mật khẩu, mã, số điện thoại đầy đủ và email đầy đủ.
- **Kiểm thử:** MFA của quản trị viên duy nhất bị thay. Đầu mối chủ sở hữu nhận thông báo.

## Quy tắc không có chức năng riêng

BR-336 quy định các trạng thái ở trên. BR-328 và BR-329 không áp dụng trong V1 (BR-815).

## SRS-1a.15 — Quyết định và giá trị đã chốt

| Mã | Câu hỏi | Quyết định |
|---|---|---|
| SRS-1a.15.1 | Xác minh số điện thoại và email bằng gì? | Không xác minh trong V1. Cả hai là trường bắt buộc (BR-815) |
| SRS-1a.15.2 | Nhân viên chưa có MFA đặt mật khẩu dài bao nhiêu? | 15 ký tự, kèm gợi ý ghép nhiều từ. Nhân viên bật MFA được dùng 8 ký tự (BR-430) |

| Mã | Chủ đề | Giá trị |
|---|---|---|
| SRS-1a.15.3 | Mã qua email | 6 số, hiệu lực 5 phút, thử 5 lần, gửi lại sau 60 giây, tối đa 5 mã mỗi giờ |
| SRS-1a.15.4 | Sai mật khẩu | Sau 5 lần sai phải chờ 1 phút, tăng gấp đôi đến 15 phút. Vẫn khôi phục được |
| SRS-1a.15.5 | Mã khôi phục | Mỗi bộ 10 mã |
| SRS-1a.15.6 | Tên đăng nhập | 4 đến 30 ký tự: chữ thường không dấu, số và dấu chấm. Bắt đầu bằng chữ |
| SRS-1a.15.7 | Độ dài tối đa của mật khẩu | 128 ký tự |
| SRS-1a.15.8 | Gửi lại lời mời | Tối đa 5 lần trong 24 giờ |
