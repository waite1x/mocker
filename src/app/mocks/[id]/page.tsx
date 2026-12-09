import type { Metadata } from "next";
import { EndpointEditor } from "@/components/endpoint-editor";

export const metadata: Metadata = { title: "编辑 Mock API" };
export default async function EditMockPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return <EndpointEditor id={id} />;
}
