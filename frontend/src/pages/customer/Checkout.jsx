import { useEffect, useMemo, useRef, useState } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { useShop } from "../../stores/shop.js";
import { useAuth } from "../../stores/auth.js";
import { get, post, errMsg } from "../../services/api.js";
import { money } from "../../utils/format.js";
import { cartTotals, FREE_DELIVERY_MIN } from "../../utils/pricing.js";

const loadStripe = () => new Promise((res, rej) => {
  if (window.Stripe) return res(window.Stripe);
  const s = document.createElement("script");
  s.src = "https://js.stripe.com/v3/"; s.onload = () => res(window.Stripe); s.onerror = () => rej(new Error("Could not load the payment form"));
  document.head.appendChild(s);
});

export default function Checkout() {
  const { cart, byId, clearCart } = useShop();
  const user = useAuth((s) => s.user);
  const nav = useNavigate(), loc = useLocation();
  const init = loc.state || {};
  const ids = Object.keys(cart).filter((k) => cart[k] > 0 && byId[k]);
  const items = ids.map((id) => ({ product_id: +id, quantity: cart[id] }));
  const local = cartTotals(cart, byId);
  const [quote, setQuote] = useState(null);
  const [cfg, setCfg] = useState({ payments: { provider: "mock" }, store: {} });
  const [addresses, setAddresses] = useState([]);
  const [how, setHow] = useState(init.how === "Delivery" ? "delivery" : "pickup");
  const [pay, setPay] = useState("card");
  const [f, setF] = useState({ name: init.name || "", phone: init.phone || "", email: "", line1: init.addr || "", line2: "", city: "Springfield", state: "VA", postal_code: "", notes: "" });
  const [err, setErr] = useState(""), [busy, setBusy] = useState(false);
  const [placed, setPlaced] = useState(null);
  const idem = useMemo(() => "web-" + Date.now() + "-" + Math.random().toString(36).slice(2, 10), []);

  useEffect(() => {
    Promise.all([get("/payments/config"), get("/settings/public")]).then(([p, s]) => setCfg({ payments: p.data, store: s.data })).catch(() => {});
    if (user?.role === "CUSTOMER") {
      setF((x) => ({ ...x, name: x.name || `${user.first_name} ${user.last_name}`.trim(), email: user.email, phone: x.phone || user.phone }));
      get("/me/addresses").then((r) => { setAddresses(r.data); const d = r.data.find((a) => a.is_default); if (d && !init.addr) setF((x) => ({ ...x, line1: d.line1, line2: d.line2, city: d.city, state: d.state, postal_code: d.postal_code })); }).catch(() => {});
    }
  }, [user]); // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => { if (items.length) post("/checkout/quote", { items }).then((r) => setQuote(r.data)).catch((e) => setErr(errMsg(e))); }, [JSON.stringify(items)]); // eslint-disable-line react-hooks/exhaustive-deps

  if (placed) return <Payment placed={placed} onPaid={(o) => nav(`/order/${o.order_number}`, { state: { order: o, contact: f.email || f.phone } })} />;
  if (!ids.length) return <main className="wrap page"><section className="panelx"><h2>Your bag is empty</h2><p><Link to="/">Continue shopping</Link></p></section></main>;

  const T = quote ? { subtotal: quote.Subtotal, tax: quote.Tax, grand: quote.Total, magDisc: quote.MagnetDisc, valDisc: quote.ValueDisc } : local;
  const minDel = cfg.store.shipping?.free_delivery_min ?? FREE_DELIVERY_MIN;
  const payInStore = cfg.store.payments?.pay_in_store_enabled !== false;
  const set = (k) => (e) => setF({ ...f, [k]: e.target.value });
  const submit = async (e) => {
    e.preventDefault(); setErr("");
    if (how === "delivery" && T.subtotal <= minDel) return setErr(`Free local delivery is for orders over $${minDel}. Add a little more, or choose pickup.`);
    setBusy(true);
    try {
      const r = await post("/checkout", { items, fulfillment_method: how, pay_in_store: pay === "store", notes: f.notes, contact: { name: f.name, phone: f.phone, email: f.email || undefined },
        address: how === "delivery" ? { line1: f.line1, line2: f.line2, city: f.city, state: f.state, postal_code: f.postal_code } : undefined }, { headers: { "Idempotency-Key": idem } });
      clearCart();
      useShop.getState().loadProducts();
      if (pay === "store" || !r.data.payment) nav(`/order/${r.data.order.order_number}`, { state: { order: r.data.order, contact: f.email || f.phone } });
      else setPlaced(r.data);
    } catch (e2) { setErr(errMsg(e2)); } finally { setBusy(false); }
  };

  return (
    <main className="wrap page">
      <h1>Checkout</h1>
      {!user && <p className="lead"><Link to="/login" state={{ from: "/checkout" }}>Sign in</Link> to track this order in your account, or continue as a guest.</p>}
      <form className="cols2" onSubmit={submit}>
        <div>
          <section className="panelx" style={{ marginTop: 0 }}>
            <h2>1. How to get your order</h2>
            <div className="opts" style={{ marginTop: 10 }}>
              <label><input type="radio" name="how" checked={how === "pickup"} onChange={() => setHow("pickup")} /> Store pickup · Springfield Town Center</label>
              <label><input type="radio" name="how" checked={how === "delivery"} onChange={() => setHow("delivery")} /> Free local delivery (orders over ${minDel}, within 10 miles)</label>
            </div>
            {how === "delivery" && T.subtotal <= minDel && <p className="warn" style={{ marginTop: 8 }}>Free local delivery is for orders over ${minDel}.</p>}
          </section>
          <section className="panelx">
            <h2>2. Your details</h2>
            <div className="form" style={{ marginTop: 10 }}>
              <div className="row2"><label>Name<input required autoComplete="name" value={f.name} onChange={set("name")} /></label><label>Phone<input required type="tel" autoComplete="tel" value={f.phone} onChange={set("phone")} /></label></div>
              <label>Email (for your receipt)<input type="email" autoComplete="email" value={f.email} onChange={set("email")} /></label>
              {how === "delivery" && <>
                {addresses.length > 0 && <label>Saved addresses<select onChange={(e) => { const a = addresses.find((x) => x.id === +e.target.value); if (a) setF({ ...f, line1: a.line1, line2: a.line2, city: a.city, state: a.state, postal_code: a.postal_code }); }}>
                  <option value="">Choose…</option>{addresses.map((a) => <option key={a.id} value={a.id}>{a.label}: {a.line1}, {a.city}</option>)}</select></label>}
                <label>Street address<input required autoComplete="address-line1" value={f.line1} onChange={set("line1")} /></label>
                <label>Apt, suite (optional)<input autoComplete="address-line2" value={f.line2} onChange={set("line2")} /></label>
                <div className="row2"><label>City<input required autoComplete="address-level2" value={f.city} onChange={set("city")} /></label><label>ZIP<input required autoComplete="postal-code" value={f.postal_code} onChange={set("postal_code")} /></label></div>
              </>}
              <label>Note for the store (optional)<input value={f.notes} onChange={set("notes")} placeholder="Gift box, pickup time…" /></label>
            </div>
          </section>
          <section className="panelx">
            <h2>3. Payment</h2>
            <div className="opts" style={{ marginTop: 10 }}>
              <label><input type="radio" name="pay" checked={pay === "card"} onChange={() => setPay("card")} /> Pay online now (card)</label>
              {payInStore && <label><input type="radio" name="pay" checked={pay === "store"} onChange={() => setPay("store")} /> Pay at pickup / on delivery</label>}
            </div>
            {cfg.payments.test_mode && pay === "card" && <p className="note">Test mode: no real card is charged.</p>}
          </section>
        </div>
        <aside className="buy" style={{ background: "var(--card)" }}>
          <h2>Order summary</h2>
          {ids.map((k) => <div key={k} className="total" style={{ fontSize: 14, fontWeight: 400 }}><span>{cart[k]} × {byId[k].name}</span><span>{money(byId[k].price * cart[k])}</span></div>)}
          {T.magDisc > 0 && <div className="total" style={{ fontSize: 14, fontWeight: 500, color: "#067d62" }}><span>Buy 5, Get 1 Free</span><span>−{money(T.magDisc)}</span></div>}
          {T.valDisc > 0 && <div className="total" style={{ fontSize: 14, fontWeight: 500, color: "#b12704" }}><span>Value perfume deal</span><span>−{money(T.valDisc)}</span></div>}
          <hr style={{ border: 0, borderTop: "1px solid var(--line)", width: "100%" }} />
          <div className="total" style={{ fontSize: 15, fontWeight: 500 }}><span>Subtotal</span><span>{money(T.subtotal)}</span></div>
          <div className="total" style={{ fontSize: 15, fontWeight: 500 }}><span>Sales tax (6%)</span><span>{money(T.tax)}</span></div>
          <div className="total"><span>Total</span><span>{money(T.grand)}</span></div>
          {err && <p className="err">{err}</p>}
          <button className="btn-y" type="submit" disabled={busy}>{busy ? "Placing order…" : pay === "card" ? "Continue to payment" : "Place order"}</button>
          <small>By placing your order you agree to our 5-day in-store exchange policy.</small>
        </aside>
      </form>
    </main>
  );
}

/** Collects the card payment: Stripe Payment Element, or a test-mode button with the mock provider. */
function Payment({ placed, onPaid }) {
  const { order, payment } = placed;
  const box = useRef(null), stripe = useRef(null), elements = useRef(null);
  const [err, setErr] = useState(""), [busy, setBusy] = useState(false), [ready, setReady] = useState(payment.provider === "mock");
  useEffect(() => {
    if (payment.provider !== "stripe") return;
    loadStripe().then((S) => {
      stripe.current = S(payment.publishable_key);
      elements.current = stripe.current.elements({ clientSecret: payment.client_secret });
      elements.current.create("payment").mount(box.current);
      setReady(true);
    }).catch((e) => setErr(e.message));
  }, [payment]);
  const pay = async () => {
    setBusy(true); setErr("");
    try {
      if (payment.provider === "mock") { const r = await post("/payments/mock/confirm", { order_number: order.order_number }); return onPaid(r.data); }
      const { error } = await stripe.current.confirmPayment({ elements: elements.current, redirect: "if_required", confirmParams: { return_url: `${location.origin}/order/${order.order_number}` } });
      if (error) throw new Error(error.message);
      onPaid({ ...order, payment_status: "pending" });
    } catch (e) { setErr(errMsg(e)); } finally { setBusy(false); }
  };
  return (
    <main className="wrap page">
      <div className="cols2">
        <section className="panelx" style={{ marginTop: 0 }}>
          <h2>Pay for order {order.order_number}</h2>
          <p className="note">Your items are reserved for 30 minutes while you pay.</p>
          {payment.provider === "mock" ? <p className="summary">Test mode: payments are simulated and no card is charged. Configure Stripe keys on the server to take real payments.</p> : <div ref={box} style={{ margin: "12px 0" }} />}
          {err && <p className="err">{err}</p>}
          <button className="btn-y" type="button" disabled={!ready || busy} onClick={pay}>{busy ? "Processing…" : `Pay ${money(order.grand_total)}`}</button>
        </section>
        <aside className="buy" style={{ background: "var(--card)" }}><h2>Total</h2><div className="total"><span>Order total</span><span>{money(order.grand_total)}</span></div><small>Card details go directly to our payment provider and are never stored by Vartique World.</small></aside>
      </div>
    </main>
  );
}
