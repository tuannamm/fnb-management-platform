const user = () => person(S.session?.u)
const memberships = (u) => S.members.filter((m) => m.u === u)
const admin = () => memberships(user().id).some((m) => m.o === S.session.o && m.role === 'Organization Admin')
const limits = () => (admin() ? [15 * MIN, 8 * HOUR] : [30 * MIN, 12 * HOUR])
const solo = (title, body, lead = '', extra = '') => show(`${tools()}<main class="solo" id="content"><div class="mark"><i></i>F&amp;B PRO</div>${takeFlash()}<div class="panel"><div class="tight"><h1>${title}</h1>${lead ? `<p class="muted">${lead}</p>` : ''}</div>${body}</div>${extra}</main>`, title)
const spaced = (c) => c.replace(/\s/g, '')
const passHint = (mfa) => mfa ? 'Ít nhất 8 ký tự.' : 'Ít nhất 15 ký tự. Ghép vài từ dễ nhớ, ví dụ: ba con meo uong tra.'
/** Mã trong ứng dụng, hoặc mã khôi phục dùng một lần. */
function second(p, v) {
  if (spaced(v) === '123456') return 'app'
  const c = p.codes.find((x) => x.c === v.trim() && !x.used)
  return c ? ((c.used = true), 'code') : ''
}
let draft = {} // việc đang làm dở trên màn hình này, không lưu lại

// ---------- Kích hoạt (SRS-1a.4, 1a.5)
const inviteOf = (token) => S.invites.find((i) => i.token === token)
function activation(token) {
  const i = inviteOf(token)
  if (!i || i.state !== 'sent' || now() > i.until) return solo('Liên kết không còn dùng được', '<p>Liên kết có thể đã hết hạn, đã được dùng hoặc đã bị thu hồi.</p><p>Hãy nhắn người mời gửi lại lời mời cho bạn.</p><a class="btn" href="#">Về trang đăng nhập</a>')
  if (draft.token !== token) draft = { token, step: 1 }
  const o = org(i.o), step = (n) => `<p class="steps">Bước ${n} trên 4</p>`
  if (draft.step === 1) return solo(`Tham gia ${esc(o.name)}`, `<dl><dt>Người mời</dt><dd>${esc(i.by)}</dd><dt>Vai trò</dt><dd>${roleName[i.role]}</dd><dt>Người nhận</dt><dd>${esc(i.full)}</dd><dt>Hết hạn</dt><dd>${when(i.until)}</dd></dl>
    <div class="stack"><button class="primary" data-act="next">Bắt đầu</button><a class="btn" href="#join/${token}">Tôi đã có tài khoản F&amp;B PRO</a></div>
    <div class="row"><button class="plain" data-act="decline">Từ chối lời mời</button><button class="plain" data-act="notme">Không phải tôi</button></div>`)
  if (draft.step === 2) return solo('Thông tin của bạn', `${step(1)}<form class="stack" data-form="info" novalidate><div class="msg">Bạn sẽ đăng nhập bằng tên <strong>${esc(i.username)}</strong>.</div>
    ${field('full', 'Họ tên', { value: draft.full ?? i.full, auto: 'name' })}${field('display', 'Tên hiển thị', { value: draft.display ?? i.full.split(' ').pop(), hint: 'Đồng nghiệp thấy tên này khi làm việc.' })}
    ${field('phone', 'Số điện thoại', { type: 'tel', value: draft.phone ?? i.phone, auto: 'tel' })}${field('email', 'Email', { type: 'email', value: draft.email ?? i.email, auto: 'email', hint: 'Kiểm tra kỹ. Mã lấy lại mật khẩu sẽ được gửi đến đây.' })}<button class="primary">Tiếp tục</button></form>`)
  if (draft.step === 3) return solo('Đặt mật khẩu', `${step(2)}<form class="stack" data-form="pass" novalidate>${field('pw', 'Mật khẩu', { type: 'password', auto: 'new-password', hint: passHint(true) + ' Tài khoản này sẽ dùng thêm xác minh hai lớp.' })}<div class="row"><button class="primary">Tiếp tục</button><button type="button" data-act="back">Quay lại</button></div></form>`)
  if (draft.step === 4) return mfaScreen('Bật xác minh hai lớp', `${step(3)}<p>Vai trò quản trị bắt buộc có bước này. Mỗi lần đăng nhập, bạn nhập thêm một mã từ điện thoại.</p>`, 'mfa')
  solo('Lưu mã khôi phục', `${step(4)}${codesBlock(draft.codes)}<form class="stack" data-form="finish"><label class="check"><input type="checkbox" name="kept" required><span>Tôi đã lưu các mã này ở nơi an toàn</span></label><label class="check"><input type="checkbox" name="terms" required><span>Tôi đồng ý với điều khoản sử dụng</span></label><button class="primary">Hoàn tất kích hoạt</button></form>`)
}
const codesBlock = (codes) => `<p>Mất điện thoại thì dùng một mã dưới đây để đăng nhập. Mỗi mã dùng một lần và <strong>chỉ hiện ở đây một lần</strong>.</p><ul class="codes">${codes.map((x) => `<li>${x.c}</li>`).join('')}</ul><button type="button" data-act="copy" data-v="${codes.map((x) => x.c).join('\n')}">Sao chép 10 mã</button>`
const mfaScreen = (title, lead, name) => solo(title, `${lead}<ol class="stack" style="padding-left:20px"><li>Mở ứng dụng xác thực trên điện thoại, như Google Authenticator hoặc Microsoft Authenticator.</li><li><div class="stack"><span>Quét mã này, hoặc nhập khóa bên dưới.</span><div class="qr">Mã QR mẫu, không quét được</div><span class="key">MOCK UPDE MO12 34</span></div></li><li>Nhập mã 6 số mà ứng dụng đang hiện.</li></ol><form class="stack" data-form="${name}" novalidate>${codeField('Mã 6 số')}<button class="primary">Xác nhận mã</button></form>`, '', demo('Mã đúng: 123456'))
actions.next = () => { draft.step = 2; render() }
actions.back = () => { draft.step--; render() }
actions.decline = () => ask('<form><h2>Từ chối lời mời?</h2><p>Người mời sẽ thấy bạn đã từ chối. Liên kết này sẽ ngừng hoạt động.</p><div class="row"><button class="primary">Từ chối lời mời</button><button type="button" data-act="close">Quay lại</button></div></form>', () => stop('declined', 'Bạn đã từ chối lời mời.'))
actions.notme = () => ask('<form><h2>Lời mời không dành cho bạn?</h2><p>Chúng tôi sẽ báo người mời và khóa liên kết này.</p><div class="row"><button class="primary">Báo sai người nhận</button><button type="button" data-act="close">Quay lại</button></div></form>', () => stop('declined', 'Cảm ơn bạn. Người mời sẽ được báo.'))
const stop = (st, text) => { inviteOf(draft.token).state = st; draft = {}; box.close(); say(text); save(); location.hash = ''; render() }
forms.info = (f) => {
  const v = (n) => f[n].value.trim(), e = {}
  if (!v('full')) e.full = 'Nhập họ tên.'
  if (!v('display')) e.display = 'Nhập tên hiển thị.'
  if (!okPhone(v('phone'))) e.phone = 'Nhập số điện thoại 10 số, ví dụ 0912 345 678.'
  if (!okMail(v('email'))) e.email = 'Nhập email đúng dạng, ví dụ ten@example.com.'
  else if (S.people.some((p) => p.email === v('email').toLowerCase())) e.email = 'Email này đã có tài khoản. Mở lại liên kết và chọn "Tôi đã có tài khoản", hoặc dùng email khác.'
  if (errors(f, e)) return
  Object.assign(draft, { full: v('full'), display: v('display'), phone: v('phone'), email: v('email').toLowerCase(), step: 3 }); render()
}
forms.pass = (f) => { const bad = badPassword(f.pw.value, true); if (errors(f, bad ? { pw: bad } : {})) return; draft.pw = f.pw.value; draft.step = 4; render() }
forms.mfa = (f) => { if (errors(f, spaced(f.code.value) === '123456' ? {} : { code: 'Mã không đúng. Kiểm tra giờ trên điện thoại rồi nhập mã mới nhất.' })) return; draft.codes = newCodes(); draft.step = 5; render() }
forms.finish = () => {
  const i = inviteOf(draft.token), p = { id: id('U'), username: i.username, full: draft.full, display: draft.display, phone: draft.phone, email: draft.email, password: draft.pw, mfa: true, codes: draft.codes, fails: 0, until: 0, last: i.o }
  S.people.push(p); accept(i, p); note(p.id, i.o, 'Kích hoạt tài khoản', p.display); draft = {}; say('Tài khoản đã sẵn sàng. Hãy đăng nhập lần đầu.'); save(); location.hash = ''; render()
}
const accept = (i, p) => { Object.assign(i, { state: 'accepted', done: now(), u: p.id }); S.members.push({ u: p.id, o: i.o, role: i.role }) }

// ---------- Đăng nhập (SRS-1a.6)
const wait = (n) => Math.min(15, 2 ** (n - 5)) * MIN
function login(join) {
  const i = join && inviteOf(join)
  solo('Đăng nhập', `${i ? `<p class="msg">Đăng nhập để tham gia ${esc(org(i.o).name)}.</p>` : ''}<form class="stack" data-form="login" novalidate>${field('user', 'Tên đăng nhập', { auto: 'username', value: draft.user ?? '' })}${field('pw', 'Mật khẩu', { type: 'password', auto: 'current-password' })}<button class="primary">Đăng nhập</button></form>
    <a href="#forgot">Quên mật khẩu</a>`, '', demo('Quản trị viên: <b>lan.may</b>, mật khẩu <b>ba con meo uong tra</b><br>Thu ngân, hai doanh nghiệp: <b>ha.nguyen</b>, mật khẩu <b>sang nay troi mua to</b>'))
}
forms.login = (f) => {
  const name = f.user.value.trim().toLowerCase(), p = S.people.find((x) => x.username === name); draft.user = f.user.value
  const fail = (t) => { say(t, 'bad'); save(); render() }
  if (!name || !f.pw.value) return errors(f, { ...(!name && { user: 'Nhập tên đăng nhập.' }), ...(!f.pw.value && { pw: 'Nhập mật khẩu.' }) })
  // Tài khoản không tồn tại và mật khẩu sai được xử lý giống nhau.
  const t = p ?? (S.ghost ??= {}, S.ghost[name] ??= { fails: 0, until: 0 })
  if (now() < t.until) return fail(`Bạn đã thử quá nhiều lần. Hãy chờ ${Math.ceil((t.until - now()) / MIN)} phút rồi thử lại, hoặc chọn Quên mật khẩu.`)
  if (!p || p.password !== f.pw.value) {
    t.fails++; if (t.fails >= 5) t.until = now() + wait(t.fails)
    if (p) note(p.id, p.last, 'Đăng nhập thất bại: sai mật khẩu', p.display)
    return fail(t.fails >= 5 ? `Bạn đã thử quá nhiều lần. Hãy chờ ${wait(t.fails) / MIN} phút rồi thử lại, hoặc chọn Quên mật khẩu.` : 'Thông tin đăng nhập không đúng.')
  }
  t.fails = 0; draft = { ...draft, u: p.id }
  if (p.mfa) { save(); location.hash = '#code'; return render() }
  start(p)
}
function codeScreen() {
  if (!person(draft.u)) return login()
  solo('Nhập mã xác minh', `<form class="stack" data-form="code" novalidate>${codeField('Mã trong ứng dụng xác thực', 'Mất điện thoại thì nhập một mã khôi phục.')}<button class="primary">Đăng nhập</button></form><details><summary>Tôi không có cả hai</summary><p>Hãy nhờ quản trị viên của quán gửi yêu cầu khôi phục cho bạn. Đội vận hành sẽ kiểm tra danh tính, và việc này cần ít nhất 24 giờ.</p></details><a href="#">Dùng tài khoản khác</a>`, '', demo('Mã đúng: 123456'))
}
forms.code = (f) => {
  const p = person(draft.u), how = second(p, f.code.value)
  if (errors(f, how ? {} : { code: 'Mã không đúng hoặc đã dùng. Hãy nhập mã mới nhất.' })) return
  if (how === 'code') { note(p.id, p.last, 'Dùng một mã khôi phục', p.display); say(`Bạn đã dùng một mã khôi phục. Còn ${p.codes.filter((c) => !c.used).length} mã. Hãy thiết lập lại xác minh hai lớp nếu đã mất điện thoại.`, 'wait') }
  start(p)
}
function start(p) {
  const token = draft.join; draft = {}
  const mine = memberships(p.id), last = mine.some((m) => m.o === p.last) ? p.last : mine[0]?.o
  S.session = { u: p.id, o: last ?? null, start: now(), last: now() }
  note(p.id, last, 'Đăng nhập thành công', p.display)
  if (p.fresh) p.fresh = false, mail(p.email, 'Có đăng nhập từ thiết bị mới', `Tài khoản ${p.username} vừa đăng nhập lúc ${when(now())}. Nếu không phải bạn, hãy đổi mật khẩu ngay.`)
  save(); location.hash = token ? '#join/' + token : draft.to ?? ''; render()
}
function join(token) {
  const i = inviteOf(token), p = user()
  if (!i || i.state !== 'sent' || now() > i.until) return activation(token)
  if (!p) { draft.join = token; return login(token) }
  const match = p.email === i.email
  solo(`Tham gia ${esc(org(i.o).name)}`, match ? `<p>Bạn đang đăng nhập bằng <strong>${esc(p.username)}</strong>. Mật khẩu và các doanh nghiệp khác của bạn giữ nguyên.</p><dl><dt>Vai trò</dt><dd>${roleName[i.role]}</dd><dt>Người mời</dt><dd>${esc(i.by)}</dd></dl><div class="row"><button class="primary" data-act="joinok" data-v="${token}">Chấp nhận</button><a class="btn" href="#">Để sau</a></div>`
    : `<p class="msg bad">Lời mời này gửi đến email khác với tài khoản ${esc(p.username)} của bạn.</p><div class="row"><button data-act="notme2" data-v="${token}">Báo sai người nhận</button><a class="btn" href="#">Về trang chính</a></div>`)
}
actions.joinok = (b) => { const i = inviteOf(b.dataset.v), p = user(); accept(i, p); S.session.o = i.o; p.last = i.o; note(p.id, i.o, 'Tham gia doanh nghiệp', p.display); say(`Bạn đã tham gia ${esc(org(i.o).name)}.`); save(); location.hash = p.mfa ? '' : '#setup'; render() }
actions.notme2 = (b) => { inviteOf(b.dataset.v).state = 'declined'; say('Đã báo người mời.'); save(); location.hash = ''; render() }

// ---------- Quên mật khẩu (SRS-1a.11)
function forgot() {
  if (!draft.reset) return solo('Quên mật khẩu', `<form class="stack" data-form="forgot" novalidate>${field('user', 'Tên đăng nhập', { auto: 'username' })}<button class="primary">Gửi mã</button></form><a href="#">Quay lại đăng nhập</a>`, 'Chúng tôi gửi mã đến email đã khai báo của tài khoản.')
  const p = person(draft.reset.u)
  solo('Đặt mật khẩu mới', `<p class="msg">Nếu tài khoản tồn tại, mã đã được gửi. Mã có hiệu lực 5 phút.</p><form class="stack" data-form="reset" novalidate>${field('mail', 'Mã trong email', { mode: 'numeric', max: 6, auto: 'one-time-code', cls: 'code' })}
    ${p?.mfa && draft.reset.mailOk ? codeField('Mã trong ứng dụng xác thực', 'Hoặc nhập một mã khôi phục.') : ''}${draft.reset.mailOk ? field('pw', 'Mật khẩu mới', { type: 'password', auto: 'new-password', hint: passHint(p?.mfa) }) : ''}<button class="primary">${draft.reset.mailOk ? 'Đổi mật khẩu' : 'Tiếp tục'}</button></form><div class="row"><button class="plain" data-act="again">Gửi lại mã</button><a href="#">Hủy</a></div>`, '', demo('Lấy mã email trong "Hộp thư mẫu" ở thanh trên cùng. Mã ứng dụng xác thực: 123456'))
}
const sendReset = (p) => { const c = code(); if (p) mail(p.email, 'Mã lấy lại mật khẩu', 'Nhập mã này để đặt mật khẩu mới. Mã hết hạn sau 5 phút. Không đưa mã cho bất kỳ ai.', { code: c }); return { u: p?.id, code: c, until: now() + 5 * MIN, tries: 5, at: now() } }
forms.forgot = (f) => { const name = f.user.value.trim().toLowerCase(); if (errors(f, name ? {} : { user: 'Nhập tên đăng nhập.' })) return; draft.reset = sendReset(S.people.find((p) => p.username === name)); save(); render() }
actions.again = () => { if (now() - draft.reset.at < MIN) { say('Hãy chờ 60 giây trước khi gửi mã khác.', 'wait'); return render() } draft.reset = sendReset(person(draft.reset.u)); say('Đã gửi mã mới. Mã cũ không còn dùng được.'); save(); render() }
forms.reset = (f) => {
  const r = draft.reset, p = person(r.u)
  if (!r.mailOk) {
    if (now() > r.until || r.tries < 1) return errors(f, { mail: 'Mã đã hết hiệu lực. Hãy gửi lại mã.' })
    if (!p || f.mail.value !== r.code) return errors(f, { mail: `Mã không đúng. Còn ${--r.tries} lần thử.` })
    r.mailOk = true; render(); $('#mail').value = r.code; $('#mail').readOnly = true; return (f = $('#code') ?? $('#pw')).focus()
  }
  const e = {}, bad = badPassword(f.pw.value, p.mfa)
  if (bad) e.pw = bad
  else if (p.mfa && !second(p, f.code.value)) e.code = 'Mã không đúng hoặc đã dùng.'
  if (errors(f, e)) return
  p.password = f.pw.value; p.fails = 0; p.until = 0; S.session = null; draft = {}; note(p.id, p.last, 'Đặt lại mật khẩu, mọi phiên trước đã kết thúc', p.display)
  mail(p.email, 'Mật khẩu của bạn vừa được đổi', 'Nếu không phải bạn, hãy báo ngay cho quản trị viên của quán.'); say('Đã đổi mật khẩu. Các thiết bị khác đã bị đăng xuất.'); save(); location.hash = ''; render()
}

// ---------- Khung ứng dụng
const frame = (tab, body) => {
  const p = user(), mine = memberships(p.id), o = org(S.session.o)
  return `${tools()}<header class="bar"><div class="mark"><i></i>${o ? esc(o.name) : 'F&amp;B PRO'}</div>${mine.length > 1 || (mine.length === 1 && !o) ? '<button class="plain" data-act="switch" aria-label="Đổi doanh nghiệp">Đổi</button>' : ''}
  <nav aria-label="Chính">${o ? `<a href="#" ${tab === 'home' ? 'aria-current="page"' : ''}>Trang chính</a>` : ''}${o && admin() ? `<a href="#security" ${tab === 'security' ? 'aria-current="page"' : ''}>Bảo mật</a>` : ''}<a href="#me" ${tab === 'me' ? 'aria-current="page"' : ''}>Tài khoản</a></nav>
  <div class="end"><span class="muted who">${esc(p.display)}</span><button class="plain" data-act="logout">Đăng xuất</button></div></header><main class="page" id="content">${takeFlash()}${body}</main>`
}
actions.switch = () => ask(`<div class="stack"><h2>Chọn doanh nghiệp</h2>${memberships(user().id).map((m) => `<button data-act="pick" data-o="${m.o}" ${m.o === S.session.o ? 'aria-current="true"' : ''}>${esc(org(m.o).name)}${m.o === S.session.o ? ' (đang mở)' : ''}</button>`).join('')}<p class="muted">Mọi tab đang mở của phiên này sẽ chuyển theo.</p><button class="plain" data-act="close">Đóng</button></div>`)
actions.pick = (b) => { S.session.o = b.dataset.o; user().last = b.dataset.o; box.close(); say(`Đang làm việc tại ${esc(org(b.dataset.o).name)}.`); save(); location.hash = ''; render() }
function home() {
  const o = org(S.session.o)
  if (!o) return show(frame('home', '<h1>Bạn chưa thuộc doanh nghiệp nào</h1><p>Khi có người mời, bạn sẽ nhận email kèm liên kết. Trong lúc chờ, bạn vẫn quản lý được tài khoản của mình.</p><a class="btn" href="#me">Mở tài khoản của tôi</a>'), 'Trang chính')
  show(frame('home', `<h1>Chào ${esc(user().display)}</h1>${admin() ? `<div class="panel"><h2>${o.branches ? 'Tiếp tục thiết lập quán' : 'Bắt đầu với thương hiệu đầu tiên'}</h2><p>Phần thiết lập chi nhánh, menu và nhân viên sẽ có trong các phần sau.</p></div>` : `<p>Bạn làm việc tại đây với vai trò ${roleName[memberships(user().id).find((m) => m.o === o.id).role].toLowerCase()}. Các chức năng bán hàng sẽ có trong các phần sau.</p>`}`), 'Trang chính')
}

// ---------- Tài khoản của tôi (SRS-1a.7, 1a.11, 1a.12, 1a.14)
function account() {
  const p = user(), left = p.codes.filter((c) => !c.used).length
  show(frame('me', `<h1>Tài khoản của tôi</h1><div class="cols"><div class="stack">
    <section class="panel"><h2>Hồ sơ</h2><form class="stack" data-form="profile" novalidate>${field('full', 'Họ tên', { value: p.full, auto: 'name' })}${field('display', 'Tên hiển thị', { value: p.display })}${field('phone', 'Số điện thoại', { type: 'tel', value: p.phone, auto: 'tel', hint: 'Chỉ để liên hệ, chưa xác minh.' })}<button>Lưu hồ sơ</button></form></section>
    <section class="panel"><h2>Đăng nhập</h2><dl><dt>Tên đăng nhập</dt><dd>${esc(p.username)}</dd><dt>Email</dt><dd>${esc(p.email)}<br><small>Chưa xác minh. Nhận mã lấy lại mật khẩu.</small></dd></dl><div class="row"><button data-act="email">Đổi email</button><button data-act="password">Đổi mật khẩu</button></div></section></div>
    <div class="stack"><section class="panel"><h2>Xác minh hai lớp</h2>${p.mfa ? `<p>Đang bật. Còn <strong>${left} trên 10</strong> mã khôi phục.</p><div class="row"><button data-act="replace">Đổi điện thoại</button><button data-act="codes">Tạo bộ mã mới</button></div>${admin() ? '<p class="muted">Vai trò quản trị bắt buộc bật nên không tắt được.</p>' : ''}` : '<p>Chưa bật. Khi bật, người biết mật khẩu của bạn vẫn không vào được tài khoản.</p><a class="btn" href="#setup">Bật xác minh hai lớp</a>'}</section>
    <section class="panel"><h2>Thiết bị đang đăng nhập</h2><p>Mất máy hoặc quên đăng xuất ở quán? Kết thúc tất cả phiên, gồm cả phiên này.</p><button class="risk" data-act="everywhere">Đăng xuất mọi nơi</button></section>
    <section><h2>Hoạt động gần đây</h2>${history(S.log.filter((l) => l.u === p.id).slice(0, 8))}</section></div></div>`), 'Tài khoản của tôi')
}
const history = (l, who) => l.length ? `<ul class="list">${l.map((x) => `<li><span class="go">${who ? `<strong>${esc(x.by)}</strong> · ` : ''}${esc(x.text)}</span><small>${when(x.at)}</small></li>`).join('')}</ul>` : '<p>Chưa có hoạt động nào khớp.</p>'
forms.profile = (f) => { const v = (n) => f[n].value.trim(), e = {}, p = user(); if (!v('full')) e.full = 'Nhập họ tên.'; if (!v('display')) e.display = 'Nhập tên hiển thị.'; if (!okPhone(v('phone'))) e.phone = 'Nhập số điện thoại 10 số.'; if (errors(f, e)) return; if (v('phone') !== p.phone) note(p.id, S.session.o, `Đổi số điện thoại ${maskPhone(p.phone)} thành ${maskPhone(v('phone'))}`, p.display); Object.assign(p, { full: v('full'), display: v('display'), phone: v('phone') }); say('Đã lưu hồ sơ. Hồ sơ nhân viên tại quán không đổi.'); save(); render() }
/** Có MFA thì hỏi mã, chưa có thì hỏi mật khẩu hiện tại. */
const guard = (what, done) => user().mfa ? verify(what, done) : ask(`<form novalidate><h2>Xác minh để tiếp tục</h2><p>${what}</p>${field('cur', 'Mật khẩu hiện tại', { type: 'password', auto: 'current-password' })}<div class="row"><button class="primary">Tiếp tục</button><button type="button" data-act="close">Để sau</button></div></form>`, (f) => { if (errors(f, f.cur.value === user().password ? {} : { cur: 'Mật khẩu không đúng.' })) return; done() })
actions.email = () => guard('Bạn sắp đổi email nhận mã lấy lại mật khẩu.', () => ask(`<form novalidate><h2>Email mới</h2>${field('email', 'Email mới', { type: 'email', auto: 'email', hint: 'Kiểm tra kỹ. Email cũ sẽ nhận được thông báo.' })}<div class="row"><button class="primary">Lưu email</button><button type="button" data-act="close">Hủy</button></div></form>`, (f) => {
  const v = f.email.value.trim().toLowerCase(), p = user()
  if (errors(f, !okMail(v) ? { email: 'Nhập email đúng dạng.' } : S.people.some((x) => x.email === v) ? { email: 'Không dùng được email này. Hãy chọn email khác hoặc liên hệ hỗ trợ.' } : {})) return
  mail(p.email, 'Email tài khoản của bạn vừa được đổi', 'Nếu không phải bạn, hãy báo ngay cho quản trị viên của quán.'); note(p.id, S.session.o, `Đổi email ${maskMail(p.email)} thành ${maskMail(v)}`, p.display); p.email = v; box.close(); say('Đã lưu email mới.'); save(); render() }))
actions.password = () => guard('Bạn sắp đổi mật khẩu.', () => ask(`<form novalidate><h2>Mật khẩu mới</h2>${field('pw', 'Mật khẩu mới', { type: 'password', auto: 'new-password', hint: passHint(user().mfa) })}<label class="check"><input type="checkbox" name="others" checked><span>Đăng xuất các thiết bị khác</span></label><div class="row"><button class="primary">Đổi mật khẩu</button><button type="button" data-act="close">Hủy</button></div></form>`, (f) => {
  const p = user(), bad = badPassword(f.pw.value, p.mfa); if (errors(f, bad ? { pw: bad } : {})) return
  p.password = f.pw.value; note(p.id, S.session.o, 'Đổi mật khẩu', p.display); mail(p.email, 'Mật khẩu của bạn vừa được đổi', 'Nếu không phải bạn, hãy báo ngay cho quản trị viên của quán.'); box.close(); say(f.others.checked ? 'Đã đổi mật khẩu và đăng xuất các thiết bị khác.' : 'Đã đổi mật khẩu.'); save(); render() }))
const showCodes = (title) => ask(`<form><h2>${title}</h2>${codesBlock(user().codes)}<label class="check"><input type="checkbox" required><span>Tôi đã lưu các mã này</span></label><button class="primary">Xong</button></form>`, () => { box.close(); render() })
actions.codes = () => guard('Bộ mã khôi phục mới sẽ làm bộ cũ mất hiệu lực.', () => { const p = user(); p.codes = newCodes(); note(p.id, S.session.o, 'Tạo bộ mã khôi phục mới', p.display); save(); showCodes('Mã khôi phục mới') })
actions.replace = () => guard('Ứng dụng xác thực trên điện thoại cũ sẽ ngừng hoạt động.', () => { location.hash = '#setup' })
forms.setup = (f) => { if (errors(f, spaced(f.code.value) === '123456' ? {} : { code: 'Mã không đúng. Kiểm tra giờ trên điện thoại rồi nhập mã mới nhất.' })) return; const p = user(); p.mfa = true; p.codes = newCodes(); note(p.id, S.session.o, 'Thiết lập xác minh hai lớp', p.display); mail(p.email, 'Xác minh hai lớp vừa được thay đổi', 'Nếu không phải bạn, hãy đổi mật khẩu ngay.'); if (S.session.o && admin() && S.members.filter((m) => m.o === S.session.o && m.role === 'Organization Admin').length === 1) mail(org(S.session.o).owner.email, 'Cảnh báo bảo mật doanh nghiệp', 'Xác minh hai lớp của quản trị viên duy nhất vừa được thay đổi.'); save(); location.hash = '#me'; render(); showCodes('Lưu mã khôi phục') }
actions.everywhere = () => ask('<form><h2>Đăng xuất mọi nơi?</h2><p>Bạn cũng sẽ phải đăng nhập lại trên thiết bị này.</p><div class="row"><button class="primary">Đăng xuất mọi nơi</button><button type="button" data-act="close">Hủy</button></div></form>', () => { note(user().id, S.session.o, 'Đăng xuất mọi nơi', user().display); box.close(); end('Đã đăng xuất trên mọi thiết bị.') })
actions.logout = () => end('Đã đăng xuất.')
const end = (text, kind) => { S.session = null; draft = {}; say(text, kind); save(); location.hash = ''; render() }

// ---------- Lịch sử bảo mật của doanh nghiệp (SRS-1a.13, 1a.14)
function security() {
  const o = S.session.o, team = S.members.filter((m) => m.o === o), who = draft.who ?? '', list = S.log.filter((l) => l.o === o && (!who || l.u === who))
  show(frame('security', `<div class="head"><div class="tight"><h1>Lịch sử bảo mật</h1><p class="muted">Đăng nhập, thay đổi mật khẩu và quyền tại ${esc(org(o).name)}.</p></div><div class="row"><button data-act="help">Giúp người mất quyền đăng nhập</button><button data-act="export">Xuất file</button></div></div>
    <div class="field" style="max-width:320px"><label for="who">Người thực hiện</label><select id="who" data-filter><option value="">Tất cả</option>${team.map((m) => `<option value="${m.u}" ${m.u === who ? 'selected' : ''}>${esc(person(m.u).full)}</option>`).join('')}</select></div>${history(list, true)}`), 'Lịch sử bảo mật')
}
document.addEventListener('change', (e) => { if (e.target.dataset.filter !== undefined) { draft.who = e.target.value; render(); $('#who').focus() } })
actions.export = () => verify('Xuất lịch sử bảo mật. Số điện thoại và email trong file đều được che.', () => { note(user().id, S.session.o, 'Xuất lịch sử bảo mật', user().display); say('File đã sẵn sàng để tải. Việc xuất cũng được ghi vào lịch sử.'); save(); render() })
actions.help = () => { const others = S.members.filter((m) => m.o === S.session.o && m.u !== user().id)
  ask(others.length ? `<form><h2>Giúp người mất quyền đăng nhập</h2><div class="field"><label for="u">Nhân viên</label><select id="u" name="u">${others.map((m) => `<option value="${m.u}">${esc(person(m.u).full)}</option>`).join('')}</select></div>
  <fieldset><legend>Người này cần gì?</legend><label class="check"><input type="radio" name="kind" value="pw" checked><span>Quên mật khẩu<br><small>Mã được gửi thẳng đến email của họ. Bạn không thấy mã.</small></span></label><label class="check"><input type="radio" name="kind" value="mfa"><span>Mất điện thoại và mã khôi phục<br><small>Bạn chỉ xác nhận họ đang làm việc tại đây. Đội vận hành kiểm tra danh tính, cần ít nhất 24 giờ.</small></span></label></fieldset>
  <div class="row"><button class="primary">Gửi yêu cầu</button><button type="button" data-act="close">Hủy</button></div></form>` : '<div class="stack"><h2>Chưa có nhân viên nào khác</h2><p>Khi quán có thêm người, bạn giúp họ lấy lại quyền đăng nhập tại đây.</p><button data-act="close">Đóng</button></div>', (f) => {
    const p = person(f.u.value)
    if (f.kind.value === 'pw') { const h = id('H'), c = code(); (S.helped ??= {})[h] = { u: p.id, code: c, until: now() + 5 * MIN, tries: 5, at: now() }; mail(p.email, 'Mã lấy lại mật khẩu', `${esc(user().display)} đã yêu cầu giúp bạn. Mở trang đặt mật khẩu và nhập mã này trong 5 phút.`, { code: c, link: 'app.html#helped/' + h, go: 'Đặt mật khẩu mới' }); say(`Đã gửi mã đến email của ${esc(p.full)}.`) }
    else { S.recoveries.unshift({ id: id('R'), u: p.id, o: S.session.o, by: user().full, step: 0 }); say(`Đã gửi yêu cầu. Đội vận hành sẽ liên hệ ${esc(p.full)}.`) }
    note(user().id, S.session.o, `Yêu cầu khôi phục cho ${p.display}`, user().display); box.close(); save(); render() }) }
function objection(rid) {
  const r = S.recoveries.find((x) => x.id === rid)
  if (!r || r.stop || now() > r.open) return solo('Liên kết không còn dùng được', '<p>Yêu cầu đã kết thúc. Nếu bạn không nhận ra yêu cầu này, hãy báo quản trị viên của quán.</p><a class="btn" href="#">Về trang đăng nhập</a>')
  solo('Dừng yêu cầu đặt lại?', '<p>Có người yêu cầu đặt lại cách đăng nhập của bạn. Nếu không phải bạn, hãy dừng ngay. Mật khẩu và xác minh hai lớp hiện tại được giữ nguyên.</p><button class="primary" data-act="object" data-r="' + rid + '">Không phải tôi, dừng yêu cầu</button>')
}
/** Sau 24 giờ không ai phản đối, người dùng tự đặt lại cách đăng nhập (SRS-1a.13). */
function redo(rid) {
  const r = S.recoveries.find((x) => x.id === rid)
  if (!r || r.stop || r.used) return solo('Liên kết không còn dùng được', '<p>Yêu cầu đã dừng hoặc đã hoàn tất.</p><a class="btn" href="#">Về trang đăng nhập</a>')
  if (now() < r.open) return solo('Chưa đến thời gian đặt lại', `<p>Để bảo vệ tài khoản, bạn cần chờ đến <strong>${when(r.open)}</strong>. Hãy mở lại liên kết này sau đó.</p><a class="btn" href="#">Về trang đăng nhập</a>`)
  solo('Đặt lại cách đăng nhập', `<form class="stack" data-form="redo" novalidate><p>Bạn sẽ đăng nhập bằng tên <strong>${esc(person(r.u).username)}</strong>.</p>${field('pw', 'Mật khẩu mới', { type: 'password', auto: 'new-password', hint: passHint(false) })}<button class="primary">Lưu mật khẩu</button></form>`)
}
forms.redo = (f) => { const r = S.recoveries.find((x) => x.id === location.hash.split('/')[1]), p = person(r.u), bad = badPassword(f.pw.value, false); if (errors(f, bad ? { pw: bad } : {})) return; Object.assign(p, { password: f.pw.value, mfa: false, codes: [], fails: 0, until: 0 }); r.used = true; S.session = null; note(p.id, r.o, 'Đặt lại cách đăng nhập sau khi được hỗ trợ', p.display); say('Đã đặt lại. Hãy đăng nhập và thiết lập lại xác minh hai lớp.'); save(); location.hash = ''; render() }
actions.object = (b) => { S.recoveries.find((r) => r.id === b.dataset.r).stop = true; say('Đã dừng yêu cầu. Cách đăng nhập của bạn không thay đổi.'); save(); location.hash = ''; render() }

// ---------- Giới hạn phiên (SRS-1a.10)
function sessionCheck() {
  if (!user()) return false
  const [idle, total] = limits(), rest = Math.min(S.session.last + idle, S.session.start + total) - now()
  if (rest <= 0) { const u = user().username; S.session = null; draft = { user: u, to: location.hash }; say('Phiên làm việc đã hết. Hãy đăng nhập lại để tiếp tục.', 'wait'); save(); return false }
  if (rest <= 2 * MIN) setTimeout(() => ask(`<div class="stack"><h2>Phiên sắp hết</h2><p>Bạn sẽ bị đăng xuất sau ${Math.ceil(rest / MIN)} phút vì không thao tác.</p><div class="row"><button class="primary" data-act="stay">Ở lại</button><button data-act="logout2">Đăng xuất</button></div></div>`))
  else { S.session.last = now(); save() }
  return true
}
actions.stay = () => { S.session.last = now(); save(); box.close(); render() }
actions.logout2 = () => { box.close(); end('Đã đăng xuất.') }

function render() {
  const [page, arg] = location.hash.slice(1).split('/')
  if (page === 'invite') return activation(arg)
  if (page === 'object') return objection(arg)
  if (page === 'redo') return redo(arg)
  if (page === 'helped' && S.helped?.[arg]) { draft = { reset: S.helped[arg] }; location.hash = '#forgot'; return }
  const inside = sessionCheck()
  if (page === 'join') return join(arg)
  if (!inside) return page === 'forgot' ? forgot() : page === 'code' ? codeScreen() : login(draft.join)
  if (page === 'me') return account()
  if (page === 'setup') return mfaScreen(user().mfa ? 'Chuyển sang điện thoại mới' : 'Bật xác minh hai lớp', admin() && !user().mfa ? '<p>Vai trò quản trị bắt buộc có bước này trước khi dùng các chức năng quản trị.</p>' : '', 'setup')
  if (S.session.o && admin() && !user().mfa) { location.hash = '#setup'; return }
  if (page === 'security') return S.session.o && admin() ? security() : (say('Không tìm thấy nội dung này hoặc bạn không có quyền xem.', 'bad'), home())
  home()
}
