package nivel1

import (
	"context"

	env "github.com/kfurfles/hfa/config"
	"github.com/kfurfles/hfa/package/fs"
	"github.com/kfurfles/hfa/package/fs/minio"
)

func newFileSystem(ctx context.Context, folderBase string) fs.BaseFileSystem {
	return minio.NewMinioClient(minio.ClientParams{
		Endpoint:  env.MINIO_ENDPOINT,
		AccessKey: env.MINIO_ACCESS_KEY,
		SecretKey: env.MINIO_SECRET_KEY,
		Recreate:  false,
		SSL:       env.MINIO_SSL,
		Name:      folderBase,
		Ctx:       ctx,
	})
}

func (a *Activity) getFsBySource(source string) fs.BaseFileSystem {
	if fs, exist := a.FsMap[source]; exist {
		return fs
	}

	a.FsMap[source] = newFileSystem(a.Ctx, source)
	return a.FsMap[source]
}
