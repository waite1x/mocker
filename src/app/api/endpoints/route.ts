import { NextRequest, NextResponse } from "next/server";
import { endpointSchema } from "@/lib/mock-schema";
import { createEndpoint, EndpointConflictError, listEndpoints } from "@/lib/mock-repository";
import { RequestBodyError, parseJsonBody } from "@/lib/http";

export const runtime = "nodejs";
export const dynamic = "force-dynamic";

export async function GET(request: NextRequest) {
  const params = request.nextUrl.searchParams;
  const data = await listEndpoints({ search: params.get("search") ?? undefined, method: params.get("method") ?? undefined, enabled: params.get("enabled") ?? undefined });
  return NextResponse.json({ data });
}

export async function POST(request: NextRequest) {
  try {
    const input = endpointSchema.parse(await parseJsonBody(request));
    return NextResponse.json({ data: await createEndpoint(input) }, { status: 201 });
  } catch (error) {
    if (error instanceof EndpointConflictError) return NextResponse.json({ error: error.message }, { status: 409 });
    if (error instanceof RequestBodyError) return NextResponse.json({ error: error.message }, { status: error.status });
    if (error && typeof error === "object" && "issues" in error) return NextResponse.json({ error: "接口信息无效", details: error.issues }, { status: 422 });
    throw error;
  }
}
