import { useEffect, useState } from "react";
import { useFetch, useAction } from "../../components/ui.jsx";
import { put } from "../../services/api.js";

const NEVER = ["users.manage", "roles.manage", "settings.manage", "audit.view"];

export default function Roles() {
  const { data: roles, reload } = useFetch("/roles");
  const { data: perms } = useFetch("/roles/permissions");
  const mgr = roles?.find((r) => r.name === "MANAGER");
  const [sel, setSel] = useState([]);
  const [run, busy, error] = useAction();
  const [saved, setSaved] = useState(false);
  useEffect(() => { if (mgr) setSel(mgr.permissions.map((p) => p.code)); }, [mgr]);
  if (!roles || !perms) return <p className="lead">Loading…</p>;
  const toggle = (c) => { setSaved(false); setSel(sel.includes(c) ? sel.filter((x) => x !== c) : [...sel, c]); };
  return <>
    <h1>Manager permissions</h1>
    <p className="lead">Choose what store managers can do. Admins always have full access. User management, permissions, system settings and audit logs stay admin-only.</p>
    <section className="panelx" style={{ marginTop: 0 }}>
      <div className="perm">{perms.map((p) => {
        const locked = NEVER.includes(p.code);
        return <label key={p.code} className="chk" style={{ display: "flex", gap: 8, padding: "6px 0", opacity: locked ? 0.5 : 1 }}>
          <input type="checkbox" disabled={locked} checked={!locked && sel.includes(p.code)} onChange={() => toggle(p.code)} />
          <span><b style={{ fontSize: 13 }}>{p.description}</b><br /><span className="brandl">{p.code}{locked ? " · admin only" : ""}</span></span></label>;
      })}</div>
      {error && <p className="err">{error}</p>}{saved && <p className="ok">Saved. Managers get the new permissions on their next request.</p>}
      <button className="btn-y" type="button" disabled={busy} style={{ marginTop: 12 }} onClick={() => run(async () => { await put(`/roles/${mgr.id}/permissions`, { permissions: sel }); setSaved(true); reload(); })}>Save permissions</button>
    </section>
  </>;
}
