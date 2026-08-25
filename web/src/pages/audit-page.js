export function auditPage(entries = [], batchId = "") {
  return `
    <div class="topbar"><div><div class="eyebrow">08 / audit</div><h1>审计链</h1><p class="subtle">${batchId || "选择一个批次"} 的状态变化与规则证据。</p></div></div>
    <section class="card"><div class="timeline">${entries.length ? entries.map(entry => `<div class="timeline-item"><strong>${entry.action}</strong><br><small>${entry.actor} · ${new Date(entry.created_at).toLocaleString()}</small><p>${entry.before || "—"} → ${entry.after || "—"}</p><small>${Object.entries(entry.details || {}).map(([key, value]) => `${key}: ${value}`).join(" · ")}</small></div>`).join("") : `<div class="empty">这个批次还没有可展示的审计事件。</div>`}</div></section>`;
}
