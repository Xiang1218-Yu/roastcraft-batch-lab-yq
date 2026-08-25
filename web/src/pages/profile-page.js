export function profilePage(profiles = []) {
  return `
    <div class="topbar"><div><div class="eyebrow">06 / profiles</div><h1>曲线版本</h1><p class="subtle">把一次成功的烘焙变成可以被比较、复用和谨慎迭代的版本。</p></div><button class="button" data-action="new-profile">新建曲线</button></div>
    <section class="card"><div class="section-head"><h2>工艺版本</h2><span class="subtle">${profiles.length} 个版本</span></div>${profiles.length ? `<table class="table"><thead><tr><th>名称</th><th>烘焙度</th><th>版本</th><th>状态</th><th></th></tr></thead><tbody>${profiles.map(profile => `<tr><td><strong>${profile.name}</strong></td><td>${profile.roast_level}</td><td>v${profile.version}</td><td><span class="status">${profile.status}</span></td><td><button class="button secondary" data-profile="${profile.id}">发布</button></td></tr>`).join("")}</tbody></table>` : `<div class="empty">还没有烘焙曲线版本。</div>`}</section>`;
}
