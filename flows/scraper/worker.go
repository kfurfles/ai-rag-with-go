package scraper

import (
	"log"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

// Worker encapsulates the Temporal worker for property extraction
type Worker struct {
	worker   worker.Worker
	tClient  client.Client
	activity *Activity
}

// NewWorker creates a new property scraper worker with all workflows and activities registered
func NewWorker(tClient client.Client, activity *Activity) *Worker {
	w := worker.New(tClient, GetExtractQueue(), worker.Options{
		MaxConcurrentActivityExecutionSize: MaxParallelActivities,
	})

	// Register workflows
	w.RegisterWorkflow(ExtractWorkflow)

	// Register activities
	w.RegisterActivity(activity.FetchLinks)
	w.RegisterActivity(activity.ExtractPropertyByUrl)

	return &Worker{
		worker:   w,
		tClient:  tClient,
		activity: activity,
	}
}

// Start initializes and starts the worker
func (w *Worker) Start() error {
	log.Println("Starting property scraper extract worker on queue:", GetExtractQueue())
	return w.worker.Run(worker.InterruptCh())
}

// Stop gracefully shuts down the worker
func (w *Worker) Stop() {
	log.Println("Stopping property scraper extract worker")
	w.worker.Stop()
}
