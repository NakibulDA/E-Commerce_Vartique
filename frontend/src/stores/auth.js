import { create } from "zustand";
import { get, post, tokens } from "../services/api.js";

export const useAuth = create((set) => ({
  user: null,
  ready: false,
  async init() {
    if (!tokens.get()) return set({ ready: true });
    try { const r = await get("/auth/me"); set({ user: r.data, ready: true }); }
    catch { tokens.set(null); set({ user: null, ready: true }); }
  },
  async login(email, password) {
    const r = await post("/auth/login", { email, password });
    tokens.set(r.data); set({ user: r.data.user });
    return r.data.user;
  },
  async register(body) {
    const r = await post("/auth/register", body);
    tokens.set(r.data); set({ user: r.data.user });
    return r.data.user;
  },
  async logout() {
    const t = tokens.get();
    try { if (t?.refresh_token) await post("/auth/logout", { refresh_token: t.refresh_token }); } catch { /* ignore */ }
    tokens.set(null); set({ user: null });
  },
  setUser: (user) => set({ user }),
}));

export const can = (user, perm) => !!user && (user.role === "ADMIN" || (user.permissions || []).includes(perm));
window.addEventListener("vw-logout", () => useAuth.setState({ user: null }));
