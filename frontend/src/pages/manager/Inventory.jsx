import { useState } from "react";
import { useSearchParams } from "react-router-dom";
import { useFetch, Modal, Pager, date, useAction } from "../../components/ui.jsx";
import { useAuth, can } from "../../stores/auth.js";
import { post, put, del } from "../../services/api.js";
import { money } from "../../utils/format.js";

export default function Inventory() {
  const [sp] = useSearchParams();
  const [tab, setTab] = useState("stock");
  const user = useAuth((s) => s.user);
  return <>
    <h1>Inventory</h1>
    <div className="tabs">
      {[["stock", "Stock"], ["history", "Stock movements"], ...(can(user, "suppliers.view") || can(user, "suppliers.manage") ? [["suppliers", "Suppliers"]] : [])].map(([k, t]) =>
        <button key={k} type="button" aria-pressed={tab === k} onClick={() => setTab(k)}>{t}</button>)}
    </div>
    {tab === "stock" && <Stock lowDefault={sp.get("low") === "1"} />}
    {tab === "history" && <History />}
    {tab === "suppliers" && <Suppliers />}
  </>;
}

function Stock({ lowDefault }) {
  const user = useAuth((s) => s.user);
  const [page, setPage] = useState(1), [q, setQ] = useState(""), [low, setLow] = useState(lowDefault);
  const { data, meta, error, reload } = useFetch("/inventory", { page, per_page: 50, q, low: low || undefined });
  const { data: val } = useFetch(can(user, "reports.financial") ? "/inventory/valuation" : null);
  const [act, setAct] = useState(null);
  return <>
    {val && <div className="kpis">
      <div className="kpi"><small>Units in stock</small><b>{val.units}</b></div>
      <div className="kpi"><small>Stock value at cost</small><b>{money(val.cost_value)}</b></div>
      <div className="kpi"><small>Stock value at retail</small><b>{money(val.retail_value)}</b></div>
    </div>}
    <div className="toolbar">
      <input className="inp" placeholder="Search product or SKU" value={q} onChange={(e) => { setQ(e.target.value); setPage(1); }} />
      <label style={{ display: "flex", gap: 6, alignItems: "center" }}><input type="checkbox" checked={low} onChange={(e) => { setLow(e.target.checked); setPage(1); }} /> Low stock only</label>
    </div>
    {error && <p className="err">{error}</p>}
    <div className="tblwrap"><table className="tbl">
      <thead><tr><th>Product</th><th>SKU</th><th>Location</th><th className="num">On hand</th><th className="num">Alert at</th><th></th></tr></thead>
      <tbody>{data?.map((r) => (
        <tr key={r.id}><td>{r.name}<br /><span className="brandl">{r.brand}</span></td><td>{r.sku}</td><td>{r.location}</td>
          <td className="num">{r.low ? <b style={{ color: "var(--deal)" }}>{r.quantity}</b> : r.quantity}</td><td className="num">{r.low_stock_threshold}</td>
          <td style={{ whiteSpace: "nowrap" }}>
            {can(user, "inventory.receive") && <button className="linkbtn" type="button" onClick={() => setAct({ type: "receive", r })}>Receive</button>}{" · "}
            {can(user, "inventory.adjust") && <><button className="linkbtn" type="button" onClick={() => setAct({ type: "adjust", r })}>Adjust</button>{" · "}
              <button className="linkbtn" type="button" onClick={() => setAct({ type: "damage", r })}>Damaged</button></>}
            {can(user, "inventory.transfer") && <>{" · "}<button className="linkbtn" type="button" onClick={() => setAct({ type: "transfer", r })}>Transfer</button></>}
          </td></tr>))}</tbody>
    </table></div>
    <Pager meta={meta} page={page} setPage={setPage} />
    {act && <MoveForm {...act} onClose={() => setAct(null)} onDone={() => { setAct(null); reload(); }} />}
  </>;
}

const TITLES = { receive: "Receive new stock", adjust: "Adjust stock (count correction)", damage: "Record damaged products", transfer: "Transfer stock" };

function MoveForm({ type, r, onClose, onDone }) {
  const user = useAuth((s) => s.user);
  const { data: suppliers } = useFetch(type === "receive" && (can(user, "suppliers.view") || can(user, "suppliers.manage")) ? "/suppliers" : null, { active: true });
  const [f, setF] = useState({ quantity: "", unit_cost: "", supplier_id: "", note: "", to: "warehouse" });
  const [run, busy, error] = useAction();
  const set = (k) => (e) => setF({ ...f, [k]: e.target.value });
  const submit = (e) => {
    e.preventDefault();
    run(async () => {
      if (type === "transfer") await post("/inventory/transfer", { product_id: r.product_id, from: r.location, to: f.to, quantity: +f.quantity, note: f.note });
      else await post(`/inventory/${type}`, { product_id: r.product_id, location: r.location, quantity: +f.quantity, note: f.note,
        unit_cost: type === "receive" && f.unit_cost !== "" ? +f.unit_cost : undefined, supplier_id: f.supplier_id ? +f.supplier_id : undefined });
      onDone();
    });
  };
  return (
    <Modal title={TITLES[type]} onClose={onClose}>
      <p className="lead">{r.name} · {r.quantity} on hand at {r.location}</p>
      <form className="form" onSubmit={submit}>
        <label>{type === "adjust" ? "Change (+ to add, − to remove)" : "Quantity"}<input required type="number" min={type === "adjust" ? undefined : 1} value={f.quantity} onChange={set("quantity")} /></label>
        {type === "receive" && <div className="row2">
          <label>Unit cost ($, optional)<input type="number" step="0.01" min="0" value={f.unit_cost} onChange={set("unit_cost")} /></label>
          {suppliers && <label>Supplier<select value={f.supplier_id} onChange={set("supplier_id")}><option value="">—</option>{suppliers.map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}</select></label>}
        </div>}
        {type === "transfer" && <label>To location<input required value={f.to} onChange={set("to")} /></label>}
        <label>Note{type === "adjust" ? " (required)" : ""}<input required={type === "adjust"} value={f.note} onChange={set("note")} /></label>
        {error && <p className="err">{error}</p>}
        <button className="btn-y" type="submit" disabled={busy}>Save</button>
      </form>
    </Modal>
  );
}

function History() {
  const [page, setPage] = useState(1), [type, setType] = useState("");
  const { data, meta, error } = useFetch("/inventory/transactions", { page, type });
  return <>
    <div className="toolbar"><select className="inp" value={type} onChange={(e) => { setType(e.target.value); setPage(1); }}>
      <option value="">All movements</option>{["receive", "sale", "adjustment", "damage", "transfer_in", "transfer_out", "return", "cancel"].map((t) => <option key={t} value={t}>{t.replace("_", " ")}</option>)}</select></div>
    {error && <p className="err">{error}</p>}
    <div className="tblwrap"><table className="tbl">
      <thead><tr><th>When</th><th>Product</th><th>Type</th><th className="num">Change</th><th className="num">After</th><th>Reference / note</th></tr></thead>
      <tbody>{data?.map((t) => (
        <tr key={t.id}><td>{date(t.created_at)}</td><td>{t.product?.name}</td><td>{t.type.replace("_", " ")}</td>
          <td className="num" style={{ color: t.quantity_change < 0 ? "var(--deal)" : "#067d62", fontWeight: 600 }}>{t.quantity_change > 0 ? "+" : ""}{t.quantity_change}</td>
          <td className="num">{t.quantity_after}</td><td>{t.note}</td></tr>))}</tbody>
    </table></div>
    <Pager meta={meta} page={page} setPage={setPage} />
  </>;
}

function Suppliers() {
  const user = useAuth((s) => s.user);
  const { data, reload } = useFetch("/suppliers");
  const [edit, setEdit] = useState(null);
  const [run, busy, error] = useAction();
  const manage = can(user, "suppliers.manage");
  const save = (e) => { e.preventDefault(); run(async () => { edit.id ? await put(`/suppliers/${edit.id}`, edit) : await post("/suppliers", edit); setEdit(null); reload(); }); };
  return <>
    {manage && <div className="toolbar"><button className="btn-y btn-sm" type="button" onClick={() => setEdit({ name: "", contact_name: "", email: "", phone: "", address: "", notes: "" })}>Add supplier</button></div>}
    <div className="tblwrap"><table className="tbl"><thead><tr><th>Name</th><th>Contact</th><th>Email</th><th>Phone</th><th>Status</th><th></th></tr></thead>
      <tbody>{data?.map((s) => <tr key={s.id}><td>{s.name}</td><td>{s.contact_name}</td><td>{s.email}</td><td>{s.phone}</td><td>{s.is_active ? "Active" : "Inactive"}</td>
        <td>{manage && <><button className="linkbtn" type="button" onClick={() => setEdit(s)}>Edit</button>{s.is_active && <>{" · "}<button className="linkbtn" type="button" onClick={() => run(async () => { await del(`/suppliers/${s.id}`); reload(); })}>Deactivate</button></>}</>}</td></tr>)}
        {data?.length === 0 && <tr><td colSpan={6} className="lead">No suppliers yet.</td></tr>}</tbody></table></div>
    {edit && <Modal title={edit.id ? "Edit supplier" : "Add supplier"} onClose={() => setEdit(null)}>
      <form className="form" onSubmit={save}>
        {["name", "contact_name", "email", "phone", "address", "notes"].map((k) => <label key={k}>{k.replace("_", " ").replace(/^./, (c) => c.toUpperCase())}<input required={k === "name"} type={k === "email" ? "email" : "text"} value={edit[k] || ""} onChange={(e) => setEdit({ ...edit, [k]: e.target.value })} /></label>)}
        {error && <p className="err">{error}</p>}
        <button className="btn-y" type="submit" disabled={busy}>Save</button>
      </form>
    </Modal>}
  </>;
}
