package usecases

import (
	"context"
	"monitor-bot/internal/application/interfaces"
)

type ServiceStatus struct {
	API      interfaces.Queries
	Accounts interfaces.Accounts
}

func (u ServiceStatus) Execute(ctx context.Context, id int64) (string, error) {
	if _, err := u.Accounts.Profile(ctx, id); err != nil {
		return "", err
	}
	return u.API.Health(ctx)
}
