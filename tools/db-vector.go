package tools

import (
	"github.com/spf13/cobra"
)

func newDBVectorPlayground() *cobra.Command {
	return &cobra.Command{
		Use:   "db",
		Short: "Vector DB Playground",
		RunE: func(cmd *cobra.Command, args []string) error {
			// ctx := context.Background()
			// qClient, err := qdrant.NewQdrantClient(config.QdrantClientConfig{
			// 	Address: config.QDRANT_ADDRESS,
			// 	Api:     config.QDRANT_API,
			// 	Port:    config.QDRANT_PORT,
			// })

			// if err != nil {
			// 	panic(err)
			// }

			// qClient.CreateCollection(ctx)

			return nil
		},
	}
}
