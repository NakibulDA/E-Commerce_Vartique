// Regenerates database/seeds/001_catalog.sql from the storefront catalogue
// (frontend/src/data/catalog.json). Run: node database/seeds/generate_catalog.mjs
import fs from "node:fs";
import { DUBAI, brandOf } from "../../frontend/src/utils/catalog.js";

const rows = JSON.parse(fs.readFileSync(new URL("../../frontend/src/data/catalog.json", import.meta.url)));
const q = (s) => "'" + String(s).replace(/'/g, "''") + "'";
const slug = (s, i) => s.toLowerCase().normalize("NFD").replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "") + "-" + i;
let sql = `-- Product catalogue migrated from the original storefront (generated, do not edit by hand).
-- purchase_price values are DEMO estimates (50% of list). Replace them with real costs in the admin dashboard.
BEGIN;
`;
const P = [], I = [], S = [];
rows.forEach((r, k) => {
  const id = k + 1;
  const val = /Value Perfume/.test(r.name), valMain = /^Value Perfumes: Mix/.test(r.name);
  const dubai = r.cat === "perfume" && DUBAI.test(r.name) && !/freshener/i.test(r.name);
  const mag = r.cat === "souvenir" && /magnet/i.test(r.name);
  const cat = r.cat === "souvenir" ? (mag ? 6 : 7) : val ? 5 : dubai ? 3 : 4;
  const brand = val ? "Value Perfumes" : r.cat === "souvenir" ? (/virginia/i.test(r.name) ? "Virginia Souvenirs" : /washington/i.test(r.name) ? "Washington D.C. Souvenirs" : "USA Souvenirs") : brandOf(r.name);
  const sale = dubai ? (Math.round(r.price * 0.8 * 100) / 100).toFixed(2) : "NULL";
  const cost = (Math.round(r.price * 0.5 * 100) / 100).toFixed(2);
  const promo = mag ? "magnet_b5g1" : val ? "value_3for24" : "";
  const listed = !(val && !valMain);
  P.push(`(${id},${q("VW-" + String(id).padStart(4, "0"))},${q(r.name)},${q(slug(r.name, id))},${cat},${q(brand)},${cost},${r.price.toFixed(2)},${sale},${dubai},${q(promo)},${listed},${!valMain})`);
  r.img.split("|").filter(Boolean).forEach((u, n) => I.push(`(${id},${q(u)},${q(r.name)},${n})`));
  if (!valMain) S.push(`(${id},${val ? 8 : 12})`);
});
sql += `INSERT INTO products (id, sku, name, slug, category_id, brand, purchase_price, selling_price, sale_price, is_dubai, promo_group, is_listed, track_inventory) VALUES\n${P.join(",\n")}\nON CONFLICT (id) DO NOTHING;\n`;
sql += `SELECT setval('products_id_seq', (SELECT MAX(id) FROM products));\n`;
sql += `INSERT INTO product_images (product_id, url, alt, sort_order) SELECT v.* FROM (VALUES\n${I.join(",\n")}\n) AS v(product_id, url, alt, sort_order) WHERE NOT EXISTS (SELECT 1 FROM product_images pi WHERE pi.product_id = v.product_id AND pi.url = v.url);\n`;
sql += `-- Opening stock (DEMO quantities). The value-perfume "Mix & Match" listing is a bundle (track_inventory = false).\nINSERT INTO inventory (product_id, quantity) SELECT v.* FROM (VALUES\n${S.join(",\n")}\n) AS v(product_id, quantity) ON CONFLICT DO NOTHING;\n`;
sql += `INSERT INTO inventory_transactions (inventory_id, product_id, type, quantity_change, quantity_after, note)\nSELECT i.id, i.product_id, 'receive', i.quantity, i.quantity, 'Opening stock' FROM inventory i WHERE i.quantity > 0 AND NOT EXISTS (SELECT 1 FROM inventory_transactions t WHERE t.inventory_id = i.id);\nCOMMIT;\n`;
fs.writeFileSync(new URL("./001_catalog.sql", import.meta.url), sql);
console.log(`products: ${P.length}, images: ${I.length}`);
