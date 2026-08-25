import { statusPill, scoreBar } from "../components/status-pill.js";

export function dashboardPage(model) {
  const workspace = model.workspace ?? {};
  const counts = workspace.status_counts ?? {};
  const recent = workspace.recent_batches ?? [];
  return `
    <div class="topbar"><div><div class="eyebrow">01 / operations</div><h1>烘焙工作台</h1><p class="subtle">从一批豆子的第一声爆裂，到杯测桌上的最后一个判断。</p></div><button class="button" data-action="new-batch">建立新批次</button></div>
    <div class="grid stats">
      <div class="card metric"><span>当前批次</span><strong>${workspace.batch_count ?? 0}</strong><small class="subtle">正在被追踪的工艺样本</small></div>
      <div class="card metric"><span>平均杯测分</span><strong>${Number(workspace.average_score ?? 0).toFixed(1)}</strong><small class="subtle">来自已记录的质量决策</small></div>
      <div class="card metric"><span>待处理提醒</span><strong>${workspace.open_notifications ?? 0}</strong><small class="subtle">休息期或复核动作</small></div>
      <div class="card metric"><span>已发布曲线</span><strong>${workspace.published_profiles ?? 0}</strong><small class="subtle">不可变的工艺版本</small></div>
    </div>
    <div class="grid two" style="margin-top:16px">
      <section class="card"><div class="section-head"><h2>最近批次</h2><button class="button secondary" data-action="batches">查看全部</button></div>
        ${recent.length ? `<table class="table"><thead><tr><th>批次</th><th>烘焙度</th><th>状态</th><th>更新时间</th></tr></thead><tbody>${recent.map(batch => `<tr data-batch="${batch.id}"><td><strong>${batch.name}</strong><br><small class="subtle">${batch.bean?.origin ?? "未填产地"}</small></td><td>${batch.roast_level}</td><td>${statusPill(batch.status)}</td><td>${new Date(batch.updated_at).toLocaleDateString()}</td></tr>`).join("")}</tbody></table>` : `<div class="empty">还没有批次。先建立一批样本，工作台会从真实 API 读取状态。</div>`}
      </section>
      <section class="card"><div class="section-head"><h2>状态分布</h2><span class="subtle">实时</span></div>
        ${Object.entries(counts).length ? Object.entries(counts).map(([status, count]) => `<div style="margin:16px 0"><div class="section-head"><span>${statusPill(status)}</span><strong>${count}</strong></div>${scoreBar(count, Math.max(5, workspace.batch_count ?? 1))}</div>`).join("") : `<div class="empty">状态数据将在批次创建后出现。</div>`}
      </section>
    </div>`;
}
