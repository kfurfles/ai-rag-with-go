package cli

import (
	"context"

	"github.com/kfurfles/hfa/api"
	"github.com/kfurfles/hfa/package/log"
	"github.com/spf13/cobra"
)

func NewAPICommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "api",
		Short: "Start project API's",
		Long:  `Starts the HTTP API server compatible with OpenAI/OpenWebUI for RAG queries`,
	}

	cmd.AddCommand(NewApiV1Command())

	return cmd
}

func NewApiV1Command() *cobra.Command {
	return &cobra.Command{
		Use:   "v1",
		Short: "Start the RAG API server",
		Long:  `Starts the HTTP API server compatible with OpenAI/OpenWebUI for RAG queries`,
		Run: func(cmd *cobra.Command, args []string) {
			log.Info("Starting API server...", nil)

			server := api.NewServer()
			if err := server.Start(context.Background()); err != nil {
				log.Fatal("Failed to start API server", err)
			}
		},
	}
}
