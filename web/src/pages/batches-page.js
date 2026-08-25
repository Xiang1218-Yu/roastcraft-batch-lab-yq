import { statusPill } from "../components/status-pill.js";

export function batchesPage(batches = []) {
  return `
    <div class="topbar"><div><div class="eyebrow">02 / batches</div><h1>批次档案</h1><p class="subtle">每一批咖啡都保留自己的工艺语境和后续判断。</p></div><button class="button" data-action="new-batch">建立批次</button></div>
    <section class="card"><div class="section-head"><h2>全部批次</h2><span class="subtle">${batches.length} 个记录</span></div>
    ${batches.length ? `<table class="table"><thead><tr><th>名称</th><th>产地 / 处理</th><th>投豆量</th><th>状态</th><th></th></tr></thead><tbody>${batches.map(batch => `<tr><td><strong>${batch.name}</strong><br><small class="subtle">${batch.id}</small></td><td>${batch.bean?.origin ?? "—"} / ${batch.bean?.process ?? "—"}</td><td>${batch.input_weight}g</td><td>${statusPill(batch.status)}</td><td><button class="button secondary" data-batch="${batch.id}">打开</button></td></tr>`).join("")}</tbody></table>` : `<div class="empty">暂无批次档案，请创建第一批烘焙样本。</div>`}</section>`;
}
