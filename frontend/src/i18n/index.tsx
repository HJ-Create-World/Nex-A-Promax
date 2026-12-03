import { createContext, useContext, useState, useCallback } from "react";
import type { ReactNode } from "react";

// F6.1 i18n：zh-CN/en 双语（最小覆盖主界面与设置高频文案；命名空间对齐原版思路）
type Lang = "zh-CN" | "en";

const DICT: Record<string, Record<Lang, string>> = {
  // app shell
  "app.newSession": { "en": "+ New Session", "zh-CN": "+ 新会话" },
  "app.settings": { "en": "Settings", "zh-CN": "设置" },
  "app.startConversation": { "en": "Start a conversation", "zh-CN": "开始对话" },
  "app.byokHint": { "en": "Messages go through your configured provider (BYOK).", "zh-CN": "消息经由你配置的模型渠道（BYOK 自带密钥）。" },
  "app.setKeyFirst": { "en": "Set your API key in ⚙ Settings first.", "zh-CN": "请先在 ⚙ 设置里填入 API Key。" },
  "app.send": { "en": "Send", "zh-CN": "发送" },
  "app.stop": { "en": "Stop", "zh-CN": "停止" },
  "app.allow": { "en": "Allow", "zh-CN": "允许" },
  "app.deny": { "en": "Deny", "zh-CN": "拒绝" },
  "app.approvalRequired": { "en": "Approval required", "zh-CN": "需要审批" },
  // settings
  "settings.title": { "en": "Settings", "zh-CN": "设置" },
  "tab.Providers": { "en": "Providers", "zh-CN": "模型渠道" },
  "tab.Approvals": { "en": "Approvals", "zh-CN": "审批规则" },
  "tab.Memory": { "en": "Memory", "zh-CN": "记忆" },
  "tab.Skills": { "en": "Skills", "zh-CN": "技能" },
  "tab.MCP": { "en": "MCP", "zh-CN": "MCP 服务器" },
  "tab.Usage": { "en": "Usage", "zh-CN": "用量" },
  "tab.Knowledge": { "en": "Knowledge", "zh-CN": "知识库" },
  "tab.Daily": { "en": "Daily", "zh-CN": "日报" },
  "tab.BOM": { "en": "BOM", "zh-CN": "BOM 对比" },
  "tab.About": { "en": "About", "zh-CN": "关于" },
  // providers
  "prov.saveKey": { "en": "Save", "zh-CN": "保存" },
  "prov.setDefault": { "en": "Set Default", "zh-CN": "设为默认" },
  "prov.delete": { "en": "Delete", "zh-CN": "删除" },
  "prov.addCustom": { "en": "Add custom provider", "zh-CN": "添加自定义渠道" },
  "prov.add": { "en": "Add", "zh-CN": "添加" },
  "app.modelReady": { "en": "Model ready:", "zh-CN": "模型就绪：" },
  "app.noKeyYet": { "en": "No API key yet — set one in ⚙ Settings → Providers to start.", "zh-CN": "还没有 API Key——先到 ⚙ 设置 → 模型渠道 里配置。" },
  // toolbar & search & export
  "app.export": { "en": "Export", "zh-CN": "导出" },
  "app.exportTip": { "en": "Export this conversation as markdown", "zh-CN": "把当前会话导出为 Markdown" },
  "app.search": { "en": "Search", "zh-CN": "搜索" },
  "app.searchTip": { "en": "Search across all conversations (Ctrl+K)", "zh-CN": "跨会话全局搜索（Ctrl+K）" },
  "app.exported": { "en": "Exported: ", "zh-CN": "已导出：" },
  "app.copied": { "en": "Copied.", "zh-CN": "已复制。" },
  "app.copyTip": { "en": "Copy message", "zh-CN": "复制这条消息" },
  "app.rewindTip": { "en": "Rewind to here (drop later messages)", "zh-CN": "回退到此处（丢弃之后的消息）" },
  "search.placeholder": { "en": "Search all conversations...", "zh-CN": "搜索所有会话…" },
  "search.run": { "en": "Search", "zh-CN": "搜索" },
  "search.close": { "en": "Close", "zh-CN": "关闭" },
  "search.hits": { "en": " hit(s)", "zh-CN": " 条命中" },
  "search.none": { "en": "No matches.", "zh-CN": "没有匹配。" },
  "search.jumpTip": { "en": "Switch to this tab", "zh-CN": "切换到该会话" },
  "daily.urlPh": { "en": "https://…/rss.xml", "zh-CN": "https://…/rss.xml" },
  // update/telemetry panel
  "upd.title": { "en": "About / Update", "zh-CN": "关于 / 更新" },
  "upd.hint": { "en": "Version 0.1.0. OTA manifest via NEXA_OTA_URL (version + SHA256 verified, atomic replace).", "zh-CN": "版本 0.1.0。OTA manifest 经 NEXA_OTA_URL 获取（校验版本 + SHA256，原子替换）。" },
  "upd.new": { "en": "new", "zh-CN": "新版本" },
  "upd.teleTitle": { "en": "Local telemetry", "zh-CN": "本地遥测" },
  "upd.teleHint": { "en": "Counts stay on this machine. Nothing is uploaded.", "zh-CN": "计数只保存在本机，不会上传。" },
  "upd.reset": { "en": "Reset counters", "zh-CN": "重置计数" },
  // skills panel
  "skills.title": { "en": "Skills (<workdir>/.nex-a/skills/*.md)", "zh-CN": "技能（<workdir>/.nex-a/skills/*.md）" },
  "skills.hint": { "en": "Enabled skills are listed in the system prompt; the model loads the full text via the load_skill tool.", "zh-CN": "启用的技能会列进系统提示词；模型通过 load_skill 工具加载全文。" },
  "skills.empty": { "en": "No skills found. Drop .md files into .nex-a/skills/.", "zh-CN": "没有找到技能。把 .md 文件放进 .nex-a/skills/。" },
  // usage panel
  "usage.title": { "en": "Usage (last 30 days)", "zh-CN": "用量（近 30 天）" },
  "usage.hint": { "en": "Aggregated locally per day and model; recorded offline-safe on every completed turn.", "zh-CN": "按日按模型在本地聚合；每轮完成即离线安全落库。" },
  "usage.empty": { "en": "No usage recorded yet.", "zh-CN": "还没有用量记录。" },
  // about panel
  "about.title": { "en": "About & Update", "zh-CN": "关于与更新" },
  "about.hint": { "en": "Nex-A-Promax — local-first AI agent workbench. OTA needs NEXA_OTA_URL.", "zh-CN": "Nex-A-Promax —— 本地优先的 AI agent 工作台。OTA 需要 NEXA_OTA_URL。" },
  "about.download": { "en": "Download & install", "zh-CN": "下载并安装" },
  // spread panel
  "spread.title": { "en": "BOM / Spreadsheet Diff", "zh-CN": "BOM / 表格 Diff" },
  "spread.hint": { "en": "Paste two CSV versions. Optional key columns (comma separated, e.g. PartNo) align rows.", "zh-CN": "粘贴两个版本的 CSV。可选主键列（逗号分隔，如 PartNo）用于对齐行。" },
  "spread.keysPh": { "en": "key headers (optional)", "zh-CN": "主键表头（可选）" },
  "spread.oldPh": { "en": "old version CSV…", "zh-CN": "旧版本 CSV…" },
  "spread.newPh": { "en": "new version CSV…", "zh-CN": "新版本 CSV…" },
  "spread.diff": { "en": "Diff", "zh-CN": "对比" },
  // mcp panel
  "mcp.title": { "en": "MCP Servers", "zh-CN": "MCP 服务器" },
  "mcp.hint": { "en": "stdio servers; tools surface as mcp_<server>_<tool> and are announced to the model.", "zh-CN": "stdio 服务器；工具以 mcp_<server>_<tool> 形式暴露并宣告给模型。" },
  "mcp.stop": { "en": "stop", "zh-CN": "停止" },
  "mcp.remove": { "en": "remove", "zh-CN": "移除" },
  "mcp.empty": { "en": "No MCP servers connected.", "zh-CN": "还没有连接 MCP 服务器。" },
  "mcp.namePh": { "en": "name", "zh-CN": "名称" },
  "mcp.cmdPh": { "en": "command (e.g. node)", "zh-CN": "命令（如 node）" },
  "mcp.argsPh": { "en": "args…", "zh-CN": "参数…" },
  // archive panel
  "arch.title": { "en": "Folded topics", "zh-CN": "已折叠话题" },
  "arch.hint": { "en": "Closed tabs are archived here. Restore reopens the tab with full history.", "zh-CN": "关闭的 Tab 会归档在这里。恢复会带着完整历史重新打开。" },
  "arch.loading": { "en": "Loading…", "zh-CN": "加载中…" },
  "arch.empty": { "en": "Nothing archived yet.", "zh-CN": "还没有归档。" },
  "arch.restore": { "en": "Restore", "zh-CN": "恢复" },
  // theme
  "theme.label": { "en": "Theme", "zh-CN": "主题" },
  "theme.dark": { "en": "Dark", "zh-CN": "深色" },
  "theme.light": { "en": "Light", "zh-CN": "浅色" },
  // onboarding
  "ob.welcome": { "en": "Welcome to Nex-A-Promax", "zh-CN": "欢迎使用 Nex-A-Promax" },
  "ob.welcomeHint": { "en": "Your keys stay in the OS credential store. Configure one provider to start.", "zh-CN": "密钥保存在操作系统凭据库里。配置一个渠道即可开始。" },
  "ob.letsGo": { "en": "Let's go", "zh-CN": "开始配置" },
  "ob.skip": { "en": "Skip", "zh-CN": "跳过" },
  "ob.pickProvider": { "en": "Pick a provider", "zh-CN": "选择渠道" },
  "ob.next": { "en": "Next", "zh-CN": "下一步" },
  "ob.apiKey": { "en": "API key", "zh-CN": "API 密钥" },
  "ob.saveFinish": { "en": "Save & finish", "zh-CN": "保存并完成" },
  // daily panel
  "daily.tplTitle": { "en": "Report template", "zh-CN": "日报模板" },
  "daily.tplHint": { "en": "JSON with optional header/empty/sectionFormat/itemFormat/footer. Placeholders: {{date}}, {{name}}, {{count}}, {{title}}, {{url}}, {{note}}. Empty fields fall back to the built-in layout.", "zh-CN": "JSON 格式，可选 header/empty/sectionFormat/itemFormat/footer。占位符：{{date}}、{{name}}、{{count}}、{{title}}、{{url}}、{{note}}。留空字段回落内置样式。" },
  "daily.tplSave": { "en": "Save template", "zh-CN": "保存模板" },
  "daily.tplReset": { "en": "Reset to default", "zh-CN": "恢复默认" },
  "daily.tplSaved": { "en": "template saved", "zh-CN": "模板已保存" },
  "daily.tplReset2": { "en": "template reset to default", "zh-CN": "模板已恢复默认" },
  "daily.tplBadJson": { "en": "invalid JSON", "zh-CN": "JSON 格式错误" },
  "daily.title": { "en": "Daily Reports", "zh-CN": "每日日报" },
  "daily.hint": { "en": "Sources are fetched on heartbeat (hourly) and aggregated per day. GitHub trending (go) is enabled.", "zh-CN": "源按心跳（每小时）抓取并按日聚合。GitHub trending（go）已启用。" },
  "daily.generate": { "en": "Generate now", "zh-CN": "立即生成" },
  "daily.remove": { "en": "remove", "zh-CN": "移除" },
  "daily.noSources": { "en": "No custom sources — only built-in GitHub trending.", "zh-CN": "没有自定义源 —— 仅内置 GitHub trending。" },
  "daily.namePh": { "en": "name", "zh-CN": "名称" },
  "daily.add": { "en": "Add", "zh-CN": "添加" },
  "daily.view": { "en": "view", "zh-CN": "查看" },
  "daily.export": { "en": "export", "zh-CN": "导出" },
  "daily.noReports": { "en": "No reports yet — click Generate.", "zh-CN": "还没有日报 —— 点击生成。" },
  "daily.heartbeat": { "en": "Heartbeat jobs", "zh-CN": "心跳任务" },
  "daily.noHeartbeat": { "en": "No heartbeat jobs", "zh-CN": "无心跳任务" },
  "daily.heartbeatNA": { "en": "Heartbeat unavailable", "zh-CN": "心跳不可用" },
  "daily.needNameUrl": { "en": "name and url are required", "zh-CN": "需要名称和 URL" },
  "daily.sourceAdded": { "en": "source added: ", "zh-CN": "已添加源：" },
  "daily.sourceRemoved": { "en": "source removed: ", "zh-CN": "已移除源：" },
  "daily.exported": { "en": "exported: ", "zh-CN": "已导出：" },
  "daily.generated": { "en": "generated", "zh-CN": "已生成" },
  // approval panel
  "appr.title": { "en": "Approval Rules (hooks.json)", "zh-CN": "审批规则（hooks.json）" },
  "appr.hint": { "en": "Match tool calls and decide: allow / deny / replace / require approval. Rules run in order, first non-continue wins.", "zh-CN": "匹配工具调用并裁决：allow / deny / replace / require approval。规则按顺序执行，首个非 continue 生效。" },
  "appr.thName": { "en": "Name", "zh-CN": "名称" },
  "appr.thHook": { "en": "Hook", "zh-CN": "钩子" },
  "appr.thScope": { "en": "Scope", "zh-CN": "作用域" },
  "appr.thMatch": { "en": "Match", "zh-CN": "匹配" },
  "appr.thContains": { "en": "Contains", "zh-CN": "包含" },
  "appr.thVerdict": { "en": "Verdict", "zh-CN": "裁决" },
  "appr.enable": { "en": "enable", "zh-CN": "启用" },
  "appr.disable": { "en": "disable", "zh-CN": "停用" },
  "appr.del": { "en": "del", "zh-CN": "删除" },
  "appr.noRules": { "en": "No rules yet — everything is allowed.", "zh-CN": "还没有规则 —— 一切放行。" },
  "appr.namePh": { "en": "name", "zh-CN": "名称" },
  "appr.matchPh": { "en": "tool match (e.g. run_command)", "zh-CN": "工具匹配（如 run_command）" },
  "appr.containsPh": { "en": "input contains (e.g. danger)", "zh-CN": "输入包含（如 danger）" },
  "appr.reasonPh": { "en": "reason", "zh-CN": "原因" },
  "appr.addRule": { "en": "Add Rule", "zh-CN": "添加规则" },
  "appr.needNameMatch": { "en": "name and match are required", "zh-CN": "需要名称和匹配表达式" },
  "appr.saved": { "en": "saved", "zh-CN": "已保存" },
  // memory panel
  "mem.title": { "en": "Memory (MEMORY.md)", "zh-CN": "记忆（MEMORY.md）" },
  "mem.hint": { "en": "Top-5 keyword matches are injected into every turn. Global = all sessions; project = this workspace only.", "zh-CN": "每轮注入关键词 Top-5 命中。global = 所有会话；project = 仅当前工作区。" },
  "mem.revsTitle": { "en": "Memory revisions awaiting approval", "zh-CN": "待审批的记忆修订" },
  "mem.approve": { "en": "approve", "zh-CN": "批准" },
  "mem.reject": { "en": "reject", "zh-CN": "拒绝" },
  "mem.revsHint": { "en": "The agent proposes changes with the propose_memory tool; they apply only after you approve.", "zh-CN": "agent 用 propose_memory 工具提出修改；只有你批准后才生效。" },
  "mem.entries": { "en": " entries", "zh-CN": " 条" },
  "mem.del": { "en": "del", "zh-CN": "删除" },
  "mem.emptyLayer": { "en": "Empty layer.", "zh-CN": "该层还没有条目。" },
  "mem.sectionPh": { "en": "section", "zh-CN": "分区" },
  "mem.rememberPh": { "en": "remember that…", "zh-CN": "记住…" },
  "mem.add": { "en": "Add", "zh-CN": "添加" },
  "ws.empty": { "en": "empty", "zh-CN": "空" },
  "mem.saved": { "en": "saved", "zh-CN": "已保存" },
  "mem.approved": { "en": "approved ", "zh-CN": "已批准 " },
  "mem.rejected": { "en": "rejected ", "zh-CN": "已拒绝 " },
  "mem.export": { "en": "Export bundle", "zh-CN": "导出记忆包" },
  "mem.import": { "en": "Import", "zh-CN": "导入" },
  "mem.importPathPh": { "en": "bundle json path…", "zh-CN": "记忆包 json 路径…" },
  "mem.imported": { "en": "Imported {n} entries", "zh-CN": "导入 {n} 条" },
  "mem.exported": { "en": "Exported {n} entries", "zh-CN": "已导出 {n} 条" },
  // knowledge panel
  "kb.title": { "en": "Knowledge Base", "zh-CN": "知识库" },
  "kb.hint": { "en": "Documents are chunked and embedded locally; the model retrieves via the knowledge_search tool.", "zh-CN": "文档在本地分块并向量化；模型通过 knowledge_search 工具检索。" },
  "kb.chunks": { "en": " chunks", "zh-CN": " 块" },
  "kb.delete": { "en": "delete", "zh-CN": "删除" },
  "kb.empty": { "en": "No documents yet.", "zh-CN": "还没有文档。" },
  "kb.namePh": { "en": "document name", "zh-CN": "文档名称" },
  "kb.pastePh": { "en": "paste content…", "zh-CN": "粘贴内容…" },
  "kb.add": { "en": "Add", "zh-CN": "添加" },
  "kb.import": { "en": "Import .md/.txt", "zh-CN": "导入 .md/.txt" },
  "kb.searchPh": { "en": "test search…", "zh-CN": "检索测试…" },
  "kb.search": { "en": "Search", "zh-CN": "检索" },
  "kb.needNameContent": { "en": "name and content are required", "zh-CN": "需要名称和内容" },
  "kb.saved": { "en": "saved ", "zh-CN": "已保存 " },
  "kb.imported": { "en": "imported ", "zh-CN": "已导入 " },
  // providers panel
  "prov.title": { "en": "Providers (BYOK)", "zh-CN": "模型渠道（BYOK）" },
  "prov.workdir": { "en": "Work dir (tool sandbox root): ", "zh-CN": "工作目录（工具沙箱根）： " },
  "prov.workdirHome": { "en": "(home)", "zh-CN": "（主目录）" },
  "prov.newWorkdir": { "en": "new work dir", "zh-CN": "新工作目录" },
  "prov.set": { "en": "Set", "zh-CN": "设置" },
  "prov.keysHint": { "en": "Keys are stored in the OS credential store (Credential Manager / Keychain), never in plaintext files.", "zh-CN": "密钥存放在系统凭据库（Windows 凭据管理器 / Keychain），绝不落明文文件。" },
  "prov.default": { "en": "default", "zh-CN": "默认" },
  "prov.keySet": { "en": "key set", "zh-CN": "已存密钥" },
  "prov.apiKey": { "en": "API Key", "zh-CN": "API 密钥" },
  "prov.save": { "en": "Save", "zh-CN": "保存" },
  "prov.setIdDefault": { "en": "Set Default", "zh-CN": "设为默认" },
  "prov.idPh": { "en": "id (unique)", "zh-CN": "id（唯一）" },
  "prov.namePh": { "en": "name", "zh-CN": "名称" },
  "prov.baseUrlPh": { "en": "Base URL (https://...)", "zh-CN": "接口地址（https://...）" },
  "prov.modelPh": { "en": "model", "zh-CN": "模型" },
  "prov.workdirUpdated": { "en": "work dir updated", "zh-CN": "工作目录已更新" },
  "prov.added": { "en": "provider added: ", "zh-CN": "已添加渠道：" },
  "prov.deleted": { "en": "provider deleted: ", "zh-CN": "已删除渠道：" },
  "prov.keySaved": { "en": "key saved to OS credential store", "zh-CN": "密钥已存入系统凭据库" },
  "nav.dev": { "en": "Development", "zh-CN": "智能研发" },
  "nav.tools": { "en": "Productivity", "zh-CN": "效率工具" },
  "nav.office": { "en": "Office", "zh-CN": "智慧办公" },
  "nav.insight": { "en": "Insights", "zh-CN": "行业洞察" },
  "nav.coding": { "en": "Coding Assistant", "zh-CN": "Coding 助手" },
  "nav.logs": { "en": "Live Logs", "zh-CN": "实时日志诊断" },
  "nav.bom": { "en": "BOM Check", "zh-CN": "BOM 转换核查" },
  "nav.translate": { "en": "AI Translate", "zh-CN": "AI 翻译" },
  "nav.ppt": { "en": "PPT Assistant", "zh-CN": "PPT 助手" },
  "nav.kb": { "en": "Knowledge Base", "zh-CN": "个人知识库" },
  "nav.meeting": { "en": "Meeting Notes", "zh-CN": "会议纪要" },
  "nav.daily": { "en": "Tech Daily", "zh-CN": "技术日报" },
  "page.logsDesc": { "en": "Live log & diagnostics view is under development", "zh-CN": "运行日志与诊断面板开发中" },
  "page.pptDesc": { "en": "Describe a topic and the agent builds a .pptx via make_pptx — start it from the Coding Assistant", "zh-CN": "输入主题后 agent 会调用 make_pptx 生成演示文稿，请在 Coding 助手中直接发起" },
  "page.meetingDesc": { "en": "Meeting notes transcription is under development", "zh-CN": "会议纪要整理开发中" },
  "page.back": { "en": "Back", "zh-CN": "返回" },
  "page.crashed": { "en": "This page failed to render", "zh-CN": "页面渲染出错" },
  "page.crashedDesc": { "en": "An unexpected error occurred. You can go back and retry.", "zh-CN": "发生意外错误，可返回上一页重试。" },
  "tr.title": { "en": "AI Translate", "zh-CN": "AI 翻译" },
  "tr.hint": { "en": "Multi-provider parallel translation with glossary support", "zh-CN": "多模型并行翻译，支持术语表" },
  "tr.textPh": { "en": "Paste text to translate…", "zh-CN": "粘贴要翻译的文本…" },
  "tr.resultPh": { "en": "Translation appears here", "zh-CN": "译文显示在这里" },
  "tr.langPh": { "en": "Target language", "zh-CN": "目标语言" },
  "tr.provPh": { "en": "Provider IDs (comma = parallel, empty = default)", "zh-CN": "渠道 ID（逗号分隔并行，留空用默认）" },
  "tr.glossPh": { "en": "Glossary: term=target, one per line", "zh-CN": "术语表：术语=译名，每行一条" },
  "tr.translate": { "en": "Translate", "zh-CN": "翻译" },
  "tr.parallel": { "en": "Parallel", "zh-CN": "并行" },
  "tr.needText": { "en": "Enter text to translate first", "zh-CN": "请先输入要翻译的文本" },
  "tr.badGlossary": { "en": "Invalid glossary line (expected term=target)", "zh-CN": "术语表格式错误（应为 术语=译名）" },
  "app.subagent": { "en": "Subagent", "zh-CN": "子智能体" },
  "app.tipQualityFloor": { "en": "Quality floor", "zh-CN": "质量下限" },
  "app.tipPlanner": { "en": "Planner model", "zh-CN": "规划模型" },
  "app.tipEffort": { "en": "Reasoning effort", "zh-CN": "推理力度" },
  "app.tipSubagent": { "en": "Run a subagent", "zh-CN": "运行子智能体" },
  "mcp.start": { "en": "Start", "zh-CN": "启动" },
  "tele.exportCsv": { "en": "Export CSV", "zh-CN": "导出 CSV" },
  "sub.namePh": { "en": "agent name", "zh-CN": "智能体名称" },
  "sub.taskPh": { "en": "task for the subagent", "zh-CN": "子智能体任务" },
  "sub.run": { "en": "Run", "zh-CN": "运行" },
  "sub.running": { "en": "Running…", "zh-CN": "运行中…" },
  "app.compactSoon": { "en": "compact soon", "zh-CN": "即将压缩" },
  "app.compactSoonTip": { "en": "Older messages will be summarized automatically at 200 messages", "zh-CN": "达到 200 条消息时旧消息将自动折叠为摘要" },
  "search.title": { "en": "Search", "zh-CN": "搜索" },
  // common
  "pb.errTitle": { "en": "Something went wrong", "zh-CN": "页面渲染出错" },
  "pb.retry": { "en": "Retry", "zh-CN": "重试" },
  "c.close": { "en": "×", "zh-CN": "×" },
};

interface I18nCtx {
  lang: Lang;
  setLang: (l: Lang) => void;
  t: (key: string, fallback?: string) => string;
}

const Ctx = createContext<I18nCtx>({ lang: "en", setLang: () => {}, t: (k, f) => f ?? k });

const LS_KEY = "nexa.lang";

export function I18nProvider(props: { children: ReactNode }) {
  const [lang, setLangState] = useState<Lang>(() => {
    const v = localStorage.getItem(LS_KEY);
    return v === "zh-CN" ? "zh-CN" : "en";
  });
  const setLang = useCallback((l: Lang) => {
    setLangState(l);
    localStorage.setItem(LS_KEY, l);
  }, []);
  const t = useCallback((key: string, fallback?: string) => {
    const e = DICT[key];
    return e ? e[lang] : (fallback ?? key);
  }, [lang]);
  return <Ctx.Provider value={{ lang, setLang, t }}>{props.children}</Ctx.Provider>;
}

export function useI18n() {
  return useContext(Ctx);
}