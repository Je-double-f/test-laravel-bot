package usecases

import (
	"context"
	"errors"
	"fmt"
	"monitor-bot/internal/application/dto"
	"monitor-bot/internal/application/interfaces"
	"monitor-bot/internal/domain"
)

type DeliverAlerts struct {
	API    interfaces.Monitor
	Sender interfaces.Messenger
}

func (d DeliverAlerts) Execute(ctx context.Context) error {
	alerts, err := d.API.Claim(ctx)
	if err != nil {
		return err
	}
	var last error
	for _, a := range alerts {
		title := "Ошибка"
		if a.Kind == "summary" {
			title = "Сводка за 5 минут"
		}
		msg := dto.Message{Text: fmt.Sprintf("%s · %s · %s\n#%d %s\nСобытий в окне: %d", title, a.Level, a.Source, a.EventID, a.Code, a.Amount), Buttons: []dto.Button{{Label: "Стек вызовов", Action: fmt.Sprintf("/trace %d", a.EventID)}}}
		e := d.Sender.Send(ctx, a.ChatID, msg)
		if e != nil && !errors.Is(e, domain.ErrUnreachable) {
			last = e
			continue
		}
		if e = d.API.Ack(ctx, a, e != nil); e != nil {
			last = e
		}
	}
	return last
}
