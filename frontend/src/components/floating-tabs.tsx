import { FloatingIndicator } from "@mantine/core";
import { useCallback, useRef, useState } from "react";

export function useFloatingTabs(value: string | null) {
  const [parent, setParent] = useState<HTMLDivElement | null>(null);
  const [controlsRefs, setControlsRefs] = useState<Record<string, HTMLButtonElement | null>>({});
  const controlRefCallbacks = useRef<Record<string, (node: HTMLButtonElement | null) => void>>({});
  const getControlRef = useCallback((tabValue: string) => {
    if (!controlRefCallbacks.current[tabValue]) {
      controlRefCallbacks.current[tabValue] = (node) =>
        setControlsRefs((current) => {
          if ((current[tabValue] ?? null) === node) return current;
          const next = { ...current };
          if (node) next[tabValue] = node;
          else delete next[tabValue];
          return next;
        });
    }
    return controlRefCallbacks.current[tabValue];
  }, []);

  return {
    listRef: setParent,
    tabRef: getControlRef,
    indicator: (
      <FloatingIndicator
        target={value ? controlsRefs[value] : null}
        parent={parent}
        className="floating-tabs-indicator"
      />
    ),
  };
}
