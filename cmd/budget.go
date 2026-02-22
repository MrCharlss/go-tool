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

var budgetCmd = &cobra.Command{
	Use:   "plan",
	Short: "Manage planned budget amounts",
}

var budgetSetCmd = &cobra.Command{
	Use:   "set",
	Short: "Set a planned budget for a category",
	Run: func(cmd *cobra.Command, args []string) {
		txType, _ := cmd.Flags().GetString("type")
		category, _ := cmd.Flags().GetString("category")
		amount, _ := cmd.Flags().GetFloat64("amount")
		month, _ := cmd.Flags().GetString("month")
		period, _ := cmd.Flags().GetString("period")

		if txType != "income" && txType != "expense" {
			fmt.Fprintln(os.Stderr, "Error: --type must be 'income' or 'expense'")
			os.Exit(1)
		}
		if category == "" {
			fmt.Fprintln(os.Stderr, "Error: --category is required")
			os.Exit(1)
		}
		if amount <= 0 {
			fmt.Fprintln(os.Stderr, "Error: --amount must be greater than 0")
			os.Exit(1)
		}
		if month == "" {
			month = time.Now().Format("2006-01")
		}
		if !models.ValidPeriods[period] {
			fmt.Fprintf(os.Stderr, "Error: invalid --period %q (valid: month, w1, w2, w3, w4, bw1, bw2)\n", period)
			os.Exit(1)
		}

		database, err := db.InitDB()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer database.Close()

		b := models.Budget{
			Month:    month,
			Period:   period,
			Category: category,
			Type:     txType,
			Amount:   amount,
		}

		if err := db.SetBudget(database, b); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Budget set: month=%s period=%s type=%s category=%s amount=%.2f\n",
			month, period, txType, category, amount)
	},
}

var budgetListCmd = &cobra.Command{
	Use:   "list",
	Short: "List planned budgets for a month",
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

		budgets, err := db.ListBudgets(database, month, period)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		if len(budgets) == 0 {
			fmt.Printf("No budgets found for %s.\n", month)
			return
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tPeriod\tType\tCategory\tAmount")
		fmt.Fprintln(w, "--\t------\t----\t--------\t------")
		for _, b := range budgets {
			fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%.2f\n", b.ID, b.Period, b.Type, b.Category, b.Amount)
		}
		w.Flush()
	},
}

var budgetRemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a planned budget by ID",
	Run: func(cmd *cobra.Command, args []string) {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			fmt.Fprintln(os.Stderr, "Error: --id is required")
			os.Exit(1)
		}

		database, err := db.InitDB()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer database.Close()

		if err := db.DeleteBudget(database, id); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Budget deleted: id=%d\n", id)
	},
}

func init() {
	budgetSetCmd.Flags().String("type", "", "Budget type (income|expense)")
	budgetSetCmd.Flags().String("category", "", "Budget category")
	budgetSetCmd.Flags().Float64("amount", 0, "Planned amount")
	budgetSetCmd.Flags().String("month", "", "Month (YYYY-MM, defaults to current)")
	budgetSetCmd.Flags().String("period", "month", "Period (month|w1|w2|w3|w4|bw1|bw2)")

	budgetListCmd.Flags().String("month", "", "Month (YYYY-MM, defaults to current)")
	budgetListCmd.Flags().String("period", "", "Filter by period (month|w1|w2|w3|w4|bw1|bw2)")

	budgetRemoveCmd.Flags().Int64("id", 0, "Budget ID to remove")

	budgetCmd.AddCommand(budgetSetCmd)
	budgetCmd.AddCommand(budgetListCmd)
	budgetCmd.AddCommand(budgetRemoveCmd)
	rootCmd.AddCommand(budgetCmd)
}
