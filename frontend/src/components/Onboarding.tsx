import { useState } from "react";
import * as App from "../../wailsjs/go/main/App";
import { provider } from "../../wailsjs/go/models";

// F6.5 onboarding：首次启动 BYOK 配置向导（localStorage nexa.onboarded 记忆；跳过后不再弹）
export function Onboarding(props: {
  providers: provider.ProviderConfig[];
  hasKey: Record<string, boolean>;
  onDone: () => void;
}) {
  const [step, setStep] = useState(0);
  const [sel, setSel] = useState(props.providers[0]?.id ?? "");
  const [key, setKey] = useState("");
  const [msg, setMsg] = useState("");

  function finish() {
    localStorage.setItem("nexa.onboarded", "1");
    props.onDone();
  }

  async function saveKey() {
    try {
      await (App.SetProviderKeyForTab as unknown as (id: string, k: string) => Promise<void>)(sel, key);
      await (App.SetDefaultProviderForTab as unknown as (id: string) => Promise<void>)(sel);
      finish();
    } catch (e) { setMsg(String(e)); }
  }

  return (
    <div className="onboard-mask">
      <div className="onboard-card">
        {step === 0 && (
          <>
            <h2>Welcome to Nex-A-Promax</h2>
            <p className="hint">Your keys stay in the OS credential store. Configure one provider to start.</p>
            <div className="onboardrow">
              <button className="btn-allow" onClick={() => setStep(1)}>Let's go</button>
              <button onClick={finish}>Skip</button>
            </div>
          </>
        )}
        {step === 1 && (
          <>
            <h2>Pick a provider</h2>
            <select value={sel} onChange={(e) => setSel(e.target.value)}>
              {props.providers.map((p) => (
                <option key={p.id} value={p.id}>{p.name} ({p.model})</option>
              ))}
            </select>
            <div className="onboardrow">
              <button className="btn-allow" disabled={!sel} onClick={() => setStep(2)}>Next</button>
              <button onClick={finish}>Skip</button>
            </div>
          </>
        )}
        {step === 2 && (
          <>
            <h2>API key</h2>
            <input type="password" placeholder="sk-..." value={key} onChange={(e) => setKey(e.target.value)} />
            {msg && <p className="hint">{msg}</p>}
            <div className="onboardrow">
              <button className="btn-allow" disabled={!key.trim()} onClick={() => void saveKey()}>Save & finish</button>
              <button onClick={finish}>Skip</button>
            </div>
          </>
        )}
      </div>
    </div>
  );
}