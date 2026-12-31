import { useState } from "react";
import { useFetch, Bars, day, useAction } from "../../components/ui.jsx";
import { useAuth, can } from "../../stores/auth.js";
import { api, post, del } from "../../services/api.js";
import { money } from "../../utils/format.js";

const iso = (d) => d.toISOString().slice(0, 10);
const PRESETS = { "7d": 6, "30d": 29, "90d": 89, "365d": 364 };

export default function Reports() {
  const user = useAuth((s) => s.user);
  const fin = can(user, "reports.financial");
  const [range, setRange] = useState({ from: iso(new Date(Date.now() - 29 * 864e5)), to: iso(new Date()) });
  const [group, setGroup] = useState("day");
  const [tab, setTab] = useState("sales");
  const P = { ...range, group };
  const preset = (k) => setRange({ from: iso(new Date(Date.now() - PRESETS[k] * 864e5)), to: iso(new Date()) });
  return <>
    <h1>Reports</h1>
    <div className="toolbar">
      <label className="fld">From<input className="inp" type="date" value={range.from} onChange={(e) => setRange({ ...range, from: e.target.value })} /></label>
      <label className="fld">To<input className="inp" type="date" value={range.to} onChange={(e) => setRange({ ...range, to: e.target.value })} /></label>
      <label className="fld">Group by<select className="inp" value={group} onChange={(e) => setGroup(e.target.value)}><option value="day">Day</option><option value="week">Week</option><option value="month">Month</option><option value="year">Year</option></select></label>
      {Object.keys(PRESETS).map((k) => <button key={k} className="btn ghost btn-sm" type="button" onClick={() => preset(k)}>Last {k.replace("d", " days").replace("365 days", "year")}</button>)}
    </div>
    <div className="tabs">{[["sales", "Sales"], ["products", "Products"], ...(fin ? [["financial", "Profit & expenses"], ["tax", "Sales tax"]] : [])].map(([k, t]) =>
      <button key={k} type="button" aria-pressed={tab === k} onClick={() => setTab(k)}>{t}</button>)}</div>
    {tab === "sales" && <SalesReport P={P} fin={fin} />}
    {tab === "products" && <ProductReport P={P} fin={fin} />}
    {tab === "financial" && <Financial P={P} />}
    {tab === "tax" && <Tax P={P} />}
  </>;
}

function Export({ type, P }) {
  const [run, busy, error] = useAction();
  const dl = (format) => run(async () => {
    const r = await api.get("/reports/export", { params: { ...P, type, format }, responseType: "blob" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(r.data);
    a.download = `vartique-${type}-${P.from}-to-${P.to}.${format}`;
    a.click(); URL.revokeObjectURL(a.href);
  });
  return <span style={{ display: "inline-flex", gap: 6, alignItems: "center" }}>
    <button className="btn ghost btn-sm" type="button" disabled={busy} onClick={() => dl("csv")}>Export CSV</button>
    <button className="btn ghost btn-sm" type="button" disabled={busy} onClick={() => dl("xlsx")}>Export Excel</button>{error && <span className="err">{error}</span>}</span>;
}

function SalesReport({ P, fin }) {
  const { data } = useFetch("/reports/sales", P);
  const { data: cats } = useFetch("/reports/categories", P);
  if (!data) return <p className="lead">Loading…</p>;
  const t = data.totals;
  return <>
    <div className="kpis">
      <div className="kpi"><small>Revenue (before tax)</small><b>{money(t.revenue)}</b><span>{t.orders} sales · avg {money(t.average_order)}</span></div>
      <div className="kpi"><small>Tax collected</small><b>{money(t.tax)}</b></div>
      <div className="kpi"><small>Refunds</small><b>{money(t.refunds)}</b></div>
      {fin && <div className="kpi"><small>Gross profit</small><b>{money(t.gross_profit)}</b><span>{t.margin_percent}% margin</span></div>}
    </div>
    <section className="panelx" style={{ marginTop: 0 }}><div className="rowhead"><h2>Revenue by {P.group}</h2><span style={{ display: "flex", gap: 6 }}><Export type="sales" P={P} /><Export type="orders" P={P} /></span></div>
      {data.series.length ? <Bars points={data.series} /> : <p className="lead">No sales in this period.</p>}
      <table className="tbl" style={{ marginTop: 10 }}><thead><tr><th>Period</th><th className="num">Sales</th><th className="num">Revenue</th>{fin && <th className="num">Gross profit</th>}</tr></thead>
        <tbody>{data.series.map((p) => <tr key={p.period}><td>{day(p.period + "T12:00:00")}</td><td className="num">{p.orders}</td><td className="num">{money(p.revenue)}</td>{fin && <td className="num">{money(p.gross_profit)}</td>}</tr>)}</tbody></table>
    </section>
    <section className="panelx"><h2>Sales by category</h2>
      <table className="tbl"><thead><tr><th>Category</th><th className="num">Units</th><th className="num">Revenue</th>{fin && <th className="num">Profit</th>}</tr></thead>
        <tbody>{cats?.map((c) => <tr key={c.category}><td>{c.category}</td><td className="num">{c.units}</td><td className="num">{money(c.revenue)}</td>{fin && <td className="num">{money(c.profit)}</td>}</tr>)}</tbody></table>
    </section>
  </>;
}

function ProductReport({ P, fin }) {
  const { data } = useFetch(fin ? "/reports/products" : "/reports/best-sellers", P);
  return <section className="panelx" style={{ marginTop: 0 }}>
    <div className="rowhead"><h2>{fin ? "Product profitability" : "Best sellers"}</h2>{fin && <Export type="products" P={P} />}</div>
    <div className="tblwrap"><table className="tbl"><thead><tr><th>Product</th><th className="num">Units</th><th className="num">Revenue</th>{fin && <><th className="num">Cost</th><th className="num">Profit</th><th className="num">Margin</th></>}</tr></thead>
      <tbody>{data?.map((s) => <tr key={s.product_id}><td>{s.name}<br /><span className="brandl">{s.sku}</span></td><td className="num">{s.units}</td><td className="num">{money(s.revenue)}</td>
        {fin && <><td className="num">{money(s.cost)}</td><td className="num">{money(s.profit)}</td><td className="num">{s.margin_percent}%</td></>}</tr>)}
        {data?.length === 0 && <tr><td colSpan={6} className="lead">No sales in this period.</td></tr>}</tbody></table></div>
    <p className="note" style={{ marginTop: 8 }}><Export type="inventory" P={P} /> Current stock list</p>
  </section>;
}

function Financial({ P }) {
  const user = useAuth((s) => s.user);
  const { data, reload } = useFetch("/reports/financial", P);
  const { data: exp, reload: reloadExp } = useFetch("/expenses", P);
  const [f, setF] = useState({ category: "Rent", description: "", amount: "", incurred_on: iso(new Date()) });
  const [run, busy, error] = useAction();
  if (!data) return <p className="lead">Loading…</p>;
  const add = (e) => { e.preventDefault(); run(async () => { await post("/expenses", { ...f, amount: +f.amount }); setF({ ...f, description: "", amount: "" }); reload(); reloadExp(); }); };
  return <div className="grid2">
    <section className="panelx" style={{ marginTop: 0 }}><h2>Profit & loss</h2>
      <table className="tbl"><tbody>
        <tr><td>Revenue (before tax)</td><td className="num">{money(data.revenue)}</td></tr>
        <tr><td>Cost of goods sold</td><td className="num">−{money(data.cost_of_goods)}</td></tr>
        <tr><td><b>Gross profit</b> ({data.margin_percent}%)</td><td className="num"><b>{money(data.gross_profit)}</b></td></tr>
        <tr><td>Refunds</td><td className="num">−{money(data.refunds)}</td></tr>
        {data.expenses_by_category.map((e) => <tr key={e.category}><td>Expense: {e.category}</td><td className="num">−{money(e.amount)}</td></tr>)}
        <tr><td><b>Net profit</b></td><td className="num"><b style={{ color: data.net_profit < 0 ? "var(--deal)" : "#067d62" }}>{money(data.net_profit)}</b></td></tr>
        <tr><td>Sales tax collected (owed to the state)</td><td className="num">{money(data.tax_collected)}</td></tr>
      </tbody></table>
      <p className="note">Product costs use each product's purchase price at the time of sale. Demo seed costs are estimates: update them in Products.</p>
    </section>
    <section className="panelx" style={{ marginTop: 0 }}><h2>Expenses</h2>
      {can(user, "expenses.manage") && <form className="form" onSubmit={add}>
        <div className="row2"><label>Category<select value={f.category} onChange={(e) => setF({ ...f, category: e.target.value })}>{["Rent", "Payroll", "Utilities", "Marketing", "Supplies", "Fees", "Other"].map((c) => <option key={c}>{c}</option>)}</select></label>
          <label>Amount ($)<input required type="number" step="0.01" min="0" value={f.amount} onChange={(e) => setF({ ...f, amount: e.target.value })} /></label></div>
        <div className="row2"><label>Date<input type="date" value={f.incurred_on} onChange={(e) => setF({ ...f, incurred_on: e.target.value })} /></label>
          <label>Description<input value={f.description} onChange={(e) => setF({ ...f, description: e.target.value })} /></label></div>
        {error && <p className="err">{error}</p>}
        <button className="btn-y btn-sm" type="submit" disabled={busy}>Add expense</button></form>}
      <table className="tbl" style={{ marginTop: 10 }}><tbody>{exp?.map((e) => <tr key={e.id}><td>{day(e.incurred_on + "T12:00:00")}</td><td>{e.category}<br /><span className="brandl">{e.description}</span></td><td className="num">{money(e.amount)}</td>
        <td>{can(user, "expenses.manage") && <button className="linkbtn" type="button" onClick={() => run(async () => { await del(`/expenses/${e.id}`); reload(); reloadExp(); })}>Delete</button>}</td></tr>)}</tbody></table>
    </section>
  </div>;
}

function Tax({ P }) {
  const { data } = useFetch("/reports/tax", { ...P, group: P.group === "day" ? "month" : P.group });
  if (!data) return <p className="lead">Loading…</p>;
  return <section className="panelx" style={{ marginTop: 0 }}>
    <div className="rowhead"><h2>Sales tax report</h2><Export type="tax" P={P} /></div>
    <div className="kpis"><div className="kpi"><small>Taxable sales</small><b>{money(data.taxable_sales)}</b></div><div className="kpi"><small>Tax collected</small><b>{money(data.total_tax)}</b></div></div>
    <table className="tbl"><thead><tr><th>Period</th><th className="num">Sales</th><th className="num">Taxable</th><th className="num">Tax</th><th className="num">Rate</th><th className="num">In store</th><th className="num">Online</th></tr></thead>
      <tbody>{data.rows.map((r) => <tr key={r.period}><td>{r.period}</td><td className="num">{r.orders}</td><td className="num">{money(r.taxable_sales)}</td><td className="num">{money(r.tax_collected)}</td>
        <td className="num">{(r.average_rate * 100).toFixed(2)}%</td><td className="num">{money(r.in_store_tax)}</td><td className="num">{money(r.online_tax)}</td></tr>)}</tbody></table>
  </section>;
}
