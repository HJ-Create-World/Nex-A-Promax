import { useState } from "react";
import * as App from "../../wailsjs/go/main/App";
import { provider } from "../../wailsjs/go/models";

export function ProvidersPanel(props: {
  providers: provider.ProviderConfig[];
  hasKey: Record<string, boolean>;
  defaultId: string;
  onKeySaved: (id: string) => void;
}) {
  const [draft, setDraft] = useState<Record<string, string>>({});
  const [msg, setMsg] = useState("");

  async function saveKey(id: string) {
    const k = draft[id]; if (!k) return;
    try {
      await App.SetProviderKeyForTab(id, k);
      setDraft((d) => ({ ...d, [id]: "" }));
      setMsg("key saved to OS credential store");
      props.onKeySaved(id);
    } catch (e) { setMsg(String(e)); }
  }

  async function makeDefault(id: string) {
    try {
      await App.SetDefaultProviderForTab(id);
      props.onKeySaved(id); // 复用：触发父层刷新 default
    } catch (e) { setMsg(String(e)); }
  }

  return (
    <div className="panel">
      <h3>Providers (BYOK)</h3>
      <p className="hint">Keys are stored in the OS credential store (Credential Manager / Keychain), never in plaintext files.</p>
      {props.providers.map((p) => (
        <div key={p.id} className="prov">
          <div className="provhead">
            <b>{p.name}</b>
            <span className="tag">{p.model}</span>
            {props.defaultId === p.id && <span className="tag def">default</span>}
            {props.hasKey[p.id] && <span className="tag ok">key set</span>}
          </div>
          <div className="provrow">
            <input
              type="password"
              placeholder="API Key"
              value={draft[p.id] ?? ""}
              onChange={(e) => setDraft((d) => ({ ...d, [p.id]: e.target.value }))}
            />
            <button onClick={() => void saveKey(p.id)}>Save</button>
            <button onClick={() => void makeDefault(p.id)}>Set Default</button>
          </div>
        </div>
      ))}
      {msg && <p className="hint">{msg}</p>}
    </div>
  );
}
