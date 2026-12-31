import { useEffect, useState } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { useShop } from "../stores/shop.js";
import { storeStatus } from "../utils/hours.js";

const scrollId = (id) => {
  if (id === "top") return window.scrollTo({ top: 0, behavior: "smooth" });
  document.getElementById(id)?.scrollIntoView();
};

/** Navigation that behaves like the original single page, from any route. */
export function useStoreNav() {
  const nav = useNavigate(), loc = useLocation();
  const resetF = useShop((s) => s.resetF);
  const goto = (id) => {
    if (loc.pathname !== "/") { nav("/"); setTimeout(() => scrollId(id), 60); } else scrollId(id);
  };
  /** Same filter shortcuts as the original data-f attributes. */
  const applyF = (f) => {
    const p = {};
    if (f.startsWith("cat:")) p.cat = f.slice(4);
    else if (f === "deals") p.deal = true;
    else if (f.startsWith("q:")) p.q = f.slice(2);
    else if (f.startsWith("brand:")) p.brands = [f.slice(6)];
    else if (f.startsWith("price:")) p.pr = f.slice(6) + "-999";
    resetF(p);
    goto("shop");
  };
  return { goto, applyF };
}

export function useStatus() {
  const [st, setSt] = useState(storeStatus);
  useEffect(() => { const t = setInterval(() => setSt(storeStatus()), 60000); return () => clearInterval(t); }, []);
  return st;
}
