import { Button, Modal, Input } from "@lobehub/ui";

import { Check, Copy } from "lucide-react";
import { useState, useEffect } from "react";
import { usePreferences } from "@/lib/preferences";

export function ProjectId({ id }: { id: string }) {
  const { locale } = usePreferences();
  const [copied, setCopied] = useState(false);
  useEffect(() => {
    if (!copied) return;
    const timer = setTimeout(() => setCopied(false), 2000);
    return () => clearTimeout(timer);
  }, [copied]);
  const [manual, setManual] = useState(false);
  const label = locale === "zh-CN" ? "复制项目 ID" : locale === "zh-TW" ? "複製專案 ID" : "Copy project ID";

  return (
    <>
      <Button
        size="small"
        variant="ghost"
        aria-label={label}
        title={label + " · " + id}
        icon={copied ? <Check size={15} /> : <Copy size={15} />}
        onClick={() => {
          if (!navigator.clipboard) return setManual(true);
          void navigator.clipboard.writeText(id).then(
            () => setCopied(true),
            () => setManual(true),
          );
        }}
      >
        ID
      </Button>
      <Modal
        footer={null}
        open={manual}
        onCancel={() => {
          setManual(false);
        }}
        title={label}
        centered
      >
        <Input
          aria-label={label}
          value={id}
          readOnly
          autoFocus
          onFocus={(event) => event.currentTarget.select()}
        />
      </Modal>
    </>
  );
}
