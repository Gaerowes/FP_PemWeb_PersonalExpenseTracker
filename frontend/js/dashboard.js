/* dashboard.js – summary cards, charts, recent transactions */
(async function () {
  const [tx, cats, budget] = await Promise.all([Api.transactions.list(), Api.categories.list(), Api.budgets.get()]);
  const catMap = Object.fromEntries(cats.map(c => [c.id, c]));
  const monthKey = Util.monthKey(), monthTx = tx.filter(t => t.date.startsWith(monthKey));
  const all = Calc.totals(tx), cur = Calc.totals(monthTx), remaining = (budget.total || 0) - cur.expense;

  // Summary cards
  const card = (cls, label, value, sub) => `<div class="card stat ${cls}"><div class="label">${label}</div><div class="value">${Util.money(value)}</div><div class="sub">${sub}</div></div>`;
  Util.$('summary').innerHTML =
    card('', 'Total Balance', all.net, 'All time') +
    card('income', 'Total Income', cur.income, 'This month') +
    card('expense', 'Total Expenses', cur.expense, 'This month') +
    card(remaining < 0 ? 'expense' : '', 'Remaining Budget', remaining, 'of ' + Util.money(budget.total) + ' budget');

  // Charts
  const months = Util.monthsBack(6), byMonth = Calc.byMonth(tx), labels = months.map(Util.monthLabel);
  Charts.render('chartIncomeExpense', { type: 'bar', data: { labels, datasets: [
    { label: 'Income', data: months.map(m => (byMonth[m] || {}).income || 0), backgroundColor: '#16a34a', borderRadius: 6 },
    { label: 'Expenses', data: months.map(m => (byMonth[m] || {}).expense || 0), backgroundColor: '#dc2626', borderRadius: 6 }] } });

  const byCat = Calc.byCategory(monthTx), ids = Object.keys(byCat);
  Charts.render('chartCategory', { type: 'doughnut', data: {
    labels: ids.map(i => (catMap[i] || { name: 'Unknown' }).name),
    datasets: [{ data: ids.map(i => byCat[i]), backgroundColor: ids.map(i => (catMap[i] || { color: '#94a3b8' }).color) }] },
    options: { plugins: { legend: { position: 'right' } } } });

  Charts.render('chartTrend', { type: 'line', data: { labels, datasets: [{ label: 'Spending', data: months.map(m => (byMonth[m] || {}).expense || 0),
    borderColor: '#4f7cff', backgroundColor: 'rgba(79,124,255,.12)', fill: true, tension: .35 }] } });

  // Recent transactions
  const recent = [...tx].sort((a, b) => b.date.localeCompare(a.date)).slice(0, 6);
  Util.$('recentBody').innerHTML = recent.length ? recent.map(t => {
    const c = catMap[t.categoryId] || { name: 'Unknown', color: '#94a3b8' };
    return `<tr><td>${Util.esc(t.description)}</td><td><span class="dot" style="background:${c.color}"></span>${Util.esc(c.name)}</td><td>${Util.date(t.date)}</td><td>${Util.badge(t.type)}</td>
      <td class="num amt-${t.type}">${t.type === 'income' ? '+' : '-'}${Util.money(t.amount)}</td></tr>`;
  }).join('') : '<tr><td colspan="5" class="empty">No transactions yet.</td></tr>';
})();
