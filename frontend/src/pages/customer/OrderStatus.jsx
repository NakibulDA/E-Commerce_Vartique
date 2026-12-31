import { useEffect, useState } from "react";
import { Link, useLocation, useParams } from "react-router-dom";
import { get, errMsg } from "../../services/api.js";
import { money } from "../../utils/format.js";
import { Chip, date } from "../../components/ui.jsx";
import { PHONE } from "../../utils/hours.js";

const STEPS_PICKUP = [["placed", "Placed"], ["paid", "Paid"], ["processing", "Preparing"], ["ready", "Ready for pickup"], ["completed", "Picked up"]];
const STEPS_DELIVERY = [["placed", "Placed"], ["paid", "Paid"], ["processing", "Preparing"], ["shipped", "Out for delivery"], ["delivered", "Delivered"]];
const RANK = { pending: 0, paid: 1, processing: 2, ready: 3, shipped: 3, delivered: 4, completed: 4 };

export function OrderView({ o }) {
  const steps = o.fulfillment_method === "delivery" ? STEPS_DELIVERY : STEPS_PICKUP;
  const r = RANK[o.status] ?? -1;
  const paid = o.payment_status === "paid";
  return <>
    <p style={{ display: "flex", gap: 6, flexWrap: "wrap" }}><Chip s={o.status} /><Chip s={o.payment_status} /></p>
    {!["cancelled", "refunded"].includes(o.status) && <div className="steps">{steps.map(([k, t], i) => <span key={k} className={i === 0 || (k === "paid" ? paid : i <= r) ? "on" : ""}>{t}</span>)}</div>}
    <p className="note">Placed {date(o.placed_at)} · {o.fulfillment_method === "delivery" ? `Delivery to ${o.ship_line1}, ${o.ship_city}` : "Store pickup at Springfield Town Center, upper level"}</p>
    {o.shipments?.map((s) => <p key={s.id} className="note">Delivery {s.status.replace(/_/g, " ")}{s.tracking_number ? ` · ${s.tracking_number}` : ""}</p>)}
    <table className="tbl" style={{ marginTop: 8 }}><tbody>
      {o.items?.map((i) => <tr key={i.id}><td>{i.quantity} × {i.name}</td><td className="num">{money(i.line_total)}</td></tr>)}
      <tr><td>Subtotal</td><td className="num">{money(o.subtotal)}</td></tr>
      <tr><td>Sales tax</td><td className="num">{money(o.tax_total)}</td></tr>
      <tr><td><b>Total</b></td><td className="num"><b>{money(o.grand_total)}</b></td></tr>
    </tbody></table>
    {!paid && o.status === "pending" && <p className="note">Pay at the store when you pick up{o.fulfillment_method === "delivery" ? " or on delivery" : ""}.</p>}
  </>;
}

/** Order confirmation page shown after checkout (refreshes until the payment is confirmed). */
export default function OrderStatus() {
  const { number } = useParams();
  const loc = useLocation();
  const [o, setO] = useState(loc.state?.order || null);
  const contact = loc.state?.contact;
  useEffect(() => {
    if (!contact) return;
    let n = 0;
    const t = setInterval(async () => {
      n++;
      try { const r = await get("/orders/track", { number, contact }); setO(r.data); if (r.data.payment_status !== "pending" || n > 10) clearInterval(t); } catch { clearInterval(t); }
    }, 3000);
    return () => clearInterval(t);
  }, [number, contact]);
  return (
    <main className="wrap page">
      <section className="panelx" style={{ marginTop: 0, maxWidth: 760 }}>
        <h1 style={{ color: "#067d62" }}>Thank you! Your order is placed.</h1>
        <p className="lead">Order number <b>{number}</b>. Keep it to track your order. Questions? Call {PHONE}.</p>
        {o ? <OrderView o={o} /> : <p className="note"><Link to="/track">Track this order</Link></p>}
        <p style={{ marginTop: 14 }}><Link to="/">Continue shopping</Link> · <Link to="/account">Your orders</Link></p>
      </section>
    </main>
  );
}

export function Track() {
  const [f, setF] = useState({ number: "", contact: "" });
  const [o, setO] = useState(null), [err, setErr] = useState("");
  return (
    <main className="wrap page">
      <section className="panelx" style={{ marginTop: 0, maxWidth: 760 }}>
        <h1>Track your order</h1>
        <form className="form" onSubmit={async (e) => { e.preventDefault(); setErr(""); try { setO((await get("/orders/track", f)).data); } catch (e2) { setO(null); setErr(errMsg(e2)); } }}>
          <div className="row2"><label>Order number<input required placeholder="VW100123" value={f.number} onChange={(e) => setF({ ...f, number: e.target.value })} /></label>
            <label>Email or phone used<input required value={f.contact} onChange={(e) => setF({ ...f, contact: e.target.value })} /></label></div>
          {err && <p className="err">{err}</p>}
          <button className="btn-y" type="submit">Track order</button>
        </form>
        {o && <div style={{ marginTop: 16 }}><h2>Order {o.order_number}</h2><OrderView o={o} /></div>}
      </section>
    </main>
  );
}
