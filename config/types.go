package config

var (
	JsonContentFileTemplate = "%s/content.json"
	TextContentFileTemplate = "%s/content.txt"
	HTMLContentFileTemplate = "%s/content.html"
)

type (
	WorkerConfig struct {
		QueueName string
	}

	TemporalClientConfig struct {
		Address   string
		Namespace string
	}

	QdrantClientConfig struct {
		Address string
		Api     string
		Port    int
	}
)
