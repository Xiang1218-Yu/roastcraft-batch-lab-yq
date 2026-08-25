export const API_BASE = "/v1";

export async function request(path, method = "GET", body) {
  const response = await fetch(`${API_BASE}${path}`, {
    method,
    headers: { "Content-Type": "application/json" },
    body: body ? JSON.stringify(body) : undefined
  });
  const payload = await response.json();
  if (!response.ok) throw new Error(payload.error?.message ?? "请求失败");
  return payload.data;
}

export const listBatches = () => request("/batches");
export const createBatch = (body) => request("/batches", "POST", body);
export const getBatch = (id) => request(`/batches/${id}`);
export const addCheckpoint = (id, body) => request(`/batches/${id}/roast-checkpoints`, "POST", body);
export const submitCupping = (id, body) => request(`/batches/${id}/cuppings`, "POST", body);
export const getQuality = (id) => request(`/batches/${id}/quality`);
export const createProfile = (body) => request("/profiles", "POST", body);
export const compareProfiles = (left, right) => request(`/profiles/compare?left=${left}&right=${right}`);
export const publishProfile = (id) => request(`/profiles/${id}/publish`, "POST", {});
export const getWorkspace = () => request("/workspace");
export const getAudit = (id) => request(`/batches/${id}/audit`);
export const health = () => request("/health");
