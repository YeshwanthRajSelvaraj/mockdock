import React, {useState} from "react";
import {createRoot} from "react-dom/client";
import sample from "./sample.json";

function analyze(doc) {
  if (Array.isArray(doc) && doc.length === 1) doc = doc[0];
  const stack = [[doc?.Plan, 0]], rows = [];
  while (stack.length) {
    const [node, depth] = stack.pop();
    if (typeof node?.["Node Type"] !== "string") throw Error("Expected one PostgreSQL EXPLAIN JSON plan.");
    if (rows.length >= 2000) throw Error("Use the CLI for more than 2,000 nodes.");
    const loops = node["Actual Loops"] ?? 1, actual = node["Actual Rows"];
    const plan = node["Plan Rows"], ms = node["Actual Total Time"];
    rows.push({name:node["Node Type"],depth,actual,plan,
      ratio:actual != null && plan && loops ? actual / plan : null,
      time:ms == null ? null : ms * loops});
    for (const child of [...(node.Plans ?? [])].reverse()) stack.push([child,depth+1]);
  }
  return rows;
}

function Viewer() {
  const initial = JSON.stringify(sample,null,2);
  const [text,setText] = useState(initial);
  const [sorted,setSorted] = useState(false);
  let rows = [], error;
  try { rows = analyze(JSON.parse(text)); } catch(e) { error = e.message; }
  const max = Math.max(.001,...rows.map(r=>r.time??0));
  if(sorted) rows.sort((a,b)=>(b.time??-1)-(a.time??-1));
  return <div className="grid">
    <section><h2>PostgreSQL plan</h2>
      <textarea aria-label="Plan" rows="17" value={text} onChange={e=>setText(e.target.value)}/>
      <button onClick={()=>setText(initial)}>Reset sample</button>
    </section>
    <section><h2>Operators</h2>
      <label><input type="checkbox" checked={sorted} onChange={()=>setSorted(!sorted)}/> Sort by inclusive time</label>
      {error && <p role="alert">{error}</p>}
      {rows.map((r,i)=><div key={i} style={{marginLeft:sorted?0:Math.min(5,r.depth)*12,padding:"14px 0"}}>
        <strong>{r.name}</strong> · {r.time==null?"No timing":r.time.toFixed(2)+" ms"}
        <div className="bar" style={{width:100*(r.time??0)/max+"%",marginTop:7}}/>
        <small>{String(r.actual??"—")} actual / {String(r.plan??"—")} estimated rows {r.ratio!=null?" · "+r.ratio.toFixed(2)+"×":""}</small>
      </div>)}
      <small>Times include children and all loops. Do not add the bars together.</small>
    </section>
  </div>;
}
createRoot(document.getElementById("app")).render(<Viewer/>);
