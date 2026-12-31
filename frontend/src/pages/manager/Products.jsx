import { useState } from "react";
import { useFetch, Modal, Pager, Chip, useAction } from "../../components/ui.jsx";
import { useAuth, can } from "../../stores/auth.js";
import { api, post, put, del } from "../../services/api.js";
import { money, src } from "../../utils/format.js";
import { useShop } from "../../stores/shop.js";

export default function Products() {
  const user = useAuth((s) => s.user);
  const [page, setPage] = useState(1);
  const [q, setQ] = useState(""), [status, setStatus] = useState(""), [cat, setCat] = useState(""), [low, setLow] = useState(false);
  const { data, meta, error, reload } = useFetch("/products", { page, per_page: 25, q, status, category: cat, low_stock: low || undefined, sort: "name" });
  const { data: cats } = useFetch("/categories");
  const [edit, setEdit] = useState(null);
  return <>
    <div className="rowhead"><h1>Products</h1>{can(user, "products.create") && <button className="btn-y" type="button" onClick={() => setEdit({})}>Add product</button>}</div>
    <div className="toolbar">
      <input className="inp" placeholder="Search name, SKU, barcode" value={q} onChange={(e) => { setQ(e.target.value); setPage(1); }} />
      <select className="inp" value={cat} onChange={(e) => { setCat(e.target.value); setPage(1); }}><option value="">All categories</option>{cats?.map((c) => <option key={c.id} value={c.slug}>{c.parent_id ? "— " : ""}{c.name}</option>)}</select>
      <select className="inp" value={status} onChange={(e) => { setStatus(e.target.value); setPage(1); }}><option value="">Any status</option><option value="active">Active</option><option value="draft">Draft</option><option value="archived">Archived</option></select>
      <label className="chk" style={{ display: "flex", gap: 6, alignItems: "center" }}><input type="checkbox" checked={low} onChange={(e) => setLow(e.target.checked)} /> Low stock only</label>
    </div>
    {error && <p className="err">{error}</p>}
    <div className="tblwrap"><table className="tbl">
      <thead><tr><th></th><th>Product</th><th>SKU</th><th>Category</th><th className="num">Price</th><th className="num">Cost</th><th className="num">Margin</th><th className="num">Stock</th><th>Status</th><th></th></tr></thead>
      <tbody>{data?.map((p) => (
        <tr key={p.id}>
          <td>{p.images[0] ? <img src={src(p.images[0].url)} alt="" /> : null}</td>
          <td>{p.name}<br /><span className="brandl">{p.brand}{!p.is_listed ? " · hidden scent" : ""}</span></td>
          <td>{p.sku}</td><td>{p.category_name}</td>
          <td className="num">{money(p.price)}{p.compare_at_price ? <><br /><s className="list">{money(p.compare_at_price)}</s></> : null}</td>
          <td className="num">{p.purchase_price != null ? money(p.purchase_price) : "—"}</td>
          <td className="num">{p.margin_percent != null ? p.margin_percent + "%" : "—"}</td>
          <td className="num">{p.stock == null ? "—" : p.stock <= p.low_stock_threshold ? <b style={{ color: "var(--deal)" }}>{p.stock}</b> : p.stock}</td>
          <td><Chip s={p.status} /></td>
          <td>{(can(user, "products.update") || can(user, "products.price")) && <button className="linkbtn" type="button" onClick={() => setEdit(p)}>Edit</button>}</td>
        </tr>))}</tbody>
    </table></div>
    <Pager meta={meta} page={page} setPage={setPage} />
    {edit && <ProductForm p={edit} cats={cats || []} onClose={() => setEdit(null)} onSaved={() => { setEdit(null); reload(); useShop.getState().loadProducts(); }} />}
  </>;
}

function ProductForm({ p, cats, onClose, onSaved }) {
  const user = useAuth((s) => s.user);
  const isNew = !p.id;
  const canPrice = can(user, "products.price") || (isNew && can(user, "products.create"));
  const canInfo = isNew || can(user, "products.update");
  const { data: suppliers } = useFetch(can(user, "suppliers.view") || can(user, "suppliers.manage") ? "/suppliers" : null);
  const [f, setF] = useState({
    name: p.name || "", sku: p.sku || "", barcode: p.barcode || "", brand: p.brand || "", description: p.description || "", category_id: p.category_id || cats[0]?.id || "",
    supplier_id: p.supplier_id || 0, purchase_price: p.purchase_price ?? 0, selling_price: p.selling_price ?? "", sale_price: p.sale_price ?? "", status: p.status || "active",
    is_listed: p.is_listed ?? true, is_dubai: p.is_dubai ?? false, promo_group: p.promo_group || "", low_stock_threshold: p.low_stock_threshold ?? 3, track_inventory: p.track_inventory ?? true, initial_stock: 0,
  });
  const [images, setImages] = useState(p.images || []);
  const [run, busy, error] = useAction();
  const set = (k) => (e) => setF({ ...f, [k]: e.target.type === "checkbox" ? e.target.checked : e.target.value });
  const save = (e) => {
    e.preventDefault();
    run(async () => {
      const body = {};
      if (canInfo) Object.assign(body, { name: f.name, sku: f.sku || undefined, barcode: f.barcode, brand: f.brand, description: f.description, category_id: +f.category_id, supplier_id: +f.supplier_id,
        status: f.status, is_listed: f.is_listed, is_dubai: f.is_dubai, promo_group: f.promo_group, low_stock_threshold: +f.low_stock_threshold, track_inventory: f.track_inventory });
      if (canPrice) { Object.assign(body, { purchase_price: +f.purchase_price, selling_price: +f.selling_price }); if (f.sale_price === "" || f.sale_price === null) body.clear_sale_price = true; else body.sale_price = +f.sale_price; }
      if (isNew) { body.initial_stock = +f.initial_stock; await post("/products", body); } else await put(`/products/${p.id}`, body);
      onSaved();
    });
  };
  const upload = (file) => run(async () => { const fd = new FormData(); fd.append("file", file); const r = await api.post(`/products/${p.id}/images`, fd); setImages([...images, r.data.data]); });
  const removeImg = (id) => run(async () => { await del(`/products/${p.id}/images/${id}`); setImages(images.filter((i) => i.id !== id)); });
  const archive = () => run(async () => { if (!confirm("Archive or delete this product?")) return; await del(`/products/${p.id}`); onSaved(); });
  return (
    <Modal title={isNew ? "Add product" : "Edit product"} onClose={onClose}>
      <form className="form" onSubmit={save}>
        <fieldset disabled={!canInfo} style={{ border: 0, padding: 0, margin: 0, display: "contents" }}>
          <label>Name<input required value={f.name} onChange={set("name")} /></label>
          <div className="row2"><label>SKU<input value={f.sku} placeholder="auto" onChange={set("sku")} /></label><label>Barcode<input value={f.barcode} onChange={set("barcode")} /></label></div>
          <div className="row2"><label>Brand<input value={f.brand} onChange={set("brand")} /></label>
            <label>Category<select value={f.category_id} onChange={set("category_id")}>{cats.map((c) => <option key={c.id} value={c.id}>{c.parent_id ? "— " : ""}{c.name}</option>)}</select></label></div>
          <label>Description<textarea value={f.description} onChange={set("description")} /></label>
          <div className="row2">
            <label>Status<select value={f.status} onChange={set("status")}><option value="active">Active</option><option value="draft">Draft</option><option value="archived">Archived</option></select></label>
            <label>Promotion<select value={f.promo_group} onChange={set("promo_group")}><option value="">None</option><option value="magnet_b5g1">Magnets: Buy 5, Get 1 Free</option><option value="value_3for24">Value perfumes: 3 for $24</option></select></label>
          </div>
          <div className="row2"><label>Low-stock alert at<input type="number" min="0" value={f.low_stock_threshold} onChange={set("low_stock_threshold")} /></label>
            {suppliers && <label>Supplier<select value={f.supplier_id} onChange={set("supplier_id")}><option value={0}>None</option>{suppliers.map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}</select></label>}</div>
          <label className="chk"><input type="checkbox" checked={f.is_listed} onChange={set("is_listed")} /> Show in the shop grid</label>
          <label className="chk"><input type="checkbox" checked={f.is_dubai} onChange={set("is_dubai")} /> Original Dubai perfume</label>
          <label className="chk"><input type="checkbox" checked={f.track_inventory} onChange={set("track_inventory")} /> Track stock</label>
        </fieldset>
        <fieldset disabled={!canPrice} style={{ border: 0, padding: 0, margin: 0, display: "contents" }}>
          <div className="row2"><label>Selling price ($)<input required type="number" step="0.01" min="0" value={f.selling_price} onChange={set("selling_price")} /></label>
            <label>Sale price ($, optional)<input type="number" step="0.01" min="0" value={f.sale_price ?? ""} onChange={set("sale_price")} /></label></div>
          <label>Purchase price / cost ($)<input type="number" step="0.01" min="0" value={f.purchase_price} onChange={set("purchase_price")} /></label>
        </fieldset>
        {!canPrice && <p className="note">Prices can only be changed by staff with price permission.</p>}
        {isNew && f.track_inventory && <label>Opening stock<input type="number" min="0" value={f.initial_stock} onChange={set("initial_stock")} /></label>}
        {!isNew && canInfo && <div>
          <b style={{ fontSize: 13 }}>Images</b>
          <div style={{ display: "flex", gap: 8, flexWrap: "wrap", margin: "6px 0" }}>{images.map((i) => (
            <div key={i.id} style={{ textAlign: "center" }}><img src={src(i.url)} alt="" style={{ width: 72, height: 72, objectFit: "cover", borderRadius: 4 }} /><br /><button type="button" className="linkbtn" onClick={() => removeImg(i.id)}>Remove</button></div>))}</div>
          <input type="file" accept="image/jpeg,image/png,image/webp" onChange={(e) => e.target.files[0] && upload(e.target.files[0])} />
        </div>}
        {error && <p className="err">{error}</p>}
        <div style={{ display: "flex", gap: 8 }}>
          <button className="btn-y" type="submit" disabled={busy}>{busy ? "Saving…" : "Save"}</button>
          {!isNew && can(user, "products.delete") && <button className="btn ghost" type="button" onClick={archive}>Archive / delete</button>}
        </div>
      </form>
    </Modal>
  );
}
