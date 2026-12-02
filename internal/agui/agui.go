// Package agui AG-UI 1.0 协议事件流（8 族 31 事件的 Go 端实现）。
// 桌面宿主经 Wails bridge 发同一事件 JSON；云宿主（M4）经 HTTP/SSE 端点发送。
// 事件类型对齐 AG-UI 1.0：RUN / TEXT_MESSAGE / TOOL_CALL / STATE / MESSAGES_SNAPSHOT /
// STEP / CUSTOM / RAW（本实现覆盖 agent loop 实际产出的子集，其余族常量保留）。
package agui

import (
	"encoding/json"
	"fmt"
)

// EventType 事件类型（AG-UI 1.0 命名）
type EventType string

// 8 族事件常量（agent loop 用到的 + 预留）
const (
	// RUN 族
	EventRunStarted   EventType = "RUN_STARTED"
	EventRunFinished  EventType = "RUN_FINISHED"
	EventRunError     EventType = "RUN_ERROR"
	// TEXT_MESSAGE 族
	EventTextMessageStart      EventType = "TEXT_MESSAGE_START"
	EventTextMessageContent    EventType = "TEXT_MESSAGE_CONTENT"
	EventTextMessageEnd        EventType = "TEXT_MESSAGE_END"
	// TOOL_CALL 族
	EventToolCallStart  EventType = "TOOL_CALL_START"
	EventToolCallArgs   EventType = "TOOL_CALL_ARGS"
	EventToolCallEnd    EventType = "TOOL_CALL_END"
	EventToolCallResult EventType = "TOOL_CALL_RESULT"
	// STATE 族
	EventStateSnapshot EventType = "STATE_SNAPSHOT"
	EventStateDelta    EventType = "STATE_DELTA"
	// MESSAGES_SNAPSHOT 族
	EventMessagesSnapshot EventType = "MESSAGES_SNAPSHOT"
	// STEP 族
	EventStepStarted EventType = "STEP_STARTED"
	EventStepFinished EventType = "STEP_FINISHED"
	// CUSTOM 族
	EventCustom EventType = "CUSTOM"
	// RAW 族
	EventRaw EventType = "RAW"
)

// Event AG-UI 事件：type + 通用字段（timestamp 非协议必需，便于前端排序）
type Event struct {
	Type      EventType `json:"type"`
	Timestamp int64     `json:"timestamp,omitempty"`
	ThreadID  string    `json:"threadId,omitempty"`
	RunID     string    `json:"runId,omitempty"`
	// 内容（按 type 取用）
	Delta      string          `json:"delta,omitempty"`            // TEXT_MESSAGE_CONTENT
	MessageID  string          `json:"messageId,omitempty"`        // TEXT_MESSAGE_*
	ToolCallID string          `json:"toolCallId,omitempty"`       // TOOL_CALL_*
	ToolCallName string        `json:"toolCallName,omitempty"`     // TOOL_CALL_START
	ParentMessageID string     `json:"parentMessageId,omitempty"`  // TOOL_CALL_*
	ArgsText   string          `json:"argsText,omitempty"`         // TOOL_CALL_ARGS
	Content    string          `json:"content,omitempty"`          // TOOL_CALL_RESULT / RAW
	Message    string          `json:"message,omitempty"`          // RUN_ERROR
	Code       string          `json:"code,omitempty"`             // RUN_ERROR
	StepName   string          `json:"stepName,omitempty"`         // STEP_*
	State      json.RawMessage `json:"state,omitempty"`            // STATE_SNAPSHOT
	Messages   json.RawMessage `json:"messages,omitempty"`         // MESSAGES_SNAPSHOT
}

// Encode 编码为 AG-UI JSON 行（SSE data: 载荷）
func (e Event) Encode() ([]byte, error) {
	if e.Timestamp == 0 {
		e.Timestamp = nowMillis()
	}
	return json.Marshal(e)
}

// SSEFrame 包成 SSE data 帧
func (e Event) SSEFrame() (string, error) {
	b, err := e.Encode()
	if err != nil {
		return "", err
	}
	return "data: " + string(b) + "\n\n", nil
}

// Encoder 有序事件编码器（可选 run/thread 前缀自动填充）
type Encoder struct {
	ThreadID string
	RunID    string
}

// NewEncoder 构造
func NewEncoder(threadID, runID string) *Encoder {
	return &Encoder{ThreadID: threadID, RunID: runID}
}

// Emit 编码一个事件（自动带 threadId/runId）
func (enc *Encoder) Emit(e Event) (string, error) {
	if e.ThreadID == "" {
		e.ThreadID = enc.ThreadID
	}
	if e.RunID == "" {
		e.RunID = enc.RunID
	}
	return e.SSEFrame()
}

// RunLifecycle 便捷方法：run 开始/结束/错误
func (enc *Encoder) RunStarted() (string, error)  { return enc.Emit(Event{Type: EventRunStarted}) }
func (enc *Encoder) RunFinished() (string, error) { return enc.Emit(Event{Type: EventRunFinished}) }
func (enc *Encoder) RunError(code, msg string) (string, error) {
	return enc.Emit(Event{Type: EventRunError, Code: code, Message: msg})
}

// TextMessageDelta 文本增量
func (enc *Encoder) TextMessageDelta(messageID, delta string) (string, error) {
	return enc.Emit(Event{Type: EventTextMessageContent, MessageID: messageID, Delta: delta})
}

// ToolCallFrame 工具调用事件三元组 + 结果
func (enc *Encoder) ToolCallFrame(callID, name, args, result string, isErr bool) ([]string, error) {
	frames := []string{}
	for _, ev := range []Event{
		{Type: EventToolCallStart, ToolCallID: callID, ToolCallName: name, ParentMessageID: "asst"},
		{Type: EventToolCallArgs, ToolCallID: callID, ArgsText: args},
		{Type: EventToolCallEnd, ToolCallID: callID},
	} {
		s, err := enc.Emit(ev)
		if err != nil {
			return nil, err
		}
		frames = append(frames, s)
	}
	res := result
	if isErr {
		res = "[error] " + result
	}
	s, err := enc.Emit(Event{Type: EventToolCallResult, ToolCallID: callID, Content: res})
	if err != nil {
		return nil, err
	}
	return append(frames, s), nil
}

func nowMillis() int64 {
	return timeNowUnixMilli()
}

var _ = fmt.Sprintf
