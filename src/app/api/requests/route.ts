import { NextRequest, NextResponse } from "next/server";
import { clearRequestLogs, listRequestLogs } from "@/lib/mock-repository";

export const runtime = "nodejs";
export const dynamic = "force-dynamic";

export async function GET(request: NextRequest) {
  const params = request.nextUrl.searchParams;
  const page = Number(params.get("page") ?? 1); const limit = Number(params.get("limit") ?? 25);
  const result = await listRequestLogs({ search: params.get("search") ?? undefined, method: params.get("method") ?? undefined, status: params.get("status") ?? undefined, page: Number.isFinite(page) ? page : 1, limit: Number.isFinite(limit) ? limit : 25 });
  return NextResponse.json(result);
}

export async function DELETE() {
  await clearRequestLogs();
  return NextResponse.json({ success: true });
}
