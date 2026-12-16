/* =====================================================================
   main.js – Shared utilities, calculations, sidebar/header and toasts.
   Loaded on every protected page after api.js.
   ===================================================================== */
const Util = {
  esc: s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c])),
  money(n) {
    const cur = Store.get('settings', { currency: 'USD' }).currency;
    return new Intl.NumberFormat(cur === 'IDR' ? 'id-ID' : 'en-US', { style: 'currency', currency: cur, maximumFractionDigits: cur === 'IDR' ? 0 : 2 }).format(n || 0);
  },
  today() { return new Date(Date.now() - new Date().getTimezoneOffset() * 60000).toISOString().slice(0, 10); },
  date(s) { return new Date(s + 'T00:00:00').toLocaleDateString('en-GB', { day: '2-digit', month: 'short', year: 'numeric' }); },
  monthKey(d = new Date()) { return d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0'); },
  monthLabel(k) { const [y, m] = k.split('-'); return new Date(y, m - 1, 1).toLocaleDateString('en-US', { month: 'short', year: '2-digit' }); },
  monthsBack(n) { const d = new Date(), r = []; for (let i = n - 1; i >= 0; i--) r.push(Util.monthKey(new Date(d.getFullYear(), d.getMonth() - i, 1))); return r; },
  monthRange(from, to) {
    const r = []; let [y, m] = from.split('-').map(Number); const [ty, tm] = to.split('-').map(Number);
    while ((y < ty || (y === ty && m <= tm)) && r.length < 240) { r.push(y + '-' + String(m).padStart(2, '0')); if (++m > 12) { m = 1; y++; } }
    return r;
  },
  badge: type => `<span class="badge ${type}">${type === 'income' ? 'Income' : 'Expense'}</span>`,
  $: id => document.getElementById(id)
};

const Calc = {
  totals(list) { let income = 0, expense = 0; list.forEach(t => t.type === 'income' ? income += +t.amount : expense += +t.amount); return { income, expense, net: income - expense }; },
  byCategory(list, type = 'expense') { const m = {}; list.filter(t => t.type === type).forEach(t => m[t.categoryId] = (m[t.categoryId] || 0) + +t.amount); return m; },
  byMonth(list) { const m = {}; list.forEach(t => { const k = t.date.slice(0, 7); m[k] = m[k] || { income: 0, expense: 0 }; m[k][t.type] += +t.amount; }); return m; }
};

/* Toast notifications */
const Toast = {
  show(msg, type = 'success') {
    const el = document.createElement('div'); el.className = 'toast ' + type; el.textContent = msg;
    Util.$('toasts').appendChild(el); setTimeout(() => el.remove(), 3200);
  }
};

/* Chart.js helper – replaces an existing chart on the same canvas */
const Charts = {
  instances: {},
  render(id, config) {
    if (this.instances[id]) this.instances[id].destroy();
    config.options = { responsive: true, maintainAspectRatio: false, ...(config.options || {}) };
    this.instances[id] = new Chart(Util.$(id), config);
  }
};

/* Simple field-validation helpers used by forms */
const Form = {
  error(input, msg) {
    const field = input.closest('.field'); field.classList.toggle('invalid', !!msg);
    const el = field.querySelector('.error'); if (el) el.textContent = msg || '';
    return !msg;
  },
  clear(form) { form.querySelectorAll('.field').forEach(f => { f.classList.remove('invalid'); const e = f.querySelector('.error'); if (e) e.textContent = ''; }); },
  dialogBackdrop(dlg) { dlg.addEventListener('click', e => { if (e.target === dlg) dlg.close(); }); }
};

/* ---------- Auth guard + shell (sidebar & header) ---------- */
(function initShell() {
  const body = document.body;
  if (body.hasAttribute('data-protected') && !Auth.current()) { location.replace(ROOT + 'login.html'); return; }
  const svg = p => `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" width="20" height="20">${p}</svg>`;
  const NAV = [
    ['dashboard', 'Dashboard', 'dashboard.html', '<rect x="3" y="3" width="7" height="9"/><rect x="14" y="3" width="7" height="5"/><rect x="14" y="12" width="7" height="9"/><rect x="3" y="16" width="7" height="5"/>'],
    ['transactions', 'Transactions', 'transactions/transactions.html', '<path d="M17 1l4 4-4 4"/><path d="M3 11V9a4 4 0 014-4h14"/><path d="M7 23l-4-4 4-4"/><path d="M21 13v2a4 4 0 01-4 4H3"/>'],
    ['categories', 'Categories', 'categories/categories.html', '<path d="M20.6 13.4l-7.2 7.2a2 2 0 01-2.8 0L2 12V2h10l8.6 8.6a2 2 0 010 2.8z"/><circle cx="7" cy="7" r="1.5"/>'],
    ['budgets', 'Budgets', 'budgets/budgets.html', '<path d="M21.2 15.9A10 10 0 118 2.8"/><path d="M22 12A10 10 0 0012 2v10z"/>'],
    ['analytics', 'Reports', 'analytics/analytics.html', '<path d="M18 20V10M12 20V4M6 20v-6"/>'],
    ['settings', 'Settings', 'settings/settings.html', '<path d="M4 21v-7M4 10V3M12 21v-9M12 8V3M20 21v-5M20 12V3M1 14h6M9 8h6M17 16h6"/>']
  ];
  const page = body.dataset.page, user = Auth.current() || { name: 'Guest' };
  const sidebar = Util.$('sidebar'), topbar = Util.$('topbar');
  if (sidebar) sidebar.innerHTML = `
    <div class="brand"><span class="brand-logo">PET</span>Expense Tracker</div>
    <nav class="nav" aria-label="Main navigation">
      ${NAV.map(([id, label, href, icon]) => `<a href="${ROOT}${href}" class="${id === page ? 'active' : ''}">${svg(icon)}${label}</a>`).join('')}
      <button class="logout" id="logoutBtn">${svg('<path d="M9 21H5a2 2 0 01-2-2V5a2 2 0 012-2h4M16 17l5-5-5-5M21 12H9"/>')}Logout</button>
    </nav>`;
  if (topbar) topbar.innerHTML = `
    <button class="menu-btn" id="menuBtn" aria-label="Open menu">${svg('<path d="M3 6h18M3 12h18M3 18h18"/>')}</button>
    <h1>${Util.esc(body.dataset.title || '')}</h1>
    <div class="user-chip"><span class="name">${Util.esc(user.name)}</span><div class="avatar">${Util.esc(user.name.charAt(0).toUpperCase())}</div></div>`;
  document.addEventListener('click', e => {
    if (e.target.closest('#logoutBtn')) Auth.logout();
    if (e.target.closest('#menuBtn')) body.classList.toggle('nav-open');
    if (e.target.id === 'overlay') body.classList.remove('nav-open');
  });
})();
