/* analytics.js – Financial reports with external currency conversion
 *
 * Base currency: USD
 * Display currency: selected in Settings
 * External API: Frankfurter via Go backend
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
  let rateDate = null;

  const localeByCurrency = {
    USD: "en-US",
    IDR: "id-ID",
    EUR: "de-DE",
    GBP: "en-GB"
  };


  // ==========================================
  // READ EXTERNAL EXCHANGE RATE API
  // ==========================================

  if (displayCurrency !== BASE_CURRENCY) {

    try {

      const result = await Api.currency.rate(
        BASE_CURRENCY,
        displayCurrency
      );

      exchangeRate = Number(result?.rate);
      rateDate = result?.date || null;

      if (
        !Number.isFinite(exchangeRate) ||
        exchangeRate <= 0
      ) {
        throw new Error("Invalid exchange rate.");
      }

      console.log("Reports currency rate loaded:", {
        base: BASE_CURRENCY,
        quote: displayCurrency,
        rate: exchangeRate,
        date: rateDate
      });

    } catch (error) {

      console.error(
        "Reports currency initialization failed:",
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
  // CURRENCY CONVERSION FUNCTIONS
  // ==========================================

  // Convert stored USD to selected display currency.
  function convertAmount(amount) {

    const value = Number(amount) || 0;

    return value * exchangeRate;
  }


  // Format an amount already converted to display currency.
  function formatDisplayAmount(amount) {

    return new Intl.NumberFormat(
      localeByCurrency[displayCurrency] || "en-US",
      {
        style: "currency",
        currency: displayCurrency,
        maximumFractionDigits:
          displayCurrency === "IDR" ? 0 : 2
      }
    ).format(Number(amount) || 0);

  }


  // Convert USD and format it.
  function formatMoney(amount) {

    return formatDisplayAmount(
      convertAmount(amount)
    );

  }


  // ==========================================
  // DATE FILTER CONFIGURATION
  // ==========================================

  const fromEl = Util.$("from");
  const toEl = Util.$("to");

  fromEl.value = Util.monthsBack(6)[0] + "-01";
  toEl.value = Util.today();


  // ==========================================
  // GENERATE REPORT
  // ==========================================

  async function run() {

    // Validate date range.
    if (
      fromEl.value &&
      toEl.value &&
      fromEl.value > toEl.value
    ) {

      return Toast.show(
        '"From" date must be before "To" date.',
        "error"
      );

    }


    // ========================================
    // FETCH REPORT DATA
    // ========================================

    let r;

    try {

      r = await Api.reports.get({
        from: fromEl.value,
        to: toEl.value
      });

    } catch (error) {

      console.error(
        "Failed to retrieve report:",
        error
      );

      return Toast.show(
        error.message,
        "error"
      );

    }


    // ========================================
    // REPORT HEADER
    // ========================================

    Util.$("rangeLabel").textContent =
      `${Util.date(fromEl.value)} – ${Util.date(toEl.value)}`;


    // ========================================
    // SUMMARY CALCULATIONS
    // ========================================

    const rate = r.income > 0
      ? (r.net / r.income * 100).toFixed(2) +
        "% of income saved"
      : "";


    // ========================================
    // SUMMARY CARDS
    // ========================================

    const card = (cls, label, value, sub) => `

      <div class="card stat ${cls}">

        <div class="label">
          ${label}
        </div>

        <div class="value">
          ${formatMoney(value)}
        </div>

        <div class="sub">
          ${sub}
        </div>

      </div>

    `;


    Util.$("summary").innerHTML =

      card(
        "income",
        "Total Income",
        r.income,
        "In selected period"
      ) +

      card(
        "expense",
        "Total Expenses",
        r.expense,
        "In selected period"
      ) +

      card(
        r.net < 0 ? "expense" : "",
        "Net Savings",
        r.net,
        rate
      );


    // ========================================
    // CHART CONFIGURATION
    // ========================================

    const labels = r.monthly.map(m =>
      Util.monthLabel(m.month)
    );


    const currencyChartOptions = {

      scales: {

        y: {

          ticks: {

            callback: value => {

              return formatDisplayAmount(value);

            }

          }

        }

      },

      plugins: {

        tooltip: {

          callbacks: {

            label: context => {

              return `${context.dataset.label}: ${
                formatDisplayAmount(context.parsed.y)
              }`;

            }

          }

        }

      }

    };


    // ========================================
    // INCOME VS EXPENSES
    // ========================================

    Charts.render("chartIE", {

      type: "bar",

      data: {

        labels,

        datasets: [

          {

            label: "Income",

            data: r.monthly.map(m =>
              convertAmount(m.income)
            ),

            backgroundColor: "#16a34a",

            borderRadius: 6

          },

          {

            label: "Expenses",

            data: r.monthly.map(m =>
              convertAmount(m.expense)
            ),

            backgroundColor: "#dc2626",

            borderRadius: 6

          }

        ]

      },

      options: currencyChartOptions

    });


    // ========================================
    // EXPENSE DISTRIBUTION
    // ========================================

    Charts.render("chartCat", {

      type: "doughnut",

      data: {

        labels: r.byCategory.map(c =>
          c.name
        ),

        datasets: [

          {

            data: r.byCategory.map(c =>
              convertAmount(c.amount)
            ),

            backgroundColor: r.byCategory.map(c =>
              c.color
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

              label: context => {

                return `${context.label}: ${
                  formatDisplayAmount(context.raw)
                }`;

              }

            }

          }

        }

      }

    });


    // ========================================
    // MONTHLY SPENDING TREND
    // ========================================

    Charts.render("chartTrend", {

      type: "line",

      data: {

        labels,

        datasets: [

          {

            label: "Spending",

            data: r.monthly.map(m =>
              convertAmount(m.expense)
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


    // ========================================
    // EXPENSE BY CATEGORY TABLE
    // ========================================

    Util.$("catBody").innerHTML =

      r.byCategory.length

        ? r.byCategory.map(c => {

            const percentage = r.expense > 0
              ? (c.amount / r.expense * 100).toFixed(1)
              : "0.0";

            return `

              <tr>

                <td>

                  <span
                    class="dot"
                    style="background:${c.color}"
                  ></span>

                  ${Util.esc(c.name)}

                </td>

                <td class="num">

                  ${formatMoney(c.amount)}

                </td>

                <td class="num">

                  ${percentage}%

                </td>

              </tr>

            `;

          }).join("")

        : `

          <tr>

            <td colspan="3" class="empty">

              No expenses in this period.

            </td>

          </tr>

        `;


    // ========================================
    // MONTHLY SUMMARY TABLE
    // ========================================

    Util.$("monthBody").innerHTML =

      r.monthly.map(m => {

        const net = m.income - m.expense;

        return `

          <tr>

            <td>

              ${Util.monthLabel(m.month)}

            </td>

            <td class="num amt-income">

              ${formatMoney(m.income)}

            </td>

            <td class="num amt-expense">

              ${formatMoney(m.expense)}

            </td>

            <td class="num ${
              net < 0 ? "amt-expense" : "amt-income"
            }">

              ${formatMoney(net)}

            </td>

          </tr>

        `;

      }).join("");

  }


  // ==========================================
  // EVENT LISTENERS
  // ==========================================

  // Apply custom date range.
  Util.$("applyBtn").addEventListener(
    "click",
    run
  );


  // Quick date range selection.
  Util.$("preset").addEventListener(
    "change",
    e => {

      const n = Number(e.target.value);

      if (!n) return;

      fromEl.value =
        Util.monthsBack(n)[0] + "-01";

      toEl.value = Util.today();

      run();

    }
  );


  // ==========================================
  // INITIALIZE REPORTS
  // ==========================================

  await run();

})();