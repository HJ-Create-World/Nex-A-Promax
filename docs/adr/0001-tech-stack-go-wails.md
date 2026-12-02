# ADR-0001：技术选型 Go + Wails v2

- 状态：已接受（2026-12-02，用户签字）
- 关联：02-复刻方案与增强.md 方案 A

## 决策

Nex-A-Promax 采用 **Go 1.27 + Wails v2 + WebView2 + React/Vite/TS 前端**。

## 理由

1. 与原版 Nex-A 同构（Go 1.26 + Wails v2.15 + WebView2），逆向得到的架构约定（ForTab API 族、5 库 SQLite、审批拦截器协议）可直接照抄验证过的做法。
2. Wails 产出单 exe，企业/个人分发体验与原版一致。
3. MCP 官方 go-sdk（modelcontextprotocol/go-sdk）与原版 v1.7.0 对齐，客户端实现零歧义。
4. modernc.org/sqlite 纯 Go 免 CGO，保住交叉编译与静态分发能力。

## 备选与拒绝原因

- Tauri v2 + Rust：更小更新，但 Agent 运行时重写成本高，逆向证据无法直接映射。
- Electron + Node/TS：上手最快，但包大内存高，且放弃单 exe；Agent loop 的 goroutine/事件流模型要重新设计。

## 后果

- 开发环境依赖 Go 工具链与 Wails CLI。
- M0 末设检查点：若 Wails/WebView2 坑超预期，评估迁移 Tauri v2（预估成本 1 周）。
