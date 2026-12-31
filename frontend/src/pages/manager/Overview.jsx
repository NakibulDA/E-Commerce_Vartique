import { Link } from "react-router-dom";
import { useFetch, Bars, Chip } from "../../components/ui.jsx";
import { useAuth, can } from "../../stores/auth.js";
import { money } from "../../utils/format.js";

const K = ({ label, value, sub }) => <div className="kpi"><small>{label}</small><b>{value}</b>{sub ? <span>{sub}</span> : null}</div>;

/** Admin and manager dashboard. Financial figures appear only with reports.financial. */
export default function Overview({ base }) {
  const user = useAuth((s) => s.user);
  const fin = can(user, "reports.financial");
  const { data: d, error } = useFetch("/reports/dashboard");
  const { data: daily } = useFetch(can(user, "sales.view") ? "/sales/daily" : null);
  if (error) return <p className="err">{error}</p>;
  if (!d) return <p className="lead">Loading dashboard…</p>;
  const t = d.today, m = d.month;
  return <>
    <h1>{user.role === "ADMIN" ? "Store overview" : "Today at the store"}</h1>
    <p className="lead">Hello {user.first_name}, here is how Vartique World is doing.</p>
    <div className="kpis">
      <K label="Today's sales" value={money(t.revenue)} sub={`${t.orders} orders`} />
      {daily && <div className="kpi"><small>Daily target {money(daily.target)}</small><b>{Math.round(daily.progress_percent)}%</b><div className="meter"><i style={{ width: Math.min(100, daily.progress_percent) + "%" }} /></div></div>}
      <K label="This month" value={money(m.revenue)} sub={`${m.orders} orders · avg ${money(m.average_order)}`} />
      {fin && <K label="Gross profit (month)" value={money(m.gross_profit)} sub={`${m.margin_percent}% margin`} />}
      {user.role === "ADMIN" && <K label="Revenue (year)" value={money(d.year.revenue)} sub={`${d.year.orders} orders`} />}
      <K label="Open orders" value={d.counts.open_orders} sub={`${d.counts.ready_for_pickup} ready for pickup`} />
      <K label="Customers" value={d.counts.customers} />
      <K label="Products" value={d.counts.products} sub={`${d.counts.low_stock} low · ${d.counts.out_of_stock} out of stock`} />
      {fin && d.inventory_value && <K label="Inventory value" value={money(d.inventory_value.cost_value)} sub={`retail ${money(d.inventory_value.retail_value)} · ${d.inventory_value.units} units`} />}
      {d.counts.open_tickets > 0 && <K label="Open support tickets" value={d.counts.open_tickets} />}
    </div>
    <div className="grid2">
      <section className="panelx" style={{ marginTop: 0 }}>
        <div className="rowhead"><h2>Sales, last 30 days</h2><Link to={`${base}/reports`}>Reports</Link></div>
        {d.daily_trend.length ? <Bars points={d.daily_trend} /> : <p className="lead">No sales in this period yet.</p>}
        {d.monthly_trend.length > 1 && <><h3 style={{ fontSize: 14, margin: "14px 0 0" }}>Monthly trend</h3><Bars points={d.monthly_trend} /></>}
      </section>
      <section className="panelx" style={{ marginTop: 0 }}>
        <div className="rowhead"><h2>Low stock</h2><Link to={`${base}/inventory?low=1`}>Inventory</Link></div>
        {d.low_stock_items.length ? <table className="tbl"><tbody>{d.low_stock_items.map((i) => (
          <tr key={i.product_id}><td>{i.name}<br /><span className="brandl">{i.sku}</span></td><td className="num">{i.quantity === 0 ? <Chip s="out of stock" /> : <b>{i.quantity} left</b>}</td></tr>))}</tbody></table>
          : <p className="ok">All products are above their low-stock level.</p>}
      </section>
      <section className="panelx" style={{ marginTop: 0 }}>
        <h2>Best sellers (30 days)</h2>
        {d.best_sellers.length ? <table className="tbl"><tbody>{d.best_sellers.map((s) => (
          <tr key={s.product_id}><td>{s.name}</td><td className="num">{s.units} sold</td><td className="num">{money(s.revenue)}</td></tr>))}</tbody></table> : <p className="lead">No sales yet.</p>}
      </section>
      {fin && <section className="panelx" style={{ marginTop: 0 }}>
        <h2>This month</h2>
        <table className="tbl"><tbody>
          <tr><td>Revenue (before tax)</td><td className="num">{money(m.revenue)}</td></tr>
          <tr><td>Cost of goods</td><td className="num">{money(m.cost)}</td></tr>
          <tr><td>Gross profit</td><td className="num">{money(m.gross_profit)}</td></tr>
          <tr><td>Expenses</td><td className="num">{money(d.month_expenses)}</td></tr>
          <tr><td>Refunds</td><td className="num">{money(m.refunds)}</td></tr>
          <tr><td>Sales tax collected</td><td className="num">{money(m.tax)}</td></tr>
        </tbody></table>
      </section>}
    </div>
  </>;
}
