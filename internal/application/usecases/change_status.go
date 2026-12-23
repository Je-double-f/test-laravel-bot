package usecases

import (
	"context"
	"monitor-bot/internal/application/dto"
	"monitor-bot/internal/application/interfaces"
	"monitor-bot/internal/domain"
)

type ChangeStatus struct{ API interfaces.Accounts }

func (u ChangeStatus) Execute(ctx context.Context, id, target int64, block bool) (dto.User, error) {
	if target <= 0 {
		return dto.User{}, domain.ErrInput
	}
	status := "ACTIVE"
	if block {
		status = "BLOCKED"
	}
	return u.API.SetStatus(ctx, id, target, status)
}
