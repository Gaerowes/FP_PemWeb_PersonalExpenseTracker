/* transactions.js – list, search, filter, add, edit, delete
   Currency integration:
   - Database/base currency: USD
   - Display/input currency: selected in Settings
*/

(async function () {

  // ==========================================
  // CURRENCY CONFIGURATION
  // ==========================================

  const BASE_CURRENCY = "USD";

  const settings = Store.get("settings", {
    currency: BASE_CURRENCY
  });

  let displayCurrency = String(
    settings?.currency || BASE_CURRENCY
  ).trim().toUpperCase();

  let exchangeRate = 1;

  const localeByCurrency = {
    USD: "en-US",
    IDR: "id-ID",
    EUR: "de-DE",
    GBP: "en-GB"
  };

  // Retrieve exchange rate from the backend.
  if (displayCurrency !== BASE_CURRENCY) {
    try {
      const result = await Api.currency.rate(
        BASE_CURRENCY,
        displayCurrency
      );

      exchangeRate = Number(result?.rate);

      if (
        !Number.isFinite(exchangeRate) ||
        exchangeRate <= 0
      ) {
        throw new Error("Invalid exchange rate.");
      }

      console.log("Transactions currency rate loaded:", {
        base: BASE_CURRENCY,
        quote: displayCurrency,
        rate: exchangeRate,
        date: result.date
      });

    } catch (error) {
      console.error(
        "Transactions currency initialization failed:",
        error
      );

      displayCurrency = BASE_CURRENCY;
      exchangeRate = 1;

      Toast.show(
        "Exchange rate unavailable. Showing USD.",
        "error"
      );
    }
  }

  // Stored USD -> selected display currency.
  function convertFromBase(amount) {
    const value = Number(amount) || 0;
    return value * exchangeRate;
  }

  // Selected display currency -> stored USD.
  function convertToBase(amount) {
    const value = Number(amount);

    if (!Number.isFinite(value)) {
      return 0;
    }

    // Database amount uses DECIMAL(15,2).
    return Math.round(
      (value / exchangeRate + Number.EPSILON) * 100
    ) / 100;
  }

  // Currency formatter.
  function formatMoney(amount) {
    return new Intl.NumberFormat(
      localeByCurrency[displayCurrency] || "en-US",
      {
        style: "currency",
        currency: displayCurrency,
        maximumFractionDigits:
          displayCurrency === "IDR" ? 0 : 2
      }
    ).format(convertFromBase(amount));
  }

  // Format amount for the HTML number input.
  function formatInput(amount) {
    const value = convertFromBase(amount);

    if (!Number.isFinite(value)) {
      return "";
    }

    return displayCurrency === "IDR"
      ? String(Math.round(value))
      : String(Number(value.toFixed(2)));
  }

  // Update the amount label to reflect selected currency.
  const amountLabel = document.querySelector(
    'label[for="amount"]'
  );

  if (amountLabel) {
    amountLabel.textContent =
      `Amount (${displayCurrency})`;
  }


  // ==========================================
  // TRANSACTION STATE
  // ==========================================

  let tx = [];
  let cats = [];
  let editingId = null;

  const dlg = Util.$("txDialog");
  const form = Util.$("txForm");

  const catName = id =>
    (
      cats.find(c => String(c.id) === String(id)) ||
      { name: "Unknown" }
    ).name;


  // ==========================================
  // LOAD TRANSACTIONS
  // ==========================================

  async function load() {

    [tx, cats] = await Promise.all([
      Api.transactions.list(),
      Api.categories.list()
    ]);

    Util.$("fCategory").innerHTML =
      '<option value="">All categories</option>' +

      cats.map(c => `
        <option value="${c.id}">
          ${Util.esc(c.name)}
        </option>
      `).join("");

    render();
  }


  // ==========================================
  // FILTER TRANSACTIONS
  // ==========================================

  function filtered() {

    const q = Util.$("fSearch")
      .value.trim().toLowerCase();

    const type = Util.$("fType").value;
    const cat = Util.$("fCategory").value;
    const from = Util.$("fFrom").value;
    const to = Util.$("fTo").value;

    return tx
      .filter(t =>
        (
          !q ||
          String(t.description || "")
            .toLowerCase()
            .includes(q) ||
          catName(t.categoryId)
            .toLowerCase()
            .includes(q)
        ) &&
        (!type || t.type === type) &&
        (!cat || String(t.categoryId) === cat) &&
        (!from || t.date >= from) &&
        (!to || t.date <= to)
      )
      .sort((a, b) =>
        b.date.localeCompare(a.date)
      );
  }


  // ==========================================
  // RENDER TRANSACTION LIST
  // ==========================================

  function render() {

    const list = filtered();
    const totals = Calc.totals(list);

    Util.$("resultInfo").textContent =
      `${list.length} transaction(s) · ` +
      `Income ${formatMoney(totals.income)} · ` +
      `Expenses ${formatMoney(totals.expense)}`;

    Util.$("txBody").innerHTML = list.length

      ? list.map(t => {

          const c = cats.find(
            x => String(x.id) === String(t.categoryId)
          ) || {
            name: "Unknown",
            color: "#94a3b8"
          };

          return `
            <tr>

              <td>
                ${Util.date(t.date)}
              </td>

              <td>
                ${Util.esc(t.description)}
              </td>

              <td>
                <span
                  class="dot"
                  style="background:${c.color}"
                ></span>
                ${Util.esc(c.name)}
              </td>

              <td>
                ${Util.badge(t.type)}
              </td>

              <td class="num amt-${t.type}">
                ${t.type === "income" ? "+" : "-"}${formatMoney(t.amount)}
              </td>

              <td class="num">
                <button
                  class="btn-icon edit"
                  data-edit="${t.id}"
                >
                  Edit
                </button>

                <button
                  class="btn-icon del"
                  data-del="${t.id}"
                >
                  Delete
                </button>
              </td>

            </tr>
          `;

        }).join("")

      : `
        <tr>
          <td colspan="6" class="empty">
            No transactions match your filters.
          </td>
        </tr>
      `;
  }


  // ==========================================
  // CATEGORY OPTIONS
  // ==========================================

  function fillCategories(selected) {

    const type = form.type.value;

    form.categoryId.innerHTML = cats
      .filter(c => c.type === type)
      .map(c => `
        <option value="${c.id}">
          ${Util.esc(c.name)}
        </option>
      `)
      .join("");

    if (selected) {
      form.categoryId.value = selected;
    }
  }


  // ==========================================
  // OPEN TRANSACTION FORM
  // ==========================================

  function openForm(t, presetType) {

    editingId = t ? t.id : null;

    Form.clear(form);

    Util.$("dialogTitle").textContent =
      t ? "Edit Transaction" : "New Transaction";

    form.type.value = t
      ? t.type
      : (presetType || "expense");

    fillCategories(t && t.categoryId);

    // Existing USD amount -> selected display currency.
    form.amount.value = t
      ? formatInput(t.amount)
      : "";

    form.date.value = t
      ? t.date
      : Util.today();

    form.description.value = t
      ? t.description
      : "";

    dlg.showModal();
  }


  // ==========================================
  // TRANSACTION TYPE CHANGE
  // ==========================================

  form.type.addEventListener("change", () => {
    fillCategories();
  });


  // ==========================================
  // CREATE / UPDATE TRANSACTION
  // ==========================================

  form.addEventListener("submit", async e => {

    e.preventDefault();

    const enteredAmount = parseFloat(
      form.amount.value
    );

    const desc = form.description.value.trim();

    const ok = [

      Form.error(
        form.amount,
        Number.isFinite(enteredAmount) &&
        enteredAmount > 0
          ? ""
          : "Enter an amount greater than 0."
      ),

      Form.error(
        form.categoryId,
        form.categoryId.value
          ? ""
          : "Select a category."
      ),

      Form.error(
        form.date,
        form.date.value
          ? ""
          : "Select a date."
      ),

      Form.error(
        form.description,
        desc
          ? ""
          : "Description is required."
      )

    ].every(Boolean);

    if (!ok) return;


    // Important:
    // Convert input currency back to USD before saving.
    const amountInUSD = convertToBase(
      enteredAmount
    );

    const data = {
      type: form.type.value,
      amount: amountInUSD,
      categoryId: form.categoryId.value,
      date: form.date.value,
      description: desc
    };

    try {

      if (editingId) {

        await Api.transactions.update(
          editingId,
          data
        );

      } else {

        await Api.transactions.create(data);

      }

      dlg.close();

      Toast.show(
        editingId
          ? "Transaction updated."
          : "Transaction added."
      );

      await load();

    } catch (err) {

      console.error(
        "Transaction save failed:",
        err
      );

      Toast.show(err.message, "error");

    }

  });


  // ==========================================
  // EDIT / DELETE TRANSACTION
  // ==========================================

  Util.$("txBody").addEventListener(
    "click",
    async e => {

      const edit = e.target.closest("[data-edit]");
      const del = e.target.closest("[data-del]");

      if (edit) {

        const transaction = tx.find(
          t => String(t.id) === String(edit.dataset.edit)
        );

        if (transaction) {
          openForm(transaction);
        }

      }

      if (del && confirm("Delete this transaction?")) {

        try {

          await Api.transactions.remove(
            del.dataset.del
          );

          Toast.show("Transaction deleted.");

          await load();

        } catch (err) {

          Toast.show(err.message, "error");

        }

      }

    }
  );


  // ==========================================
  // FILTER EVENT LISTENERS
  // ==========================================

  [
    "fSearch",
    "fType",
    "fCategory",
    "fFrom",
    "fTo"
  ].forEach(id => {

    Util.$(id).addEventListener(
      "input",
      render
    );

  });


  // Clear filters.
  Util.$("clearBtn").addEventListener("click", () => {

    [
      "fSearch",
      "fType",
      "fCategory",
      "fFrom",
      "fTo"
    ].forEach(id => {

      Util.$(id).value = "";

    });

    render();

  });


  // Open new transaction form.
  Util.$("addBtn").addEventListener(
    "click",
    () => openForm()
  );


  // Close dialog.
  dlg.querySelector("[data-close]")
    .addEventListener("click", () => {
      dlg.close();
    });

  Form.dialogBackdrop(dlg);


  // ==========================================
  // INITIALIZE
  // ==========================================

  await load();

  // Dashboard quick actions:
  // ?add=income or ?add=expense

  const preset = new URLSearchParams(
    location.search
  ).get("add");

  if (
    preset === "income" ||
    preset === "expense"
  ) {
    openForm(null, preset);
  }

})();