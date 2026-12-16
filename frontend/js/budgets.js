/* budgets.js – total + per-category monthly budgets with progress bars */
(async function () {
  const [cats, tx, budget] = await Promise.all([Api.categories.list(), Api.transactions.list(), Api.budgets.get()]);
  const expCats = cats.filter(c => c.type === 'expense');
  const spent = Calc.byCategory(tx.filter(t => t.date.startsWith(Util.monthKey())));
  const totalSpent = Object.values(spent).reduce((a, b) => a + b, 0);
  Util.$('monthLabel').textContent = new Date().toLocaleDateString('en-US', { month: 'long', year: 'numeric' });

  // status: ok < 80%, warn 80-100%, over > 100%
  const status = pct => pct > 100 ? 'over' : pct >= 80 ? 'warn' : '';
  const setBar = (el, pct) => { el.className = 'progress ' + status(pct); el.firstElementChild.style.width = Math.min(pct, 100) + '%'; };

  function render() {
    const total = parseFloat(Util.$('totalBudget').value) || 0, alerts = [];
    const tp = total ? totalSpent / total * 100 : 0;
    Util.$('totalSpent').textContent = Util.money(totalSpent);
    setBar(Util.$('totalBar'), tp);
    Util.$('totalRemaining').textContent = total ? (total - totalSpent >= 0 ? `${Util.money(total - totalSpent)} remaining (${tp.toFixed(0)}% used)` : `Over budget by ${Util.money(totalSpent - total)}`) : 'No total budget set.';
    if (total && tp > 100) alerts.push(['over', `You have exceeded your total monthly budget by ${Util.money(totalSpent - total)}.`]);
    else if (total && tp >= 80) alerts.push(['warn', `You have used ${tp.toFixed(0)}% of your total monthly budget.`]);

    Util.$('catBudgets').innerHTML = expCats.map(c => {
      const limit = parseFloat((document.querySelector(`[data-limit="${c.id}"]`) || {}).value ?? budget.categories[c.id]) || 0, s = spent[c.id] || 0, pct = limit ? s / limit * 100 : 0;
      if (limit && pct > 100) alerts.push(['over', `${c.name}: over its limit by ${Util.money(s - limit)}.`]);
      else if (limit && pct >= 80) alerts.push(['warn', `${c.name}: ${pct.toFixed(0)}% of its limit used.`]);
      return `<div class="budget-row"><div class="top"><div><span class="dot" style="background:${c.color}"></span><strong>${Util.esc(c.name)}</strong>
        <span class="small muted"> ${Util.money(s)} spent${limit ? ' · ' + Util.money(limit - s) + ' left' : ''}</span></div>
        <input class="input" type="number" min="0" step="any" data-limit="${c.id}" value="${limit || 0}" aria-label="Limit for ${Util.esc(c.name)}"></div>
        <div class="progress ${status(pct)}"><span style="width:${Math.min(pct, 100)}%"></span></div></div>`;
    }).join('') || '<p class="empty">No expense categories.</p>';
    Util.$('alerts').innerHTML = alerts.map(([k, m]) => `<div class="alert ${k}">${k === 'over' ? '⚠️ ' : '🔔 '}${Util.esc(m)}</div>`).join('');
  }

  Util.$('totalBudget').value = budget.total || 0;
  Util.$('totalBudget').addEventListener('input', render);
  // Re-render on limit edits without losing focus: update only the bar of that row
  Util.$('catBudgets').addEventListener('change', render);

  Util.$('saveBtn').addEventListener('click', async () => {
    const total = parseFloat(Util.$('totalBudget').value);
    if (isNaN(total) || total < 0) return Toast.show('Enter a valid total budget.', 'error');
    const categories = {};
    for (const input of document.querySelectorAll('[data-limit]')) {
      const v = parseFloat(input.value);
      if (isNaN(v) || v < 0) return Toast.show('Limits must be 0 or more.', 'error');
      if (v > 0) categories[input.dataset.limit] = v;
    }
    try { await Api.budgets.save({ total, categories }); budget.total = total; budget.categories = categories; Toast.show('Budget saved.'); render(); }
    catch (err) { Toast.show(err.message, 'error'); }
  });
  render();
})();
