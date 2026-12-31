import { useEffect, useState } from "react";
import { useShop } from "../../stores/shop.js";
import { useAuth } from "../../stores/auth.js";
import { useStoreNav } from "../../hooks/useStore.js";
import { imgs, money, pct, src } from "../../utils/format.js";
import { valueScents } from "../../utils/catalog.js";
import { PHONE } from "../../utils/hours.js";
import { post, del } from "../../services/api.js";
import { Amt, PriceBlock } from "./Price.jsx";

function about(p) {
  const m = p.name.match(/(\d+) ml/);
  if (!m) return null;
  const ml = +m[1], oz = (ml * 0.0338).toFixed(1);
  return /oil/i.test(p.name) ? `Concentrated perfume oil, ${ml} ml (${oz} fl oz)` : /toilette/i.test(p.name) ? `Eau de toilette, ${ml} ml (${oz} fl oz)` : `Eau de parfum, ${ml} ml (${oz} fl oz)`;
}

export default function ProductModal() {
  const { modalId, byId, products, close, add, setDrawer, openChat, wish, toggleWish } = useShop();
  const user = useAuth((s) => s.user);
  const { applyF } = useStoreNav();
  const p = modalId != null ? byId[modalId] : null;
  const [main, setMain] = useState(0);
  const [qty, setQty] = useState(1);
  const [sel, setSel] = useState(["", "", ""]);
  const [msg, setMsg] = useState("Select scents");
  const [added, setAdded] = useState(false);

  useEffect(() => { setMain(0); setQty(1); setSel(["", "", ""]); setMsg("Select scents"); setAdded(false); }, [modalId]);
  useEffect(() => { const k = (e) => e.key === "Escape" && close(); document.addEventListener("keydown", k); return () => document.removeEventListener("keydown", k); }, [close]);

  const VAL = valueScents(products);
  const ims = p ? imgs(p) : [];
  const chosen = sel.filter(Boolean);
  const vprice = chosen.length ? `${chosen.length} scent${chosen.length > 1 ? "s" : ""}: ${money([0, 9.99, 18, 24][chosen.length])}` : msg;
  const liked = p && wish.includes(p.id);

  const addQ = () => {
    if (p.valMain) {
      if (!chosen.length) { setMsg("Please choose at least 1 scent"); return false; }
      chosen.forEach((t) => add(+t || t));
      setSel(["", "", ""]); setMsg("Added! Pick another set or check out.");
      return true;
    }
    add(p.id, qty); return true;
  };
  const wishToggle = async () => {
    toggleWish(p.id);
    if (user?.role === "CUSTOMER") { try { liked ? await del(`/me/wishlist/${p.id}`) : await post("/me/wishlist", { product_id: p.id }); } catch { /* local copy kept */ } }
  };

  return (
    <div className={"modal" + (p ? " on" : "")} aria-hidden={!p}>
      <div className="shade" onClick={close} />
      <article className="pdp" role="dialog" aria-label="Product details">
        {p && <>
          <button className="x" type="button" aria-label="Close" onClick={close}>×</button>
          <div className="gal">
            <div className="thumbs">{ims.map((s, i) => <button key={s} type="button" aria-pressed={i === main} onClick={() => setMain(i)}><img src={src(s)} alt="" /></button>)}</div>
            <div className="mainimg"><img src={src(ims[main] || "")} alt={p.name} /></div>
          </div>
          <div>
            <h2>{p.name}</h2>
            <button className="title" type="button" style={{ color: "var(--link)", fontSize: 14 }} onClick={() => { close(); applyF("brand:" + p.brand); }}>Visit the {p.brand} collection</button><hr />
            {p.was ? <div className="dl"><span className="badge">Holiday Deal</span></div> : null}<PriceBlock p={p} /><hr />
            <h3 style={{ fontSize: 16 }}>About this item</h3>
            <ul>
              {p.dubai && <><li>100% original Dubai perfume, guaranteed by Vartique World</li><li>Long-lasting fragrance</li></>}
              {about(p) && <li>{about(p)}</li>}
              <li>Gift box packing available, ready to give</li><li>5-day in-store exchange</li><li>Questions? Ask our store manager: {PHONE}</li>
            </ul>
          </div>
          <div className="buy">
            <Amt n={p.price} />
            {p.was ? <small>List: <s>{money(p.was)}</s> · You save {money(p.was - p.price)} ({pct(p)}%)</small> : null}
            <span className="ship"><b>FREE</b> local delivery on orders over $50, within 10 miles</span><span className="ship">Or pick up today at Springfield Town Center</span>
            {p.stock === 0 && <b className="warn">Currently out of stock online. Ask us about store availability.</b>}
            {p.valMain && <>
              <b>Pick up to 3 scents (same or different)</b>
              {[0, 1, 2].map((i) => (
                <label key={i}>Scent {i + 1} <select className="vsel" value={sel[i]} onChange={(e) => { const s = [...sel]; s[i] = e.target.value; setSel(s); }}>
                  <option value="">{i === 0 ? "Choose a scent" : "None"}</option>{VAL.map((v) => <option key={v.id} value={v.id}>{v.short}</option>)}
                </select></label>))}
              <b style={{ fontSize: 18 }}>{vprice}</b><small>1 for $9.99 · 2 for $18 · 3 for $24. Want more? Add another set after this one.</small>
            </>}
            <label hidden={p.valMain}>Quantity <select value={qty} onChange={(e) => setQty(+e.target.value)}>{[1, 2, 3, 4, 5].map((n) => <option key={n}>{n}</option>)}</select></label>
            <button className="btn-y" type="button" onClick={() => { if (addQ()) setAdded(true); }}>{added ? "Added to cart ✓" : "Add to cart"}</button>
            <button className="btn-o" type="button" onClick={() => { if (!addQ()) return; close(); setDrawer(true); }}>Buy now</button>
            <button className="btn ghost" type="button" aria-pressed={!!liked} onClick={wishToggle}>{liked ? "♥ In your Wish List" : "♡ Add to Wish List"}</button>
            <small>Sold by Vartique World · Springfield, VA</small>
            <button className="title" type="button" style={{ color: "var(--link)", fontSize: 13 }} onClick={() => { close(); openChat(p.name.replace(/, \d+ ml$/, "") + " price?"); }}>Have a question? Ask us anything</button>
          </div>
        </>}
      </article>
    </div>
  );
}
