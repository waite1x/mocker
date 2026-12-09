import "server-only";
import initSqlJs, { type Database, type SqlJsStatic } from "sql.js";
import { createRequire } from "node:module";
import { dirname, join, resolve } from "node:path";
import { existsSync, mkdirSync, readFileSync, renameSync, writeFileSync } from "node:fs";

const require = createRequire(join(process.cwd(), "package.json"));
const wasmFile = join(dirname(require.resolve("sql.js")), "sql-wasm.wasm");
const dbPath = resolve(/*turbopackIgnore: true*/ process.cwd(), process.env.DATABASE_PATH ?? "data/mock-api.sqlite");
const globalStore = globalThis as typeof globalThis & { __mockSqlPromise?: Promise<Database>; __mockSqlQueue?: Promise<void> };

async function initialize(): Promise<Database> {
  const SQL: SqlJsStatic = await initSqlJs({ locateFile: () => wasmFile });
  const exists = existsSync(dbPath);
  const db = exists ? new SQL.Database(new Uint8Array(readFileSync(dbPath))) : new SQL.Database();
  db.exec(`
    PRAGMA foreign_keys = ON;
    CREATE TABLE IF NOT EXISTS mock_endpoints (
      id TEXT PRIMARY KEY,
      name TEXT NOT NULL,
      description TEXT NOT NULL DEFAULT '',
      enabled INTEGER NOT NULL DEFAULT 1,
      method TEXT NOT NULL,
      path TEXT NOT NULL,
      created_at TEXT NOT NULL,
      updated_at TEXT NOT NULL,
      UNIQUE(method, path)
    );
    CREATE INDEX IF NOT EXISTS idx_mock_endpoints_order ON mock_endpoints(created_at ASC);
    CREATE TABLE IF NOT EXISTS mock_variants (
      id TEXT PRIMARY KEY,
      endpoint_id TEXT NOT NULL REFERENCES mock_endpoints(id) ON DELETE CASCADE,
      name TEXT NOT NULL,
      enabled INTEGER NOT NULL DEFAULT 1,
      position INTEGER NOT NULL DEFAULT 0,
      data TEXT NOT NULL,
      created_at TEXT NOT NULL,
      updated_at TEXT NOT NULL
    );
    CREATE INDEX IF NOT EXISTS idx_mock_variants_order ON mock_variants(endpoint_id, position, created_at);
    CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL);
    CREATE TABLE IF NOT EXISTS request_logs (
      id TEXT PRIMARY KEY,
      method TEXT NOT NULL,
      path TEXT NOT NULL,
      status INTEGER NOT NULL,
      matched_rule_id TEXT,
      matched_rule_name TEXT,
      duration_ms INTEGER NOT NULL,
      created_at TEXT NOT NULL
    );
    CREATE INDEX IF NOT EXISTS idx_request_logs_created ON request_logs(created_at DESC);
  `);
  migrateLegacyRules(db);
  if (!exists) persist(db);
  return db;
}

function migrateLegacyRules(db: Database) {
  if (rows<{ version: number }>(db, "SELECT version FROM schema_migrations WHERE version = 1").length) return;
  const hasLegacyTable = rows<{ name: string }>(db, "SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'mock_rules'").length > 0;
  if (hasLegacyTable) {
    type LegacyRule = { id: string; name: string; enabled: number; method: string; path: string; data: string; created_at: string; updated_at: string };
    const legacy = rows<LegacyRule>(db, "SELECT * FROM mock_rules ORDER BY created_at, rowid");
    const endpointIds = new Map<string, { id: string; position: number }>();
    db.run("BEGIN");
    try {
      for (const row of legacy) {
        const old = JSON.parse(row.data) as Record<string, unknown>;
        const path = String(old.path ?? row.path).trim().replace(/\/{2,}/g, "/").replace(/\/+$/, "") || "/";
        const method = String(old.method ?? row.method);
        const key = `${method}\u0000${path}`;
        let parent = endpointIds.get(key);
        if (!parent) {
          const endpointId = row.id;
          parent = { id: endpointId, position: 0 };
          endpointIds.set(key, parent);
          run(db, "INSERT INTO mock_endpoints (id, name, description, enabled, method, path, created_at, updated_at) VALUES (?, ?, ?, 1, ?, ?, ?, ?)", [endpointId, String(old.name ?? row.name), String(old.description ?? ""), method, path, row.created_at, row.updated_at]);
        }
        const variant = { query: old.query ?? [], headers: old.headers ?? [], bodyFormat: old.bodyFormat ?? "json", body: old.body ?? [], status: old.status ?? 200, responseType: old.responseType ?? "json", responseBody: old.responseBody ?? "", responseHeaders: old.responseHeaders ?? {} };
        run(db, "INSERT INTO mock_variants (id, endpoint_id, name, enabled, position, data, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)", [row.id, parent.id, String(old.name ?? row.name), row.enabled, parent.position++, JSON.stringify(variant), row.created_at, row.updated_at]);
      }
      run(db, "INSERT INTO schema_migrations (version, applied_at) VALUES (1, ?)", [new Date().toISOString()]);
      db.run("COMMIT");
    } catch (error) { db.run("ROLLBACK"); throw error; }
    persist(db);
    return;
  }
  run(db, "INSERT INTO schema_migrations (version, applied_at) VALUES (1, ?)", [new Date().toISOString()]);
  persist(db);
}

function persist(db: Database) {
  mkdirSync(dirname(dbPath), { recursive: true });
  const temporary = `${dbPath}.tmp`;
  writeFileSync(temporary, Buffer.from(db.export()));
  renameSync(temporary, dbPath);
}

export async function withDatabase<T>(work: (db: Database) => T, write = false): Promise<T> {
  globalStore.__mockSqlPromise ??= initialize();
  const prior = globalStore.__mockSqlQueue ?? Promise.resolve();
  let release!: () => void;
  globalStore.__mockSqlQueue = new Promise<void>((resolveQueue) => { release = resolveQueue; });
  await prior;
  try {
    const db = await globalStore.__mockSqlPromise;
    const result = work(db);
    if (write) persist(db);
    return result;
  } finally {
    release();
  }
}

export function rows<T>(db: Database, sql: string, params: unknown[] = []): T[] {
  const statement = db.prepare(sql);
  try {
    statement.bind(params as never[]);
    const result: T[] = [];
    while (statement.step()) result.push(statement.getAsObject() as T);
    return result;
  } finally {
    statement.free();
  }
}

export function run(db: Database, sql: string, params: unknown[] = []) {
  db.run(sql, params as never[]);
}
