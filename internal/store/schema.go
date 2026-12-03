package store

// M0 schema：对齐原版 Nex-A 的库结构（sql-schema.txt 证据）。
// M0 只落 history/catalog/task 核心；usage 在 M2 完整落地。

// history：.jsonl 会话文档的三级索引（roots/sources/documents）
var historyMigrations = []migration{
	{version: 1, name: "history_base", stmts: []string{
		// 会话根：一个 Tab 会话一条 root
		"CREATE TABLE history_roots (" +
			"root_id TEXT PRIMARY KEY, " +
			"tab_id TEXT NOT NULL, " +
			"session_key TEXT NOT NULL, " +
			"created_at TEXT NOT NULL DEFAULT (datetime('now')), " +
			"updated_at TEXT NOT NULL DEFAULT (datetime('now')))",
		"CREATE INDEX idx_roots_tab ON history_roots(tab_id)",
		// 会话文档：每个 turn 一条 document，指向 .jsonl 文件与偏移
		"CREATE TABLE history_documents (" +
			"doc_id TEXT PRIMARY KEY, " +
			"root_id TEXT NOT NULL REFERENCES history_roots(root_id), " +
			"seq INTEGER NOT NULL, " +
			"file_path TEXT NOT NULL, " +
			"byte_offset INTEGER NOT NULL DEFAULT 0, " +
			"byte_len INTEGER NOT NULL DEFAULT 0, " +
			"role TEXT NOT NULL, " +
			"created_at TEXT NOT NULL DEFAULT (datetime('now')), " +
			"UNIQUE(root_id, seq))",
		// 增量索引游标：记录 .jsonl 已索引到的位置（indexed_offset 语义）
		"CREATE TABLE history_sources (" +
			"root_id TEXT PRIMARY KEY REFERENCES history_roots(root_id), " +
			"file_path TEXT NOT NULL, " +
			"indexed_offset INTEGER NOT NULL DEFAULT 0)",
	}},
}

// catalog：工作区/项目/主题/会话索引 + 折叠归档
var catalogMigrations = []migration{
	{version: 1, name: "catalog_base", stmts: []string{
		"CREATE TABLE catalog_directories (" +
			"dir_id TEXT PRIMARY KEY, " +
			"path TEXT NOT NULL UNIQUE, " +
			"label TEXT, " +
			"added_at TEXT NOT NULL DEFAULT (datetime('now')))",
		"CREATE TABLE catalog_projects (" +
			"project_key TEXT PRIMARY KEY, " +
			"dir_id TEXT NOT NULL REFERENCES catalog_directories(dir_id), " +
			"name TEXT NOT NULL)",
		"CREATE TABLE catalog_sessions (" +
			"session_id TEXT PRIMARY KEY, " +
			"tab_id TEXT, " +
			"project_key TEXT, " +
			"title TEXT NOT NULL DEFAULT 'New Session', " +
			"pinned INTEGER NOT NULL DEFAULT 0, " +
			"created_at TEXT NOT NULL DEFAULT (datetime('now')), " +
			"updated_at TEXT NOT NULL DEFAULT (datetime('now')))",
		// 折叠归档：原版 folded_topics 语义
		"CREATE TABLE catalog_folded_topics (" +
			"fold_id TEXT PRIMARY KEY, " +
			"session_id TEXT NOT NULL REFERENCES catalog_sessions(session_id), " +
			"folded_at TEXT NOT NULL DEFAULT (datetime('now')))",
	}},
	// M3: 知识库（kb RAG）
	{version: 2, name: "catalog_kb", stmts: []string{
		"CREATE TABLE kb_docs (" +
			"doc_id INTEGER PRIMARY KEY AUTOINCREMENT, " +
			"name TEXT NOT NULL UNIQUE, " +
			"source TEXT NOT NULL DEFAULT 'manual', " +
			"chunk_count INTEGER NOT NULL DEFAULT 0, " +
			"dim INTEGER NOT NULL DEFAULT 0, " +
			"created_at TEXT NOT NULL DEFAULT (datetime('now')), " +
			"updated_at TEXT NOT NULL DEFAULT (datetime('now')))",
		"CREATE TABLE kb_chunks (" +
			"chunk_id INTEGER PRIMARY KEY AUTOINCREMENT, " +
			"doc_id INTEGER NOT NULL REFERENCES kb_docs(doc_id) ON DELETE CASCADE, " +
			"seq INTEGER NOT NULL, " +
			"text TEXT NOT NULL, " +
			"vector TEXT NOT NULL, " +
			"dim INTEGER NOT NULL)",
		"CREATE INDEX idx_kb_chunks_doc ON kb_chunks(doc_id)",
	}},
	{
		version: 3, name: "kb_vec", stmts: []string{
			"CREATE VIRTUAL TABLE kb_vec USING vec0(embedding float[256])",
		},
	},
}

// task：事件溯源（append-only task_events + indexed_offset 增量源）
var taskMigrations = []migration{
	{version: 1, name: "task_base", stmts: []string{
		"CREATE TABLE task_events (" +
			"project_key TEXT NOT NULL, " +
			"task_id TEXT NOT NULL, " +
			"sequence INTEGER NOT NULL, " +
			"event_type TEXT NOT NULL, " +
			"payload TEXT NOT NULL, " +
			"created_at TEXT NOT NULL DEFAULT (datetime('now')), " +
			"PRIMARY KEY (project_key, task_id, sequence))",
		// 增量索引：indexed_offset 记录该任务已索引到的事件序号
		"CREATE TABLE task_event_sources (" +
			"project_key TEXT NOT NULL, " +
			"task_id TEXT NOT NULL, " +
			"indexed_offset INTEGER NOT NULL DEFAULT 0, " +
			"updated_at TEXT NOT NULL DEFAULT (datetime('now')), " +
			"PRIMARY KEY (project_key, task_id))",
		// 快照表：recovery 用（最近快照 + 增量重放）
		"CREATE TABLE task_snapshots (" +
			"project_key TEXT NOT NULL, " +
			"task_id TEXT NOT NULL, " +
			"snapshot_id TEXT PRIMARY KEY, " +
			"up_to_sequence INTEGER NOT NULL, " +
			"state TEXT NOT NULL, " +
			"created_at TEXT NOT NULL DEFAULT (datetime('now')))",
	}},
	// M3: 日报
	{version: 2, name: "task_daily", stmts: []string{
		"CREATE TABLE daily_reports (" +
			"report_id INTEGER PRIMARY KEY AUTOINCREMENT, " +
			"day TEXT NOT NULL UNIQUE, " +
			"content TEXT NOT NULL, " +
			"item_count INTEGER NOT NULL DEFAULT 0, " +
			"sources TEXT NOT NULL DEFAULT '', " +
			"generated_at TEXT NOT NULL DEFAULT (datetime('now')))",
	}},
}

// usage：M0 先建骨架表（files/records/rollups 对齐原版），M2 填充统计逻辑
var usageMigrations = []migration{
	{version: 1, name: "usage_base", stmts: []string{
		"CREATE TABLE usage_files (" +
			"file_id TEXT PRIMARY KEY, " +
			"path TEXT NOT NULL, " +
			"loaded_at TEXT NOT NULL DEFAULT (datetime('now')))",
		"CREATE TABLE usage_records (" +
			"record_id TEXT PRIMARY KEY, " +
			"tab_id TEXT, " +
			"model TEXT NOT NULL, " +
			"input_tokens INTEGER NOT NULL DEFAULT 0, " +
			"output_tokens INTEGER NOT NULL DEFAULT 0, " +
			"reasoning_tokens INTEGER NOT NULL DEFAULT 0, " +
			"cached_tokens INTEGER NOT NULL DEFAULT 0, " +
			"recorded_at TEXT NOT NULL DEFAULT (datetime('now')))",
		"CREATE INDEX idx_records_day_model ON usage_records(recorded_at, model)",
		// 按日按模型预聚合（原版 usage_rollups 语义）
		"CREATE TABLE usage_rollups (" +
			"day TEXT NOT NULL, " +
			"model TEXT NOT NULL, " +
			"input_tokens INTEGER NOT NULL DEFAULT 0, " +
			"output_tokens INTEGER NOT NULL DEFAULT 0, " +
			"reasoning_tokens INTEGER NOT NULL DEFAULT 0, " +
			"PRIMARY KEY (day, model))",
	}},
}
