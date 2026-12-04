import { useCallback, useEffect, useState } from "react";
import { useI18n } from "../i18n";
import * as App from "../../wailsjs/go/main/App";

// 管理员端账号面板：账号清单 + 启停（仅 admin 可操作，Go 侧二次校验）。
export function AccountPanel(props: { role: string }) {
  const { t } = useI18n();
  const [users, setUsers] = useState<{ id: string; name: string; displayName: string; role: string; disabled: boolean; createdAt: string; lastLoginAt: string }[]>([]);
  const [msg, setMsg] = useState("");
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
              {isAdmin && <td><button className="ghostbtn" onClick={() => void toggle(u)}>{u.disabled ? t("acct.enable") : t("acct.disable")}</button></td>}
            </tr>
          ))}
        </tbody>
      </table>
      {!isAdmin && <p className="dim">{t("acct.adminOnly")}</p>}
    </div>
  );
}
