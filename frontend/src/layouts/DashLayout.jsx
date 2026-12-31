import { NavLink, Outlet, Link, useNavigate } from "react-router-dom";
import { useAuth, can } from "../stores/auth.js";

// Same header/sub-nav structure and colours as the storefront (storefront.css .top/.bar/.sub).
const NAV = [
  ["", "Dashboard", "dashboard.view"], ["products", "Products", "products.view"], ["inventory", "Inventory", "inventory.view"],
  ["orders", "Orders", "orders.view"], ["sales", "Sales", "sales.view"], ["customers", "Customers", "customers.view"],
  ["support", "Support", "support.manage"], ["reports", "Reports", "reports.view"], ["users", "Users", "users.manage"],
  ["roles", "Permissions", "roles.manage"], ["settings", "Settings", "settings.manage"], ["audit", "Audit log", "audit.view"],
];

export default function DashLayout({ base }) {
  const { user, logout } = useAuth();
  const nav = useNavigate();
  return (
    <div className="dash">
      <header className="top">
        <div className="bar">
          <Link className="brand" to={base}>Vartique <b>World</b></Link>
          <span className="tag">{user.role === "ADMIN" ? "Admin" : "Manager"}</span>
          <div style={{ flex: 1 }} />
          <Link className="hb hide-s" to="/"><small>Storefront</small><strong>View store</strong></Link>
          <span className="hb"><small>Signed in as</small><strong>{user.first_name || user.email}</strong></span>
          <button className="hb" type="button" onClick={async () => { await logout(); nav("/login"); }}><small>Done?</small><strong>Sign out</strong></button>
        </div>
        <nav className="sub" aria-label="Dashboard">
          {NAV.filter(([, , p]) => can(user, p)).map(([to, label]) => (
            <NavLink key={to} to={to ? `${base}/${to}` : base} end={!to} className={({ isActive }) => (isActive ? "active" : undefined)}>{label}</NavLink>))}
        </nav>
      </header>
      <main className="wrap page"><Outlet /></main>
      <div className="base">© Vartique World LLC · Springfield, VA</div>
    </div>
  );
}

/** Hides a module the signed-in staff member has no permission for. */
export function Perm({ p, children }) {
  const user = useAuth((s) => s.user);
  if (!can(user, p)) return <div className="panelx"><h2>Not available</h2><p className="lead">Your account does not have access to this section. Ask an admin if you need it.</p></div>;
  return children;
}
