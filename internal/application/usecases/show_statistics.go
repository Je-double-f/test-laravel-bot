package usecases

import (
	"context"
	"monitor-bot/internal/application/dto"
	"monitor-bot/internal/application/interfaces"
)

type ShowStatistics struct{ API interfaces.Queries }

func (u ShowStatistics) Execute(ctx context.Context, id int64) (dto.Statistics, error) {
	return u.API.Stats(ctx, id)
}
