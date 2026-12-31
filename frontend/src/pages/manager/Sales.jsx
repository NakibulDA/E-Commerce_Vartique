import { useState } from "react";
import { useFetch, Pager, date, useAction } from "../../components/ui.jsx";
import { useAuth, can } from "../../stores/auth.js";
import { post } from "../../services/api.js";
import { money } from "../../utils/format.js";
import { cartTotals } from "../../utils/pricing.js";
import { useShop } from "../../stores/shop.js";

export default function Sales() {
  const user = useAuth((s) => s.user);
  const [tab, setTab] = useState(can(user, "sales.record") ? "record" : "today");
  return <>
    <h1>Sales</h1>
    <div className="tabs">{[...(can(user, "sales.record") ? [["record", "Record a sale"]] : []), ["today", "Today"], ["list", "All sales"]].map(([k, t]) =>
      <button key={k} type="button" aria-pressed={tab === k} onClick={() => setTab(k)}>{t}</button>)}</div>
    {tab === "record" && <Record />}
    {tab === "today" && <Today />}
    {tab === "list" && <List />}
  </>;
}

/** Point-of-sale screen for in-store sales; prices are re-checked by the API. */
function Record() {
  const { products, byId } = useShop();
  const [q, setQ] = useState("");
  const [cart, setCart] = useState({});
  const [cust, setCust] = useState({ customer_name: "", customer_phone: "", customer_email: "" });
  const [method, setMethod] = useState("card");
  const [done, setDone] = useState(null);
  const [run, busy, error] = useAction();
  const hits = q.trim().length < 2 ? [] : products.filter((p) => !p.valMain && (p.name + " " + p.sku).toLowerCase().includes(q.toLowerCase())).slice(0, 12);
  const T = cartTotals(cart, byId);
  const ids = Object.keys(cart);
  const add = (id) => setCart({ ...cart, [id]: (cart[id] || 0) + 1 });
  const qty = (id, n) => { const c = { ...cart }; if (n > 0) c[id] = n; else delete c[id]; setCart(c); };
  const submit = () => run(async () => {
    const r = await post("/sales", { items: ids.map((id) => ({ product_id: +id, quantity: cart[id] })), payment_method: method, ...cust }, { headers: { "Idempotency-Key": "pos-" + Date.now() + "-" + Math.random().toString(36).slice(2, 8) } });
    setDone(r.data); setCart({}); setCust({ customer_name: "", customer_phone: "", customer_email: "" });
    useShop.getState().loadProducts();
  });
  return (
    <div className="pos">
      <section className="panelx" style={{ marginTop: 0 }}>
        <input className="inp" style={{ width: "100%" }} autoFocus placeholder="Scan barcode or search product / SKU" value={q} onChange={(e) => setQ(e.target.value)} />
        <table className="tbl" style={{ marginTop: 10 }}><tbody>{hits.map((p) => (
          <tr key={p.id}><td>{p.name}<br /><span className="brandl">{p.sku}{p.stock != null ? ` · ${p.stock} in stock` : ""}</span></td><td className="num">{money(p.price)}</td>
            <td className="num"><button className="btn-y btn-sm" type="button" disabled={p.stock === 0} onClick={() => add(p.id)}>Add</button></td></tr>))}</tbody></table>
        {q.trim().length >= 2 && !hits.length && <p className="lead">No products found.</p>}
      </section>
      <section className="panelx" style={{ marginTop: 0 }}>
        <h2>Current sale</h2>
        {ids.length ? ids.map((id) => (
          <div className="line" key={id}><span>{byId[id]?.name}</span><span className="price">{money(byId[id].price * cart[id])}</span>
            <div className="qty"><button type="button" onClick={() => qty(id, cart[id] - 1)}>−</button><span>{cart[id]}</span><button type="button" onClick={() => qty(id, cart[id] + 1)}>+</button></div></div>))
          : <p className="empty">Add products to start a sale.</p>}
        {T.freeN > 0 && <p className="note" style={{ color: "#067d62", fontWeight: 600 }}>Buy 5, Get 1 Free: −{money(T.magDisc)}</p>}
        {T.valDisc > 0 && <p className="note" style={{ color: "#b12704", fontWeight: 600 }}>Value perfume deal: −{money(T.valDisc)}</p>}
        <div className="checkout" style={{ padding: "12px 0 0", border: 0 }}>
          <div className="total" style={{ fontSize: 15, fontWeight: 500 }}><span>Subtotal</span><span>{money(T.subtotal)}</span></div>
          <div className="total" style={{ fontSize: 15, fontWeight: 500 }}><span>Sales tax (6%)</span><span>{money(T.tax)}</span></div>
          <div className="total"><span>Total</span><span>{money(T.grand)}</span></div>
          <div className="opts">{["card", "cash"].map((m) => <label key={m}><input type="radio" name="pm" checked={method === m} onChange={() => setMethod(m)} /> {m === "card" ? "Card" : "Cash"}</label>)}</div>
          <label>Customer name (optional)<input value={cust.customer_name} onChange={(e) => setCust({ ...cust, customer_name: e.target.value })} /></label>
          <label>Customer phone (optional)<input value={cust.customer_phone} onChange={(e) => setCust({ ...cust, customer_phone: e.target.value })} /></label>
          {error && <p className="err">{error}</p>}
          <button className="btn" type="button" disabled={!ids.length || busy} onClick={submit}>{busy ? "Saving…" : `Complete sale · ${money(T.grand)}`}</button>
          {done && <p className="ok">Sale {done.order_number} recorded: {money(done.grand_total)}. Stock updated.</p>}
        </div>
      </section>
    </div>
  );
}

function Today() {
  const { data: d } = useFetch("/sales/daily");
  const { data: list } = useFetch("/sales", { from: d?.date, to: d?.date, per_page: 100 });
  if (!d) return <p className="lead">Loading…</p>;
  return <>
    <div className="kpis">
      <div className="kpi"><small>Sales today (before tax)</small><b>{money(d.revenue)}</b><span>{d.orders} sales</span></div>
      <div className="kpi"><small>In store / online</small><b>{money(d.in_store)}</b><span>online {money(d.online)}</span></div>
      <div className="kpi"><small>Tax collected</small><b>{money(d.tax)}</b></div>
      <div className="kpi"><small>Target {money(d.target)}</small><b>{Math.round(d.progress_percent)}%</b><div className="meter"><i style={{ width: Math.min(100, d.progress_percent) + "%" }} /></div></div>
      {d.gross_profit ? <div className="kpi"><small>Gross profit</small><b>{money(d.gross_profit)}</b></div> : null}
    </div>
    <SalesTable rows={list} />
  </>;
}

function List() {
  const [page, setPage] = useState(1), [f, setF] = useState({ from: "", to: "", channel: "" });
  const { data, meta } = useFetch("/sales", { page, ...f });
  return <>
    <div className="toolbar">
      <label className="fld">From<input className="inp" type="date" value={f.from} onChange={(e) => setF({ ...f, from: e.target.value })} /></label>
      <label className="fld">To<input className="inp" type="date" value={f.to} onChange={(e) => setF({ ...f, to: e.target.value })} /></label>
      <select className="inp" value={f.channel} onChange={(e) => setF({ ...f, channel: e.target.value })}><option value="">All channels</option><option value="online">Online</option><option value="in_store">In store</option></select>
    </div>
    <SalesTable rows={data} /><Pager meta={meta} page={page} setPage={setPage} />
  </>;
}

function SalesTable({ rows }) {
  return <div className="tblwrap"><table className="tbl">
    <thead><tr><th>When</th><th>Order</th><th>Channel</th><th className="num">Subtotal</th><th className="num">Tax</th><th className="num">Total</th><th className="num">Profit</th></tr></thead>
    <tbody>{rows?.map((s) => <tr key={s.id}><td>{date(s.sold_at)}</td><td>{s.order?.order_number}</td><td>{s.channel === "in_store" ? "In store" : "Online"}</td>
      <td className="num">{money(s.subtotal)}</td><td className="num">{money(s.tax_total)}</td><td className="num">{money(s.grand_total)}</td><td className="num">{s.gross_profit ? money(s.gross_profit) : "—"}</td></tr>)}
      {rows?.length === 0 && <tr><td colSpan={7} className="lead">No sales yet.</td></tr>}</tbody>
  </table></div>;
}
