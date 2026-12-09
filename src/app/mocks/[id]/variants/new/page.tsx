import { VariantEditor } from "@/components/variant-editor";
export default async function NewVariantPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return <VariantEditor endpointId={id} />;
}
