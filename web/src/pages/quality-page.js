export function qualityPage(model) {
  const pending = model.pending ?? [];
  return `
    <div class="topbar"><div><div class="eyebrow">07 / quality gate</div><h1>质量闸门</h1><p class="subtle">把规则失败变成明确的下一步，而不是一句模糊的“感觉不对”。</p></div></div>
    <div class="grid two"><section class="card"><div class="section-head"><h2>待处理结果</h2><span class="subtle">${pending.length} 条</span></div>${pending.length ? pending.map(item => `<div class="timeline-item" style="margin-bottom:10px"><strong>${item.batch_id}</strong><br><span class="status bad">${item.status}</span><p>${item.reasons?.join("；") || "等待复核"}</p><button class="button secondary" data-batch="${item.batch_id}">打开批次</button></div>`).join("") : `<div class="empty">当前没有待复测质量结果。</div>`}</section><section class="card"><h2>闸门组成</h2><p class="subtle">完整过程节点、目标失重率、不同杯测员、评分差异和缺陷严重度共同决定质量结果。</p><div class="notice">质量结果会保留规则版本和输入依据。</div></section></div>`;
}
