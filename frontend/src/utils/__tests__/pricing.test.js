import { describe, it, expect } from "vitest";
import catalog from "../../data/catalog.json";
import { buildProducts, byId, filterProducts } from "../catalog.js";
import { cartTotals } from "../pricing.js";
import { emptyF } from "../../stores/shop.js";

const P = buildProducts(catalog);
const map = byId(P);
const find = (re) => P.find((p) => re.test(p.name));

describe("catalogue rules (same as the original storefront)", () => {
  it("applies 20% off only to Dubai perfumes", () => {
    const yara = find(/^Lattafa Yara Pink/);
    expect(yara.was).toBe(44.99);
    expect(yara.price).toBe(35.99);
    expect(find(/^Calvin Klein Escape/).was).toBe(0);
    expect(find(/Magnet/).was).toBe(0);
  });
  it("hides individual value scents behind the Mix & Match listing", () => {
    expect(P.filter((p) => p.hide).length).toBe(75);
    expect(filterProducts(P, { ...emptyF, q: "value perfumes" }).length).toBe(1);
  });
  it("sorts Featured with Dubai deals first and souvenirs last", () => {
    const L = filterProducts(P, emptyF);
    expect(L[0].dubai).toBe(true);
    expect(L[L.length - 1].cat).toBe("souvenir");
  });
});

describe("cart totals", () => {
  it("gives every 6th magnet free and taxes the discounted subtotal", () => {
    const mag = find(/Magnet/);
    const t = cartTotals({ [mag.id]: 6 }, map);
    expect(t.freeN).toBe(1);
    expect(t.subtotal).toBe(34.95);
    expect(t.tax).toBe(2.1);
    expect(t.grand).toBe(37.05);
  });
  it("prices value perfumes 1/$9.99, 2/$18, 3/$24 mix and match", () => {
    const [a, b] = P.filter((p) => p.hide);
    expect(cartTotals({ [a.id]: 1 }, map).subtotal).toBe(9.99);
    expect(cartTotals({ [a.id]: 1, [b.id]: 1 }, map).subtotal).toBe(18);
    expect(cartTotals({ [a.id]: 2, [b.id]: 1 }, map).subtotal).toBe(24);
  });
});
