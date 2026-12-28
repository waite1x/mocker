import { Button, Modal, TextInput } from "@mantine/core";
import { useClipboard } from "@mantine/hooks";
import { Check, Copy } from "lucide-react";
import { useState } from "react";
import { usePreferences } from "@/lib/preferences";
import { NativeTooltip } from "@/components/native-tooltip";

export function ProjectId({ id }: { id: string }) {
  const { t } = usePreferences();
  const clipboard = useClipboard();
  const [manual, setManual] = useState(false);
  const label = t("projects.copyId");

  return (
    <>
      <NativeTooltip title={label + " · " + id}>
        <Button
          size="compact-sm"
          variant="subtle"
          aria-label={label}
          leftSection={clipboard.copied ? <Check size={15} /> : <Copy size={15} />}
          onClick={() => {
            if (!navigator.clipboard) return setManual(true);
            clipboard.copy(id);
          }}
        >
          {t("common.id")}
        </Button>
      </NativeTooltip>
      <Modal opened={manual || Boolean(clipboard.error)} onClose={() => {
        setManual(false);
        clipboard.reset();
      }} title={label} centered>
        <TextInput aria-label={label} value={id} readOnly data-autofocus onFocus={(event) => event.currentTarget.select()} />
      </Modal>
    </>
  );
}
