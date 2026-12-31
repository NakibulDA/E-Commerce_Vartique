import { useState } from "react";
import { useFetch, Modal, Pager, Chip, date, useAction } from "../../components/ui.jsx";
import { post, put } from "../../services/api.js";
import { money } from "../../utils/format.js";
import { OrderDetail } from "./Orders.jsx";

export default function Customers() {
  const [page, setPage] = useState(1), [q, setQ] = useState("");
  const { data, meta, error } = useFetch("/customers", { page, q });
  const [open, setOpen] = useState(null);
  return <>
    <h1>Customers</h1>
    <div className="toolbar"><input className="inp" placeholder="Search name, email or phone" value={q} onChange={(e) => { setQ(e.target.value); setPage(1); }} /></div>
    {error && <p className="err">{error}</p>}
    <div className="tblwrap"><table className="tbl">
      <thead><tr><th>Customer</th><th>Email</th><th>Phone</th><th>Account</th><th className="num">Orders</th><th className="num">Spent</th><th>Last order</th></tr></thead>
      <tbody>{data?.map((c) => <tr key={c.id} style={{ cursor: "pointer" }} onClick={() => setOpen(c.id)}>
        <td><button className="linkbtn" type="button">{`${c.first_name} ${c.last_name}`.trim() || "Guest"}</button></td><td>{c.email}</td><td>{c.phone}</td>
        <td>{c.user_id ? "Registered" : "Guest"}</td><td className="num">{c.orders_count}</td><td className="num">{money(c.total_spent)}</td><td>{date(c.last_order_at)}</td></tr>)}</tbody>
    </table></div>
    <Pager meta={meta} page={page} setPage={setPage} />
    {open && <CustomerDetail id={open} onClose={() => setOpen(null)} />}
  </>;
}

function CustomerDetail({ id, onClose }) {
  const { data } = useFetch(`/customers/${id}`);
  const [order, setOrder] = useState(null);
  const [notes, setNotes] = useState(null);
  const [run, busy, error] = useAction();
  if (!data) return <Modal title="Customer" onClose={onClose}><p className="lead">Loading…</p></Modal>;
  const c = data.customer;
  return (
    <Modal title={`${c.first_name} ${c.last_name}`.trim() || "Customer"} onClose={onClose}>
      <p className="note">{c.email} · {c.phone} · customer since {date(c.created_at)}</p>
      {c.addresses?.map((a) => <p key={a.id} className="note">{a.label}: {a.line1} {a.line2}, {a.city}, {a.state} {a.postal_code}</p>)}
      <label className="fld">Staff notes<textarea value={notes ?? c.notes} onChange={(e) => setNotes(e.target.value)} /></label>
      {notes !== null && <button className="btn-y btn-sm" type="button" disabled={busy} onClick={() => run(async () => { await put(`/customers/${id}/notes`, { notes }); setNotes(null); c.notes = notes; })}>Save notes</button>}
      {error && <p className="err">{error}</p>}
      <h3 style={{ fontSize: 16, margin: "14px 0 6px" }}>Purchase history</h3>
      <table className="tbl"><tbody>{data.orders.map((o) => <tr key={o.id}><td><button className="linkbtn" type="button" onClick={() => setOrder(o.id)}>{o.order_number}</button><br /><span className="brandl">{date(o.placed_at)}</span></td>
        <td>{o.items.map((i) => `${i.quantity}× ${i.name}`).join(", ")}</td><td><Chip s={o.status} /></td><td className="num">{money(o.grand_total)}</td></tr>)}
        {!data.orders.length && <tr><td className="lead">No orders yet.</td></tr>}</tbody></table>
      {data.tickets.length > 0 && <><h3 style={{ fontSize: 16, margin: "14px 0 6px" }}>Support</h3>{data.tickets.map((t) => <p key={t.id} className="note"><Chip s={t.status} /> {t.subject}</p>)}</>}
      {order && <OrderDetail id={order} onClose={() => setOrder(null)} onChanged={() => {}} />}
    </Modal>
  );
}

export function Support() {
  const [status, setStatus] = useState("open"), [page, setPage] = useState(1);
  const { data, meta, reload } = useFetch("/support", { status, page });
  const [open, setOpen] = useState(null), [reply, setReply] = useState("");
  const [run, busy, error] = useAction();
  return <>
    <h1>Customer support</h1>
    <div className="tabs">{[["open", "Open"], ["answered", "Answered"], ["closed", "Closed"], ["", "All"]].map(([k, t]) => <button key={k} type="button" aria-pressed={status === k} onClick={() => { setStatus(k); setPage(1); }}>{t}</button>)}</div>
    <div className="tblwrap"><table className="tbl"><thead><tr><th>Received</th><th>Customer</th><th>Subject</th><th>Status</th></tr></thead>
      <tbody>{data?.map((t) => <tr key={t.id} style={{ cursor: "pointer" }} onClick={() => { setOpen(t); setReply(t.reply); }}><td>{date(t.created_at)}</td>
        <td>{t.customer ? `${t.customer.first_name} ${t.customer.last_name}` : ""}</td><td><button className="linkbtn" type="button">{t.subject}</button></td><td><Chip s={t.status} /></td></tr>)}
        {data?.length === 0 && <tr><td colSpan={4} className="lead">Nothing here.</td></tr>}</tbody></table></div>
    <Pager meta={meta} page={page} setPage={setPage} />
    {open && <Modal title={open.subject} onClose={() => setOpen(null)}>
      <p className="note">{open.customer?.email} {open.customer?.phone} {open.order_id ? `· order #${open.order_id}` : ""}</p>
      <div className="summary">{open.message}</div>
      <form className="form" style={{ marginTop: 10 }} onSubmit={(e) => { e.preventDefault(); run(async () => { await post(`/support/${open.id}/reply`, { reply, status: "answered" }); setOpen(null); reload(); }); }}>
        <label>Reply<textarea required value={reply} onChange={(e) => setReply(e.target.value)} /></label>
        {error && <p className="err">{error}</p>}
        <div style={{ display: "flex", gap: 8 }}><button className="btn-y btn-sm" type="submit" disabled={busy}>Send reply</button>
          <button className="btn ghost btn-sm" type="button" onClick={() => run(async () => { await post(`/support/${open.id}/reply`, { reply: reply || "Closed", status: "closed" }); setOpen(null); reload(); })}>Close ticket</button></div>
      </form>
    </Modal>}
  </>;
}
