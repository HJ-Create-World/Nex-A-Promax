# AGENTS.md — Nex-A-Promax AI 开发索引

> 给 AI Agent（与人类协作者）的项目地图。改代码前先读这里。

## 项目一句话

Go + Wails v2 桌面 AI Agent 工作台（复刻 Nex-A），Tab 即运行时，openai-compat wire（BYOK），4 库 SQLite 事件溯源，AG-UI 事件流同构云宿主。

## 目录结构

```
main.go            # Wails 入口，App 绑定
internal/
  agent/           # agent loop / session(HMAC 行签名) / rewind / memory+skills+kb hooks / subagent
  provider/        # openai-compat wire + registry + keyring(zalando/go-keyring)
  tool/            # shell/fs/edit/fetch（沙箱 resolve + sanitizedEnv + 超时 taskkill）
  approval/        # 审批拦截器（hook 点 x 作用域 x 裁决，hooks.json）
  mcpclient/       # MCP stdio 客户端（mark3labs/mcp-go）
  memory/          # MEMORY.md 分层记忆 + 召回
  skills/ kb/      # 技能清单(.nex-a/skills) / 向量 RAG（分块+sqlite-vec KNN+余弦 fallback+【知识N】引用）
  daily/ heartbeat/ # 日报引擎（RSS/GitHub Trending）+ 心跳跑批
  spread/ translate/ deck/  # CSV/TSV BOM diff / translate_text+多模型并译（术语表） / 纯 Go .pptx 生成（make_pptx）
  agui/            # AG-UI 17 事件编码 + SSE 云宿主（Hub/Registry）
  feishubot/       # 飞书 Bot（事件回调 + tenant_token 缓存 + 会话白名单 fail-closed）
  secure/          # DPAPI + 文件 HMAC 签名 + 派生 key
  store/           # 4 库 SQLite + migrations（usage/task/history/catalog）
  tray/  ota/      # 托盘（systray 纯代码 ICO）/ OTA 自更新（minisign 签名门 + verifyGate）
telemetry/       # 本地遥测计数（opt-in，NEXA_TELEMETRY=1，纯本地）
frontend/          # React+Vite+TS（11 tab 设置抽屉 + Markdown 气泡渲染 + CitationChips + vitest）
docs/adr/          # 决策记录（0001-0006）
cmd/              # 辅助 CLI：otatool（minisign keygen/sign/verify）/ mockapi（SSE mock）/ keytool（keyring）
```

## 关键设计约定（照抄原版验证过的做法）

1. **一切 API 带 ForTab 后缀**：前端 Tab 与后端会话 1:1，取消/恢复/回滚全走 Tab 维度。
2. **审批拦截器三正交维度**：hook 点（tool.before/tool.after/session.*/provider/...）x 作用域（global/project/provider/mcp_server/...）x 裁决（continue/replace/deny/block/allow/approve），hooks.json 声明式配置。
3. **事件溯源**：task_events append-only（project_key+task_id+sequence+event_type），indexed_offset 增量索引。
4. **用量先落本地**：usage_rollups 按日按模型本地聚合，断网可用。
5. **纯 Go 无 CGO**：modernc.org/sqlite，交叉编译单 exe。
6. **外围能力环境开关**：NEXA_CLOUD_ADDR（AG-UI SSE）/NEXA_FEISHU_APP_ID+SECRET+ADDR（Bot）/NEXA_OTA_URL（OTA，NEXA_OTA_PUBKEY+REQUIRE_SIG 签名门）/NEXA_TELEMETRY（本地遥测），不设变量零开销。
7. **会话防篡改**：session .jsonl 每行 HMAC 签名（master.key DPAPI 保护），replay 跳过坏行；legacy 行直通一次迁移语义。
8. **子智能体复用主 loop**：RunSubagent 开 sub-<name> 独立会话，同一 provider/工具/审批；RunSubagentForTab 暴露前端。
9. **扩展工具统一形态**：knowledge_search/translate_text/make_pptx 都是 Loop 可选依赖（nil/空 = 工具不注册），routeExecute 分发，hook 文件独立（kb_hook/translate_hook/deck_hook）。
10. **日报导出**：daily.ExportHTML 零依赖 markdown→HTML（dataDir/reports/，浏览器打印即 PDF）。
11. **F2.1 四件套**：effort 五档（reasoning_effort 透传）/planner 双模型（plan 注入不落历史）/quality floor（delivery 档纪律前缀）/ctx 徽章（rune 近似 token）——全部 tab 维度，Loop 上 mu 锁 map。
12. **折叠话题**：关闭 Tab 自动登记 catalog 并折叠（Manager.Catalog 接口），Archive 页一键恢复完整历史。

## 安全红线（修原版漏洞）

- master.key/密钥 DPAPI 加密；会话文件每行 HMAC 验签（internal/secure）
- 工具沙箱：路径 resolve 拒绝 .. 逃逸、env 白名单阻断 KEY/TOKEN/SECRET 泄漏、超时 taskkill /T /F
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