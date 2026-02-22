package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/MrCharlss/GoTool/db"
	"github.com/MrCharlss/GoTool/models"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a transaction",
	Run: func(cmd *cobra.Command, args []string) {
		txType, _ := cmd.Flags().GetString("type")
		category, _ := cmd.Flags().GetString("category")
		description, _ := cmd.Flags().GetString("description")
		amount, _ := cmd.Flags().GetFloat64("amount")
		date, _ := cmd.Flags().GetString("date")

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

		if date == "" {
			date = time.Now().Format("2006-01-02")
		}

		database, err := db.InitDB()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer database.Close()

		tx := models.Transaction{
			Type:        txType,
			Category:    category,
			Description: description,
			Amount:      amount,
			Date:        date,
		}

		id, err := db.AddTransaction(database, tx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Transaction added: id=%d type=%s category=%s amount=%.2f date=%s\n",
			id, txType, category, amount, date)
	},
}

func init() {
	addCmd.Flags().String("type", "", "Transaction type (income|expense)")
	addCmd.Flags().String("category", "", "Transaction category")
	addCmd.Flags().String("description", "", "Transaction description")
	addCmd.Flags().Float64("amount", 0, "Transaction amount")
	addCmd.Flags().String("date", "", "Transaction date (YYYY-MM-DD, defaults to today)")
	rootCmd.AddCommand(addCmd)
}
