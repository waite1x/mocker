import { NextRequest, NextResponse } from "next/server";
import { z } from "zod";
import { endpointBundleSchema } from "@/lib/mock-schema";
import { EndpointConflictError, importEndpoints } from "@/lib/mock-repository";
import { RequestBodyError, parseJsonBody } from "@/lib/http";

export const runtime = "nodejs";
const importSchema = z.object({ endpoints: z.array(endpointBundleSchema).min(1).max(500) });
export async function POST(request: NextRequest) {
  try {
    const data = importSchema.parse(await parseJsonBody(request, 25 * 1024 * 1024));
    return NextResponse.json({ imported: await importEndpoints(data.endpoints) }, { status: 201 });
  } catch (error) {
    if (error instanceof EndpointConflictError) return NextResponse.json({ error: error.message }, { status: 409 });
    if (error instanceof RequestBodyError) return NextResponse.json({ error: error.message }, { status: error.status });
    if (error && typeof error === "object" && "issues" in error) return NextResponse.json({ error: "导入文件格式有误", details: error.issues }, { status: 422 });
    throw error;
  }
}
