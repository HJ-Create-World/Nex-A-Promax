package mcpclient

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// ConfigFile mcp.json 持久化（dataDir/mcp.json，原子替换写）。
type ConfigFile struct {
	mu   sync.Mutex
	path string
}

func NewConfigFile(dataDir string) *ConfigFile {
	return &ConfigFile{path: filepath.Join(dataDir, "mcp.json")}
}

// Load 读取全部持久化配置；文件不存在返回空表。
func (c *ConfigFile) Load() []Config {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.loadLocked()
}

func (c *ConfigFile) loadLocked() []Config {
	b, err := os.ReadFile(c.path)
	if err != nil {
		return nil
	}
	var out []Config
	if err := json.Unmarshal(b, &out); err != nil {
		return nil
	}
	return out
}

// Upsert 保存（同名覆盖），原子写回。
func (c *ConfigFile) Upsert(cfg Config) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	list := c.loadLocked()
	replaced := false
	for i := range list {
		if list[i].Name == cfg.Name {
			list[i] = cfg
			replaced = true
			break
		}
	}
	if !replaced {
		list = append(list, cfg)
	}
	return c.writeLocked(list)
}

// Remove 删除同名配置；不存在返回错误。
func (c *ConfigFile) Remove(name string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	list := c.loadLocked()
	out := list[:0]
	found := false
	for _, it := range list {
		if it.Name == name {
			found = true
			continue
		}
		out = append(out, it)
	}
	if !found {
		return fmt.Errorf("mcp config %s not found", name)
	}
	return c.writeLocked(out)
}

func (c *ConfigFile) writeLocked(list []Config) error {
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	tmp := c.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, c.path)
}