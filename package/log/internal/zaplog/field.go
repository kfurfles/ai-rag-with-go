package zaplog

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Field = zapcore.Field

func Any(key string, value interface{}) Field {
	return zap.Any(key, value)
}
