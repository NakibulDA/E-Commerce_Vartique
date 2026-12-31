import { useState } from "react";
import { useShop } from "../../stores/shop.js";
import { imgs, pct, src } from "../../utils/format.js";
import { PriceBlock } from "./Price.jsx";

export default function ProductCard({ p }) {
  const { open, add } = useShop();
  const [added, setAdded] = useState(false);
  const im = imgs(p)[0];
  return (
    <article className="card">
      <button className="ph" type="button" aria-label={p.name} onClick={() => open(p.id)}>{im ? <img src={src(im)} alt="" loading="lazy" /> : null}</button>
      <div className="b">
        {p.valMain ? <div className="dl"><span className="badge" style={{ background: "#b12704" }}>1 for $9.99 · 2 for $18 · 3 for $24</span></div> : null}
        {p.mag ? <div className="dl"><span className="badge" style={{ background: "#067d62" }}>1 for $6.99 · Buy 5, Get 1 Free</span></div> : null}
        {p.was ? <div className="dl"><span className="badge">-{pct(p)}%</span><span className="dtext">Holiday Deal</span></div> : null}
        <button className="title" type="button" onClick={() => open(p.id)}>{p.name}</button>
        <span className="brandl">by {p.brand}</span>
        <PriceBlock p={p} />
        <span className="ship"><b>FREE</b> local delivery on orders over $50</span>
        <span className="ship">Or pick up today at Springfield Town Center</span>
        <button className="btn-y" type="button" onClick={() => { add(p.id); setAdded(true); setTimeout(() => setAdded(false), 1000); }}>{added ? "Added ✓" : "Add to cart"}</button>
      </div>
    </article>
  );
}
