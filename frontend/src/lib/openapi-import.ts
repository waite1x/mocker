import { parse as parseYaml } from "yaml";

export type OpenApiPair = { key: string; value: string; description?: string; fieldType?: "text" | "file"; multiple?: boolean; required?: boolean };
export type OpenApiOperation = {
  name: string; method: string; url: string; folderPath: string; identity: string;
  params: OpenApiPair[]; headers: OpenApiPair[]; auth: "none" | "bearer" | "basic" | "api-key";
  authValue: string; authPassword: string; apiKeyName: string; apiKeyValue: string; apiKeyLocation: "header" | "query";
  bodyMode: "none" | "json" | "xml" | "text" | "form-urlencoded" | "form-data" | "binary"; body: string; formParams: OpenApiPair[];
};

const methods = new Set(["get", "post", "put", "patch", "delete", "head", "options", "trace"]);
const verbs: Record<string, string> = { get: "GET", post: "POST", put: "PUT", patch: "PATCH", delete: "DELETE", head: "HEAD", options: "OPTIONS", trace: "TRACE" };
const emptyOperation = (): Omit<OpenApiOperation, "name" | "method" | "url" | "folderPath" | "identity"> => ({ params: [], headers: [], auth: "none", authValue: "", authPassword: "", apiKeyName: "", apiKeyValue: "", apiKeyLocation: "header", bodyMode: "none", body: "", formParams: [] });

function resolveRef(root: any, value: any, depth = 0): any {
  if (!value || typeof value !== "object" || depth > 15) return value;
  if (typeof value.$ref === "string" && value.$ref.startsWith("#/")) {
    const target = value.$ref.slice(2).split("/").map((part: string) => decodeURIComponent(part).replace(/~1/g, "/").replace(/~0/g, "~")).reduce((node: any, key: string) => node?.[key], root);
    if (target === undefined) throw new Error(`Unresolved OpenAPI reference: ${value.$ref}`);
    const resolved = resolveRef(root, target, depth + 1);
    const siblings = Object.fromEntries(Object.entries(value).filter(([key]) => key !== "$ref"));
    return Object.keys(siblings).length ? { ...resolved, ...resolveRef(root, siblings, depth + 1) } : resolved;
  }
  if (Array.isArray(value)) return value.map((item) => resolveRef(root, item, depth + 1));
  return Object.fromEntries(Object.entries(value).map(([key, item]) => [key, resolveRef(root, item, depth + 1)]));
}

type ExternalDocumentLoader = (url: string) => Promise<string>;
function parseDocument(source: string): any {
  try { return JSON.parse(source); } catch { return parseYaml(source); }
}
function pointerTarget(document: any, fragment: string) {
  if (!fragment || fragment === "#") return document;
  if (!fragment.startsWith("#/")) throw new Error(`Unsupported OpenAPI reference fragment: ${fragment}`);
  return fragment.slice(2).split("/").map((part) => decodeURIComponent(part).replace(/~1/g, "/").replace(/~0/g, "~")).reduce((node, key) => node?.[key], document);
}

async function inlineExternalRefs(root: any, sourceUrl: string, loadDocument?: ExternalDocumentLoader) {
  if (!loadDocument) return root;
  const cache = new Map<string, any>(sourceUrl ? [[new URL(sourceUrl).href, root]] : []);
  const mainUrl = sourceUrl ? new URL(sourceUrl).href : "";
  const documentFor = async (url: string) => {
    const key = new URL(url).href;
    if (cache.has(key)) return cache.get(key);
    if (cache.size >= 64) throw new Error("The OpenAPI document references too many external files.");
    const content = await loadDocument(key);
    const parsed = parseDocument(content);
    if (!parsed || typeof parsed !== "object") throw new Error(`Invalid referenced document: ${key}`);
    cache.set(key, parsed);
    return parsed;
  };
  const visit = async (value: any, docRoot: any, docUrl: string, depth: number, stack: Set<string>): Promise<any> => {
    if (depth > 40 || value == null || typeof value !== "object") return value;
    if (typeof value.$ref === "string") {
      const reference = value.$ref as string;
      if (reference.startsWith("#")) {
        if (docUrl === mainUrl || !docUrl) return value;
        const target = pointerTarget(docRoot, reference);
        const key = `${docUrl}${reference}`;
        if (stack.has(key)) return {};
        const nextStack = new Set(stack); nextStack.add(key);
        const resolved = await visit(target, docRoot, docUrl, depth + 1, nextStack);
        const siblings = Object.fromEntries(Object.entries(value).filter(([key]) => key !== "$ref"));
        return Object.keys(siblings).length ? { ...resolved, ...await visit(siblings, docRoot, docUrl, depth + 1, stack) } : resolved;
      }
      const hash = reference.indexOf("#");
      const documentPart = hash < 0 ? reference : reference.slice(0, hash);
      const fragment = hash < 0 ? "" : reference.slice(hash);
      let resolvedUrl: string;
      try { resolvedUrl = new URL(documentPart, docUrl || mainUrl || undefined).href; }
      catch { throw new Error(`A relative external reference requires importing the OpenAPI document by URL: ${reference}`); }
      const key = `${resolvedUrl}${fragment}`;
      if (stack.has(key)) return {};
      const targetDocument = await documentFor(resolvedUrl);
      const target = pointerTarget(targetDocument, fragment);
      if (target === undefined) throw new Error(`Unresolved OpenAPI reference: ${reference}`);
      const nextStack = new Set(stack); nextStack.add(key);
      const resolved = await visit(target, targetDocument, resolvedUrl, depth + 1, nextStack);
      const siblings = Object.fromEntries(Object.entries(value).filter(([key]) => key !== "$ref"));
      return Object.keys(siblings).length ? { ...resolved, ...await visit(siblings, docRoot, docUrl, depth + 1, stack) } : resolved;
    }
    if (Array.isArray(value)) return Promise.all(value.map((item) => visit(item, docRoot, docUrl, depth + 1, stack)));
    const entries = await Promise.all(Object.entries(value).map(async ([key, item]) => [key, await visit(item, docRoot, docUrl, depth + 1, stack)] as const));
    return Object.fromEntries(entries);
  };
  return visit(root, root, mainUrl, 0, new Set());
}

function exampleFor(schema: any, depth = 0): any {
  if (!schema || depth > 5) return "";
  if (schema.example !== undefined) return schema.example;
  if (schema.default !== undefined) return schema.default;
  if (schema.enum?.length) return schema.enum[0];
  if (schema.oneOf?.length || schema.anyOf?.length) return exampleFor((schema.oneOf ?? schema.anyOf)[0], depth + 1);
  if (schema.allOf?.length) return Object.assign({}, ...schema.allOf.map((part: any) => exampleFor(part, depth + 1)), schema.properties ? exampleFor({ type: "object", properties: schema.properties }, depth + 1) : {});
  if (schema.type === "object" || schema.properties) return Object.fromEntries(Object.entries(schema.properties ?? {}).map(([key, child]) => [key, exampleFor(child, depth + 1)]));
  if (schema.type === "array") return [exampleFor(schema.items, depth + 1)];
  if (schema.type === "integer" || schema.type === "number") return 0;
  if (schema.type === "boolean") return false;
  return "";
}

function mediaExample(media: any): any {
  if (media?.example !== undefined) return media.example;
  const first = Object.values(media?.examples ?? {})[0] as any;
  if (first?.value !== undefined) return first.value;
  return media?.schema ? exampleFor(media.schema) : undefined;
}

function scalar(value: any): string {
  if (value == null) return "";
  return typeof value === "string" ? value : JSON.stringify(value);
}

function serverUrl(server: any, fallback: string): string {
  if (!server?.url) return fallback;
  let value = String(server.url);
  for (const [key, definition] of Object.entries(server.variables ?? {}) as Array<[string, any]>) value = value.replaceAll(`{${key}}`, String(definition.default ?? ""));
  return value;
}

export async function parseOpenApi(source: string, sourceUrl = "", loadExternal?: ExternalDocumentLoader, referenceBaseUrl = sourceUrl): Promise<OpenApiOperation[]> {
  let root: any = parseDocument(source);
  root = await inlineExternalRefs(root, referenceBaseUrl, loadExternal);
  if (!root || typeof root !== "object" || !root.paths || typeof root.paths !== "object") throw new Error("The document is not a valid OpenAPI or Swagger definition.");
  const version = String(root.openapi ?? root.swagger ?? "");
  if (!version.startsWith("3.") && version !== "2.0") throw new Error("Supported formats are OpenAPI 3.x and Swagger 2.0.");
  const swaggerScheme = root.schemes?.[0] ?? (sourceUrl ? new URL(sourceUrl).protocol.slice(0, -1) : "https");
  const swaggerServer = root.host ? `${swaggerScheme}://${root.host}${root.basePath ?? ""}` : sourceUrl ? new URL(root.basePath ?? "/", sourceUrl).toString() : `{{baseUrl}}${root.basePath ?? ""}`;
  const defaultServer = sourceUrl && version.startsWith("3.") ? new URL("/", sourceUrl).origin : version.startsWith("3.") ? "{{baseUrl}}" : "";
  const globalServer = serverUrl(root.servers?.[0], version === "2.0" ? swaggerServer : defaultServer);
  const schemes = root.components?.securitySchemes ?? root.securityDefinitions ?? {};
  const tagParents = new Map<string, string>();
  for (const group of root["x-tagGroups"] ?? []) for (const tag of group.tags ?? []) tagParents.set(tag, group.name);
  const operations: OpenApiOperation[] = [];

  for (const [path, rawItem] of Object.entries(root.paths) as Array<[string, any]>) {
    const pathItem = resolveRef(root, rawItem);
    for (const [method, rawOperation] of Object.entries(pathItem) as Array<[string, any]>) {
      const verb = method.toLowerCase();
      if (!methods.has(verb)) continue;
      const operation = resolveRef(root, rawOperation);
      const request = emptyOperation();
      let requestContentType = "";
      const pathExamples = new Map<string, string>();
      const params = [...(pathItem.parameters ?? []), ...(operation.parameters ?? [])].map((item) => resolveRef(root, item));
      for (const parameter of params) {
        const value = scalar(parameter.example ?? parameter.schema?.example ?? parameter.schema?.default ?? parameter.default);
        if (parameter.in === "query") request.params.push({ key: parameter.name, value, description: parameter.description ?? "" });
        else if (parameter.in === "header") request.headers.push({ key: parameter.name, value, description: parameter.description ?? "" });
        else if (parameter.in === "path") {
          const example = parameter.example ?? parameter.schema?.example ?? parameter.schema?.default ?? parameter.default;
          if (example !== undefined && example !== null) pathExamples.set(parameter.name, scalar(example));
        }
        else if (parameter.in === "body" && parameter.schema) {
          const consumes = operation.consumes ?? root.consumes ?? [];
          const contentType = consumes.find((type: string) => type.toLowerCase().includes("json")) ?? consumes.find((type: string) => type.toLowerCase().includes("xml")) ?? consumes[0] ?? "application/json";
          const normalizedContentType = contentType.split(";", 1)[0].trim().toLowerCase();
          requestContentType = contentType;
          const sample = parameter.example ?? parameter.schema.example ?? parameter.schema.default;
          if (normalizedContentType.includes("json")) {
            request.bodyMode = "json";
            request.body = JSON.stringify(sample ?? exampleFor(parameter.schema), null, 2);
          } else if (normalizedContentType.includes("xml")) {
            request.bodyMode = "xml";
            request.body = typeof sample === "string" ? sample : "";
          } else {
            request.bodyMode = "text";
            request.body = scalar(sample);
          }
        } else if (parameter.in === "formData") request.formParams.push({ key: parameter.name, value, description: parameter.description ?? "", fieldType: parameter.type === "file" ? "file" : "text", required: parameter.required === true });
      }
      const body = operation.requestBody;
      if (body) {
        const content = body.content ?? {};
        const contentType = Object.keys(content).find((type) => type.toLowerCase().includes("json")) ?? Object.keys(content).find((type) => type.toLowerCase().includes("xml")) ?? Object.keys(content).find((type) => type.split(";", 1)[0].trim().toLowerCase() === "application/x-www-form-urlencoded") ?? Object.keys(content).find((type) => type.split(";", 1)[0].trim().toLowerCase() === "multipart/form-data") ?? Object.keys(content)[0];
        if (contentType) {
          const mediaType = contentType.split(";", 1)[0].trim().toLowerCase();
          requestContentType = contentType;
          const media = content[contentType];
          const sample = mediaExample(media);
          if (mediaType.includes("json")) { request.bodyMode = "json"; request.body = sample === undefined ? "" : JSON.stringify(sample, null, 2); }
          else if (mediaType.includes("xml")) { request.bodyMode = "xml"; request.body = typeof sample === "string" ? sample : ""; }
          else if (mediaType === "application/x-www-form-urlencoded" || mediaType === "multipart/form-data") {
            request.bodyMode = mediaType === "multipart/form-data" ? "form-data" : "form-urlencoded";
            const properties = media.schema?.properties ?? {};
            const requiredFields = new Set<string>(media.schema?.required ?? []);
            request.formParams = Object.entries(properties).map(([key, schema]) => {
              const fileSchema = (schema as any).format === "binary" || (schema as any).format === "base64" || (schema as any).contentEncoding === "base64" || ((schema as any).type === "array" && ["binary", "base64"].includes((schema as any).items?.format));
              return { key, value: scalar((sample as any)?.[key] ?? (schema as any).example ?? (schema as any).default), description: (schema as any).description ?? "", fieldType: fileSchema ? "file" as const : "text" as const, multiple: (schema as any).type === "array" && fileSchema, required: requiredFields.has(key) };
            });
          } else if (mediaType === "application/octet-stream" || mediaType === "application/pdf" || mediaType.startsWith("image/")) { request.bodyMode = "binary"; request.body = ""; }
          else { request.bodyMode = "text"; request.body = scalar(sample); }
        }
      } else if (request.formParams.length) request.bodyMode = request.formParams.some((param) => param.fieldType === "file") || (operation.consumes ?? root.consumes)?.some((type: string) => type.includes("multipart/form-data")) ? "form-data" : "form-urlencoded";
      if (requestContentType && request.bodyMode !== "form-data" && !request.headers.some((header) => header.key.toLowerCase() === "content-type")) {
        request.headers.push({ key: "Content-Type", value: requestContentType });
      }

      const pathUrl = path.replace(/\{([^}]+)\}/g, (_match, name: string) => pathExamples.has(name) ? encodeURIComponent(pathExamples.get(name)!) : `{{${name}}}`);
      const selectedServer = serverUrl(operation.servers?.[0] ?? pathItem.servers?.[0], globalServer);
      let base = selectedServer;
      if (sourceUrl && base && !/^https?:\/\//i.test(base)) { try { base = new URL(base, sourceUrl).toString(); } catch { /* Keep the supplied server URL for review. */ } }
      else if (base && !/^https?:\/\//i.test(base) && !base.startsWith("{{")) base = `{{baseUrl}}${base.startsWith("/") ? "" : "/"}${base}`;
      request.auth = "none";
      const security = operation.security ?? root.security ?? [];
      const supportedScheme = security.flatMap((requirement: any) => Object.keys(requirement).map((name) => ({ name, scheme: schemes[name] }))).find(({ scheme }: any) => scheme?.type === "apiKey" || (scheme?.type === "http" && ["bearer", "basic"].includes(scheme.scheme)) || scheme?.type === "basic");
      const scheme = supportedScheme?.scheme;
      if (scheme?.type === "http" && scheme.scheme === "bearer") request.auth = "bearer";
      else if ((scheme?.type === "http" && scheme.scheme === "basic") || scheme?.type === "basic") request.auth = "basic";
      else if (scheme?.type === "apiKey") { request.auth = "api-key"; request.apiKeyName = scheme.name ?? ""; request.apiKeyLocation = scheme.in === "query" ? "query" : "header"; }
      const firstTag = operation.tags?.[0] ?? "";
      const folderPath = firstTag ? [tagParents.get(firstTag), firstTag].filter(Boolean).join("/") : "";
      operations.push({ ...request, method: verbs[verb], url: `${base.replace(/\/$/, "")}${pathUrl}` || pathUrl, name: operation.summary || operation.operationId || `${verbs[verb]} ${path}`, folderPath, identity: `${verbs[verb]} ${path}` });
    }
  }
  return operations;
}

export type OpenApiImportSource = { url: string; syncedAt: string; managedFolderIds: string[]; basicAuth?: { username: string; password: string } };
export type OpenApiImportCollection = { id: string; name: string; requests: Array<Record<string, any>>; folders?: Array<Record<string, any>>; openApiSource?: OpenApiImportSource };

export function reconcileOpenApi(collection: OpenApiImportCollection, targetFolderId: string | undefined, operations: OpenApiOperation[], sourceUrl: string, basicAuth?: { username: string; password: string }) {
  const folders: Array<Record<string, any> & { id: string; name: string; parentId?: string; order: number }> = (collection.folders ?? []).map((folder) => ({ ...folder })) as Array<Record<string, any> & { id: string; name: string; parentId?: string; order: number }>;
  const requests = collection.requests.map((request) => ({ ...request }));
  const parentOfTarget = targetFolderId;
  const baseFolder = (id: string | undefined) => folders.find((folder) => folder.id === id);
  const isWithinTarget = (folderId: string | undefined) => {
    if (!folderId) return !targetFolderId;
    let cursor = baseFolder(folderId);
    const visited = new Set<string>();
    while (cursor && !visited.has(cursor.id)) {
      if (targetFolderId && cursor.id === targetFolderId) return true;
      if (cursor.openApiSource) return false;
      visited.add(cursor.id);
      cursor = cursor.parentId ? baseFolder(cursor.parentId) : undefined;
    }
    return !targetFolderId;
  };
  const target = targetFolderId ? baseFolder(targetFolderId) : undefined;
  if (targetFolderId && !target) throw new Error("The selected target folder no longer exists.");
  const previousSource = target ? target.openApiSource : collection.openApiSource;
  const oldManaged = new Set<string>(previousSource?.managedFolderIds ?? []);
  for (const folder of folders) {
    const hasLinkedRequest = requests.some((request) => {
      if (!request.openApiIdentity || !isWithinTarget(request.folderId)) return false;
      let cursor = baseFolder(request.folderId);
      const visited = new Set<string>();
      while (cursor && !visited.has(cursor.id)) {
        if (cursor.id === folder.id) return true;
        visited.add(cursor.id);
        cursor = cursor.parentId ? baseFolder(cursor.parentId) : undefined;
      }
      return false;
    });
    if (hasLinkedRequest) oldManaged.add(folder.id);
  }
  const sourceIdentities = new Set(operations.map((operation) => operation.identity));
  const hasImportedRequestBelow = (folderId: string) => requests.some((request) => {
    if (!sourceIdentities.has(request.openApiIdentity) || !isWithinTarget(request.folderId)) return false;
    let cursor = baseFolder(request.folderId);
    const visited = new Set<string>();
    while (cursor && !visited.has(cursor.id)) {
      if (cursor.id === folderId) return true;
      visited.add(cursor.id);
      cursor = cursor.parentId ? baseFolder(cursor.parentId) : undefined;
    }
    return false;
  });
  const folderIdsForPath = new Map<string, string>();
  const activeManaged = new Set<string>();
  const ensureFolder = (path: string) => {
    let parentId = parentOfTarget;
    let currentPath = "";
    for (const name of path.split("/").map((part) => part.trim()).filter(Boolean)) {
      currentPath = currentPath ? `${currentPath}/${name}` : name;
      const key = `${parentOfTarget ?? "root"}:${currentPath}`;
      let id = folderIdsForPath.get(key);
      if (!id) {
        let folder = folders.find((item) => item.name === name && item.parentId === parentId && (!item.openApiSource || item.id === targetFolderId));
        let created = false;
        if (!folder) { folder = { id: globalThis.crypto?.randomUUID?.() ?? `${Date.now()}-${Math.random().toString(36).slice(2)}`, name, parentId, order: folders.filter((item) => item.parentId === parentId).length }; folders.push(folder); created = true; }
        id = folder.id;
        if (created || oldManaged.has(id) || hasImportedRequestBelow(id)) activeManaged.add(id);
        folderIdsForPath.set(key, id);
      }
      const resolvedId = id!;
      parentId = resolvedId;
    }
    return parentId;
  };
  const matchedRequestIds = new Set<string>();
  const imported = operations.map((operation) => {
    const folderId = operation.folderPath ? ensureFolder(operation.folderPath) : targetFolderId;
    const identity = operation.identity;
    const existing = requests.find((request) => !matchedRequestIds.has(request.id) && isWithinTarget(request.folderId) && (request.openApiIdentity === identity || `${String(request.method).toUpperCase()} ${request.url}` === `${operation.method.toUpperCase()} ${operation.url}`));
    if (existing) matchedRequestIds.add(existing.id);
    const previousBaseline = existing?.openApiBaseline;
    const mergePairs = (pairs: OpenApiPair[], previous: Array<Record<string, any>> | undefined, baselinePairs: OpenApiPair[] | undefined, caseInsensitive = false) => {
      const occurrences = new Map<string, number>();
      return pairs.map((pair) => {
      const normalize = (key: string) => caseInsensitive ? key.toLowerCase() : key;
      const normalizedKey = normalize(pair.key);
      const occurrence = occurrences.get(normalizedKey) ?? 0;
      occurrences.set(normalizedKey, occurrence + 1);
      const previousMatches = previous?.filter((item) => normalize(String(item.key)) === normalizedKey) ?? [];
      const baselineMatches = baselinePairs?.filter((item) => normalize(item.key) === normalizedKey) ?? [];
      const existingPair = previousMatches[occurrence];
      const baselinePair = baselineMatches[occurrence];
      const isUserValue = existingPair && (baselinePair ? existingPair.value !== baselinePair.value : true);
      return {
        id: existingPair?.id ?? (globalThis.crypto?.randomUUID?.() ?? `${Date.now()}-${Math.random().toString(36).slice(2)}`),
        enabled: existingPair?.enabled ?? true,
        ...pair,
        value: isUserValue ? existingPair.value : pair.value,
        description: pair.description || existingPair?.description || "",
        ...(pair.fieldType === "file" ? { fileName: existingPair?.fileName ?? "", fileContentType: existingPair?.fileContentType ?? "" } : {}),
      };
      });
    };
    const sameAuth = existing?.auth === operation.auth;
    const sameApiKey = sameAuth && existing?.apiKeyName === operation.apiKeyName && existing?.apiKeyLocation === operation.apiKeyLocation;
    const keepUserBody = Boolean(existing && existing.bodyMode === operation.bodyMode && (previousBaseline
      ? existing.bodyMode === previousBaseline.bodyMode && existing.body !== previousBaseline.body
      : existing.body !== ""));
    const request: Record<string, any> = {
      ...(existing ?? {}), ...operation, openApiIdentity: identity, id: existing?.id ?? (globalThis.crypto?.randomUUID?.() ?? `${Date.now()}-${Math.random().toString(36).slice(2)}`),
      savedAt: existing?.savedAt ?? new Date().toISOString(), folderId,
      params: mergePairs(operation.params, existing?.params, previousBaseline?.params),
      headers: mergePairs(operation.headers, existing?.headers, previousBaseline?.headers, true),
      formParams: mergePairs(operation.formParams, existing?.formParams, previousBaseline?.formParams),
      ...(sameAuth ? { authValue: existing.authValue, authPassword: existing.authPassword } : {}),
      ...(sameApiKey ? { apiKeyValue: existing.apiKeyValue } : {}),
      ...(keepUserBody ? { body: existing!.body } : {}),
      openApiBaseline: { bodyMode: operation.bodyMode, body: operation.body, params: operation.params, headers: operation.headers, formParams: operation.formParams },
      response: undefined,
    };
    const pairsForDiff = (pairs: Array<Record<string, any>> | undefined) => (pairs ?? []).map(({ key, value, description, enabled, fieldType, multiple, required }) => ({ key, value, description: description ?? "", enabled: enabled !== false, fieldType: fieldType ?? "text", multiple: multiple === true, required: required === true }));
    const changed = Boolean(existing && (
      existing.name !== request.name || existing.method !== request.method || existing.url !== request.url || existing.folderId !== request.folderId ||
      existing.bodyMode !== request.bodyMode || existing.body !== request.body || existing.auth !== request.auth || existing.apiKeyName !== request.apiKeyName || existing.apiKeyLocation !== request.apiKeyLocation ||
      JSON.stringify(pairsForDiff(existing.params)) !== JSON.stringify(pairsForDiff(request.params)) ||
      JSON.stringify(pairsForDiff(existing.headers)) !== JSON.stringify(pairsForDiff(request.headers)) ||
      JSON.stringify(pairsForDiff(existing.formParams)) !== JSON.stringify(pairsForDiff(request.formParams))
    ));
    return { request, identity, existingId: existing?.id, changed };
  });
  const inScope = (request: Record<string, any>) => isWithinTarget(request.folderId);
  const removed = requests.filter((request) => inScope(request) && !matchedRequestIds.has(request.id));
  const updated = imported.filter((item) => item.existingId && item.changed).length;
  const added = imported.filter((item) => !item.existingId).length;
  const nextRequests = requests.filter((request) => !removed.some((item) => item.id === request.id));
  for (const item of imported) {
    const index = nextRequests.findIndex((request) => request.id === item.request.id);
    if (index >= 0) {
      const previous = nextRequests[index];
      const order = previous.folderId === item.request.folderId ? previous.order : nextRequests.filter((request) => request.folderId === item.request.folderId && request.id !== item.request.id).length;
      nextRequests[index] = { ...item.request, order };
    }
    else { item.request.order = nextRequests.filter((request) => request.folderId === item.request.folderId).length; nextRequests.push(item.request); }
  }
  const obsoleteManaged = new Set([...oldManaged].filter((id) => !activeManaged.has(id)));
  const foldersToKeep = new Set(folders.map((folder) => folder.id));
  let removedEmptyFolder = true;
  while (removedEmptyFolder) {
    removedEmptyFolder = false;
    for (const folder of folders) {
      if (!obsoleteManaged.has(folder.id) || !foldersToKeep.has(folder.id) || folder.openApiSource) continue;
      const hasRequests = nextRequests.some((request) => request.folderId === folder.id);
      const hasChildren = folders.some((child) => child.parentId === folder.id && foldersToKeep.has(child.id));
      if (!hasRequests && !hasChildren) { foldersToKeep.delete(folder.id); removedEmptyFolder = true; }
    }
  }
  const nextFolders = folders.filter((folder) => foldersToKeep.has(folder.id));
  const source: OpenApiImportSource = { url: sourceUrl, syncedAt: new Date().toISOString(), managedFolderIds: [...activeManaged], ...(basicAuth ? { basicAuth } : {}) };
  const nextCollection = targetFolderId
    ? { ...collection, requests: nextRequests, folders: nextFolders.map((folder) => folder.id === targetFolderId ? { ...folder, openApiSource: source } : folder) }
    : { ...collection, requests: nextRequests, folders: nextFolders, openApiSource: source };
  return {
    collection: nextCollection, added, updated, removed: removed.length,
    changes: {
      added: imported.filter((item) => !item.existingId).map((item) => item.request.name),
      updated: imported.filter((item) => item.existingId && item.changed).map((item) => item.request.name),
      removed: removed.map((item) => String(item.name ?? `${item.method} ${item.url}`)),
    },
  };
}
