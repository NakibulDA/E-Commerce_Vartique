import { useEffect } from "react";
import { Routes, Route } from "react-router-dom";
import StoreLayout from "./layouts/StoreLayout.jsx";
import Home from "./pages/customer/Home.jsx";
import { useShop } from "./stores/shop.js";
import { useAuth } from "./stores/auth.js";

export default function App() {
  const loadProducts = useShop((s) => s.loadProducts);
  const init = useAuth((s) => s.init);
  useEffect(() => { loadProducts(); init(); }, [loadProducts, init]);
  return (
    <Routes>
      <Route element={<StoreLayout />}>
        <Route path="/" element={<Home />} />
      </Route>
    </Routes>
  );
}
