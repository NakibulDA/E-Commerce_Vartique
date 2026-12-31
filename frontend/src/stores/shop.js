import { create } from "zustand";
import catalog from "../data/catalog.json";
import { buildProducts, byId } from "../utils/catalog.js";
import { setProducts } from "../utils/chatbot.js";
import { get } from "../services/api.js";

const CART = "vw_cart", WISH = "vw_wish";
const load = (k, d) => { try { return JSON.parse(localStorage.getItem(k)) ?? d; } catch { return d; } };
const save = (k, v) => { try { localStorage.setItem(k, JSON.stringify(v)); } catch { /* storage unavailable */ } };

const initial = buildProducts(catalog);
setProducts(initial);

export const emptyF = { q: "", brands: [], pr: "", deal: false, sort: "feat", cat: "", subSel: "" };

export const useShop = create((set, getState) => ({
  products: initial,
  byId: byId(initial),
  source: "catalog",
  F: { ...emptyF },
  cart: load(CART, {}),
  wish: load(WISH, []),
  modalId: null,
  drawer: false,
  chat: false,
  chatQueue: null,

  /** Load the live catalogue from the API; keep the bundled one if the API is unreachable. */
  async loadProducts() {
    try {
      const r = await get("/products", { per_page: 1000, include_hidden: true });
      if (!r.data?.length) return;
      const P = buildProducts(r.data);
      setProducts(P);
      const ids = new Set(P.map((p) => String(p.id)));
      const cart = Object.fromEntries(Object.entries(getState().cart).filter(([k]) => ids.has(k)));
      save(CART, cart);
      set({ products: P, byId: byId(P), source: "api", cart });
    } catch { /* offline: bundled catalogue stays */ }
  },
  setF: (patch) => set((s) => ({ F: { ...s.F, ...patch } })),
  resetF: (patch = {}) => set((s) => ({ F: { ...emptyF, sort: s.F.sort, ...patch } })),
  add(id, n = 1) { const cart = { ...getState().cart, [id]: (getState().cart[id] || 0) + n }; save(CART, cart); set({ cart }); },
  setQty(id, q) { const cart = { ...getState().cart }; if (q > 0) cart[id] = q; else delete cart[id]; save(CART, cart); set({ cart }); },
  clearCart() { save(CART, {}); set({ cart: {} }); },
  toggleWish(id) { const w = getState().wish; const wish = w.includes(id) ? w.filter((x) => x !== id) : [...w, id]; save(WISH, wish); set({ wish }); },
  setWish(wish) { save(WISH, wish); set({ wish }); },
  open: (id) => set({ modalId: id }),
  close: () => set({ modalId: null }),
  setDrawer: (drawer) => set({ drawer }),
  openChat: (q = null) => set({ chat: true, chatQueue: q }),
  setChat: (chat) => set({ chat }),
}));
