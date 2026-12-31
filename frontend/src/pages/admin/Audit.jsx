import { useState } from "react";
import { useFetch, Pager, date } from "../../components/ui.jsx";

export default function Audit() {
  const [page, setPage] = useState(1), [action, setAction] = useState("");
  const { data, meta, error } = useFetch("/audit-logs", { page, action });
  return <>
    <h1>Audit log</h1>
    <p className="lead">Sensitive actions by staff: sign-ins, price changes, refunds, stock adjustments, user and settings changes.</p>
    <div className="toolbar"><select className="inp" value={action} onChange={(e) => { setAction(e.target.value); setPage(1); }}>
      <option value="">All actions</option>{["auth", "user", "role", "product", "inventory", "order", "sale", "settings", "tax_rate", "expense", "report"].map((a) => <option key={a} value={a}>{a}</option>)}</select></div>
    {error && <p className="err">{error}</p>}
    <div className="tblwrap"><table className="tbl"><thead><tr><th>When</th><th>Who</th><th>Action</th><th>Record</th><th>Details</th><th>IP</th></tr></thead>
      <tbody>{data?.map((l) => <tr key={l.id}><td style={{ whiteSpace: "nowrap" }}>{date(l.created_at)}</td><td>{l.user ? l.user.email : "system"}</td><td>{l.action}</td><td>{l.entity}{l.entity_id ? ` #${l.entity_id}` : ""}</td>
        <td><code style={{ fontSize: 12, wordBreak: "break-all" }}>{JSON.stringify(l.details).slice(0, 160)}</code></td><td>{l.ip}</td></tr>)}</tbody></table></div>
    <Pager meta={meta} page={page} setPage={setPage} />
  </>;
}
