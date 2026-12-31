// Display-side copy of the store's pricing rules. The Go backend
// (backend/internal/pricing) is authoritative when an order is placed.
export const TAX_RATE = 0.06;
export const MAGNET_PRICE = 6.99;
export const VALUE_UNIT = 9.99;
export const FREE_DELIVERY_MIN = 50;

const r2 = (n) => Math.round(n * 100) / 100;
export const valueTier = (n) => Math.floor(n / 3) * 24 + [0, 9.99, 18][n % 3];

/** cart: {productId: qty}; byId: {id: product} */
export function cartTotals(cart, byId, taxRate = TAX_RATE) {
  let gross = 0, magQ = 0, valQ = 0;
  for (const [id, q] of Object.entries(cart)) {
    const p = byId[id]; if (!p || q <= 0) continue;
    gross += p.price * q;
    if (p.mag) magQ += q;
    if (p.val) valQ += q;
  }
  const freeN = Math.floor(magQ / 6);
  const valDisc = r2(valQ * VALUE_UNIT - valueTier(valQ));
  const subtotal = r2(gross - freeN * MAGNET_PRICE - valDisc);
  const tax = r2(subtotal * taxRate);
  return { gross: r2(gross), magQ, valQ, freeN, magDisc: r2(freeN * MAGNET_PRICE), valDisc, subtotal, tax, grand: r2(subtotal + tax) };
}
