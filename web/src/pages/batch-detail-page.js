import { statusPill, scoreBar } from "../components/status-pill.js";

export function batchDetailPage(model) {
  const batch = model.batch;
  const process = model.process ?? { checkpoints: [] };
  const quality = model.quality;
  if (!batch) return `<div class="loading">正在读取批次详情…</div>`;
  return `
    <div class="topbar"><div><div class="eyebrow">03 / batch detail</div><h1>${batch.name}</h1><p class="subtle">${batch.bean?.origin ?? ""} · ${batch.bean?.process ?? ""} · ${batch.id}</p></div><div>${statusPill(batch.status)}</div></div>
    <div class="grid two">
      <section class="card"><div class="section-head"><h2>烘焙过程</h2><button class="button secondary" data-action="checkpoint">记录节点</button></div>
        <div class="timeline">${process.checkpoints?.length ? process.checkpoints.map(point => `<div class="timeline-item"><strong>${point.stage}</strong><br><span>${point.seconds}s · ${point.bean_temperature}°C · ${point.weight}g</span><br><small>${point.note || "没有附加备注"}</small></div>`).join("") : `<div class="empty">尚未记录烘焙节点。</div>`}</div>
      </section>
      <section class="card"><div class="section-head"><h2>质量判定</h2><button class="button secondary" data-action="evaluate">运行预检</button></div>
        ${quality ? `<div class="notice">${quality.status === "approved" ? "这批样本通过了当前质量闸门。" : "这批样本需要继续复核。"}</div><p class="subtle">综合分</p><h2>${Number(quality.score).toFixed(1)} / 60</h2>${scoreBar(quality.score)}<p class="subtle">失重率 ${Number(quality.weight_loss).toFixed(2)}% · 缺陷 ${quality.defect_count} 个</p>${quality.reasons?.map(reason => `<div class="error">${reason}</div>`).join("") ?? ""}` : `<div class="empty">杯测完成后才会有质量判定。</div>`}
      </section>
    </div>
    <section class="card" style="margin-top:16px"><div class="section-head"><h2>下一步</h2><span class="subtle">根据状态执行</span></div><div class="grid stats">
      <button class="button secondary" data-action="cupping">提交杯测意见</button><button class="button secondary" data-action="audit">查看审计链</button><button class="button secondary" data-action="batches">返回批次列表</button>
    </div></section>`;
}
