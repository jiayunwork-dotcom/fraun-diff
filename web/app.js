"use strict";
const $ = (id) => document.getElementById(id);
function showError(msg) { $("err-text").textContent = msg; $("err-panel").hidden = false; }
function hideError() { $("err-panel").hidden = true; }
function fill(rows) {
  const tb = $("out-table"); tb.innerHTML = "";
  for (const [k,v] of rows) { const tr = document.createElement("tr"); tr.innerHTML = "<td>"+k+"</td><td>"+v+"</td>"; tb.appendChild(tr); }
}
async function loadExample() {
  hideError();
  try {
    const resp = await fetch("/api/example"); const data = await resp.json();
    if (!resp.ok) throw new Error(data.error || "示例失败");
    $("body").value = JSON.stringify(data, null, 2);
    $("hint").textContent = "已加载 HeNe 单缝算例。";
  } catch (e) { showError(String(e)); }
}
async function runPattern() {
  hideError();
  try {
    const resp = await fetch("/api/pattern", { method:"POST", headers:{"Content-Type":"application/json"}, body: $("body").value });
    const data = await resp.json();
    if (!resp.ok) throw new Error(data.error || "HTTP "+resp.status);
    $("out-panel").hidden = false;
    fill([
      ["类型", data.kind],
      ["零点 sinθ", data.zero_sin.toPrecision(6)],
      ["零点角 rad", data.zero_theta.toPrecision(6)],
      ["屏上 y", data.line_y.toPrecision(6)],
      ["I(0)", String(data.i0)]
    ]);
  } catch (e) { showError(String(e)); }
}
$("btn-example").addEventListener("click", loadExample);
$("btn-run").addEventListener("click", runPattern);
