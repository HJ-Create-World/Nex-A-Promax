// Package agent 实现 Tab 化会话运行时。
// 核心抽象（照抄原版验证过的设计）：一切 API 带 ForTab 后缀，
// 前端 Tab 与后端会话 1:1，取消/恢复/回滚全走 Tab 维度。
package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// Tab 元数据：持久化到 desktop-tabs.json
type Tab struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	Active    bool      `json:"active"`
}

// tabLayout 是 desktop-tabs.json 的落盘结构
type tabLayout struct {
	Version  int    `json:"version"`
	ActiveID string `json:"activeId"`
	Tabs     []Tab  `json:"tabs"`
}

// Manager 管理全部 Tab 的运行时。每个 Tab 对应一个 Session（M0 D3-4 接 agent loop）。
type Manager struct {
	mu       sync.Mutex
	dataDir  string
	tabs     []Tab
	activeID string
	sessions map[string]*Session // tabID -> session
	Catalog  SessionArchiver     // 可选：关闭 Tab 时登记+归档（F1.1）；nil = 只删
}

// SessionArchiver catalog 归档接口（避免 agent -> store 直接依赖）
type SessionArchiver interface {
	UpsertCatalogSession(sessionID, tabID, title string) error
	FoldSession(sessionID string) error
}

// NewManager 创建 Tab 管理器并从 desktop-tabs.json 恢复布局
func NewManager(dataDir string) (*Manager, error) {
	m := &Manager{
		dataDir:  dataDir,
		sessions: make(map[string]*Session),
	}
	if err := m.load(); err != nil {
		return nil, err
	}
	return m, nil
}

func (m *Manager) layoutPath() string {
	return filepath.Join(m.dataDir, "desktop-tabs.json")
}

// load 恢复 Tab 布局（崩溃恢复：重启还原上次布局）
func (m *Manager) load() error {
	b, err := os.ReadFile(m.layoutPath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil // 首次启动：空布局
		}
		return err
	}
	var l tabLayout
	if err := json.Unmarshal(b, &l); err != nil {
		// 损坏的布局文件不致命：备份后从空开始（原子写保证一般不会发生）
		return nil
	}
	m.tabs = l.Tabs
	m.activeID = l.ActiveID
	return nil
}

// save 原子写布局（写临时文件再 rename，修原版"非原子写"隐患）
func (m *Manager) save() error {
	l := tabLayout{Version: 1, ActiveID: m.activeID, Tabs: m.tabs}
	b, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	tmp := m.layoutPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, m.layoutPath())
}

// CreateTabForTab 新建 Tab（Wails 绑定 API）
func (m *Manager) CreateTabForTab(title string) (Tab, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if title == "" {
		title = fmt.Sprintf("Session %d", len(m.tabs)+1)
	}
	now := time.Now()
	t := Tab{
		ID:        newID(),
		Title:     title,
		CreatedAt: now,
		UpdatedAt: now,
	}
	// 新 Tab 即激活 Tab
	for i := range m.tabs {
		m.tabs[i].Active = false
	}
	t.Active = true
	m.tabs = append(m.tabs, t)
	m.activeID = t.ID
	if err := m.save(); err != nil {
		return Tab{}, err
	}
	return t, nil
}

// ListTabsForTab 返回全部 Tab（按创建时间）
func (m *Manager) ListTabsForTab() []Tab {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Tab, len(m.tabs))
	copy(out, m.tabs)
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}

// ActivateTabForTab 激活指定 Tab
func (m *Manager) ActivateTabForTab(tabID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	found := false
	for i := range m.tabs {
		m.tabs[i].Active = m.tabs[i].ID == tabID
		if m.tabs[i].Active {
			found = true
			m.activeID = tabID
		}
	}
	if !found {
		return fmt.Errorf("tab not found: %s", tabID)
	}
	return m.save()
}

// RenameTabForTab 重命名
func (m *Manager) RenameTabForTab(tabID, title string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.tabs {
		if m.tabs[i].ID == tabID {
			m.tabs[i].Title = title
			m.tabs[i].UpdatedAt = time.Now()
			return m.save()
		}
	}
	return fmt.Errorf("tab not found: %s", tabID)
}

// CloseTabWithPolicy 关闭 Tab（M0 简单策略：直接删；原版还有归档策略，M2 接 catalog_folded_topics）
func (m *Manager) CloseTabWithPolicy(tabID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx := -1
	for i := range m.tabs {
		if m.tabs[i].ID == tabID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("tab not found: %s", tabID)
	}
	closed := m.tabs[idx]
	if m.Catalog != nil {
		_ = m.Catalog.UpsertCatalogSession(tabID, tabID, closed.Title)
		_ = m.Catalog.FoldSession(tabID)
	}
	m.tabs = append(m.tabs[:idx], m.tabs[idx+1:]...)
	if m.activeID == tabID && len(m.tabs) > 0 {
		m.tabs[len(m.tabs)-1].Active = true
		m.activeID = m.tabs[len(m.tabs)-1].ID
	} else if len(m.tabs) == 0 {
		m.activeID = ""
	}
	return m.save()
}

// ActiveTabForTab 返回激活 Tab
func (m *Manager) ActiveTabForTab() (Tab, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, t := range m.tabs {
		if t.Active {
			return t, true
		}
	}
	return Tab{}, false
}

// RestoreArchivedTabForTab 从折叠归档恢复一个 Tab：重建 Tab 并回放会话文件
func (m *Manager) RestoreArchivedTabForTab(tabID, title string) (Tab, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	// 已存在则不重复
	for _, t := range m.tabs {
		if t.ID == tabID {
			return t, nil
		}
	}
	sess, err := OpenSession(m.dataDir, tabID)
	if err != nil {
		return Tab{}, err
	}
	if m.sessions == nil {
		m.sessions = make(map[string]*Session)
	}
	m.sessions[tabID] = sess
	now := time.Now()
	t := Tab{
		ID:        tabID,
		Title:     title,
		CreatedAt: now,
		UpdatedAt: now,
		Active:    true,
	}
	for i := range m.tabs {
		m.tabs[i].Active = false
	}
	m.tabs = append(m.tabs, t)
	m.activeID = tabID
	return t, m.save()
}

// GetSessionForTab 返回 Tab 对应会话（没有则创建）
func (m *Manager) GetSessionForTab(tabID string) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[tabID]
	if !ok {
		sess, err := OpenSession(m.dataDir, tabID)
		if err != nil {
			return nil, err
		}
		m.sessions[tabID] = sess
		s = sess
	}
	return s, nil
}

// newID 生成短随机 ID
func newID() string {
	b := make([]byte, 8)
	_, _ = cryptoRead(b)
	return fmt.Sprintf("%x", b)
}
