package main

import (
	"fmt"
	"os"

	"github.com/kfurfles/hfa/cli"
	"github.com/kfurfles/hfa/tools"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "etl",
	Short: "ETL CLI - Manage schedules, executions and workers",
	Long:  `A CLI tool to manage ETL workflows using Temporal`,
}

func init() {
	rootCmd.AddCommand(cli.NewScheduleCommand())
	rootCmd.AddCommand(cli.NewExecuteCommand())
	rootCmd.AddCommand(cli.NewWorkerCommand())
	rootCmd.AddCommand(cli.NewNamespaceCommand())
	rootCmd.AddCommand(cli.NewAPICommand())
	rootCmd.AddCommand(tools.NewToolsCommand())
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
