package models

import "fmt"

// Valid periods for budget planning and filtering.
// Weekly: w1 (days 1-7), w2 (8-14), w3 (15-21), w4 (22-end)
// Bi-weekly: bw1 (days 1-15), bw2 (days 16-end)
// Full month: month (all days)
var ValidPeriods = map[string]bool{
	"month": true,
	"w1":    true,
	"w2":    true,
	"w3":    true,
	"w4":    true,
	"bw1":   true,
	"bw2":   true,
}

// PeriodDayRange returns the start and end day (inclusive) for a period.
// End day 31 means "through end of month".
func PeriodDayRange(period string) (int, int, error) {
	switch period {
	case "month":
		return 1, 31, nil
	case "w1":
		return 1, 7, nil
	case "w2":
		return 8, 14, nil
	case "w3":
		return 15, 21, nil
	case "w4":
		return 22, 31, nil
	case "bw1":
		return 1, 15, nil
	case "bw2":
		return 16, 31, nil
	default:
		return 0, 0, fmt.Errorf("invalid period %q (valid: month, w1, w2, w3, w4, bw1, bw2)", period)
	}
}

// PeriodLabel returns a human-readable label for a period.
func PeriodLabel(period string) string {
	switch period {
	case "w1":
		return "Week 1 (1-7)"
	case "w2":
		return "Week 2 (8-14)"
	case "w3":
		return "Week 3 (15-21)"
	case "w4":
		return "Week 4 (22-end)"
	case "bw1":
		return "Bi-weekly 1 (1-15)"
	case "bw2":
		return "Bi-weekly 2 (16-end)"
	default:
		return "Full Month"
	}
}
