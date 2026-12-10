import { Badge } from "@/components/ui/badge";

export function MethodBadge({ method }: { method: string }) {
  return <Badge variant="outline" className="font-mono text-[10px]">{method}</Badge>;
}
