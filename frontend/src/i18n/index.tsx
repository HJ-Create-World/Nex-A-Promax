import { createContext, useContext, useState, useCallback } from "react";
import type { ReactNode } from "react";

// F6.1 i18n：zh-CN/en 双语（最小覆盖主界面与设置高频文案；命名空间对齐原版思路）
type Lang = "zh-CN" | "en";

const DICT: Record<string, Record<Lang, string>> = {
  // app shell
  "app.newSession": { "en": "+ New Session", "zh-CN": "+ 新会话" },
  "app.settings": { "en": "⚙ Settings", "zh-CN": "⚙ 设置" },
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
  // daily panel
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
  "mem.saved": { "en": "saved", "zh-CN": "已保存" },
  "mem.approved": { "en": "approved ", "zh-CN": "已批准 " },
  "mem.rejected": { "en": "rejected ", "zh-CN": "已拒绝 " },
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
  // common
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