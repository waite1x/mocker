import { NextResponse } from "next/server";
import { withDatabase, rows } from "@/lib/db";

export const runtime = "nodejs";
export const dynamic = "force-dynamic";
export async function GET() {
  try {
    const result = await withDatabase((db) => rows<{ ok: number }>(db, "SELECT 1 AS ok")[0]);
    return NextResponse.json({ status: result?.ok === 1 ? "ok" : "error", timestamp: new Date().toISOString() }, { status: result?.ok === 1 ? 200 : 503, headers: { "Cache-Control": "no-store" } });
  } catch {
    return NextResponse.json({ status: "error", timestamp: new Date().toISOString() }, { status: 503, headers: { "Cache-Control": "no-store" } });
  }
}
