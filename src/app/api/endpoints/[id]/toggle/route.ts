import { NextRequest, NextResponse } from "next/server";
import { setEndpointEnabled } from "@/lib/mock-repository";
import { RequestBodyError, parseJsonBody } from "@/lib/http";

export const runtime = "nodejs";
export async function PATCH(request: NextRequest, context: { params: Promise<{ id: string }> }) {
  const { id } = await context.params;
  let body: { enabled?: unknown };
  try { body = await parseJsonBody(request, 1024 * 1024) as { enabled?: unknown }; }
  catch (error) { return NextResponse.json({ error: error instanceof RequestBodyError ? error.message : "请求内容无法读取" }, { status: error instanceof RequestBodyError ? error.status : 400 }); }
  if (typeof body.enabled !== "boolean") return NextResponse.json({ error: "enabled 必须是布尔值" }, { status: 400 });
  return await setEndpointEnabled(id, body.enabled) ? NextResponse.json({ success: true }) : NextResponse.json({ error: "找不到这个 API" }, { status: 404 });
}
