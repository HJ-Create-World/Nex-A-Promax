package agent

import (
	"github.com/hj/nex-a-promax/internal/agui"
)

// AGUIBridge 把 loop 事件转成 AG-UI 帧，转发给 OnFrame（桌面宿主发 Wails 事件；云宿主发 SSE）。
// nil 安全：未挂载时各方法返回 false。
type AGUIBridge struct {
	enc *agui.Encoder
	// OnFrame 每帧回调（SSE data 行）
	OnFrame func(frame string)
}

// NewAGUIBridge threadID 即 tabID，runID 每 turn 生成
func NewAGUIBridge(tabID, runID string, onFrame func(string)) *AGUIBridge {
	return &AGUIBridge{enc: agui.NewEncoder(tabID, runID), OnFrame: onFrame}
}

// TextDelta assistant 文本增量
func (b *AGUIBridge) TextDelta(delta string) {
	if b == nil || b.OnFrame == nil || delta == "" {
		return
	}
	if f, err := b.enc.TextMessageDelta("asst", delta); err == nil {
		b.OnFrame(f)
	}
}

// ToolCall 工具调用完成帧组
func (b *AGUIBridge) ToolCall(callID, name, args, result string, isErr bool) {
	if b == nil || b.OnFrame == nil {
		return
	}
	frames, err := b.enc.ToolCallFrame(callID, name, args, result, isErr)
	if err != nil {
		return
	}
	for _, f := range frames {
		b.OnFrame(f)
	}
}

// RunError run 级错误
func (b *AGUIBridge) RunError(code, msg string) {
	if b == nil || b.OnFrame == nil {
		return
	}
	if f, err := b.enc.RunError(code, msg); err == nil {
		b.OnFrame(f)
	}
}
