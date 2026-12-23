package usecases

import (
	"context"
	"monitor-bot/internal/application/interfaces"

	"monitor-bot/internal/domain"
)

type RequestReset struct{ API interfaces.Accounts }

func (u RequestReset) Execute(ctx context.Context, id int64, confirmed bool) (string, error) {
	if !confirmed {
		return "", domain.ErrInput
	}
	return u.API.ResetCode(ctx, id)
}
