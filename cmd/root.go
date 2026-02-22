package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "budget",
	Short: "Monthly budget tracking CLI for OpenClaw agent",
	Long:  "A CLI tool for monthly budget tracking. Manages income and expense transactions in a SQLite database.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
