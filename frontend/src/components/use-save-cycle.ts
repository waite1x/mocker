import { useEffect, useEffectEvent, useRef } from "react";

export function useSaveCycle(enabled: boolean, save: (automatic: boolean) => void, modal = false) {
  const run = useEffectEvent((automatic: boolean) => {
    if (!modal && document.querySelector('[role="dialog"], [role="alertdialog"]')) return;
    save(automatic);
  });
  useEffect(() => {
    if (!enabled) return;
    function shortcut(event: KeyboardEvent) {
      if (event.defaultPrevented || event.isComposing || event.altKey || event.shiftKey ||
          !(event.ctrlKey || event.metaKey) || event.key.toLowerCase() !== "s") return;
      if (!modal && document.querySelector('[role="dialog"], [role="alertdialog"]')) return;
      event.preventDefault();
      if (!event.repeat) run(false);
    }
    const timer = window.setInterval(() => run(true), 10_000);
    window.addEventListener("keydown", shortcut);
    return () => {
      window.clearInterval(timer);
      window.removeEventListener("keydown", shortcut);
    };
  }, [enabled, modal]);
}

// Compare against the submitted snapshot so edits made during a write stay dirty.
export function useEditorSave(ready: boolean, data: unknown, save: (automatic: boolean) => Promise<void>) {
  const formRef = useRef<HTMLFormElement>(null);
  const baseline = useRef<string | undefined>(undefined);
  const pending = useRef(false);
  const snapshot = JSON.stringify(data);
  useEffect(() => {
    if (!ready) baseline.current = undefined;
    else baseline.current ??= snapshot;
  }, [ready, snapshot]);

  async function submit(automatic: boolean) {
    if (!ready || pending.current || (automatic && baseline.current === snapshot)) return;
    pending.current = true;
    try {
      await save(automatic);
      baseline.current = snapshot;
    } catch {
      // The editor reports API errors. Keep the previous baseline for retry.
    } finally {
      pending.current = false;
    }
  }

  useSaveCycle(ready, (automatic) => {
    if (!automatic) formRef.current?.requestSubmit();
    else if (baseline.current !== snapshot && formRef.current?.checkValidity()) void submit(true);
  });

  return {
    ref: formRef,
    onSubmit(event: React.FormEvent) {
      event.preventDefault();
      void submit(false);
    },
  };
}
