package dto

type User struct {
	ID                  int64
	Email, Role, Status string
}
type Frame struct {
	File, Function string
	Line           int
}
type Log struct {
	ID                  int64
	Source, Code, Level string
	Count               int64  `json:"occurrences_count"`
	Last                string `json:"last_seen_at"`
	Trace               []Frame
}
type Statistics struct {
	Total   int64
	Levels  map[string]int64
	Unique  int64 `json:"unique_errors"`
	Outages int64
}
type Alert struct {
	ID                               int64
	EventID                          int64 `json:"event_id"`
	ChatID                           int64 `json:"chat_id"`
	Kind, Level, Source, Code, Lease string
	Amount                           int64
}
type Button struct{ Label, Action string }
type Message struct {
	Text    string
	Buttons []Button
}
type Update struct {
	ID, ChatID       int64
	Text, CallbackID string
}
