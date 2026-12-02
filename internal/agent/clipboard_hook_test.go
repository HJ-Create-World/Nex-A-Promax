package agent

import (
	"context"
	"strings"
	"testing"
)

func TestGrabClipboardNotConfigured(t *testing.T) {
	l := NewLoop(nil, nil, nil, LoopEvents{})
	_, err := l.grabClipboard()
	if err == nil || !strings.Contains(err.Error(), "not configured") {
		t.Fatalf("want not configured, got %v", err)
	}
	// 路由也认这个工具名（routeExecute 分支存在性）——nil tools 会 panic？不：分支在 l.tools.Execute 之前 return。但 grabClipboard 在未配置时先报错，安全。
	_ = context.Background()
}