export class RequestBodyError extends Error {
  constructor(message: string, readonly status: number) { super(message); }
}

export async function parseJsonBody(request: Request, limitBytes = 8 * 1024 * 1024): Promise<unknown> {
  const declaredLength = Number(request.headers.get("content-length") ?? 0);
  if (Number.isFinite(declaredLength) && declaredLength > limitBytes) throw new RequestBodyError("请求内容超过大小限制", 413);
  if (!request.body) throw new RequestBodyError("请求内容不是有效 JSON", 400);
  const reader = request.body.getReader(); const chunks: Uint8Array[] = []; let size = 0;
  let text: string;
  try {
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      size += value.byteLength;
      if (size > limitBytes) { await reader.cancel(); throw new RequestBodyError("请求内容超过大小限制", 413); }
      chunks.push(value);
    }
    text = Buffer.concat(chunks, size).toString("utf8");
  } catch (error) {
    if (error instanceof RequestBodyError) throw error;
    throw new RequestBodyError("无法读取请求内容", 400);
  } finally { reader.releaseLock(); }
  try { return JSON.parse(text) as unknown; }
  catch { throw new RequestBodyError("请求内容不是有效 JSON", 400); }
}

export function bodyErrorResponse(error: unknown) {
  if (error instanceof RequestBodyError) return Response.json({ error: error.message }, { status: error.status });
  return null;
}
