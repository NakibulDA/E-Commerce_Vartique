import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { useAuth } from "../../stores/auth.js";
import { useShop } from "../../stores/shop.js";
import { useFetch, Chip, date, useAction } from "../../components/ui.jsx";
import { post, put, del } from "../../services/api.js";
import { money } from "../../utils/format.js";
import { OrderView } from "./OrderStatus.jsx";
import ProductCard from "../../components/store/ProductCard.jsx";

const TABS = [["orders", "Your orders"], ["wishlist", "Wish List"], ["addresses", "Addresses"], ["profile", "Profile & security"], ["support", "Customer support"]];

export default function Account() {
  const { user, logout } = useAuth();
  const nav = useNavigate();
  const [tab, setTab] = useState("orders");
  return (
    <main className="wrap page">
      <div className="rowhead"><h1>Hello, {user.first_name || "there"}</h1><button className="btn ghost btn-sm" type="button" onClick={async () => { await logout(); nav("/"); }}>Sign out</button></div>
      <p className="lead">{user.email}</p>
      <div className="tabs">{TABS.map(([k, t]) => <button key={k} type="button" aria-pressed={tab === k} onClick={() => setTab(k)}>{t}</button>)}</div>
      {tab === "orders" && <Orders />}
      {tab === "wishlist" && <Wishlist />}
      {tab === "addresses" && <Addresses />}
      {tab === "profile" && <Profile />}
      {tab === "support" && <Support />}
    </main>
  );
}

function Orders() {
  const { data, error } = useFetch("/me/orders");
  const [open, setOpen] = useState(null);
  const add = useShop((s) => s.add);
  if (error) return <p className="err">{error}</p>;
  if (!data) return <p className="lead">Loading…</p>;
  if (!data.length) return <section className="panelx" style={{ marginTop: 0 }}><h2>No orders yet</h2><p className="note">When you place an order it will appear here.</p></section>;
  return data.map((o) => (
    <section className="panelx" style={{ marginTop: 0, marginBottom: 12 }} key={o.id}>
      <div className="rowhead"><div><b>Order {o.order_number}</b> <span className="brandl">· {date(o.placed_at)}</span></div><div style={{ display: "flex", gap: 6 }}><Chip s={o.status} /><b>{money(o.grand_total)}</b></div></div>
      <p className="note">{o.items.map((i) => `${i.quantity}× ${i.name}`).join(", ")}</p>
      <button className="linkbtn" type="button" onClick={() => setOpen(open === o.id ? null : o.id)}>{open === o.id ? "Hide details" : "Track & view details"}</button>
      {" · "}<button className="linkbtn" type="button" onClick={() => o.items.forEach((i) => add(i.product_id, i.quantity))}>Buy again</button>
      {open === o.id && <Detail id={o.id} />}
    </section>));
}

function Detail({ id }) {
  const { data } = useFetch(`/me/orders/${id}`);
  return data ? <div style={{ marginTop: 10 }}><OrderView o={data} /></div> : <p className="lead">Loading…</p>;
}

function Wishlist() {
  const { wish, byId } = useShop();
  const items = wish.map((id) => byId[id]).filter(Boolean);
  if (!items.length) return <section className="panelx" style={{ marginTop: 0 }}><h2>Your Wish List is empty</h2><p className="note">Tap “Add to Wish List” on any product to save it here.</p></section>;
  return <div className="grid">{items.map((p) => <ProductCard key={p.id} p={p} />)}</div>;
}

function Addresses() {
  const { data, reload } = useFetch("/me/addresses");
  const blank = { label: "Home", line1: "", line2: "", city: "Springfield", state: "VA", postal_code: "", is_default: false };
  const [f, setF] = useState(null);
  const [run, busy, error] = useAction();
  const save = (e) => { e.preventDefault(); run(async () => { f.id ? await put(`/me/addresses/${f.id}`, f) : await post("/me/addresses", f); setF(null); reload(); }); };
  return <div className="grid2">
    <section className="panelx" style={{ marginTop: 0 }}><div className="rowhead"><h2>Saved addresses</h2><button className="btn-y btn-sm" type="button" onClick={() => setF(blank)}>Add address</button></div>
      {data?.map((a) => <div key={a.id} className="line" style={{ gridTemplateColumns: "1fr auto" }}><span><b>{a.label}</b> {a.is_default && <span className="chip g">default</span>}<br />{a.line1} {a.line2}<br />{a.city}, {a.state} {a.postal_code}</span>
        <span><button className="linkbtn" type="button" onClick={() => setF(a)}>Edit</button> · <button className="linkbtn" type="button" onClick={() => run(async () => { await del(`/me/addresses/${a.id}`); reload(); })}>Remove</button></span></div>)}
      {data?.length === 0 && <p className="note">No saved addresses.</p>}
    </section>
    {f && <section className="panelx" style={{ marginTop: 0 }}><h2>{f.id ? "Edit address" : "New address"}</h2>
      <form className="form" onSubmit={save}>
        <label>Label<input value={f.label} onChange={(e) => setF({ ...f, label: e.target.value })} /></label>
        <label>Street address<input required value={f.line1} onChange={(e) => setF({ ...f, line1: e.target.value })} /></label>
        <label>Apt, suite<input value={f.line2} onChange={(e) => setF({ ...f, line2: e.target.value })} /></label>
        <div className="row2"><label>City<input required value={f.city} onChange={(e) => setF({ ...f, city: e.target.value })} /></label><label>State<input required value={f.state} onChange={(e) => setF({ ...f, state: e.target.value })} /></label></div>
        <label>ZIP<input required value={f.postal_code} onChange={(e) => setF({ ...f, postal_code: e.target.value })} /></label>
        <label className="chk"><input type="checkbox" checked={f.is_default} onChange={(e) => setF({ ...f, is_default: e.target.checked })} /> Default delivery address</label>
        {error && <p className="err">{error}</p>}
        <button className="btn-y btn-sm" type="submit" disabled={busy}>Save address</button>
      </form></section>}
  </div>;
}

function Profile() {
  const { user, setUser } = useAuth();
  const [p, setP] = useState({ first_name: user.first_name, last_name: user.last_name, phone: user.phone || "" });
  const [pw, setPw] = useState({ current_password: "", new_password: "" });
  const [run, busy, error] = useAction();
  const [ok, setOk] = useState("");
  return <div className="grid2">
    <section className="panelx" style={{ marginTop: 0 }}><h2>Profile</h2>
      <form className="form" onSubmit={(e) => { e.preventDefault(); run(async () => { await put("/me", p); setUser({ ...user, ...p }); setOk("Profile saved."); }); }}>
        <div className="row2"><label>First name<input required value={p.first_name} onChange={(e) => setP({ ...p, first_name: e.target.value })} /></label><label>Last name<input value={p.last_name} onChange={(e) => setP({ ...p, last_name: e.target.value })} /></label></div>
        <label>Phone<input value={p.phone} onChange={(e) => setP({ ...p, phone: e.target.value })} /></label>
        <button className="btn-y btn-sm" type="submit" disabled={busy}>Save profile</button></form></section>
    <section className="panelx" style={{ marginTop: 0 }}><h2>Change password</h2>
      <form className="form" onSubmit={(e) => { e.preventDefault(); run(async () => { await post("/auth/change-password", pw); setPw({ current_password: "", new_password: "" }); setOk("Password changed. Other devices were signed out."); }); }}>
        <label>Current password<input required type="password" autoComplete="current-password" value={pw.current_password} onChange={(e) => setPw({ ...pw, current_password: e.target.value })} /></label>
        <label>New password (min 8)<input required minLength={8} type="password" autoComplete="new-password" value={pw.new_password} onChange={(e) => setPw({ ...pw, new_password: e.target.value })} /></label>
        <button className="btn-y btn-sm" type="submit" disabled={busy}>Change password</button></form></section>
    {(error || ok) && <p className={error ? "err" : "ok"}>{error || ok}</p>}
  </div>;
}

function Support() {
  const { data, reload } = useFetch("/me/support");
  const { data: orders } = useFetch("/me/orders");
  const [f, setF] = useState({ subject: "", message: "", order_id: "" });
  const [run, busy, error] = useAction();
  return <div className="grid2">
    <section className="panelx" style={{ marginTop: 0 }}><h2>Ask the store</h2>
      <form className="form" onSubmit={(e) => { e.preventDefault(); run(async () => { await post("/me/support", { ...f, order_id: f.order_id ? +f.order_id : undefined }); setF({ subject: "", message: "", order_id: "" }); reload(); }); }}>
        <label>Subject<input required value={f.subject} onChange={(e) => setF({ ...f, subject: e.target.value })} /></label>
        <label>About an order (optional)<select value={f.order_id} onChange={(e) => setF({ ...f, order_id: e.target.value })}><option value="">—</option>{orders?.map((o) => <option key={o.id} value={o.id}>{o.order_number}</option>)}</select></label>
        <label>Message<textarea required value={f.message} onChange={(e) => setF({ ...f, message: e.target.value })} /></label>
        {error && <p className="err">{error}</p>}
        <button className="btn-y btn-sm" type="submit" disabled={busy}>Send</button></form>
      <p className="note" style={{ marginTop: 10 }}>Need help right away? Use “Ask us anything” or call (240) 992-9502.</p></section>
    <section className="panelx" style={{ marginTop: 0 }}><h2>Your messages</h2>
      {data?.map((t) => <div key={t.id} className="line" style={{ gridTemplateColumns: "1fr" }}><span><Chip s={t.status} /> <b>{t.subject}</b> <span className="brandl">{date(t.created_at)}</span></span>
        <span className="note">{t.message}</span>{t.reply && <span className="summary"><b>Vartique World:</b> {t.reply}</span>}</div>)}
      {data?.length === 0 && <p className="note">No messages yet.</p>}</section>
  </div>;
}
