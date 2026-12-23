// Đi hết các luồng của mockup. Chạy: node check.mjs <đường dẫn đến gói @playwright/test> [thư mục ảnh]
import { mkdirSync } from 'node:fs'
import { pathToFileURL } from 'node:url'
const { chromium } = await import(pathToFileURL(process.argv[2]).href)
const shots = process.argv[3]; if (shots) mkdirSync(shots, { recursive: true })
const at = (f) => new URL(f, import.meta.url).href
const browser = await chromium.launch()
async function walk(width) {
  const page = await (await browser.newContext({ viewport: { width, height: 844 } })).newPage(), problems = []
  page.setDefaultTimeout(4000)
  page.on('pageerror', (e) => problems.push('lỗi: ' + e.message)); page.on('console', (m) => m.type() === 'error' && problems.push(m.text()))
  let n = 0
  const see = async (text) => { await page.getByText(text).filter({ visible: true }).first().waitFor() }
  const shot = async (name) => {
    const wide = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth); if (wide > 0) problems.push(`tràn ngang ${wide}px: ${name}`)
    const small = await page.evaluate(() => [...document.querySelectorAll('#root main button, dialog[open] button')].filter((b) => b.offsetHeight && b.offsetHeight < 44).map((b) => b.innerText)); if (small.length) problems.push(`nút thấp: ${name} ${small}`)
    if (shots) await page.screenshot({ path: `${shots}/${width}-${String(++n).padStart(2, '0')}-${name}.png`, fullPage: true })
  }
  const press = (name) => page.getByRole('button', { name, exact: true }).filter({ visible: true }).last().click()
  const fill = (label, v) => page.getByLabel(label, { exact: true }).last().fill(v)
  const jump = async (t) => { await press('Đổi thời gian'); await press('Thêm ' + t) }
  const openMail = async (link) => { await page.getByRole('button', { name: /Hộp thư mẫu/ }).click(); await page.getByRole('link', { name: link }).first().click() }
  const mailCode = async () => { await page.getByRole('button', { name: /Hộp thư mẫu/ }).click(); const c = await page.locator('dialog .key').first().innerText(); await shot('hop-thu'); await press('Đóng'); return c }
  const staff = async (u) => { await page.goto(at('platform.html')); if (await page.getByRole('button', { name: 'Đăng xuất' }).count()) await press('Đăng xuất'); await fill('Tên đăng nhập', u); await press('Tiếp tục bằng passkey'); await press('Xác nhận bằng passkey') }
  const signIn = async (u, pw) => { await fill('Tên đăng nhập', u); await fill('Mật khẩu', pw); await press('Đăng nhập') }

  // Nền tảng: tạo doanh nghiệp
  await page.goto(at('platform.html')); await shot('platform-dang-nhap')
  await fill('Tên đăng nhập', 'lan.may'); await press('Tiếp tục bằng passkey'); await press('Xác nhận bằng passkey'); await see('Thông tin đăng nhập không đúng.')
  await staff('mai.admin'); await see('Mây Coffee'); await shot('platform-danh-sach')
  await page.getByRole('link', { name: 'Tạo doanh nghiệp' }).click(); await press('Xem lại'); await see('Nhập tên doanh nghiệp.'); await shot('platform-tao-loi')
  await fill('Tên doanh nghiệp', 'Bếp Nhà'); await page.getByLabel('Tạo sẵn thương hiệu').check(); await fill('Tên thương hiệu', 'Bếp Nhà'); await fill('Tên chi nhánh', 'Bếp Nhà Quận 3')
  await page.getByLabel('Họ tên').first().fill('Đỗ Quang Bình'); await page.getByLabel('Số điện thoại').first().fill('0912 345 678'); await page.locator('#email').fill('binh@example.com')
  await fill('Tên đăng nhập', 'lan.may'); await page.getByLabel('Cũng là quản trị viên đầu tiên').check(); await press('Xem lại'); await see('đã có người dùng')
  await fill('Tên đăng nhập', 'binh.bep'); await press('Xem lại'); await shot('platform-tao-xem-lai'); await press('Tạo và gửi lời mời'); await see('Chờ kích hoạt'); await shot('platform-chi-tiet')

  // Kích hoạt
  await openMail('Mở lời mời'); await see('Tham gia Bếp Nhà'); await shot('kich-hoat-1')
  await press('Bắt đầu'); await fill('Email', 'lan@example.com'); await press('Tiếp tục'); await see('Email này đã có tài khoản'); await fill('Email', 'binh@example.com'); if (await page.locator('#email-err').isVisible()) problems.push('lỗi cũ vẫn hiện sau khi sửa'); await shot('kich-hoat-2'); await press('Tiếp tục')
  await fill('Mật khẩu', 'ngan'); await press('Tiếp tục'); await see('Mật khẩu cần ít nhất 8 ký tự'); await shot('kich-hoat-3'); await fill('Mật khẩu', 'mot hai ba bon'); await press('Tiếp tục')
  await fill('Mã 6 số', '111111'); await press('Xác nhận mã'); await see('Mã không đúng.'); await shot('kich-hoat-4'); await fill('Mã 6 số', '123456'); await press('Xác nhận mã')
  await shot('kich-hoat-5'); await page.getByLabel('Tôi đã lưu các mã này').check(); await page.getByLabel('Tôi đồng ý').check(); await press('Hoàn tất kích hoạt'); await see('Tài khoản đã sẵn sàng')
  await openMail('Mở lời mời'); await see('Liên kết không còn dùng được'); await shot('lien-ket-het-han'); await page.getByRole('link', { name: 'Về trang đăng nhập' }).click()

  // Đăng nhập, khóa tạm, khôi phục
  await shot('dang-nhap'); for (let i = 0; i < 5; i++) await signIn('binh.bep', 'sai')
  await see('Hãy chờ 1 phút'); await signIn('binh.bep', 'mot hai ba bon'); await see('Hãy chờ 1 phút'); await shot('dang-nhap-cho'); await jump('1 phút')
  await signIn('binh.bep', 'mot hai ba bon'); await shot('dang-nhap-ma'); await fill('Mã trong ứng dụng xác thực', '123456'); await press('Đăng nhập'); await see('Chào Bình'); await shot('trang-chinh')
  await page.getByRole('link', { name: 'Tài khoản', exact: true }).click(); await shot('tai-khoan')
  await press('Tạo bộ mã mới'); await shot('xac-minh'); await fill('Mã trong ứng dụng xác thực', '123456'); await press('Xác minh'); await see('Mã khôi phục mới'); const spare = await page.locator('dialog .codes li').first().innerText(); await page.getByLabel('Tôi đã lưu các mã này').check(); await press('Xong')
  await press('Đổi email'); await fill('Mã trong ứng dụng xác thực', '123456'); await press('Xác minh'); await fill('Email mới', 'lan@example.com'); await press('Lưu email'); await see('Không dùng được email này'); await fill('Email mới', 'binh.moi@example.com'); await press('Lưu email'); await see('Đã lưu email mới')
  await page.getByRole('link', { name: 'Bảo mật' }).click(); await shot('lich-su'); await press('Đăng xuất')
  await signIn('binh.bep', 'mot hai ba bon'); await fill('Mã trong ứng dụng xác thực', spare); await press('Đăng nhập'); await see('Còn 9 mã'); await press('Đăng xuất')
  await page.getByRole('link', { name: 'Quên mật khẩu' }).click(); await page.getByRole('heading', { name: 'Quên mật khẩu' }).waitFor(); await shot('quen-mat-khau'); await fill('Tên đăng nhập', 'binh.bep'); await press('Gửi mã'); await fill('Mã trong email', '000000'); await press('Tiếp tục'); await see('Còn 4 lần thử'); await fill('Mã trong email', await mailCode()); await press('Tiếp tục')
  await fill('Mã trong ứng dụng xác thực', '123456'); await fill('Mật khẩu mới', 'nam sau bay tam'); await shot('dat-mat-khau-moi'); await press('Đổi mật khẩu'); await see('Đã đổi mật khẩu')

  // Nhiều doanh nghiệp, hết phiên
  await signIn('ha.nguyen', 'sang nay troi mua to'); await see('Chào Hà'); await press('Đổi doanh nghiệp'); await shot('doi-doanh-nghiep'); await press('Mây Coffee'); await see('Đang làm việc tại Mây Coffee')
  await page.evaluate(() => (location.hash = '#security')); await see('bạn không có quyền xem'); await shot('khong-co-quyen')
  await jump('13 phút'); await jump('13 phút'); await jump('1 phút'); await page.evaluate(() => { S.session.last -= 0 }); await press('Mất kết nối'); await see('Chưa thể lưu'); await shot('mat-ket-noi'); await press('Có mạng lại')
  await page.evaluate(() => { S.offset += 28.5 * 60e3; save(); render() }); await see('Phiên sắp hết'); await shot('sap-het-phien'); await press('Ở lại'); await jump('30 phút'); await see('Phiên làm việc đã hết')

  // Quản trị viên nhờ khôi phục, hai người của nền tảng xử lý
  await signIn('lan.may', 'ba con meo uong tra'); await fill('Mã trong ứng dụng xác thực', '123456'); await press('Đăng nhập'); await page.getByRole('link', { name: 'Bảo mật' }).click(); await press('Giúp người mất quyền đăng nhập'); await shot('giup-khoi-phuc'); await page.getByLabel(/Mất điện thoại/).check(); await press('Gửi yêu cầu'); await see('Đội vận hành sẽ liên hệ')
  await staff('vy.hotro'); await page.getByRole('link', { name: /^Khôi phục/ }).click(); await press('Ghi kết quả kiểm tra'); await page.getByLabel(/Tôi đã đối chiếu/).check(); await press('Lưu và chuyển duyệt'); await see('cần người khác duyệt')
  await staff('khoa.duyet'); await page.getByRole('link', { name: /^Khôi phục/ }).click(); await shot('platform-khoi-phuc'); await press('Duyệt bằng passkey'); await press('Dùng passkey'); await see('Chờ 24 giờ')
  await openMail('Đặt lại cách đăng nhập (sau 24 giờ)'); await see('Chưa đến thời gian'); await jump('24 giờ'); await fill('Mật khẩu mới', 'troi hom nay rat dep'); await press('Lưu mật khẩu'); await see('Đã đặt lại')

  // Vai trò nền tảng cần hai người
  await staff('mai.admin'); await page.getByRole('link', { name: /^Nhân sự/ }).click(); await press('Đề xuất thay đổi'); await page.getByLabel('Vai trò', { exact: true }).selectOption('2'); await press('Gửi đề xuất'); await see('cần một Người duyệt khác'); await shot('platform-nhan-su')
  await staff('khoa.duyet'); await page.getByRole('link', { name: /^Nhân sự/ }).click(); await press('Duyệt bằng passkey'); await press('Dùng passkey'); await see('Quyền có hiệu lực ngay')
  return problems
}
const results = await Promise.all([390, 1024, 1440].map((w) => walk(w).then((p) => [w, p], (e) => [w, ['dừng: ' + e.message.split('\n').slice(0, 4).join(' ') + (e.stack.match(/check\.mjs:\d+/g) ?? []).join(' ')]])))
for (const [w, p] of results) console.log(w, p.length ? p : 'đạt')
await browser.close(); process.exit(results.some(([, p]) => p.length) ? 1 : 0)
