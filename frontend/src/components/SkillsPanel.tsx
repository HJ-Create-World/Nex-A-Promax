import { useCallback, useEffect, useState } from "react";
import { useI18n } from "../i18n";
import * as App from "../../wailsjs/go/main/App";
import { skills } from "../../wailsjs/go/models";

export function SkillsPanel() {
  const { t } = useI18n();
  const [list, setList] = useState<skills.Skill[]>([]);
  const [msg, setMsg] = useState("");

  const load = useCallback(async () => {
    try { setList(await App.ListSkillsForTab()); }
    catch (e) { setMsg(String(e)); }
  }, []);
  useEffect(() => { void load(); }, [load]);

  async function toggle(s: skills.Skill) {
    try {
      await App.SetSkillEnabledForTab(s.name, !s.enabled);
      await load();
    } catch (e) { setMsg(String(e)); }
  }

  return (
    <div className="panel">
      <h3>{t("skills.title")}</h3>
      <p className="hint">{t("skills.hint")}</p>
      <ul className="memlist">
        {list.map((s) => (
          <li key={s.name}>
            <span className={"tag" + (s.enabled ? " ok" : "")}>{s.enabled ? "on" : "off"}</span>
            <strong>{s.name}</strong>
            <span className="dim"> — {s.description || "(no description)"}</span>
            <button className="mini" onClick={() => void toggle(s)}>{s.enabled ? "disable" : "enable"}</button>
          </li>
        ))}
        {list.length === 0 && <li className="dim">{t("skills.empty")}</li>}
      </ul>
      {msg && <p className="hint">{msg}</p>}
    </div>
  );
}
