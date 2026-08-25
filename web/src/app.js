import { listBatches, createBatch, getBatch, addCheckpoint, submitCupping, getQuality, getWorkspace, getAudit, request } from "./api/client.js";
import { dashboardPage } from "./pages/dashboard-page.js";
import { batchesPage } from "./pages/batches-page.js";
import { batchDetailPage } from "./pages/batch-detail-page.js";
import { roastPage } from "./pages/roast-page.js";
import { cuppingPage } from "./pages/cupping-page.js";
import { profilePage } from "./pages/profile-page.js";
import { qualityPage } from "./pages/quality-page.js";
import { auditPage } from "./pages/audit-page.js";

export function createApplication(root) {
  const state = { page: "dashboard", batches: [], workspace: {}, batch: null, process: null, quality: null, audit: [], profiles: [], error: "", loading: false };
  if (!root) return;
  root.innerHTML = `<div class="shell"><aside class="rail"><div class="brand">Roastcraft / 26</div><div class="title">火候<br>有迹可循</div><nav class="nav">${["dashboard", "batches", "roast", "cupping", "profiles", "quality", "audit"].map(page => `<button data-page="${page}">${pageLabel(page)}</button>`).join("")}</nav><p class="rail-note">小批次工艺质量工作台<br>真实 API · 可追溯 · 不做静态演示</p></aside><main class="content"><div id="view"></div></main></div>`;
  const view = root.querySelector("#view");

  async function loadPage(page, id = state.batch?.id) {
    state.loading = true; state.error = ""; state.page = page; render();
    try {
      state.batches = await listBatches();
      state.workspace = await getWorkspace();
      if (id && ["roast", "cupping", "quality", "audit"].includes(page)) {
        state.batch = await getBatch(id);
        state.process = await request(`/batches/${id}/roast-checkpoints`);
        if (page === "quality") state.quality = await getQuality(id).catch(() => null);
        if (page === "audit") state.audit = await getAudit(id);
      }
    } catch (error) { state.error = error.message; }
    state.loading = false; render();
  }

  function render() {
    const data = state.page === "dashboard" ? dashboardPage(state) :
      state.page === "batches" ? batchesPage(state.batches) :
      state.page === "roast" ? roastPage(state) :
      state.page === "cupping" ? cuppingPage(state) :
      state.page === "profiles" ? profilePage(state.profiles) :
      state.page === "quality" ? qualityPage({ pending: state.workspace.pending ?? [] }) :
      auditPage(state.audit, state.batch?.id);
    view.innerHTML = `${state.error ? `<div class="error">${state.error}</div>` : ""}${state.loading ? `<div class="loading">正在从 Go API 读取工作台…</div>` : data}`;
    root.querySelectorAll("[data-page]").forEach(button => button.classList.toggle("active", button.dataset.page === state.page));
    bind();
  }

  function bind() {
    root.querySelectorAll("[data-page]").forEach(button => button.onclick = () => loadPage(button.dataset.page));
    root.querySelectorAll("[data-batch]").forEach(button => button.onclick = () => { state.batch = state.batches.find(item => item.id === button.dataset.batch) || state.batch; loadPage("roast", button.dataset.batch); });
    root.querySelectorAll("[data-action='batches']").forEach(button => button.onclick = () => loadPage("batches"));
    root.querySelectorAll("[data-action='new-batch']").forEach(button => button.onclick = () => openBatchForm());
    root.querySelectorAll("[data-action='checkpoint']").forEach(button => button.onclick = () => loadPage("roast", state.batch?.id));
    root.querySelectorAll("[data-action='cupping']").forEach(button => button.onclick = () => loadPage("cupping", state.batch?.id));
    root.querySelectorAll("[data-action='audit']").forEach(button => button.onclick = () => loadPage("audit", state.batch?.id));
    root.querySelectorAll("[data-action='evaluate']").forEach(button => button.onclick = async () => { await request(`/batches/${state.batch.id}/quality`, "POST", { actor: "browser-user" }); await loadPage("quality", state.batch.id); });
    root.querySelectorAll("[data-form='checkpoint']").forEach(form => form.onsubmit = submitCheckpoint);
    root.querySelectorAll("[data-form='cupping']").forEach(form => form.onsubmit = submitCuppingForm);
  }

  function openBatchForm() {
    view.innerHTML = `<div class="topbar"><div><div class="eyebrow">new / batch</div><h1>建立新批次</h1><p class="subtle">这次输入会直接进入 Go 服务的批次状态机。</p></div></div><section class="card"><form class="form" data-form="batch"><div class="form-row"><label>批次名称<input name="name" value="哥伦比亚 浅烘试验"></label><label>产地<input name="origin" value="Colombia"></label></div><div class="form-row"><label>处理法<input name="process" value="washed"></label><label>烘焙度<select name="roast_level"><option value="light">light</option><option value="medium">medium</option><option value="dark">dark</option></select></label></div><div class="form-row"><label>投豆重量<input name="input_weight" type="number" value="500"></label><label>休息天数<input name="rest_days" type="number" value="2"></label></div><button class="button">创建并重新读取</button></form></section>`;
    root.querySelector("[data-form='batch']").onsubmit = async event => { event.preventDefault(); const form = new FormData(event.currentTarget); state.loading = true; render(); try { const batch = await createBatch(Object.fromEntries(form.entries())); state.batch = batch; await loadPage("batches"); } catch (error) { state.error = error.message; state.loading = false; render(); } };
  }

  async function submitCheckpoint(event) {
    event.preventDefault(); const form = new FormData(event.currentTarget);
    try { await addCheckpoint(state.batch.id, Object.fromEntries(form.entries())); await loadPage("roast", state.batch.id); } catch (error) { state.error = error.message; render(); }
  }

  async function submitCuppingForm(event) {
    event.preventDefault(); const form = new FormData(event.currentTarget); const values = Object.fromEntries(form.entries());
    const score = { aroma: Number(values.aroma), flavor: Number(values.flavor), acidity: Number(values.acidity), body: Number(values.body), aftertaste: Number(values.aftertaste), sweetness: Number(values.sweetness) };
    try { await submitCupping(state.batch.id, { taster: values.taster, score, aromas: String(values.aromas).split(",").map(item => item.trim()).filter(Boolean), defects: [], notes: values.notes, actor: values.taster }); await loadPage("cupping", state.batch.id); } catch (error) { state.error = error.message; render(); }
  }

  function pageLabel(page) { return ({ dashboard: "工作台", batches: "批次档案", roast: "过程记录", cupping: "杯测复核", profiles: "曲线版本", quality: "质量闸门", audit: "审计链" })[page] ?? page; }
  loadPage("dashboard");
}
