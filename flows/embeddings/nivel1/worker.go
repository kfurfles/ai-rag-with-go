package nivel1

import (
	"log"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

type Worker struct {
	worker   worker.Worker
	tClient  client.Client
	activity *Activity
}

func NewWorker(tClient client.Client, activity *Activity) *Worker {
	w := worker.New(tClient, Queue, worker.Options{
		MaxConcurrentActivityExecutionSize: MaxParallelActivities,
	})

	w.RegisterWorkflow(GenerateNivel1EmbeddingWorkflow)

	w.RegisterActivity(activity.VerifyPropertyDocuments)
	w.RegisterActivity(activity.GenerateByFileEmbeddings)
	// w.RegisterActivity(activity.GenerateJsonEmbeddings)
	// w.RegisterActivity(activity.GenerateTextEmbeddings)
	// w.RegisterActivity(activity.GenerateHtmlEmbeddings)

	return &Worker{
		worker:   w,
		tClient:  tClient,
		activity: activity,
	}
}

func (w *Worker) Start() error {
	log.Println("Starting Nivel1 Embedding worker on queue:", Queue)
	return w.worker.Run(worker.InterruptCh())
}

func (w *Worker) Stop() {
	log.Println("Stopping Nivel1 Embedding worker")
	w.worker.Stop()
}
