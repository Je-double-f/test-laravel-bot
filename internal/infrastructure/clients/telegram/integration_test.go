//go:build integration

package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"monitor-bot/internal/application/dto"
	"monitor-bot/internal/application/usecases"
	"monitor-bot/internal/delivery/telegram/handlers"
	"monitor-bot/internal/domain"
	"monitor-bot/internal/infrastructure/clients/backend"
)

// Run against a disposable, empty service with one pre-created test super admin.
func TestLaravelRoundTrip(t *testing.T) {
	base := os.Getenv("TEST_API")
	if base == "" {
		t.Skip("TEST_API is not set")
	}
	key := os.Getenv("TEST_BOT_API_KEY")
	secret := os.Getenv("TEST_ADMIN_PASSWORD")
	if len(key) < 32 || secret == "" {
		t.Fatal("missing test credentials")
	}
	ctx := context.Background()
	type obj = map[string]any
	request := func(method, path, token string, body obj, expected int) obj {
		t.Helper()
		data, _ := json.Marshal(body)
		req, _ := http.NewRequest(method, base+path, bytes.NewReader(data))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		client := http.Client{Timeout: 8 * time.Second}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var response struct {
			Data  json.RawMessage
			Error string
		}
		if json.NewDecoder(res.Body).Decode(&response) != nil || res.StatusCode != expected {
			t.Fatalf("%s %s expected %d got %d (%s)", method, path, expected, res.StatusCode, response.Error)
		}
		v := obj{}
		_ = json.Unmarshal(response.Data, &v)
		return v
	}
	login := func(email, password string, status int) obj {
		return request("POST", "/auth/login", "", obj{"email": email, "password": password}, status)
	}
	account := "member@example.org"
	pass := "correct-horse-198231"
	profile := request("POST", "/auth/register", "", obj{"email": account, "password": pass, "password_confirmation": pass, "role": "SUPER_ADMIN"}, 201)
	if profile["status"] != "PENDING" || profile["role"] != "ADMIN" {
		t.Fatal("incorrect defaults")
	}
	userID := int64(profile["id"].(float64))
	login(account, pass, 403)
	request("GET", "/me", "bad", nil, 401)
	request("POST", "/bot/alerts/claim", "wrong", nil, 401)
	admin := login("root@example.org", secret, 200)["access_token"].(string)
	request("GET", "/bot/recipients", admin, nil, 401)
	request("GET", "/users", key, nil, 401)
	api := backend.New(base, key)
	handle := handlers.New(api, api)
	run := func(chat int64, text string) string {
		return handle.Handle(ctx, dto.Update{ChatID: chat, Text: text}).Text
	}
	link := func(jwt string, chat int64) {
		t.Helper()
		code := request("POST", "/telegram/link", jwt, nil, 200)["code"].(string)
		if !strings.Contains(run(chat, "/auth "+code), "Привязан") {
			t.Fatal("bind failed")
		}
		if _, e := api.Bind(ctx, chat+200, code); e == nil {
			t.Fatal("binding code replayed")
		}
	}
	link(admin, 100001)
	if !strings.Contains(run(100001, "/users"), account) {
		t.Fatal("users list")
	}
	if !strings.Contains(run(100001, fmt.Sprintf("/activate %d", userID)), "ACTIVE") {
		t.Fatal("activation")
	}
	tokens := login(account, pass, 200)
	jwt := tokens["access_token"].(string)
	refresh := obj{"refresh_token": tokens["refresh_token"]}
	jwt = request("POST", "/auth/refresh", "", refresh, 200)["access_token"].(string)
	request("POST", "/auth/refresh", "", refresh, 401)
	request("GET", "/users", jwt, nil, 403)
	link(jwt, 100002)
	if _, err := api.Users(ctx, 100002, 1); err != domain.ErrAccess {
		t.Fatal("normal user accessed admins")
	}
	if !strings.Contains(run(100002, "/me"), account) || !strings.Contains(run(100002, "/status"), "UP") {
		t.Fatal("profile or health")
	}
	ids, err := api.Recipients(ctx)
	if err != nil || len(ids) != 2 {
		t.Fatal("recipients")
	}
	for i := 0; i < 3; i++ {
		if err = api.Report(ctx, "worker_failed"); err != nil {
			t.Fatal("event", err)
		}
	}
	items, err := api.Logs(ctx, 100002, true, 1)
	if err != nil || len(items) != 1 || items[0].Count != 3 {
		t.Fatalf("deduplication failed: count=%d error=%v", len(items), err)
	}
	if !strings.Contains(run(100002, "/errors"), "worker_failed") || !strings.Contains(run(100002, "/logs"), "registration_pending") {
		t.Fatal("log list")
	}
	if !strings.Contains(run(100002, fmt.Sprintf("/trace %d", items[0].ID)), "integration_test.go") {
		t.Fatal("trace")
	}
	stats, err := api.Stats(ctx, 100002)
	if err != nil || stats.Levels["ERROR"] != 3 || stats.Unique != 1 {
		t.Fatal("stats", err)
	}
	request("GET", "/logs?level=ERROR", jwt, nil, 200)
	request("POST", "/bot/events", key, obj{"code": "invalid-secret-payload"}, 422)
	sent := make(chan int64, 5)
	tg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m struct {
			Chat int64 `json:"chat_id"`
			Text string
		}
		_ = json.NewDecoder(r.Body).Decode(&m)
		if r.URL.Path != "/sendMessage" || !strings.Contains(m.Text, "worker_failed") {
			t.Error("incorrect message")
		}
		sent <- m.Chat
		fmt.Fprint(w, `{"ok":true,"result":{}}`)
	}))
	defer tg.Close()
	d := usecases.DeliverAlerts{API: api, Sender: &Client{tg.URL + "/", tg.Client()}}
	for i := 0; i < 2; i++ {
		if err := d.Execute(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if len(sent) != 2 || <-sent == <-sent {
		t.Fatal("expected exactly one per recipient")
	}
	next := "new-random-test-pass"
	code, err := api.ResetCode(ctx, 100002)
	if err != nil {
		t.Fatal(err)
	}
	reset := obj{"code": code, "password": next, "password_confirmation": next}
	request("POST", "/auth/reset", "", reset, 200)
	request("POST", "/auth/reset", "", reset, 422)
	request("GET", "/me", jwt, nil, 401)
	login(account, pass, 401)
	jwt = login(account, next, 200)["access_token"].(string)
	if !strings.Contains(run(100001, fmt.Sprintf("/block %d", userID)), "BLOCKED") {
		t.Fatal("block")
	}
	request("GET", "/me", jwt, nil, 401)
	if _, err = api.Profile(ctx, 100002); err != domain.ErrAccess {
		t.Fatal("blocked account still has telegram access")
	}
	request("POST", "/auth/logout", admin, obj{"all": true}, 200)
	request("GET", "/me", admin, nil, 401)
}
