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
  const [custom, setCustom] = useState(false);
  const [cname, setCname] = useState("");
  const [cbase, setCbase] = useState("");
  const [cmodel, setCmodel] = useState("");

  function finish() {
    localStorage.setItem("nexa.onboarded", "1");
    props.onDone();
  }

  let lastCustomId = "";
  async function nextStep() {
    if (custom) {
      try {
        const id = "custom-" + Date.now();
        await (App.UpsertProviderForTab as unknown as (c: provider.ProviderConfig) => Promise<void>)({ id, name: cname, wire: "openai-compat", baseUrl: cbase, model: cmodel } as provider.ProviderConfig);
        setSel(id); lastCustomId = id;
      } catch (e) { setMsg(String(e)); return; }
    }
    setStep(2);
  }

  async function saveKey() {
    try {
      const target = lastCustomId || sel;
      await (App.SetProviderKeyForTab as unknown as (id: string, k: string) => Promise<void>)(target, key);
      await (App.SetDefaultProviderForTab as unknown as (id: string) => Promise<void>)(lastCustomId || sel);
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
            <select value={custom ? "__custom__" : sel} onChange={(e) => { const v = e.target.value; if (v === "__custom__") { setCustom(true); } else { setCustom(false); setSel(v); } }}>
              {props.providers.map((p) => (
                <option key={p.id} value={p.id}>{p.name} ({p.model})</option>
              ))}
              <option value="__custom__">{t("ob.custom", "Custom provider…")}</option>
            </select>
            {custom && (
              <div className="ruleform col-stretch mt8">
                <input placeholder={t("ob.cnamePh", "name")} value={cname} onChange={(e) => setCname(e.target.value)} />
                <input placeholder="https://api.example.com/v1" value={cbase} onChange={(e) => setCbase(e.target.value)} />
                <input placeholder={t("ob.cmodelPh", "model id")} value={cmodel} onChange={(e) => setCmodel(e.target.value)} />
              </div>
            )}
            <div className="onboardrow">
              <button className="btn-allow" disabled={!sel || (custom && (!cname.trim() || !cbase.trim() || !cmodel.trim()))} onClick={() => void nextStep()}>{t("ob.next")}</button>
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