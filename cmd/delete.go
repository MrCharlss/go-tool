package cmd

import (
	"fmt"
	"os"

	"github.com/MrCharlss/GoTool/db"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a transaction by ID",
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

		if err := db.DeleteTransaction(database, id); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Transaction deleted: id=%d\n", id)
	},
}

func init() {
	deleteCmd.Flags().Int64("id", 0, "Transaction ID to delete")
	rootCmd.AddCommand(deleteCmd)
}
