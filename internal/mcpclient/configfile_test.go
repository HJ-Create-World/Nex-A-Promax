package mcpclient

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func tempCfg(t *testing.T) *ConfigFile {
	return NewConfigFile(t.TempDir())
}

func TestConfigFileUpsertLoad(t *testing.T) {
	c := tempCfg(t)
	if err := c.Upsert(Config{Name: "fs", Command: "npx", Args: []string{"-y", "@modelcontextprotocol/server-filesystem", "/tmp"}}); err != nil {
		t.Fatal(err)
	}
	list := c.Load()
	if len(list) != 1 || list[0].Name != "fs" || len(list[0].Args) != 3 {
		t.Fatalf("got %+v", list)
	}
	// 同名覆盖
	if err := c.Upsert(Config{Name: "fs", Command: "node", Timeout: time.Second}); err != nil {
		t.Fatal(err)
	}
	list = c.Load()
	if len(list) != 1 || list[0].Command != "node" {
		t.Fatalf("replace failed: %+v", list)
	}
}

func TestConfigFileRemove(t *testing.T) {
	c := tempCfg(t)
	_ = c.Upsert(Config{Name: "a", Command: "x"})
	_ = c.Upsert(Config{Name: "b", Command: "y"})
	if err := c.Remove("a"); err != nil {
		t.Fatal(err)
	}
	list := c.Load()
	if len(list) != 1 || list[0].Name != "b" {
		t.Fatalf("got %+v", list)
	}
	if err := c.Remove("ghost"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestConfigFileEmptyDir(t *testing.T) {
	c := NewConfigFile(filepath.Join(t.TempDir(), "no-such"))
	if list := c.Load(); len(list) != 0 {
		t.Fatalf("want empty, got %+v", list)
	}
	// Upsert 到不存在目录：WriteFile 应失败（dataDir 未建）——真实场景 startup 先 MkdirAll，这里仅验证不 panic
	_ = c.Upsert(Config{Name: "x", Command: "y"})
	_ = os.Remove(c.path)
}