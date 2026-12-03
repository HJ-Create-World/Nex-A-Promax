import { useState } from "react";
import { ProvidersPanel } from "./ProvidersPanel";
import { ApprovalRulesPanel } from "./ApprovalRulesPanel";
import { MemoryPanel } from "./MemoryPanel";
import { UsagePanel } from "./UsagePanel";
import { MCPServersPanel } from "./MCPServersPanel";
import { SkillsPanel } from "./SkillsPanel";
import { KnowledgePanel } from "./KnowledgePanel";
import { AboutPanel } from "./AboutPanel";
import { DailyPanel } from "./DailyPanel";
import { SpreadPanel } from "./SpreadPanel";
import { TranslatePanel } from "./TranslatePanel";
import { UpdatePanel, TelemetrySection } from "./UpdatePanel";
import { provider } from "../../wailsjs/go/models";
import { useI18n } from "../i18n";
import { useTheme } from "../theme";
import { ArchivePanel } from "./ArchivePanel";

const TABS = ["Providers", "Approvals", "Memory", "Skills", "MCP", "Usage", "Knowledge", "Daily", "BOM", "Translate", "Archive", "About"] as const;
type Tab = (typeof TABS)[number];

export function SettingsDrawer(props: {
  providers: provider.ProviderConfig[];
  hasKey: Record<string, boolean>;
  defaultId: string;
  onClose: () => void;
  onChanged: () => void;
}) {
  const { t } = useI18n();
  const { theme, setTheme } = useTheme();
  const [tab, setTab] = useState<Tab>("Providers");

  return (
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
      {tab === "Approvals" && <ApprovalRulesPanel />}
      {tab === "Memory" && <MemoryPanel />}
      {tab === "Skills" && <SkillsPanel />}
      {tab === "MCP" && <MCPServersPanel />}
      {tab === "Usage" && <UsagePanel />}
      {tab === "Knowledge" && <KnowledgePanel />}
      {tab === "Daily" && <DailyPanel />}
      {tab === "BOM" && <SpreadPanel />}
      {tab === "Translate" && <TranslatePanel />}
      {tab === "Archive" && <ArchivePanel />}
      {tab === "About" && (
        <>
          <UpdatePanel />
          <TelemetrySection />
        </>
      )}
      {tab === "About" && <AboutPanel />}
    </div>
  );
}
