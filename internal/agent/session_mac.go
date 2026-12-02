package agent

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/hj/nex-a-promax/internal/secure"
)

// masterKeyOnce 每进程只读一次主密钥
var (
	masterKeyMu   sync.Mutex
	masterKeyData []byte
)

// MasterKey 读取（必要时生成）DPAPI 保护的主密钥 dataDir/master.key
func MasterKey(dataDir string) ([]byte, error) {
	masterKeyMu.Lock()
	defer masterKeyMu.Unlock()
	if masterKeyData != nil {
		return masterKeyData, nil
	}
	p := filepath.Join(dataDir, "master.key")
	if raw, err := os.ReadFile(p); err == nil {
		key, derr := secure.UnprotectDPAPI(raw)
		if derr != nil {
			return nil, fmt.Errorf("master key decrypt: %w", derr)
		}
		masterKeyData = key
		return key, nil
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	enc, err := secure.ProtectDPAPI(key)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(p, enc, 0o600); err != nil {
		return nil, err
	}
	masterKeyData = key
	return key, nil
}

// signLine 行级签名："mac:<hex>|<json>"
func signLine(key []byte, line []byte) []byte {
	mac := hmacSHA256(key, line)
	return append([]byte(fmt.Sprintf("mac:%x|", mac)), line...)
}

// verifyLine 验签并返回 json 部分；坏行返回 error
func verifyLine(key, raw []byte) ([]byte, error) {
	if !strings.HasPrefix(string(raw), "mac:") {
		return nil, fmt.Errorf("missing mac")
	}
	sep := indexByte(raw, '|')
	if sep < 0 {
		return nil, fmt.Errorf("malformed line")
	}
	got := string(raw[4:sep])
	body := raw[sep+1:]
	if !hmacEqualStr(got, hmacSHA256(key, body)) {
		return nil, fmt.Errorf("mac mismatch")
	}
	return body, nil
}

// 兼容旧格式（无 mac 行）：replay 遇到旧行直接按 JSON 解析（一次性迁移语义）
func isLegacyLine(raw []byte) bool {
	return !strings.HasPrefix(string(raw), "mac:")
}
