import { useState } from "react";
import { ProvidersPanel } from "./ProvidersPanel";
import { ApprovalRulesPanel } from "./ApprovalRulesPanel";
import { MemoryPanel } from "./MemoryPanel";
import { UsagePanel } from "./UsagePanel";
import { MCPServersPanel } from "./MCPServersPanel";
import { SkillsPanel } from "./SkillsPanel";
import { KnowledgePanel } from "./KnowledgePanel";
import { AboutPanel } from "./AboutPanel";
import { AccountPanel } from "./AccountPanel";
import { DailyPanel } from "./DailyPanel";
import { SpreadPanel } from "./SpreadPanel";
import { TranslatePanel } from "./TranslatePanel";
import { UpdatePanel, TelemetrySection } from "./UpdatePanel";
import { provider } from "../../wailsjs/go/models";
import { useI18n } from "../i18n";
import { useTheme, applyThemePack } from "../theme";
import { ArchivePanel } from "./ArchivePanel";
import { ThemePackSection } from "./ThemePackSection";
import { useEffect } from "react";
import type { ThemePack } from "../theme";
import { PageBoundary } from "./PageBoundary";

const TABS = ["Providers", "Approvals", "Memory", "Skills", "MCP", "Usage", "Knowledge", "Daily", "BOM", "Translate", "Archive", "Account", "About"] as const;
type Tab = (typeof TABS)[number];

export function SettingsDrawer(props: {
  providers: provider.ProviderConfig[];
  hasKey: Record<string, boolean>;
  defaultId: string;
  authRole: string;
  authUser: string;
  onClose: () => void;
  onChanged: () => void;
}) {
  const { t } = useI18n();
  const { theme, setTheme } = useTheme();
  const [tab, setTab] = useState<Tab>("Providers");

  // 恢复上次应用的主题包
  useEffect(() => {
    try {
      const raw = localStorage.getItem("nexa.themepack");
      if (raw) applyThemePackSafe(JSON.parse(raw));
    } catch { /* 忽略坏包 */ }
  }, []);

  return (
    <PageBoundary>
    <div className="drawer">
      <div className="drawerhead">
        <h2>{t("settings.title")}</h2>
        <button className="tabclose" onClick={props.onClose}>×</button>
      </div>
      <div className="themerow">
        <span className="dim">{t("theme.label")}</span>
        <button className={"mini" + (theme === "dark" ? " on" : "")} onClick={() => setTheme("dark")}>{t("theme.dark")}</button>
        <button className={"mini" + (theme === "light" ? " on" : "")} onClick={() => setTheme("light")}>{t("theme.light")}</button>
      </div>
      <div className="drawertabs">
        {TABS.map((tb) => (
          <button key={tb} className={"drawertab" + (tab === tb ? " on" : "")} onClick={() => setTab(tb)}>{t("tab." + tb, tb)}</button>
        ))}
      </div>
      {tab === "Providers" && (
        <ProvidersPanel
          providers={props.providers}
          hasKey={props.hasKey}
          defaultId={props.defaultId}
          onKeySaved={() => props.onChanged()}
        />
      )}
      {tab === "Approvals" && <PageBoundary><ApprovalRulesPanel /></PageBoundary>}
      {tab === "Memory" && <PageBoundary><MemoryPanel /></PageBoundary>}
      {tab === "Skills" && <PageBoundary><SkillsPanel /></PageBoundary>}
      {tab === "MCP" && <PageBoundary><MCPServersPanel /></PageBoundary>}
      {tab === "Usage" && <PageBoundary><UsagePanel /></PageBoundary>}
      {tab === "Knowledge" && <PageBoundary><KnowledgePanel /></PageBoundary>}
      {tab === "Daily" && <PageBoundary><DailyPanel /></PageBoundary>}
      {tab === "BOM" && <PageBoundary><SpreadPanel /></PageBoundary>}
      {tab === "Translate" && <PageBoundary><TranslatePanel /></PageBoundary>}
      {tab === "Archive" && <PageBoundary><ArchivePanel /></PageBoundary>}
      {tab === "Account" && <PageBoundary><AccountPanel role={props.authRole} selfName={props.authUser} /></PageBoundary>}
      {tab === "About" && (
        <>
          <PageBoundary>
            <UpdatePanel />
            <TelemetrySection />
          </PageBoundary>
          <PageBoundary>
            <AboutPanel />
          </PageBoundary>
          <PageBoundary>
            <ThemePackSection />
          </PageBoundary>
        </>
      )}
    </div>
    </PageBoundary>
  );
}
function applyThemePackSafe(pack: ThemePack) {
  try { applyThemePack(pack); } catch { /* bad vars */ }
}
