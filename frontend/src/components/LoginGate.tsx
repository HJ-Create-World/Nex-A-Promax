import { useEffect, useState } from "react";
import { useI18n } from "../i18n";
import * as App from "../../wailsjs/go/main/App";

// 本地账号登录门（F7 账号体系）：未初始化→注册首个管理员；已初始化→登录。
export function LoginGate(props: { onAuthed: (user: string, role: string) => void }) {
  const { t } = useI18n();
  const [mode, setMode] = useState<"init" | "login">("login");
  const [name, setName] = useState("");
  const [disp, setDisp] = useState("");
  const [pw, setPw] = useState("");
  const [pw2, setPw2] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    void (async () => {
      try {
        const st = await (App.AccountStatusForTab as unknown as () => Promise<{ initialized: boolean; loggedIn: boolean; user: string; role: string }>)( );
        if (st.loggedIn) { props.onAuthed(st.user, st.role); return; }
        setMode(st.initialized ? "login" : "init");
      } catch { setMode("login"); }
    })();
  }, []);

  async function submit() {
    setMsg("");
    if (!name.trim() || !pw) { setMsg(t("acct.needInput")); return; }
    if (mode === "init" && pw !== pw2) { setMsg(t("acct.pwMismatch")); return; }
    setBusy(true);
    try {
      const r = mode === "init"
        ? await (App.AccountRegisterForTab as unknown as (n: string, d: string, p: string) => Promise<{ name: string; role: string }>)(name.trim(), disp.trim(), pw)
        : await (App.AccountLoginForTab as unknown as (n: string, p: string) => Promise<{ name: string; role: string }>)(name.trim(), pw);
      props.onAuthed(r.name, r.role);
    } catch (e) { setMsg(String(e)); } finally { setBusy(false); }
  }

  return (
    <div className="login-mask">
      <div className="login-card">
        <h2>{mode === "init" ? t("acct.createAdmin") : t("acct.signIn")}</h2>
        <p className="hint">{mode === "init" ? t("acct.firstUserAdmin") : t("acct.localOnly")}</p>
        <label>{t("acct.username")}</label>
        <input value={name} onChange={(e) => setName(e.target.value)} onKeyDown={(e) => { if (e.key === "Enter") void submit(); }} />
        {mode === "init" && (
          <><label>{t("acct.displayName")}</label>
          <input value={disp} onChange={(e) => setDisp(e.target.value)} /></>
        )}
        <label>{t("acct.password")}</label>
        <input type="password" value={pw} onChange={(e) => setPw(e.target.value)} onKeyDown={(e) => { if (e.key === "Enter") void submit(); }} />
        {mode === "init" && (
          <><label>{t("acct.confirmPw")}</label>
          <input type="password" value={pw2} onChange={(e) => setPw2(e.target.value)} onKeyDown={(e) => { if (e.key === "Enter") void submit(); }} /></>
        )}
        {msg && <p className="login-err">{msg}</p>}
        <button className="btn-allow" disabled={busy} onClick={() => void submit()}>
          {mode === "init" ? t("acct.register") : t("acct.login")}
        </button>
      </div>
    </div>
  );
}
