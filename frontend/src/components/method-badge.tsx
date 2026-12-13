import { Badge } from "@fluentui/react-components";

export function MethodBadge({ method }: { method: string }) {
  return <Badge appearance="outline">{method}</Badge>;
}


