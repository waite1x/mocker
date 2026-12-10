"use client";

import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { usePreferences } from "@/lib/preferences";

export function PromptDialog({ open, onOpenChange, title, description, initialValue = "", submitLabel, onSubmit }: {
  open: boolean; onOpenChange: (open: boolean) => void; title: string; description?: string; initialValue?: string; submitLabel: string; onSubmit: (value: string) => void;
}) {
  const [value, setValue] = useState(initialValue);
  useEffect(() => { if (open) setValue(initialValue); }, [open, initialValue]);
  return <Dialog open={open} onOpenChange={onOpenChange}><DialogContent>
    <form onSubmit={(event) => { event.preventDefault(); onSubmit(value); }}>
      <DialogHeader><DialogTitle>{title}</DialogTitle>{description && <DialogDescription>{description}</DialogDescription>}</DialogHeader>
      <Input autoFocus className="my-4" value={value} onChange={(event) => setValue(event.target.value)} maxLength={100} required />
      <DialogFooter><DialogActions submitLabel={submitLabel} disabled={!value.trim()} onCancel={() => onOpenChange(false)} /></DialogFooter>
    </form>
  </DialogContent></Dialog>;
}

export function ConfirmDialog({ open, onOpenChange, title, description, confirmLabel, destructive = false, onConfirm }: {
  open: boolean; onOpenChange: (open: boolean) => void; title: string; description: string; confirmLabel: string; destructive?: boolean; onConfirm: () => void;
}) {
  const { t } = usePreferences();
  return <Dialog open={open} onOpenChange={onOpenChange}><DialogContent>
    <DialogHeader><DialogTitle>{title}</DialogTitle><DialogDescription>{description}</DialogDescription></DialogHeader>
    <DialogFooter><Button type="button" variant="outline" onClick={() => onOpenChange(false)}>{t("common.cancel")}</Button><Button type="button" variant={destructive ? "destructive" : "default"} onClick={onConfirm}>{confirmLabel}</Button></DialogFooter>
  </DialogContent></Dialog>;
}

function DialogActions({ submitLabel, disabled, onCancel }: { submitLabel: string; disabled: boolean; onCancel: () => void }) {
  const { t } = usePreferences();
  return <><Button type="button" variant="outline" onClick={onCancel}>{t("common.cancel")}</Button><Button type="submit" disabled={disabled}>{submitLabel}</Button></>;
}
