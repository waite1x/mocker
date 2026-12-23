import { Flexbox, Text } from "@lobehub/ui";
import type { ReactNode } from "react";

export function PageHeading({
  title,
  description,
  actions,
}: {
  title: string;
  description?: string;
  actions?: ReactNode;
}) {
  return (
    <Flexbox
      horizontal
      align="center"
      wrap="wrap"
      gap={16}
      justify="space-between"
      style={{ marginBottom: 20 }}
    >
      <Flexbox>
        <Text as="h2" weight={600} fontSize={22}>
          {title}
        </Text>
        {description && <Text type="secondary">{description}</Text>}
      </Flexbox>
      <Flexbox horizontal align="center" wrap="wrap" gap={8}>
        {actions}
      </Flexbox>
    </Flexbox>
  );
}
