# Nex-A-Promax

> 开源增强版 Nex-A（BOEAISoft）— 本地优先、BYOK、协议开放的 AI Agent 桌面工作台。

Nex-A-Promax 是对 Nex-A（BOE AI Agent 桌面工作台）的开源复刻与增强：

- **平台层 100% 对齐**：多 Tab 会话 / agent loop / MCP / 工具审批 / 技能 / Hooks / 记忆 / 心跳 / rewind / 用量统计
- **超越点**：安全加固（修掉原版 9 项已知漏洞）、本地向量 RAG、AG-UI 协议事件流、BOM 表格 diff、日报引擎、用量可视化面板
- **双部署**：本地单 exe（Wails v2）与云宿主共用同一 runtime（AG-UI 契约）

## 技术栈

| 层 | 选型 |
|---|---|
| 后端 | Go 1.27 + Wails v2（WebView2 单 exe） |
| 前端 | React 19 + Vite + TypeScript |
| MCP | mark3labs/mcp-go（stdio 客户端） |
| 存储 | modernc.org/sqlite（纯 Go 免 CGO）×4 库（usage/task/history/catalog） |
| 模型 | openai-compat wire，BYOK + OS keyring（Windows Credential Manager） |

## 功能总览（已落地）

| 里程碑 | 交付 |
|---|---|
| **M0** | Tab 会话核心 + agent loop（16 轮 tool-use）+ DeepSeek/GLM BYOK 对话 + 会话 .jsonl 落盘 |
| **M1** | 内置工具（shell/fs/fetch）+ 沙箱 + 审批拦截器（hook 点×作用域×裁决）+ rewind + 分层记忆 |
| **M2** | MCP 客户端管理 + skills 系统 + hooks 全 4 点接线 + 用量落库与面板 + AG-UI 事件流 |
| **M3** | 知识库 RAG（分块/嵌入/余弦检索 + knowledge_search 工具）+ 日报引擎（RSS/GitHub Trending + 心跳跑批）+ BOM 表格 diff + translate_text 翻译工具 |
| **M4** | OTA 自更新（minisign 签名校验可选强制）+ AG-UI SSE 云宿主 + 飞书 Bot 接入 |
| **增强** | effort 五档（reasoning_effort 透传）+ planner 双模型 + 子智能体 + 折叠归档/恢复 + 托盘 + OTA 签名门 + 本地遥测（opt-in 纯本地计数）+【知识N】kb 引用溯源 + 自定义 provider 增删 + 剪贴板图片工具 + 零依赖 Markdown 气泡渲染（XSS 安全）+ 前端 vitest 测试 + otatool 签名 CLI + tag 触发签名 Release 工作流 + 本地语义嵌入 WordHashEmbed（词序感知，入库/查询同家族）+ sqlite-vec KNN 向量检索（余弦 fallback）+ 会话自动压缩（200 折叠/100 保留，HMAC 照签）+ 日报内置 10 源（HN top/best JSON API + 8 RSS）+ 飞书会话白名单（fail-closed，NEXA_FEISHU_ALLOW）+ 文档站（docs-site，Pages fail-soft） |

## 快速开始

```bash
wails dev        # 桌面开发模式
wails build      # 构建单 exe（build/bin/nex-a-promax.exe）
go test ./...    # 后端测试
```

首次启动后打开 Settings 抽屉：

1. **Providers** — 填入 DeepSeek/GLM API Key（存 OS keyring）
2. **Knowledge** — 导入 .md 文档建立本地知识库
3. **Skills** — 把 .md 技能放进工作目录 .nex-a/skills/
4. **MCP** — 启动 stdio MCP 服务器，工具自动并入 agent loop
5. **Usage** — 查看按日按模型的本地用量统计

## 下载

最新版 v0.2.0：[Releases](https://github.com/HJ-Create-World/Nex-A-Promax/releases/latest)（nex-a-promax.exe + manifest.json + minisig 签名；CI tag 触发自动构建并签名上传）。应用内 OTA：Settings → About → Check update（NEXA_OTA_URL 指向 manifest.json）。

## 环境开关（可选服务）

| 变量 | 作用 |
|---|---|
| `NEXA_CLOUD_ADDR=:8090` | 启动 AG-UI SSE 云宿主（GET /api/events、POST /api/turn、GET /api/health） |
| `NEXA_FEISHU_APP_ID` / `NEXA_FEISHU_SECRET` / `NEXA_FEISHU_ADDR=:8091` | 启动飞书 Bot 事件回调（/callback），消息转发 agent loop |
| `NEXA_OTA_URL` | OTA 更新清单地址（版本比较 + SHA256 校验 + minisign 签名门 NEXA_OTA_PUBKEY/REQUIRE_SIG） |
| `NEXA_OTA_TOKEN` | OTA 可选 Bearer 令牌（私有仓库 release asset 场景） |
| `NEXA_FEISHU_ALLOW` | 飞书会话白名单（逗号分隔 chat_id；空=全部拒绝，`*`=放行） |
| `NEXA_TELEMETRY=1` | 本地遥测计数（telemetry.json，纯本地不上报） |

## OTA 发布指南

签名密钥一次性生成（私钥不入库，放 `build/ota-drill/` 或更安全的位置）：

```powershell
go run ./cmd/otatool keygen -out build/ota-drill
```

一键发布（build → sha256 → manifest → minisign 签名 → verify → GitHub Release）：

```powershell
./scripts/release.ps1 -Version 0.1.1          # 真发布
./scripts/release.ps1 -Version 0.1.1 -DryRun # 只演练不上传
```

客户端检查更新：About 面板 Check for updates（需 `NEXA_OTA_URL` 指向 manifest 地址）；
强制签名校验设 `NEXA_OTA_REQUIRE_SIG=1` + `NEXA_OTA_PUBKEY=<minisign 公钥>`。

发布后把公钥指纹写进 README 或发行说明，供用户核对渠道。

## 架构文档

- 决策记录：docs/adr/（技术栈 / wire 基座 / 5 库 / RAG / 环境开关）
- AI 开发索引：AGENTS.md
- 逆向证据链与 PRD：24_Nex-A_逆向 目录（01-架构破解报告 / 04-PRD / 05-排期）

## License

MIT
