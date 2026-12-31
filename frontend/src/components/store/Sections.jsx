import { useRef } from "react";
import { useShop } from "../../stores/shop.js";
import { useStatus, useStoreNav } from "../../hooks/useStore.js";
import { clean, imgs, money, pct, src } from "../../utils/format.js";
import { pick } from "../../utils/catalog.js";
import { HOURS } from "../../utils/hours.js";

export function TopDeals() {
  const { products, open } = useShop();
  const row = useRef(null);
  const by = (d) => row.current?.scrollBy({ left: d * row.current.clientWidth * 0.8, behavior: "smooth" });
  const deals = products.filter((p) => p.was).sort((a, b) => a.price - b.price);
  return (
    <div className="wrap">
      <section className="panelx topdeals" aria-labelledby="dealsH">
        <div className="rowhead"><h2 id="dealsH">Today's Best Deals <span className="dtext" style={{ fontSize: 14, display: "block", marginTop: 4 }}>Holiday sale · 20% off original Dubai perfumes</span></h2>
          <div className="arrows"><button type="button" aria-label="Previous" onClick={() => by(-1)}>&#8249;</button><button type="button" aria-label="Next" onClick={() => by(1)}>&#8250;</button></div></div>
        <div className="row" ref={row}>
          {deals.map((p) => (
            <button key={p.id} className="dealcard" type="button" onClick={() => open(p.id)}>
              <img src={src(imgs(p)[0] || "")} alt="" loading="lazy" />
              <div className="dl"><span className="badge">{pct(p)}% off</span><span className="dtext">Holiday Deal</span></div>
              <div style={{ marginTop: 4 }}>{clean(p.name)}</div>
              <div style={{ marginTop: 2 }}><b style={{ fontSize: 17 }}>{money(p.price)}</b> <s className="list">{money(p.was)}</s></div>
            </button>))}
        </div>
      </section>
    </div>
  );
}

export function Hero() {
  const { products, open } = useShop();
  const { applyF } = useStoreNav();
  return (
    <section className="hero" id="top">
      <div className="wrap">
        <div>
          <h1>Holiday Deals: 20% off original Dubai perfumes</h1>
          <p>Long-lasting Lattafa, Al Haramain and more. Pick up today at Springfield Town Center, or get free local delivery on orders over $50.</p>
          <button className="btn-y" type="button" onClick={() => applyF("deals")}>Shop today's deals</button>
        </div>
        <div className="strip">
          {pick(products, /her confession|khamrah, 100|yara elixir/i).slice(0, 3).map((p) => (
            <button key={p.id} type="button" style={{ border: 0, padding: 0, background: "none" }} onClick={() => open(p.id)}><img src={src(imgs(p)[0])} alt={p.name} /></button>))}
        </div>
      </div>
    </section>
  );
}

const QUADS = [["The Khamrah collection", /khamrah/i, "q:khamrah"], ["Yara picks for her", /yara/i, "q:yara"], ["Bold scents for him", /asad|his confession|arabian/i, "q:asad"],
  ["Virginia & D.C. souvenirs · Buy 5, Get 1 Free", /magnet/i, "cat:souvenir"]];

export function Quads() {
  const { products, open } = useShop();
  const { applyF } = useStoreNav();
  return (
    <div className="quads">
      {QUADS.map(([t, re, f]) => (
        <div className="quad" key={t}><h2>{t}</h2>
          <div className="g">{pick(products, re).slice(0, 4).map((p) => (
            <button key={p.id} type="button" onClick={() => open(p.id)}><img src={src(imgs(p)[0])} alt="" loading="lazy" />{clean(p.name).replace(/, \d+ ml$/, "")}</button>))}</div>
          <button className="more" type="button" onClick={() => applyF(f)}>Shop now</button>
        </div>))}
    </div>
  );
}

export function StoreInfo() {
  const st = useStatus();
  return (
    <section className="info" id="visit">
      <div className="panelx"><h2>Visit the store</h2><p>Springfield Town Center, upper level, close to &amp;pizza (the former JCPenney side).</p><p>{st.today}</p>
        <p><a href="https://www.google.com/maps/search/?api=1&query=Vartique+World+Springfield+Town+Center">Get directions</a></p></div>
      <div className="panelx"><h2>Store hours</h2><table><tbody>
        {HOURS.map((h, j) => <tr key={h[0]} className={j === st.i ? "today" : ""}><td>{h[0]}{j === st.i ? " (today)" : ""}</td><td>{h[1]} – {h[2]}</td></tr>)}
      </tbody></table></div>
      <div className="panelx"><h2>Easy ways to shop</h2><p><b>Store pickup:</b> reserve online, collect the same day.</p><p><b>Free local delivery:</b> orders over $50 within 10 miles.</p><p><b>5-day exchange</b> in store. <b>Gift box</b> packing available.</p></div>
    </section>
  );
}

export function Footer() {
  const { applyF, goto } = useStoreNav();
  const openChat = useShop((s) => s.openChat);
  const v = (e) => { e.preventDefault(); goto("visit"); };
  return <>
    <button className="btt" type="button" onClick={() => window.scrollTo({ top: 0, behavior: "smooth" })}>Back to top</button>
    <footer>
      <div className="cols">
        <div><h3>Get to know us</h3><a href="#visit" onClick={v}>About Vartique World</a><a href="#visit" onClick={v}>Store location</a><a href="https://www.facebook.com/vartiqueworld">Facebook</a><a href="https://www.instagram.com/vartique.world">Instagram</a></div>
        <div><h3>Shop with us</h3>{[["deals", "Holiday Deals"], ["brand:Lattafa", "Lattafa"], ["brand:Al Haramain", "Al Haramain"], ["cat:perfume", "All perfumes"], ["cat:souvenir", "Souvenirs & Gifts"]].map(([f, t]) =>
          <button key={f} type="button" onClick={() => applyF(f)}>{t}</button>)}</div>
        <div><h3>Let us help you</h3><a href="#visit" onClick={v}>Pickup &amp; free local delivery</a><a href="#visit" onClick={v}>5-day exchange policy</a><button type="button" onClick={() => openChat()}>Ask us anything</button></div>
        <div><h3>Contact</h3><a href="tel:+12409929502">(240) 992-9502</a><a href="mailto:info@vartiqueworld.com">info@vartiqueworld.com</a><span>Springfield Town Center, VA</span></div>
      </div>
    </footer>
    <div className="base">© Vartique World LLC · Springfield, VA</div>
  </>;
}
