import { useState } from "react";
import { useI18n } from "../i18n";
import * as App from "../../wailsjs/go/main/App";
import { provider } from "../../wailsjs/go/models";

// F6.5 onboarding：首次启动 BYOK 配置向导（localStorage nexa.onboarded 记忆；跳过后不再弹）
export function Onboarding(props: {
  providers: provider.ProviderConfig[];
  hasKey: Record<string, boolean>;
  onDone: () => void;
}) {
  const { t } = useI18n();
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
            <h2>{t("ob.welcome")}</h2>
            <p className="hint">{t("ob.welcomeHint")}</p>
            <div className="onboardrow">
              <button className="btn-allow" onClick={() => setStep(1)}>{t("ob.letsGo")}</button>
              <button className="ghostbtn" onClick={finish}>{t("ob.skip")}</button>
            </div>
          </>
        )}
        {step === 1 && (
          <>
            <h2>{t("ob.pickProvider")}</h2>
            <select value={sel} onChange={(e) => setSel(e.target.value)}>
              {props.providers.map((p) => (
                <option key={p.id} value={p.id}>{p.name} ({p.model})</option>
              ))}
            </select>
            <div className="onboardrow">
              <button className="btn-allow" disabled={!sel} onClick={() => setStep(2)}>{t("ob.next")}</button>
              <button className="ghostbtn" onClick={finish}>{t("ob.skip", "Skip")}</button>
            </div>
          </>
        )}
        {step === 2 && (
          <>
            <h2>{t("ob.apiKey")}</h2>
            <input type="password" placeholder="sk-..." value={key} onChange={(e) => setKey(e.target.value)} />
            {msg && <p className="hint">{msg}</p>}
            <div className="onboardrow">
              <button className="btn-allow" disabled={!key.trim()} onClick={() => void saveKey()}>{t("ob.saveFinish")}</button>
              <button className="ghostbtn" onClick={finish}>{t("ob.skip", "Skip")}</button>
            </div>
          </>
        )}
      </div>
    </div>
  );
}