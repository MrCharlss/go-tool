package db

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/MrCharlss/GoTool/models"
)

func AddTransaction(db *sql.DB, tx models.Transaction) (int64, error) {
	result, err := db.Exec(
		`INSERT INTO transactions (type, category, description, amount, date) VALUES (?, ?, ?, ?, ?)`,
		tx.Type, tx.Category, tx.Description, tx.Amount, tx.Date,
	)
	if err != nil {
		return 0, fmt.Errorf("inserting transaction: %w", err)
	}
	return result.LastInsertId()
}

func ListTransactions(db *sql.DB, month, txType, category, period string) ([]models.Transaction, error) {
	query := `SELECT id, type, category, description, amount, date, created_at FROM transactions WHERE 1=1`
	var args []interface{}

	if month != "" {
		query += ` AND strftime('%Y-%m', date) = ?`
		args = append(args, month)
	}
	if txType != "" {
		query += ` AND type = ?`
		args = append(args, txType)
	}
	if category != "" {
		query += ` AND category = ?`
		args = append(args, category)
	}
	if period != "" && period != "month" {
		startDay, endDay, err := models.PeriodDayRange(period)
		if err != nil {
			return nil, err
		}
		query += ` AND CAST(strftime('%d', date) AS INTEGER) >= ? AND CAST(strftime('%d', date) AS INTEGER) <= ?`
		args = append(args, startDay, endDay)
	}

	query += ` ORDER BY date DESC, id DESC`

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("querying transactions: %w", err)
	}
	defer rows.Close()

	var transactions []models.Transaction
	for rows.Next() {
		var t models.Transaction
		if err := rows.Scan(&t.ID, &t.Type, &t.Category, &t.Description, &t.Amount, &t.Date, &t.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning transaction: %w", err)
		}
		transactions = append(transactions, t)
	}
	return transactions, rows.Err()
}

func DeleteTransaction(db *sql.DB, id int64) error {
	result, err := db.Exec(`DELETE FROM transactions WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("deleting transaction: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("transaction with id=%d not found", id)
	}
	return nil
}

func UpdateTransaction(db *sql.DB, id int64, fields map[string]interface{}) error {
	if len(fields) == 0 {
		return fmt.Errorf("no fields to update")
	}

	var setClauses []string
	var args []interface{}
	for k, v := range fields {
		setClauses = append(setClauses, k+" = ?")
		args = append(args, v)
	}
	args = append(args, id)

	query := fmt.Sprintf(`UPDATE transactions SET %s WHERE id = ?`, strings.Join(setClauses, ", "))
	result, err := db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("updating transaction: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("transaction with id=%d not found", id)
	}
	return nil
}

func SetBudget(db *sql.DB, b models.Budget) error {
	_, err := db.Exec(
		`INSERT INTO budgets (month, period, category, type, amount) VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT(month, period, category, type) DO UPDATE SET amount = excluded.amount`,
		b.Month, b.Period, b.Category, b.Type, b.Amount,
	)
	if err != nil {
		return fmt.Errorf("setting budget: %w", err)
	}
	return nil
}

func ListBudgets(db *sql.DB, month, period string) ([]models.Budget, error) {
	query := `SELECT id, month, period, category, type, amount FROM budgets WHERE month = ?`
	args := []interface{}{month}

	if period != "" {
		query += ` AND period = ?`
		args = append(args, period)
	}

	query += ` ORDER BY period, type, category`

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("querying budgets: %w", err)
	}
	defer rows.Close()

	var budgets []models.Budget
	for rows.Next() {
		var b models.Budget
		if err := rows.Scan(&b.ID, &b.Month, &b.Period, &b.Category, &b.Type, &b.Amount); err != nil {
			return nil, fmt.Errorf("scanning budget: %w", err)
		}
		budgets = append(budgets, b)
	}
	return budgets, rows.Err()
}

func DeleteBudget(db *sql.DB, id int64) error {
	result, err := db.Exec(`DELETE FROM budgets WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("deleting budget: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("budget with id=%d not found", id)
	}
	return nil
}

func GetSummary(db *sql.DB, month, period string) (models.Summary, error) {
	s := models.Summary{Month: month, Period: period}

	// Build date filter for transactions based on period
	txDateFilter := `strftime('%Y-%m', date) = ?`
	txArgs := []interface{}{month}
	if period != "month" {
		startDay, endDay, err := models.PeriodDayRange(period)
		if err != nil {
			return s, err
		}
		txDateFilter += ` AND CAST(strftime('%d', date) AS INTEGER) >= ? AND CAST(strftime('%d', date) AS INTEGER) <= ?`
		txArgs = append(txArgs, startDay, endDay)
	}

	// Actual income
	incomeArgs := append([]interface{}{}, txArgs...)
	row := db.QueryRow(
		`SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE type = 'income' AND `+txDateFilter, incomeArgs...,
	)
	if err := row.Scan(&s.TotalIncome); err != nil {
		return s, fmt.Errorf("summing income: %w", err)
	}

	// Actual expenses
	expenseArgs := append([]interface{}{}, txArgs...)
	row = db.QueryRow(
		`SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE type = 'expense' AND `+txDateFilter, expenseArgs...,
	)
	if err := row.Scan(&s.TotalExpenses); err != nil {
		return s, fmt.Errorf("summing expenses: %w", err)
	}

	s.Balance = s.TotalIncome - s.TotalExpenses

	// Budget filter: for full month, sum across all periods; otherwise filter to specific period
	budgetPeriodFilter := `month = ?`
	budgetArgs := []interface{}{month}
	if period != "month" {
		budgetPeriodFilter += ` AND period = ?`
		budgetArgs = append(budgetArgs, period)
	}

	// Planned income
	plannedIncomeArgs := append([]interface{}{}, budgetArgs...)
	row = db.QueryRow(
		`SELECT COALESCE(SUM(amount), 0) FROM budgets WHERE type = 'income' AND `+budgetPeriodFilter, plannedIncomeArgs...,
	)
	if err := row.Scan(&s.PlannedIncome); err != nil {
		return s, fmt.Errorf("summing planned income: %w", err)
	}

	// Planned expenses
	plannedExpenseArgs := append([]interface{}{}, budgetArgs...)
	row = db.QueryRow(
		`SELECT COALESCE(SUM(amount), 0) FROM budgets WHERE type = 'expense' AND `+budgetPeriodFilter, plannedExpenseArgs...,
	)
	if err := row.Scan(&s.PlannedExpense); err != nil {
		return s, fmt.Errorf("summing planned expense: %w", err)
	}

	// Merge planned and actual by category
	catBudgetArgs := append([]interface{}{}, budgetArgs...)
	query := `
		SELECT category, planned, actual, (actual - planned) as diff FROM (
			SELECT category,
				COALESCE(planned, 0) as planned,
				COALESCE(actual, 0) as actual
			FROM (
				SELECT COALESCE(b.category, t.category) as category, b.amount as planned, t.amount as actual
				FROM (
					SELECT category, SUM(amount) as amount FROM budgets WHERE ` + budgetPeriodFilter + ` GROUP BY category
				) b
				FULL OUTER JOIN (
					SELECT category, SUM(amount) as amount FROM transactions WHERE ` + txDateFilter + ` GROUP BY category
				) t ON b.category = t.category
			)
		) ORDER BY category`

	allArgs := append(catBudgetArgs, txArgs...)
	rows, err := db.Query(query, allArgs...)
	if err != nil {
		return s, fmt.Errorf("querying category comparison: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var c models.CategoryComparison
		if err := rows.Scan(&c.Category, &c.Planned, &c.Actual, &c.Diff); err != nil {
			return s, fmt.Errorf("scanning category comparison: %w", err)
		}
		s.ByCategory = append(s.ByCategory, c)
	}

	return s, rows.Err()
}
