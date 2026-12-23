package usecases

import (
	"context"
	"monitor-bot/internal/application/dto"
	"monitor-bot/internal/application/interfaces"
	"monitor-bot/internal/domain"
	"testing"
)

type fake struct {
	interfaces.Monitor
	failure error
	acks    int
	failed  bool
	sent    int
	status  string
}

func (f *fake) Claim(context.Context) ([]dto.Alert, error) {
	return []dto.Alert{{ID: 1, ChatID: 1}}, nil
}
func (f *fake) Ack(_ context.Context, _ dto.Alert, failed bool) error {
	f.acks++
	f.failed = failed
	return nil
}
func (f *fake) Send(context.Context, int64, dto.Message) error { f.sent++; return f.failure }
func (f *fake) Recipients(context.Context) ([]int64, error)    { return []int64{20}, nil }
func (f *fake) Health(context.Context) (string, error)         { return f.status, nil }
func (f *fake) Report(context.Context, string) error           { return nil }
func TestAck(t *testing.T) {
	for _, err := range []error{nil, domain.ErrTelegram, domain.ErrUnreachable} {
		f := &fake{failure: err}
		_ = (DeliverAlerts{API: f, Sender: f}).Execute(context.Background())
		if (err == domain.ErrTelegram) != (f.acks == 0) || f.failed != (err == domain.ErrUnreachable) {
			t.Fatal("incorrect delivery result")
		}
	}
}
func TestOutage(t *testing.T) {
	f := &fake{}
	h := CheckAvailability{API: f, Sender: f, Fallback: []int64{20}}
	for _, v := range []string{"UP", "DOWN", "DOWN", "DOWN", "DOWN", "UP"} {
		f.status = v
		_ = h.Execute(context.Background())
	}
	if f.sent != 2 {
		t.Fatalf("want one failure and one recovery, got %d", f.sent)
	}
}
