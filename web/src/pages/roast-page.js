export function roastPage(model) {
  const batch = model.batch;
  return `
    <div class="topbar"><div><div class="eyebrow">04 / process</div><h1>过程记录</h1><p class="subtle">用节点记录替代“凭感觉”，让下一次调整有迹可循。</p></div></div>
    <div class="grid two"><section class="card"><div class="section-head"><h2>${batch?.name ?? "选择批次"}</h2><span class="status warn">${batch?.status ?? "—"}</span></div>
      <form class="form" data-form="checkpoint"><label>阶段<select name="stage"><option value="charge">Charge 投豆</option><option value="yellow">Yellow 转黄</option><option value="first_crack">First Crack 一爆</option><option value="drop">Drop 出豆</option></select></label><div class="form-row"><label>秒数<input name="seconds" type="number" value="300"></label><label>豆温<input name="temperature" type="number" value="198"></label></div><label>当前重量<input name="weight" type="number" value="430"></label><label>备注<textarea name="note" rows="3" placeholder="记录香气、火力或现场异常"></textarea></label><button class="button">保存节点</button></form>
    </section><section class="card"><h2>过程提示</h2><p class="subtle">系统需要 charge、yellow、first_crack 和 drop 四个关键节点才能形成完整过程证据。</p><div class="notice">所有节点会关联当前批次，并参与失重率和质量判定。</div></section></div>`;
}
