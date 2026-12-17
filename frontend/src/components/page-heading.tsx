import { Group, Title, Text, Box } from "@mantine/core";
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
    <Group justify="space-between" mb="lg">
      <Box>
        <Title order={2}>{title}</Title>
        {description && <Text c="dimmed">{description}</Text>}
      </Box>
      <Group gap="xs">{actions}</Group>
    </Group>
  );
}


