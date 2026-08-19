package gutils

import (
	"context"
	"io"
	"log/slog"

	"github.com/skypbc/goutils/gerrors"
)

// Close закрывает ресурс и если задан уровень логирования, то логирует ошибку закрытия при ее наличии.
func Close(closer io.Closer, level ...slog.Level) {
	if closer == nil {
		return
	}
	if len(level) == 0 {
		_ = closer.Close()
		return
	}
	if err := closer.Close(); err != nil {
		err = gerrors.WrapWithSkip(2, err)
		slog.Log(context.Background(), level[0], `Error closing resource: `+err.Error())
		return
	}
}
