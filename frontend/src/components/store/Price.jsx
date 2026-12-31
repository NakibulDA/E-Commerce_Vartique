import { money, pct } from "../../utils/format.js";

export const Amt = ({ n }) => { const [d, c] = Number(n).toFixed(2).split("."); return <span className="amt"><sup>$</sup>{d}<sup>{c}</sup></span>; };

export function PriceBlock({ p }) {
  return <>
    <div className="pr">{p.was ? <span className="off">-{pct(p)}%</span> : null}<Amt n={p.price} /></div>
    {p.was ? <div className="list">List: <s>{money(p.was)}</s></div> : null}
  </>;
}
