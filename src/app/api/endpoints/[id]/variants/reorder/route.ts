import { NextRequest, NextResponse } from "next/server";
import { reorderVariants } from "@/lib/mock-repository";
import { RequestBodyError, parseJsonBody } from "@/lib/http";

export const runtime = "nodejs";
export async function POST(request: NextRequest, context: { params: Promise<{ id: string }> }) {
  const { id } = await context.params;
  let body: { ids?: unknown };
  try { body = await parseJsonBody(request, 1024 * 1024) as { ids?: unknown }; }
  catch (error) { return NextResponse.json({ error: error instanceof RequestBodyError ? error.message : "请求内容无法读取" }, { status: error instanceof RequestBodyError ? error.status : 400 }); }
  if (!Array.isArray(body.ids) || body.ids.length > 500 || body.ids.some((item) => typeof item !== "string")) return NextResponse.json({ error: "ids 必须是字符串数组" }, { status: 400 });
  return await reorderVariants(id, body.ids) ? NextResponse.json({ success: true }) : NextResponse.json({ error: "条件响应顺序数据无效" }, { status: 422 });
}
