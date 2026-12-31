import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { useShop } from "../../stores/shop.js";
import { useAuth } from "../../stores/auth.js";
import { useStatus, useStoreNav } from "../../hooks/useStore.js";

const SUB = [["cat:perfume", "☰ Perfumes"], ["q:value perfumes", "3 for $24 Perfumes", 1], ["cat:souvenir", "All Souvenirs", 1], ["deals", "Holiday Deals", 1],
  ["q:khamrah", "Khamrah"], ["q:yara", "Yara"], ["q:asad", "Asad"], ["q:confession", "Confession"], ["brand:Al Haramain", "Al Haramain"], ["price:50", "Premium $50+"]];

export default function Header() {
  const { F, cart, setDrawer, openChat, resetF } = useShop();
  const user = useAuth((s) => s.user);
  const { goto, applyF } = useStoreNav();
  const st = useStatus();
  const [q, setQ] = useState(F.q);
  const [cat, setCat] = useState(F.cat ? "cat:" + F.cat : "");
  useEffect(() => { setQ(F.q); setCat(F.cat ? "cat:" + F.cat : ""); }, [F.q, F.cat]);
  const count = Object.values(cart).reduce((t, n) => t + n, 0);
  const link = (id) => (e) => { e.preventDefault(); goto(id); };
  const staff = user && user.role !== "CUSTOMER";

  return (
    <header className="top">
      <div className="bar">
        <a className="brand" href="#top" onClick={link("top")} aria-label="Vartique World home">Vartique <b>World</b></a>
        <a className="hb hide-s" href="#visit" onClick={link("visit")}><small>Pickup &amp; delivery</small><strong>Springfield, VA 22150</strong></a>
        <form className="search" role="search" onSubmit={(e) => { e.preventDefault(); resetF({ q, cat: cat ? cat.slice(4) : "" }); goto("shop"); }}>
          <select aria-label="Brand" value={cat} onChange={(e) => { const v = e.target.value; setCat(v); resetF({ cat: v ? v.slice(4) : "" }); goto("shop"); }}>
            <option value="">All brands</option><option value="cat:perfume">Perfumes</option><option value="cat:souvenir">Souvenirs</option>
          </select>
          <input type="search" placeholder="Search Vartique World" aria-label="Search products" autoComplete="off" value={q} onChange={(e) => setQ(e.target.value)} />
          <button type="submit" aria-label="Search">&#128269;</button>
        </form>
        <a className="hb hide-s" href="#visit" onClick={link("visit")}><small>{st.open ? <span className="open">Open now</span> : <span className="closed">Closed now</span>}</small><strong>Visit our store</strong></a>
        <button className="hb hide-s" type="button" onClick={() => openChat()}><small>Questions?</small><strong>Ask us anything</strong></button>
        <Link className="hb hide-s" to={!user ? "/login" : staff ? (user.role === "ADMIN" ? "/admin" : "/manager") : "/account"}>
          <small>Hello, {user ? user.first_name || "there" : "sign in"}</small><strong>{staff ? "Dashboard" : "Account & Orders"}</strong>
        </Link>
        <button className="hb cartbtn" type="button" aria-label="Cart" onClick={() => setDrawer(true)}><span className="n">{count}</span><strong>Cart</strong></button>
      </div>
      <nav className="sub" aria-label="Departments">
        {SUB.map(([f, t, hot]) => <button key={f} type="button" className={hot ? "hot" : undefined} onClick={() => applyF(f)}>{t}</button>)}
        <a href="#visit" onClick={link("visit")}>Store info</a>
      </nav>
    </header>
  );
}
