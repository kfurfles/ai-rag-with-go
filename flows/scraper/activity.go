package scraper

import (
	"context"

	env "github.com/kfurfles/hfa/config"
	"github.com/kfurfles/hfa/package/fs"
	"github.com/kfurfles/hfa/package/fs/minio"
)

type Activity struct {
	Ctx context.Context
	FS  fs.BaseFileSystem
}

func GetScraperSource() string {
	return env.SITE_SOURCE_NAME
}

func newScraperFileSystem(ctx context.Context) *minio.Client {
	return minio.NewMinioClient(minio.ClientParams{
		Endpoint:  env.MINIO_ENDPOINT,
		AccessKey: env.MINIO_ACCESS_KEY,
		SecretKey: env.MINIO_SECRET_KEY,
		Recreate:  false,
		SSL:       env.MINIO_SSL,
		Name:      GetScraperSource(),
		Ctx:       ctx,
	})
}

func NewActivity(ctx context.Context) *Activity {
	client := newScraperFileSystem(ctx)

	return &Activity{
		FS:  client,
		Ctx: ctx,
	}
}
