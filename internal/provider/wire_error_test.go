package provider

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// 非.OK 状态码：错误信息带状态码与响应体片段
func TestStreamChatHTTPStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"bad key"}`))
	}))
	defer srv.Close()
	c := NewOpenAICompatClient(srv.URL, "sk-wrong")
	_, err := c.StreamChat(context.Background(), ChatRequest{Model: "m", Messages: []ChatMessage{{Role: "user", Content: "hi"}}}, func(StreamEvent) error { return nil })
	if err == nil {
		t.Fatal("want error for 401")
	}
	if !strings.Contains(err.Error(), "401") || !strings.Contains(err.Error(), "bad key") {
		t.Fatalf("err missing status/body: %v", err)
	}
}

// 连接失败：包装为 provider http 错误
func TestStreamChatConnRefused(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close()
	c := NewOpenAICompatClient(url, "k")
	_, err := c.StreamChat(context.Background(), ChatRequest{Model: "m", Messages: []ChatMessage{{Role: "user", Content: "hi"}}}, func(StreamEvent) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "provider http") {
		t.Fatalf("want provider http error, got %v", err)
	}
}

// ctx 取消：请求中断返回错误
func TestStreamChatCtxCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(3 * time.Second)
	}))
	defer srv.Close()
	c := NewOpenAICompatClient(srv.URL, "k")
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, err := c.StreamChat(ctx, ChatRequest{Model: "m", Messages: []ChatMessage{{Role: "user", Content: "hi"}}}, func(StreamEvent) error { return nil })
	if err == nil {
		t.Fatal("want error on ctx deadline")
	}
}

// onEvent 返回错误：立即中断流且错误上抛
func TestStreamChatOnEventAbort(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"A\"}}]}\n\n"))
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"B\"}}]}\n\n"))
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer srv.Close()
	c := NewOpenAICompatClient(srv.URL, "k")
	n := 0
	abort := errors.New("stop now")
	_, err := c.StreamChat(context.Background(), ChatRequest{Model: "m", Messages: []ChatMessage{{Role: "user", Content: "hi"}}}, func(StreamEvent) error {
		n++
		if n >= 1 {
			return abort
		}
		return nil
	})
	if !errors.Is(err, abort) {
		t.Fatalf("want abort error, got %v", err)
	}
	if n != 1 {
		t.Fatalf("onEvent called %d times, want 1", n)
	}
}