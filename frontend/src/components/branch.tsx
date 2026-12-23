import { Tree, Tooltip, showContextMenu, type ContextMenuItem, type TreeDataNode } from "@lobehub/ui";
import type { HTMLAttributes, ReactNode } from "react";

export type BranchNode = Pick<
  HTMLAttributes<HTMLSpanElement>,
  "title" | "onDragOver" | "onDragLeave" | "onDrop"
> & {
  onDragStart?: (transfer: DataTransfer) => void;
  onDragEnd?: () => void;
  key: string;
  label: ReactNode;
  actions: ContextMenuItem[];
  active?: boolean;
  onSelect: () => void;
  dropPosition?: "before" | "inside" | "after";
  children?: BranchNode[];
};

export function RequestTree({
  nodes,
  dragging,
  expanded,
  onExpand,
}: {
  nodes: BranchNode[];
  dragging: boolean;
  expanded: Set<string>;
  onExpand: (keys: Set<string>) => void;
}) {
  const lookup = new Map<string, BranchNode>();
  const selectedKeys: string[] = [];
  function build(node: BranchNode): TreeDataNode {
    const {
      key,
      label,
      active,
      children,
      dropPosition,
      title,
      onDragStart,
      onDragEnd,
      onDragLeave,
      onDragOver,
      onDrop,
    } = node;
    lookup.set(key, node);
    if (active) selectedKeys.push(key);
    // Tree exposes the title slot but no per-row drag or double-click props.
    function bindRow(titleElement: HTMLSpanElement | null) {
      const row = titleElement?.closest<HTMLElement>('[role="treeitem"]');
      if (!row) return;
      const toggle = () => {
        const next = new Set(expanded);
        if (next.has(key)) next.delete(key);
        else next.add(key);
        onExpand(next);
      };
      if (children?.length) row.addEventListener("dblclick", toggle);
      if (!onDragStart) return () => row.removeEventListener("dblclick", toggle);
      const start = (event: DragEvent) => {
        if (event.dataTransfer) onDragStart(event.dataTransfer);
      };
      row.draggable = true;
      row.addEventListener("dragstart", start);
      if (onDragEnd) row.addEventListener("dragend", onDragEnd);
      return () => {
        row.removeEventListener("dblclick", toggle);
        row.removeAttribute("draggable");
        row.removeEventListener("dragstart", start);
        if (onDragEnd) row.removeEventListener("dragend", onDragEnd);
      };
    }
    const content = <span ref={bindRow}>{label}</span>;
    const indicator =
      dropPosition === "before"
        ? "border-t-2"
        : dropPosition === "after"
          ? "border-b-2"
          : dropPosition === "inside"
            ? "outline outline-offset-[-1px]"
            : "";
    return {
      key,
      title: (
        <>
          {title ? (
            <Tooltip title={title} openDelay={400}>
              {content}
            </Tooltip>
          ) : (
            content
          )}
          {/* Cover the native row only during drags so the switcher keeps its normal click behavior. */}
          {dragging && (
            <span
              aria-hidden
              className={"absolute inset-0 z-10 " + indicator}
              onDragLeave={onDragLeave}
              onDragOver={onDragOver}
              onDrop={onDrop}
            />
          )}
        </>
      ),
      children: children?.map(build),
    };
  }
  const treeData = nodes.map(build);
  return (
    <Tree
      blockNode
      styles={{
        node: { position: "relative", cursor: "default" },
        title: { cursor: "default" },
        switcher: { cursor: "default" },
      }}
      treeData={treeData}
      selectedKeys={selectedKeys}
      expandedKeys={[...expanded]}
      onExpand={(keys) => onExpand(new Set(keys))}
      onSelect={(_, { node }) => lookup.get(node.key)?.onSelect()}
      onRightClick={({ event, node }) => {
        event.preventDefault();
        showContextMenu(lookup.get(node.key)?.actions ?? []);
      }}
    />
  );
}
