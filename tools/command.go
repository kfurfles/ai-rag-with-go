package tools

import (
	"github.com/spf13/cobra"
)

func NewToolsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tools",
		Short: "Utility tools for ETL operations",
	}

	cmd.AddCommand(newCosineSimilarityCommand())
	cmd.AddCommand(newDBVectorPlayground())

	return cmd

}
