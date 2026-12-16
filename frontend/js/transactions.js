/* transactions.js – list, search, filter, add, edit, delete */
(async function () {
  let tx = [], cats = [], editingId = null;
  const dlg = Util.$('txDialog'), form = Util.$('txForm');
  const catName = id => (cats.find(c => c.id === id) || { name: 'Unknown' }).name;

  async function load() {
    [tx, cats] = await Promise.all([Api.transactions.list(), Api.categories.list()]);
    Util.$('fCategory').innerHTML = '<option value="">All categories</option>' + cats.map(c => `<option value="${c.id}">${Util.esc(c.name)}</option>`).join('');
    render();
  }

  function filtered() {
    const q = Util.$('fSearch').value.trim().toLowerCase(), type = Util.$('fType').value, cat = Util.$('fCategory').value,
          from = Util.$('fFrom').value, to = Util.$('fTo').value;
    return tx.filter(t => (!q || t.description.toLowerCase().includes(q) || catName(t.categoryId).toLowerCase().includes(q)) &&
      (!type || t.type === type) && (!cat || t.categoryId === cat) && (!from || t.date >= from) && (!to || t.date <= to))
      .sort((a, b) => b.date.localeCompare(a.date));
  }

  function render() {
    const list = filtered(), totals = Calc.totals(list);
    Util.$('resultInfo').textContent = `${list.length} transaction(s) · Income ${Util.money(totals.income)} · Expenses ${Util.money(totals.expense)}`;
    Util.$('txBody').innerHTML = list.length ? list.map(t => {
      const c = cats.find(x => x.id === t.categoryId) || { name: 'Unknown', color: '#94a3b8' };
      return `<tr><td>${Util.date(t.date)}</td><td>${Util.esc(t.description)}</td><td><span class="dot" style="background:${c.color}"></span>${Util.esc(c.name)}</td>
        <td>${Util.badge(t.type)}</td><td class="num amt-${t.type}">${t.type === 'income' ? '+' : '-'}${Util.money(t.amount)}</td>
        <td class="num"><button class="btn-icon edit" data-edit="${t.id}">Edit</button><button class="btn-icon del" data-del="${t.id}">Delete</button></td></tr>`;
    }).join('') : '<tr><td colspan="6" class="empty">No transactions match your filters.</td></tr>';
  }

  // Category options depend on the selected type
  function fillCategories(selected) {
    const type = form.type.value;
    form.categoryId.innerHTML = cats.filter(c => c.type === type).map(c => `<option value="${c.id}">${Util.esc(c.name)}</option>`).join('');
    if (selected) form.categoryId.value = selected;
  }

  function openForm(t, presetType) {
    editingId = t ? t.id : null; Form.clear(form);
    Util.$('dialogTitle').textContent = t ? 'Edit Transaction' : 'New Transaction';
    form.type.value = t ? t.type : (presetType || 'expense'); fillCategories(t && t.categoryId);
    form.amount.value = t ? t.amount : ''; form.date.value = t ? t.date : Util.today(); form.description.value = t ? t.description : '';
    dlg.showModal();
  }

  form.type.addEventListener('change', () => fillCategories());
  form.addEventListener('submit', async e => {
    e.preventDefault();
    const amount = parseFloat(form.amount.value), desc = form.description.value.trim();
    const ok = [Form.error(form.amount, amount > 0 ? '' : 'Enter an amount greater than 0.'),
                Form.error(form.categoryId, form.categoryId.value ? '' : 'Select a category.'),
                Form.error(form.date, form.date.value ? '' : 'Select a date.'),
                Form.error(form.description, desc ? '' : 'Description is required.')].every(Boolean);
    if (!ok) return;
    const data = { type: form.type.value, amount, categoryId: form.categoryId.value, date: form.date.value, description: desc };
    try {
      editingId ? await Api.transactions.update(editingId, data) : await Api.transactions.create(data);
      dlg.close(); Toast.show(editingId ? 'Transaction updated.' : 'Transaction added.'); await load();
    } catch (err) { Toast.show(err.message, 'error'); }
  });

  Util.$('txBody').addEventListener('click', async e => {
    const edit = e.target.closest('[data-edit]'), del = e.target.closest('[data-del]');
    if (edit) openForm(tx.find(t => t.id === edit.dataset.edit));
    if (del && confirm('Delete this transaction?')) {
      try { await Api.transactions.remove(del.dataset.del); Toast.show('Transaction deleted.'); await load(); } catch (err) { Toast.show(err.message, 'error'); }
    }
  });
  ['fSearch', 'fType', 'fCategory', 'fFrom', 'fTo'].forEach(id => Util.$(id).addEventListener('input', render));
  Util.$('clearBtn').addEventListener('click', () => { ['fSearch', 'fType', 'fCategory', 'fFrom', 'fTo'].forEach(id => Util.$(id).value = ''); render(); });
  Util.$('addBtn').addEventListener('click', () => openForm());
  dlg.querySelector('[data-close]').addEventListener('click', () => dlg.close());
  Form.dialogBackdrop(dlg);

  await load();
  // Quick actions from dashboard: transactions/transactions.html?add=income|expense
  const preset = new URLSearchParams(location.search).get('add');
  if (preset === 'income' || preset === 'expense') openForm(null, preset);
})();
