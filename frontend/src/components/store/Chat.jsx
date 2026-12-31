import { useEffect, useRef, useState } from "react";
import { useShop } from "../../stores/shop.js";
import { answer, PR, UI, offerLine, CHIPS, WELCOME } from "../../utils/chatbot.js";

export default function Chat() {
  const { chat, setChat, chatQueue, add } = useShop();
  const [msgs, setMsgs] = useState([]);
  const [text, setText] = useState("");
  const box = useRef(null), input = useRef(null);
  const push = (m) => setMsgs((L) => [...L, m]);

  function ask(q, force) {
    if (!q.trim()) return;
    push({ who: "me", t: q });
    setTimeout(() => {
      const r = answer(q, force), u = UI[r.L];
      if (r.s) return push({ who: "bot", t: r.s });
      if (r.p) { push({ who: "bot", t: PR[r.L](r.p) + offerLine(r.p, r.L) }); return push({ acts: [{ label: u.add, done: u.added, fn: () => add(r.p.id) }] }); }
      push({ who: "bot", t: u.opt(r.list.length) });
      push({ acts: r.list.map((p) => ({ label: p.name.replace(/, \d+ ml$/, ""), fn: () => ask(u.pre + p.name, r.L) })) });
    }, 350);
  }

  useEffect(() => {
    if (!chat) return;
    setMsgs((L) => (L.length ? L : [{ who: "bot", t: WELCOME }]));
    input.current?.focus();
    if (chatQueue) { ask(chatQueue); useShop.setState({ chatQueue: null }); }
  }, [chat, chatQueue]); // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => { if (box.current) box.current.scrollTop = box.current.scrollHeight; }, [msgs]);

  return <>
    <button className="chatfab" type="button" onClick={() => setChat(!chat)}>Ask us anything</button>
    <section className={"chat" + (chat ? " on" : "")} aria-label="Ask Vartique World">
      <header><b>Ask Vartique World</b><button className="x" type="button" aria-label="Close chat" onClick={() => setChat(false)}>×</button></header>
      <div className="msgs" aria-live="polite" ref={box}>
        {msgs.map((m, i) => m.acts
          ? <div className="acts" key={i}>{m.acts.map((a, j) => <ActBtn key={j} a={a} />)}</div>
          : <div className={"m " + m.who} dir="auto" key={i}>{m.t}</div>)}
      </div>
      <div className="chips">{CHIPS.map((c) => <button key={c} type="button" onClick={() => ask(c)}>{c}</button>)}</div>
      <form onSubmit={(e) => { e.preventDefault(); ask(text); setText(""); }}>
        <input ref={input} placeholder="Type your question" aria-label="Your question" autoComplete="off" value={text} onChange={(e) => setText(e.target.value)} />
        <button className="btn" type="submit">Send</button>
      </form>
    </section>
  </>;
}

function ActBtn({ a }) {
  const [label, setLabel] = useState(a.label);
  return <button type="button" onClick={() => { a.fn(); if (a.done) setLabel(a.done); }}>{label}</button>;
}
