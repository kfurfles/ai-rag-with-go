package nivel1

import (
	"context"

	"github.com/kfurfles/hfa/package/ai"
	"github.com/kfurfles/hfa/package/fs"
	q "github.com/qdrant/go-client/qdrant"
)

type Activity struct {
	Ctx      context.Context
	QClient  *q.Client
	AIClient ai.Client
	FsMap    map[string]fs.BaseFileSystem
}

func NewActivity(ctx context.Context, q *q.Client, g ai.Client) *Activity {
	return &Activity{
		Ctx:      ctx,
		QClient:  q,
		AIClient: g,
		FsMap:    make(map[string]fs.BaseFileSystem),
	}
}
