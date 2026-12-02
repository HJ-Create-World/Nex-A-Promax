package store

import (
)

// CatalogSession 一条会话登记（F1.1：Tab <-> catalog_sessions 1:1）
type CatalogSession struct {
	SessionID string
	TabID     string
	Title     string
	Pinned    bool
	Folded    bool
	UpdatedAt string // SQLite datetime('now') TEXT
}

// UpsertCatalogSession 登记/更新会话标题
func (s *Store) UpsertCatalogSession(sessionID, tabID, title string) error {
	_, err := s.Catalog.Exec(
		`INSERT INTO catalog_sessions (session_id, tab_id, title) VALUES (?, ?, ?)` +
			" ON CONFLICT(session_id) DO UPDATE SET tab_id = excluded.tab_id, title = excluded.title, updated_at = datetime('now')",
		sessionID, tabID, title)
	return err
}

// FoldSession 归档（折叠）会话
func (s *Store) FoldSession(sessionID string) error {
	if _, err := s.Catalog.Exec(`INSERT OR IGNORE INTO catalog_folded_topics (session_id) VALUES (?)`, sessionID); err != nil {
		return err
	}
	return nil
}

// UnfoldSession 取消归档
func (s *Store) UnfoldSession(sessionID string) error {
	_, err := s.Catalog.Exec(`DELETE FROM catalog_folded_topics WHERE session_id = ?`, sessionID)
	return err
}

// ListFoldedSessions 归档会话 ID 列表
func (s *Store) ListFoldedSessions() ([]string, error) {
	rows, err := s.Catalog.Query(`SELECT session_id FROM catalog_folded_topics ORDER BY folded_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// ListCatalogSessions 会话列表（标题+归档标记）
func (s *Store) ListCatalogSessions() ([]CatalogSession, error) {
	rows, err := s.Catalog.Query(
		`SELECT s.session_id, COALESCE(s.tab_id, ''), s.title, s.pinned, s.updated_at,` +
			" (f.session_id IS NOT NULL) FROM catalog_sessions s" +
			" LEFT JOIN catalog_folded_topics f ON f.session_id = s.session_id" +
			" ORDER BY s.updated_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CatalogSession
	for rows.Next() {
		var cs CatalogSession
		var pinned int
		var folded int
		if err := rows.Scan(&cs.SessionID, &cs.TabID, &cs.Title, &pinned, &cs.UpdatedAt, &folded); err != nil {
			return nil, err
		}
		cs.Pinned = pinned == 1
		cs.Folded = folded == 1
		out = append(out, cs)
	}
	return out, rows.Err()
}