# Nex-A-Promax 开发计划（活文档）

> 2026-12-03 由 goal round 18 建立。已完成里程碑归档见 git log / AGENTS.md；本文件只维护「未完成」与「进行中」。

## 已完成（截至 03f9971）

- M0-M4 全部：Tab 会话核心 / 工具+审批+rewind+记忆 / MCP+skills+用量 / 扩展线（kb RAG、日报、BOM diff、翻译、pptx）/ 云宿主 AG-UI SSE+飞书 Bot+OTA
- 打磨线：HMAC 会话签名 / DPAPI / minisign OTA 签名门 / 遥测 / sqlite-vec / 引用溯源 / 全局搜索 / Archive / i18n / 深色主题
- UI 重构 R1-R6 + 用户截图反馈两轮修复；Settings 空白根因修复（03f9971：同步抛错崩树两处 + 12 tab 渲染回归测试）
- 风格收口批次：面板 inline style → 工具类（526ad16）、Settings 抽屉内部排版统一（de5481a）；CI 双绿（47098313331/47098644192）
- mock E2E 全链路（scripts/e2e-turn.ps1 + mockapi + keytool）
- 组件测试覆盖完成（d42fdf9/69d1f07/cc4663c/56d9345/7519fdd + c6b9432）：22/24 文件 97 测试全绿，PageBoundary/Icon/PageHeader 已补齐；RTL 手动 cleanup 必须加（vitest 此配置无自动 cleanup）

## 进行中 / 短期（P0）

1. 真 API 端到端验证（等用户 key 或指定渠道）：mockapi 换真渠道，跑通 Send→审批→工具→SSE 渲染全链路；mock 通道回归 ✅（2026-12-04：NEXA_E2E_BASEURL + 云宿主 18099，HEALTH ok / TURN started / 会话 2 行 mock-reply-ok / mac: HMAC 行签名完整；accounts.json 未初始化时 agent 照常工作——登录门仅 UI 层）
2. CI 绿守恒：每次 push 后确认 Actions success
3. go 侧测试深化：已覆盖 approval 优先级/tool 边界/kb 召回/agui 死锁修复/provider wire/secure HMAC/memory Recall 七包（af8568a…3b8698b），后续按需继续
4. 细节风格持续收口：按钮/inline style/i18n/面板壳/表单输入/全局 select+textarea/间距 七线闭环（1a88236/b66a116/f806fd2/68adcc9/1b6e2fe/9853980），新组件复用 token + 统一钮高（28 描边 / 30 主操作）

## 中期（P1）

5. 触发式增强：F4.5 ASR / 宣传片素材线（待用户触发）
6. OTA 发布：已完成 ✅ v0.2.0 真发布（Release run 47252422161 绿，assets 三件套 exe/manifest.json/minisig）；repo secret OTA_SIGNING_KEY 已配（网页自动化）；release.yml Sign 步骤修复（3da598f）；OTA token（4672aed NEXA_OTA_TOKEN 私仓场景）+ CurrentAppVersion 0.2.0 同步（1a5c8bf）+ Restart now 按钮（142cdeb）+ README 下载节（e5f41e9）
7. Pages 部署：已完成 ✅ 仓库转公开（用户指令）→ repo Actions workflow permissions 改 write（gh api PUT）→ 浏览器自动化启用 Pages Source=GitHub Actions（'GitHub Pages source saved.'）→ pages.yml run 47263642437 success → https://hj-create-world.github.io/Nex-A-Promax/ 实测 200

## 长期 / 观察项（P2）

8. 多窗口会话（原版 Nex-A Multi-Window 特性）：Wails v2 无多窗口 API（多窗口是 v3 的 application.Window.NewWithOptions，见 wails.io/features/windows/multiple/）；v2.17.1 下做不了，搁置待 v3 迁移评估
9. 记忆跨项目迁移：已完成（97bc40f——ExportAll/ImportAll JSON bundle，section+text 去重合并，MemoryPanel 导出/导入按钮）
10. 遥测数据导出：已完成（3fba0cc——ExportCSV 后端 + About 面板 Export CSV 按钮）

## 质量门（每轮迭代必过）

- go test ./... 全绿（当前 25 包）
- pnpm --dir frontend test 全绿（当前 107 tests / 24 files）
- wails build 成功 + exe 可启动
- 涉及新绑定的改动：wails build 后再 pnpm build，wailsjs 一并提交
