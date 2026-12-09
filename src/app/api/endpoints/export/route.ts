import { NextResponse } from "next/server";
import { exportEndpoints } from "@/lib/mock-repository";

export const runtime = "nodejs";
export const dynamic = "force-dynamic";
export async function GET() {
  return new NextResponse(JSON.stringify({ version: 2, exportedAt: new Date().toISOString(), endpoints: await exportEndpoints() }, null, 2), {
    headers: { "Content-Type": "application/json; charset=utf-8", "Content-Disposition": "attachment; filename=mock-api-endpoints.json", "Cache-Control": "no-store" },
  });
}
