import { Button, Modal, TextInput } from "@mantine/core";
import { useClipboard } from "@mantine/hooks";
import { Check, Copy } from "lucide-react";
import { useState } from "react";
import { usePreferences } from "@/lib/preferences";

export function ProjectId({ id }: { id: string }) {
  const { locale } = usePreferences();
  const clipboard = useClipboard();
  const [manual, setManual] = useState(false);
  const label = locale === "zh-CN" ? "复制项目 ID" : locale === "zh-TW" ? "複製專案 ID" : "Copy project ID";

  return (
    <>
      <Button
        size="compact-sm"
        variant="subtle"
        aria-label={label}
        title={label + " · " + id}
        leftSection={clipboard.copied ? <Check size={15} /> : <Copy size={15} />}
        onClick={() => {
          if (!navigator.clipboard) return setManual(true);
          clipboard.copy(id);
        }}
      >
        ID
      </Button>
      <Modal opened={manual || Boolean(clipboard.error)} onClose={() => {
        setManual(false);
        clipboard.reset();
      }} title={label} centered>
        <TextInput aria-label={label} value={id} readOnly data-autofocus onFocus={(event) => event.currentTarget.select()} />
      </Modal>
    </>
  );
}
