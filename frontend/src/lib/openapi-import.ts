import { parse as parseYaml } from "yaml";

export type OpenApiImportSource = {
  url: string;
  syncedAt: string;
  managedFolderIds: string[];
  basicAuth?: { username: string; password: string };
};

type ExternalDocumentLoader = (url: string) => Promise<string>;
type DocumentObject = Record<string, unknown>;

function isObject(value: unknown): value is DocumentObject {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function parseDocument(source: string): DocumentObject {
  if (new TextEncoder().encode(source).byteLength > 20 * 1024 * 1024) {
    throw new Error("OpenAPI document exceeds 20 MB");
  }
  let value: unknown;
  try {
    value = JSON.parse(source);
  } catch {
    value = parseYaml(source, { maxAliasCount: 100 });
  }
  if (!isObject(value)) throw new Error("Invalid OpenAPI document");
  return value;
}

function resolvePointer(document: unknown, fragment: string) {
  if (!fragment || fragment === "#") return document;
  if (!fragment.startsWith("#/")) throw new Error(`Unsupported OpenAPI reference: ${fragment}`);
  let node: unknown = document;
  for (const part of fragment.slice(2).split("/")) {
    const key = decodeURIComponent(part).replace(/~1/g, "/").replace(/~0/g, "~");
    if (!node || typeof node !== "object" || !Object.hasOwn(node, key)) {
      throw new Error(`Unresolved OpenAPI reference: ${fragment}`);
    }
    node = (node as DocumentObject)[key];
  }
  return node;
}

export async function bundleOpenApi(source: string, baseUrl: string, load: ExternalDocumentLoader) {
  const root = parseDocument(source);
  if (!isObject(root.paths) || (!root.openapi && !root.swagger)) throw new Error("Invalid OpenAPI document");
  const cache = new Map<string, Promise<DocumentObject>>([[baseUrl, Promise.resolve(root)]]);
  let remaining = 500000;
  async function resolve(value: unknown, url: string, stack: Set<string>, depth: number): Promise<unknown> {
    if (--remaining < 0 || depth > 100) throw new Error("OpenAPI document is too complex");
    if (Array.isArray(value)) return Promise.all(value.map((item) => resolve(item, url, stack, depth + 1)));
    if (!isObject(value)) return value;
    const { $ref, ...fields } = value;
    let inherited: DocumentObject = {};
    if (typeof $ref === "string") {
      const hash = $ref.indexOf("#");
      const path = hash < 0 ? $ref : $ref.slice(0, hash);
      const fragment = hash < 0 ? "" : $ref.slice(hash);
      const targetUrl = path ? new URL(path, url || undefined).href : url;
      const key = targetUrl + fragment;
      if (stack.has(key)) return {};
      if (!cache.has(targetUrl)) {
        if (cache.size >= 64) throw new Error("Too many external OpenAPI references");
        cache.set(targetUrl, load(targetUrl).then(parseDocument));
      }
      const target = resolvePointer(await cache.get(targetUrl), fragment);
      const resolved = await resolve(target, targetUrl, new Set(stack).add(key), depth + 1);
      if (!isObject(resolved)) throw new Error(`Invalid OpenAPI reference: ${$ref}`);
      inherited = resolved;
    }
    const entries = await Promise.all(
      Object.entries(fields).map(
        async ([key, item]) => [key, await resolve(item, url, stack, depth + 1)] as const,
      ),
    );
    return { ...inherited, ...Object.fromEntries(entries) };
  }

  const components = isObject(root.components) ? root.components : {};
  return resolve(
    {
      openapi: root.openapi,
      swagger: root.swagger,
      host: root.host,
      basePath: root.basePath,
      schemes: root.schemes,
      servers: root.servers,
      consumes: root.consumes,
      security: root.security,
      securityDefinitions: root.securityDefinitions,
      components: { securitySchemes: components.securitySchemes },
      "x-tagGroups": root["x-tagGroups"],
      paths: root.paths,
    },
    baseUrl,
    new Set(),
    0,
  );
}
