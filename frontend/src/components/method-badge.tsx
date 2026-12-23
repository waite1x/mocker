import { Tag as Badge } from "@lobehub/ui";

export function MethodBadge({ method }: { method: string }) {
  return <Badge>{method}</Badge>;
}
