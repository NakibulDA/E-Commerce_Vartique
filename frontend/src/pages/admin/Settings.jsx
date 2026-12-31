import { useEffect, useState } from "react";
import { useFetch, useAction } from "../../components/ui.jsx";
import { put, post } from "../../services/api.js";

const FIELDS = {
  store: [["name", "Store name"], ["legal_name", "Legal name"], ["phone", "Phone"], ["email", "Email"], ["address", "Address"], ["hours", "Opening hours"]],
  shipping: [["pickup_enabled", "Store pickup", "bool"], ["local_delivery_enabled", "Free local delivery", "bool"], ["free_delivery_min", "Delivery minimum order ($)", "num"], ["delivery_radius_miles", "Delivery radius (miles)", "num"], ["delivery_fee", "Delivery fee ($)", "num"]],
  payments: [["provider", "Online payment provider"], ["currency", "Currency"], ["pay_in_store_enabled", "Allow pay at pickup", "bool"]],
  promotions: [["holiday_sale_percent", "Holiday sale % (Dubai perfumes)", "num"], ["magnet_unit_price", "Magnet price ($)", "num"], ["value_unit_price", "Value perfume price ($)", "num"]],
  app: [["daily_sales_target", "Daily sales target ($)", "num"], ["low_stock_default", "Default low-stock alert", "num"], ["exchange_days", "Exchange window (days)", "num"]],
};
const TITLES = { store: "Store information", shipping: "Pickup & delivery", payments: "Payments", promotions: "Promotions", app: "Application" };

export default function Settings() {
  const { data, reload } = useFetch("/settings");
  return <>
    <h1>Settings</h1>
    <p className="lead">Payment API keys are never stored here: set STRIPE_SECRET_KEY, STRIPE_PUBLISHABLE_KEY and STRIPE_WEBHOOK_SECRET on the server.</p>
    <div className="grid2">
      {data && Object.keys(FIELDS).map((k) => <Section key={k} k={k} value={data[k] || {}} onSaved={reload} />)}
      <TaxRates />
    </div>
  </>;
}

function Section({ k, value, onSaved }) {
  const [f, setF] = useState(value);
  const [run, busy, error] = useAction();
  const [ok, setOk] = useState(false);
  useEffect(() => setF(value), [value]);
  return <section className="panelx" style={{ marginTop: 0 }}><h2>{TITLES[k]}</h2>
    <form className="form" onSubmit={(e) => { e.preventDefault(); run(async () => { await put(`/settings/${k}`, f); setOk(true); onSaved(); }); }}>
      {FIELDS[k].map(([key, label, t]) => t === "bool"
        ? <label key={key} className="chk"><input type="checkbox" checked={!!f[key]} onChange={(e) => { setOk(false); setF({ ...f, [key]: e.target.checked }); }} /> {label}</label>
        : <label key={key}>{label}<input type={t === "num" ? "number" : "text"} step="0.01" value={f[key] ?? ""} onChange={(e) => { setOk(false); setF({ ...f, [key]: t === "num" ? +e.target.value : e.target.value }); }} /></label>)}
      {error && <p className="err">{error}</p>}{ok && <p className="ok">Saved.</p>}
      <button className="btn-y btn-sm" type="submit" disabled={busy}>Save</button>
    </form></section>;
}

function TaxRates() {
  const { data, reload } = useFetch("/settings/tax-rates");
  const [f, setF] = useState({ name: "", region: "VA", rate: "", is_default: false });
  const [run, busy, error] = useAction();
  return <section className="panelx" style={{ marginTop: 0 }}><h2>Sales tax</h2>
    <table className="tbl"><tbody>{data?.map((t) => <tr key={t.id}><td>{t.name} {t.is_default && <span className="chip g">default</span>}<br /><span className="brandl">{t.region}</span></td>
      <td className="num">{(t.rate * 100).toFixed(2)}%</td>
      <td>{!t.is_default && <button className="linkbtn" type="button" onClick={() => run(async () => { await put(`/settings/tax-rates/${t.id}`, { ...t, is_default: true }); reload(); })}>Make default</button>}</td></tr>)}</tbody></table>
    <form className="form" style={{ marginTop: 10 }} onSubmit={(e) => { e.preventDefault(); run(async () => { await post("/settings/tax-rates", { ...f, rate: +f.rate / 100 }); setF({ name: "", region: "VA", rate: "", is_default: false }); reload(); }); }}>
      <div className="row2"><label>Name<input required value={f.name} onChange={(e) => setF({ ...f, name: e.target.value })} /></label><label>Rate (%)<input required type="number" step="0.001" min="0" max="99" value={f.rate} onChange={(e) => setF({ ...f, rate: e.target.value })} /></label></div>
      <label className="chk"><input type="checkbox" checked={f.is_default} onChange={(e) => setF({ ...f, is_default: e.target.checked })} /> Use as default rate</label>
      {error && <p className="err">{error}</p>}
      <button className="btn-y btn-sm" type="submit" disabled={busy}>Add tax rate</button>
    </form></section>;
}
