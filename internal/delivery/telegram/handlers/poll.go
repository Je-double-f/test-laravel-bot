package handlers

import (
	"context"
	"log"
	"monitor-bot/internal/application/dto"
	"monitor-bot/internal/application/interfaces"
	"time"
)

type Telegram interface {
	interfaces.Messenger
	Poll(context.Context, int64) ([]dto.Update, error)
	Answer(context.Context, string)
}

func Poll(ctx context.Context, tg Telegram, c Commands, api interfaces.Monitor) {
	var offset int64
	for ctx.Err() == nil {
		batch, err := tg.Poll(ctx, offset)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Print("telegram polling failed")
			_ = api.Report(ctx, "poll_failed")
			select {
			case <-ctx.Done():
				return
			case <-time.After(5 * time.Second):
			}
			continue
		}
		for _, u := range batch {
			if ctx.Err() != nil {
				return
			}
			offset = u.ID + 1
			if u.ChatID <= 0 || u.Text == "" {
				continue
			}
			if u.CallbackID != "" {
				tg.Answer(ctx, u.CallbackID)
			}
			m := c.Handle(ctx, u)
			if tg.Send(ctx, u.ChatID, m) != nil && ctx.Err() == nil {
				log.Print("telegram reply failed")
				_ = api.Report(ctx, "delivery_failed")
			}
		}
	}
}
