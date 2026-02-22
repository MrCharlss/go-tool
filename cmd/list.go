package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/MrCharlss/GoTool/db"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List transactions with optional filters",
	Run: func(cmd *cobra.Command, args []string) {
		month, _ := cmd.Flags().GetString("month")
		txType, _ := cmd.Flags().GetString("type")
		category, _ := cmd.Flags().GetString("category")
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

		transactions, err := db.ListTransactions(database, month, txType, category, period)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		if len(transactions) == 0 {
			fmt.Println("No transactions found.")
			return
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tType\tCategory\tDescription\tAmount\tDate")
		fmt.Fprintln(w, "--\t----\t--------\t-----------\t------\t----")
		for _, t := range transactions {
			fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%.2f\t%s\n",
				t.ID, t.Type, t.Category, t.Description, t.Amount, t.Date)
		}
		w.Flush()
	},
}

func init() {
	listCmd.Flags().String("month", "", "Filter by month (YYYY-MM, defaults to current)")
	listCmd.Flags().String("type", "", "Filter by type (income|expense)")
	listCmd.Flags().String("category", "", "Filter by category")
	listCmd.Flags().String("period", "", "Filter by period (w1|w2|w3|w4|bw1|bw2)")
	rootCmd.AddCommand(listCmd)
}
