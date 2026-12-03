import { useCallback, useEffect, useState } from "react";
import { useI18n } from "../i18n";
import * as App from "../../wailsjs/go/main/App";

export function MCPServersPanel() {
  const { t } = useI18n();
  const [servers, setServers] = useState<Record<string, any>[]>([]);
  const [name, setName] = useState("");
  const [command, setCommand] = useState("");
  const [args, setArgs] = useState("");
  const [msg, setMsg] = useState("");

  const load = useCallback(async () => {
    try { setServers(await App.ListMCPServersForTab()); }
    catch (e) { setMsg(String(e)); }
  }, []);
  useEffect(() => { void load(); }, [load]);

  async function start() {
    if (!name.trim() || !command.trim()) { setMsg("name and command are required"); return; }
    const argList = args.split(/\s+/).filter(Boolean);
    try {
      await App.StartMCPServerForTab({ name: name.trim(), command: command.trim(), args: argList, env: {} });
      setMsg("started " + name.trim());
      setName(""); setCommand(""); setArgs("");
      await load();
    } catch (e) { setMsg(String(e)); }
  }

  async function stop(n: string) {
    try {
      await App.StopMCPServerForTab(n);
      await load();
    } catch (e) { setMsg(String(e)); }
  }

  async function remove(n: string) {
    try {
      await App.RemoveMCPServerForTab(n);
      setMsg("removed " + n + " (config deleted)");
      await load();
    } catch (e) { setMsg(String(e)); }
  }

  return (
    <div className="panel">
      <h3>{t("mcp.title")}</h3>
      <p className="hint">{t("mcp.hint")}</p>
      <ul className="memlist">
        {servers.map((s, i) => (
          <li key={i}>
            <span className="tag">{s.name}</span> {Array.isArray(s.tools) ? s.tools.length : 0} tools
            <button className="mini" onClick={() => void stop(s.name)}>{t("mcp.stop")}</button>
            <button className="mini" onClick={() => void remove(s.name)}>{t("mcp.remove")}</button>
          </li>
        ))}
        {servers.length === 0 && <li className="dim">{t("mcp.empty")}</li>}
      </ul>
      <div className="ruleform">
        <input placeholder={t("mcp.namePh")} className="mw110" value={name} onChange={(e) => setName(e.target.value)} />
        <input placeholder={t("mcp.cmdPh")} className="mw130" value={command} onChange={(e) => setCommand(e.target.value)} />
        <input placeholder={t("mcp.argsPh")} value={args} onChange={(e) => setArgs(e.target.value)} />
        <button onClick={() => void start()}>{t("mcp.start", "Start")}</button>
      </div>
      {msg && <p className="hint">{msg}</p>}
    </div>
  );
}
