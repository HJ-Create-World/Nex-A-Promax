package agui

import (
	"sync"
	"testing"
	"time"
)

// 慢订阅者（chan 满缓冲）不阻塞发布方，且丢的是中间帧（SSE 允许）
func TestHubSlowSubscriberNoBlock(t *testing.T) {
	h := NewHub()
	ch, cancel := h.Subscribe()
	defer cancel()
	// 不读 ch，灌满 64 缓冲 + 多余帧
	for i := 0; i < 100; i++ {
		h.Publish("frame-" + itoa(i))
	}
	// Publish 必须返回（无死锁）：到这就说明没阻塞
	// chan 里应是前 64 帧
	if len(ch) != 64 {
		t.Fatalf("want 64 buffered frames, got %d", len(ch))
	}
	got := <-ch
	if got != "frame-0" {
		t.Fatalf("first frame = %s, want frame-0", got)
	}
}

// buffer 环形裁剪：超 128 帧后 Subscribe 补发的是最近 128 帧
func TestHubBufferTrim(t *testing.T) {
	h := NewHub()
	for i := 0; i < 150; i++ {
		h.Publish("f-" + itoa(i))
	}
	// 订阅 chan 缓冲 64，补发 128 帧会在 Subscribe 内阻塞——开 goroutine 边发边读，
	// 断言“最早收到的是 f-22（150-128）”+ 总量 128（读 goroutine 计数）
	ch, cancel := h.Subscribe()
	defer cancel()
	got := make([]string, 0, 128)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for len(got) < 128 {
			got = append(got, <-ch)
		}
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("replay not drained in time: got %d", len(got))
	}
	if len(got) != 128 {
		t.Fatalf("want 128 replayed, got %d", len(got))
	}
	// 最早一帧是 f-22（150-128），最新一帧是 f-149
	if got[0] != "f-22" {
		t.Fatalf("oldest replayed = %s, want f-22", got[0])
	}
	if got[127] != "f-149" {
		t.Fatalf("newest replayed = %s, want f-149", got[127])
	}
}

// 多订阅者广播：各自独立收到，取消后不再收
func TestHubMultiSubscriber(t *testing.T) {
	h := NewHub()
	ch1, c1 := h.Subscribe()
	ch2, c2 := h.Subscribe()
	h.Publish("hello")
	if <-ch1 != "hello" || <-ch2 != "hello" {
		t.Fatal("both subscribers should get the frame")
	}
	c1()
	h.Publish("second")
	if <-ch2 != "second" {
		t.Fatal("ch2 should still get frames after c1 cancelled")
	}
	// ch1 不应有新帧（延迟确认一下）
	time.Sleep(30 * time.Millisecond)
	if len(ch1) != 0 {
		t.Fatalf("cancelled subscriber got %d extra frames", len(ch1))
	}
	_ = c2
}

// 并发发布不死锁不 panic（race 下由 go test -race CI 验证）
func TestHubConcurrentPublish(t *testing.T) {
	h := NewHub()
	_, cancel := h.Subscribe()
	defer cancel()
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				h.Publish("g")
			}
		}()
	}
	wg.Wait()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}