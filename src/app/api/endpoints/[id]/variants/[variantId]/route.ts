import { NextRequest, NextResponse } from "next/server";
import { variantSchema } from "@/lib/mock-schema";
import { deleteVariant, getVariant, updateVariant } from "@/lib/mock-repository";
import { RequestBodyError, parseJsonBody } from "@/lib/http";

type Context = { params: Promise<{ id: string; variantId: string }> };
export const runtime = "nodejs";

export async function GET(_request: NextRequest, context: Context) {
  const { id, variantId } = await context.params; const data = await getVariant(id, variantId);
  return data ? NextResponse.json({ data }) : NextResponse.json({ error: "找不到这条条件响应" }, { status: 404 });
}

export async function PUT(request: NextRequest, context: Context) {
  const { id, variantId } = await context.params;
  try {
    const data = await updateVariant(id, variantId, variantSchema.parse(await parseJsonBody(request)));
    return data ? NextResponse.json({ data }) : NextResponse.json({ error: "找不到这条条件响应" }, { status: 404 });
  } catch (error) {
    if (error instanceof RequestBodyError) return NextResponse.json({ error: error.message }, { status: error.status });
    if (error && typeof error === "object" && "issues" in error) return NextResponse.json({ error: "条件响应无效", details: error.issues }, { status: 422 });
    throw error;
  }
}

export async function DELETE(_request: NextRequest, context: Context) {
  const { id, variantId } = await context.params;
  return await deleteVariant(id, variantId) ? NextResponse.json({ success: true }) : NextResponse.json({ error: "找不到这条条件响应" }, { status: 404 });
}
