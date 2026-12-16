package appui

import (
	"context"

	"github.com/alimy/graem/internal/model"
)

func (a *App) downloadBytes(ctx context.Context, loc model.MediaLocation) ([]byte, error) {
	if a.media != nil {
		return a.media.Bytes(ctx, loc)
	}
	return a.service.Download(ctx, loc)
}
