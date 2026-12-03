package agui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

// Hub 一个 tab 的事件总线（订阅者 chan + 最近缓冲）
type Hub struct {
	mu     sync.Mutex
	subs   map[chan string]struct{}
	buffer []string // 最近 128 帧，供慢订阅者补发
	closed bool
}

// NewHub 事件总线
func NewHub() *Hub {
	return &Hub{subs: map[chan string]struct{}{}}
}

// Publish 广播一帧（非阻塞：满缓冲的订阅者丢帧计数，不阻塞发布方）
func (h *Hub) Publish(frame string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	h.buffer = append(h.buffer, frame)
	if len(h.buffer) > 128 {
		h.buffer = h.buffer[len(h.buffer)-128:]
	}
	for ch := range h.subs {
		select {
		case ch <- frame:
		default: // 订阅者慢，跳过这帧（SSE 允许丢中间增量）
		}
	}
}

// Subscribe 订阅；返回 chan 与取消函数（补发 buffer）
func (h *Hub) Subscribe() (<-chan string, func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	// 播放缓冲需要 chan 有足够容量，否则补发会在持锁状态下阻塞（死锁）
	ch := make(chan string, len(h.buffer)+64)
	for _, f := range h.buffer {
		ch <- f
	}
	h.subs[ch] = struct{}{}
	return ch, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.subs, ch)
	}
}

// Registry tabID → Hub（云宿主桥）
type Registry struct {
	mu   sync.Mutex
	hubs map[string]*Hub
}

// NewRegistry 空注册表
func NewRegistry() *Registry {
	return &Registry{hubs: map[string]*Hub{}}
}

// HubFor 取/建 tab 的 hub
func (r *Registry) HubFor(tabID string) *Hub {
	r.mu.Lock()
	defer r.mu.Unlock()
	if h, ok := r.hubs[tabID]; ok {
		return h
	}
	h := NewHub()
	r.hubs[tabID] = h
	return h
}

// Publisher frame 回调（挂给 agent.AGUIBridge 的 OnFrame）
func (r *Registry) Publisher(tabID string) func(string) {
	h := r.HubFor(tabID)
	return h.Publish
}

// TurnRunner 云宿主注入的 turn 触发器（通常包一层 loop.RunTurnForTab）
type TurnRunner func(tabID, userText string) error

// Server AG-UI HTTP 端点：
//
//	GET  /api/events?tab=<id>   SSE 事件流
//	POST /api/turn              {"tabId":"...","text":"..."} 触发一轮（同步等 turn 结束）
//	GET  /api/health            探活
type Server struct {
	Reg    *Registry
	Runner TurnRunner
}

// ServeHTTP 路由
func (s *Server) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	switch {
	case req.URL.Path == "/api/health":
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	case req.URL.Path == "/api/events" && req.Method == http.MethodGet:
		s.serveEvents(w, req)
	case req.URL.Path == "/api/turn" && req.Method == http.MethodPost:
		s.serveTurn(w, req)
	default:
		http.NotFound(w, req)
	}
}

func (s *Server) serveEvents(w http.ResponseWriter, req *http.Request) {
	tabID := req.URL.Query().Get("tab")
	if tabID == "" {
		http.Error(w, "tab required", http.StatusBadRequest)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	h := s.Reg.HubFor(tabID)
	ch, cancel := h.Subscribe()
	defer cancel()
	// 首帧注释防代理缓冲
	fmt.Fprint(w, ": stream ok\n\n")
	flusher.Flush()
	for {
		select {
		case <-req.Context().Done():
			return
		case frame := <-ch:
			fmt.Fprint(w, frame)
			flusher.Flush()
		}
	}
}

func (s *Server) serveTurn(w http.ResponseWriter, req *http.Request) {
	var body struct {
		TabID string `json:"tabId"`
		Text  string `json:"text"`
	}
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		http.Error(w, "bad json: "+err.Error(), http.StatusBadRequest)
		return
	}
	if body.TabID == "" || body.Text == "" {
		http.Error(w, "tabId and text required", http.StatusBadRequest)
		return
	}
	if s.Runner == nil {
		http.Error(w, "runner not configured", http.StatusServiceUnavailable)
		return
	}
	if err := s.Runner(body.TabID, body.Text); err != nil {
		// turn 失败也回 200（错误已经通过 RUN_ERROR 帧流出去），但带 X-NexA-Error 头
		w.Header().Set("X-NexA-Error", err.Error())
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("started"))
}
