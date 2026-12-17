import { Badge } from "@mantine/core";

export function MethodBadge({ method }: { method: string }) {
  return <Badge variant="light">{method}</Badge>;
}


