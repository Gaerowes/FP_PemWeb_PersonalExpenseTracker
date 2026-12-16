/* =====================================================================
   api.js – Centralized API configuration + service layer.
   TO CONNECT THE REAL BACKEND: set USE_MOCK to false and set BASE_URL.
   Every page talks ONLY to the `Api` object below, never to localStorage.
   ===================================================================== */
/* Path prefix to the frontend root: "" for root pages, "../" for pages inside sub-folders (set via <body data-root>) */
const ROOT = document.body.dataset.root || '';

const API_CONFIG = {
  BASE_URL: 'http://localhost:8080',   // <-- change to your backend URL
  USE_MOCK: true,                      // <-- false = use fetch() against the backend
  ENDPOINTS: {
    transactions: '/api/transactions',
    categories: '/api/categories',
    budgets: '/api/budgets',
    reports: '/api/reports'
  }
};

/* ---------- localStorage helper (mock persistence only) ---------- */
const Store = {
  get(key, fallback = null) {
    try { const v = localStorage.getItem('pet_' + key); return v ? JSON.parse(v) : fallback; }
    catch { return fallback; }
  },
  set(key, value) { localStorage.setItem('pet_' + key, JSON.stringify(value)); },
  clearData() { ['transactions', 'categories', 'budgets'].forEach(k => localStorage.removeItem('pet_' + k)); }
};

const uid = () => Date.now().toString(36) + Math.random().toString(36).slice(2, 6);

/* ---------- Real HTTP request (used when USE_MOCK = false) ---------- */
async function request(path, options = {}) {
  const session = Auth.current();
  const res = await fetch(API_CONFIG.BASE_URL + path, {
    headers: {
      'Content-Type': 'application/json',
      ...(session && session.token ? { Authorization: 'Bearer ' + session.token } : {})
    },
    ...options
  });
  if (!res.ok) throw new Error((await res.text()) || 'Request failed (' + res.status + ')');
  return res.status === 204 ? null : res.json();
}

/* ---------- Mock seed data ---------- */
function seedCategories() {
  const inc = [['Salary', '#16a34a'], ['Freelance', '#22c55e'], ['Business', '#14b8a6'], ['Investment', '#06b6d4'], ['Other Income', '#84cc16']];
  const exp = [['Food & Drinks', '#f97316'], ['Transportation', '#3b82f6'], ['Shopping', '#ec4899'], ['Entertainment', '#8b5cf6'],
    ['Education', '#6366f1'], ['Healthcare', '#ef4444'], ['Bills & Utilities', '#eab308'], ['Other Expenses', '#64748b']];
  return [...inc.map(([name, color]) => ({ id: 'inc-' + name.toLowerCase().replace(/\W+/g, '-'), name, type: 'income', color })),
          ...exp.map(([name, color]) => ({ id: 'exp-' + name.toLowerCase().replace(/\W+/g, '-'), name, type: 'expense', color }))];
}

function seedTransactions() {
  const out = [], now = new Date();
  const fmt = (y, m, d) => `${y}-${String(m + 1).padStart(2, '0')}-${String(d).padStart(2, '0')}`;
  for (let i = 5; i >= 0; i--) {
    const base = new Date(now.getFullYear(), now.getMonth() - i, 1);
    const y = base.getFullYear(), m = base.getMonth(), maxDay = i === 0 ? now.getDate() : 28;
    const add = (day, type, cat, amount, description) => {
      if (day > maxDay) day = maxDay;
      out.push({ id: uid() + out.length, type, categoryId: cat, amount, date: fmt(y, m, day), description });
    };
    const v = (i * 37) % 60;
    add(1, 'income', 'inc-salary', 4500, 'Monthly salary');
    if (i % 2 === 0) add(12, 'income', 'inc-freelance', 600 + v, 'Freelance project');
    add(3, 'expense', 'exp-bills-utilities', 900, 'Rent');
    add(5, 'expense', 'exp-bills-utilities', 85 + v / 3, 'Electricity & internet');
    add(4, 'expense', 'exp-food-drinks', 62 + v, 'Groceries');
    add(11, 'expense', 'exp-food-drinks', 48 + v / 2, 'Restaurant dinner');
    add(19, 'expense', 'exp-food-drinks', 70 + v, 'Groceries');
    add(7, 'expense', 'exp-transportation', 55 + v / 2, 'Fuel / ride-hailing');
    add(21, 'expense', 'exp-transportation', 40, 'Public transport pass');
    add(14, 'expense', 'exp-shopping', 90 + v * 2, 'Clothes & accessories');
    add(16, 'expense', 'exp-entertainment', 35 + v / 2, 'Movies & streaming');
    if (i % 3 === 0) add(9, 'expense', 'exp-education', 120, 'Online course');
    if (i % 2 === 1) add(18, 'expense', 'exp-healthcare', 45 + v / 2, 'Pharmacy');
  }
  return out.map(t => ({ ...t, amount: Math.round(t.amount * 100) / 100 }));
}

const seedBudgets = () => ({
  total: 2500,
  categories: { 'exp-food-drinks': 450, 'exp-transportation': 150, 'exp-shopping': 250, 'exp-entertainment': 100, 'exp-bills-utilities': 1000 }
});

/* ---------- Generic CRUD resource (mock or real) ---------- */
function resource(name, seedFn) {
  const path = API_CONFIG.ENDPOINTS[name];
  const load = () => { let d = Store.get(name); if (!d) { d = seedFn(); Store.set(name, d); } return d; };
  return {
    async list() { return API_CONFIG.USE_MOCK ? load() : request(path); },                         // GET    /api/{name}
    async create(item) {                                                                           // POST   /api/{name}
      if (!API_CONFIG.USE_MOCK) return request(path, { method: 'POST', body: JSON.stringify(item) });
      const rec = { ...item, id: uid() }; Store.set(name, [...load(), rec]); return rec;
    },
    async update(id, item) {                                                                       // PUT    /api/{name}/{id}
      if (!API_CONFIG.USE_MOCK) return request(`${path}/${id}`, { method: 'PUT', body: JSON.stringify(item) });
      const rec = { ...item, id }; Store.set(name, load().map(x => x.id === id ? rec : x)); return rec;
    },
    async remove(id) {                                                                             // DELETE /api/{name}/{id}
      if (!API_CONFIG.USE_MOCK) return request(`${path}/${id}`, { method: 'DELETE' });
      Store.set(name, load().filter(x => x.id !== id)); return null;
    }
  };
}

const Api = {
  transactions: resource('transactions', seedTransactions),
  categories: resource('categories', seedCategories),
  budgets: {
    async get() {                                                                                  // GET  /api/budgets
      if (!API_CONFIG.USE_MOCK) return request(API_CONFIG.ENDPOINTS.budgets);
      let b = Store.get('budgets'); if (!b) { b = seedBudgets(); Store.set('budgets', b); } return b;
    },
    async save(budget) {                                                                           // POST /api/budgets
      if (!API_CONFIG.USE_MOCK) return request(API_CONFIG.ENDPOINTS.budgets, { method: 'POST', body: JSON.stringify(budget) });
      Store.set('budgets', budget); return budget;
    }
  },
  reports: {
    /* GET /api/reports?from=YYYY-MM-DD&to=YYYY-MM-DD
       Expected response: { income, expense, net,
         byCategory:[{categoryId,name,color,amount}], monthly:[{month:'YYYY-MM',income,expense}] } */
    async get({ from, to }) {
      if (!API_CONFIG.USE_MOCK) return request(`${API_CONFIG.ENDPOINTS.reports}?from=${from}&to=${to}`);
      const [tx, cats] = await Promise.all([Api.transactions.list(), Api.categories.list()]);
      const list = tx.filter(t => (!from || t.date >= from) && (!to || t.date <= to));
      const totals = Calc.totals(list), by = Calc.byCategory(list, 'expense'), byM = Calc.byMonth(list);
      const months = Util.monthRange((from || list.map(t => t.date).sort()[0] || Util.today()).slice(0, 7), (to || Util.today()).slice(0, 7));
      return {
        ...totals,
        byCategory: Object.entries(by).map(([id, amount]) => {
          const c = cats.find(x => x.id === id) || { name: 'Unknown', color: '#94a3b8' };
          return { categoryId: id, name: c.name, color: c.color, amount };
        }).sort((a, b) => b.amount - a.amount),
        monthly: months.map(m => ({ month: m, income: (byM[m] || {}).income || 0, expense: (byM[m] || {}).expense || 0 }))
      };
    }
  }
};

/* ---------- Mock authentication (replace with POST /api/auth/login etc.) ---------- */
const Auth = {
  users() { return Store.get('users', [{ name: 'Demo User', email: 'demo@example.com', password: 'demo1234' }]); },
  current() {
    try { return JSON.parse(localStorage.getItem('pet_session') || sessionStorage.getItem('pet_session') || 'null'); }
    catch { return null; }
  },
  login(email, password, remember) {
    const u = this.users().find(x => x.email.toLowerCase() === email.toLowerCase() && x.password === password);
    if (!u) throw new Error('Invalid email or password.');
    const session = JSON.stringify({ name: u.name, email: u.email, token: 'mock-token' });
    (remember ? localStorage : sessionStorage).setItem('pet_session', session);
  },
  register(name, email, password) {
    const users = this.users();
    if (users.some(x => x.email.toLowerCase() === email.toLowerCase())) throw new Error('This email is already registered.');
    Store.set('users', [...users, { name, email, password }]);
  },
  logout() { localStorage.removeItem('pet_session'); sessionStorage.removeItem('pet_session'); location.href = ROOT + 'login.html'; }
};
