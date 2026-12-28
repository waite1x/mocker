import { Center, Text } from "@mantine/core";
import { httpMethodBadge } from "@/lib/http-method-badge";
import { NativeTooltip } from "@/components/native-tooltip";

export function HttpMethodText({ method }: { method: string }) {
  const badge = httpMethodBadge(method);
  return (
    <NativeTooltip title={badge.fullLabel}>
      <Center component="span" w={36} h={20} flex="0 0 36px" aria-label={badge.fullLabel}>
        <Text component="span" size="xs" fw={700} lh={1} c={badge.color}>
          {badge.label}
        </Text>
      </Center>
    </NativeTooltip>
  );
}
