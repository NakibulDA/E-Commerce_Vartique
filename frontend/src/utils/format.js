export const money = (n) => "$" + Number(n || 0).toFixed(2);
export const pct = (p) => (p.was ? Math.round((1 - p.price / p.was) * 100) : 0);
export const imgs = (p) => (p.img ? p.img.split("|") : []);
/** Image paths are stored relative (img/x.jpg); serve them from the site root. */
export const src = (s) => (!s ? "" : /^(https?:|\/)/.test(s) ? s : "/" + s);
export const clean = (n) =>
  n.replace(/^Lattafa |^Al Haramain |^Maison Alhambra |^Oud Khaleeji |^Khadlaj |^Rasasi |^Afnan |^Armaf /, "");
