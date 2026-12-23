// Mockup: mọi thứ nằm trong trình duyệt, không có máy chủ, email hay passkey thật.
const $ = (q, root = document) => root.querySelector(q)
const esc = (v) => String(v ?? '').replace(/[&<>"']/g, (c) => `&#${c.charCodeAt(0)};`)
const MIN = 60e3, HOUR = 60 * MIN, DAY = 24 * HOUR
const KEY = 'fnb-1a'
const types = ['Cá nhân', 'Hộ kinh doanh', 'Công ty', 'Khác']
const platformRoles = ['Platform Admin', 'Hỗ trợ', 'Người duyệt']
const newCodes = () => Array.from({ length: 10 }, (_, i) => ({ c: `${String(4821 + i * 737).slice(0, 4)}-${String(1937 + i * 611).slice(0, 4)}`, used: false }))

function sample() {
  const t = Date.now()
  return {
    offset: 0, offline: false, n: 100,
    people: [
      { id: 'U1', username: 'lan.may', full: 'Trần Ngọc Lan', display: 'Lan', phone: '0900000001', email: 'lan@example.com', password: 'ba con meo uong tra', mfa: true, codes: newCodes(), fails: 0, until: 0, last: 'O1' },
      { id: 'U2', username: 'ha.nguyen', full: 'Nguyễn Thu Hà', display: 'Hà', phone: '0900000002', email: 'ha@example.com', password: 'sang nay troi mua to', mfa: false, codes: [], fails: 0, until: 0, last: 'O2', fresh: true },
      { id: 'U3', username: 'thu.latea', full: 'Phạm Minh Thư', display: 'Thư', phone: '0900000004', email: 'thu@example.com', password: 'mot tach tra buoi sang', mfa: true, codes: newCodes(), fails: 0, until: 0, last: 'O2' },
    ],
    orgs: [
      { id: 'O1', name: 'Mây Coffee', type: 2, brands: 1, branches: 2, owner: { name: 'Lê Hoàng Nam', phone: '0900000003', email: 'nam@example.com' } },
      { id: 'O2', name: 'Lá Tea', type: 1, brands: 1, branches: 1, owner: { name: 'Phạm Minh Thư', phone: '0900000004', email: 'thu@example.com' } },
    ],
    members: [{ u: 'U1', o: 'O1', role: 'Organization Admin' }, { u: 'U2', o: 'O1', role: 'Cashier' }, { u: 'U2', o: 'O2', role: 'Service Staff' }, { u: 'U3', o: 'O2', role: 'Organization Admin' }],
    invites: [], mails: [],
    staff: [
      { id: 'P1', username: 'mai.admin', name: 'Mai', roles: [0] },
      { id: 'P2', username: 'khoa.duyet', name: 'Khoa', roles: [2] },
      { id: 'P3', username: 'vy.hotro', name: 'Vy', roles: [1] },
    ],
    asks: [], recoveries: [],
    log: [{ at: t - 2 * HOUR, u: 'U1', o: 'O1', text: 'Đăng nhập thành công', by: 'Lan' }, { at: t - 26 * HOUR, u: 'U2', o: 'O1', text: 'Đăng nhập thất bại: sai mật khẩu', by: 'Hà' }],
    session: null, platform: null,
  }
}
let S
try { S = JSON.parse(localStorage.getItem(KEY)) || sample() } catch { S = sample() }
const save = () => localStorage.setItem(KEY, JSON.stringify(S))
const now = () => Date.now() + S.offset
const id = (p) => p + ++S.n
const when = (t) => new Date(t).toLocaleString('vi-VN', { hour: '2-digit', minute: '2-digit', day: '2-digit', month: '2-digit', year: 'numeric' })
const maskPhone = (v) => '******' + String(v).slice(-4)
const maskMail = (v) => v[0] + '***@' + v.split('@')[1]
const person = (u) => S.people.find((p) => p.id === u)
const org = (o) => S.orgs.find((x) => x.id === o)
const note = (u, o, text, by) => S.log.unshift({ at: now(), u, o, text, by })
const mail = (to, subject, body, extra = {}) => S.mails.unshift({ id: id('E'), at: now(), to, subject, body, ...extra })
const code = () => String(100000 + ((S.n++ * 7919) % 900000))

// ---------- Trường nhập
const field = (name, label, { type = 'text', value = '', hint = '', auto = 'off', mode = '', max = 100, cls = '' } = {}) => `
  <div class="field ${cls}"><label for="${name}">${label}</label>${hint ? `<small id="${name}-hint">${hint}</small>` : ''}
  ${type === 'password'
    ? `<div class="pw"><input id="${name}" name="${name}" type="password" autocomplete="${auto}" maxlength="128"><button type="button" data-act="reveal" aria-label="Hiện mật khẩu">Hiện</button></div>`
    : `<input id="${name}" name="${name}" type="${type}" value="${esc(value)}" autocomplete="${auto}" maxlength="${max}" ${mode ? `inputmode="${mode}"` : ''}>`}
  <p class="err" id="${name}-err" hidden></p></div>`
const codeField = (label = 'Mã 6 số', hint = '') => field('code', label, { mode: 'numeric', max: 9, auto: 'one-time-code', hint, cls: 'code' })
/** Hiện lỗi cạnh từng trường và giữ nguyên nội dung đã nhập (SRS-0.3.4, SRS-0.4). */
function errors(target, list) {
  const form = target instanceof HTMLFormElement ? target : target[0].form
  form.querySelectorAll('.err').forEach((e) => (e.hidden = true))
  form.querySelectorAll('[aria-invalid]').forEach((e) => { e.removeAttribute('aria-invalid'); e.removeAttribute('aria-describedby') })
  const names = Object.keys(list)
  names.forEach((n) => {
    const e = $(`#${n}-err`, form), i = form.elements[n]
    if (e) { e.textContent = list[n]; e.hidden = false }
    if (i?.setAttribute) { i.setAttribute('aria-invalid', 'true'); i.setAttribute('aria-describedby', n + '-err') }
  })
  if (names.length) form.elements[names[0]]?.focus?.()
  return names.length > 0
}
// Đang sửa thì bỏ lỗi cũ của ô đó.
document.addEventListener('input', (e) => { const x = $(`#${e.target.id || 'root'}-err`); if (x && !x.hidden) { x.hidden = true; e.target.removeAttribute('aria-invalid') } })
/** Dữ liệu mẫu, tách khỏi giao diện thật. */
const demo = (text) => `<aside class="demo"><strong>Chỉ có trong mockup</strong><br>${text}</aside>`
const roleName = { 'Organization Admin': 'Quản trị viên doanh nghiệp', Cashier: 'Thu ngân', 'Service Staff': 'Phục vụ' }
const okMail = (v) => /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(v)
const okPhone = (v) => /^(0|\+84)\d{9}$/.test(v.replace(/[\s.]/g, ''))
const okUser = (v) => /^[a-z][a-z0-9.]{3,29}$/.test(v)
const common = ['123456789012345', 'matkhaumatkhau1', '12345678', 'password']
const badPassword = (v, mfa) => v.length < (mfa ? 8 : 15) ? `Mật khẩu cần ít nhất ${mfa ? 8 : 15} ký tự. Bạn đã nhập ${v.length}.` : common.includes(v.toLowerCase()) ? 'Mật khẩu này quá phổ biến. Hãy chọn cách ghép từ khác.' : ''

// ---------- Hộp thoại
const box = document.createElement('dialog')
let onBox = null
function ask(html, submit) { box.innerHTML = html; onBox = submit; if (!box.open) box.showModal() }
box.addEventListener('close', () => { if (!box.open) { onBox = null; box.innerHTML = '' } }) // sự kiện đến muộn, hộp thoại kế tiếp có thể đã mở
/** Xác minh riêng cho một thao tác cụ thể (SRS-1a.9). */
function verify(what, done, passkey) {
  ask(`<form><h2>Xác minh để tiếp tục</h2><p>${what}</p>${passkey ? '<p class="muted">Trình duyệt sẽ yêu cầu passkey hoặc khóa bảo mật của bạn.</p>' : codeField('Mã trong ứng dụng xác thực')}
    <div class="row"><button class="primary">${passkey ? 'Dùng passkey' : 'Xác minh'}</button><button type="button" data-act="close">Để sau</button></div>${passkey ? '' : demo('Mã đúng: 123456')}</form>`,
  (f) => { if (!passkey && f.code.value !== '123456') return errors(f, { code: 'Mã không đúng. Hãy thử mã đang hiện trong ứng dụng.' }); box.close(); done() })
}

// ---------- Thanh mockup
const tools = () => `<div class="tools" role="region" aria-label="Chế độ mockup"><b>Mockup phần 1a<span>${when(now())}</span></b>
  <button data-act="mails">Hộp thư mẫu (${S.mails.length})</button><button data-act="time">Đổi thời gian</button>
  <button data-act="offline" aria-pressed="${S.offline}">${S.offline ? 'Có mạng lại' : 'Mất kết nối'}</button><button data-act="reset">Đặt lại</button>
  <a class="btn" href="${here === 'platform' ? 'app.html' : 'platform.html'}">${here === 'platform' ? 'Sang ứng dụng doanh nghiệp' : 'Sang Platform Admin'}</a></div>
  ${S.offline ? `<div class="off" role="alert">Mất kết nối. Dữ liệu được cập nhật lần cuối lúc ${when(now()).slice(0, 5)}. Chưa thể lưu.</div>` : ''}`
let flash = ''
const say = (text, kind = 'good') => (flash = `<p class="msg ${kind}" role="status">${text}</p>`)
const takeFlash = () => { const f = flash; flash = ''; return f }
const actions = {
  close: () => box.close(),
  reveal(b) { const i = b.previousElementSibling, show = i.type === 'password'; i.type = show ? 'text' : 'password'; b.textContent = show ? 'Ẩn' : 'Hiện'; b.setAttribute('aria-label', show ? 'Ẩn mật khẩu' : 'Hiện mật khẩu') },
  reset() { S = sample(); save(); location.hash = ''; render() },
  offline() { S.offline = !S.offline; save(); render() },
  time: () => ask(`<div class="stack"><h2>Đổi thời gian của mockup</h2><p class="muted">Dùng để xem thời gian chờ, hết phiên và hết hạn lời mời.</p><div class="row">${[['1 phút', MIN], ['13 phút', 13 * MIN], ['30 phút', 30 * MIN], ['24 giờ', DAY], ['7 ngày', 7 * DAY]].map(([t, v]) => `<button data-act="jump" data-v="${v}">Thêm ${t}</button>`).join('')}</div><button data-act="close">Đóng</button></div>`),
  jump(b) { S.offset += +b.dataset.v; save(); box.close(); render() },
  mails: () => ask(`<div class="stack"><h2>Hộp thư mẫu</h2><p class="muted">Các email hệ thống sẽ gửi. Không có email thật nào được gửi.</p>${S.mails.length ? `<ul class="list">${S.mails.map((m) => `<li><div class="tight"><strong>${esc(m.subject)}</strong><small>Đến ${esc(m.to)} · ${when(m.at)}</small><span>${m.body}</span>${m.code ? `<span class="key">${m.code}</span>` : ''}${m.link ? `<a href="${m.link}" data-act="follow">${esc(m.go)}</a>` : ''}${m.link2 ? `<a href="${m.link2}" data-act="follow">${esc(m.go2)}</a>` : ''}</div></li>`).join('')}</ul>` : '<p>Chưa có email nào.</p>'}<button data-act="close">Đóng</button></div>`),
  follow(a) { box.close(); if (a.getAttribute('href').startsWith(location.pathname.split('/').pop())) { location.hash = a.hash; render() } else location.href = a.href; return true },
  copy(b) { navigator.clipboard?.writeText(b.dataset.v).catch(() => {}); b.textContent = 'Đã sao chép' },
}
document.addEventListener('click', (e) => {
  const b = e.target.closest('[data-act]')
  if (!b) return
  if (b.type !== 'checkbox') e.preventDefault()
  actions[b.dataset.act]?.(b)
})
const forms = {}
document.addEventListener('submit', (e) => {
  e.preventDefault()
  if (S.offline) return
  const f = e.target
  const result = f.closest('dialog') ? onBox?.(f.elements, f) : forms[f.dataset.form]?.(f.elements, f)
  save()
  return result
})

let drawn = ''
function show(html, title) {
  drawn = location.hash
  const old = document.title
  document.title = title + ' · F&B PRO'
  $('#root').innerHTML = html
  if (S.offline) document.querySelectorAll('#root form button:not([type=button])').forEach((b) => (b.disabled = true))
  if (old !== document.title) { const h = $('#root h1'); if (h) { h.tabIndex = -1; h.focus({ preventScroll: true }) } scrollTo(0, 0) }
}
// Đã vẽ rồi thì không vẽ lại, để không mất nội dung vừa nhập.
addEventListener('hashchange', () => { if (location.hash !== drawn) render() })
addEventListener('DOMContentLoaded', () => { document.body.append(box); render() })
