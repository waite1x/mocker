import { VariantEditor } from "@/components/variant-editor";
export default async function EditVariantPage({ params }: { params: Promise<{ id: string; variantId: string }> }) {
  const { id, variantId } = await params;
  return <VariantEditor endpointId={id} variantId={variantId} />;
}
