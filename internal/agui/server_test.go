package agui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHubPublishSubscribe(t *testing.T) {
	h := NewHub()
	h.Publish("frame-1")
	ch, cancel := h.Subscribe()
	defer cancel()
	// 补发 buffer
	select {
	case f := <-ch:
		if f != "frame-1" {
			t.Fatalf("got %s", f)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting buffered frame")
	}
	h.Publish("frame-2")
	select {
	case f := <-ch:
		if f != "frame-2" {
			t.Fatalf("live got %s", f)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting live frame")
	}
}

func TestServerSSEAndTurn(t *testing.T) {
	reg := NewRegistry()
	ran := false
	s := &Server{
		Reg: reg,
		Runner: func(tabID, text string) error {
			ran = true
			// 模拟 turn 中发帧
			enc := NewEncoder(tabID, "r1")
			f, _ := enc.TextMessageDelta("m1", "hi")
			reg.Publisher(tabID)(f)
			return nil
		},
	}
	srv := httptest.NewServer(s)
	defer srv.Close()

	// SSE 订阅（后台；ctx 控制退出避免 Close 挂死）
	ctx, cancelCtx := context.WithCancel(context.Background())
	defer cancelCtx()
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/events?tab=t1", nil)
	evCh := make(chan string, 16)
	go func() {
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return
		}
		defer resp.Body.Close()
		buf := make([]byte, 4096)
		for {
			n, err := resp.Body.Read(buf)
			if n > 0 {
				evCh <- string(buf[:n])
			}
			if err != nil {
				return
			}
		}
	}()
	time.Sleep(100 * time.Millisecond) // 让订阅先建立

	// 触发 turn
	resp, err := http.Post(srv.URL+"/api/turn", "application/json", strings.NewReader(`{"tabId":"t1","text":"hello"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if !ran {
		t.Fatal("runner not called")
	}

	// 收 SSE 帧
	deadline := time.After(2 * time.Second)
	var acc strings.Builder
	for {
		select {
		case chunk := <-evCh:
			acc.WriteString(chunk)
			if strings.Contains(acc.String(), "TEXT_MESSAGE_CONTENT") {
				return // 收到文本增量帧
			}
		case <-deadline:
			t.Fatalf("no AG-UI frame via SSE, got: %q", acc.String())
		}
	}
}

func TestServerTurnValidation(t *testing.T) {
	s := &Server{Reg: NewRegistry()}
	srv := httptest.NewServer(s)
	defer srv.Close()
	// 缺参
	resp, err := http.Post(srv.URL+"/api/turn", "application/json", strings.NewReader(`{"tabId":""}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatalf("want 400, got %d", resp.StatusCode)
	}
	// runner 未配置
	resp2, _ := http.Post(srv.URL+"/api/turn", "application/json", strings.NewReader(`{"tabId":"t","text":"x"}`))
	resp2.Body.Close()
	if resp2.StatusCode != 503 {
		t.Fatalf("want 503, got %d", resp2.StatusCode)
	}
}