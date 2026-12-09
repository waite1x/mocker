import { NextRequest, NextResponse } from "next/server";
import { endpointSchema } from "@/lib/mock-schema";
import { deleteEndpoint, EndpointConflictError, getEndpoint, updateEndpoint } from "@/lib/mock-repository";
import { RequestBodyError, parseJsonBody } from "@/lib/http";

type Context = { params: Promise<{ id: string }> };
export const runtime = "nodejs";
export const dynamic = "force-dynamic";

export async function GET(_request: NextRequest, context: Context) {
  const { id } = await context.params; const data = await getEndpoint(id);
  return data ? NextResponse.json({ data }) : NextResponse.json({ error: "找不到这个 API" }, { status: 404 });
}

export async function PUT(request: NextRequest, context: Context) {
  const { id } = await context.params;
  try {
    const data = await updateEndpoint(id, endpointSchema.parse(await parseJsonBody(request)));
    return data ? NextResponse.json({ data }) : NextResponse.json({ error: "找不到这个 API" }, { status: 404 });
  } catch (error) {
    if (error instanceof EndpointConflictError) return NextResponse.json({ error: error.message }, { status: 409 });
    if (error instanceof RequestBodyError) return NextResponse.json({ error: error.message }, { status: error.status });
    if (error && typeof error === "object" && "issues" in error) return NextResponse.json({ error: "接口信息无效", details: error.issues }, { status: 422 });
    throw error;
  }
}

export async function DELETE(_request: NextRequest, context: Context) {
  const { id } = await context.params;
  return await deleteEndpoint(id) ? NextResponse.json({ success: true }) : NextResponse.json({ error: "找不到这个 API" }, { status: 404 });
}
