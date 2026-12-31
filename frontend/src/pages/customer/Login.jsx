import { useState } from "react";
import { Link, Navigate, useLocation, useNavigate } from "react-router-dom";
import { useAuth } from "../../stores/auth.js";
import { useShop } from "../../stores/shop.js";
import { home } from "../../routes/guards.jsx";
import { errMsg, get, post } from "../../services/api.js";

/** Merges the wishlist saved in this browser with the customer's account wishlist. */
export async function syncWishlist() {
  try {
    const local = useShop.getState().wish;
    const r = await get("/me/wishlist");
    const remote = r.data.map((w) => w.product_id);
    for (const id of local.filter((x) => !remote.includes(x))) await post("/me/wishlist", { product_id: id });
    useShop.getState().setWish([...new Set([...remote, ...local])]);
  } catch { /* wishlist stays local */ }
}

export default function Login() {
  const { user, login, register } = useAuth();
  const nav = useNavigate(), loc = useLocation();
  const [mode, setMode] = useState("login");
  const [f, setF] = useState({ email: "", password: "", first_name: "", last_name: "", phone: "" });
  const [err, setErr] = useState(""), [busy, setBusy] = useState(false);
  if (user) return <Navigate to={loc.state?.from || home(user)} replace />;
  const set = (k) => (e) => setF({ ...f, [k]: e.target.value });
  const submit = async (e) => {
    e.preventDefault(); setBusy(true); setErr("");
    try {
      const u = mode === "login" ? await login(f.email, f.password) : await register(f);
      if (u.role === "CUSTOMER") await syncWishlist();
      nav(loc.state?.from || home(u), { replace: true });
    } catch (e2) { setErr(errMsg(e2)); } finally { setBusy(false); }
  };
  return (
    <main className="wrap page">
      <div className="cols-auth">
        <section className="panelx" style={{ marginTop: 0 }}>
          <h2>{mode === "login" ? "Sign in" : "Create your account"}</h2>
          <p className="note">{mode === "login" ? "Customers and store staff sign in here." : "Track orders, save addresses and keep a wish list."}</p>
          <form className="form" onSubmit={submit}>
            {mode === "register" && <div className="row2"><label>First name<input required autoComplete="given-name" value={f.first_name} onChange={set("first_name")} /></label><label>Last name<input autoComplete="family-name" value={f.last_name} onChange={set("last_name")} /></label></div>}
            <label>Email<input required type="email" autoComplete="email" value={f.email} onChange={set("email")} /></label>
            {mode === "register" && <label>Phone<input type="tel" autoComplete="tel" value={f.phone} onChange={set("phone")} /></label>}
            <label>Password{mode === "register" ? " (at least 8 characters)" : ""}<input required minLength={mode === "register" ? 8 : undefined} type="password" autoComplete={mode === "login" ? "current-password" : "new-password"} value={f.password} onChange={set("password")} /></label>
            {err && <p className="err">{err}</p>}
            <button className="btn-y" type="submit" disabled={busy}>{busy ? "Please wait…" : mode === "login" ? "Sign in" : "Create account"}</button>
          </form>
          <p className="note" style={{ marginTop: 12 }}>{mode === "login" ? <>New to Vartique World? <button className="linkbtn" type="button" onClick={() => setMode("register")}>Create an account</button></> : <>Already have an account? <button className="linkbtn" type="button" onClick={() => setMode("login")}>Sign in</button></>}</p>
        </section>
        <section className="panelx" style={{ marginTop: 0 }}>
          <h2>Ordered as a guest?</h2>
          <p className="note">You can check your order status with your order number and the email or phone you used.</p>
          <p><Link to="/track">Track an order</Link></p>
        </section>
      </div>
    </main>
  );
}
