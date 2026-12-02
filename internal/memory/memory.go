// Package memory 分层记忆（MEMORY.md）。
//
// 两层：
//   - global:  <dataDir>/MEMORY.md        （用户级偏好，跨项目）
//   - project: <workDir>/.nex-a/MEMORY.md （项目级事实）
//
// 格式：markdown 分节；每节若干条目行（- xxx）。写入 = 原子追加 + 简单去重；
// 召回 = 关键词评分匹配（M3 升级 sqlite-vec RAG，见 ADR 0004）。
package memory

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Layer 记忆层
type Layer string

const (
	Global  Layer = "global"
	Project Layer = "project"
)

// Store 记忆存储
type Store struct {
	mu         sync.Mutex
	dataDir    string
	globalPath string
	projPath   string
	// MaxEntriesPerLayer 每层最大条目数（超出时按最旧淘汰）
	MaxEntriesPerLayer int
}

// NewStore dataDir 为全局数据目录，workDir 为项目工作目录
func NewStore(dataDir, workDir string) *Store {
	return &Store{
		dataDir:            dataDir,
		globalPath:         filepath.Join(dataDir, "MEMORY.md"),
		projPath:           filepath.Join(workDir, ".nex-a", "MEMORY.md"),
		MaxEntriesPerLayer: 200,
	}
}

// entry 一条记忆
type entry struct {
	section string
	text    string
}

// parse 解析 MEMORY.md 为条目列表
func parse(data string) []entry {
	var out []entry
	section := ""
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(strings.TrimRight(line, "\r"))
		if strings.HasPrefix(line, "## ") {
			section = strings.TrimSpace(strings.TrimPrefix(line, "## "))
			continue
		}
		if strings.HasPrefix(line, "- ") {
			text := strings.TrimSpace(strings.TrimPrefix(line, "- "))
			if text != "" {
				out = append(out, entry{section: section, text: text})
			}
		}
	}
	return out
}

// render 条目列表 -> markdown 文本
func render(entries []entry) string {
	var sb strings.Builder
	curSection := "\x00init"
	for _, e := range entries {
		if e.section != curSection {
			sb.WriteString("\n## " + e.section + "\n")
			curSection = e.section
		}
		sb.WriteString("- " + e.text + "\n")
	}
	return sb.String()
}

// loadLayer 读某层文件为条目（不存在 = 空）
func (st *Store) loadLayer(path string) ([]entry, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return parse(string(b)), nil
}

// saveLayer 原子写某层
func (st *Store) saveLayer(path string, entries []entry) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(render(entries)), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Add 写入一条记忆（append + 去重 + 截断）
func (st *Store) Add(layer Layer, section, text string) error {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.addLocked(layer, section, text)
}

func (st *Store) addLocked(layer Layer, section, text string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return fmt.Errorf("empty memory text")
	}
	if section == "" {
		section = "General"
	}
	path := st.pathFor(layer)
	entries, err := st.loadLayer(path)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.section == section && strings.EqualFold(e.text, text) {
			return nil
		}
	}
	entries = append(entries, entry{section: section, text: text})
	if len(entries) > st.MaxEntriesPerLayer {
		entries = entries[len(entries)-st.MaxEntriesPerLayer:]
	}
	return st.saveLayer(path, entries)
}

// Recall 按关键词召回：按命中词数排序
func (st *Store) Recall(keywords []string, limit int) []Hit {
	st.mu.Lock()
	defer st.mu.Unlock()
	if limit <= 0 {
		limit = 10
	}
	type scored struct {
		e     entry
		layer Layer
		score int
	}
	var all []scored
	for _, layer := range []Layer{Global, Project} {
		entries, err := st.loadLayer(st.pathFor(layer))
		if err != nil {
			continue
		}
		for _, e := range entries {
			score := 0
			lower := strings.ToLower(e.text + " " + e.section)
			for _, kw := range keywords {
				if kw == "" {
					continue
				}
				if strings.Contains(lower, strings.ToLower(kw)) {
					score++
				}
			}
			if score > 0 {
				all = append(all, scored{e: e, layer: layer, score: score})
			}
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].score != all[j].score {
			return all[i].score > all[j].score
		}
		return all[i].e.text < all[j].e.text
	})
	if len(all) > limit {
		all = all[:limit]
	}
	out := make([]Hit, 0, len(all))
	for _, s := range all {
		out = append(out, Hit{Layer: s.layer, Section: s.e.section, Text: s.e.text})
	}
	return out
}

// List 全量列出某层（前端记忆管理页）
func (st *Store) List(layer Layer) ([]Hit, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	entries, err := st.loadLayer(st.pathFor(layer))
	if err != nil {
		return nil, err
	}
	out := make([]Hit, 0, len(entries))
	for _, e := range entries {
		out = append(out, Hit{Layer: layer, Section: e.section, Text: e.text})
	}
	return out, nil
}

// Delete 删除某层某条
func (st *Store) Delete(layer Layer, text string) error {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.deleteLocked(layer, text)
}

func (st *Store) deleteLocked(layer Layer, text string) error {
	entries, err := st.loadLayer(st.pathFor(layer))
	if err != nil {
		return err
	}
	var keep []entry
	for _, e := range entries {
		if e.text != text {
			keep = append(keep, e)
		}
	}
	return st.saveLayer(st.pathFor(layer), keep)
}

func (st *Store) pathFor(layer Layer) string {
	if layer == Project {
		return st.projPath
	}
	return st.globalPath
}

// Hit 召回/列表结果
type Hit struct {
	Layer   Layer  `json:"layer"`
	Section string `json:"section"`
	Text    string `json:"text"`
}

// FilePath 某层文件路径（前端展示用）
func (st *Store) FilePath(layer Layer) string { return st.pathFor(layer) }