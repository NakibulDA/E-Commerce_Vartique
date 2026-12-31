import { Navigate, useLocation } from "react-router-dom";
import { useAuth } from "../stores/auth.js";

/** Frontend route protection (the Go API enforces every permission as well). */
export function RequireRole({ roles, children }) {
  const { user, ready } = useAuth();
  const loc = useLocation();
  if (!ready) return <div className="wrap page"><p className="lead">Loading…</p></div>;
  if (!user) return <Navigate to="/login" replace state={{ from: loc.pathname }} />;
  if (!roles.includes(user.role)) return <Navigate to={home(user)} replace />;
  return children;
}

export const home = (u) => (!u ? "/login" : u.role === "ADMIN" ? "/admin" : u.role === "MANAGER" ? "/manager" : "/account");
