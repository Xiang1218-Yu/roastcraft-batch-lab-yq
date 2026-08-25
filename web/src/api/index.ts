export * from "./client";

export const apiOperations = [
  ["POST", "/v1/batches"],
  ["GET", "/v1/batches"],
  ["GET", "/v1/batches/:id"],
  ["POST", "/v1/batches/:id/roast-checkpoints"],
  ["POST", "/v1/batches/:id/cuppings"],
  ["GET", "/v1/batches/:id/quality"],
  ["POST", "/v1/profiles"],
  ["GET", "/v1/profiles/compare"],
  ["POST", "/v1/profiles/:id/publish"],
  ["GET", "/v1/workspace"],
  ["GET", "/v1/batches/:id/audit"],
  ["GET", "/v1/health"]
];
