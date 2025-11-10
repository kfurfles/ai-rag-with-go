package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/kfurfles/hfa/config"
	env "github.com/kfurfles/hfa/config"
	"github.com/kfurfles/hfa/flows"
	"github.com/kfurfles/hfa/flows/embeddings/nivel1"
	"github.com/kfurfles/hfa/flows/scraper"
	fsminio "github.com/kfurfles/hfa/package/fs/minio"
	"github.com/kfurfles/hfa/package/log"
	"github.com/kfurfles/hfa/temporal"
	"github.com/minio/minio-go/v7"
	"github.com/spf13/cobra"
	"go.temporal.io/sdk/client"
)

func NewExecuteCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "execute",
		Short: "Manually execute workflows",
		Long:  `Manually trigger workflow executions for different services`,
	}

	cmd.AddCommand(newScraperExecuteCommand(config.TEMPORAL_ADDRESS, flows.GetScraperNamespace()))

	// Direct Embeddings (Nivel 1)
	cmd.AddCommand(newNivel1EmbeddingExecuteCommand(config.TEMPORAL_ADDRESS, flows.Nivel1Namespace))

	return cmd
}

func newScraperExecuteCommand(temporalAddress, temporalNamespace string) *cobra.Command {
	var maxURLs, batchSize int

	cmd := &cobra.Command{
		Use:   "scraper",
		Short: "Execute property scraper extract workflow",
		Long:  `Manually trigger the property extraction workflow`,
		RunE: func(cmd *cobra.Command, args []string) error {
			log.Info("Executing property scraper workflow", map[string]interface{}{
				"temporal_address":   temporalAddress,
				"temporal_namespace": temporalNamespace,
				"max_urls":           maxURLs,
				"batch_size":         batchSize,
			})

			ctx := context.Background()

			// Create Temporal client
			tClient, err := temporal.NewClient(config.TemporalClientConfig{
				Address:   temporalAddress,
				Namespace: temporalNamespace,
			})
			if err != nil {
				return fmt.Errorf("failed to create temporal client: %w", err)
			}
			defer tClient.Close()

			// Create workflow ID
			workflowID := fmt.Sprintf(scraper.GetExtractWorkflowIDTemplate(), time.Now().Unix())

			// Workflow options
			options := client.StartWorkflowOptions{
				ID:        workflowID,
				TaskQueue: scraper.GetExtractQueue(),
			}

			// Workflow input
			input := scraper.ExtractWorkflowInput{
				MaxURLs:   maxURLs,
				BatchSize: batchSize,
			}

			log.Info("Starting workflow", map[string]interface{}{
				"workflow_id": workflowID,
				"task_queue":  scraper.GetExtractQueue(),
			})

			// Execute workflow
			we, err := tClient.ExecuteWorkflow(ctx, options, scraper.ExtractWorkflow, input)
			if err != nil {
				return fmt.Errorf("unable to execute workflow: %w", err)
			}

			log.Info("Workflow started successfully", map[string]interface{}{
				"workflow_id": we.GetID(),
				"run_id":      we.GetRunID(),
			})

			// Wait for result (optional - pode tornar isso uma flag)
			var result scraper.ExtractWorkflowOutput
			if err := we.Get(ctx, &result); err != nil {
				return fmt.Errorf("workflow execution failed: %w", err)
			}

			log.Info("Workflow completed successfully", map[string]interface{}{
				"workflow_id":    we.GetID(),
				"urls_found":     result.URLsFound,
				"urls_processed": result.URLsProcessed,
				"success_count":  result.SuccessCount,
				"failure_count":  result.FailureCount,
			})

			return nil
		},
	}

	cmd.Flags().IntVar(&maxURLs, "max-urls", 10, "Maximum number of URLs to process (0 = all)")
	cmd.Flags().IntVar(&batchSize, "batch-size", 20, "Size of chunks to send to next workflow")

	return cmd
}

func newNivel1EmbeddingExecuteCommand(temporalAddress, temporalNamespace string) *cobra.Command {
	var chunkSize int
	var dateFolder string

	cmd := &cobra.Command{
		Use:   "nivel1",
		Short: "Execute Nivel1 Embedding workflow",
		Long:  "Execute Nivel1 Embedding workflow to create vector embeddings (Direct Embeddings strategy)",
		RunE: func(cmd *cobra.Command, args []string) error {
			log.Info("Executing Nivel1 Embedding workflow", map[string]interface{}{
				"temporal_address":   temporalAddress,
				"temporal_namespace": temporalNamespace,
				"chunk_size":         chunkSize,
				"date_folder":        dateFolder,
			})
			ctx := context.Background()
			source := config.SITE_SOURCE_NAME

			minioClient := fsminio.NewMinioClient(fsminio.ClientParams{
				Endpoint:  env.MINIO_ENDPOINT,
				AccessKey: env.MINIO_ACCESS_KEY,
				SecretKey: env.MINIO_SECRET_KEY,
				Recreate:  false,
				SSL:       env.MINIO_SSL,
				Name:      source,
				Ctx:       ctx,
			})

			folders := []string{}

			if dateFolder == "" {
				now := time.Now()
				dateFolder = fmt.Sprintf("%02d-%02d-%d", now.Day(), int(now.Month()), now.Year())
			}

			prefix := dateFolder
			if !strings.HasSuffix(prefix, "/") {
				prefix = prefix + "/"
			}

			log.Info("Listing folders", map[string]interface{}{
				"bucket": source,
				"prefix": prefix,
			})

			for obj := range minioClient.Minio.ListObjects(ctx, source, minio.ListObjectsOptions{
				Prefix:    prefix,
				Recursive: false,
			}) {
				if strings.HasSuffix(obj.Key, "/") && obj.Key != prefix {
					folderName := strings.TrimSuffix(obj.Key, "/")

					if chunkSize == 0 || len(folders) < chunkSize {
						folders = append(folders, folderName)
					}
				}
			}

			tClient, err := temporal.NewClient(config.TemporalClientConfig{
				Address:   temporalAddress,
				Namespace: temporalNamespace,
			})
			if err != nil {
				return fmt.Errorf("failed to create temporal client: %w", err)
			}
			defer tClient.Close()

			paramID := fmt.Sprintf("manual-size-%d-%d", len(folders), time.Now().Unix())
			workflowID := fmt.Sprintf(nivel1.WorkflowID, paramID)

			options := client.StartWorkflowOptions{
				ID:        workflowID,
				TaskQueue: nivel1.Queue,
			}

			input := nivel1.GenerateNivel1WorkflowInput{
				Folders: folders,
				Source:  source,
			}

			log.Info("Starting workflow", map[string]interface{}{
				"workflow_id": workflowID,
				"task_queue":  nivel1.Queue,
			})

			we, err := tClient.ExecuteWorkflow(ctx, options, nivel1.GenerateNivel1EmbeddingWorkflow, input)
			if err != nil {
				return fmt.Errorf("unable to execute workflow: %w", err)
			}

			log.Info("Workflow started successfully", map[string]interface{}{
				"workflow_id": we.GetID(),
				"run_id":      we.GetRunID(),
			})

			var result nivel1.GenerateNivel1WorkflowOutput
			if err := we.Get(ctx, &result); err != nil {
				return fmt.Errorf("workflow execution failed: %w", err)
			}

			log.Info("Workflow completed successfully", map[string]interface{}{
				"workflow_id":  we.GetID(),
				"source":       result.Source,
				"success_size": len(result.Success),
				"failed_size":  len(result.Failed),
			})

			return nil
		},
	}

	cmd.Flags().IntVar(&chunkSize, "chunk-size", 2, "Maximum number of folders to process (0 = no limit)")
	cmd.Flags().StringVar(&dateFolder, "date", "", "Date folder in format dia-mes-ano (e.g., 30-10-2025). If not provided, uses today's date")

	return cmd
}
