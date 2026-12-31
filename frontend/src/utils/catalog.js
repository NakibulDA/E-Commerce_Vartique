// Turns raw catalogue rows into the enriched product objects the storefront uses.
// Mirrors the rules of the original index.html exactly (see docs/AUDIT.md).
import { imgs } from "./format.js";

export const SALE = 0.2;
export const DUBAI =
  /yara|asad|barakkat|arabian night|hayaati|oud al hind|khamrah|confession|haramain|eclaire|angham|fakhar|sakeena|badee|alhambra|qannas|amethyst|mystique|delilah|khalifah|aswad|awsad|hareem|hawas|9pm|khadlaj|afnan|rasasi|armaf|elegance|andalusi|marwa|emaan|mahabub|ramz|zaafaran|shaheen|nafisa|victoria london|pink pearl/i;

export const brandOf = (name) =>
  /^lattafa/i.test(name) ? "Lattafa" : /^al haramain/i.test(name) ? "Al Haramain" : /^maison alhambra/i.test(name) ? "Maison Alhambra"
  : /^cuba/i.test(name) ? "Cuba" : /^oud khaleeji/i.test(name) ? "Oud Khaleeji" : /^khadlaj/i.test(name) ? "Khadlaj"
  : /^rasasi/i.test(name) ? "Rasasi" : /^afnan/i.test(name) ? "Afnan" : /^armaf/i.test(name) ? "Armaf" : /^marwa/i.test(name) ? "Marwa"
  : /^best girl/i.test(name) ? "Best Girl" : /^mahabub/i.test(name) ? "Mahabub" : /^victoria london/i.test(name) ? "Victoria London"
  : /^calvin klein/i.test(name) ? "Calvin Klein" : /^ted lapidus/i.test(name) ? "Ted Lapidus" : /^tiamo/i.test(name) ? "Tiamo"
  : /^millionaire/i.test(name) ? "Millionaire" : /^ard al zaafaran/i.test(name) ? "Ard Al Zaafaran"
  : /^(asad black|asad brown|yara white)/i.test(name) ? "Ayelet" : "Other Dubai brands";

/**
 * Accepts rows from the bundled catalogue ({cat,name,price,img}) or from the API
 * ({id,category,name,price,compare_at_price,images,...}) and returns storefront products.
 */
export function buildProducts(rows) {
  const P = rows.map((r, i) => {
    const api = r.category !== undefined || r.images !== undefined;
    const p = {
      id: api ? r.id : i + 1, // catalogue ids match the database seed ids
      sku: r.sku || "",
      cat: api ? (r.category?.slug || r.category) : r.cat,
      name: r.name,
      price: Number(r.price),
      was: Number(api ? r.compare_at_price || 0 : 0),
      img: api ? (r.images || []).map((x) => x.url || x).join("|") : r.img || "",
      stock: api ? r.stock : undefined,
      tag: "",
    };
    if (!api) {
      p.dubai = p.cat === "perfume" && DUBAI.test(p.name) && !/freshener/i.test(p.name);
      if (p.dubai) { p.was = p.price; p.price = Math.round(p.price * (1 - SALE) * 100) / 100; p.tag = "20% off"; }
    } else {
      p.dubai = !!r.is_dubai;
      if (p.was) p.tag = "20% off";
    }
    return p;
  }).sort((a, b) => (b.img ? 1 : 0) - (a.img ? 1 : 0));
  P.forEach((p) => {
    p.val = /Value Perfume/.test(p.name);
    p.valMain = /^Value Perfumes: Mix/.test(p.name);
    p.hide = p.val && !p.valMain;
    p.short = p.name.replace(" · Value Perfume", "");
    if (p.val) { p.brand = "Value Perfumes"; return; }
    p.brand = p.cat === "souvenir"
      ? (/virginia/i.test(p.name) ? "Virginia Souvenirs" : /washington/i.test(p.name) ? "Washington D.C. Souvenirs" : "USA Souvenirs")
      : brandOf(p.name);
    p.mag = p.cat === "souvenir" && /magnet/i.test(p.name);
  });
  return P;
}

export const byId = (P) => Object.fromEntries(P.map((p) => [p.id, p]));
export const valueScents = (P) =>
  P.filter((p) => p.hide).sort((a, b) => (/for men/.test(b.name) - /for men/.test(a.name)) || a.short.localeCompare(b.short));
export const brandList = (P) =>
  [...new Set(P.filter((p) => p.cat !== "souvenir").map((p) => p.brand))].sort((a, b) =>
    a === "Other Dubai brands" ? 1 : b === "Other Dubai brands" ? -1 : a.localeCompare(b));
export const pick = (P, re) => P.filter((p) => !p.val && re.test(p.name) && imgs(p).length);

export const SUBS = [["", "All souvenirs"], ["va", "Virginia"], ["dc", "Washington D.C."], ["usa", "USA"], ["mag", "Magnets"], ["gift", "Gifts & Décor"]];
export const subOk = (p, k) => !k || (k === "va" ? p.brand === "Virginia Souvenirs" : k === "dc" ? p.brand === "Washington D.C. Souvenirs"
  : k === "usa" ? p.brand === "USA Souvenirs" : k === "mag" ? p.mag : !p.mag);

export function filterProducts(P, F) {
  const q = F.q.trim().toLowerCase();
  let L = P.filter((p) => !p.hide && (!F.cat || p.cat === F.cat) && (F.cat !== "souvenir" || subOk(p, F.subSel))
    && (!q || (p.name + " " + p.brand).toLowerCase().includes(q)) && (!F.brands.length || F.brands.includes(p.brand)) && (!F.deal || p.was));
  if (F.pr) { const [a, b] = F.pr.split("-").map(Number); L = L.filter((p) => p.price >= a && p.price < b); }
  if (F.sort === "feat") L.sort((a, b) => ((a.cat === "souvenir") - (b.cat === "souvenir")) || ((b.dubai ? 1 : 0) - (a.dubai ? 1 : 0)) || a.price - b.price);
  else if (F.sort === "lo") L.sort((a, b) => a.price - b.price);
  else if (F.sort === "hi") L.sort((a, b) => b.price - a.price);
  else if (F.sort === "disc") L.sort((a, b) => (b.was - b.price) - (a.was - a.price));
  return L;
}
