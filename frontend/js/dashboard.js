/* dashboard.js – summary cards, charts, recent transactions with currency conversion */
(async function () {
  // Base currency used by the application.
  const BASE_CURRENCY = "USD";

  // Read the currency selected in Settings.
  const settings = Store.get("settings", {
    currency: BASE_CURRENCY
  });

  let displayCurrency = String(
    settings?.currency || BASE_CURRENCY
  ).trim().toUpperCase();

  let exchangeRate = 1;

  // Fetch exchange rate when the selected currency is not USD.
  if (displayCurrency !== BASE_CURRENCY) {
    try {
      const rateResult = await Api.currency.rate(
        BASE_CURRENCY,
        displayCurrency
      );

      exchangeRate = Number(rateResult?.rate);

      if (!Number.isFinite(exchangeRate) || exchangeRate <= 0) {
        throw new Error("Invalid exchange rate received.");
      }

      console.log("Currency exchange rate loaded:", {
        base: BASE_CURRENCY,
        quote: displayCurrency,
        rate: exchangeRate,
        date: rateResult.date
      });

    } catch (error) {
      console.error("Currency conversion failed:", error);

      displayCurrency = BASE_CURRENCY;
      exchangeRate = 1;

      Toast.show(
        "Exchange rate unavailable. Showing USD.",
        "error"
      );
    }
  }

  // Supported locales.
  const localeByCurrency = {
    IDR: "id-ID",
    USD: "en-US",
    EUR: "de-DE",
    GBP: "en-GB"
  };

  // Convert stored USD amount into selected display currency.
  function convertAmount(amount) {
    const value = Number(amount);

    return (
      Number.isFinite(value) ? value : 0
    ) * exchangeRate;
  }

  // Format converted amounts.
  function formatMoney(amount) {
    return new Intl.NumberFormat(
      localeByCurrency[displayCurrency] || "en-US",
      {
        style: "currency",
        currency: displayCurrency,
        maximumFractionDigits:
          displayCurrency === "IDR" ? 0 : 2
      }
    ).format(convertAmount(amount));
  }

  // Fetch dashboard data.
  const [tx, cats, budget] = await Promise.all([
    Api.transactions.list(),
    Api.categories.list(),
    Api.budgets.get()
  ]);

  const catMap = Object.fromEntries(
    cats.map(c => [c.id, c])
  );

  const monthKey = Util.monthKey();

  const monthTx = tx.filter(t =>
    t.date.startsWith(monthKey)
  );

  // Calculate totals using the original stored values.
  const all = Calc.totals(tx);
  const cur = Calc.totals(monthTx);

  const remaining =
    (budget.total || 0) - cur.expense;

  // ==========================================
  // SUMMARY CARDS
  // ==========================================

  const card = (cls, label, value, sub) => `
    <div class="card stat ${cls}">
      <div class="label">${label}</div>
      <div class="value">${formatMoney(value)}</div>
      <div class="sub">${sub}</div>
    </div>
  `;

  Util.$("summary").innerHTML =
    card(
      "",
      "Total Balance",
      all.net,
      "All time"
    ) +
    card(
      "income",
      "Total Income",
      cur.income,
      "This month"
    ) +
    card(
      "expense",
      "Total Expenses",
      cur.expense,
      "This month"
    ) +
    card(
      remaining < 0 ? "expense" : "",
      "Remaining Budget",
      remaining,
      "of " + formatMoney(budget.total) + " budget"
    );

  // ==========================================
  // CHART CONFIGURATION
  // ==========================================

  const months = Util.monthsBack(6);
  const byMonth = Calc.byMonth(tx);

  const labels = months.map(Util.monthLabel);

  const currencyChartOptions = {
    scales: {
      y: {
        ticks: {
          callback: value =>
            new Intl.NumberFormat(
              localeByCurrency[displayCurrency] || "en-US",
              {
                maximumFractionDigits: 0
              }
            ).format(value)
        }
      }
    },

    plugins: {
      tooltip: {
        callbacks: {
          label: context =>
            `${context.dataset.label}: ${
              new Intl.NumberFormat(
                localeByCurrency[displayCurrency] || "en-US",
                {
                  style: "currency",
                  currency: displayCurrency,
                  maximumFractionDigits:
                    displayCurrency === "IDR" ? 0 : 2
                }
              ).format(context.parsed.y)
            }`
        }
      }
    }
  };

  // ==========================================
  // INCOME VS EXPENSES CHART
  // ==========================================

  Charts.render("chartIncomeExpense", {
    type: "bar",

    data: {
      labels,

      datasets: [
        {
          label: "Income",

          data: months.map(m =>
            convertAmount(
              (byMonth[m] || {}).income || 0
            )
          ),

          backgroundColor: "#16a34a",
          borderRadius: 6
        },

        {
          label: "Expenses",

          data: months.map(m =>
            convertAmount(
              (byMonth[m] || {}).expense || 0
            )
          ),

          backgroundColor: "#dc2626",
          borderRadius: 6
        }
      ]
    },

    options: currencyChartOptions
  });

  // ==========================================
  // EXPENSE DISTRIBUTION CHART
  // ==========================================

  const byCat = Calc.byCategory(monthTx);
  const ids = Object.keys(byCat);

  Charts.render("chartCategory", {
    type: "doughnut",

    data: {
      labels: ids.map(i =>
        (catMap[i] || {
          name: "Unknown"
        }).name
      ),

      datasets: [
        {
          data: ids.map(i =>
            convertAmount(byCat[i])
          ),

          backgroundColor: ids.map(i =>
            (catMap[i] || {
              color: "#94a3b8"
            }).color
          )
        }
      ]
    },

    options: {
      plugins: {
        legend: {
          position: "right"
        },

        tooltip: {
          callbacks: {
            label: context =>
              `${context.label}: ${
                new Intl.NumberFormat(
                  localeByCurrency[displayCurrency] || "en-US",
                  {
                    style: "currency",
                    currency: displayCurrency,
                    maximumFractionDigits:
                      displayCurrency === "IDR" ? 0 : 2
                  }
                ).format(context.raw)
              }`
          }
        }
      }
    }
  });

  // ==========================================
  // MONTHLY SPENDING TREND CHART
  // ==========================================

  Charts.render("chartTrend", {
    type: "line",

    data: {
      labels,

      datasets: [
        {
          label: "Spending",

          data: months.map(m =>
            convertAmount(
              (byMonth[m] || {}).expense || 0
            )
          ),

          borderColor: "#4f7cff",
          backgroundColor: "rgba(79,124,255,.12)",
          fill: true,
          tension: 0.35
        }
      ]
    },

    options: currencyChartOptions
  });

  // ==========================================
  // RECENT TRANSACTIONS
  // ==========================================

  const recent = [...tx]
    .sort((a, b) =>
      b.date.localeCompare(a.date)
    )
    .slice(0, 6);

  Util.$("recentBody").innerHTML = recent.length
    ? recent.map(t => {
        const c = catMap[t.categoryId] || {
          name: "Unknown",
          color: "#94a3b8"
        };

        return `
          <tr>
            <td>${Util.esc(t.description)}</td>

            <td>
              <span
                class="dot"
                style="background:${c.color}"
              ></span>
              ${Util.esc(c.name)}
            </td>

            <td>${Util.date(t.date)}</td>

            <td>${Util.badge(t.type)}</td>

            <td class="num amt-${t.type}">
              ${t.type === "income" ? "+" : "-"}${formatMoney(t.amount)}
            </td>
          </tr>
        `;
      }).join("")

    : `
      <tr>
        <td colspan="5" class="empty">
          No transactions yet.
        </td>
      </tr>
    `;
})();