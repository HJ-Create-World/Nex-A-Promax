package memory

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// BundleEntry 导出的一条记忆
type BundleEntry struct {
	Section string `json:"section"`
	Text    string `json:"text"`
}

// Bundle 记忆导出/导入的载荷（跨项目迁移用）
type Bundle struct {
	ExportedAt time.Time `json:"exportedAt"`
	Layers     map[Layer][]BundleEntry `json:"layers"`
}

// ExportAll 把两层记忆导出为 JSON bundle 写入 path（覆盖写）
func (st *Store) ExportAll(path string) (int, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	b := Bundle{ExportedAt: time.Now().UTC(), Layers: map[Layer][]BundleEntry{}}
	n := 0
	for _, layer := range []Layer{Global, Project} {
		entries, err := st.loadLayer(st.pathFor(layer))
		if err != nil {
			return 0, err
		}
		for _, e := range entries {
			b.Layers[layer] = append(b.Layers[layer], BundleEntry{Section: e.section, Text: e.text})
			n++
		}
	}
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return 0, err
	}
	return n, os.WriteFile(path, data, 0o644)
}

// ImportAll 从 bundle 合并导入：按 layer+section+text 去重，已有条目跳过。
// 返回 (新插入条数, error)。merge = true 保留现有条目，false 先清空再导入。
func (st *Store) ImportAll(path string, merge bool) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	var b Bundle
	if err := json.Unmarshal(data, &b); err != nil {
		return 0, err
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	inserted := 0
	for _, layer := range []Layer{Global, Project} {
		incoming := b.Layers[layer]
		if len(incoming) == 0 {
			continue
		}
		path := st.pathFor(layer)
		existing, err := st.loadLayer(path)
		if err != nil {
			return inserted, err
		}
		if !merge {
			existing = nil
		}
		seen := map[string]bool{}
		for _, e := range existing {
			seen[e.section + "\x00" + e.text] = true
		}
		for _, e := range incoming {
			if e.Text == "" {
				continue
			}
			key := e.Section + "\x00" + e.Text
			if seen[key] {
				continue
			}
			existing = append(existing, entry{section: e.Section, text: e.Text})
			seen[key] = true
			inserted++
		}
		if err := st.saveLayer(path, existing); err != nil {
			return inserted, err
		}
	}
	return inserted, nil
}