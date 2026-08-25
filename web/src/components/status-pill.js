export function statusPill(status) {
  const labels = {
    planned: ["计划中", ""],
    roasting: ["烘焙中", "warn"],
    resting: ["休息期", "warn"],
    cupping: ["杯测中", "warn"],
    review: ["待复核", "bad"],
    approved: ["已合格", ""],
    rework: ["返工", "bad"],
    retest: ["待复测", "bad"],
    archived: ["已封存", ""]
  };
  const [label, tone] = labels[status] ?? [status, ""];
  return `<span class="status ${tone}">${label}</span>`;
}

export function scoreBar(value, max = 60) {
  const percent = Math.max(0, Math.min(100, (Number(value) / max) * 100));
  return `<div class="bar"><i style="width:${percent}%"></i></div>`;
}
