import { useEffect, useEffectEvent, useRef } from "react";

export function useSaveCycle(enabled: boolean, save: () => void, modal = false) {
  const run = useEffectEvent(() => {
    if (!modal && document.querySelector('[role="dialog"], [role="alertdialog"]')) return;
    save();
  });
  useEffect(() => {
    if (!enabled) return;
    function shortcut(event: KeyboardEvent) {
      if (event.defaultPrevented || event.isComposing || event.altKey || event.shiftKey ||
          !(event.ctrlKey || event.metaKey) || event.key.toLowerCase() !== "s") return;
      if (!modal && document.querySelector('[role="dialog"], [role="alertdialog"]')) return;
      event.preventDefault();
      if (!event.repeat) run();
    }
    window.addEventListener("keydown", shortcut);
    return () => {
      window.removeEventListener("keydown", shortcut);
    };
  }, [enabled, modal]);
}

export function useEditorSave(ready: boolean, save: () => Promise<void>) {
  const formRef = useRef<HTMLFormElement>(null);
  const pending = useRef(false);

  async function submit() {
    if (!ready || pending.current) return;
    pending.current = true;
    try {
      await save();
    } catch {
      // The editor reports API errors.
    } finally {
      pending.current = false;
    }
  }

  useSaveCycle(ready, () => formRef.current?.requestSubmit());

  return {
    ref: formRef,
    onSubmit(event: React.FormEvent) {
      event.preventDefault();
      void submit();
    },
  };
}
