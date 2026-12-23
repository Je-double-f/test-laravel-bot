package usecases

import (
	"context"
	"monitor-bot/internal/application/dto"
	"monitor-bot/internal/application/interfaces"
)

type ListLogs struct{ API interfaces.Queries }

func (u ListLogs) Execute(ctx context.Context, id int64, errorsOnly bool, page int) ([]dto.Log, error) {
	return u.API.Logs(ctx, id, errorsOnly, page)
}
