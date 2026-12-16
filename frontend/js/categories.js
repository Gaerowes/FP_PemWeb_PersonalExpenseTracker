/* categories.js – manage income & expense categories */
(async function () {
  let cats = [], tx = [], editingId = null;
  const dlg = Util.$('catDialog'), form = Util.$('catForm');

  async function load() { [cats, tx] = await Promise.all([Api.categories.list(), Api.transactions.list()]); render(); }

  function render() {
    ['income', 'expense'].forEach(type => {
      const list = cats.filter(c => c.type === type);
      Util.$(type + 'List').innerHTML = list.length ? list.map(c => {
        const used = tx.filter(t => t.categoryId === c.id).length;
        return `<div class="list-item"><span class="dot" style="background:${c.color}"></span>
          <div class="grow"><strong>${Util.esc(c.name)}</strong><div class="small muted">${used} transaction(s)</div></div>
          <button class="btn-icon edit" data-edit="${c.id}">Edit</button><button class="btn-icon del" data-del="${c.id}">Delete</button></div>`;
      }).join('') : '<p class="empty">No categories yet.</p>';
    });
  }

  function openForm(c) {
    editingId = c ? c.id : null; Form.clear(form);
    Util.$('dialogTitle').textContent = c ? 'Edit Category' : 'New Category';
    form.name.value = c ? c.name : ''; form.type.value = c ? c.type : 'expense'; form.color.value = c ? c.color : '#4f7cff';
    dlg.showModal();
  }

  form.addEventListener('submit', async e => {
    e.preventDefault();
    const name = form.name.value.trim(), type = form.type.value;
    const dup = cats.some(c => c.id !== editingId && c.type === type && c.name.toLowerCase() === name.toLowerCase());
    if (![Form.error(form.name, !name ? 'Name is required.' : dup ? 'This category already exists.' : '')].every(Boolean)) return;
    // Keep existing transactions consistent: a category with transactions cannot change type
    const old = cats.find(c => c.id === editingId);
    if (old && old.type !== type && tx.some(t => t.categoryId === old.id)) { Form.error(form.type, 'Cannot change type: category has transactions.'); return; }
    const data = { name, type, color: form.color.value };
    try {
      editingId ? await Api.categories.update(editingId, data) : await Api.categories.create(data);
      dlg.close(); Toast.show('Category saved.'); await load();
    } catch (err) { Toast.show(err.message, 'error'); }
  });

  document.addEventListener('click', async e => {
    const edit = e.target.closest('[data-edit]'), del = e.target.closest('[data-del]');
    if (edit) openForm(cats.find(c => c.id === edit.dataset.edit));
    if (del) {
      const c = cats.find(x => x.id === del.dataset.del);
      if (tx.some(t => t.categoryId === c.id)) return Toast.show('Cannot delete: this category is used by transactions.', 'error');
      if (!confirm(`Delete category "${c.name}"?`)) return;
      try { await Api.categories.remove(c.id); Toast.show('Category deleted.'); await load(); } catch (err) { Toast.show(err.message, 'error'); }
    }
  });
  Util.$('addBtn').addEventListener('click', () => openForm());
  dlg.querySelector('[data-close]').addEventListener('click', () => dlg.close());
  Form.dialogBackdrop(dlg);
  await load();
})();
