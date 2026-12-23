package usecases

import (
	"context"
	"monitor-bot/internal/application/dto"
	"monitor-bot/internal/application/interfaces"
)

type ListAccounts struct{ API interfaces.Accounts }

func (u ListAccounts) Execute(ctx context.Context, id int64, page int) ([]dto.User, error) {
	return u.API.Users(ctx, id, page)
}
