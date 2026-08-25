export const API_BASE = "/v1";

export async function request(path: string, method = "GET", body?: unknown) {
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
export const createBatch = (body: unknown) => request("/batches", "POST", body);
export const getBatch = (id: string) => request(`/batches/${id}`);
export const addCheckpoint = (id: string, body: unknown) => request(`/batches/${id}/roast-checkpoints`, "POST", body);
export const submitCupping = (id: string, body: unknown) => request(`/batches/${id}/cuppings`, "POST", body);
export const getQuality = (id: string) => request(`/batches/${id}/quality`);
export const createProfile = (body: unknown) => request("/profiles", "POST", body);
export const compareProfiles = (left: string, right: string) => request(`/profiles/compare?left=${left}&right=${right}`);
export const publishProfile = (id: string) => request(`/profiles/${id}/publish`, "POST", {});
export const getWorkspace = () => request("/workspace");
export const getAudit = (id: string) => request(`/batches/${id}/audit`);
