# AGENTS.md — Nex-A-Promax AI 开发索引

> 给 AI Agent（与人类协作者）的项目地图。改代码前先读这里。

## 项目一句话

Go + Wails v2 桌面 AI Agent 工作台（复刻 Nex-A），Tab 即运行时，anthropic wire 基座，5 库 SQLite 事件溯源。

## 目录结构

```
main.go            # Wails 入口，App 绑定
internal/
  agent/           # agent loop / session / effort / planner / subagent
  provider/        # anthropic wire + openai-compat + registry + keyring
  tool/            # shell/fs/edit/fetch/contextual 工具
  approval/        # 审批拦截器（hook 点 x 作用域 x 裁决）
  mcpclient/       # MCP go-sdk 封装
  memory/          # MEMORY.md 分层记忆 + 召回 + 审批
  task/            # 事件溯源 + 快照 + recovery
  store/           # 5 库 SQLite + migrations
  heartbeat/       # 定时唤醒
  tray/  ota/      # 托盘 / 更新
frontend/          # React+Vite+TS（tabs/i18n/themes/approval/usage）
docs/adr/          # 决策记录
```

## 关键设计约定（照抄原版验证过的做法）

1. **一切 API 带 ForTab 后缀**：前端 Tab 与后端会话 1:1，取消/恢复/回滚全走 Tab 维度。
2. **审批拦截器三正交维度**：hook 点（tool.before/tool.after/session.*/provider/...）x 作用域（global/project/provider/mcp_server/...）x 裁决（continue/replace/deny/block/allow/approve），hooks.json 声明式配置。
3. **事件溯源**：task_events append-only（project_key+task_id+sequence+event_type），indexed_offset 增量索引。
4. **用量先落本地**：usage_rollups 按日按模型本地聚合，断网可用。
5. **纯 Go 无 CGO**：modernc.org/sqlite，交叉编译单 exe。

## 安全红线（修原版漏洞）

- 本地库 DPAPI 加密；会话文件 HMAC 验签
- 高危绑定必须 Go 侧强制校验（不信任前端传参）
- 密钥一律 keyring（zalando/go-keyring），不落明文

## 构建与测试

```
go test ./...
pnpm --dir frontend test
wails build
```

## 上游文档

逆向分析全量证据：24_Nex-A_逆向 目录（01-架构破解报告 / 04-PRD / 05-排期）