package models

type Transaction struct {
	ID          int64   `json:"id"`
	Type        string  `json:"type"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Amount      float64 `json:"amount"`
	Date        string  `json:"date"`
	CreatedAt   string  `json:"created_at"`
}

type Budget struct {
	ID       int64   `json:"id"`
	Month    string  `json:"month"`
	Period   string  `json:"period"`
	Category string  `json:"category"`
	Type     string  `json:"type"`
	Amount   float64 `json:"amount"`
}

type CategoryComparison struct {
	Category string  `json:"category"`
	Planned  float64 `json:"planned"`
	Actual   float64 `json:"actual"`
	Diff     float64 `json:"diff"`
}

type Summary struct {
	Month          string               `json:"month"`
	Period         string               `json:"period"`
	TotalIncome    float64              `json:"total_income"`
	TotalExpenses  float64              `json:"total_expenses"`
	Balance        float64              `json:"balance"`
	PlannedIncome  float64              `json:"planned_income"`
	PlannedExpense float64              `json:"planned_expense"`
	ByCategory     []CategoryComparison `json:"by_category"`
}
