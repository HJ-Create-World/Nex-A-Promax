package approval

import (
	"fmt"
	"sync"
)

// UIApprover 通过前端弹窗收集裁决：
// Emit 事件 "approval:request" -> 前端显示卡片 -> 用户点 Allow/Deny -> 前端调 SetApprovalDecisionForTab(id, allow, remember)
type UIApprover struct {
	mu       sync.Mutex
	emit     func(event string, data ...interface{})
	waiting  map[string]chan Decision
	nextID   int
	timeout  CancelFunc
}

// CancelFunc 审批超时取消（简化：不引入 time 依赖的接口）
type CancelFunc func()

// NewUIApprover emit: Wails EventsEmit 桥
func NewUIApprover(emit func(event string, data ...interface{})) *UIApprover {
	return &UIApprover{emit: emit, waiting: map[string]chan Decision{}}
}

// ApproveRequest 实现 Approver：发事件并阻塞等待（由 loop goroutine 调用，不占 UI 线程）
func (u *UIApprover) ApproveRequest(req Request) Decision {
	u.mu.Lock()
	u.nextID++
	id := fmt.Sprintf("apr-%d", u.nextID)
	ch := make(chan Decision, 1)
	u.waiting[id] = ch
	u.mu.Unlock()

	defer func() {
		u.mu.Lock()
		delete(u.waiting, id)
		u.mu.Unlock()
	}()

	payload := map[string]interface{}{
		"id":        id,
		"hookPoint": req.HookPoint,
		"toolName":  req.ToolName,
		"toolInput": req.ToolInput,
		"provider":  req.Provider,
	}
	u.emit("approval:request", payload)
	d := <-ch
	d.Rule = "interactive"
	return d
}

// Resolve 前端回执（app.go 绑定调用）
func (u *UIApprover) Resolve(id string, allow bool, reason string) bool {
	u.mu.Lock()
	ch, ok := u.waiting[id]
	u.mu.Unlock()
	if !ok {
		return false
	}
	v := VDeny
	if allow {
		v = VAllow
	}
	ch <- Decision{Verdict: v, Reason: reason}
	return true
}
