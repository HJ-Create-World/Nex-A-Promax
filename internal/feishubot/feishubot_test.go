package feishubot

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestChallenge(t *testing.T) {
	b := NewBot(Config{}, nil)
	srv := httptest.NewServer(b)
	defer srv.Close()
	resp, err := http.Post(srv.URL, "application/json", strings.NewReader(`{"challenge":"abc123","type":"url_verification"}`))
	if err != nil { t.Fatal(err) }
	defer resp.Body.Close()
	var out map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if out["challenge"] != "abc123" { t.Fatalf("challenge: %v", out) }
}

func TestMessageToReply(t *testing.T) {
	var gotAuth string
	var gotChat, gotText string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "tenant_access_token"):
			_, _ = w.Write([]byte(`{"code":0,"tenant_access_token":"tok-1","expire":7200}`))
		case strings.Contains(r.URL.Path, "/im/v1/messages"):
			gotAuth = r.Header.Get("Authorization")
			var body struct {
				ReceiveID string `json:"receive_id"`
				Content   string `json:"content"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			gotChat = body.ReceiveID
			var c struct{ Text string `json:"text"` }
			_ = json.Unmarshal([]byte(body.Content), &c)
			gotText = c.Text
			_, _ = w.Write([]byte(`{"code":0}`))
		default:
			_, _ = w.Write([]byte(`{"code":0}`))
		}
	}))
	defer api.Close()

	runned := make(chan struct{})
	b := NewBot(Config{AppID: "a", AppSecret: "s", Domain: api.URL, AllowChats: []string{"*"}}, func(ctx context.Context, chatID, text string) (string, error) {
		defer close(runned)
		return "reply:" + text, nil
	})
	srv := httptest.NewServer(b)
	defer srv.Close()

	event := fmt.Sprintf(`{"header":{"event_type":"im.message.receive_v1"},"event":{"message":{"chat_id":"chat-9","message_type":"text","content":"{\"text\":\"hello agent\"}"}}}`)
	resp, err := http.Post(srv.URL, "application/json", strings.NewReader(event))
	if err != nil { t.Fatal(err) }
	resp.Body.Close()

	select {
	case <-runned:
	case <-time.After(5 * time.Second):
		t.Fatal("runner not called")
	}
	// 等异步回复
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if gotChat == "chat-9" && gotText == "reply:hello agent" && gotAuth == "Bearer tok-1" { return }
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("reply: chat=%q text=%q auth=%q", gotChat, gotText, gotAuth)
}

func TestExtractText(t *testing.T) {
	if got := extractText(`{"text":"hi there"}`); got != "hi there" { t.Fatalf("got %q", got) }
	if got := extractText("garbage"); got != "" { t.Fatalf("got %q", got) }
	if got := extractText(""); got != "" { t.Fatalf("got %q", got) }
}

func TestTokenCacheAndError(t *testing.T) {
	n := 0
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		_, _ = w.Write([]byte(`{"code":0,"tenant_access_token":"tok-x","expire":7200}`))
	}))
	defer api.Close()
	b := NewBot(Config{AppID: "a", AppSecret: "s", Domain: api.URL, AllowChats: []string{"*"}}, nil)
	ctx := context.Background()
	tok1, err := b.tenantToken(ctx)
	if err != nil { t.Fatal(err) }
	tok2, err := b.tenantToken(ctx)
	if err != nil { t.Fatal(err) }
	if tok1 != tok2 || tok1 != "tok-x" { t.Fatalf("tokens: %q %q", tok1, tok2) }
	if n != 1 { t.Fatalf("api called %d times, want 1 (cached)", n) }

	// 错误路径
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"code":9999,"msg":"bad secret"}`))
	}))
	defer bad.Close()
	b2 := NewBot(Config{Domain: bad.URL}, nil)
	if _, err := b2.tenantToken(ctx); err == nil { t.Fatal("want error") }
}
