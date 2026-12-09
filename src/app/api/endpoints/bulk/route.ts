import { NextRequest, NextResponse } from "next/server";
import { deleteEndpoints } from "@/lib/mock-repository";
import { RequestBodyError, parseJsonBody } from "@/lib/http";

export const runtime = "nodejs";
export async function POST(request: NextRequest) {
  let body: { ids?: unknown };
  try { body = await parseJsonBody(request, 1024 * 1024) as { ids?: unknown }; }
  catch (error) { return NextResponse.json({ error: error instanceof RequestBodyError ? error.message : "请求内容无法读取" }, { status: error instanceof RequestBodyError ? error.status : 400 }); }
  if (!Array.isArray(body.ids) || body.ids.length > 500 || body.ids.some((id) => typeof id !== "string")) return NextResponse.json({ error: "ids 必须是最多 500 个字符串组成的数组" }, { status: 400 });
  return NextResponse.json({ deleted: await deleteEndpoints(body.ids) });
}
