package agent

import (
	"bufio"
	"crypto/rand"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

func cryptoRead(b []byte) (int, error) { return rand.Read(b) }

// Role 消息角色
type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

// Message 会话消息（wire 无关的内部表示；provider 层负责与 anthropic/openai wire 互转）
type Message struct {
	ID         string     `json:"id"`
	Role       Role       `json:"role"`
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"toolCalls,omitempty"`
	ToolCallID string     `json:"toolCallId,omitempty"`
	Model      string     `json:"model,omitempty"`
	Tokens     TokenUsage `json:"tokens,omitempty"`
	CreatedAt  time.Time  `json:"createdAt"`
}

// ToolCall 模型发起的工具调用
type ToolCall struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Input string `json:"input"`
}

// TokenUsage 用量（usage_records 落库用）
type TokenUsage struct {
	Input     int `json:"input"`
	Output    int `json:"output"`
	Reasoning int `json:"reasoning"`
	Cached    int `json:"cached"`
}

// Session 一个 Tab 的会话运行时：.jsonl append-only 落盘
type Session struct {
	mu       sync.Mutex
	tabID    string
	filePath string
	messages []Message
}

// sessionFileName .jsonl 文件名
func sessionFileName(tabID string) string {
	return "session_" + tabID + ".jsonl"
}

// OpenSession 打开（或恢复）Tab 会话：从 .jsonl 回放历史
func OpenSession(dataDir, tabID string) (*Session, error) {
	p := filepath.Join(dataDir, "sessions", sessionFileName(tabID))
	s := &Session{tabID: tabID, filePath: p}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return nil, err
	}
	if err := s.replay(); err != nil {
		return nil, err
	}
	return s, nil
}

// newScanner 大行安全的 scanner（16MB 上限）
func newScanner(f *os.File) *bufio.Scanner {
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1024*1024), 16*1024*1024)
	return sc
}

// replay 从 .jsonl 回放（崩溃恢复的基础）
func (s *Session) replay() error {
	f, err := os.Open(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()
	key, _ := MasterKey(filepath.Dir(s.filePath))
	sc := newScanner(f)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		body := line
		if !isLegacyLine(line) && key != nil {
			v, verr := verifyLine(key, line)
			if verr != nil {
				continue // 篡改/损坏行 fail-closed 跳过
			}
			body = v
		}
		var m Message
		if err := json.Unmarshal(body, &m); err != nil {
			continue
		}
		s.messages = append(s.messages, m)
	}
	return sc.Err()
}

// Append 追加消息（内存 + append 落盘）
func (s *Session) Append(m Message) error {
	m.ID = newID()
	m.CreatedAt = time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	key, kerr := MasterKey(filepath.Dir(s.filePath))
	if kerr != nil {
		return kerr
	}
	f, err := os.OpenFile(s.filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write(append(signLine(key, b), 0x0A)); err != nil {
		return err
	}
	s.messages = append(s.messages, m)
	return nil
}

// Messages 返回历史副本
func (s *Session) Messages() []Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Message, len(s.messages))
	copy(out, s.messages)
	return out
}

// FilePath 会话文件路径
func (s *Session) FilePath() string { return s.filePath }

// TabID 所属 Tab
func (s *Session) TabID() string { return s.tabID }

// LastN 返回最近 n 条消息（agent loop 上下文窗口裁剪用）
// ContextStats 估算当前会话的上下文占用（F2.1 可视化用）。
// chars = 全部消息内容字符数；approxTokens ≈ chars/4（CJK 按字符算偏保守）；
// toolCalls 统计工具调用条数。
func (s *Session) ContextStats() (chars int, approxTokens int, msgs int, toolCalls int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	msgs = len(s.messages)
	for _, m := range s.messages {
		chars += len([]rune(m.Content))
		toolCalls += len(m.ToolCalls)
	}
	approxTokens = chars / 4
	return
}

func (s *Session) LastN(n int) []Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	if n <= 0 || len(s.messages) <= n {
		out := make([]Message, len(s.messages))
		copy(out, s.messages)
		return out
	}
	out := make([]Message, n)
	copy(out, s.messages[len(s.messages)-n:])
	return out
}