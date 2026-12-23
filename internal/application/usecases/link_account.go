package usecases

import (
	"context"
	"monitor-bot/internal/application/dto"
	"monitor-bot/internal/application/interfaces"
	"monitor-bot/internal/domain"
)

type LinkAccount struct{ API interfaces.Accounts }

func (u LinkAccount) Execute(ctx context.Context, id int64, code string) (dto.User, error) {
	if len(code) != 32 {
		return dto.User{}, domain.ErrInput
	}
	return u.API.Bind(ctx, id, code)
}
