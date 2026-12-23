# Cách kiểm thử · TDD

[Thiết kế kỹ thuật](../technical-design.md) · [Cấu trúc mã nguồn](../code-structure.md) · [SRS phần chung](../srs/00-common.md) · [Bảng đối chiếu yêu cầu](../srs/traceability.md)

**Trạng thái: chủ sản phẩm đã chốt dùng TDD (T1-Q07).** Áp dụng cho mọi mã nguồn từ phần 0. Các danh sách test case là bản nháp chờ duyệt.

| Phần | Test case | Quy tắc được bao phủ |
|---|---|---:|
| 0 · Nền móng | [29](part-0.md) | 19 trên 19 |
| 1a · Tài khoản và đăng nhập | [107](part-1a.md) | 103 trên 103 |

Mỗi phần sau có danh sách riêng, viết cùng SRS của phần đó và trước khi viết mã.

## Vòng lặp

```text
1 ĐỎ        viết một kiểm thử trong danh sách ──▶ chạy ──▶ thất bại đúng lý do dự kiến
2 XANH      viết ít mã nhất để kiểm thử đạt
3 LÀM GỌN   cải thiện mã trong khi mọi kiểm thử vẫn xanh
            └──▶ kiểm thử kế tiếp
```

- Kiểm thử đã đạt khi chưa có mã thì không chứng minh được gì. Phải sửa hoặc bỏ.
- Thất bại vì lý do khác, như gõ sai, không được tính là đỏ.
- Lỗi phát hiện về sau phải có kiểm thử cho thấy lỗi trước, rồi mới sửa.

## Cách các agent làm việc

| Bước | Ai | Quy định |
|---:|---|---|
| 1 | Agent viết kiểm thử | Viết kiểm thử của việc được giao từ test case và SRS. Lưu trong một commit riêng, kèm kết quả cho thấy chúng thất bại |
| 2 | Agent viết mã | Viết mã. Được thêm kiểm thử nhưng không được sửa hay bỏ qua kiểm thử của bước 1 |
| 3 | Agent rà soát | Chạy kiểm thử trên commit của bước 1 và thấy thất bại, rồi chạy trên commit cuối và thấy đạt. Đồng thời tìm mã chỉ viết để qua kiểm thử |
| 4 | Chủ sản phẩm | Bấm thử và nghiệm thu (T1-Q04.2) |

Khi thấy một kiểm thử có vẻ sai, agent viết mã dừng lại. Agent điều phối đối chiếu với BRD và SRS. Kiểm thử được sửa nằm trong commit riêng kèm lý do. Thay đổi quy tắc nghiệp vụ luôn phải hỏi chủ sản phẩm.

## Các mức

| Mức | Chứng minh điều gì | Công cụ |
|---|---|---|
| Đơn vị | Phép tính, giới hạn và trạng thái, không cần cơ sở dữ liệu | Go `testing`, Vitest |
| Cơ sở dữ liệu | Cách ly, tính duy nhất, liên kết và việc chạy cùng lúc | PostgreSQL trong Docker, cùng phiên bản với bản chạy thật |
| API | Quyền, lỗi, giao dịch và nhật ký qua đường API thật | Máy chủ đầy đủ với PostgreSQL |
| Trình duyệt | Điều người dùng thấy và làm | Playwright ở 390, 1024 và 1440 px |

Dùng mức thấp nhất chứng minh được quy tắc. Không bao giờ kiểm thử cách ly và phân quyền bằng cơ sở dữ liệu giả lập.

## Quy định cho mọi kiểm thử

- Tên có mã test case và mã BR, ví dụ `TC-1a.41 BR-422 waits after five wrong passwords`.
- Thời gian lấy từ đồng hồ do kiểm thử điều khiển. Không kiểm thử nào chờ nhiều phút thật.
- Email và nhà cung cấp hóa đơn điện tử được thay bằng bản giả lập trên máy, có ghi lại nội dung đã gửi.
- Mỗi kiểm thử tự tạo dữ liệu và chạy được theo thứ tự bất kỳ.
- Giới hạn được thử ngay dưới, đúng bằng và ngay trên giá trị.
- Kiểm thử bị bỏ qua hoặc lúc đạt lúc không sẽ làm phần kiểm tra báo lỗi.

## Bao nhiêu là đủ

Không đặt mục tiêu phần trăm. Một phần hoàn tất khi mỗi BR có ít nhất một kiểm thử đạt, mọi lỗi trong SRS đều được thử, và mọi test case trong danh sách đều đạt. Mã sinh tự động, việc tạo thư mục và phần thuần hình thức không cần viết kiểm thử trước. Chúng được kiểm tra bằng các bước thông thường và khi chủ sản phẩm xem.
