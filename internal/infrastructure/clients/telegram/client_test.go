package telegram

import (
	"context"
	"encoding/json"
	"fmt"
	"monitor-bot/internal/application/dto"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPrivateMessagesAndCallbacks(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/getUpdates":
			fmt.Fprint(w, `{"ok":true,"result":[
 {"update_id":1,"message":{"from":{"id":19},"chat":{"id":19,"type":"private"},"text":"/logs"}},
 {"update_id":2,"message":{"from":{"id":19},"chat":{"id":-42,"type":"group"},"text":"/stats"}},
 {"update_id":3,"callback_query":{"id":"ok","from":{"id":19},"message":{"chat":{"id":19,"type":"private"}},"data":"/trace 5"}},
 {"update_id":4,"message":{"from":{"id":19},"chat":{"id":20,"type":"private"},"text":"/me"}}
 ]}`)
		case "/sendMessage":
			var data map[string]any
			_ = json.NewDecoder(r.Body).Decode(&data)
			if data["chat_id"] != float64(19) || data["text"] != "test" || data["protect_content"] != true {
				t.Error("bad sendMessage")
			}
			fmt.Fprint(w, `{"ok":true,"result":{}}`)
		default:
			t.Error("unexpected path")
		}
	}))
	defer s.Close()
	c := &Client{s.URL + "/", s.Client()}
	updates, err := c.Poll(context.Background(), 0)
	if err != nil || len(updates) != 4 || updates[0].ChatID != 19 || updates[1].ChatID != 0 || updates[2].CallbackID != "ok" || updates[2].Text != "/trace 5" || updates[3].ChatID != 0 {
		t.Fatal("incorrect private-chat filtering")
	}
	if err = c.Send(context.Background(), 19, dto.Message{Text: "test"}); err != nil {
		t.Fatal(err)
	}
}
