package nivel1

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/kfurfles/hfa/config"
	"github.com/kfurfles/hfa/package/helpers"
	"go.temporal.io/sdk/log"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	Namespace   = "nivel1-embedding"
	Queue       = "nivel1-embedding-queue"
	WorkflowID  = "nivel1-embedding-%s"
	QueryStatus = "query-nivel1-status"

	// Collections seguindo padrão level{N}_{source}_{strategy}
	CollectionJson = "level1_json_direct"
	CollectionText = "level1_text_direct"
	CollectionHtml = "level1_html_direct"

	MaxParallelActivities = 1
)

type (
	GenerateNivel1WorkflowInput struct {
		Folders []string
		Source  string
	}
	GenerateNivel1WorkflowOutput struct {
		Success []*PropertyState
		Failed  []*PropertyState
		Source  string
	}
	PropertyState struct {
		Error         error  `json:"error"`
		Folder        string `json:"folder"`
		GenerateEmbed bool
	}
	QueryNivel1StatusOutput struct {
		Source string `json:"source"`
	}
	generateNivel1Workflow struct {
		workflow.Context
		logger   log.Logger
		activity Activity

		state GenerateNivel1WorkflowOutput
	}
)

func newGenerateNivel1Workflow(ctx workflow.Context) *generateNivel1Workflow {
	return &generateNivel1Workflow{
		Context: workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
			StartToCloseTimeout: 10 * time.Minute,
			TaskQueue:           Queue,

			RetryPolicy: &temporal.RetryPolicy{
				MaximumAttempts: 3,
				InitialInterval: time.Second * 5,
			},
		}),
		logger:   workflow.GetLogger(ctx),
		activity: Activity{},
		state:    GenerateNivel1WorkflowOutput{},
	}
}

func GenerateNivel1EmbeddingWorkflow(ctx workflow.Context, input GenerateNivel1WorkflowInput) (GenerateNivel1WorkflowOutput, error) {
	w := newGenerateNivel1Workflow(ctx)
	return w.run(input)
}

func (w *generateNivel1Workflow) run(input GenerateNivel1WorkflowInput) (GenerateNivel1WorkflowOutput, error) {
	w.logger.Info("Starting Nivel1 Embedding Workflow")
	w.state.Source = input.Source
	w.state.Success = []*PropertyState{}
	w.state.Failed = []*PropertyState{}

	if err := workflow.SetQueryHandler(w.Context, QueryStatus, w.handleQueryStatus); err != nil {
		w.logger.Error("Failed to set query handler", "error", err)
		return w.state, err
	}

	err := w.verifyDocumentToEmbedding(w.state.Source, input.Folders)
	if err != nil {
		return w.state, err
	}

	if len(w.state.Success) > 0 {
		w.logger.Info(fmt.Sprintf("Nivel1: %d documents to generate embeddings", len(w.state.Success)))
	}

	if len(w.state.Failed) > 0 {
		w.logger.Info(fmt.Sprintf("Nivel1: %d documents with errors", len(w.state.Failed)))
	}

	if err := w.generateJsonEmbeddings(); err != nil {
		return w.state, err
	}

	return w.state, nil
}

func (w *generateNivel1Workflow) verifyDocumentToEmbedding(source string, folders []string) error {
	var output VerifyPropertyDocumentsOutput
	if err := workflow.ExecuteActivity(w.Context, w.activity.VerifyPropertyDocuments, VerifyPropertyDocumentsInput{
		Folders: folders,
		Source:  source,
	}).Get(w.Context, &output); err != nil {
		w.logger.Error("Failed to get verify documents", "error", err)
		return fmt.Errorf("verify document for embedding activity failed: %w", err)
	}

	for _, doc := range output.Failed {
		err := errors.Join(doc.Errors...)
		w.state.Failed = append(w.state.Failed, &PropertyState{
			Error:         err,
			Folder:        doc.Folder,
			GenerateEmbed: false,
		})
	}

	for _, doc := range output.Success {
		w.state.Success = append(w.state.Success, &PropertyState{
			Error:         nil,
			Folder:        doc.Folder,
			GenerateEmbed: false,
		})
	}

	return nil
}

func (w *generateNivel1Workflow) generateJsonEmbeddings() error {
	templates := []GenerateEmbeddingInput{
		{
			Template:   config.JsonContentFileTemplate,
			Collection: CollectionJson,
		},
		{
			Template:   config.HTMLContentFileTemplate,
			Collection: CollectionHtml,
		},
		{
			Template:   config.TextContentFileTemplate,
			Collection: CollectionText,
		},
	}

	for _, t := range templates {
		for chunk := range slices.Chunk(w.state.Success, 50) {
			input := GenerateEmbeddingsTemplateInput{
				Template:       t.Template,
				CollectionName: t.Collection,
				Source:         w.state.Source,
				Folders: helpers.Map(chunk, func(p *PropertyState) string {
					return p.Folder
				}),
			}
			if err := workflow.ExecuteActivity(w.Context, w.activity.GenerateByFileEmbeddings, input).Get(w.Context, nil); err != nil {
				return err
			}

			for _, i := range chunk {
				i.GenerateEmbed = true
			}
		}
	}

	return nil
}

func (w *generateNivel1Workflow) handleQueryStatus() (QueryNivel1StatusOutput, error) {
	return QueryNivel1StatusOutput{
		Source: w.state.Source,
	}, nil
}
