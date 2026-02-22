package cmd

import (
	"fmt"
	"os"

	"github.com/MrCharlss/GoTool/db"
	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update a transaction by ID",
	Run: func(cmd *cobra.Command, args []string) {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			fmt.Fprintln(os.Stderr, "Error: --id is required")
			os.Exit(1)
		}

		fields := make(map[string]interface{})

		if cmd.Flags().Changed("type") {
			v, _ := cmd.Flags().GetString("type")
			if v != "income" && v != "expense" {
				fmt.Fprintln(os.Stderr, "Error: --type must be 'income' or 'expense'")
				os.Exit(1)
			}
			fields["type"] = v
		}
		if cmd.Flags().Changed("category") {
			v, _ := cmd.Flags().GetString("category")
			fields["category"] = v
		}
		if cmd.Flags().Changed("description") {
			v, _ := cmd.Flags().GetString("description")
			fields["description"] = v
		}
		if cmd.Flags().Changed("amount") {
			v, _ := cmd.Flags().GetFloat64("amount")
			fields["amount"] = v
		}
		if cmd.Flags().Changed("date") {
			v, _ := cmd.Flags().GetString("date")
			fields["date"] = v
		}

		if len(fields) == 0 {
			fmt.Fprintln(os.Stderr, "Error: provide at least one field to update")
			os.Exit(1)
		}

		database, err := db.InitDB()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer database.Close()

		if err := db.UpdateTransaction(database, id, fields); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		// Fetch updated record for output
		txs, err := db.ListTransactions(database, "", "", "", "")
		if err == nil {
			for _, t := range txs {
				if t.ID == id {
					fmt.Printf("Transaction updated: id=%d type=%s category=%s amount=%.2f date=%s\n",
						t.ID, t.Type, t.Category, t.Amount, t.Date)
					return
				}
			}
		}

		fmt.Printf("Transaction updated: id=%d\n", id)
	},
}

func init() {
	updateCmd.Flags().Int64("id", 0, "Transaction ID to update")
	updateCmd.Flags().String("type", "", "Transaction type (income|expense)")
	updateCmd.Flags().String("category", "", "Transaction category")
	updateCmd.Flags().String("description", "", "Transaction description")
	updateCmd.Flags().Float64("amount", 0, "Transaction amount")
	updateCmd.Flags().String("date", "", "Transaction date (YYYY-MM-DD)")
	rootCmd.AddCommand(updateCmd)
}
