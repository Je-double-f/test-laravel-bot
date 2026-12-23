package usecases

import (
	"context"
	"monitor-bot/internal/application/dto"
	"monitor-bot/internal/application/interfaces"
)

type ViewProfile struct{ API interfaces.Accounts }

func (u ViewProfile) Execute(ctx context.Context, id int64) (dto.User, error) {
	return u.API.Profile(ctx, id)
}
