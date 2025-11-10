package cli

import (
	"context"
	"fmt"

	"github.com/kfurfles/hfa/config"
	"github.com/kfurfles/hfa/flows"
	"github.com/kfurfles/hfa/flows/embeddings/nivel1"
	"github.com/kfurfles/hfa/flows/scraper"
	"github.com/kfurfles/hfa/package/ai/local"
	"github.com/kfurfles/hfa/package/databases/qdrant"
	"github.com/kfurfles/hfa/package/log"
	"github.com/kfurfles/hfa/temporal"
	"github.com/spf13/cobra"
)

// NewWorkerCommand creates the worker command with subcommands for each worker type
func NewWorkerCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "worker",
		Short: "Start workflow workers",
		Long:  `Start workers to process workflows for different services`,
	}
	// Add subcommands for each worker
	cmd.AddCommand(newScraperWorkerCommand(config.TEMPORAL_ADDRESS, flows.GetScraperNamespace()))

	// Direct Embeddings (Nivel 1)
	cmd.AddCommand(newNivel1WorkerCommand(config.TEMPORAL_ADDRESS, flows.Nivel1Namespace))

	return cmd
}

// newScraperWorkerCommand creates the property scraper extract worker command
func newScraperWorkerCommand(temporalAddress, temporalNamespace string) *cobra.Command {
	return &cobra.Command{
		Use:   "scraper",
		Short: "Start the property scraper extract worker",
		Long:  `Start a worker to process property extraction workflows`,
		RunE: func(cmd *cobra.Command, args []string) error {
			log.Info("Starting property scraper extract worker", map[string]interface{}{
				"temporal_address":   temporalAddress,
				"temporal_namespace": temporalNamespace,
				"queue":              scraper.GetExtractQueue(),
			})

			ctx := context.Background()

			// Create Temporal client using the centralized function
			tClient, err := temporal.NewClient(config.TemporalClientConfig{
				Address:   temporalAddress,
				Namespace: temporalNamespace,
			})
			if err != nil {
				return fmt.Errorf("failed to create temporal client: %w", err)
			}
			defer tClient.Close()

			// Create activity with dependencies
			activity := scraper.NewActivity(ctx)

			// Create and start worker
			w := scraper.NewWorker(tClient, activity)

			log.Info("Property scraper worker started successfully", map[string]interface{}{
				"queue": scraper.GetExtractQueue(),
			})

			if err := w.Start(); err != nil {
				return fmt.Errorf("worker failed: %w", err)
			}

			return nil
		},
	}
}

// newNivel1WorkerCommand creates the embedding generation worker command
func newNivel1WorkerCommand(temporalAddress, temporalNamespace string) *cobra.Command {
	return &cobra.Command{
		Use:   "nivel1",
		Short: "Start the Nivel1 Embedding generation worker",
		Long:  `Start a worker to generate vector embeddings from documents (Nivel 1 - Direct Embeddings)`,
		RunE: func(cmd *cobra.Command, args []string) error {
			log.Info("Starting Nivel1 Embedding generation worker", map[string]interface{}{
				"temporal_address":   temporalAddress,
				"temporal_namespace": temporalNamespace,
				"queue":              nivel1.Queue,
			})

			ctx := context.Background()

			gClient, err := local.NewOllamaClient(ctx, "", "")
			// gClient, err := gemini.NewGeminiClient(ctx, config.GEMINI_API)

			if err != nil {
				return fmt.Errorf("failed to create gemini client: %w", err)
			}

			qClient, err := qdrant.NewQdrantClient(ctx, config.QdrantClientConfig{
				Address: config.QDRANT_ADDRESS,
				Port:    config.QDRANT_PORT,
			})

			if err != nil {
				return fmt.Errorf("failed to create qdrant client: %w", err)
			}

			for _, value := range []string{
				nivel1.CollectionJson,
				nivel1.CollectionHtml,
				nivel1.CollectionText,
			} {
				if err := qdrant.CreateCollection(ctx, qClient, value, 1024); err != nil {
					return fmt.Errorf("failed to create collection %s: %w", value, err)
				}
			}

			// Create Temporal client using the centralized function
			tClient, err := temporal.NewClient(config.TemporalClientConfig{
				Address:   temporalAddress,
				Namespace: temporalNamespace,
			})
			if err != nil {
				return fmt.Errorf("failed to create temporal client: %w", err)
			}
			defer tClient.Close()

			// Create activity with dependencies
			activity := nivel1.NewActivity(ctx, qClient, gClient)

			// Create and start worker
			w := nivel1.NewWorker(tClient, activity)

			log.Info("Embedding generation worker started successfully", map[string]interface{}{
				"queue": nivel1.Queue,
			})

			if err := w.Start(); err != nil {
				return fmt.Errorf("worker failed: %w", err)
			}

			return nil
		},
	}
}
