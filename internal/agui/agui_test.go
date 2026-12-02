package agui

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestEncodeAndSSE(t *testing.T) {
	enc := NewEncoder("t1", "r1")
	frame, err := enc.TextMessageDelta("m1", "hello")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(frame, "data: ") || !strings.HasSuffix(frame, "\n\n") {
		t.Fatalf("sse frame: %q", frame)
	}
	var ev Event
	payload := strings.TrimSuffix(strings.TrimPrefix(frame, "data: "), "\n\n")
	if err := json.Unmarshal([]byte(payload), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.Type != EventTextMessageContent || ev.Delta != "hello" || ev.ThreadID != "t1" || ev.RunID != "r1" {
		t.Fatalf("decoded: %+v", ev)
	}
}

func TestToolCallFrame(t *testing.T) {
	enc := NewEncoder("t", "r")
	frames, err := enc.ToolCallFrame("c1", "run_command", "{\"cmd\":\"ls\"}", "ok", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(frames) != 4 {
		t.Fatalf("want 4 frames, got %d", len(frames))
	}
	types := []EventType{}
	for _, f := range frames {
		var ev Event
		if err := json.Unmarshal([]byte(strings.TrimSuffix(strings.TrimPrefix(f, "data: "), "\n\n")), &ev); err != nil {
			t.Fatal(err)
		}
		types = append(types, ev.Type)
	}
	want := []EventType{EventToolCallStart, EventToolCallArgs, EventToolCallEnd, EventToolCallResult}
	for i := range want {
		if types[i] != want[i] {
			t.Fatalf("order: %v", types)
		}
	}
	// 错误结果带前缀
	errFrames, _ := enc.ToolCallFrame("c2", "x", "{}", "boom", true)
	var last Event
	_ = json.Unmarshal([]byte(strings.TrimSuffix(strings.TrimPrefix(errFrames[3], "data: "), "\n\n")), &last)
	if !strings.Contains(last.Content, "[error]") {
		t.Fatalf("error content: %q", last.Content)
	}
}

func TestRunLifecycle(t *testing.T) {
	enc := NewEncoder("t", "r")
	s, _ := enc.RunStarted()
	if !strings.Contains(s, "RUN_STARTED") {
		t.Fatalf("start: %q", s)
	}
	e, _ := enc.RunError("E1", "bad")
	if !strings.Contains(e, "RUN_ERROR") || !strings.Contains(e, "E1") {
		t.Fatalf("error: %q", e)
	}
}
