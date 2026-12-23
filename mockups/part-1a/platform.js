const me = () => S.staff.find((p) => p.id === S.platform?.u)
const can = (r) => me()?.roles.includes(r)
const admins = (o) => S.members.filter((m) => m.o === o && m.role === 'Organization Admin').map((m) => person(m.u))
const invite = (o) => S.invites.find((i) => i.o === o && i.state !== 'replaced')
const live = (i) => i.state === 'sent' && now() > i.until ? 'expired' : i.state
const inviteText = { sent: ['Chờ kích hoạt', 'wait'], accepted: ['Đã chấp nhận', 'good'], declined: ['Đã từ chối', 'bad'], expired: ['Hết hạn', 'bad'], revoked: ['Đã thu hồi', 'bad'] }
const state = ([t, k]) => `<span class="state ${k}">${t}</span>`

function login() {
  show(`${tools()}<main class="solo" id="content"><div class="mark"><i></i>F&amp;B PRO</div>${takeFlash()}
    <div class="panel"><div class="tight"><h1>Platform Admin</h1><p class="muted">Dành cho nhân sự vận hành nền tảng. Tài khoản của quán đăng nhập ở địa chỉ khác.</p></div>
    <form class="stack" data-form="login">${field('user', 'Tên đăng nhập', { auto: 'username webauthn' })}
    <button class="primary">Tiếp tục bằng passkey</button></form>
    <p class="muted">Mất passkey? Liên hệ một Người duyệt khác trong đội vận hành.</p></div>${demo('Quản trị nền tảng: <b>mai.admin</b><br>Người duyệt: <b>khoa.duyet</b><br>Hỗ trợ: <b>vy.hotro</b>')}</main>`, 'Đăng nhập Platform Admin')
}
forms.login = (f) => {
  const p = S.staff.find((x) => x.username === f.user.value.trim().toLowerCase() && x.roles.length)
  ask(`<form><h2>Passkey của thiết bị</h2><p>Trình duyệt hiện cửa sổ passkey của máy bạn tại đây.</p><div class="row"><button class="primary">Xác nhận bằng passkey</button><button type="button" data-act="close">Hủy</button></div></form>`, () => {
    box.close()
    if (!p) { say('Thông tin đăng nhập không đúng.', 'bad'); return render() }
    S.platform = { u: p.id, start: now(), last: now() }; save(); location.hash = '#orgs'; render()
  })
}

const frame = (tab, body) => `${tools()}<header class="bar"><div class="mark"><i></i>Platform Admin</div>
  <nav aria-label="Chính">${[['orgs', 'Doanh nghiệp'], ['staff', 'Nhân sự'], ['recovery', 'Khôi phục']].map(([h, t]) => `<a href="#${h}" ${h === tab ? 'aria-current="page"' : ''}>${t}${h === 'staff' && S.asks.some((a) => !a.done) ? ` (${S.asks.filter((a) => !a.done).length})` : ''}${h === 'recovery' && S.recoveries.some((r) => r.step < 2) ? ` (${S.recoveries.filter((r) => r.step < 2).length})` : ''}</a>`).join('')}</nav>
  <div class="end"><span class="muted who">${esc(me().name)} · ${me().roles.map((r) => platformRoles[r]).join(', ')}</span><button class="plain" data-act="logout">Đăng xuất</button></div></header>
  <main class="page" id="content">${takeFlash()}${body}</main>`

function orgs() {
  show(frame('orgs', `<div class="head"><h1>Doanh nghiệp</h1>${can(0) ? '<a class="btn primary" href="#new">Tạo doanh nghiệp</a>' : ''}</div>
    <ul class="list">${S.orgs.map((o) => { const i = invite(o.id), ready = admins(o.id).length
      return `<li><div class="go"><a href="#org/${o.id}">${esc(o.name)}</a><br><small>${types[o.type]} · ${o.branches} chi nhánh</small></div>${ready ? state(['Đang hoạt động', 'good']) : state(i && live(i) === 'sent' ? ['Chờ quản trị viên kích hoạt', 'wait'] : ['Chưa có quản trị viên', 'bad'])}</li>` }).join('')}</ul>`), 'Doanh nghiệp')
}

function create() {
  show(frame('orgs', `<div class="tight"><a href="#orgs">Quay lại danh sách</a><h1>Tạo doanh nghiệp</h1></div>
    <form class="stack" data-form="create" novalidate>
      <div class="cols"><fieldset class="panel"><h2>Doanh nghiệp</h2>${field('name', 'Tên doanh nghiệp')}
        <div class="field"><label for="type">Loại hình</label><select id="type" name="type">${types.map((t, i) => `<option value="${i}" ${i === 1 ? 'selected' : ''}>${t}</option>`).join('')}</select></div>
        <label class="check"><input type="checkbox" name="first" data-act="first"><span>Tạo sẵn thương hiệu và chi nhánh đầu tiên</span></label>
        <div id="first" class="stack" hidden>${field('brand', 'Tên thương hiệu')}${field('branch', 'Tên chi nhánh', { hint: 'Chi nhánh ở dạng bản nháp, quán tự bổ sung thông tin sau.' })}</div></fieldset>
      <fieldset class="panel"><h2>Quản trị viên đầu tiên</h2>${field('full', 'Họ tên')}${field('phone', 'Số điện thoại', { type: 'tel' })}${field('email', 'Email', { type: 'email', hint: 'Lời mời được gửi đến đây.' })}${field('user', 'Tên đăng nhập', { max: 30, hint: '4–30 ký tự: chữ thường không dấu, số và dấu chấm. Bắt đầu bằng chữ.' })}</fieldset></div>
      <fieldset class="panel"><h2>Đầu mối chủ sở hữu</h2><p class="muted">Người xác nhận khi cần khôi phục hoặc đóng doanh nghiệp. Đầu mối không có quyền đăng nhập.</p>
        <label class="check"><input type="checkbox" name="same" data-act="same"><span>Cũng là quản trị viên đầu tiên</span></label>
        <div id="owner" class="cols">${field('oname', 'Họ tên')}${field('ophone', 'Số điện thoại', { type: 'tel' })}${field('oemail', 'Email', { type: 'email' })}</div></fieldset>
      <div class="row"><button class="primary">Xem lại</button><a class="btn" href="#orgs">Hủy</a></div></form>`), 'Tạo doanh nghiệp')
}
actions.first = (b) => ($('#first').hidden = !b.checked)
actions.same = (b) => ($('#owner').hidden = b.checked)
forms.create = (f) => {
  const v = (n) => f[n].value.trim(), e = {}
  if (!v('name')) e.name = 'Nhập tên doanh nghiệp.'
  if (f.first.checked) { if (!v('brand')) e.brand = 'Nhập tên thương hiệu, hoặc bỏ chọn phần này.'; if (!v('branch')) e.branch = 'Nhập tên chi nhánh, hoặc bỏ chọn phần này.' }
  if (!v('full')) e.full = 'Nhập họ tên.'
  if (!okPhone(v('phone'))) e.phone = 'Nhập số điện thoại 10 số, ví dụ 0912 345 678.'
  if (!okMail(v('email'))) e.email = 'Nhập email đúng dạng, ví dụ ten@example.com.'
  if (!okUser(v('user'))) e.user = 'Dùng 4–30 ký tự: chữ thường không dấu, số và dấu chấm. Bắt đầu bằng chữ.'
  else if (S.people.some((p) => p.username === v('user')) || S.invites.some((i) => i.username === v('user') && live(i) === 'sent')) e.user = `Tên "${v('user')}" đã có người dùng. Hãy chọn tên khác.`
  if (!f.same.checked) { if (!v('oname')) e.oname = 'Nhập họ tên.'; if (!okPhone(v('ophone'))) e.ophone = 'Nhập số điện thoại 10 số.'; if (!okMail(v('oemail'))) e.oemail = 'Nhập email đúng dạng.' }
  if (errors(f, e)) return
  const owner = f.same.checked ? { name: v('full'), phone: v('phone'), email: v('email') } : { name: v('oname'), phone: v('ophone'), email: v('oemail') }
  const d = { name: v('name'), type: +f.type.value, first: f.first.checked && [v('brand'), v('branch')], full: v('full'), phone: v('phone'), email: v('email').toLowerCase(), username: v('user'), owner }
  ask(`<form><h2>Tạo ${esc(d.name)}?</h2><dl><dt>Loại hình</dt><dd>${types[d.type]}</dd><dt>Thương hiệu, chi nhánh</dt><dd>${d.first ? d.first.map(esc).join(', ') : 'Chưa tạo'}</dd><dt>Quản trị viên</dt><dd>${esc(d.full)}<br>${esc(d.phone)}<br>${esc(d.email)}</dd><dt>Tên đăng nhập</dt><dd>${esc(d.username)}</dd><dt>Đầu mối chủ sở hữu</dt><dd>${esc(owner.name)}</dd></dl>
    <div class="row"><button class="primary">Tạo và gửi lời mời</button><button type="button" data-act="close">Sửa lại</button></div></form>`, () => {
    const o = { id: id('O'), name: d.name, type: d.type, brands: d.first ? 1 : 0, branches: d.first ? 1 : 0, owner }
    S.orgs.unshift(o); send(o, d); box.close(); say(`Đã tạo ${esc(d.name)} và gửi lời mời đến ${esc(d.email)}.`); save(); location.hash = '#org/' + o.id
  })
}
function send(o, d, count = 0) {
  const i = { id: id('I'), token: id('moi'), o: o.id, full: d.full, phone: d.phone, email: d.email, username: d.username, role: 'Organization Admin', by: me().name, at: now(), until: now() + DAY, state: 'sent', count }
  S.invites.unshift(i)
  mail(d.email, `Lời mời quản trị ${esc(o.name)}`, `${esc(me().name)} mời bạn làm quản trị viên của ${esc(o.name)}. Liên kết dùng một lần và hết hạn sau 24 giờ.`, { link: 'app.html#invite/' + i.token, go: 'Mở lời mời' })
}

function detail(o) {
  const i = invite(o.id), st = i && live(i)
  show(frame('orgs', `<div class="tight"><a href="#orgs">Quay lại danh sách</a><h1>${esc(o.name)}</h1></div>
    <div class="cols"><div class="stack">
      ${i ? `<section class="panel"><h2>Lời mời quản trị viên</h2><dl><dt>Trạng thái</dt><dd>${state(inviteText[st])}</dd><dt>Người nhận</dt><dd>${esc(i.full)}</dd><dt>Email</dt><dd>${esc(maskMail(i.email))}</dd><dt>Tên đăng nhập</dt><dd>${esc(i.username)}</dd><dt>Gửi lúc</dt><dd>${when(i.at)}</dd><dt>${st === 'accepted' ? 'Chấp nhận lúc' : 'Hết hạn lúc'}</dt><dd>${when(st === 'accepted' ? i.done : i.until)}</dd></dl>
        ${st === 'accepted' ? `<p class="muted">Không đúng người? Thu hồi quyền ngay rồi gửi lời mời mới.</p><button class="risk" data-act="undo" data-i="${i.id}">Thu hồi quyền của ${esc(i.full)}</button>`
        : can(0) ? `<div class="row">${st === 'sent' ? `<button data-act="copy" data-v="${esc(new URL('app.html#invite/' + i.token, location.href))}">Sao chép liên kết</button>` : ''}<button data-act="resend" data-i="${i.id}">Gửi lại</button>${st === 'sent' ? `<button class="risk" data-act="revoke" data-i="${i.id}">Thu hồi lời mời</button>` : ''}</div>` : ''}</section>` : ''}
      <section class="panel"><h2>Quản trị viên</h2>${admins(o.id).length ? `<ul class="list">${admins(o.id).map((p) => `<li><div><strong>${esc(p.full)}</strong><br><small>${maskMail(p.email)} · ${maskPhone(p.phone)}</small></div></li>`).join('')}</ul>` : '<p>Chưa ai kích hoạt. Doanh nghiệp chưa thể bắt đầu thiết lập.</p>'}</section></div>
    <section class="panel"><h2>Thông tin chung</h2><dl><dt>Loại hình</dt><dd>${types[o.type]}</dd><dt>Thương hiệu</dt><dd>${o.brands}</dd><dt>Chi nhánh</dt><dd>${o.branches}</dd><dt>Tài khoản</dt><dd>${S.members.filter((m) => m.o === o.id).length}</dd><dt>Đầu mối chủ sở hữu</dt><dd>${esc(o.owner.name)}<br><small>Chưa được kiểm tra</small></dd></dl>
      <p class="muted">Nền tảng không thấy doanh thu, kho, nhân viên hay khách hàng của quán.</p></section></div>`), o.name)
}
actions.resend = (b) => {
  const i = S.invites.find((x) => x.id === b.dataset.i)
  if (i.count >= 5) { say('Đã gửi lại 5 lần trong 24 giờ. Hãy thử lại vào ngày mai.', 'bad'); return render() }
  i.state = 'replaced'; send(org(i.o), i, i.count + 1); say('Đã gửi lời mời mới. Liên kết cũ không còn dùng được.'); save(); render()
}
actions.revoke = (b) => ask('<form><h2>Thu hồi lời mời?</h2><p>Liên kết đã gửi sẽ ngừng hoạt động ngay. Bạn có thể gửi lời mời khác sau.</p><div class="row"><button class="primary">Thu hồi lời mời</button><button type="button" data-act="close">Giữ lại</button></div></form>', () => { S.invites.find((x) => x.id === b.dataset.i).state = 'revoked'; box.close(); say('Đã thu hồi lời mời.'); save(); render() })
actions.undo = (b) => { const i = S.invites.find((x) => x.id === b.dataset.i); verify(`Thu hồi quyền quản trị của ${esc(i.full)} tại ${esc(org(i.o).name)}.`, () => { S.members = S.members.filter((m) => !(m.u === i.u && m.o === i.o)); i.state = 'revoked'; if (S.session?.o === i.o && S.session.u === i.u) S.session.o = null; say('Đã thu hồi quyền. Người này không còn vào được doanh nghiệp.'); save(); render() }, true) }

function staff() {
  show(frame('staff', `<div class="head"><div class="tight"><h1>Nhân sự nền tảng</h1><p class="muted">Mỗi thay đổi vai trò cần một người đề xuất và một Người duyệt khác.</p></div>${can(0) ? '<button class="primary" data-act="propose">Đề xuất thay đổi</button>' : ''}</div>
    ${S.asks.filter((a) => !a.done).map((a) => `<section class="panel"><h2>${a.add ? 'Cấp' : 'Gỡ'} vai trò ${platformRoles[a.role]} cho ${esc(a.name)}</h2><p class="muted">${esc(a.byName)} đề xuất lúc ${when(a.at)}</p>
      ${a.by === me().id ? '<p>Bạn là người đề xuất nên cần một Người duyệt khác xem.</p>' : can(2) ? `<div class="row"><button class="primary" data-act="decide" data-a="${a.id}" data-ok="1">Duyệt bằng passkey</button><button data-act="decide" data-a="${a.id}">Từ chối</button></div>` : '<p>Đang chờ Người duyệt.</p>'}</section>`).join('')}
    <ul class="list">${S.staff.map((p) => `<li><div class="go"><strong>${esc(p.name)}</strong><br><small>${esc(p.username)}</small></div><span>${p.roles.map((r) => platformRoles[r]).join(', ') || 'Chưa có vai trò'}</span></li>`).join('')}</ul>`), 'Nhân sự nền tảng')
}
actions.propose = () => ask(`<form novalidate><h2>Đề xuất thay đổi vai trò</h2>
  <div class="field"><label for="who">Nhân sự</label><select id="who" name="who">${S.staff.map((p) => `<option value="${p.id}">${esc(p.name)} (${p.roles.map((r) => platformRoles[r]).join(', ') || 'chưa có vai trò'})</option>`).join('')}<option value="new">Người mới</option></select></div>
  <div id="fresh" class="stack" hidden>${field('name', 'Họ tên')}${field('email', 'Email', { type: 'email' })}</div>
  <div class="field"><label for="role">Vai trò</label><select id="role" name="role">${platformRoles.map((r, i) => `<option value="${i}">${r}</option>`).join('')}</select><p class="err" id="role-err" hidden></p></div>
  <p class="muted">Nếu người này đã có vai trò được chọn, đề xuất sẽ là gỡ vai trò.</p>
  <div class="row"><button class="primary">Gửi đề xuất</button><button type="button" data-act="close">Hủy</button></div></form>`, (f) => {
  const old = S.staff.find((p) => p.id === f.who.value), e = {}
  if (!old) { if (!f.name.value.trim()) e.name = 'Nhập họ tên.'; if (!okMail(f.email.value)) e.email = 'Nhập email đúng dạng.' }
  if (S.asks.some((a) => !a.done && old && a.u === old.id && a.role === +f.role.value)) e.role = 'Đã có đề xuất đang chờ cho vai trò này.'
  if (errors(f, e)) return
  S.asks.unshift({ id: id('A'), u: old?.id, name: old?.name ?? f.name.value.trim(), email: f.email.value, role: +f.role.value, add: !old?.roles.includes(+f.role.value), by: me().id, byName: me().name, at: now() })
  box.close(); say('Đã gửi đề xuất. Quyền chỉ thay đổi sau khi một Người duyệt khác đồng ý.'); save(); render()
})
document.addEventListener('change', (e) => { if (e.target.id === 'who') $('#fresh').hidden = e.target.value !== 'new' })
actions.decide = (b) => {
  const a = S.asks.find((x) => x.id === b.dataset.a), ok = !!b.dataset.ok
  verify(`${ok ? 'Duyệt' : 'Từ chối'}: ${a.add ? 'cấp' : 'gỡ'} vai trò ${platformRoles[a.role]} cho ${esc(a.name)}.`, () => {
    a.done = true
    if (ok) { let p = S.staff.find((x) => x.id === a.u); if (!p) S.staff.push((p = { id: id('P'), username: 'moi.' + S.n, name: a.name, roles: [] })); p.roles = a.add ? [...p.roles, a.role].sort() : p.roles.filter((r) => r !== a.role); if (!a.u) mail(a.email, 'Lời mời vào đội vận hành nền tảng', 'Mở liên kết trên thiết bị của bạn để đăng ký passkey.') }
    say(ok ? 'Đã duyệt. Quyền có hiệu lực ngay.' : 'Đã từ chối đề xuất.'); save(); render()
  }, true)
}

function recovery() {
  const step = (r) => r.stop ? state(['Đã dừng vì có người phản đối', 'bad']) : r.step === 0 ? state(['Chờ kiểm tra danh tính', 'wait']) : r.step === 1 ? state(['Chờ Người duyệt', 'wait']) : now() < r.open ? state([`Chờ 24 giờ, đến ${when(r.open)}`, 'wait']) : state(['Người dùng đã có thể đặt lại', 'good'])
  show(frame('recovery', `<div class="tight"><h1>Khôi phục tài khoản</h1><p class="muted">Dành cho người mất cả ứng dụng xác thực lẫn mã khôi phục. Yêu cầu do quản trị viên của quán gửi.</p></div>
    ${S.recoveries.length ? S.recoveries.map((r) => { const p = person(r.u)
      return `<section class="panel"><h2>${esc(p.full)}</h2><dl><dt>Trạng thái</dt><dd>${step(r)}</dd><dt>Xác nhận đang làm việc</dt><dd>${esc(r.by)}, ${esc(org(r.o).name)}</dd>${r.proof ? `<dt>Đã kiểm tra</dt><dd>${esc(r.proof)}<br><small>${esc(r.checker)}, ${when(r.checked)}</small></dd>` : ''}${r.ok ? `<dt>Người duyệt</dt><dd>${esc(r.ok)}</dd>` : ''}</dl>
        ${r.stop ? '' : r.step === 0 ? (can(1) ? `<button class="primary" data-act="check" data-r="${r.id}">Ghi kết quả kiểm tra</button>` : '<p>Bộ phận Hỗ trợ kiểm tra danh tính trước.</p>') : r.step === 1 ? (r.checkerId === me().id ? '<p>Bạn đã kiểm tra danh tính nên cần người khác duyệt.</p>' : can(2) ? `<button class="primary" data-act="approve" data-r="${r.id}">Duyệt bằng passkey</button>` : '<p>Đang chờ Người duyệt.</p>') : ''}</section>` }).join('')
      : '<p>Chưa có yêu cầu nào.</p>'}`), 'Khôi phục tài khoản')
}
actions.check = (b) => ask(`<form><h2>Kết quả kiểm tra danh tính</h2><div class="field"><label for="proof">Loại giấy tờ đã đối chiếu</label><select id="proof" name="proof"><option>Căn cước công dân</option><option>Hộ chiếu</option><option>Giấy phép lái xe</option></select><small>Không lưu ảnh hoặc số giấy tờ.</small></div>
  <label class="check"><input type="checkbox" name="same" required><span>Tôi đã đối chiếu và đúng là người này</span></label><div class="row"><button class="primary">Lưu và chuyển duyệt</button><button type="button" data-act="close">Để sau</button></div></form>`, (f) => {
  Object.assign(S.recoveries.find((r) => r.id === b.dataset.r), { step: 1, proof: f.proof.value, checker: me().name, checkerId: me().id, checked: now() }); box.close(); say('Đã lưu. Một Người duyệt khác cần xem tiếp.'); save(); render()
})
actions.approve = (b) => { const r = S.recoveries.find((x) => x.id === b.dataset.r), p = person(r.u); verify(`Cho phép ${esc(p.full)} đặt lại cách đăng nhập sau 24 giờ.`, () => { Object.assign(r, { step: 2, ok: me().name, open: now() + DAY }); mail(p.email, 'Yêu cầu đặt lại cách đăng nhập của bạn', 'Sau 24 giờ, mật khẩu và xác minh hai lớp có thể được đặt lại. Nếu không phải bạn yêu cầu, hãy phản đối ngay.', { link: 'app.html#object/' + r.id, go: 'Không phải tôi, dừng yêu cầu', link2: 'app.html#redo/' + r.id, go2: 'Đặt lại cách đăng nhập (sau 24 giờ)' }); say('Đã duyệt. Người dùng được báo qua email và có 24 giờ để phản đối.'); save(); render() }, true) }

actions.logout = () => { S.platform = null; say('Đã đăng xuất.'); save(); location.hash = ''; render() }
function render() {
  if (me() && (now() - S.platform.last > 5 * MIN || now() - S.platform.start > 4 * HOUR)) { S.platform = null; save(); say('Phiên làm việc đã hết. Hãy đăng nhập lại để tiếp tục.', 'wait') }
  if (!me()) return login()
  S.platform.last = now(); save()
  const [page, arg] = location.hash.slice(1).split('/')
  if (page === 'new' && can(0)) return create()
  if (page === 'org' && org(arg)) return detail(org(arg))
  if (page === 'staff') return staff()
  if (page === 'recovery') return recovery()
  orgs()
}
