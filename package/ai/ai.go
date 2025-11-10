package ai

type Client interface {
	Call(role, prompt string) (string, error)
	GenerateEmbeddings(content []string) ([][]float32, error)
}
