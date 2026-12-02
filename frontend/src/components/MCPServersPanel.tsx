import { useCallback, useEffect, useState } from "react";
import * as App from "../../wailsjs/go/main/App";

export function MCPServersPanel() {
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
      <h3>MCP Servers</h3>
      <p className="hint">stdio servers; tools surface as mcp_&lt;server&gt;_&lt;tool&gt; and are announced to the model automatically.</p>
      <ul className="memlist">
        {servers.map((s, i) => (
          <li key={i}>
            <span className="tag">{s.name}</span> {Array.isArray(s.tools) ? s.tools.length : 0} tools
            <button className="mini" onClick={() => void stop(s.name)}>stop</button>
            <button className="mini" onClick={() => void remove(s.name)}>remove</button>
          </li>
        ))}
        {servers.length === 0 && <li className="dim">No MCP servers connected.</li>}
      </ul>
      <div className="ruleform">
        <input placeholder="name" style={{ maxWidth: 110 }} value={name} onChange={(e) => setName(e.target.value)} />
        <input placeholder="command (e.g. node)" style={{ maxWidth: 130 }} value={command} onChange={(e) => setCommand(e.target.value)} />
        <input placeholder="args…" value={args} onChange={(e) => setArgs(e.target.value)} />
        <button onClick={() => void start()}>Start</button>
      </div>
      {msg && <p className="hint">{msg}</p>}
    </div>
  );
}
