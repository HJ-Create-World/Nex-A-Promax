package daily

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"sync"
)

// CustomSource 用户自定义 RSS 源（自学习源管理 F4.2）
type CustomSource struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Disabled bool `json:"disabled,omitempty"`
}

// SourceFile daily_sources.json 持久化（原子写）
type SourceFile struct {
	mu   sync.Mutex
	path string
}

func NewSourceFile(dataDir string) *SourceFile {
	return &SourceFile{path: dataDir + "/daily_sources.json"}
}

func (f *SourceFile) Load() []CustomSource {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, err := os.ReadFile(f.path)
	if err != nil {
		return []CustomSource{}
	}
	var out []CustomSource
	if err := json.Unmarshal(b, &out); err != nil || out == nil {
		return []CustomSource{}
	}
	return out
}

// Add 新增/同名覆盖；URL 必须是 http(s)。
func (f *SourceFile) Add(name, u string, disabled bool) error {
	if name == "" {
		return fmt.Errorf("source name required")
	}
	pu, err := url.Parse(u)
	if err != nil || (pu.Scheme != "http" && pu.Scheme != "https") {
		return fmt.Errorf("url must be http(s): %s", u)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	list := f.loadLocked()
	replaced := false
	for i := range list {
		if list[i].Name == name {
			list[i] = CustomSource{Name: name, URL: u, Disabled: disabled}
			replaced = true
			break
		}
	}
	if !replaced {
		list = append(list, CustomSource{Name: name, URL: u, Disabled: disabled})
	}
	return f.writeLocked(list)
}

// Remove 删除；不存在报错。
func (f *SourceFile) Remove(name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	list := f.loadLocked()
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
		return fmt.Errorf("daily source %s not found", name)
	}
	return f.writeLocked(out)
}

func (f *SourceFile) loadLocked() []CustomSource {
	b, err := os.ReadFile(f.path)
	if err != nil {
		return nil
	}
	var out []CustomSource
	if err := json.Unmarshal(b, &out); err != nil {
		return nil
	}
	return out
}

func (f *SourceFile) writeLocked(list []CustomSource) error {
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	tmp := f.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, f.path)
}