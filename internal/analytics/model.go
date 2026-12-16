package analytics

// Summary represents the financial summary for a specific month.
type Summary struct {
	Year              int    `json:"year"`
	Month             int    `json:"month"`
	TotalIncome       string `json:"total_income"`
	TotalExpense      string `json:"total_expense"`
	Balance           string `json:"balance"`
	TotalTransactions int64  `json:"total_transactions"`
}

// MonthlyReportItem represents income and expense for one month.
type MonthlyReportItem struct {
	Month        int    `json:"month"`
	Income       string `json:"income"`
	Expense      string `json:"expense"`
	Transactions int64  `json:"transactions"`
}

// MonthlyReport represents the financial report for an entire year.
type MonthlyReport struct {
	Year   int                 `json:"year"`
	Months []MonthlyReportItem `json:"months"`
}

// CategoryStatistic represents transaction statistics grouped by category.
type CategoryStatistic struct {
	CategoryID       uint64 `json:"category_id"`
	CategoryName     string `json:"category_name"`
	Type             string `json:"type"`
	TotalAmount      string `json:"total_amount"`
	TransactionCount int64  `json:"transaction_count"`
}
