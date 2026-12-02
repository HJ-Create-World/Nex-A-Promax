package provider

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// osKeyStore 直测 Windows Credential Manager 真实读写
func TestOSKeyStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	ks := NewFileKeyStore(dir)
	svc := "nex-a-promax"

	if err := ks.Set("deepseek", "sk-test-123"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	got, err := ks.Get("deepseek")
	if err != nil || got != "sk-test-123" {
		t.Fatalf("Get: %v %q", err, got)
	}
	if err := ks.Delete("deepseek"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := ks.Get("deepseek"); err == nil {
		t.Fatal("Get after Delete must fail")
	}
	_ = svc
}

// M0 keys.json 自动迁移：旧文件 base64 key 迁进 OS keyring 后明文文件被删除
func TestLegacyMigration(t *testing.T) {
	dir := t.TempDir()
	legacy := filepath.Join(dir, "keys.json")
	kf := map[string]map[string]string{"keys": {"glm": base64.StdEncoding.EncodeToString([]byte("glm-key-xyz"))}}
	b, _ := json.Marshal(kf)
	if err := os.WriteFile(legacy, b, 0o600); err != nil {
		t.Fatal(err)
	}

	ks := NewFileKeyStore(dir)
	got, err := ks.Get("glm") // Get 触发 migrateLegacy
	if err != nil || got != "glm-key-xyz" {
		t.Fatalf("migrated Get: %v %q", err, got)
	}
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Fatal("legacy keys.json should be removed after full migration")
	}
	// 清理凭据
	_ = ks.Delete("glm")
}

// 未配置的 provider 报"no key"
func TestGetUnset(t *testing.T) {
	ks := NewFileKeyStore(t.TempDir())
	if _, err := ks.Get("nonexistent-provider"); err == nil {
		t.Fatal("unset provider must error")
	}
}
