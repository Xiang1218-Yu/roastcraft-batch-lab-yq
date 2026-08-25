export function cuppingPage(model) {
  const batch = model.batch;
  return `
    <div class="topbar"><div><div class="eyebrow">05 / cupping</div><h1>杯测复核</h1><p class="subtle">至少两名不同杯测员，才能让主观感受变成可讨论的证据。</p></div></div>
    <div class="grid two"><section class="card"><div class="section-head"><h2>${batch?.name ?? "当前批次"}</h2><span class="subtle">批次状态：${batch?.status ?? "—"}</span></div>
      <form class="form" data-form="cupping"><label>杯测员<input name="taster" placeholder="例如：Lin"></label><div class="form-row"><label>香气<input name="aroma" type="number" min="0" max="10" value="8"></label><label>风味<input name="flavor" type="number" min="0" max="10" value="8"></label></div><div class="form-row"><label>酸质<input name="acidity" type="number" min="0" max="10" value="8"></label><label>醇厚<input name="body" type="number" min="0" max="10" value="7"></label></div><div class="form-row"><label>余韵<input name="aftertaste" type="number" min="0" max="10" value="8"></label><label>甜感<input name="sweetness" type="number" min="0" max="10" value="8"></label></div><label>风味词<input name="aromas" placeholder="柑橘, 焦糖, 莓果"></label><label>备注<textarea name="notes" rows="3"></textarea></label><button class="button">提交杯测</button></form>
    </section><section class="card"><h2>复核准入</h2><p class="subtle">同一杯测场次中同一人员只能提交一次。两名不同杯测员完成提交后，系统才会允许质量闸门运行。</p><div class="notice">严重缺陷会直接阻断合格结论。</div></section></div>`;
}
