import { ChevronDown, ChevronRight } from "lucide-react";
import { Box, HoverCard, Menu, NavLink, Text } from "@mantine/core";
import { createContext, useContext, useId, useState, type ComponentPropsWithoutRef, type ReactNode } from "react";

const BranchContext = createContext<{
  current: string | null;
  setCurrent: React.Dispatch<React.SetStateAction<string | null>>;
} | null>(null);

export function BranchList({ children }: { children: ReactNode }) {
  const [current, setCurrent] = useState<string | null>(null);
  return <BranchContext.Provider value={{ current, setCurrent }}>{children}</BranchContext.Provider>;
}

type BranchProps = Omit<ComponentPropsWithoutRef<"div">, "onSelect"> & {
  label: ReactNode;
  actions: ReactNode;
  expanded?: boolean;
  active?: boolean;
  onSelect: () => void;
};

export function Branch({ label, actions, expanded, active, onSelect, children, title, ...props }: BranchProps) {
  const id = useId();
  const tree = useContext(BranchContext);
  if (!tree) throw new Error("Branch requires BranchList");
  const opened = tree.current === id;
  function setOpened(next: boolean) {
    tree?.setCurrent((current) => (next ? id : current === id ? null : current));
  }
  const row = (
    <NavLink
      component="button"
      flex={1}
      miw={0}
      active={active}
      leftSection={
        expanded === undefined ? undefined : expanded ? <ChevronDown size={16} /> : <ChevronRight size={16} />
      }
      aria-expanded={expanded}
      label={
        <Text size="sm" truncate>
          {label}
        </Text>
      }
      onClick={onSelect}
      onKeyDown={(event) => {
        if (expanded !== undefined && event.key === (expanded ? "ArrowLeft" : "ArrowRight")) onSelect();
      }}
    />
  );
  return (
    <Box>
      <Menu
        transitionProps={{ duration: 0 }}
        opened={opened}
        onChange={setOpened}
        position="bottom-start"
        offset={2}
      >
        <Menu.ContextMenu>
          <Box
            {...props}
            onKeyDown={(event) => {
              if (event.key === "ContextMenu" || (event.shiftKey && event.key === "F10")) {
                event.preventDefault();
                const rect = event.currentTarget.getBoundingClientRect();
                event.currentTarget.dispatchEvent(
                  new MouseEvent("contextmenu", {
                    bubbles: true,
                    cancelable: true,
                    clientX: rect.left + 16,
                    clientY: rect.bottom,
                  }),
                );
              }
            }}
          >
            {title && !tree.current ? (
              <HoverCard position="top" withArrow openDelay={400} closeDelay={0}>
                <HoverCard.Target>{row}</HoverCard.Target>
                <HoverCard.Dropdown p="xs">
                  <Text size="xs">{title}</Text>
                </HoverCard.Dropdown>
              </HoverCard>
            ) : (
              row
            )}
          </Box>
        </Menu.ContextMenu>
        <Menu.Dropdown>{actions}</Menu.Dropdown>
      </Menu>
      {expanded && <Box pl="sm">{children}</Box>}
    </Box>
  );
}
