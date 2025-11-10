package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/kfurfles/hfa/config"
	"github.com/kfurfles/hfa/flows"
	"github.com/kfurfles/hfa/flows/scraper"
	"github.com/kfurfles/hfa/package/log"
	"github.com/kfurfles/hfa/temporal"
	"github.com/spf13/cobra"
	"go.temporal.io/sdk/client"
)

// NewScheduleCommand creates the schedule command for managing workflow schedules
func NewScheduleCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "schedule",
		Short: "Manage workflow schedules",
		Long:  `Create, update, or delete workflow schedules for different services`,
	}

	// Add subcommands
	cmd.AddCommand(newScraperScheduleCommand(config.TEMPORAL_ADDRESS, flows.GetScraperNamespace()))

	return cmd
}

func newScraperScheduleCommand(temporalAddress, temporalNamespace string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "scraper",
		Short: "Manage property scraper schedule",
		Long:  `Manage the property scraper extract workflow schedule`,
	}

	cmd.AddCommand(newScraperScheduleCreateCommand(temporalAddress, temporalNamespace))
	cmd.AddCommand(newScraperScheduleDeleteCommand(temporalAddress, temporalNamespace))

	return cmd
}

func newScraperScheduleCreateCommand(temporalAddress, temporalNamespace string) *cobra.Command {
	var cronExpr string
	var maxURLs, batchSize int

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create or update property scraper schedule",
		Long:  `Create or update the property scraper extract workflow schedule`,
		RunE: func(cmd *cobra.Command, args []string) error {
			log.Info("Creating/updating property scraper schedule", map[string]interface{}{
				"temporal_address":   temporalAddress,
				"temporal_namespace": temporalNamespace,
				"cron":               cronExpr,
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

			scheduleID := config.SITE_SOURCE_NAMESPACE + "-extract-schedule"

			schedule := client.ScheduleOptions{
				ID: scheduleID,
				Spec: client.ScheduleSpec{
					CronExpressions: []string{cronExpr},
				},
				Action: &client.ScheduleWorkflowAction{
					ID:        fmt.Sprintf("scheduled-%s-%d", scraper.GetExtractQueue(), time.Now().Unix()),
					Workflow:  scraper.ExtractWorkflow,
					TaskQueue: scraper.GetExtractQueue(),
					Args: []interface{}{
						scraper.ExtractWorkflowInput{
							MaxURLs:   maxURLs,
							BatchSize: batchSize,
						},
					},
				},
			}

			log.Info("Creating schedule", map[string]interface{}{
				"schedule_id": scheduleID,
				"cron":        cronExpr,
				"task_queue":  scraper.GetExtractQueue(),
			})

			handle, err := tClient.ScheduleClient().Create(ctx, schedule)
			if err != nil {
				// Try to update if already exists
				log.Info("Schedule might exist, attempting to update...", nil)

				existingHandle := tClient.ScheduleClient().GetHandle(ctx, scheduleID)
				err = existingHandle.Update(ctx, client.ScheduleUpdateOptions{
					DoUpdate: func(input client.ScheduleUpdateInput) (*client.ScheduleUpdate, error) {
						input.Description.Schedule.Spec = &schedule.Spec
						input.Description.Schedule.Action = schedule.Action
						return &client.ScheduleUpdate{
							Schedule: &input.Description.Schedule,
						}, nil
					},
				})
				if err != nil {
					return fmt.Errorf("failed to create or update schedule: %w", err)
				}

				log.Info("Schedule updated successfully", map[string]interface{}{
					"schedule_id": scheduleID,
				})
			} else {
				log.Info("Schedule created successfully", map[string]interface{}{
					"schedule_id": handle.GetID(),
				})
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&cronExpr, "cron", "0 * * * *", "Cron expression for schedule (default: hourly)")
	cmd.Flags().IntVar(&maxURLs, "max-urls", 0, "Maximum number of URLs to process per run (0 = all)")
	cmd.Flags().IntVar(&batchSize, "batch-size", 20, "Size of chunks to send to next workflow")

	return cmd
}

func newScraperScheduleDeleteCommand(temporalAddress, temporalNamespace string) *cobra.Command {
	return &cobra.Command{
		Use:   "delete",
		Short: "Delete property scraper schedule",
		Long:  `Delete the property scraper extract workflow schedule`,
		RunE: func(cmd *cobra.Command, args []string) error {
			log.Info("Deleting property scraper schedule", map[string]interface{}{
				"temporal_address":   temporalAddress,
				"temporal_namespace": temporalNamespace,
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

			scheduleID := config.SITE_SOURCE_NAMESPACE + "-extract-schedule"
			handle := tClient.ScheduleClient().GetHandle(ctx, scheduleID)

			if err := handle.Delete(ctx); err != nil {
				return fmt.Errorf("failed to delete schedule: %w", err)
			}

			log.Info("Schedule deleted successfully", map[string]interface{}{
				"schedule_id": scheduleID,
			})

			return nil
		},
	}
}

// A geração de embeddings não terá agendamento, conforme solicitado pelo usuário
