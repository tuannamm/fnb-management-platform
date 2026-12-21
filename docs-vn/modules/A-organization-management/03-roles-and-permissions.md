# A.3 — Vai trò và phân quyền

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

## A3-Q01 — Mô hình vai trò và phân quyền · **V1 + Enhance**

### A3-Q01.1 — Owner có mặc nhiên là Organization Admin không?

**B.** Owner và Organization Admin độc lập. Một người có thể giữ cả hai tư cách. Chỉ sở hữu doanh nghiệp không tự cấp quyền truy cập.

> **V1**

### A3-Q01.2 — Doanh nghiệp có bao nhiêu quản trị viên?

**B.** Platform Admin tạo Organization Admin đầu tiên. Doanh nghiệp có thể bổ nhiệm thêm. Khuyến khích có người dự phòng nhưng không bắt buộc.

> **V1**

### A3-Q01.3 — Ai được bổ nhiệm thêm quản trị viên?

**B.** Mọi Organization Admin đang hoạt động đều có thể bổ nhiệm thành viên cùng doanh nghiệp sau khi xác thực lại. Kiểm tra MFA bắt buộc và điều kiện trước khi kích hoạt. Thông báo và ghi nhật ký thay đổi.

> **V1** · Xác thực lại · **Enhance** · duyệt hai người

### A3-Q01.4 — Khi nào quản trị viên cuối cùng được chủ động rời quyền?

**A.** Chặn việc rời hoặc gỡ quyền thông thường cho đến khi người thay thế đã kích hoạt và đủ điều kiện. Chỉ gửi lời mời là chưa đủ.

> **V1**

### A3-Q01.5 — Nếu quản trị viên duy nhất bị chiếm tài khoản hoặc mất truy cập thì sao?

**C.** Cho phép khóa khẩn cấp ngay cả với quản trị viên cuối cùng. Hỗ trợ khôi phục ngoại lệ qua Platform sau khi xác minh thẩm quyền và ghi nhật ký. Quy trình này không cho phép Platform Admin tạo tài khoản nhân viên thường.

> **V1**

### A3-Q01.6 — Cấp quyền cho nhân viên theo mô hình nào?

**B.** Gán vai trò do Platform định nghĩa kèm phạm vi rõ ràng cho thành viên doanh nghiệp. Dùng quyền tiêu chuẩn. Hoãn vai trò tự tạo, sao chép, ngoại lệ cá nhân, kế thừa phức tạp, tự động hóa, mẫu theo ngành và sao chép giữa doanh nghiệp.

> **V1** · Vai trò có sẵn theo phạm vi · **Enhance** · vai trò tùy chỉnh và ngoại lệ cá nhân

### A3-Q01.7 — Đổi chức danh có tự cấp quyền không?

**B.** Gán vai trò riêng với chức danh. Đổi chức danh không tự cấp thêm quyền. Đánh giá lại quyền phụ thuộc phân công cũ.

> **V1** · Gán vai trò riêng · **Enhance** · gợi ý theo chức danh

### A3-Q01.8 — Nhiều vai trò đồng thời được xử lý thế nào?

**B.** Xét từng lần gán còn hiệu lực với phạm vi riêng trong doanh nghiệp đang chọn. Chỉ kết hợp quyền hợp lệ cho đúng thao tác và tài nguyên. Không ghép quyền của vai trò này với phạm vi của vai trò khác.

> **V1** · Nhiều vai trò đúng phạm vi · **Enhance** · xem trước quyền thực tế

### A3-Q01.9 — Khi nào người dùng được vào ứng dụng?

**B.** Hiển thị và cho vào ứng dụng khi có ít nhất một chức năng dùng được trong ngữ cảnh hiện tại. Kiểm tra thao tác và phạm vi dữ liệu ở từng yêu cầu, kể cả liên kết trực tiếp và API.

> **V1**

```text
Hà · Mây Coffee
├── HR · CN01
└── Warehouse Manager · K02 (CN02)
```

## A3-Q02 — Danh sách vai trò mặc định · Đang thảo luận

V1 cần những vai trò có sẵn nào? Tên vai trò trong ví dụ chưa chốt danh mục hoặc ma trận quyền.
