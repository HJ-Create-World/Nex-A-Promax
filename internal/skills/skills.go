// Package skills 技能系统：工作区 .nex-a/skills/*.md 挂载，front matter 元数据，
// 启用开关持久化，loop 注入可用清单 + load_skill 工具读取全文。
// 对齐原版 Nex-A 的 skills 目录挂载语义（PickSkillFolder/SetSkillEnabled）。
package skills

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Skill 一个已挂载技能
type Skill struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Path        string `json:"path"`
	Enabled     bool   `json:"enabled"`
}

// Store 技能目录（workDir/.nex-a/skills）
type Store struct {
	mu  sync.Mutex
	dir string
	// enabled 状态持久化文件
	statePath string
}

// NewStore 工作区技能目录
func NewStore(workDir string) *Store {
	dir := filepath.Join(workDir, ".nex-a", "skills")
	return &Store{dir: dir, statePath: filepath.Join(dir, ".enabled.json")}
}

// Dir 技能目录路径
func (s *Store) Dir() string { return s.dir }

// Scan 扫描目录下 *.md，解析 front matter。文件不存在返回空列表（不报错）。
func (s *Store) Scan() ([]Skill, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entries := []Skill{}
	f, err := os.Open(s.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return entries, nil
		}
		return nil, err
	}
	f.Close()
	files, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}
	enabled := s.readEnabledLocked()
	for _, e := range files {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			continue
		}
		p := filepath.Join(s.dir, e.Name())
		name, desc := parseFrontMatter(p)
		if name == "" {
			name = strings.TrimSuffix(e.Name(), ".md")
		}
		entries = append(entries, Skill{
			Name:        name,
			Description: desc,
			Path:        p,
			Enabled:     enabled[name],
		})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	return entries, nil
}

// parseFrontMatter 提取 --- 包围块里的 name/description（宽松解析：key: value 行）
func parseFrontMatter(path string) (name, description string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", ""
	}
	text := string(data)
	if !strings.HasPrefix(text, "---") {
		return "", ""
	}
	end := strings.Index(text[3:], "---")
	if end < 0 {
		return "", ""
	}
	for _, line := range strings.Split(text[3:end+3], "\n") {
		line = strings.TrimSpace(line)
		idx := strings.Index(line, ":")
		if idx <= 0 {
			continue
		}
		k := strings.TrimSpace(line[:idx])
		v := strings.TrimSpace(line[idx+1:])
		switch strings.ToLower(k) {
		case "name":
			name = v
		case "description":
			description = v
		}
	}
	return name, description
}

// SetEnabled 写开关状态（按 name 记录），持久化 .enabled.json
func (s *Store) SetEnabled(name string, on bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.readEnabledLocked()
	if on {
		st[name] = true
	} else {
		delete(st, name)
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	tmp := s.statePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.statePath)
}

// readEnabledLocked 要求已持锁
func (s *Store) readEnabledLocked() map[string]bool {
	st := map[string]bool{}
	data, err := os.ReadFile(s.statePath)
	if err != nil {
		return st
	}
	_ = json.Unmarshal(data, &st)
	return st
}

// Manifest 返回启用技能的清单文本（注入 system 用）；无启用技能返回空串
func (s *Store) Manifest() string {
	all, err := s.Scan()
	if err != nil {
		return ""
	}
	enabled := []Skill{}
	for _, sk := range all {
		if sk.Enabled {
			enabled = append(enabled, sk)
		}
	}
	if len(enabled) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Available skills (call load_skill to load one):\n")
	for _, sk := range enabled {
		fmt.Fprintf(&b, "- %s: %s\n", sk.Name, sk.Description)
	}
	return b.String()
}

// Load 返回技能全文（正文含 front matter；供模型参考）
func (s *Store) Load(name string) (string, error) {
	all, err := s.Scan()
	if err != nil {
		return "", err
	}
	for _, sk := range all {
		if strings.EqualFold(sk.Name, name) {
			data, err := os.ReadFile(sk.Path)
			if err != nil {
				return "", err
			}
			return string(data), nil
		}
	}
	return "", fmt.Errorf("skill %s not found", name)
}
