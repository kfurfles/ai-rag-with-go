package scraper

import (
	"fmt"
	"time"

	env "github.com/kfurfles/hfa/config"
	"go.temporal.io/sdk/log"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	QueryExtractStatus    = "query-extract-status"
	MaxParallelActivities = 10
)

func GetNamespace() string {
	return env.SITE_SOURCE_NAMESPACE
}

func GetExtractQueue() string {
	return env.SITE_SOURCE_NAMESPACE + "-extract-queue"
}

func GetExtractWorkflowIDTemplate() string {
	return "extract-" + env.SITE_SOURCE_NAMESPACE + "-%d"
}

type (
	// ExtractWorkflowInput defines the input for the extract workflow
	ExtractWorkflowInput struct {
		MaxURLs   int // limit URLs to process, useful for testing
		BatchSize int
	}

	// ExtractWorkflowOutput defines the output of the extract workflow
	ExtractWorkflowOutput struct {
		URLsFound      int
		URLsProcessed  int
		SuccessCount   int
		FailureCount   int
		ProcessedPaths []string
	}

	// QueryExtractStatusOutput for query handler
	QueryExtractStatusOutput struct {
		URLsFound      int      `json:"urls_found"`
		URLsProcessed  int      `json:"urls_processed"`
		SuccessCount   int      `json:"success_count"`
		FailureCount   int      `json:"failure_count"`
		ProcessedPaths []string `json:"processed_paths"`
	}

	// extractWorkflow encapsulates workflow state and dependencies
	extractWorkflow struct {
		workflow.Context
		logger   log.Logger
		activity Activity

		// Workflow state
		state ExtractWorkflowOutput
	}

	// PropertyExtractionResult holds the result of a single property extraction
	PropertyExtractionResult struct {
		URL      string
		FilePath string
		Error    error
	}
)

func newExtractWorkflow(ctx workflow.Context) *extractWorkflow {
	return &extractWorkflow{
		Context: workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
			StartToCloseTimeout: 10 * time.Minute,
			TaskQueue:           GetExtractQueue(),

			RetryPolicy: &temporal.RetryPolicy{
				MaximumAttempts: 3,
				InitialInterval: time.Second * 30,
			},
		}),
		logger:   workflow.GetLogger(ctx),
		activity: Activity{},
		state:    ExtractWorkflowOutput{},
	}
}

func ExtractWorkflow(ctx workflow.Context, input ExtractWorkflowInput) (ExtractWorkflowOutput, error) {
	w := newExtractWorkflow(ctx)
	return w.run(input)
}

func (w *extractWorkflow) run(input ExtractWorkflowInput) (ExtractWorkflowOutput, error) {
	// Ensure BatchSize is at least 1
	if input.BatchSize < 1 {
		input.BatchSize = 1
	}

	// Determine the maximum allowed BatchSize
	maxBatchSize := 30
	if input.MaxURLs > 0 && input.MaxURLs < maxBatchSize {
		maxBatchSize = input.MaxURLs
	}

	// Apply the maximum limit
	if input.BatchSize > maxBatchSize {
		input.BatchSize = maxBatchSize
	}

	w.logger.Info("Starting Extract Property Workflow")

	if err := workflow.SetQueryHandler(w.Context, QueryExtractStatus, w.handleQueryStatus); err != nil {
		w.logger.Error("Failed to set query handler", "error", err)
		return w.state, err
	}

	urls, err := w.getAllLinks()
	if err != nil {
		return w.state, err
	}

	w.state.URLsFound = len(urls)
	w.logger.Info("URLs discovered", "count", w.state.URLsFound)

	if input.MaxURLs > 0 && input.MaxURLs < len(urls) {
		urls = urls[:input.MaxURLs]
		w.logger.Info("Limited URLs to process", "max", input.MaxURLs)
	}

	if err := w.processURLsInParallel(urls, input.BatchSize); err != nil {
		return w.state, err
	}

	// chunks := slices.Chunk(w.state.ProcessedPaths, input.BatchSize)
	// i := 1
	// for c := range chunks {
	// 	if err := w.startProcessWorkflow(c, i); err != nil {
	// 		return w.state, nil
	// 	}
	// 	i++
	// }
	// w.state.URLsProcessed
	w.logger.Info("Extract workflow completed successfully",
		"urls_found", w.state.URLsFound,
		"urls_processed", w.state.URLsProcessed,
		"success", w.state.SuccessCount,
		"failures", w.state.FailureCount)

	return w.state, nil
}

func (w *extractWorkflow) getAllLinks() ([]string, error) {
	var output FetchLinksOutput
	if err := workflow.ExecuteActivity(w.Context, w.activity.FetchLinks).Get(w.Context, &output); err != nil {
		w.logger.Error("Failed to get property links", "error", err)
		return nil, fmt.Errorf("get all links activity failed: %w", err)
	}
	return output.Links, nil
}

func (w *extractWorkflow) processURLsInParallel(urls []string, chunkSize int) error {
	if len(urls) == 0 {
		w.logger.Warn("No URLs to process")
		return nil
	}

	for i := 0; i < len(urls); i += MaxParallelActivities {
		end := i + MaxParallelActivities
		if end > len(urls) {
			end = len(urls)
		}

		batch := urls[i:end]
		if err := w.processBatch(batch, chunkSize); err != nil {
			return err
		}
	}

	return nil
}

func (w *extractWorkflow) processBatch(urls []string, chunkSize int) error {
	futures := make([]workflow.Future, len(urls))

	for i, url := range urls {
		futures[i] = workflow.ExecuteActivity(w.Context, w.activity.ExtractPropertyByUrl, ExtractPropertyByUrlInput{Url: url})
	}

	chunkList := []string{}
	// idx := 1

	for i, future := range futures {
		url := urls[i]
		w.state.URLsProcessed++

		var output ExtractPropertyByUrlOutput
		if err := future.Get(w.Context, &output); err != nil {
			w.state.FailureCount++
			w.logger.Error("Failed to extract property", "url", url, "error", err)
			continue
		}

		w.state.SuccessCount++
		w.state.ProcessedPaths = append(w.state.ProcessedPaths, output.Folder)
		chunkList = append(chunkList, output.Folder)
		// if len(chunkList) == chunkSize {
		// 	w.startProcessWorkflow(chunkList, idx)
		// 	idx++
		// 	chunkList = []string{}
		// }
		w.logger.Info("Property processed successfully", "url", url, "path", output.Folder)
	}

	// w.startProcessWorkflow(chunkList, idx)

	return nil
}

func (w *extractWorkflow) handleQueryStatus() (QueryExtractStatusOutput, error) {
	return QueryExtractStatusOutput{
		URLsFound:      w.state.URLsFound,
		URLsProcessed:  w.state.URLsProcessed,
		FailureCount:   w.state.FailureCount,
		SuccessCount:   w.state.SuccessCount,
		ProcessedPaths: w.state.ProcessedPaths,
	}, nil
}
