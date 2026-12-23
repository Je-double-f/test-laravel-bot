package usecases

import (
	"context"
	"monitor-bot/internal/application/dto"
	"monitor-bot/internal/application/interfaces"
	"monitor-bot/internal/domain"
)

type LogDetails struct{ API interfaces.Queries }

func (u LogDetails) Execute(ctx context.Context, id, eventID int64) (dto.Log, error) {
	if eventID <= 0 {
		return dto.Log{}, domain.ErrInput
	}
	return u.API.Log(ctx, id, eventID)
}
