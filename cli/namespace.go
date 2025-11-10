package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/kfurfles/hfa/config"
	"github.com/kfurfles/hfa/flows"
	"github.com/kfurfles/hfa/package/log"
	"github.com/spf13/cobra"
	"go.temporal.io/api/operatorservice/v1"
	"go.temporal.io/api/workflowservice/v1"
	"go.temporal.io/sdk/client"
	"google.golang.org/protobuf/types/known/durationpb"
)

func NewNamespaceCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "namespace",
		Short: "Manage Temporal namespaces",
		Long:  `Create and manage Temporal namespaces`,
	}

	cmd.AddCommand(newNamespaceCreateCommand())

	return cmd
}

func newNamespaceCreateCommand() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create required Temporal namespaces",
		Long: `Create the required namespaces in Temporal (scraper, nivel1-embedding).
		
Use --force to delete ALL existing namespaces first (except temporal-system and default)`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			log.Info("Creating Temporal namespaces", map[string]interface{}{
				"temporal_address": config.TEMPORAL_ADDRESS,
				"force":            force,
			})

			// Create namespace client options
			options := client.Options{
				HostPort: config.TEMPORAL_ADDRESS,
			}

			// Get namespace client
			nsClient, err := client.NewNamespaceClient(options)
			if err != nil {
				return fmt.Errorf("failed to create namespace client: %w", err)
			}
			defer nsClient.Close()

			// Create a regular Temporal client for operator service access
			tClient, err := client.Dial(options)
			if err != nil {
				return fmt.Errorf("failed to create temporal client: %w", err)
			}
			defer tClient.Close()

			// Step 1: If force flag is set, delete ALL existing namespaces
			if force {
				log.Warn("Force flag set - deleting ALL existing namespaces", map[string]interface{}{
					"temporal_address": config.TEMPORAL_ADDRESS,
				})

				// List all namespaces using WorkflowService
				listResp, err := tClient.WorkflowService().ListNamespaces(ctx, &workflowservice.ListNamespacesRequest{
					PageSize: 100,
				})
				if err != nil {
					return fmt.Errorf("failed to list namespaces: %w", err)
				}

				existingNamespaces := []string{}
				for _, nsInfo := range listResp.GetNamespaces() {
					nsName := nsInfo.GetNamespaceInfo().GetName()
					// Skip system namespaces
					if nsName != "temporal-system" && nsName != "default" {
						existingNamespaces = append(existingNamespaces, nsName)
					}
				}

				log.Info("Found namespaces to delete", map[string]interface{}{
					"count":      len(existingNamespaces),
					"namespaces": existingNamespaces,
				})

				// Delete each namespace
				for _, ns := range existingNamespaces {
					log.Info("Deleting namespace", map[string]interface{}{
						"namespace": ns,
					})

					_, err = tClient.OperatorService().DeleteNamespace(ctx, &operatorservice.DeleteNamespaceRequest{
						Namespace: ns,
					})

					if err != nil {
						log.Error("Failed to delete namespace", map[string]interface{}{
							"namespace": ns,
							"error":     err.Error(),
						})
						// Continue deleting other namespaces even if one fails
						continue
					}

					log.Info("Namespace deleted successfully", map[string]interface{}{
						"namespace": ns,
					})
				}

				// Wait for deletions to complete
				if len(existingNamespaces) > 0 {
					log.Info("Waiting for namespace deletions to complete...", nil)
					time.Sleep(3 * time.Second)
				}
			}

			// Step 2: Create required namespaces
			namespaces := []string{
				flows.GetScraperNamespace(),
				flows.Nivel1Namespace,
			}

			log.Info("Creating namespaces", map[string]interface{}{
				"count":      len(namespaces),
				"namespaces": namespaces,
			})

			for _, ns := range namespaces {
				log.Info("Creating namespace", map[string]interface{}{
					"namespace": ns,
				})

				// Create namespace
				retention := 7 * 24 * time.Hour // 7 days retention
				err = nsClient.Register(ctx, &workflowservice.RegisterNamespaceRequest{
					Namespace:                        ns,
					WorkflowExecutionRetentionPeriod: durationpb.New(retention),
					Description:                      fmt.Sprintf("Namespace for %s workflows", ns),
				})

				if err != nil {
					return fmt.Errorf("failed to create namespace %s: %w", ns, err)
				}

				log.Info("Namespace created successfully", map[string]interface{}{
					"namespace": ns,
					"retention": retention.String(),
				})
			}

			log.Info("All namespaces created successfully", map[string]interface{}{
				"namespaces": namespaces,
			})

			return nil
		},
	}

	cmd.Flags().BoolVar(&force, "force", false, "Delete ALL existing namespaces first, then create fresh ones (WARNING: Deletes all workflow executions!)")

	return cmd
}
