package agent

import (
	"path/filepath"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// CompactThreshold 触发压缩的消息数阈值；CompactKeep 压缩后保留的最近消息数。
// 均为 var 以便测试调整。
var (
	CompactThreshold = 200
	CompactKeep      = 100
)

// compactSummary 把被压缩的旧消息折叠为一条摘要文本。
func compactSummary(old []Message) string {
	var sb strings.Builder
	toolCalls := 0
	for _, m := range old {
		toolCalls += len(m.ToolCalls)
	}
	fmt.Fprintf(&sb, "[earlier conversation compacted: %d messages, %d tool calls hidden]\n", len(old), toolCalls)
	for _, m := range old {
		r := []rune(m.Content)
		prev := string(r)
		if len(r) > 60 {
			prev = string(r[:60]) + "…"
		}
		prev = strings.ReplaceAll(prev, "\n", " ")
		fmt.Fprintf(&sb, "- %s: %s\n", m.Role, prev)
	}
	return sb.String()
}

// MaybeCompact 消息数超阈值时压缩会话：旧消息汇总为一条摘要消息，
// 原文件改名备份（.compact-<ts>），新文件从摘要+保留消息重建（HMAC 行签名照旧）。
// 返回是否发生了压缩。
func (s *Session) MaybeCompact() (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.messages) <= CompactThreshold {
		return false, nil
	}
	keep := CompactKeep
	if keep <= 0 || keep >= len(s.messages) {
		return false, nil
	}
	old := s.messages[:len(s.messages)-keep]
	tail := s.messages[len(s.messages)-keep:]

	key, kerr := MasterKey(filepath.Dir(s.filePath))
	if kerr != nil {
		return false, kerr
	}

	// 备份旧文件
	backup := s.filePath + ".compact-" + time.Now().Format("20060102-150405")
	if err := os.Rename(s.filePath, backup); err != nil {
		return false, err
	}

	// 重建文件：摘要消息 + 保留消息
	f, err := os.OpenFile(s.filePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		// 回滚备份，保持原状
		_ = os.Rename(backup, s.filePath)
		return false, err
	}
	werr := func() error {
		defer f.Close()
		sum := Message{
			Role:    RoleUser,
			Content: compactSummary(old),
			Model:   "compact",
		}
		for _, m := range append([]Message{sum}, tail...) {
			b, err := json.Marshal(m)
			if err != nil {
				return err
			}
			if _, err := f.Write(append(signLine(key, b), 0x0A)); err != nil {
				return err
			}
		}
		return nil
	}()
	if werr != nil {
		// 写失败：删除半成品，回滚备份
		_ = f.Close()
		_ = os.Remove(s.filePath)
		_ = os.Rename(backup, s.filePath)
		return false, werr
	}

	s.messages = append([]Message{{Role: RoleUser, Content: compactSummary(old), Model: "compact", ID: newID(), CreatedAt: time.Now()}}, tail...)
	return true, nil
}