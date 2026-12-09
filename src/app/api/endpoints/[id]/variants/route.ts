import { NextRequest, NextResponse } from "next/server";
import { variantSchema } from "@/lib/mock-schema";
import { createVariant } from "@/lib/mock-repository";
import { RequestBodyError, parseJsonBody } from "@/lib/http";

export const runtime = "nodejs";
export async function POST(request: NextRequest, context: { params: Promise<{ id: string }> }) {
  const { id } = await context.params;
  try {
    const data = await createVariant(id, variantSchema.parse(await parseJsonBody(request)));
    return data ? NextResponse.json({ data }, { status: 201 }) : NextResponse.json({ error: "找不到这个 API" }, { status: 404 });
  } catch (error) {
    if (error instanceof RequestBodyError) return NextResponse.json({ error: error.message }, { status: error.status });
    if (error && typeof error === "object" && "issues" in error) return NextResponse.json({ error: "条件响应无效", details: error.issues }, { status: 422 });
    throw error;
  }
}
