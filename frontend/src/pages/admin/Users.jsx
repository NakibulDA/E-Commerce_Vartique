import { useState } from "react";
import { useFetch, Modal, Pager, Chip, date, useAction } from "../../components/ui.jsx";
import { post, put, patch } from "../../services/api.js";
import { useAuth } from "../../stores/auth.js";

export default function Users() {
  const me = useAuth((s) => s.user);
  const [page, setPage] = useState(1), [q, setQ] = useState(""), [role, setRole] = useState("");
  const { data, meta, error, reload } = useFetch("/users", { page, q, role });
  const [edit, setEdit] = useState(null), [reset, setReset] = useState(null);
  const [run, busy, err] = useAction();
  return <>
    <div className="rowhead"><h1>Users</h1><button className="btn-y" type="button" onClick={() => setEdit({ role: "MANAGER" })}>Add user</button></div>
    <div className="toolbar">
      <input className="inp" placeholder="Search name or email" value={q} onChange={(e) => { setQ(e.target.value); setPage(1); }} />
      <select className="inp" value={role} onChange={(e) => { setRole(e.target.value); setPage(1); }}><option value="">All roles</option><option>ADMIN</option><option>MANAGER</option><option>CUSTOMER</option></select>
    </div>
    {(error || err) && <p className="err">{error || err}</p>}
    <div className="tblwrap"><table className="tbl">
      <thead><tr><th>Name</th><th>Email</th><th>Role</th><th>Status</th><th>Last sign-in</th><th></th></tr></thead>
      <tbody>{data?.map((u) => <tr key={u.id}><td>{u.first_name} {u.last_name}</td><td>{u.email}</td><td>{u.role?.name}</td><td><Chip s={u.is_active ? "active" : "inactive"} /></td><td>{date(u.last_login_at)}</td>
        <td style={{ whiteSpace: "nowrap" }}><button className="linkbtn" type="button" onClick={() => setEdit({ ...u, role: u.role?.name })}>Edit</button>{" · "}
          <button className="linkbtn" type="button" onClick={() => setReset(u)}>Reset password</button>
          {u.id !== me.id && <>{" · "}<button className="linkbtn" type="button" disabled={busy} onClick={() => run(async () => { await patch(`/users/${u.id}/status`, { is_active: !u.is_active }); reload(); })}>{u.is_active ? "Deactivate" : "Activate"}</button></>}</td></tr>)}</tbody>
    </table></div>
    <Pager meta={meta} page={page} setPage={setPage} />
    {edit && <UserForm u={edit} self={edit.id === me.id} onClose={() => setEdit(null)} onSaved={() => { setEdit(null); reload(); }} />}
    {reset && <ResetForm u={reset} onClose={() => setReset(null)} />}
  </>;
}

function UserForm({ u, self, onClose, onSaved }) {
  const [f, setF] = useState({ first_name: u.first_name || "", last_name: u.last_name || "", email: u.email || "", phone: u.phone || "", role: u.role || "MANAGER", password: "" });
  const [run, busy, error] = useAction();
  const set = (k) => (e) => setF({ ...f, [k]: e.target.value });
  const save = (e) => { e.preventDefault(); run(async () => { if (u.id) { const { password, ...rest } = f; await put(`/users/${u.id}`, self ? { ...rest, role: undefined } : rest); } else await post("/users", f); onSaved(); }); };
  return <Modal title={u.id ? "Edit user" : "Add user"} onClose={onClose}>
    <form className="form" onSubmit={save}>
      <div className="row2"><label>First name<input required value={f.first_name} onChange={set("first_name")} /></label><label>Last name<input value={f.last_name} onChange={set("last_name")} /></label></div>
      <label>Email<input required type="email" value={f.email} onChange={set("email")} /></label>
      <label>Phone<input value={f.phone} onChange={set("phone")} /></label>
      <label>Role<select value={f.role} disabled={self} onChange={set("role")}><option value="MANAGER">Manager</option><option value="ADMIN">Admin</option><option value="CUSTOMER">Customer</option></select></label>
      {!u.id && <label>Temporary password (min 8)<input required minLength={8} type="password" autoComplete="new-password" value={f.password} onChange={set("password")} /></label>}
      {error && <p className="err">{error}</p>}
      <button className="btn-y" type="submit" disabled={busy}>Save</button>
    </form>
  </Modal>;
}

function ResetForm({ u, onClose }) {
  const [pw, setPw] = useState(""), [done, setDone] = useState(false);
  const [run, busy, error] = useAction();
  return <Modal title={`Reset password for ${u.email}`} onClose={onClose}>
    <form className="form" onSubmit={(e) => { e.preventDefault(); run(async () => { await post(`/users/${u.id}/reset-password`, { new_password: pw }); setDone(true); }); }}>
      <label>New password (min 8)<input required minLength={8} type="password" autoComplete="new-password" value={pw} onChange={(e) => setPw(e.target.value)} /></label>
      <p className="note">The user is signed out everywhere and must use the new password.</p>
      {error && <p className="err">{error}</p>}{done && <p className="ok">Password reset.</p>}
      <button className="btn-y" type="submit" disabled={busy || done}>Reset password</button>
    </form>
  </Modal>;
}
