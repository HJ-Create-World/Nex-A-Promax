# ADR-0003：5 库 SQLite + 事件溯源任务系统

- 状态：已接受（2026-12-02）

## 决策

本地持久化沿用原版 **5 库结构**：v1 usage / v2 task / v3 history / v4 catalog / v5（migrations 元数据共用 schema_migrations）。任务系统采用 **append-only 事件溯源**（task_events: project_key+task_id+sequence+event_type），task_event_sources 以 indexed_offset 记录增量索引位置，快照 + 回放支撑任务面板与崩溃恢复。

## 理由

1. 原版 sql-schema.txt 证据完整，照实现即可，不用猜。
2. 事件溯源给桌面 Agent 带来可恢复性：崩溃后从最近快照 + 增量事件重建任务状态。
3. usage_rollups 按日按模型先落本地，企业/云端只做拉取 —— 断网可用。

## 后果

- store 包提供统一的 migration runner（schema_migrations 表版本化）。
- 会话文档 .jsonl 落盘 + history 库 roots/sources/documents 三级索引。
