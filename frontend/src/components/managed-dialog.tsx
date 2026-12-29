import { useSaveCycle } from "./use-save-cycle";
import { Modal, Text, TextInput, Group, Button } from "@mantine/core";

import { useEffect, useId, useState } from "react";
import { usePreferences } from "@/lib/preferences";

export function PromptDialog({
  open,
  onOpenChange,
  title,
  description,
  initialValue = "",
  autoSave = false,
  submitLabel,
  onSubmit,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: string;
  description?: string;
  initialValue?: string;
  autoSave?: boolean;
  submitLabel: string;
  onSubmit: (value: string) => void;
}) {
  const { t } = usePreferences();
  const [value, setValue] = useState(initialValue);
  const formId = useId();
  useSaveCycle(open, (automatic) => {
    if (!value.trim() || (automatic && (!autoSave || value === initialValue))) return;
    (document.getElementById(formId) as HTMLFormElement | null)?.requestSubmit();
  }, true);
  useEffect(() => {
    if (open) setValue(initialValue);
  }, [open, initialValue]);

  return (
    <Modal
      opened={open}
      onClose={() => onOpenChange(false)}
      centered
      title={title}
      closeButtonProps={{ "aria-label": t("common.close") }}
    >
      {description && (
        <Text size="sm" mb="md">
          {description}
        </Text>
      )}
      <form
        id={formId}
        onSubmit={(event) => {
          event.preventDefault();
          onSubmit(value);
        }}
      >
        <TextInput
          aria-label={title}
          data-autofocus
          value={value}
          onChange={(event) => setValue(event.target.value)}
          required
          maxLength={100}
        />
      </form>
      <Group mt="lg" justify="end">
        <Button variant="default" onClick={() => onOpenChange(false)}>
          {t("common.cancel")}
        </Button>
        <Button type="submit" form={formId} disabled={!value.trim()}>
          {submitLabel}
        </Button>
      </Group>
    </Modal>
  );
}

export function ConfirmDialog({
  open,
  onOpenChange,
  title,
  description,
  confirmLabel,
  destructive = false,
  onConfirm,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: string;
  description: string;
  confirmLabel: string;
  destructive?: boolean;
  onConfirm: () => void;
}) {
  const { t } = usePreferences();
  return (
    <Modal
      opened={open}
      onClose={() => onOpenChange(false)}
      centered
      title={title}
      closeButtonProps={{ "aria-label": t("common.close") }}
    >
      {description && (
        <Text size="sm" mb="md">
          {description}
        </Text>
      )}

      <Group mt="lg" justify="end">
        <Button variant="default" onClick={() => onOpenChange(false)}>
          {t("common.cancel")}
        </Button>
        <Button color={destructive ? "red" : undefined} onClick={onConfirm}>
          {confirmLabel}
        </Button>
      </Group>
    </Modal>
  );
}
