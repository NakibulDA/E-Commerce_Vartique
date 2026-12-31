import { useEffect } from "react";
import { Routes, Route, Navigate } from "react-router-dom";
import StoreLayout from "./layouts/StoreLayout.jsx";
import DashLayout, { Perm } from "./layouts/DashLayout.jsx";
import { RequireRole } from "./routes/guards.jsx";
import Home from "./pages/customer/Home.jsx";
import Login, { syncWishlist } from "./pages/customer/Login.jsx";
import Account from "./pages/customer/Account.jsx";
import Checkout from "./pages/customer/Checkout.jsx";
import OrderStatus, { Track } from "./pages/customer/OrderStatus.jsx";
import Overview from "./pages/manager/Overview.jsx";
import Products from "./pages/manager/Products.jsx";
import Inventory from "./pages/manager/Inventory.jsx";
import Orders from "./pages/manager/Orders.jsx";
import Sales from "./pages/manager/Sales.jsx";
import Customers, { Support } from "./pages/manager/Customers.jsx";
import Reports from "./pages/manager/Reports.jsx";
import Users from "./pages/admin/Users.jsx";
import Roles from "./pages/admin/Roles.jsx";
import Settings from "./pages/admin/Settings.jsx";
import Audit from "./pages/admin/Audit.jsx";
import { useShop } from "./stores/shop.js";
import { useAuth } from "./stores/auth.js";

/** Admin and manager dashboards share modules; each module checks its permission (and the API enforces it). */
function staffRoutes(base) {
  return <>
    <Route index element={<Perm p="dashboard.view"><Overview base={base} /></Perm>} />
    <Route path="products" element={<Perm p="products.view"><Products /></Perm>} />
    <Route path="inventory" element={<Perm p="inventory.view"><Inventory /></Perm>} />
    <Route path="orders" element={<Perm p="orders.view"><Orders /></Perm>} />
    <Route path="sales" element={<Perm p="sales.view"><Sales /></Perm>} />
    <Route path="customers" element={<Perm p="customers.view"><Customers /></Perm>} />
    <Route path="support" element={<Perm p="support.manage"><Support /></Perm>} />
    <Route path="reports" element={<Perm p="reports.view"><Reports /></Perm>} />
    <Route path="users" element={<Perm p="users.manage"><Users /></Perm>} />
    <Route path="roles" element={<Perm p="roles.manage"><Roles /></Perm>} />
    <Route path="settings" element={<Perm p="settings.manage"><Settings /></Perm>} />
    <Route path="audit" element={<Perm p="audit.view"><Audit /></Perm>} />
    <Route path="*" element={<Navigate to={base} replace />} />
  </>;
}

export default function App() {
  const loadProducts = useShop((s) => s.loadProducts);
  const init = useAuth((s) => s.init);
  useEffect(() => {
    loadProducts();
    init().then(() => { if (useAuth.getState().user?.role === "CUSTOMER") syncWishlist(); });
  }, [loadProducts, init]);
  return (
    <Routes>
      <Route element={<StoreLayout />}>
        <Route path="/" element={<Home />} />
        <Route path="/login" element={<Login />} />
        <Route path="/checkout" element={<Checkout />} />
        <Route path="/order/:number" element={<OrderStatus />} />
        <Route path="/track" element={<Track />} />
        <Route path="/account" element={<RequireRole roles={["CUSTOMER"]}><Account /></RequireRole>} />
      </Route>
      <Route path="/admin" element={<RequireRole roles={["ADMIN"]}><DashLayout base="/admin" /></RequireRole>}>{staffRoutes("/admin")}</Route>
      <Route path="/manager" element={<RequireRole roles={["MANAGER"]}><DashLayout base="/manager" /></RequireRole>}>{staffRoutes("/manager")}</Route>
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}
