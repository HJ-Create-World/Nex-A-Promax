package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSessionHMACIntegrity(t *testing.T) {
	dataDir := t.TempDir()
	s, err := OpenSession(dataDir, "tam")
	if err != nil { t.Fatal(err) }
	if err := s.Append(Message{Role: RoleUser, Content: "first"}); err != nil { t.Fatal(err) }
	if err := s.Append(Message{Role: RoleAssistant, Content: "reply"}); err != nil { t.Fatal(err) }

	// 磁盘上行是签名行
	raw, _ := os.ReadFile(s.FilePath())
	if !strings.HasPrefix(string(raw), "mac:") { t.Fatalf("unsigned line: %q", raw[:40]) }

	// 篡改最后一行内容 → 重开时坏行被跳过
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	last := lines[len(lines)-1]
	bodyIdx := strings.Index(last, "|")
	lines[len(lines)-1] = last[:bodyIdx+1] + strings.Replace(last[bodyIdx+1:], "reply", "HACKED", 1)
	_ = os.WriteFile(s.FilePath(), []byte(strings.Join(lines, "\n")+"\n"), 0o644)

	s2, err := OpenSession(dataDir, "tam")
	if err != nil { t.Fatal(err) }
	msgs := s2.Messages()
	if len(msgs) != 1 { t.Fatalf("want 1 (tampered skipped), got %d", len(msgs)) }
	if msgs[0].Content != "first" { t.Fatalf("kept msg: %q", msgs[0].Content) }
}

func TestSessionLegacyLines(t *testing.T) {
	dataDir := t.TempDir()
	p := filepath.Join(dataDir, "sessions", sessionFileName("legacy"))
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	legacy := "{\"id\":\"m1\",\"role\":\"user\",\"content\":\"old line\",\"createdAt\":\"2026-01-01T00:00:00Z\"}\n"
	_ = os.WriteFile(p, []byte(legacy), 0o644)

	s, err := OpenSession(dataDir, "legacy")
	if err != nil { t.Fatal(err) }
	if len(s.Messages()) != 1 || s.Messages()[0].Content != "old line" {
		t.Fatalf("legacy replay: %+v", s.Messages())
	}

	// 追加新消息走签名行，与 legacy 行共存
	if err := s.Append(Message{Role: RoleAssistant, Content: "new"}); err != nil { t.Fatal(err) }
	s2, _ := OpenSession(dataDir, "legacy")
	if len(s2.Messages()) != 2 { t.Fatalf("mixed: %d", len(s2.Messages())) }
}

func TestMasterKeyPersistence(t *testing.T) {
	dataDir := t.TempDir()
	k1, err := MasterKey(dataDir)
	if err != nil { t.Fatal(err) }
	if len(k1) != 32 { t.Fatalf("len: %d", len(k1)) }
	k2, err := MasterKey(dataDir)
	if err != nil { t.Fatal(err) }
	if string(k1) != string(k2) { t.Fatal("key not stable") }

	// master.key 文件存在且是 DPAPI 加密（非明文 32B）
	raw, _ := os.ReadFile(filepath.Join(dataDir, "master.key"))
	if string(raw) == string(k1) { t.Fatal("master key stored in plaintext") }
}
