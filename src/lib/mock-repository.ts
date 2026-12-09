import { randomUUID } from "node:crypto";
import { withDatabase, rows, run } from "@/lib/db";
import { matchesConditions, matchPath, type MatchRequest } from "@/lib/mock-matcher";
import type { MockEndpoint, MockEndpointDetail, MockVariant, MockVariantSummary, RequestLog } from "@/lib/mock-types";
import type { EndpointBundleInput, EndpointInput, VariantInput } from "@/lib/mock-schema";
import type { Database } from "sql.js";

type DbEndpoint = { id: string; name: string; description: string; enabled: number; method: string; path: string; created_at: string; updated_at: string };
type DbVariant = { id: string; endpoint_id: string; name: string; enabled: number; position: number; data: string; created_at: string; updated_at: string };
type DbLog = { id: string; method: string; path: string; status: number; matched_rule_id: string | null; matched_rule_name: string | null; duration_ms: number; created_at: string };

export class EndpointConflictError extends Error {
  constructor() { super("相同的请求方法和路径已经存在"); }
}

function decodeVariant(row: DbVariant): MockVariant {
  return { ...(JSON.parse(row.data) as Omit<MockVariant, "id" | "endpointId" | "name" | "enabled" | "position" | "createdAt" | "updatedAt">), id: row.id, endpointId: row.endpoint_id, name: row.name, enabled: Boolean(row.enabled), position: row.position, createdAt: row.created_at, updatedAt: row.updated_at };
}

function decodeEndpoint(row: DbEndpoint, variantCount = 0, enabledVariantCount = 0): MockEndpoint {
  return { id: row.id, name: row.name, description: row.description, enabled: Boolean(row.enabled), method: row.method as MockEndpoint["method"], path: row.path, variantCount, enabledVariantCount, createdAt: row.created_at, updatedAt: row.updated_at };
}

function insertEndpoint(db: Database, input: EndpointInput, now: string, id = randomUUID()) {
  try {
    run(db, "INSERT INTO mock_endpoints (id, name, description, enabled, method, path, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)", [id, input.name, input.description, input.enabled ? 1 : 0, input.method, input.path, now, now]);
  } catch (error) {
    if (String(error).toLowerCase().includes("unique")) throw new EndpointConflictError();
    throw error;
  }
  return id;
}

function insertVariant(db: Database, endpointId: string, input: VariantInput, position: number, now: string, id = randomUUID()) {
  const { name, enabled, ...data } = input;
  run(db, "INSERT INTO mock_variants (id, endpoint_id, name, enabled, position, data, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)", [id, endpointId, name, enabled ? 1 : 0, position, JSON.stringify(data), now, now]);
  return { ...input, id, endpointId, position, createdAt: now, updatedAt: now } satisfies MockVariant;
}

export async function listEndpoints(filters: { search?: string; method?: string; enabled?: string } = {}) {
  return withDatabase((db) => {
    const where: string[] = []; const params: unknown[] = [];
    if (filters.search) { where.push("(e.name LIKE ? OR e.path LIKE ? OR e.description LIKE ?)"); const q = `%${filters.search.slice(0, 200)}%`; params.push(q, q, q); }
    if (filters.method) { where.push("e.method = ?"); params.push(filters.method); }
    if (filters.enabled === "true" || filters.enabled === "false") { where.push("e.enabled = ?"); params.push(filters.enabled === "true" ? 1 : 0); }
    const clause = where.length ? `WHERE ${where.join(" AND ")}` : "";
    return rows<DbEndpoint & { variant_count: number; enabled_variant_count: number }>(db, `
      SELECT e.*, COUNT(v.id) AS variant_count, SUM(CASE WHEN v.enabled = 1 THEN 1 ELSE 0 END) AS enabled_variant_count
      FROM mock_endpoints e LEFT JOIN mock_variants v ON v.endpoint_id = e.id ${clause}
      GROUP BY e.id ORDER BY e.rowid ASC
    `, params).map((row) => decodeEndpoint(row, row.variant_count, row.enabled_variant_count ?? 0));
  });
}

export async function getEndpoint(id: string): Promise<MockEndpointDetail | null> {
  return withDatabase((db) => {
    const row = rows<DbEndpoint>(db, "SELECT * FROM mock_endpoints WHERE id = ?", [id])[0];
    if (!row) return null;
    const variants = rows<DbVariant>(db, "SELECT * FROM mock_variants WHERE endpoint_id = ? ORDER BY position ASC, rowid ASC", [id]).map(decodeVariant).map(toVariantSummary);
    return { id: row.id, name: row.name, description: row.description, enabled: Boolean(row.enabled), method: row.method as MockEndpoint["method"], path: row.path, createdAt: row.created_at, updatedAt: row.updated_at, variants };
  });
}

export async function getVariant(endpointId: string, variantId: string) {
  return withDatabase((db) => {
    const row = rows<DbVariant>(db, "SELECT * FROM mock_variants WHERE endpoint_id = ? AND id = ?", [endpointId, variantId])[0];
    return row ? decodeVariant(row) : null;
  });
}

export async function createEndpoint(input: EndpointInput) {
  const now = new Date().toISOString(); const id = randomUUID();
  return withDatabase((db) => { insertEndpoint(db, input, now, id); return { ...input, id, variantCount: 0, enabledVariantCount: 0, createdAt: now, updatedAt: now } satisfies MockEndpoint; }, true);
}

export async function updateEndpoint(id: string, input: EndpointInput) {
  const now = new Date().toISOString();
  return withDatabase((db) => {
    const current = rows<DbEndpoint>(db, "SELECT * FROM mock_endpoints WHERE id = ?", [id])[0];
    if (!current) return null;
    try { run(db, "UPDATE mock_endpoints SET name = ?, description = ?, enabled = ?, method = ?, path = ?, updated_at = ? WHERE id = ?", [input.name, input.description, input.enabled ? 1 : 0, input.method, input.path, now, id]); }
    catch (error) { if (String(error).toLowerCase().includes("unique")) throw new EndpointConflictError(); throw error; }
    const counts = rows<{ total: number; enabled: number }>(db, "SELECT COUNT(*) AS total, SUM(enabled) AS enabled FROM mock_variants WHERE endpoint_id = ?", [id])[0];
    return { ...input, id, variantCount: counts?.total ?? 0, enabledVariantCount: counts?.enabled ?? 0, createdAt: current.created_at, updatedAt: now } satisfies MockEndpoint;
  }, true);
}

export async function setEndpointEnabled(id: string, enabled: boolean) {
  return withDatabase((db) => {
    run(db, "UPDATE mock_endpoints SET enabled = ?, updated_at = ? WHERE id = ?", [enabled ? 1 : 0, new Date().toISOString(), id]);
    return db.getRowsModified() > 0;
  }, true);
}

export async function deleteEndpoint(id: string) {
  return withDatabase((db) => { run(db, "DELETE FROM mock_endpoints WHERE id = ?", [id]); return db.getRowsModified() > 0; }, true);
}

export async function deleteEndpoints(ids: string[]) {
  return withDatabase((db) => {
    db.run("BEGIN");
    try { ids.forEach((id) => run(db, "DELETE FROM mock_endpoints WHERE id = ?", [id])); db.run("COMMIT"); }
    catch (error) { db.run("ROLLBACK"); throw error; }
    return ids.length;
  }, true);
}

export async function createVariant(endpointId: string, input: VariantInput) {
  const now = new Date().toISOString();
  return withDatabase((db) => {
    if (!rows(db, "SELECT id FROM mock_endpoints WHERE id = ?", [endpointId]).length) return null;
    const position = rows<{ position: number }>(db, "SELECT COALESCE(MAX(position), -1) + 1 AS position FROM mock_variants WHERE endpoint_id = ?", [endpointId])[0]?.position ?? 0;
    return insertVariant(db, endpointId, input, position, now);
  }, true);
}

export async function updateVariant(endpointId: string, variantId: string, input: VariantInput) {
  const now = new Date().toISOString();
  return withDatabase((db) => {
    const row = rows<DbVariant>(db, "SELECT * FROM mock_variants WHERE endpoint_id = ? AND id = ?", [endpointId, variantId])[0];
    if (!row) return null;
    const { name, enabled, ...data } = input;
    run(db, "UPDATE mock_variants SET name = ?, enabled = ?, data = ?, updated_at = ? WHERE endpoint_id = ? AND id = ?", [name, enabled ? 1 : 0, JSON.stringify(data), now, endpointId, variantId]);
    return decodeVariant({ ...row, name, enabled: enabled ? 1 : 0, data: JSON.stringify(data), updated_at: now });
  }, true);
}

export async function setVariantEnabled(endpointId: string, variantId: string, enabled: boolean) {
  return withDatabase((db) => {
    run(db, "UPDATE mock_variants SET enabled = ?, updated_at = ? WHERE endpoint_id = ? AND id = ?", [enabled ? 1 : 0, new Date().toISOString(), endpointId, variantId]);
    return db.getRowsModified() > 0;
  }, true);
}

export async function deleteVariant(endpointId: string, variantId: string) {
  return withDatabase((db) => { run(db, "DELETE FROM mock_variants WHERE endpoint_id = ? AND id = ?", [endpointId, variantId]); return db.getRowsModified() > 0; }, true);
}

export async function reorderVariants(endpointId: string, ids: string[]) {
  return withDatabase((db) => {
    const current = rows<{ id: string }>(db, "SELECT id FROM mock_variants WHERE endpoint_id = ? ORDER BY position, rowid", [endpointId]).map((row) => row.id);
    if (ids.length !== current.length || new Set(ids).size !== current.length || ids.some((id) => !current.includes(id))) return false;
    db.run("BEGIN");
    try { ids.forEach((id, position) => run(db, "UPDATE mock_variants SET position = ? WHERE endpoint_id = ? AND id = ?", [position, endpointId, id])); db.run("COMMIT"); }
    catch (error) { db.run("ROLLBACK"); throw error; }
    return true;
  }, true);
}

export async function exportEndpoints() {
  return withDatabase((db) => rows<DbEndpoint>(db, "SELECT * FROM mock_endpoints ORDER BY rowid").map((row) => {
    const variants = rows<DbVariant>(db, "SELECT * FROM mock_variants WHERE endpoint_id = ? ORDER BY position, rowid", [row.id]).map((variant) => toVariantInput(decodeVariant(variant)));
    return { name: row.name, description: row.description, enabled: Boolean(row.enabled), method: row.method, path: row.path, variants };
  }));
}

export async function importEndpoints(inputs: EndpointBundleInput[]) {
  const now = new Date().toISOString();
  return withDatabase((db) => {
    db.run("BEGIN");
    try {
      for (const input of inputs) {
        const { variants, ...endpoint } = input; const id = insertEndpoint(db, endpoint, now);
        variants.forEach((variant, position) => insertVariant(db, id, variant, position, now));
      }
      db.run("COMMIT");
    } catch (error) { db.run("ROLLBACK"); throw error; }
    return inputs.length;
  }, true);
}

function toVariantInput(variant: MockVariant): VariantInput {
  return { name: variant.name, enabled: variant.enabled, query: variant.query, headers: variant.headers, bodyFormat: variant.bodyFormat, body: variant.body, status: variant.status, responseType: variant.responseType, responseBody: variant.responseBody, responseHeaders: variant.responseHeaders };
}

function toVariantSummary(variant: MockVariant): MockVariantSummary {
  return { id: variant.id, endpointId: variant.endpointId, name: variant.name, enabled: variant.enabled, query: variant.query, headers: variant.headers, bodyFormat: variant.bodyFormat, body: variant.body, status: variant.status, responseType: variant.responseType, position: variant.position, createdAt: variant.createdAt, updatedAt: variant.updatedAt, responsePreview: variant.responseBody.slice(0, 140) };
}

export async function findMatchingResponse(request: MatchRequest & { method: string; pathname: string }) {
  return withDatabase((db) => {
    const candidates = rows<DbEndpoint>(db, "SELECT * FROM mock_endpoints WHERE enabled = 1 AND method IN (?, 'ANY') ORDER BY rowid ASC", [request.method.toUpperCase()]);
    for (const endpointRow of candidates) {
      if (!matchPath(endpointRow.path, request.pathname)) continue;
      const variants = rows<DbVariant>(db, "SELECT * FROM mock_variants WHERE endpoint_id = ? AND enabled = 1 ORDER BY position ASC, rowid ASC", [endpointRow.id]);
      const variant = variants.map(decodeVariant).find((item) => matchesConditions(item, request));
      if (variant) return { endpoint: decodeEndpoint(endpointRow), variant };
    }
    return null;
  });
}

export async function addRequestLog(log: Omit<RequestLog, "id" | "createdAt">) {
  const id = randomUUID(); const createdAt = new Date().toISOString();
  await withDatabase((db) => {
    run(db, "INSERT INTO request_logs (id, method, path, status, matched_rule_id, matched_rule_name, duration_ms, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)", [id, log.method, log.path, log.status, log.matchedRuleId, log.matchedRuleName, log.durationMs, createdAt]);
    db.run("DELETE FROM request_logs WHERE id IN (SELECT id FROM request_logs ORDER BY created_at DESC LIMIT -1 OFFSET 5000)");
  }, true);
}

export async function listRequestLogs(filters: { search?: string; method?: string; status?: string; page?: number; limit?: number } = {}) {
  return withDatabase((db) => {
    const where: string[] = []; const params: unknown[] = [];
    if (filters.search) { where.push("(path LIKE ? OR matched_rule_name LIKE ?)"); const q = `%${filters.search.slice(0, 200)}%`; params.push(q, q); }
    if (filters.method) { where.push("method = ?"); params.push(filters.method); }
    if (filters.status === "success") where.push("status < 400");
    if (filters.status === "error") where.push("status >= 400");
    const clause = where.length ? `WHERE ${where.join(" AND ")}` : "";
    const page = Math.max(1, filters.page ?? 1); const limit = Math.min(100, Math.max(1, filters.limit ?? 25));
    const total = rows<{ count: number }>(db, `SELECT COUNT(*) AS count FROM request_logs ${clause}`, params)[0]?.count ?? 0;
    const found = rows<DbLog>(db, `SELECT * FROM request_logs ${clause} ORDER BY created_at DESC LIMIT ? OFFSET ?`, [...params, limit, (page - 1) * limit]);
    const logs = found.map((row) => ({ id: row.id, method: row.method, path: row.path, status: row.status, matchedRuleId: row.matched_rule_id, matchedRuleName: row.matched_rule_name, durationMs: row.duration_ms, createdAt: row.created_at }));
    return { logs, total, page, limit };
  });
}

export async function clearRequestLogs() { return withDatabase((db) => { db.run("DELETE FROM request_logs"); }, true); }

export async function getDashboard() {
  return withDatabase((db) => {
    const endpoints = rows<{ total: number; enabled: number }>(db, "SELECT COUNT(*) AS total, SUM(enabled) AS enabled FROM mock_endpoints")[0];
    const variants = rows<{ total: number; enabled: number }>(db, "SELECT COUNT(*) AS total, SUM(enabled) AS enabled FROM mock_variants")[0];
    const requests = rows<{ total: number; errors: number }>(db, "SELECT COUNT(*) AS total, SUM(CASE WHEN status >= 400 THEN 1 ELSE 0 END) AS errors FROM request_logs")[0];
    const recent = rows<DbLog>(db, "SELECT * FROM request_logs ORDER BY created_at DESC LIMIT 8").map((row) => ({ id: row.id, method: row.method, path: row.path, status: row.status, matchedRuleId: row.matched_rule_id, matchedRuleName: row.matched_rule_name, durationMs: row.duration_ms, createdAt: row.created_at }));
    return { endpoints: endpoints?.total ?? 0, enabledEndpoints: endpoints?.enabled ?? 0, variants: variants?.total ?? 0, enabledVariants: variants?.enabled ?? 0, requests: requests?.total ?? 0, errors: requests?.errors ?? 0, recent };
  });
}
