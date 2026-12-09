import { addRequestLog, findMatchingResponse } from "@/lib/mock-repository";
import { CONTENT_TYPES } from "@/lib/mock-types";
import { appBasePath, mockPrefix } from "@/lib/utils";

export const runtime = "nodejs";
export const dynamic = "force-dynamic";

const cors = { "Access-Control-Allow-Origin": "*", "Access-Control-Allow-Methods": "GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS", "Access-Control-Allow-Headers": "*", "Access-Control-Max-Age": "86400" };
async function handle(request: Request) {
  const started = performance.now(); const url = new URL(request.url);
  const basePath = appBasePath();
  const routedPath = basePath && url.pathname.startsWith(`${basePath}/`) ? url.pathname.slice(basePath.length) : url.pathname;
  const prefix = mockPrefix();
  const path = (routedPath.startsWith(`${prefix}/`) ? routedPath.slice(prefix.length) : routedPath.replace(/^\/api\/runtime/, "")) || "/";
  let bodyText = "";
  if (request.method !== "HEAD" && request.body) {
    try { bodyText = await readLimitedBody(request.body, 1_048_576); }
    catch (error) {
      const status = error instanceof RangeError ? 413 : 400;
      const response = new Response(status === 413 ? "Request body exceeds 1 MB" : "Could not read request body", { status, headers: cors });
      await addRequestLog({ method: request.method, path: `${path}${url.search}`, status, matchedRuleId: null, matchedRuleName: null, durationMs: Math.round(performance.now() - started) });
      return response;
    }
  }

  const matched = await findMatchingResponse({ method: request.method, pathname: path, url, headers: request.headers, bodyText });
  const variant = matched?.variant;
  let response: Response;
  if (!variant && request.method === "OPTIONS") {
    response = new Response(null, { status: 204, headers: cors });
  } else if (!variant) {
    response = Response.json({ error: "No mock API matched this request", method: request.method, path }, { status: 404, headers: cors });
  } else {
    const headers = new Headers({ ...cors, ...variant.responseHeaders });
    const autoType = CONTENT_TYPES[variant.responseType];
    if (autoType && !headers.has("content-type")) headers.set("Content-Type", variant.responseType === "file" ? fileType(variant.responseBody) : autoType);
    let body: BodyInit | null = variant.responseType === "empty" || [204, 205, 304].includes(variant.status) ? null : variant.responseBody;
    if (variant.responseType === "file") {
      try {
        const file = JSON.parse(variant.responseBody) as { name: string; mimeType: string; data: string };
        body = Buffer.from(file.data, "base64");
        if (!headers.has("content-type")) headers.set("Content-Type", file.mimeType || "application/octet-stream");
        if (!headers.has("content-disposition")) headers.set("Content-Disposition", `attachment; filename*=UTF-8''${encodeURIComponent(file.name.replace(/[\r\n]/g, ""))}`);
      } catch { body = "Invalid stored file response"; response = new Response(body, { status: 500, headers }); }
    }
    response ??= new Response(request.method === "HEAD" || [204, 205, 304].includes(variant.status) ? null : body, { status: variant.status, headers });
  }
  const durationMs = Math.round(performance.now() - started);
  await addRequestLog({ method: request.method, path: `${path}${url.search}`, status: response.status, matchedRuleId: variant?.id ?? null, matchedRuleName: matched ? `${matched.endpoint.name} · ${variant?.name}` : null, durationMs });
  return response;
}

function fileType(payload: string) {
  try { return (JSON.parse(payload) as { mimeType?: string }).mimeType || "application/octet-stream"; }
  catch { return "application/octet-stream"; }
}

async function readLimitedBody(stream: ReadableStream<Uint8Array>, limit: number) {
  const reader = stream.getReader(); const chunks: Uint8Array[] = []; let size = 0;
  try {
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      size += value.byteLength;
      if (size > limit) { await reader.cancel(); throw new RangeError("Request body too large"); }
      chunks.push(value);
    }
  } finally { reader.releaseLock(); }
  return Buffer.concat(chunks, size).toString("utf8");
}

export const GET = handle; export const POST = handle; export const PUT = handle; export const PATCH = handle; export const DELETE = handle; export const HEAD = handle;
export const OPTIONS = handle;
