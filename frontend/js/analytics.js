/* analytics.js – analytics/reports with date range filters */
(function () {
  const fromEl = Util.$('from'), toEl = Util.$('to');
  const d = new Date();
  fromEl.value = Util.monthsBack(6)[0] + '-01'; toEl.value = Util.today();

  async function run() {
    if (fromEl.value && toEl.value && fromEl.value > toEl.value) return Toast.show('"From" date must be before "To" date.', 'error');
    let r;
    try { r = await Api.reports.get({ from: fromEl.value, to: toEl.value }); } catch (err) { return Toast.show(err.message, 'error'); }
    Util.$('rangeLabel').textContent = `${Util.date(fromEl.value)} – ${Util.date(toEl.value)}`;
    const rate = r.income ? (r.net / r.income * 100).toFixed(0) + '% of income saved' : '';
    const card = (cls, l, v, s) => `<div class="card stat ${cls}"><div class="label">${l}</div><div class="value">${Util.money(v)}</div><div class="sub">${s}</div></div>`;
    Util.$('summary').innerHTML = card('income', 'Total Income', r.income, 'In selected period') + card('expense', 'Total Expenses', r.expense, 'In selected period') + card(r.net < 0 ? 'expense' : '', 'Net Savings', r.net, rate);

    const labels = r.monthly.map(m => Util.monthLabel(m.month));
    Charts.render('chartIE', { type: 'bar', data: { labels, datasets: [
      { label: 'Income', data: r.monthly.map(m => m.income), backgroundColor: '#16a34a', borderRadius: 6 },
      { label: 'Expenses', data: r.monthly.map(m => m.expense), backgroundColor: '#dc2626', borderRadius: 6 }] } });
    Charts.render('chartCat', { type: 'doughnut', data: { labels: r.byCategory.map(c => c.name), datasets: [{ data: r.byCategory.map(c => c.amount), backgroundColor: r.byCategory.map(c => c.color) }] }, options: { plugins: { legend: { position: 'right' } } } });
    Charts.render('chartTrend', { type: 'line', data: { labels, datasets: [{ label: 'Spending', data: r.monthly.map(m => m.expense), borderColor: '#4f7cff', backgroundColor: 'rgba(79,124,255,.12)', fill: true, tension: .35 }] } });

    Util.$('catBody').innerHTML = r.byCategory.length ? r.byCategory.map(c => `<tr><td><span class="dot" style="background:${c.color}"></span>${Util.esc(c.name)}</td><td class="num">${Util.money(c.amount)}</td><td class="num">${(c.amount / r.expense * 100).toFixed(1)}%</td></tr>`).join('') : '<tr><td colspan="3" class="empty">No expenses in this period.</td></tr>';
    Util.$('monthBody').innerHTML = r.monthly.map(m => { const n = m.income - m.expense; return `<tr><td>${Util.monthLabel(m.month)}</td><td class="num amt-income">${Util.money(m.income)}</td><td class="num amt-expense">${Util.money(m.expense)}</td><td class="num ${n < 0 ? 'amt-expense' : 'amt-income'}">${Util.money(n)}</td></tr>`; }).join('');
  }

  Util.$('applyBtn').addEventListener('click', run);
  Util.$('preset').addEventListener('change', e => {
    const n = +e.target.value; if (!n) return;
    fromEl.value = Util.monthsBack(n)[0] + '-01'; toEl.value = Util.today(); run();
  });
  run();
})();
