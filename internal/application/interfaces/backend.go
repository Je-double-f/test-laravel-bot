package interfaces

import (
	"context"
	"monitor-bot/internal/application/dto"
)

type Accounts interface {
	Profile(context.Context, int64) (dto.User, error)
	Bind(context.Context, int64, string) (dto.User, error)
	ResetCode(context.Context, int64) (string, error)
	Users(context.Context, int64, int) ([]dto.User, error)
	SetStatus(context.Context, int64, int64, string) (dto.User, error)
}
type Queries interface {
	Logs(context.Context, int64, bool, int) ([]dto.Log, error)
	Log(context.Context, int64, int64) (dto.Log, error)
	Stats(context.Context, int64) (dto.Statistics, error)
	Health(context.Context) (string, error)
}
type Monitor interface {
	Health(context.Context) (string, error)
	Recipients(context.Context) ([]int64, error)
	Claim(context.Context) ([]dto.Alert, error)
	Ack(context.Context, dto.Alert, bool) error
	Report(context.Context, string) error
}
type Messenger interface {
	Send(context.Context, int64, dto.Message) error
}
