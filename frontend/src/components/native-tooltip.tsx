import { cloneElement, type ReactElement } from "react";

type NativeTooltipProps = {
  title?: string;
  children: ReactElement;
};

export function NativeTooltip({ title, children }: NativeTooltipProps) {
  if (!title) return children;
  return cloneElement(children as ReactElement<{ title?: string }>, { title });
}
