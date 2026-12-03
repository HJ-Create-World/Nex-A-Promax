import { useEffect, useState } from "react";
import { useI18n } from "../i18n";
import { PageHeader } from "./PageHeader";
import * as App from "../../wailsjs/go/main/App";
import { provider } from "../../wailsjs/go/models";

export function ProvidersPanel(props: {
  providers: provider.ProviderConfig[];
  hasKey: Record<string, boolean>;
  defaultId: string;
  onKeySaved: (id: string) => void;
}) {
  const { t } = useI18n();
  const [draft, setDraft] = useState<Record<string, string>>({});
  const [msg, setMsg] = useState("");
  const [workDir, setWorkDir] = useState("");
  const [wdDraft, setWdDraft] = useState("");
  const [recent, setRecent] = useState<string[]>([]);
  const [tree, setTree] = useState<string[]>([]);

  async function openTree(d: string) {
    try {
      const items = await (App.ListWorkspaceDirsForTab as unknown as (dir: string) => Promise<string[]>)(d);
      setTree(items || []);
    } catch { setTree([]); }
  }

  useEffect(() => {
    // 同步守卫：绑定不存在时 wailsjs 占位函数会同步抛错（.catch 拦不住），异常逃出 effect 会清空整树
    try {
      (App.GetWorkDirForTab as unknown as () => Promise<string>)().then(setWorkDir).catch(() => {});
      (App.ListRecentWorkspacesForTab as unknown as () => Promise<string[]>)().then(setRecent).catch(() => {});
    } catch { /* bindings unavailable */ }
  }, []);

  async function saveWorkDir() {
    if (!wdDraft.trim()) return;
    try {
      await (App.SetWorkDirForTab as unknown as (d: string) => Promise<void>)(wdDraft.trim());
      setWorkDir(wdDraft.trim());
      (App.ListRecentWorkspacesForTab as unknown as () => Promise<string[]>)().then(setRecent).catch(() => {});
      void openTree(wdDraft.trim());
      setMsg(t("prov.workdirUpdated"));
    } catch (e) { setMsg(String(e)); }
  }
  const [cd, setCd] = useState({ id: "", name: "", baseUrl: "", model: "", wire: "openai-compat" });

  async function addCustom() {
    try {
      await (App.UpsertProviderForTab as unknown as (c: unknown) => Promise<void>)({
        id: cd.id.trim(), name: cd.name.trim(), wire: cd.wire,
        baseUrl: cd.baseUrl.trim(), model: cd.model.trim(),
      });
      setMsg(t("prov.added") + cd.id);
      setCd({ id: "", name: "", baseUrl: "", model: "", wire: "openai-compat" });
      props.onKeySaved(cd.id); // 触发父层刷新
    } catch (e) { setMsg(String(e)); }
  }

  async function removeCustom(id: string) {
    try {
      await (App.DeleteProviderForTab as unknown as (id: string) => Promise<void>)(id);
      setMsg(t("prov.deleted") + id);
      props.onKeySaved(id);
    } catch (e) { setMsg(String(e)); }
  }

  async function saveKey(id: string) {
    const k = draft[id]; if (!k) return;
    try {
      await App.SetProviderKeyForTab(id, k);
      setDraft((d) => ({ ...d, [id]: "" }));
      setMsg(t("prov.keySaved"));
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
      <PageHeader icon="plug" title={t("prov.title")} />
      <div className="workdir">
        <span className="dim">{t("prov.workdir")}{workDir || t("prov.workdirHome")}</span>
        <div className="provrow">
          <input placeholder={t("prov.newWorkdir")} value={wdDraft} onChange={(e) => setWdDraft(e.target.value)} />
          <button onClick={() => void saveWorkDir()}>{t("prov.set")}</button>
        </div>
        {recent.length > 0 && (
          <div className="recentws">
            {recent.map((w) => (
              <button key={w} className="wschip" title={w}
                onClick={() => { setWdDraft(w); void saveWorkDir(); }}>
                {w.split(/[\\/]/).pop()}
              </button>
            ))}
          </div>
        )}
        {tree.length > 0 && (
          <div className="wstree">
            {tree.slice(0, 24).map((n) => <div key={n} className={n.endsWith("/") ? "wsdir" : "wsfile"}>{n}</div>)}
          </div>
        )}
      </div>
      <p className="hint">{t("prov.keysHint")}</p>
      {props.providers.map((p) => (
        <div key={p.id} className="prov">
          <div className="provhead">
            <b>{p.name}</b>
            <span className="tag">{p.model}</span>
            {props.defaultId === p.id && <span className="tag def">{t("prov.default")}</span>}
            {props.hasKey[p.id] && <span className="tag ok">{t("prov.keySet")}</span>}
          </div>
          <div className="provrow">
            <input
              type="password"
              placeholder={t("prov.apiKey")}
              value={draft[p.id] ?? ""}
              onChange={(e) => setDraft((d) => ({ ...d, [p.id]: e.target.value }))}
            />
            <button onClick={() => void saveKey(p.id)}>{t("prov.save")}</button>
            <button onClick={() => void makeDefault(p.id)}>{t("prov.setIdDefault")}</button>
            {["deepseek","deepseek-reasoner","glm","kimi","anthropic"].indexOf(p.id) < 0 && (
              <button className="danger" onClick={() => void removeCustom(p.id)}>{t("prov.delete")}</button>
            )}
          </div>
        </div>
      ))}
      <h4>{t("prov.addCustom")}</h4>
      <div className="provrow">
        <input placeholder={t("prov.idPh")} value={cd.id} onChange={(e) => setCd({ ...cd, id: e.target.value })} />
        <input placeholder={t("prov.namePh")} value={cd.name} onChange={(e) => setCd({ ...cd, name: e.target.value })} />
        <select value={cd.wire} onChange={(e) => setCd({ ...cd, wire: e.target.value })}>
          <option value="openai-compat">openai-compat</option>
        </select>
      </div>
      <div className="provrow">
        <input placeholder={t("prov.baseUrlPh")} value={cd.baseUrl} onChange={(e) => setCd({ ...cd, baseUrl: e.target.value })} />
        <input placeholder={t("prov.modelPh")} value={cd.model} onChange={(e) => setCd({ ...cd, model: e.target.value })} />
        <button onClick={() => void addCustom()}>{t("prov.add")}</button>
      </div>
      {msg && <p className="hint">{msg}</p>}
    </div>
  );
}
