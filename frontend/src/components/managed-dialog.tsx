import { Modal, Input, Flexbox, Button } from "@lobehub/ui";

import { useEffect, useId, useState } from "react";
import { usePreferences } from "@/lib/preferences";

export function PromptDialog({
  open,
  onOpenChange,
  title,
  description,
  initialValue = "",
  submitLabel,
  onSubmit,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: string;
  description?: string;
  initialValue?: string;
  submitLabel: string;
  onSubmit: (value: string) => void;
}) {
  const { t } = usePreferences();
  const [value, setValue] = useState(initialValue);
  const formId = useId();
  useEffect(() => {
    if (open) setValue(initialValue);
  }, [open, initialValue]);

  return (
    <Modal open={open} footer={null} onCancel={() => onOpenChange(false)} centered title={title}>
      {description && <p className="mb-4">{description}</p>}
      <form
        id={formId}
        onSubmit={(event) => {
          event.preventDefault();
          onSubmit(value);
        }}
      >
        <Input
          aria-label={title}
          autoFocus
          value={value}
          onChange={(event) => setValue(event.target.value)}
          required
          maxLength={100}
        />
      </form>
      <Flexbox horizontal gap={12} justify="end" className="mt-6">
        <Button onClick={() => onOpenChange(false)}>{t("common.cancel")}</Button>
        <Button variant="primary" htmlType="submit" form={formId} disabled={!value.trim()}>
          {submitLabel}
        </Button>
      </Flexbox>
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
    <Modal open={open} footer={null} onCancel={() => onOpenChange(false)} centered title={title}>
      {description && <p className="mb-4">{description}</p>}

      <Flexbox horizontal gap={12} justify="end" className="mt-6">
        <Button onClick={() => onOpenChange(false)}>{t("common.cancel")}</Button>
        <Button variant={destructive ? "destructive" : "primary"} onClick={onConfirm}>
          {confirmLabel}
        </Button>
      </Flexbox>
    </Modal>
  );
}
