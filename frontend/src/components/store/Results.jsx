import { useShop } from "../../stores/shop.js";
import { SUBS, brandList, filterProducts, subOk } from "../../utils/catalog.js";
import ProductCard from "./ProductCard.jsx";

const PRICES = [["", "Any price"], ["0-40", "Under $40"], ["40-50", "$40 to $50"], ["50-999", "$50 & above"]];

export default function Results() {
  const { products, F, setF, resetF } = useShop();
  const L = filterProducts(products, F);
  const brands = brandList(products);
  const subs = SUBS.filter(([k]) => !k || products.some((p) => p.cat === "souvenir" && subOk(p, k)));
  const toggleBrand = (b, on) => setF({ brands: on ? [...F.brands, b] : F.brands.filter((x) => x !== b) });

  return (
    <section className="results" id="shop">
      <aside className="filters" aria-label="Filters">
        <h3>Brand</h3>
        <div>
          {brands.map((b) => (
            <label key={b}><input type="checkbox" value={b} checked={F.brands.includes(b)} onChange={(e) => toggleBrand(b, e.target.checked)} /> {b} <span className="brandl">({products.filter((p) => p.brand === b).length})</span></label>))}
          <h3 style={{ marginTop: 14 }}>Souvenirs</h3>
          {SUBS.map(([k, t]) => (
            <label key={k} style={k ? { paddingLeft: 18 } : { fontWeight: 600 }}>
              <input type="radio" name="fsub" value={k} checked={F.cat === "souvenir" && F.subSel === k} onChange={() => setF({ q: "", brands: [], cat: "souvenir", subSel: k })} /> {t}</label>))}
        </div>
        <h3>Price</h3>
        {PRICES.map(([v, t]) => <label key={v}><input type="radio" name="pr" value={v} checked={F.pr === v} onChange={() => setF({ pr: v })} /> {t}</label>)}
        <h3>Deals</h3>
        <label><input type="checkbox" checked={F.deal} onChange={(e) => setF({ deal: e.target.checked })} /> Holiday Deals</label>
        <button type="button" className="clear" onClick={() => resetF()}>Clear all filters</button>
      </aside>
      <div>
        <div className="reshead"><span><b>{L.length}</b> result{L.length === 1 ? "" : "s"}{F.q ? <> for <b style={{ color: "#c7511f" }}>"{F.q}"</b></> : null}</span>
          <label>Sort by <select value={F.sort} onChange={(e) => setF({ sort: e.target.value })}><option value="feat">Featured</option><option value="lo">Price: Low to High</option><option value="hi">Price: High to Low</option><option value="disc">Biggest savings</option></select></label></div>
        <div className="subtabs" hidden={F.cat !== "souvenir"}>
          {F.cat === "souvenir" && subs.map(([k, t]) => <button key={k} type="button" aria-pressed={k === F.subSel} onClick={() => setF({ subSel: k })}>{t}</button>)}
        </div>
        <div className="grid">
          {L.length ? L.map((p) => <ProductCard key={p.id} p={p} />) : <p className="empty">No results. Try another perfume name, clear the filters, or ask us in the chat.</p>}
        </div>
      </div>
    </section>
  );
}
