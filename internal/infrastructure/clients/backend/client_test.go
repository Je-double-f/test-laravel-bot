package backend

import (
	"context"
	"encoding/json"
	"errors"
	"monitor-bot/internal/domain"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Test the HTTP boundary without the Laravel repository, Redis, or a database.
func TestBackendContract(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		chat := r.Header.Get("X-Telegram-Id")
		if r.URL.Path != "/api/v1/health" && auth != "Bearer test-service-key" {
			t.Error("service key missing")
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /api/v1/health":
			if auth != "" || chat != "" {
				t.Error("unexpected identity on health")
			}
			w.Write([]byte(`{"data":{"status":"UP"}}`))
		case "GET /api/v1/bot/errors":
			if chat != "901" || r.URL.Query().Get("page") != "2" {
				t.Error("actor or page incorrect")
			}
			w.Write([]byte(`{"data":[{"id":7,"level":"ERROR","code":"test_error","occurrences_count":9}]}`))
		case "GET /api/v1/bot/users":
			if chat != "901" {
				t.Error("missing telegram ID")
			}
			w.WriteHeader(http.StatusForbidden)
		case "POST /api/v1/bot/alerts/claim":
			if chat != "" {
				t.Error("unexpected actor on service endpoint")
			}
			w.Write([]byte(`{"data":[{"id":11,"chat_id":901,"event_id":7,"lease":"test-lease"}]}`))
		case "POST /api/v1/bot/alerts/11/ack":
			var ack struct {
				Lease  string
				Failed bool
			}
			if json.NewDecoder(r.Body).Decode(&ack) != nil || ack.Lease != "test-lease" || ack.Failed {
				t.Error("invalid ack")
			}
			w.Write([]byte(`{"data":true}`))
		default:
			t.Errorf("unexpected endpoint %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	c := New(server.URL+"/api/v1/", "test-service-key")
	ctx := context.Background()
	if status, err := c.Health(ctx); err != nil || status != "UP" {
		t.Fatal(status, err)
	}
	items, err := c.Logs(ctx, 901, true, 2)
	if err != nil || len(items) != 1 || items[0].Count != 9 {
		t.Fatal("incorrect events response", err)
	}
	if _, err = c.Users(ctx, 901, 1); !errors.Is(err, domain.ErrAccess) {
		t.Fatal("incorrect access result", err)
	}
	alerts, err := c.Claim(ctx)
	if err != nil || len(alerts) != 1 || alerts[0].ChatID != 901 || alerts[0].EventID != 7 {
		t.Fatal("incorrect delivery response", err)
	}
	if err = c.Ack(ctx, alerts[0], false); err != nil {
		t.Fatal(err)
	}
}
