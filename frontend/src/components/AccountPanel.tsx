import { useCallback, useEffect, useState } from "react";
import { useI18n } from "../i18n";
import * as App from "../../wailsjs/go/main/App";

// 管理员端账号面板：账号清单 + 启停（仅 admin 可操作，Go 侧二次校验）。
export function AccountPanel(props: { role: string; selfName: string }) {
  const { t } = useI18n();
  const [users, setUsers] = useState<{ id: string; name: string; displayName: string; role: string; disabled: boolean; createdAt: string; lastLoginAt: string }[]>([]);
  const [msg, setMsg] = useState("");
  const [chgId, setChgId] = useState("");
  const [newPw, setNewPw] = useState("");
  const [selfOld, setSelfOld] = useState("");
  const [selfNew, setSelfNew] = useState("");
  const isAdmin = props.role === "admin";

  const load = useCallback(async () => {
    try {
      const us = await (App.AccountListForTab as unknown as () => Promise<typeof users>)();
      setUsers(us || []);
    } catch (e) { setMsg(String(e)); }
  }, []);

  useEffect(() => { void load(); }, [load]);

  async function toggle(u: { id: string; disabled: boolean }) {
    setMsg("");
    try {
      await (App.AccountSetDisabledForTab as unknown as (id: string, d: boolean) => Promise<void>)(u.id, !u.disabled);
      await load();
    } catch (e) { setMsg(String(e)); }
  }

  async function resetPw(u: { id: string }) {
    setMsg("");
    try {
      await (App.AccountResetPasswordForTab as unknown as (id: string, pw: string) => Promise<void>)(u.id, newPw);
      setMsg(t("acct.resetOk")); setChgId(""); setNewPw("");
    } catch (e) { setMsg(String(e)); }
  }

  async function delUser(u: { id: string }) {
    setMsg("");
    try {
      await (App.AccountDeleteForTab as unknown as (id: string) => Promise<void>)(u.id);
      await load();
    } catch (e) { setMsg(String(e)); }
  }

  async function changeSelfPw() {
    setMsg("");
    try {
      await (App.AccountChangePasswordForTab as unknown as (o: string, n: string) => Promise<void>)(selfOld, selfNew);
      setMsg(t("acct.changeOk")); setSelfOld(""); setSelfNew("");
    } catch (e) { setMsg(String(e)); }
  }

  return (
    <div className="panel">
      <div className="paneltitle">{t("acct.panelTitle")}</div>
      <p className="dim">{t("acct.panelHint")}</p>
      {msg && <p className="login-err">{msg}</p>}
      <table className="accttable">
        <thead><tr><th>{t("acct.username")}</th><th>{t("acct.role")}</th><th>{t("acct.status")}</th>{isAdmin && <th></th>}</tr></thead>
        <tbody>
          {users.map((u) => (
            <tr key={u.id}>
              <td>{u.displayName || u.name}</td>
              <td><span className="modelbadge dim">{u.role}</span></td>
              <td>{u.disabled ? t("acct.disabled") : t("acct.active")}</td>
              {isAdmin && (
                <td className="acctops">
                  <button className="ghostbtn" onClick={() => void toggle(u)}>{u.disabled ? t("acct.enable") : t("acct.disable")}</button>
                  <button className="ghostbtn" onClick={() => { setChgId(chgId === u.id ? "" : u.id); setNewPw(""); }}>{t("acct.reset")}</button>
                  {u.name !== props.selfName && <button className="ghostbtn danger" onClick={() => void delUser(u)}>{t("acct.delete")}</button>}
                </td>
              )}
            </tr>
          ))}
        </tbody>
      </table>
      {chgId && (
        <div className="acctreset">
          <input type="password" placeholder={t("acct.newPwPh")} value={newPw} onChange={(e) => setNewPw(e.target.value)} />
          <button className="mini" onClick={() => { const u = users.find((x) => x.id === chgId); if (u) void resetPw(u); }}>{t("acct.apply")}</button>
          <button className="ghostbtn" onClick={() => setChgId("")}>{t("acct.cancel")}</button>
        </div>
      )}
      <h3>{t("acct.changeSelf")}</h3>
      <div className="acctreset">
        <input type="password" placeholder={t("acct.oldPwPh")} value={selfOld} onChange={(e) => setSelfOld(e.target.value)} />
        <input type="password" placeholder={t("acct.newPwPh")} value={selfNew} onChange={(e) => setSelfNew(e.target.value)} />
        <button className="mini" onClick={() => void changeSelfPw()}>{t("acct.apply")}</button>
      </div>
      {!isAdmin && <p className="dim">{t("acct.adminOnly")}</p>}
    </div>
  );
}
