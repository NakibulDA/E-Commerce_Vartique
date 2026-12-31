import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { useShop } from "../../stores/shop.js";
import { useAuth } from "../../stores/auth.js";
import { cartTotals, FREE_DELIVERY_MIN } from "../../utils/pricing.js";
import { money } from "../../utils/format.js";
import { PHONE, EMAIL } from "../../utils/hours.js";

export default function CartDrawer() {
  const { cart, byId, drawer, setDrawer, setQty, source } = useShop();
  const user = useAuth((s) => s.user);
  const nav = useNavigate();
  const [how, setHow] = useState("Pickup");
  const [form, setForm] = useState({ name: "", phone: "", addr: "" });
  const [done, setDone] = useState(null);
  const [copied, setCopied] = useState("Copy order");
  const ids = Object.keys(cart).filter((k) => cart[k] > 0 && byId[k]);
  const T = cartTotals(cart, byId);
  const del = how === "Delivery";
  const online = source === "api";

  const submit = (e) => {
    e.preventDefault();
    if (!ids.length) return setDone({ warn: "Add an item first." });
    if (del && T.subtotal <= FREE_DELIVERY_MIN) return setDone({ warn: "Delivery needs an order over $50. Add a little more, or choose pickup." });
    if (online) { setDrawer(false); return nav("/checkout", { state: { how, ...form } }); }
    const txt = `Vartique World order\n${ids.map((k) => `${cart[k]} × ${byId[k].name} – ${money(byId[k].price * cart[k])}`).join("\n")}${T.freeN ? `\nBuy 5, Get 1 Free: −${money(T.magDisc)}` : ""}${T.valDisc ? `\nValue perfume deal: −${money(T.valDisc)}` : ""}\nSubtotal: ${money(T.subtotal)}\nSales tax (6%): ${money(T.tax)}\nTotal: ${money(T.grand)}\n${how}${del ? ": " + form.addr : ""}\nName: ${form.name}\nPhone: ${form.phone}`;
    setCopied("Copy order"); setDone({ txt });
  };
  const f = (k) => ({ value: form[k], onChange: (e) => setForm({ ...form, [k]: e.target.value }) });

  return (
    <div className={"drawer" + (drawer ? " on" : "")} aria-hidden={!drawer}>
      <div className="shade" onClick={() => setDrawer(false)} />
      <aside className="panel" role="dialog" aria-label="Shopping cart">
        <header><h3>Shopping Cart</h3><button className="x" type="button" aria-label="Close" onClick={() => setDrawer(false)}>×</button></header>
        <div className="items">
          {ids.length ? ids.map((k) => (
            <div className="line" key={k}><span>{byId[k].name}</span><span className="price" style={{ fontSize: 16 }}>{money(byId[k].price * cart[k])}</span>
              <div className="qty"><button type="button" aria-label="Fewer" onClick={() => setQty(k, cart[k] - 1)}>−</button><span>{cart[k]}</span><button type="button" aria-label="More" onClick={() => setQty(k, cart[k] + 1)}>+</button></div></div>
          )) : <p className="empty">Your bag is empty.</p>}
          {T.valQ > 0 && <p className="note" style={{ color: "#b12704", fontWeight: 600 }}>{T.valDisc ? `Value perfume deal: −${money(T.valDisc)}` : ""}
            {T.valQ % 3 === 2 ? <>{T.valDisc ? <br /> : null}Add 1 more value perfume for just $6.00 (3 for $24)!</> : T.valQ % 3 === 1 ? <>{T.valDisc ? <br /> : null}Add 1 more value perfume: 2 for $18!</> : null}</p>}
          {ids.length > 0 && (T.freeN > 0 || T.magQ % 6 === 5) && <p className="note" style={{ color: "#067d62", fontWeight: 600 }}>
            {T.freeN ? `Buy 5, Get 1 Free: ${T.freeN} magnet${T.freeN > 1 ? "s" : ""} free (−${money(T.magDisc)})` : ""}{T.magQ % 6 === 5 ? <>{T.freeN ? <br /> : null}Add 1 more magnet, it's FREE!</> : null}</p>}
        </div>
        <form className="checkout" onSubmit={submit}>
          <div className="total" style={{ fontSize: 15, fontWeight: 500 }}><span>Subtotal</span><span>{money(T.subtotal)}</span></div>
          <div className="total" style={{ fontSize: 15, fontWeight: 500 }}><span>Sales tax (6%)</span><span>{money(T.tax)}</span></div>
          <div className="total"><span>Total</span><span>{money(T.grand)}</span></div>
          <div className="opts" role="radiogroup" aria-label="How to get your order">
            <label><input type="radio" name="how" value="Pickup" checked={!del} onChange={() => setHow("Pickup")} /> Store pickup</label>
            <label><input type="radio" name="how" value="Delivery" checked={del} onChange={() => setHow("Delivery")} /> Free local delivery</label>
          </div>
          <p className="warn" hidden={!(del && T.subtotal <= FREE_DELIVERY_MIN)}>Free local delivery is for orders over $50.</p>
          {!online && <>
            <label>Name<input required autoComplete="name" {...f("name")} /></label>
            <label>Phone<input type="tel" required autoComplete="tel" {...f("phone")} /></label>
            <label hidden={!del}>Delivery address<input autoComplete="street-address" {...f("addr")} /></label>
          </>}
          <button className="btn" type="submit">Proceed to checkout</button>
          {online && !user && <p className="note">You can sign in or create an account at checkout to track your order.</p>}
          {done && <div>
            {done.warn ? <p className="warn">{done.warn}</p> : <>
              <div className="summary">{done.txt}</div>
              <button className="btn ghost" type="button" onClick={async () => { try { await navigator.clipboard.writeText(done.txt); setCopied("Copied"); } catch { setCopied("Select the text above to copy"); } }}>{copied}</button>
              <p className="note">Text or email this order to {PHONE} or {EMAIL} and we will confirm it.</p>
            </>}
          </div>}
        </form>
      </aside>
    </div>
  );
}
