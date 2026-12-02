package agent

import (
	"fmt"

	"github.com/hj/nex-a-promax/internal/tool/clipboard"
)

// grabClipboard 读剪贴板图片存 ClipboardDir，返回引用路径。
func (l *Loop) grabClipboard() (string, error) {
	if l.ClipboardDir == "" {
		return "", fmt.Errorf("clipboard image not configured")
	}
	p, err := clipboard.SaveTo(l.ClipboardDir)
	if err != nil {
		return "", err
	}
	return "clipboard image saved: " + p, nil
}