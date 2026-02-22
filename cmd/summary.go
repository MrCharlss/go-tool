package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/MrCharlss/GoTool/db"
	"github.com/MrCharlss/GoTool/models"
	"github.com/spf13/cobra"
)

var summaryCmd = &cobra.Command{
	Use:   "summary",
	Short: "Show summary with planned vs actual",
	Run: func(cmd *cobra.Command, args []string) {
		month, _ := cmd.Flags().GetString("month")
		period, _ := cmd.Flags().GetString("period")
		if month == "" {
			month = time.Now().Format("2006-01")
		}

		database, err := db.InitDB()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer database.Close()

		s, err := db.GetSummary(database, month, period)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Month: %s | Period: %s\n", s.Month, models.PeriodLabel(s.Period))
		fmt.Println()
		fmt.Printf("Income:   planned=$%.2f  actual=$%.2f  diff=$%.2f\n",
			s.PlannedIncome, s.TotalIncome, s.TotalIncome-s.PlannedIncome)
		fmt.Printf("Expenses: planned=$%.2f  actual=$%.2f  diff=$%.2f\n",
			s.PlannedExpense, s.TotalExpenses, s.TotalExpenses-s.PlannedExpense)
		fmt.Printf("Balance:  $%.2f\n", s.Balance)

		if len(s.ByCategory) > 0 {
			fmt.Println()
			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "Category\tPlanned\tActual\tDiff")
			fmt.Fprintln(w, "--------\t-------\t------\t----")
			for _, c := range s.ByCategory {
				fmt.Fprintf(w, "%s\t$%.2f\t$%.2f\t$%.2f\n", c.Category, c.Planned, c.Actual, c.Diff)
			}
			w.Flush()
		}
	},
}

func init() {
	summaryCmd.Flags().String("month", "", "Month to summarize (YYYY-MM, defaults to current)")
	summaryCmd.Flags().String("period", "month", "Period to summarize (month|w1|w2|w3|w4|bw1|bw2)")
	rootCmd.AddCommand(summaryCmd)
}
