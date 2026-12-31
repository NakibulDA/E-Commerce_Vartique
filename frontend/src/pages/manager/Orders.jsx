import { useState } from "react";
import { useFetch, Modal, Pager, Chip, date, useAction } from "../../components/ui.jsx";
import { useAuth, can } from "../../stores/auth.js";
import { get, post, patch } from "../../services/api.js";
import { money } from "../../utils/format.js";

export default function Orders() {
  const [page, setPage] = useState(1);
  const [f, setF] = useState({ q: "", status: "", fulfillment_method: "", channel: "" });
  const { data, meta, error, reload } = useFetch("/orders", { page, ...f });
  const [open, setOpen] = useState(null);
  const set = (k) => (e) => { setF({ ...f, [k]: e.target.value }); setPage(1); };
  return <>
    <h1>Orders</h1>
    <div className="toolbar">
      <input className="inp" placeholder="Order #, name, email, phone" value={f.q} onChange={set("q")} />
      <select className="inp" value={f.status} onChange={set("status")}><option value="">Any status</option>{["pending", "paid", "processing", "ready", "shipped", "delivered", "completed", "cancelled", "refunded"].map((s) => <option key={s}>{s}</option>)}</select>
      <select className="inp" value={f.fulfillment_method} onChange={set("fulfillment_method")}><option value="">Pickup & delivery</option><option value="pickup">Pickup</option><option value="delivery">Delivery</option></select>
      <select className="inp" value={f.channel} onChange={set("channel")}><option value="">All channels</option><option value="online">Online</option><option value="in_store">In store</option></select>
    </div>
    {error && <p className="err">{error}</p>}
    <div className="tblwrap"><table className="tbl">
      <thead><tr><th>Order</th><th>Placed</th><th>Customer</th><th>Channel</th><th>Fulfillment</th><th>Status</th><th>Payment</th><th className="num">Total</th></tr></thead>
      <tbody>{data?.map((o) => (
        <tr key={o.id} style={{ cursor: "pointer" }} onClick={() => setOpen(o.id)}>
          <td><button className="linkbtn" type="button">{o.order_number}</button></td><td>{date(o.placed_at)}</td><td>{o.contact_name}<br /><span className="brandl">{o.contact_phone}</span></td>
          <td>{o.channel === "in_store" ? "In store" : "Online"}</td><td>{o.fulfillment_method}</td><td><Chip s={o.status} /></td><td><Chip s={o.payment_status} /></td><td className="num">{money(o.grand_total)}</td>
        </tr>))}
        {data?.length === 0 && <tr><td colSpan={8} className="lead">No orders match.</td></tr>}</tbody>
    </table></div>
    <Pager meta={meta} page={page} setPage={setPage} />
    {open && <OrderDetail id={open} onClose={() => setOpen(null)} onChanged={reload} />}
  </>;
}

const NEXT = { pending: ["processing", "ready"], paid: ["processing", "ready", "shipped", "completed"], processing: ["ready", "shipped", "completed"], ready: ["completed", "shipped"], shipped: ["delivered"], delivered: ["completed"] };
const LABEL = { processing: "Start preparing", ready: "Mark ready for pickup", shipped: "Out for delivery", delivered: "Mark delivered", completed: "Complete order" };

export function OrderDetail({ id, onClose, onChanged }) {
  const user = useAuth((s) => s.user);
  const { data: o, error, reload } = useFetch(`/orders/${id}`);
  const [run, busy, err] = useAction();
  const [mode, setMode] = useState(null);
  const [form, setForm] = useState({ reason: "", amount: "", restock: true, method: "card", tracking: "" });
  const done = async (fn) => { const r = await run(fn); if (r !== undefined) { setMode(null); reload(); onChanged(); } };
  if (!o) return <Modal title="Order" onClose={onClose}>{error ? <p className="err">{error}</p> : <p className="lead">Loading…</p>}</Modal>;
  const refunded = (o.refunds || []).reduce((t, r) => t + r.amount, 0);
  const next = (NEXT[o.status] || []).filter((s) => !(s === "shipped" && o.fulfillment_method !== "delivery"));
  return (
    <Modal title={`Order ${o.order_number}`} onClose={onClose}>
      <p style={{ display: "flex", gap: 6, flexWrap: "wrap", margin: "0 0 10px" }}><Chip s={o.status} /><Chip s={o.payment_status} /><Chip s={o.fulfillment_status} /><span className="chip">{o.channel === "in_store" ? "In store" : "Online"} · {o.fulfillment_method}</span></p>
      <p className="note">Placed {date(o.placed_at)} · {o.contact_name} · {o.contact_phone} {o.contact_email && `· ${o.contact_email}`}</p>
      {o.fulfillment_method === "delivery" && <p className="note">Deliver to: {o.ship_line1} {o.ship_line2}, {o.ship_city}, {o.ship_state} {o.ship_postal_code}</p>}
      <table className="tbl"><tbody>
        {o.items.map((i) => <tr key={i.id}><td>{i.quantity} × {i.name}<br /><span className="brandl">{i.sku}{i.line_discount ? ` · promo −${money(i.line_discount)}` : ""}</span></td><td className="num">{money(i.line_total)}</td></tr>)}
        <tr><td>Subtotal{o.discount_total ? ` (promotions −${money(o.discount_total)})` : ""}</td><td className="num">{money(o.subtotal)}</td></tr>
        <tr><td>Sales tax ({(o.tax_rate * 100).toFixed(2)}%)</td><td className="num">{money(o.tax_total)}</td></tr>
        <tr><td><b>Total</b></td><td className="num"><b>{money(o.grand_total)}</b></td></tr>
        {refunded > 0 && <tr><td>Refunded</td><td className="num" style={{ color: "var(--deal)" }}>−{money(refunded)}</td></tr>}
        {o.cost_total > 0 && <tr><td>Cost / gross profit</td><td className="num">{money(o.cost_total)} / {money(o.subtotal - o.cost_total)}</td></tr>}
      </tbody></table>
      {o.payments?.length > 0 && <p className="note">Payments: {o.payments.map((p) => `${p.provider} ${p.method} ${money(p.amount)} (${p.status})`).join(", ")}</p>}
      {o.shipments?.map((s) => <p key={s.id} className="note">Delivery: {s.status.replace(/_/g, " ")} {s.tracking_number && `· ${s.carrier} ${s.tracking_number}`}</p>)}
      {o.notes && <p className="summary">{o.notes}</p>}
      {err && <p className="err">{err}</p>}
      <div style={{ display: "flex", gap: 8, flexWrap: "wrap", marginTop: 12 }}>
        {can(user, "orders.update") && next.map((s) => <button key={s} className="btn-y btn-sm" type="button" disabled={busy}
          onClick={() => s === "shipped" ? setMode("ship") : done(() => patch(`/orders/${o.id}/status`, { status: s }))}>{LABEL[s]}</button>)}
        {can(user, "orders.update") && o.payment_status !== "paid" && !["cancelled", "refunded"].includes(o.status) && <button className="btn-o btn-sm" type="button" onClick={() => setMode("paid")}>Record payment</button>}
        {can(user, "orders.cancel") && ["pending", "paid", "processing", "ready"].includes(o.status) && <button className="btn ghost btn-sm" type="button" onClick={() => setMode("cancel")}>Cancel order</button>}
        {can(user, "orders.refund") && ["paid", "partially_refunded"].includes(o.payment_status) && <button className="btn ghost btn-sm" type="button" onClick={() => setMode("refund")}>Refund / return</button>}
      </div>
      {mode === "paid" && <form className="form" style={{ marginTop: 12 }} onSubmit={(e) => { e.preventDefault(); done(() => post(`/orders/${o.id}/mark-paid`, { method: form.method })); }}>
        <label>Paid in store by<select value={form.method} onChange={(e) => setForm({ ...form, method: e.target.value })}><option value="card">Card</option><option value="cash">Cash</option></select></label>
        <button className="btn-y btn-sm" type="submit" disabled={busy}>Confirm {money(o.grand_total)} received</button></form>}
      {mode === "ship" && <form className="form" style={{ marginTop: 12 }} onSubmit={(e) => { e.preventDefault(); done(() => patch(`/orders/${o.id}/status`, { status: "shipped", carrier: "Vartique delivery", tracking_number: form.tracking })); }}>
        <label>Driver / tracking note (optional)<input value={form.tracking} onChange={(e) => setForm({ ...form, tracking: e.target.value })} /></label>
        <button className="btn-y btn-sm" type="submit" disabled={busy}>Send out for delivery</button></form>}
      {mode === "cancel" && <form className="form" style={{ marginTop: 12 }} onSubmit={(e) => { e.preventDefault(); done(() => post(`/orders/${o.id}/cancel`, { reason: form.reason })); }}>
        <label>Reason<input required value={form.reason} onChange={(e) => setForm({ ...form, reason: e.target.value })} /></label>
        <p className="note">Items go back into stock.{o.payment_status === "paid" ? " The customer is refunded in full." : ""}</p>
        <button className="btn-y btn-sm" type="submit" disabled={busy}>Cancel order</button></form>}
      {mode === "refund" && <form className="form" style={{ marginTop: 12 }} onSubmit={(e) => { e.preventDefault(); done(() => post(`/orders/${o.id}/refund`, { reason: form.reason, amount: form.amount ? +form.amount : undefined, restock: form.restock })); }}>
        <label>Reason<input required value={form.reason} onChange={(e) => setForm({ ...form, reason: e.target.value })} /></label>
        <label>Amount (leave empty for the full remaining {money(o.grand_total - refunded)})<input type="number" step="0.01" min="0.01" value={form.amount} onChange={(e) => setForm({ ...form, amount: e.target.value })} /></label>
        <label className="chk"><input type="checkbox" checked={form.restock} onChange={(e) => setForm({ ...form, restock: e.target.checked })} /> Items were returned, put them back in stock</label>
        <button className="btn-y btn-sm" type="submit" disabled={busy}>Issue refund</button></form>}
    </Modal>
  );
}

export async function fetchOrder(id) { return (await get(`/orders/${id}`)).data; }
