# Nex-A-Promax

> 开源增强版 Nex-A（BOEAISoft）— 本地优先、BYOK、协议开放的 AI Agent 桌面工作台。

Nex-A-Promax 是对 Nex-A（BOE AI Agent 桌面工作台）的开源复刻与增强：

- **平台层 100% 对齐**：多 Tab 会话 / agent loop / MCP / 工具审批 / 技能 / Hooks / 记忆 / 心跳 / 子智能体 / rewind / 用量统计
- **超越点**：安全加固（修掉原版 9 项已知漏洞）、sqlite-vec 向量 RAG、AG-UI 协议事件流、Univer 表格线、开源 marketplace、用量可视化面板
- **双部署**：本地单 exe（Wails v2）与云宿主共用同一 runtime（AG-UI 契约）

## 技术栈

| 层 | 选型 |
|---|---|
| 后端 | Go 1.27 + Wails v2（WebView2 单 exe） |
| 前端 | React 19 + Vite + TypeScript |
| MCP | modelcontextprotocol/go-sdk |
| 存储 | modernc.org/sqlite（纯 Go 免 CGO）×5 库（usage/task/history/catalog） |
| 模型 | anthropic wire 基座 + openai-compat 层，BYOK + keyring |

## 开发

```bash
wails dev        # 桌面开发模式
pnpm --dir frontend dev   # 仅前端
wails build      # 构建单 exe
```

## 里程碑

- **W0** 脚手架 + CI
- **M0** Tab 会话核心 + DeepSeek/GLM BYOK 首轮 tool-use 对话
- **M1** 工具系统 + 审批拦截器 + rewind + 记忆
- **M2** MCP + skills + hooks + 用量面板 + AG-UI 事件流
- **M3** kb RAG + 日报 + Univer 表格 + PPT + ASR + 翻译
- **M4** 云宿主 + 飞书 Bot + OTA

## 文档

- 逆向证据链与 PRD：参见 24_Nex-A_逆向 目录（01-架构破解报告 / 04-PRD / 05-排期）
- 决策记录：docs/adr/
- AI 开发索引：AGENTS.md

## License

MIT
