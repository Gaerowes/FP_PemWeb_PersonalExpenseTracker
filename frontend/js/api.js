
/* =========================================================================
   Personal Expense Tracker
   Centralized API configuration and service layer.

   Backend:
   - Go HTTP server
   - Session cookie authentication
   - CSRF protection
   - Standard API response envelope

   NOTE:
   - USE_MOCK controls CRUD resources.
   - Authentication always uses the real backend.
   - Never store passwords or session IDs in localStorage.
   ========================================================================= */


/* ---------- Configuration ---------- */

const ROOT = document.body.dataset.root || '';

const API_CONFIG = {
  BASE_URL: 'http://localhost:8080',

  // Keep mock enabled until all frontend pages are integrated.
  USE_MOCK: false,

  ENDPOINTS: {
    auth: '/api/auth',
    transactions: '/api/transactions',
    categories: '/api/categories',
    budgets: '/api/budgets',
    analytics: '/api/analytics',
    currency: '/api/currency'
  }
};


/* ---------- Mock storage ---------- */

const Store = {
  get(key, fallback = null) {
    try {
      const value = localStorage.getItem('pet_' + key);
      return value ? JSON.parse(value) : fallback;
    } catch {
      return fallback;
    }
  },

  set(key, value) {
    localStorage.setItem('pet_' + key, JSON.stringify(value));
  },

  clearData() {
    ['transactions', 'categories', 'budgets'].forEach(key => {
      localStorage.removeItem('pet_' + key);
    });
  }
};

const uid = () =>
  Date.now().toString(36) + Math.random().toString(36).slice(2, 6);


/* ---------- Authentication state ---------- */

let csrfToken = null;
let currentUser = null;
let authInitialized = false;


/* ---------- HTTP request ---------- */


async function request(path, options = {}) {
  const method = (options.method || 'GET').toUpperCase();
  const requestPath = path.split('?')[0];

  const authBootstrapPaths = [
    `${API_CONFIG.ENDPOINTS.auth}/me`,
    `${API_CONFIG.ENDPOINTS.auth}/login`,
    `${API_CONFIG.ENDPOINTS.auth}/register`
  ];

  // Avoid a circular wait while Auth.init() checks /auth/me.
  if (
    window.AppReady &&
    !authBootstrapPaths.includes(requestPath)
  ) {
    const ready = await window.AppReady;

    if (!ready) {
      const error = new Error('Authentication is required.');
      error.status = 401;
      throw error;
    }
  }

  const headers = new Headers(options.headers || {});

  if (options.body != null && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }

  const safeMethods = ['GET', 'HEAD', 'OPTIONS'];

  if (!safeMethods.includes(method) && csrfToken) {
    headers.set('X-CSRF-Token', csrfToken);
  }

  const { headers: ignoredHeaders, ...fetchOptions } = options;

  const response = await fetch(API_CONFIG.BASE_URL + path, {
    ...fetchOptions,
    method,
    headers,
    credentials: 'include'
  });

  let payload = null;

  if (response.status !== 204) {
    const responseText = await response.text();

    if (responseText) {
      try {
        payload = JSON.parse(responseText);
      } catch {
        payload = { message: responseText };
      }
    }
  }

  if (!response.ok) {
    const apiMessage = typeof payload?.error === 'string'
      ? payload.error
      : payload?.error?.message;

    const message =
      apiMessage ||
      payload?.message ||
      `Request failed (${response.status})`;

    const error = new Error(message);
    error.status = response.status;
    error.code = payload?.error?.code || null;

    throw error;
  }

  if (response.status === 204) {
    return null;
  }

  if (
    payload &&
    Object.prototype.hasOwnProperty.call(payload, 'data')
  ) {
    return payload.data;
  }

  return payload;
}



/* ---------- Mock seed data ---------- */

function seedCategories() {
  const income = [
    ['Salary', '#16a34a'],
    ['Freelance', '#22c55e'],
    ['Business', '#14b8a6'],
    ['Investment', '#06b6d4'],
    ['Other Income', '#84cc16']
  ];

  const expense = [
    ['Food & Drinks', '#f97316'],
    ['Transportation', '#3b82f6'],
    ['Shopping', '#ec4899'],
    ['Entertainment', '#8b5cf6'],
    ['Education', '#6366f1'],
    ['Healthcare', '#ef4444'],
    ['Bills & Utilities', '#eab308'],
    ['Other Expenses', '#64748b']
  ];

  return [
    ...income.map(([name, color]) => ({
      id: 'inc-' + name.toLowerCase().replace(/\W+/g, '-'),
      name,
      type: 'income',
      color
    })),

    ...expense.map(([name, color]) => ({
      id: 'exp-' + name.toLowerCase().replace(/\W+/g, '-'),
      name,
      type: 'expense',
      color
    }))
  ];
}


function seedTransactions() {
  const output = [];
  const now = new Date();

  const formatDate = (year, month, day) =>
    `${year}-${String(month + 1).padStart(2, '0')}-${String(day).padStart(2, '0')}`;

  for (let i = 5; i >= 0; i--) {
    const base = new Date(
      now.getFullYear(),
      now.getMonth() - i,
      1
    );

    const year = base.getFullYear();
    const month = base.getMonth();
    const maxDay = i === 0 ? now.getDate() : 28;

    const add = (day, type, categoryId, amount, description) => {
      if (day > maxDay) day = maxDay;

      output.push({
        id: uid() + output.length,
        type,
        categoryId,
        amount,
        date: formatDate(year, month, day),
        description
      });
    };

    const value = (i * 37) % 60;

    add(1, 'income', 'inc-salary', 4500, 'Monthly salary');

    if (i % 2 === 0) {
      add(12, 'income', 'inc-freelance', 600 + value, 'Freelance project');
    }

    add(3, 'expense', 'exp-bills-utilities', 900, 'Rent');
    add(5, 'expense', 'exp-bills-utilities', 85 + value / 3, 'Electricity & internet');
    add(4, 'expense', 'exp-food-drinks', 62 + value, 'Groceries');
    add(11, 'expense', 'exp-food-drinks', 48 + value / 2, 'Restaurant dinner');
    add(19, 'expense', 'exp-food-drinks', 70 + value, 'Groceries');
    add(7, 'expense', 'exp-transportation', 55 + value / 2, 'Fuel / ride-hailing');
    add(21, 'expense', 'exp-transportation', 40, 'Public transport pass');
    add(14, 'expense', 'exp-shopping', 90 + value * 2, 'Clothes & accessories');
    add(16, 'expense', 'exp-entertainment', 35 + value / 2, 'Movies & streaming');

    if (i % 3 === 0) {
      add(9, 'expense', 'exp-education', 120, 'Online course');
    }

    if (i % 2 === 1) {
      add(18, 'expense', 'exp-healthcare', 45 + value / 2, 'Pharmacy');
    }
  }

  return output.map(transaction => ({
    ...transaction,
    amount: Math.round(transaction.amount * 100) / 100
  }));
}


const seedBudgets = () => ({
  total: 2500,

  categories: {
    'exp-food-drinks': 450,
    'exp-transportation': 150,
    'exp-shopping': 250,
    'exp-entertainment': 100,
    'exp-bills-utilities': 1000
  }
});

/* ---------- Category display colors ---------- */

const CATEGORY_COLORS = [
  '#f97316',
  '#3b82f6',
  '#ec4899',
  '#8b5cf6',
  '#6366f1',
  '#ef4444',
  '#eab308',
  '#64748b',
  '#14b8a6',
  '#06b6d4'
];

function getCategoryColor(id) {
  const value = String(id);
  let hash = 0;

  for (let i = 0; i < value.length; i++) {
    hash = (hash * 31 + value.charCodeAt(i)) >>> 0;
  }

  return CATEGORY_COLORS[hash % CATEGORY_COLORS.length];
}

/* ---------- Generic CRUD resource ---------- */

function resource(name, seedFn, adapter = {}) {
  const path = API_CONFIG.ENDPOINTS[name];

  const {
    collectionKey,
    itemKey,
    normalize = item => item,
    serialize = item => item
  } = adapter;

  function load() {
    let data = Store.get(name);

    if (!data) {
      data = seedFn();
      Store.set(name, data);
    }

    return data;
  }

  return {
    async list() {
      if (API_CONFIG.USE_MOCK) {
        return load();
      }

      const result = await request(path);
      const items = result?.[collectionKey];

      return Array.isArray(items)
        ? items.map(normalize)
        : [];
    },

    async create(item) {
      if (!API_CONFIG.USE_MOCK) {
        const result = await request(path, {
          method: 'POST',
          body: JSON.stringify(serialize(item))
        });

        return normalize(result?.[itemKey] ?? result);
      }

      const record = {
        ...item,
        id: uid()
      };

      Store.set(name, [...load(), record]);

      return record;
    },

    async update(id, item) {
      if (!API_CONFIG.USE_MOCK) {
        const result = await request(`${path}/${id}`, {
          method: 'PUT',
          body: JSON.stringify(serialize(item))
        });

        return normalize(result?.[itemKey] ?? result);
      }

      const record = { ...item, id };

      Store.set(
        name,
        load().map(existing =>
          existing.id === id ? record : existing
        )
      );

      return record;
    },

    async remove(id) {
      if (!API_CONFIG.USE_MOCK) {
        return request(`${path}/${id}`, {
          method: 'DELETE'
        });
      }

      Store.set(
        name,
        load().filter(item => item.id !== id)
      );

      return null;
    }
  };
}


/* ---------- API services ---------- */

const Api = {

  /* ----- Transactions ----- */

  transactions: resource('transactions', seedTransactions, {
    collectionKey: 'transactions',
    itemKey: 'transaction',

    serialize: item => ({
      category_id: Number(item.category_id ?? item.categoryId),
      type: item.type,
      amount: item.amount,
      description: item.description ?? '',
      transaction_date: item.transaction_date ?? item.date
    }),

    normalize: item => ({
      ...item,
      id: String(item.id),
      categoryId: String(item.category_id),
      date: item.transaction_date,
      amount: Number(item.amount)
    })
  }),


  /* ----- Categories ----- */

  categories: resource('categories', seedCategories, {
    collectionKey: 'categories',
    itemKey: 'category',

    serialize: item => ({
      name: item.name,
      type: item.type
    }),

    normalize: item => ({
      ...item,
      id: String(item.id),
      color: item.color || getCategoryColor(item.id)
    })
  }),


  /* ----- Budgets ----- */

  budgets: (() => {

    function currentPeriod() {
      const now = new Date();

      return {
        month: now.getMonth() + 1,
        year: now.getFullYear()
      };
    }


    async function fetchBudgets(period = {}) {
      const defaults = currentPeriod();

      // Use current month/year when parameters are omitted.
      const month = period.month ?? defaults.month;
      const year = period.year ?? defaults.year;

      const params = new URLSearchParams({
        month: String(month),
        year: String(year)
      });

      return request(
        `${API_CONFIG.ENDPOINTS.budgets}?${params}`
      );
    }


    return {

      async list(period = {}) {
        if (!API_CONFIG.USE_MOCK) {
          return fetchBudgets(period);
        }

        const defaults = currentPeriod();

        const periodValue = {
          month: period.month ?? defaults.month,
          year: period.year ?? defaults.year
        };

        const stored =
          Store.get('budgets') || seedBudgets();

        const categories = await Api.categories.list();

        const budgets = Object.entries(
          stored.categories || {}
        ).map(([categoryId, amount]) => {
          const category = categories.find(
            item => String(item.id) === String(categoryId)
          );

          return {
            id: String(categoryId),
            category_id: String(categoryId),
            category_name: category?.name || 'Unknown',
            amount_limit: Number(amount),
            spent: 0,
            month: periodValue.month,
            year: periodValue.year
          };
        });

        const total = budgets.reduce(
          (sum, item) => sum + item.amount_limit,
          0
        );

        return {
          budgets,

          summary: {
            total_limit: total,
            total_spent: 0,
            total_remaining: total
          }
        };
      },


      // Compatibility with the current Budget UI.
      async get(period = {}) {
        if (API_CONFIG.USE_MOCK) {
          let stored = Store.get('budgets');

          if (!stored) {
            stored = seedBudgets();
            Store.set('budgets', stored);
          }

          return stored;
        }

        const result = await this.list(period);

        return {
          total: Number(result.summary?.total_limit || 0),

          categories: Object.fromEntries(
            (result.budgets || []).map(item => [
              String(item.category_id),
              Number(item.amount_limit)
            ])
          ),

          records: result.budgets || [],
          summary: result.summary
        };
      },


      async create(item) {
        if (API_CONFIG.USE_MOCK) {
          const stored =
            Store.get('budgets') || seedBudgets();

          stored.categories[String(item.category_id)] =
            Number(item.amount_limit);

          Store.set('budgets', stored);

          return item;
        }

        const result = await request(
          API_CONFIG.ENDPOINTS.budgets,
          {
            method: 'POST',
            body: JSON.stringify(item)
          }
        );

        return result?.budget ?? result;
      },


      async update(id, item) {
        if (API_CONFIG.USE_MOCK) {
          const stored =
            Store.get('budgets') || seedBudgets();

          stored.categories[String(item.category_id)] =
            Number(item.amount_limit);

          Store.set('budgets', stored);

          return item;
        }

        const result = await request(
          `${API_CONFIG.ENDPOINTS.budgets}/${id}`,
          {
            method: 'PUT',
            body: JSON.stringify(item)
          }
        );

        return result?.budget ?? result;
      },


      async remove(id) {
        if (API_CONFIG.USE_MOCK) {
          const stored =
            Store.get('budgets') || seedBudgets();

          delete stored.categories[String(id)];

          Store.set('budgets', stored);

          return null;
        }

        return request(
          `${API_CONFIG.ENDPOINTS.budgets}/${id}`,
          {
            method: 'DELETE'
          }
        );
      },


      // Compatibility with the existing UI:
      // save({ total, categories }).
      async save(budget) {
        if (API_CONFIG.USE_MOCK) {
          Store.set('budgets', budget);
          return budget;
        }

        const period = currentPeriod();
        const result = await this.list(period);

        const existing = new Map(
          (result.budgets || []).map(item => [
            String(item.category_id),
            item
          ])
        );

        const desired = budget.categories || {};

        // Update or delete existing records.
        for (const [categoryId, record] of existing) {
          const amount = Number(desired[categoryId] || 0);

          if (amount <= 0) {
            await this.remove(record.id);
          } else if (
            amount !== Number(record.amount_limit)
          ) {
            await this.update(record.id, {
              category_id: Number(categoryId),
              amount_limit: amount,
              month: period.month,
              year: period.year
            });
          }
        }

        // Create new records.
        for (const [categoryId, rawAmount] of Object.entries(desired)) {
          const amount = Number(rawAmount);

          if (
            amount > 0 &&
            !existing.has(String(categoryId))
          ) {
            await this.create({
              category_id: Number(categoryId),
              amount_limit: amount,
              month: period.month,
              year: period.year
            });
          }
        }

        return this.get(period);
      }
    };
  })(),


  /* ----- Analytics ----- */

  analytics: {

    async summary({ year, month }) {
      const params = new URLSearchParams({
        year: String(year),
        month: String(month)
      });

      return request(
        `${API_CONFIG.ENDPOINTS.analytics}/summary?${params}`
      );
    },


    async monthly({ year }) {
      const params = new URLSearchParams({
        year: String(year)
      });

      return request(
        `${API_CONFIG.ENDPOINTS.analytics}/monthly?${params}`
      );
    },


    async categories({ year, month, type }) {
      const params = new URLSearchParams({
        year: String(year),
        month: String(month)
      });

      if (type) {
        params.set('type', type);
      }

      return request(
        `${API_CONFIG.ENDPOINTS.analytics}/categories?${params}`
      );
    }
  },


  /* ----- Reports ----- */

  reports: {

    async get({ from, to }) {
      let transactions;
      let categories;

      if (API_CONFIG.USE_MOCK) {
        [transactions, categories] = await Promise.all([
          Api.transactions.list(),
          Api.categories.list()
        ]);

        transactions = transactions.filter(transaction =>
          (!from || transaction.date >= from) &&
          (!to || transaction.date <= to)
        );

      } else {
        const params = new URLSearchParams();

        if (from) params.set('start_date', from);
        if (to) params.set('end_date', to);

        const query = params.toString();

        const [result, categoryData] = await Promise.all([
          request(
            `${API_CONFIG.ENDPOINTS.transactions}${query ? `?${query}` : ''}`
          ),
          Api.categories.list()
        ]);

        categories = categoryData;

        transactions = (result?.transactions || []).map(item => ({
          ...item,
          id: String(item.id),
          categoryId: String(item.category_id),
          date: item.transaction_date,
          amount: Number(item.amount)
        }));
      }

      const totals = Calc.totals(transactions);

      const byCategory = Calc.byCategory(
        transactions,
        'expense'
      );

      const byMonth = Calc.byMonth(transactions);

      const palette = [
        '#f97316',
        '#3b82f6',
        '#ec4899',
        '#8b5cf6',
        '#6366f1',
        '#ef4444',
        '#eab308',
        '#64748b',
        '#14b8a6',
        '#06b6d4'
      ];

      const categoryColors = new Map(
        categories.map(category => [
          String(category.id),
          category.color || getCategoryColor(category.id)
        ])
      );

      const firstMonth = (
        from ||
        transactions.map(item => item.date).sort()[0] ||
        Util.today()
      ).slice(0, 7);

      const lastMonth = (
        to || Util.today()
      ).slice(0, 7);

      const months = Util.monthRange(
        firstMonth,
        lastMonth
      );

      return {
        ...totals,

        byCategory: Object.entries(byCategory)
          .map(([categoryId, amount]) => {
            const category = categories.find(
              item => String(item.id) === String(categoryId)
            );

            const transaction = transactions.find(
              item => String(item.categoryId) === String(categoryId)
            );

            return {
              categoryId,
              name:
                category?.name ||
                transaction?.category_name ||
                'Unknown',
              color:
                categoryColors.get(String(categoryId)) ||
                '#64748b',
              amount
            };
          })
          .sort((a, b) => b.amount - a.amount),

        monthly: months.map(month => ({
          month,
          income: (byMonth[month] || {}).income || 0,
          expense: (byMonth[month] || {}).expense || 0
        }))
      };
    }
  },


  /* ----- Currency Exchange ----- */

  currency: {

    async rate(base, quote) {
      const params = new URLSearchParams({
        base,
        quote
      });

      return request(
        `${API_CONFIG.ENDPOINTS.currency}/rate?${params}`
      );
    },


    async rates(base, quotes) {
      const params = new URLSearchParams({
        base,
        quotes: quotes.join(',')
      });

      return request(
        `${API_CONFIG.ENDPOINTS.currency}/rates?${params}`
      );
    },


    async currencies() {
      return request(
        `${API_CONFIG.ENDPOINTS.currency}/currencies`
      );
    },


    async convert({ amount, from, to }) {
      return request(
        `${API_CONFIG.ENDPOINTS.currency}/convert`,
        {
          method: 'POST',

          body: JSON.stringify({
            amount: String(amount),
            from,
            to
          })
        }
      );
    }
  }
};


/* ---------- Backend authentication ---------- */

function normalizeUser(user) {
  return {
    ...user,
    name: user.full_name || user.name || ''
  };
}


function setAuthState(payload) {
  if (!payload || !payload.user) {
    throw new Error('Invalid authentication response.');
  }

  currentUser = normalizeUser(payload.user);
  csrfToken = payload.csrf_token || null;
  authInitialized = true;

  return currentUser;
}


function clearAuthState() {
  currentUser = null;
  csrfToken = null;
  authInitialized = true;
}


const Auth = {

  current() {
    return currentUser;
  },


  async init() {
    if (authInitialized) {
      return currentUser;
    }

    try {
      const payload = await request(
        `${API_CONFIG.ENDPOINTS.auth}/me`
      );

      return setAuthState(payload);

    } catch (error) {
      if (error.status === 401) {
        clearAuthState();
        return null;
      }

      // Preserve the distinction between an invalid session
      // and a network/server/account-status error.
      throw error;
    }
  },


  async login(email, password) {
    const payload = await request(
      `${API_CONFIG.ENDPOINTS.auth}/login`,
      {
        method: 'POST',

        body: JSON.stringify({
          email,
          password
        })
      }
    );

    return setAuthState(payload);
  },


  async register(fullName, email, password) {
    const payload = await request(
      `${API_CONFIG.ENDPOINTS.auth}/register`,
      {
        method: 'POST',

        body: JSON.stringify({
          full_name: fullName,
          email,
          password
        })
      }
    );

    return payload?.user
      ? normalizeUser(payload.user)
      : payload;
  },


  async logout() {
    try {
      await request(
        `${API_CONFIG.ENDPOINTS.auth}/logout`,
        {
          method: 'POST'
        }
      );

    } finally {
      clearAuthState();
      location.href = ROOT + 'login.html';
    }
  }
};
