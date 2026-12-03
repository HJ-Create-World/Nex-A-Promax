package feishubot

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// postEvent 向 bot 发一条 im.message.receive_v1 事件
func postEvent(t *testing.T, b *Bot, chatID, text string) {
	t.Helper()
	content := `{"text":"` + text + `"}`
	body := `{"header":{"event_type":"im.message.receive_v1"},"event":{"message":{"chat_id":"` + chatID + `","message_type":"text","content":"` + strings.ReplaceAll(content, `"`, `\"`) + `"}}}`
	srv := httptest.NewServer(b)
	defer srv.Close()
	resp, err := http.Post(srv.URL, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
}

func TestAllowList(t *testing.T) {
	var got []string
	runner := func(ctx context.Context, chatID, text string) (string, error) {
		got = append(got, chatID+"|"+text)
		return "ok", nil
	}
	mk := func() (*Bot, *httptest.Server) {
		b := NewBot(Config{AppID: "a", AppSecret: "s", AllowChats: []string{"chat-ok"}}, runner)
		s := httptest.NewServer(b)
		return b, s
	}
	_, _ = mk()

	b := NewBot(Config{AppID: "a", AppSecret: "s", AllowChats: []string{"chat-ok"}}, runner)
	postEvent(t, b, "chat-ok", "hello")
	postEvent(t, b, "chat-bad", "intrude")
	time.Sleep(100 * time.Millisecond)
	if len(got) != 1 || got[0] != "chat-ok|hello" {
		t.Fatalf("runner calls = %v, want only chat-ok|hello", got)
	}
}

func TestAllowListEmptyFailsClosed(t *testing.T) {
	var got []string
	runner := func(ctx context.Context, chatID, text string) (string, error) {
		got = append(got, chatID)
		return "ok", nil
	}
	b := NewBot(Config{AppID: "a", AppSecret: "s"}, runner) // 空 AllowChats
	postEvent(t, b, "any-chat", "hi")
	time.Sleep(100 * time.Millisecond)
	if len(got) != 0 {
		t.Fatalf("empty allowlist must fail closed, got %v", got)
	}
}

func TestAllowListWildcard(t *testing.T) {
	var got []string
	runner := func(ctx context.Context, chatID, text string) (string, error) {
		got = append(got, chatID)
		return "ok", nil
	}
	b := NewBot(Config{AppID: "a", AppSecret: "s", AllowChats: []string{"*"}}, runner)
	postEvent(t, b, "chat-x", "hi")
	time.Sleep(100 * time.Millisecond)
	if len(got) != 1 || got[0] != "chat-x" {
		t.Fatalf("wildcard must allow any chat, got %v", got)
	}
}