import { useCallback, useEffect, useState } from "react";
import { get, errMsg } from "../services/api.js";

/** Loads an API resource; reloads when the url or params change. */
export function useFetch(url, params) {
  const key = JSON.stringify(params || {});
  const [state, set] = useState({ data: null, meta: null, error: "", loading: true });
  const load = useCallback(async () => {
    if (!url) return;
    set((s) => ({ ...s, loading: true, error: "" }));
    try { const r = await get(url, params); set({ data: r.data, meta: r.meta, error: "", loading: false }); }
    catch (e) { set({ data: null, meta: null, error: errMsg(e), loading: false }); }
  }, [url, key]); // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => { load(); }, [load]);
  return { ...state, reload: load };
}

export function Modal({ title, onClose, children }) {
  useEffect(() => { const k = (e) => e.key === "Escape" && onClose(); document.addEventListener("keydown", k); return () => document.removeEventListener("keydown", k); }, [onClose]);
  return (
    <div className="dlg" role="dialog" aria-label={title}>
      <div className="shade" onClick={onClose} />
      <div className="box"><button className="x" type="button" aria-label="Close" onClick={onClose}>×</button><h2>{title}</h2>{children}</div>
    </div>
  );
}

export function Pager({ meta, page, setPage }) {
  if (!meta || meta.total <= meta.per_page) return null;
  const pages = Math.ceil(meta.total / meta.per_page);
  return (
    <div className="pager"><span>{meta.total} total</span>
      <button type="button" disabled={page <= 1} onClick={() => setPage(page - 1)}>‹ Prev</button>
      <span>Page {page} of {pages}</span>
      <button type="button" disabled={page >= pages} onClick={() => setPage(page + 1)}>Next ›</button>
    </div>
  );
}

const TONE = { paid: "g", completed: "g", delivered: "g", succeeded: "g", active: "g", answered: "g", fulfilled: "g", ready: "b", processing: "b", shipped: "b", out_for_delivery: "b", preparing: "b",
  pending: "y", unpaid: "y", open: "y", draft: "y", partially_refunded: "y", unfulfilled: "y", cancelled: "r", refunded: "r", failed: "r", archived: "r", returned: "r", inactive: "r" };
export const Chip = ({ s }) => <span className={"chip " + (TONE[s] || "")}>{String(s ?? "").replace(/_/g, " ")}</span>;

export const date = (d) => (d ? new Date(d).toLocaleString("en-US", { dateStyle: "medium", timeStyle: "short" }) : "");
export const day = (d) => (d ? new Date(d).toLocaleDateString("en-US", { dateStyle: "medium" }) : "");

export function Bars({ points, value = "revenue" }) {
  const max = Math.max(1, ...points.map((p) => p[value]));
  return <div className="bars">{points.map((p) => <div key={p.period} style={{ height: `${(p[value] / max) * 100}%` }} data-t={`${p.period}: $${p[value].toFixed(2)}`} />)}</div>;
}

/** Small async-action helper: returns [run, busy, error, setError]. */
export function useAction() {
  const [busy, setBusy] = useState(false), [error, setError] = useState("");
  const run = async (fn) => { setBusy(true); setError(""); try { return await fn(); } catch (e) { setError(errMsg(e)); return undefined; } finally { setBusy(false); } };
  return [run, busy, error, setError];
}
