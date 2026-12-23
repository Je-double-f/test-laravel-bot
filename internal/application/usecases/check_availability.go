package usecases

import (
	"context"
	"monitor-bot/internal/application/dto"
	"monitor-bot/internal/application/interfaces"
	"monitor-bot/internal/domain"
)

type CheckAvailability struct {
	API        interfaces.Monitor
	Sender     interfaces.Messenger
	Fallback   []int64
	state      domain.Availability
	recipients []int64
	pending    map[int64]string
	outage     bool
}

// One worker owns the state. Health messages carry no log data.
func (h *CheckAvailability) Execute(ctx context.Context) error {
	status, err := h.API.Health(ctx)
	if err != nil {
		status = "DOWN"
	} else if ids, e := h.API.Recipients(ctx); e == nil {
		h.recipients = ids
	}
	previous := h.state.Last
	if h.state.Observe(status) {
		text := "Сервис снова доступен."
		if status == "DOWN" {
			text = "Сервис недоступен после трёх проверок подряд."
			h.outage = true
		}
		if status == "DEGRADED" {
			text = "Сервис работает с ограничениями. Проверьте Redis."
		}
		h.pending = map[int64]string{}
		for _, id := range append(append([]int64{}, h.recipients...), h.Fallback...) {
			h.pending[id] = text
		}
		if previous == "DOWN" || status == "UP" {
			_ = h.API.Report(ctx, "backend_recovered")
		}
	}
	if status != "DOWN" && h.outage && h.API.Report(ctx, "backend_unavailable") == nil {
		h.outage = false
	}
	for id, text := range h.pending {
		e := h.Sender.Send(ctx, id, dto.Message{Text: text})
		if e == nil || e == domain.ErrUnreachable {
			delete(h.pending, id)
		} else {
			err = e
		}
	}
	return err
}
