/* settings.js – profile, currency, demo-data tools */
(function () {
  const user = Auth.current() || {};
  Util.$('pName').value = user.name || ''; Util.$('pEmail').value = user.email || '';
  Util.$('currency').value = Store.get('settings', { currency: 'USD' }).currency;
  Util.$('saveSettings').addEventListener('click', () => { Store.set('settings', { currency: Util.$('currency').value }); Toast.show('Preferences saved.'); });
  Util.$('resetBtn').addEventListener('click', () => { if (confirm('Reset all transactions, categories and budgets to demo data?')) { Store.clearData(); Toast.show('Demo data restored.'); } });
  Util.$('exportBtn').addEventListener('click', async () => {
    const data = { transactions: await Api.transactions.list(), categories: await Api.categories.list(), budgets: await Api.budgets.get() };
    const a = document.createElement('a'); a.href = URL.createObjectURL(new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' }));
    a.download = 'expense-tracker-export.json'; a.click(); URL.revokeObjectURL(a.href);
  });
})();
