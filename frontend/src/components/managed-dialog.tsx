"use client";

import { useEffect, useId, useState } from "react";
import { Button, Dialog, DialogActions, DialogBody, DialogContent, DialogSurface, DialogTitle, DialogTrigger, Input } from "@fluentui/react-components";
import { DismissRegular } from "@fluentui/react-icons";
import { usePreferences } from "@/lib/preferences";

export function PromptDialog({ open, onOpenChange, title, description, initialValue = "", submitLabel, onSubmit }: {
  open: boolean; onOpenChange: (open: boolean) => void; title: string; description?: string; initialValue?: string; submitLabel: string; onSubmit: (value: string) => void;
}) {
  const { t } = usePreferences();
  const [value, setValue] = useState(initialValue);
  const formId = useId();
  useEffect(() => { if (open) setValue(initialValue); }, [open, initialValue]);

  return (
    <Dialog open={open} onOpenChange={(_, data) => onOpenChange(data.open)}>
      <DialogSurface>
        <DialogBody>
          <DialogTitle
            action={
              <DialogTrigger disableButtonEnhancement>
                <Button appearance="subtle" icon={<DismissRegular />} aria-label={t("common.close")} />
              </DialogTrigger>
            }
          >
            {title}
          </DialogTitle>
          {description && <DialogContent>{description}</DialogContent>}
          <DialogContent>
            <form
              id={formId}
              onSubmit={(event) => {
                event.preventDefault();
                onSubmit(value);
              }}
            >
              <Input className="w-full" autoFocus value={value} onChange={(event) => setValue(event.target.value)} maxLength={100} required />
            </form>
          </DialogContent>
          <DialogActions position="end">
            <Button type="button" appearance="outline" onClick={() => onOpenChange(false)}>
              {t("common.cancel")}
            </Button>
            <Button type="submit" form={formId} disabled={!value.trim()}>
              {submitLabel}
            </Button>
          </DialogActions>
        </DialogBody>
      </DialogSurface>
    </Dialog>
  );
}

export function ConfirmDialog({ open, onOpenChange, title, description, confirmLabel, destructive = false, onConfirm }: {
  open: boolean; onOpenChange: (open: boolean) => void; title: string; description: string; confirmLabel: string; destructive?: boolean; onConfirm: () => void;
}) {
  const { t } = usePreferences();
  return (
    <Dialog open={open} onOpenChange={(_, data) => onOpenChange(data.open)}>
      <DialogSurface>
        <DialogBody>
          <DialogTitle
            action={
              <DialogTrigger disableButtonEnhancement>
                <Button appearance="subtle" icon={<DismissRegular />} aria-label={t("common.close")} />
              </DialogTrigger>
            }
          >
            {title}
          </DialogTitle>
          <DialogContent>{description}</DialogContent>
          <DialogActions position="end">
            <Button type="button" appearance="outline" onClick={() => onOpenChange(false)}>
              {t("common.cancel")}
            </Button>
            <Button type="button" appearance={destructive ? "primary" : "primary"} onClick={onConfirm}>
              {confirmLabel}
            </Button>
          </DialogActions>
        </DialogBody>
      </DialogSurface>
    </Dialog>
  );
}


