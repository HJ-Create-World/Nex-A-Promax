package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// RewindPoint 一个可回退点：某条用户消息及其在会话中的下标
type RewindPoint struct {
	LineIndex int    `json:"lineIndex"`
	MessageID string `json:"messageId"`
	Preview   string `json:"preview"`
	CreatedAt string `json:"createdAt"`
}

// ListRewindPointsForTab 列出回退点（每条 user 消息一个）
func (s *Session) ListRewindPointsForTab() []RewindPoint {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []RewindPoint
	for i, m := range s.messages {
		if m.Role == RoleUser {
			preview := m.Content
			if len(preview) > 60 {
				preview = preview[:60]
			}
			out = append(out, RewindPoint{
				LineIndex: i,
				MessageID: m.ID,
				Preview:   preview,
				CreatedAt: m.CreatedAt.Format(time.RFC3339),
			})
		}
	}
	return out
}

// RewindForTab 回退到某个回退点：该 user 消息保留，其后消息全部丢弃。
// 临时文件全量重写 + rename 原子替换；rewind 前自动 .bak 备份。
func (s *Session) RewindForTab(point RewindPoint) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if point.LineIndex < 0 || point.LineIndex >= len(s.messages) {
		return fmt.Errorf("rewind point out of range: %d/%d", point.LineIndex, len(s.messages))
	}
	if s.messages[point.LineIndex].Role != RoleUser {
		return fmt.Errorf("rewind point is not a user message: %s", s.messages[point.LineIndex].Role)
	}

	// 备份
	bak := s.filePath + ".bak-" + s.messages[point.LineIndex].CreatedAt.Format("20060102-150405")
	if data, err := os.ReadFile(s.filePath); err == nil {
		_ = os.WriteFile(bak, data, 0o644)
	}

	// 重写
	keep := s.messages[:point.LineIndex+1]
	tmp := s.filePath + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(f)
	for _, m := range keep {
		if err := enc.Encode(m); err != nil {
			f.Close()
			os.Remove(tmp)
			return err
		}
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, s.filePath); err != nil {
		os.Remove(tmp)
		return err
	}

	// 内存重放
	s.messages = nil
	return s.replayLocked()
}

// replayLocked 已持锁的回放（rewind 内部用）
func (s *Session) replayLocked() error {
	f, err := os.Open(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()
	sc := newScanner(f)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var m Message
		if err := json.Unmarshal(line, &m); err != nil {
			continue
		}
		s.messages = append(s.messages, m)
	}
	return sc.Err()
}
