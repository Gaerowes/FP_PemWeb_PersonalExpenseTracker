
/* =========================================================================
   main.js – Shared utilities, calculations, shell and authentication guard.
   ========================================================================= */

const Util = {
  esc: s => String(s ?? '').replace(/[&<>"']/g, c => ({
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#39;'
  }[c])),

  money(n) {
    const cur = Currency.displayCurrency ||
      Store.get('settings', { currency: 'USD' }).currency ||
      Currency.baseCurrency;

    return new Intl.NumberFormat(
      cur === 'IDR' ? 'id-ID' : 'en-US',
      {
        style: 'currency',
        currency: cur,
        maximumFractionDigits: cur === 'IDR' ? 0 : 2
      }
    ).format(Currency.convert(n));
  },

  today() {
    return new Date(
      Date.now() - new Date().getTimezoneOffset() * 60000
    ).toISOString().slice(0, 10);
  },

  date(s) {
    return new Date(s + 'T00:00:00').toLocaleDateString(
      'en-GB',
      { day: '2-digit', month: 'short', year: 'numeric' }
    );
  },

  monthKey(d = new Date()) {
    return d.getFullYear() + '-' +
      String(d.getMonth() + 1).padStart(2, '0');
  },

  monthLabel(k) {
    const [y, m] = k.split('-');
    return new Date(y, m - 1, 1).toLocaleDateString(
      'en-US',
      { month: 'short', year: '2-digit' }
    );
  },

  monthsBack(n) {
    const d = new Date();
    const result = [];

    for (let i = n - 1; i >= 0; i--) {
      result.push(
        Util.monthKey(
          new Date(d.getFullYear(), d.getMonth() - i, 1)
        )
      );
    }

    return result;
  },

  monthRange(from, to) {
    const result = [];

    let [year, month] = from.split('-').map(Number);
    const [targetYear, targetMonth] = to.split('-').map(Number);

    while (
      (year < targetYear ||
        (year === targetYear && month <= targetMonth)) &&
      result.length < 240
    ) {
      result.push(
        year + '-' + String(month).padStart(2, '0')
      );

      if (++month > 12) {
        month = 1;
        year++;
      }
    }

    return result;
  },

  badge(type) {
    const safeType = type === 'income' ? 'income' : 'expense';

    return `<span class="badge ${safeType}">${
      safeType === 'income' ? 'Income' : 'Expense'
    }</span>`;
  },

  $(id) {
    return document.getElementById(id);
  }
};

/* ---------- Currency Exchange ---------- */

const Currency = {
  baseCurrency: 'USD',
  displayCurrency: 'USD',
  exchangeRate: 1,
  rateDate: null,

  async init() {
    const settings = Store.get('settings', {
      currency: this.baseCurrency
    });

    const selected = String(
      settings?.currency || this.baseCurrency
    ).toUpperCase();

    this.displayCurrency = selected;
    this.exchangeRate = 1;
    this.rateDate = null;

    if (selected === this.baseCurrency) return;

    const result = await Api.currency.rate(
      this.baseCurrency,
      selected
    );

    const rate = Number(result?.rate);

    if (!Number.isFinite(rate) || rate <= 0) {
      throw new Error('Invalid exchange rate.');
    }

    this.exchangeRate = rate;
    this.rateDate = result.date || null;
  },

  convert(amount) {
    return (Number(amount) || 0) * this.exchangeRate;
  }
};


/* ---------- Calculations ---------- */

const Calc = {
  totals(list) {
    let income = 0;
    let expense = 0;

    list.forEach(transaction => {
      if (transaction.type === 'income') {
        income += Number(transaction.amount);
      } else {
        expense += Number(transaction.amount);
      }
    });

    return {
      income,
      expense,
      net: income - expense
    };
  },

  byCategory(list, type = 'expense') {
    const result = {};

    list
      .filter(transaction => transaction.type === type)
      .forEach(transaction => {
        const id = transaction.categoryId;

        result[id] =
          (result[id] || 0) + Number(transaction.amount);
      });

    return result;
  },

  byMonth(list) {
    const result = {};

    list.forEach(transaction => {
      const key = transaction.date.slice(0, 7);

      if (!result[key]) {
        result[key] = {
          income: 0,
          expense: 0
        };
      }

      result[key][transaction.type] +=
        Number(transaction.amount);
    });

    return result;
  }
};


/* ---------- Toast notifications ---------- */

const Toast = {
  show(message, type = 'success') {
    const container = Util.$('toasts');

    if (!container) {
      console.warn(message);
      return;
    }

    const element = document.createElement('div');

    element.className = 'toast ' + type;
    element.textContent = message;

    container.appendChild(element);

    setTimeout(() => element.remove(), 3200);
  }
};


/* ---------- Chart.js helper ---------- */

const Charts = {
  instances: {},

  render(id, config) {
    const canvas = Util.$(id);

    if (!canvas || typeof Chart === 'undefined') {
      console.error('Chart canvas or Chart.js is unavailable:', id);
      return;
    }

    if (this.instances[id]) {
      this.instances[id].destroy();
    }

    config.options = {
      responsive: true,
      maintainAspectRatio: false,
      ...(config.options || {})
    };

    this.instances[id] = new Chart(canvas, config);
  }
};


/* ---------- Form helpers ---------- */

const Form = {
  error(input, message) {
    const field = input.closest('.field');

    if (!field) return !message;

    field.classList.toggle('invalid', !!message);

    const element = field.querySelector('.error');

    if (element) {
      element.textContent = message || '';
    }

    return !message;
  },

  clear(form) {
    form.querySelectorAll('.field').forEach(field => {
      field.classList.remove('invalid');

      const error = field.querySelector('.error');

      if (error) error.textContent = '';
    });
  },

  dialogBackdrop(dialog) {
    dialog.addEventListener('click', event => {
      if (event.target === dialog) {
        dialog.close();
      }
    });
  }
};


/* ---------- Shared shell and authentication guard ---------- */

/*
 * All protected pages wait for this Promise.
 * API requests can also wait for it before accessing protected endpoints.
 */

window.AppReady = (async function initializeShell() {
  const body = document.body;

  let user = {
    name: 'Guest'
  };

  // Verify the backend session before showing protected pages.
  if (body.hasAttribute('data-protected')) {
    try {
      user = await Auth.init();
    } catch (error) {
      console.error('Authentication initialization failed:', error);

      const content = document.querySelector('.content');

      if (content) {
        const notice = document.createElement('div');

        notice.className = 'card';
        notice.textContent =
          'Unable to connect to the server. Please check that the backend is running and reload this page.';

        content.prepend(notice);
      }

      return false;
    }

    if (!user) {
      location.replace(ROOT + 'login.html');
      return false;
    }
  }

  const svg = paths => `
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      stroke-width="2"
      stroke-linecap="round"
      stroke-linejoin="round"
      width="20"
      height="20"
    >${paths}</svg>
  `;

  const navigation = [
    [
      'dashboard',
      'Dashboard',
      'dashboard.html',
      '<rect x="3" y="3" width="7" height="9"/><rect x="14" y="3" width="7" height="5"/><rect x="14" y="12" width="7" height="9"/><rect x="3" y="16" width="7" height="5"/>'
    ],
    [
      'transactions',
      'Transactions',
      'transactions/transactions.html',
      '<path d="M17 1l4 4-4 4"/><path d="M3 11V9a4 4 0 014-4h14"/><path d="M7 23l-4-4 4-4"/><path d="M21 13v2a4 4 0 01-4 4H3"/>'
    ],
    [
      'categories',
      'Categories',
      'categories/categories.html',
      '<path d="M20.6 13.4l-7.2 7.2a2 2 0 01-2.8 0L2 12V2h10l8.6 8.6a2 2 0 010 2.8z"/><circle cx="7" cy="7" r="1.5"/>'
    ],
    [
      'budgets',
      'Budgets',
      'budgets/budgets.html',
      '<path d="M21.2 15.9A10 10 0 118 2.8"/><path d="M22 12A10 10 0 0012 2v10z"/>'
    ],
    [
      'analytics',
      'Reports',
      'analytics/analytics.html',
      '<path d="M18 20V10M12 20V4M6 20v-6"/>'
    ],
    [
      'settings',
      'Settings',
      'settings/settings.html',
      '<path d="M4 21v-7M4 10V3M12 21v-9M12 8V3M20 21v-5M20 12V3M1 14h6M9 8h6M17 16h6"/>'
    ]
  ];
  // Show Admin navigation only to administrators.
  if (user?.role === 'admin') {
      navigation.push([
          'admin',
          'Admin',
          'admin.html',
          '<path d="M12 22s8-4 8-11V5l-8-3-8 3v6c0 7 8 11 8 11z"/><path d="M9 12l2 2 4-4"/>'
      ]);
  }

  const page = body.dataset.page;
  const sidebar = Util.$('sidebar');
  const topbar = Util.$('topbar');

  if (sidebar) {
    sidebar.innerHTML = `
      <div class="brand">
        <span class="brand-logo">PET</span>
        Expense Tracker
      </div>

      <nav class="nav" aria-label="Main navigation">
        ${navigation.map(([id, label, href, icon]) => `
          <a
            href="${ROOT}${href}"
            class="${id === page ? 'active' : ''}"
          >
            ${svg(icon)}
            ${label}
          </a>
        `).join('')}

        <button class="logout" id="logoutBtn">
          ${svg('<path d="M9 21H5a2 2 0 01-2-2V5a2 2 0 012-2h4M16 17l5-5-5-5M21 12H9"/>')}
          Logout
        </button>
      </nav>
    `;
  }

  if (topbar) {
    const name = user?.name || 'Guest';

    topbar.innerHTML = `
      <button
        class="menu-btn"
        id="menuBtn"
        aria-label="Open menu"
      >
        ${svg('<path d="M3 6h18M3 12h18M3 18h18"/>')}
      </button>

      <h1>${Util.esc(body.dataset.title || '')}</h1>

      <div class="user-chip">
        <span class="name">${Util.esc(name)}</span>
        <div class="avatar">
          ${Util.esc(name.charAt(0).toUpperCase())}
        </div>
      </div>
    `;
  }

  document.addEventListener('click', event => {
    if (event.target.closest('#logoutBtn')) {
      Auth.logout().catch(error => {
        console.error('Logout failed:', error);
        Toast.show('Unable to log out.', 'error');
      });
    }

    if (event.target.closest('#menuBtn')) {
      body.classList.toggle('nav-open');
    }

    if (event.target.id === 'overlay') {
      body.classList.remove('nav-open');
    }
  });

  return true;
})();

window.CurrencyReady = (async function () {
  const ready = await window.AppReady;

  if (!ready) return false;

  try {
    await Currency.init();
    return true;
  } catch (error) {
    const requestedCurrency = Currency.displayCurrency;

    console.error('Currency initialization failed:', error);

    // Fallback to USD when exchange rate cannot be retrieved.
    Currency.displayCurrency = Currency.baseCurrency;
    Currency.exchangeRate = 1;

    Toast.show(
      `Exchange rate for ${requestedCurrency} is unavailable. Showing USD.`,
      'error'
    );

    return false;
  }
})();
