import { ChevronDown, ChevronRight } from "lucide-react";
import { usePreferences } from "@/lib/preferences";
import { ActionIcon, Box, Group, HoverCard, Menu, NavLink, Text } from "@mantine/core";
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
  icon?: ReactNode;
  actions: ReactNode;
  expanded?: boolean;
  onToggleExpanded?: () => void;
  active?: boolean;
  onSelect: () => void;
  dropPosition?: "before" | "inside" | "after";
  iconGap?: number;
};

export function Branch({ label, icon, actions, expanded, onToggleExpanded, active, onSelect, dropPosition, iconGap = 6, children, title, ...props }: BranchProps) {
  const id = useId();
  const { t } = usePreferences();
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
      style={dropPosition === "inside" ? { borderRadius: 4, background: "var(--mantine-primary-color-light)", outline: "2px solid var(--mantine-primary-color-filled)", outlineOffset: -2 } : undefined}
      pl={expanded === undefined ? undefined : 36}
      label={
        <Group gap={iconGap} wrap="nowrap">
          {icon && <Box component="span" c="dimmed" display="flex">{icon}</Box>}
          <Text size="sm" truncate>{label}</Text>
        </Group>
      }
      onClick={onSelect}
      onDoubleClick={onToggleExpanded}
      onKeyDown={(event) => {
        if (expanded !== undefined && event.key === (expanded ? "ArrowLeft" : "ArrowRight")) {
          event.preventDefault();
          onToggleExpanded?.();
        }
      }}
    />
  );
  return (
    <Box pos="relative">
      {dropPosition === "before" && <Box pos="absolute" top={0} left={8} right={8} h={2} bg="var(--mantine-primary-color-filled)" style={{ zIndex: 2, pointerEvents: "none" }} />}
      <Menu
        transitionProps={{ duration: 0 }}
        opened={opened}
        onChange={setOpened}
        position="bottom-start"
        offset={2}
      >
        <Menu.ContextMenu>
          <Box
            pos="relative"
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
            {expanded !== undefined && (
              <ActionIcon
                pos="absolute"
                left={4}
                top="50%"
                style={{ transform: "translateY(-50%)", zIndex: 1 }}
                variant="transparent"
                color="gray"
                aria-label={t(expanded ? "folders.collapse" : "folders.expand")}
                aria-expanded={expanded}
                onClick={onToggleExpanded}
              >
                {expanded ? <ChevronDown size={16} /> : <ChevronRight size={16} />}
              </ActionIcon>
            )}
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
      {dropPosition === "after" && <Box pos="absolute" bottom={0} left={8} right={8} h={2} bg="var(--mantine-primary-color-filled)" style={{ zIndex: 2, pointerEvents: "none" }} />}
      {expanded && <Box pl="sm">{children}</Box>}
    </Box>
  );
}
