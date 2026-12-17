/* budgets.js – total + per-category monthly budgets
   Currency integration:
   - Base currency: USD
   - Display currency: selected in Settings
   - Stored budget values remain in USD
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

  // Fetch exchange rate from the backend.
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

      console.log("Budgets currency rate loaded:", {
        base: BASE_CURRENCY,
        quote: displayCurrency,
        rate: exchangeRate,
        date: result.date
      });

    } catch (error) {

      console.error(
        "Budget currency initialization failed:",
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


  // ==========================================
  // CURRENCY CONVERSION
  // ==========================================

  // USD -> selected display currency.
  function convertFromBase(amount) {

    const value = Number(amount) || 0;

    return value * exchangeRate;
  }


  // Selected display currency -> USD.
  function convertToBase(amount) {

    const value = Number(amount);

    if (!Number.isFinite(value)) {
      return 0;
    }

    return Math.round(
      (value / exchangeRate + Number.EPSILON) * 100
    ) / 100;
  }


  // Format currency.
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


  // ==========================================
  // LOAD DATA
  // ==========================================

  const [cats, tx, budget] = await Promise.all([

    Api.categories.list(),

    Api.transactions.list(),

    Api.budgets.get()

  ]);


  const expCats = cats.filter(
    c => c.type === "expense"
  );


  // Calculate spending using stored USD amounts.
  const spent = Calc.byCategory(
    tx.filter(t =>
      t.date.startsWith(Util.monthKey())
    )
  );


  const totalSpent = Object.values(spent).reduce(
    (a, b) => a + b,
    0
  );


  Util.$("monthLabel").textContent =
    new Date().toLocaleDateString(
      "en-US",
      {
        month: "long",
        year: "numeric"
      }
    );


  // ==========================================
  // BUDGET STATUS
  // ==========================================

  const status = pct => {

    return pct > 100
      ? "over"
      : pct >= 80
        ? "warn"
        : "";

  };


  const setBar = (el, pct) => {

    el.className = "progress " + status(pct);

    el.firstElementChild.style.width =
      Math.min(pct, 100) + "%";

  };


  // ==========================================
  // RENDER BUDGETS
  // ==========================================

  function render() {

    const totalDisplay =
      parseFloat(Util.$("totalBudget").value) || 0;

    // Convert displayed budget back to its base currency
    // for calculations.
    const totalBase = convertToBase(totalDisplay);

    const totalPercentage = totalBase > 0
      ? (totalSpent / totalBase) * 100
      : 0;


    // Total spent.
    Util.$("totalSpent").textContent =
      formatMoney(totalSpent);


    // Total progress bar.
    setBar(
      Util.$("totalBar"),
      totalPercentage
    );


    // Remaining total budget.
    const remainingBase =
      totalBase - totalSpent;


    Util.$("totalRemaining").textContent =

      totalDisplay > 0

        ? remainingBase >= 0

          ? `${formatMoney(remainingBase)} remaining (${totalPercentage.toFixed(0)}% used)`

          : `Over budget by ${formatMoney(Math.abs(remainingBase))}`

        : "No total budget set.";


    // ==========================================
    // ALERTS
    // ==========================================

    const alerts = [];


    if (
      totalBase > 0 &&
      totalPercentage > 100
    ) {

      alerts.push([
        "over",
        `You have exceeded your total monthly budget by ${formatMoney(Math.abs(remainingBase))}.`
      ]);

    } else if (
      totalBase > 0 &&
      totalPercentage >= 80
    ) {

      alerts.push([
        "warn",
        `You have used ${totalPercentage.toFixed(0)}% of your total monthly budget.`
      ]);

    }


    // ==========================================
    // CATEGORY BUDGETS
    // ==========================================

    Util.$("catBudgets").innerHTML =

      expCats.map(c => {

        // Preserve the user's current input while rendering.
        const existingInput = document.querySelector(
          `[data-limit="${c.id}"]`
        );


        // Stored category limit is USD.
        const defaultDisplayLimit =
          convertFromBase(
            budget.categories[c.id] || 0
          );


        const limitDisplay = existingInput

          ? (parseFloat(existingInput.value) || 0)

          : defaultDisplayLimit;


        // Convert display input back to USD for comparison.
        const limitBase =
          convertToBase(limitDisplay);


        const s = spent[c.id] || 0;


        const pct = limitBase > 0

          ? (s / limitBase) * 100

          : 0;


        const remainingCategoryBase =
          limitBase - s;


        // Category alerts.
        if (
          limitBase > 0 &&
          pct > 100
        ) {

          alerts.push([
            "over",
            `${c.name}: over its limit by ${formatMoney(Math.abs(remainingCategoryBase))}.`
          ]);

        } else if (
          limitBase > 0 &&
          pct >= 80
        ) {

          alerts.push([
            "warn",
            `${c.name}: ${pct.toFixed(0)}% of its limit used.`
          ]);

        }


        // Category budget row.
        return `

          <div class="budget-row">

            <div class="top">

              <div>

                <span
                  class="dot"
                  style="background:${c.color}"
                ></span>

                <strong>
                  ${Util.esc(c.name)}
                </strong>

                <span class="small muted">

                  ${formatMoney(s)} spent

                  ${
                    limitBase > 0
                      ? " · " + formatMoney(remainingCategoryBase) + " left"
                      : ""
                  }

                </span>

              </div>


              <input

                class="input"

                type="number"

                min="0"

                step="any"

                data-limit="${c.id}"

                value="${limitDisplay || 0}"

                aria-label="Limit for ${Util.esc(c.name)}"

              >

            </div>


            <div class="progress ${status(pct)}">

              <span
                style="width:${Math.min(pct, 100)}%"
              ></span>

            </div>

          </div>

        `;

      }).join("") ||

      '<p class="empty">No expense categories.</p>';


    // ==========================================
    // RENDER ALERTS
    // ==========================================

    Util.$("alerts").innerHTML =

      alerts.map(([k, m]) => `

        <div class="alert ${k}">

          ${k === "over" ? "⚠️ " : "🔔 "}

          ${Util.esc(m)}

        </div>

      `).join("");

  }


  // ==========================================
  // INITIALIZE BUDGET INPUTS
  // ==========================================

  // Convert stored USD total into selected display currency.
  Util.$("totalBudget").value =
    convertFromBase(budget.total || 0);


  // Recalculate when total budget changes.
  Util.$("totalBudget").addEventListener(
    "input",
    render
  );


  // Recalculate when category limits change.
  Util.$("catBudgets").addEventListener(
    "change",
    render
  );


  // ==========================================
  // SAVE BUDGET
  // ==========================================

  Util.$("saveBtn").addEventListener(
    "click",
    async () => {

      const totalDisplay = parseFloat(
        Util.$("totalBudget").value
      );


      if (
        !Number.isFinite(totalDisplay) ||
        totalDisplay < 0
      ) {

        return Toast.show(
          "Enter a valid total budget.",
          "error"
        );

      }


      // Convert category limits back into USD.
      const categories = {};


      for (
        const input of document.querySelectorAll("[data-limit]")
      ) {

        const displayAmount = parseFloat(input.value);


        if (
          !Number.isFinite(displayAmount) ||
          displayAmount < 0
        ) {

          return Toast.show(
            "Limits must be 0 or more.",
            "error"
          );

        }


        if (displayAmount > 0) {

          categories[input.dataset.limit] =
            convertToBase(displayAmount);

        }

      }


      try {

        // Save category limits using the existing backend API.
        // The API calculates total_limit as the sum of category limits.
        const savedBudget = await Api.budgets.save({

          total: convertToBase(totalDisplay),

          categories

        });


        // Synchronize the frontend with the persisted backend values.
        budget.total = Number(
          savedBudget?.total ??
          Object.values(categories).reduce(
            (sum, value) => sum + value,
            0
          )
        );

        budget.categories =
          savedBudget?.categories || categories;


        // Reflect the actual total calculated by the backend.
        Util.$("totalBudget").value =
          convertFromBase(budget.total);


        Toast.show(
          "Category budgets saved successfully."
        );


        render();

      } catch (err) {

        console.error(
          "Failed to save budget:",
          err
        );

        Toast.show(
          err.message,
          "error"
        );

      }

    }
  );


  // ==========================================
  // INITIAL RENDER
  // ==========================================

  render();

})();