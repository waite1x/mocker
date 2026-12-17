import { Input, FileButton, TextInput, Select, Popover, Stack, Text, Group } from "@mantine/core";
import { Branch, BranchList } from "./branch";
import { ActionIcon, Button, Card, Menu, Box } from "@mantine/core";
import { toast } from "@/components/toast";

import {
  createContext,
  useContext,
  useEffect,
  useRef,
  useState,
  type CSSProperties,
  type DragEvent,
  type PointerEvent,
} from "react";
import {
  Search,
  ListFilter,
  Braces,
  GripVertical,
  Download,
  Ellipsis,
  FileUp,
  FolderPlus,
  Pencil,
  Plus,
  Trash2,
} from "lucide-react";
import { api } from "@/lib/client-api";
import type { MockFolder, MockManagementTree, MockTreeEndpoint } from "@/lib/mock-types";
import { EndpointEditor } from "@/components/endpoint-editor";
import { VariantEditor } from "@/components/variant-editor";

import { appUrl } from "@/lib/utils";
import { usePreferences } from "@/lib/preferences";
import { ConfirmDialog, PromptDialog } from "@/components/managed-dialog";

const ROOT = "root";

type TreeSelection =
  | { type: "root" }
  | { type: "folder"; id: string }
  | { type: "endpoint"; id: string }
  | { type: "variant"; id: string; endpointId: string }
  | { type: "newEndpoint"; folderId: string }
  | { type: "newVariant"; endpointId: string; folderId?: string };

type TreeAction = "folder" | "endpoint" | "variant";
type TreeDragNode = { type: "folder" | "endpoint" | "variant"; id: string; endpointId?: string };
type TreeDropTarget = { type: "root" | "folder" | "endpoint"; id: string };
const TreeDragContext = createContext<{
  tree: MockManagementTree;
  move: (source: TreeDragNode, target: TreeDropTarget) => void;
  dragging: TreeDragNode | null;
  setDragging: (node: TreeDragNode | null) => void;
  openItems: Set<string>;
  toggleOpen: (value: string) => void;
} | null>(null);

export function MocksList() {
  const { t } = usePreferences();
  const [tree, setTree] = useState<MockManagementTree>({ folders: [], endpoints: [] });
  const [openItems, setOpenItems] = useState<Set<string>>(new Set());
  const [treeWidth, setTreeWidth] = useState(320);
  function toggleOpen(value: string) {
    setOpenItems((current) => {
      const next = new Set(current);
      if (next.has(value)) next.delete(value);
      else next.add(value);
      return next;
    });
  }
  const hasInitializedOpenItems = useRef(false);
  const [selection, setSelection] = useState<TreeSelection>({ type: "root" });
  const [loading, setLoading] = useState(true);
  const [dragging, setDragging] = useState<TreeDragNode | null>(null);
  const [folderPrompt, setFolderPrompt] = useState<{
    mode: "create" | "rename";
    folder?: MockFolder;
    parent: { folderId?: string; endpointId?: string };
  } | null>(null);
  const [pendingConfirm, setPendingConfirm] = useState<{ description: string; onConfirm: () => void } | null>(
    null,
  );

  async function reloadTree() {
    try {
      const result = await api<{ data: MockManagementTree }>("/api/tree");
      setTree(result.data);
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("common.failedLoad"));
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    void reloadTree();
  }, []);

  useEffect(() => {
    if (tree.folders.length === 0 && tree.endpoints.length === 0) return;
    const validItems = new Set<string>([
      ...tree.folders.map((folder) => `folder:${folder.id}`),
      ...tree.endpoints.map((endpoint) => `endpoint:${endpoint.id}`),
    ]);
    setOpenItems((current) => {
      if (!hasInitializedOpenItems.current) {
        hasInitializedOpenItems.current = true;
        return validItems;
      }
      return new Set([...current].filter((item) => validItems.has(item)));
    });
  }, [tree]);

  function createFolder(parent: { folderId?: string; endpointId?: string } = {}) {
    setFolderPrompt({ mode: "create", parent });
  }

  async function saveFolderPrompt(name: string) {
    if (!folderPrompt || !name.trim()) return;
    const action = folderPrompt;
    setFolderPrompt(null);
    if (action.mode === "rename" && name.trim() === action.folder?.name) return;
    try {
      if (action.mode === "create") {
        const result = await api<{ data: MockFolder }>("/api/folders", {
          method: "POST",
          body: JSON.stringify({
            name,
            parentId: action.parent.folderId ?? null,
            parentEndpointId: action.parent.endpointId ?? null,
          }),
        });
        await reloadTree();
        setSelection({ type: "folder", id: result.data.id });
        toast.success(t("folders.created"));
      } else if (action.folder) {
        await api(`/api/folders/${action.folder.id}`, { method: "PUT", body: JSON.stringify({ name }) });
        await reloadTree();
        toast.success(t("folders.renamed"));
      }
    } catch (error) {
      toast.error(
        error instanceof Error
          ? error.message
          : action.mode === "create"
            ? t("folders.createFailed")
            : t("folders.renameFailed"),
      );
    }
  }

  function renameFolder(folder: MockFolder) {
    setFolderPrompt({ mode: "rename", folder, parent: {} });
  }

  async function performDeleteFolder(folder: MockFolder) {
    try {
      await api(`/api/folders/${folder.id}`, { method: "DELETE" });
      await reloadTree();
      if (selection.type === "folder" && selection.id === folder.id) {
        setSelection(
          folder.parentId
            ? { type: "folder", id: folder.parentId }
            : folder.parentEndpointId
              ? { type: "endpoint", id: folder.parentEndpointId }
              : { type: "root" },
        );
      }
      toast.success(t("folders.deleted"));
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("folders.deleteFailed"));
    }
  }

  function deleteFolder(folder: MockFolder) {
    const message = folder.responseEndpointId
      ? t("folders.deleteResponseFolderConfirm", { name: folder.name })
      : t("folders.deleteConfirm", { name: folder.name });
    setPendingConfirm({ description: message, onConfirm: () => void performDeleteFolder(folder) });
  }

  async function toggleEndpoint(endpoint: MockTreeEndpoint) {
    try {
      await api(`/api/endpoints/${endpoint.id}/toggle`, {
        method: "PATCH",
        body: JSON.stringify({ enabled: !endpoint.enabled }),
      });
      await reloadTree();
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("common.updateFailed"));
    }
  }

  async function toggleVariant(endpointId: string, variant: MockTreeEndpoint["variants"][number]) {
    try {
      await api(`/api/endpoints/${endpointId}/variants/${variant.id}/toggle`, {
        method: "PATCH",
        body: JSON.stringify({ enabled: !variant.enabled }),
      });
      await reloadTree();
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("endpoint.failedUpdate"));
    }
  }

  async function performRemoveVariant(endpointId: string, variant: MockTreeEndpoint["variants"][number]) {
    try {
      await api(`/api/endpoints/${endpointId}/variants/${variant.id}`, { method: "DELETE" });
      if (selection.type === "variant" && selection.id === variant.id)
        setSelection({ type: "endpoint", id: endpointId });
      await reloadTree();
      toast.success(t("endpoint.responseVariant"));
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("endpoint.deleteFailed"));
    }
  }

  function removeVariant(endpointId: string, variant: MockTreeEndpoint["variants"][number]) {
    setPendingConfirm({
      description: t("endpoint.deleteResponse", { name: variant.name }),
      onConfirm: () => void performRemoveVariant(endpointId, variant),
    });
  }

  async function moveVariant(endpoint: MockTreeEndpoint, variantId: string, offset: number) {
    const variants = [...endpoint.variants].sort((a, b) => a.position - b.position);
    const index = variants.findIndex((item) => item.id === variantId);
    const target = index + offset;
    if (index < 0 || target < 0 || target >= variants.length) return;
    [variants[index], variants[target]] = [variants[target], variants[index]];
    try {
      await api(`/api/endpoints/${endpoint.id}/variants/reorder`, {
        method: "POST",
        body: JSON.stringify({ ids: variants.map((item) => item.id) }),
      });
      await reloadTree();
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("endpoint.failedReorder"));
    }
  }

  async function moveTreeNode(source: TreeDragNode, target: TreeDropTarget) {
    try {
      await api("/api/tree/move", {
        method: "POST",
        body: JSON.stringify({
          type: source.type,
          id: source.id,
          endpointId: source.endpointId,
          parentType: target.type,
          parentId: target.type === "root" ? "" : target.id,
        }),
      });
      await reloadTree();
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("common.updateFailed"));
    }
  }

  async function importFile(file?: File) {
    if (!file) return;
    if (file.size > 25 * 1024 * 1024) {
      toast.error(t("mocks.importFile"));
      return;
    }
    const folderId = selection.type === "folder" ? selection.id : selection.type === "root" ? ROOT : "";
    try {
      const result = await api<{ imported: number }>(
        `/api/endpoints/import?folderId=${encodeURIComponent(folderId)}`,
        { method: "POST", body: await file.text() },
      );
      toast.success(t("mocks.importedCount", { count: result.imported }));
      await reloadTree();
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("mocks.importFailed"));
    }
  }

  function startAction(action: TreeAction, context: { folderId?: string; endpointId?: string } = {}) {
    if (action === "folder") {
      void createFolder(context);
      return;
    }
    if (action === "endpoint") {
      setSelection({ type: "newEndpoint", folderId: context.folderId ?? "root" });
      return;
    }
    if (context.endpointId)
      setSelection({ type: "newVariant", endpointId: context.endpointId, folderId: context.folderId });
  }

  const [search, setSearch] = useState("");
  const [method, setMethod] = useState("all");
  const [status, setStatus] = useState("all");
  const query = search.trim().toLowerCase();
  const filtering = Boolean(query || method !== "all" || status !== "all");
  const visibleEndpoints = tree.endpoints.filter((endpoint) => {
    if (!filtering) return !endpoint.folderId;
    return (
      (method === "all" || endpoint.method === method) &&
      (status === "all" || endpoint.enabled === (status === "enabled")) &&
      (endpoint.name.toLowerCase().includes(query) || endpoint.path.toLowerCase().includes(query))
    );
  });
  function resetFilters() {
    setSearch("");
    setMethod("all");
    setStatus("all");
  }

  const selectedEndpoint =
    selection.type === "endpoint" ? tree.endpoints.find((item) => item.id === selection.id) : undefined;
  const selectedFolder =
    selection.type === "folder" ? tree.folders.find((item) => item.id === selection.id) : undefined;
  const endpointForVariant =
    selection.type === "variant"
      ? selection.endpointId
      : selection.type === "newVariant"
        ? selection.endpointId
        : undefined;
  const variantId = selection.type === "variant" ? selection.id : undefined;
  const canCreateFolder = selection.type !== "variant" && selection.type !== "newVariant";
  const canCreateEndpoint =
    selection.type !== "endpoint" &&
    selection.type !== "variant" &&
    selection.type !== "newVariant" &&
    !(selection.type === "folder" && Boolean(selectedFolder?.responseEndpointId));
  const canAddResponse =
    selection.type === "endpoint" ||
    selection.type === "variant" ||
    (selection.type === "folder" && Boolean(selectedFolder?.responseEndpointId));
  return (
    <div className="flex min-h-0 flex-1 flex-col p-3">
      <div
        className="grid min-h-0 flex-1 grid-cols-1 grid-rows-[minmax(8rem,30%)_minmax(0,1fr)] gap-4 xl:gap-0 xl:grid-cols-[var(--tree-width)_8px_minmax(0,1fr)] xl:grid-rows-1"
        style={{ "--tree-width": `${treeWidth}px` } as CSSProperties}
      >
        <Card withBorder className="overflow-y-auto">
          <div className="flex min-h-full flex-col gap-3">
            <div className="flex items-center justify-between px-1 py-1">
              <h2 className="text-sm font-semibold">
                <Button variant="subtle" onClick={() => setSelection({ type: "root" })}>
                  {t("folders.title")}
                </Button>
              </h2>
              <FileButton
                inputProps={{
                  onClick: (event) => {
                    event.currentTarget.value = "";
                  },
                }}
                accept="application/json,.json"
                onChange={(file) => void importFile(file ?? undefined)}
              >
                {(props) => (
                  <Menu>
                    <Menu.Target>
                      <ActionIcon
                        type="button"
                        variant="subtle"
                        size="xs"
                        aria-label={t("folders.actions")}
                        title={t("folders.actions")}
                      >
                        <Ellipsis size={16} />
                      </ActionIcon>
                    </Menu.Target>
                    <Menu.Dropdown>
                      <Menu.Item
                        onClick={() => window.location.assign(appUrl("/api/endpoints/export"))}
                        leftSection={<Download size={16} />}
                      >
                        {t("mocks.export")}
                      </Menu.Item>
                      <Menu.Item
                        disabled={
                          selection.type !== "root" &&
                          (selection.type !== "folder" || Boolean(selectedFolder?.responseEndpointId))
                        }
                        onClick={props.onClick}
                        leftSection={<FileUp size={16} />}
                      >
                        {t("mocks.import")}
                      </Menu.Item>
                      <Menu.Item
                        disabled={!canCreateFolder}
                        onClick={() =>
                          startAction(
                            "folder",
                            selection.type === "folder"
                              ? { folderId: selection.id }
                              : selection.type === "endpoint"
                                ? { endpointId: selection.id }
                                : {},
                          )
                        }
                        leftSection={<FolderPlus size={16} />}
                      >
                        {t("folders.create")}
                      </Menu.Item>
                      <Menu.Item
                        disabled={!canCreateEndpoint}
                        onClick={() =>
                          startAction("endpoint", selection.type === "folder" ? { folderId: selection.id } : {})
                        }
                        leftSection={<Plus size={16} />}
                      >
                        {t("common.newApi")}
                      </Menu.Item>
                      {canAddResponse && (
                        <Menu.Item
                          onClick={() =>
                            startAction(
                              "variant",
                              selection.type === "endpoint"
                                ? { endpointId: selection.id }
                                : selection.type === "variant"
                                  ? { endpointId: selection.endpointId }
                                  : {
                                      endpointId: selectedFolder?.responseEndpointId ?? undefined,
                                      folderId: selection.type === "folder" ? selection.id : undefined,
                                    },
                            )
                          }
                          leftSection={<Plus size={16} />}
                        >
                          {t("common.addResponse")}
                        </Menu.Item>
                      )}
                    </Menu.Dropdown>
                  </Menu>
                )}
              </FileButton>
            </div>
            <Group gap="xs" wrap="nowrap">
              <TextInput
                flex={1}
                miw={0}
                size="xs"
                leftSection={<Search size={15} />}
                rightSection={
                  search && (
                    <Input.ClearButton onClick={() => setSearch("")} aria-label={t("mocks.resetFilters")} />
                  )
                }
                rightSectionPointerEvents="all"
                aria-label={t("mocks.searchEndpoints")}
                placeholder={t("mocks.searchEndpoints")}
                value={search}
                onChange={(event) => setSearch(event.currentTarget.value)}
              />
              <Popover position="bottom-end" width={240} withArrow>
                <Popover.Target>
                  <ActionIcon
                    variant={method === "all" && status === "all" ? "default" : "filled"}
                    aria-label={t("mocks.filterEndpoints")}
                  >
                    <ListFilter size={16} />
                  </ActionIcon>
                </Popover.Target>
                <Popover.Dropdown>
                  <Stack gap="sm">
                    <Select
                      comboboxProps={{ withinPortal: false }}
                      allowDeselect={false}
                      label={t("common.method")}
                      value={method}
                      onChange={(value) => setMethod(value ?? "all")}
                      data={[
                        { value: "all", label: t("common.allMethods") },
                        "GET",
                        "POST",
                        "PUT",
                        "PATCH",
                        "DELETE",
                        "HEAD",
                        "OPTIONS",
                        "ANY",
                      ]}
                    />
                    <Select
                      comboboxProps={{ withinPortal: false }}
                      allowDeselect={false}
                      label={t("common.status")}
                      value={status}
                      onChange={(value) => setStatus(value ?? "all")}
                      data={[
                        { value: "all", label: t("common.allStatuses") },
                        { value: "enabled", label: t("common.enabled") },
                        { value: "disabled", label: t("common.disabled") },
                      ]}
                    />
                    <Button size="xs" variant="subtle" disabled={!filtering} onClick={resetFilters}>
                      {t("mocks.resetFilters")}
                    </Button>
                  </Stack>
                </Popover.Dropdown>
              </Popover>
            </Group>
            {loading ? (
              <p className="px-2 py-4 text-sm ">{t("common.loading")}</p>
            ) : (
              <BranchList>
                <TreeDragContext.Provider
                  value={{ tree, move: moveTreeNode, dragging, setDragging, openItems, toggleOpen }}
                >
                  <Box
                    flex={1}
                    mih={80}
                    aria-label={t("folders.title")}
                    onDragOver={(event) => {
                      const target = { type: "root" as const, id: ROOT };
                      if (
                        event.target !== event.currentTarget ||
                        !dragging ||
                        !canDropTreeNode(tree, dragging, target)
                      )
                        return;
                      event.preventDefault();
                      event.dataTransfer.dropEffect = "move";
                    }}
                    onDrop={(event) => {
                      const target = { type: "root" as const, id: ROOT };
                      if (
                        event.target !== event.currentTarget ||
                        !dragging ||
                        !canDropTreeNode(tree, dragging, target)
                      )
                        return;
                      event.preventDefault();
                      void moveTreeNode(dragging, target);
                      setDragging(null);
                    }}
                  >
                    {!filtering &&
                      tree.folders
                        .filter((folder) => !folder.parentId && !folder.parentEndpointId)
                        .map((folder) => (
                          <FolderBranch
                            key={folder.id}
                            folder={folder}
                            folders={tree.folders}
                            endpoints={tree.endpoints}
                            selection={selection}
                            onSelect={setSelection}
                            onAction={startAction}
                            onRename={renameFolder}
                            onDelete={deleteFolder}
                            onToggleEndpoint={toggleEndpoint}
                            onToggleVariant={toggleVariant}
                            onRemoveVariant={removeVariant}
                            onMoveVariant={moveVariant}
                            t={t}
                          />
                        ))}
                    {filtering && !visibleEndpoints.length && (
                      <Stack align="center" gap="xs" py="sm">
                        <Text size="sm" c="dimmed">
                          {t("mocks.noResults")}
                        </Text>
                        <Button size="xs" variant="subtle" onClick={resetFilters}>
                          {t("mocks.resetFilters")}
                        </Button>
                      </Stack>
                    )}
                    {visibleEndpoints.map((endpoint) => (
                      <EndpointBranch
                        key={endpoint.id}
                        endpoint={endpoint}
                        folders={tree.folders}
                        endpoints={tree.endpoints}
                        selection={selection}
                        onSelect={setSelection}
                        onAction={startAction}
                        onRename={renameFolder}
                        onDelete={deleteFolder}
                        onToggleEndpoint={toggleEndpoint}
                        onToggleVariant={toggleVariant}
                        onRemoveVariant={removeVariant}
                        onMoveVariant={moveVariant}
                        t={t}
                      />
                    ))}
                  </Box>
                </TreeDragContext.Provider>
              </BranchList>
            )}
          </div>
        </Card>

        <div
          role="separator"
          aria-orientation="vertical"
          aria-label={t("folders.title")}
          aria-valuenow={treeWidth}
          tabIndex={0}
          className="hidden cursor-col-resize touch-none items-center justify-center xl:flex"
          onPointerDown={(event: PointerEvent<HTMLDivElement>) => {
            event.currentTarget.setPointerCapture(event.pointerId);
          }}
          onPointerMove={(event: PointerEvent<HTMLDivElement>) => {
            if (!(event.buttons & 1)) return;
            const bounds = event.currentTarget.parentElement?.getBoundingClientRect();
            if (!bounds) return;
            setTreeWidth(Math.min(Math.max(event.clientX - bounds.left, 256), bounds.width * 0.6));
          }}
          onKeyDown={(event) => {
            if (event.key === "ArrowLeft") setTreeWidth((width) => Math.max(256, width - 16));
            if (event.key === "ArrowRight") setTreeWidth((width) => width + 16);
          }}
        >
          <GripVertical size={16} />
        </div>
        <Card withBorder>
          <div className="h-full min-h-0 overflow-y-auto">
            {selection.type === "endpoint" && selectedEndpoint && (
              <EndpointEditor
                key={selectedEndpoint.id}
                treeEnabled={selectedEndpoint.enabled}
                id={selectedEndpoint.id}
                embedded
                onSaved={() => void reloadTree()}
                onDeleted={() => {
                  setSelection(
                    selectedEndpoint.folderId
                      ? { type: "folder", id: selectedEndpoint.folderId }
                      : { type: "root" },
                  );
                  void reloadTree();
                }}
              />
            )}
            {selection.type === "newEndpoint" && (
              <EndpointEditor
                key={`new-${selection.folderId}`}
                folderId={selection.folderId}
                embedded
                onSaved={(id) => {
                  setSelection({ type: "endpoint", id });
                  void reloadTree();
                }}
              />
            )}
            {(selection.type === "variant" || selection.type === "newVariant") && endpointForVariant && (
              <VariantEditor
                key={`${endpointForVariant}-${variantId ?? `new-${selection.type === "newVariant" ? (selection.folderId ?? "root") : "root"}`}`}
                endpointId={endpointForVariant}
                variantId={variantId}
                folderId={selection.type === "newVariant" ? selection.folderId : undefined}
                embedded
                onSaved={(id) => {
                  setSelection({ type: "variant", id, endpointId: endpointForVariant });
                  void reloadTree();
                }}
                onCancel={() => setSelection({ type: "endpoint", id: endpointForVariant })}
              />
            )}
            {(selection.type === "root" || selection.type === "folder") && (
              <div className="flex min-h-72 flex-col items-center justify-center gap-2 text-center">
                <Braces size={36} />
                <Text fw={500}>{selectedFolder?.name ?? t("folders.root")}</Text>
                <Group mt="sm" justify="center" gap="xs">
                  <Button
                    variant="default"
                    leftSection={<FolderPlus size={16} />}
                    onClick={() => createFolder({ folderId: selectedFolder?.id })}
                  >
                    {t("folders.create")}
                  </Button>
                  {selectedFolder?.responseEndpointId ? (
                    <Button
                      leftSection={<Plus size={16} />}
                      onClick={() =>
                        startAction("variant", {
                          endpointId: selectedFolder.responseEndpointId ?? undefined,
                          folderId: selectedFolder.id,
                        })
                      }
                    >
                      {t("common.addResponse")}
                    </Button>
                  ) : (
                    <Button
                      leftSection={<Plus size={16} />}
                      onClick={() => startAction("endpoint", { folderId: selectedFolder?.id })}
                    >
                      {t("common.newApi")}
                    </Button>
                  )}
                </Group>
              </div>
            )}
          </div>
        </Card>
      </div>
      <PromptDialog
        open={Boolean(folderPrompt)}
        onOpenChange={(open) => {
          if (!open) setFolderPrompt(null);
        }}
        title={t(folderPrompt?.mode === "rename" ? "folders.renamePrompt" : "folders.namePrompt")}
        initialValue={folderPrompt?.folder?.name ?? ""}
        submitLabel={folderPrompt?.mode === "rename" ? t("folders.rename") : t("folders.create")}
        onSubmit={(name) => void saveFolderPrompt(name)}
      />
      <ConfirmDialog
        open={Boolean(pendingConfirm)}
        onOpenChange={(open) => {
          if (!open) setPendingConfirm(null);
        }}
        title={t("common.confirm")}
        description={pendingConfirm?.description ?? ""}
        confirmLabel={t("common.delete")}
        destructive
        onConfirm={() => {
          const action = pendingConfirm?.onConfirm;
          setPendingConfirm(null);
          action?.();
        }}
      />
    </div>
  );
}

function FolderBranch({
  folder,
  folders,
  endpoints,
  selection,
  onSelect,
  onAction,
  onRename,
  onDelete,
  onToggleEndpoint,
  onToggleVariant,
  onRemoveVariant,
  onMoveVariant,
  t,
}: {
  folder: MockFolder;
  folders: MockFolder[];
  endpoints: MockTreeEndpoint[];
  selection: TreeSelection;
  onSelect: (selection: TreeSelection) => void;
  onAction: (action: TreeAction, context: { folderId?: string; endpointId?: string }) => void;
  onRename: (folder: MockFolder) => void;
  onDelete: (folder: MockFolder) => void;
  onToggleEndpoint: (endpoint: MockTreeEndpoint) => void;
  onToggleVariant: (endpointId: string, variant: MockTreeEndpoint["variants"][number]) => void;
  onRemoveVariant: (endpointId: string, variant: MockTreeEndpoint["variants"][number]) => void;
  onMoveVariant: (endpoint: MockTreeEndpoint, variantId: string, offset: number) => void;
  t: ReturnType<typeof usePreferences>["t"];
}) {
  const childFolders = folders.filter((item) => item.parentId === folder.id);
  const childEndpoints = endpoints.filter((item) => item.folderId === folder.id);
  const responseOwner = folder.responseEndpointId
    ? endpoints.find((item) => item.id === folder.responseEndpointId)
    : undefined;
  const folderVariants = responseOwner?.variants.filter((item) => item.folderId === folder.id) ?? [];
  const selected = selection.type === "folder" && selection.id === folder.id;
  const actions = (
    <>
      {responseOwner ? (
        <>
          <Menu.Item
            onClick={() => onAction("variant", { endpointId: responseOwner.id, folderId: folder.id })}
            leftSection={<Plus size={16} />}
          >
            {t("common.addResponse")}
          </Menu.Item>
          <Menu.Item
            onClick={() => onAction("folder", { folderId: folder.id })}
            leftSection={<FolderPlus size={16} />}
          >
            {t("folders.addChild")}
          </Menu.Item>
        </>
      ) : (
        <>
          <Menu.Item
            onClick={() => onAction("folder", { folderId: folder.id })}
            leftSection={<FolderPlus size={16} />}
          >
            {t("folders.addChild")}
          </Menu.Item>
          <Menu.Item
            onClick={() => onAction("endpoint", { folderId: folder.id })}
            leftSection={<Plus size={16} />}
          >
            {t("common.newApi")}
          </Menu.Item>
        </>
      )}
      <Menu.Item onClick={() => onRename(folder)} leftSection={<Pencil size={16} />}>
        {t("folders.rename")}
      </Menu.Item>
      <Menu.Item onClick={() => onDelete(folder)} leftSection={<Trash2 size={16} />}>
        {t("folders.delete")}
      </Menu.Item>
    </>
  );
  return (
    <TreeRow
      id={folder.id}
      selected={selected}
      onSelect={() => onSelect({ type: "folder", id: folder.id })}
      dragNode={{ type: "folder", id: folder.id }}
      dropTarget={{ type: "folder", id: folder.id }}
      actions={actions}
      label={folder.name}
    >
      {childFolders.map((item) => (
        <FolderBranch
          key={item.id}
          folder={item}
          folders={folders}
          endpoints={endpoints}
          selection={selection}
          onSelect={onSelect}
          onAction={onAction}
          onRename={onRename}
          onDelete={onDelete}
          onToggleEndpoint={onToggleEndpoint}
          onToggleVariant={onToggleVariant}
          onRemoveVariant={onRemoveVariant}
          onMoveVariant={onMoveVariant}
          t={t}
        />
      ))}
      {childEndpoints.map((item) => (
        <EndpointBranch
          key={item.id}
          endpoint={item}
          folders={folders}
          endpoints={endpoints}
          selection={selection}
          onSelect={onSelect}
          onAction={onAction}
          onRename={onRename}
          onDelete={onDelete}
          onToggleEndpoint={onToggleEndpoint}
          onToggleVariant={onToggleVariant}
          onRemoveVariant={onRemoveVariant}
          onMoveVariant={onMoveVariant}
          t={t}
        />
      ))}
      {responseOwner &&
        folderVariants.map((variant) => {
          const index = responseOwner.variants.findIndex((item) => item.id === variant.id);
          return (
            <VariantBranch
              key={variant.id}
              variant={variant}
              endpointId={responseOwner.id}
              index={index}
              count={responseOwner.variants.length}
              selected={selection.type === "variant" && selection.id === variant.id}
              onSelect={() => onSelect({ type: "variant", id: variant.id, endpointId: responseOwner.id })}
              onToggle={() => onToggleVariant(responseOwner.id, variant)}
              onDelete={() => onRemoveVariant(responseOwner.id, variant)}
              onMove={(offset) => onMoveVariant(responseOwner, variant.id, offset)}
              t={t}
            />
          );
        })}
    </TreeRow>
  );
}

function EndpointBranch({
  endpoint,
  folders,
  endpoints,
  selection,
  onSelect,
  onAction,
  onRename,
  onDelete,
  onToggleEndpoint,
  onToggleVariant,
  onRemoveVariant,
  onMoveVariant,
  t,
}: {
  endpoint: MockTreeEndpoint;
  folders: MockFolder[];
  endpoints: MockTreeEndpoint[];
  selection: TreeSelection;
  onSelect: (selection: TreeSelection) => void;
  onAction: (action: TreeAction, context: { folderId?: string; endpointId?: string }) => void;
  onRename: (folder: MockFolder) => void;
  onDelete: (folder: MockFolder) => void;
  onToggleEndpoint: (endpoint: MockTreeEndpoint) => void;
  onToggleVariant: (endpointId: string, variant: MockTreeEndpoint["variants"][number]) => void;
  onRemoveVariant: (endpointId: string, variant: MockTreeEndpoint["variants"][number]) => void;
  onMoveVariant: (endpoint: MockTreeEndpoint, variantId: string, offset: number) => void;
  t: ReturnType<typeof usePreferences>["t"];
}) {
  const childFolders = folders.filter((folder) => folder.parentEndpointId === endpoint.id);
  const selected = selection.type === "endpoint" && selection.id === endpoint.id;
  const actions = (
    <>
      <Menu.Item
        onClick={() => onAction("folder", { endpointId: endpoint.id })}
        leftSection={<FolderPlus size={16} />}
      >
        {t("folders.addChild")}
      </Menu.Item>
      <Menu.Item onClick={() => onAction("variant", { endpointId: endpoint.id })} leftSection={<Plus size={16} />}>
        {t("common.addResponse")}
      </Menu.Item>
      <Menu.Item onClick={() => onToggleEndpoint(endpoint)} leftSection={<Braces size={16} />}>
        {t(endpoint.enabled ? "common.disableEndpoint" : "common.enableEndpoint")}
      </Menu.Item>
    </>
  );
  return (
    <TreeRow
      id={endpoint.id}
      selected={selected}
      onSelect={() => onSelect({ type: "endpoint", id: endpoint.id })}
      dragNode={{ type: "endpoint", id: endpoint.id }}
      dropTarget={{ type: "endpoint", id: endpoint.id }}
      tooltip={`${endpoint.method} ${endpoint.path}`}
      actions={actions}
      label={
        <Text component="span" size="sm" c={endpoint.enabled ? undefined : "dimmed"}>
          {endpoint.method} · {endpoint.name}
          {!endpoint.enabled && ` (${t("common.disabled")})`}
        </Text>
      }
    >
      {childFolders.map((folder) => (
        <FolderBranch
          key={folder.id}
          folder={folder}
          folders={folders}
          endpoints={endpoints}
          selection={selection}
          onSelect={onSelect}
          onAction={onAction}
          onRename={onRename}
          onDelete={onDelete}
          onToggleEndpoint={onToggleEndpoint}
          onToggleVariant={onToggleVariant}
          onRemoveVariant={onRemoveVariant}
          onMoveVariant={onMoveVariant}
          t={t}
        />
      ))}
      {endpoint.variants
        .filter((variant) => !variant.folderId)
        .map((variant) => {
          const index = endpoint.variants.findIndex((item) => item.id === variant.id);
          return (
            <VariantBranch
              key={variant.id}
              variant={variant}
              endpointId={endpoint.id}
              index={index}
              count={endpoint.variants.length}
              selected={selection.type === "variant" && selection.id === variant.id}
              onSelect={() => onSelect({ type: "variant", id: variant.id, endpointId: endpoint.id })}
              onToggle={() => onToggleVariant(endpoint.id, variant)}
              onDelete={() => onRemoveVariant(endpoint.id, variant)}
              onMove={(offset) => onMoveVariant(endpoint, variant.id, offset)}
              t={t}
            />
          );
        })}
    </TreeRow>
  );
}

function VariantBranch({
  variant,
  endpointId,
  index,
  count,
  selected,
  onSelect,
  onToggle,
  onDelete,
  onMove,
  t,
}: {
  variant: MockTreeEndpoint["variants"][number];
  endpointId: string;
  index: number;
  count: number;
  selected: boolean;
  onSelect: () => void;
  onToggle: () => void;
  onDelete: () => void;
  onMove: (offset: number) => void;
  t: ReturnType<typeof usePreferences>["t"];
}) {
  const actions = (
    <>
      <Menu.Item onClick={onToggle}>{t(variant.enabled ? "common.disable" : "common.enable")}</Menu.Item>
      <Menu.Item disabled={index === 0} onClick={() => onMove(-1)}>
        {t("endpoint.moveUp")}
      </Menu.Item>
      <Menu.Item disabled={index === count - 1} onClick={() => onMove(1)}>
        {t("endpoint.moveDown")}
      </Menu.Item>
      <Menu.Item onClick={onDelete} leftSection={<Trash2 size={16} />}>
        {t("endpoint.deleteVariant")}
      </Menu.Item>
    </>
  );
  return (
    <TreeRow
      id={variant.id}
      selected={selected}
      onSelect={onSelect}
      dragNode={{ type: "variant", id: variant.id, endpointId }}
      actions={actions}
      label={variant.name}
    ></TreeRow>
  );
}

function TreeRow({
  id,
  selected,
  onSelect,
  dragNode,
  dropTarget,
  tooltip,
  actions,
  label,
  children,
}: {
  id: string;
  selected: boolean;
  onSelect: () => void;
  dragNode?: TreeDragNode;
  dropTarget?: TreeDropTarget;
  tooltip?: string;
  actions: React.ReactNode;
  label: React.ReactNode;
  children?: React.ReactNode;
}) {
  const dragContext = useContext(TreeDragContext);
  function onDragOver(event: DragEvent<HTMLElement>) {
    if (!dropTarget || !dragContext) return;
    const source = dragContext.dragging;
    if (source && canDropTreeNode(dragContext.tree, source, dropTarget)) {
      event.preventDefault();
      event.dataTransfer.dropEffect = "move";
    }
  }
  return (
    <Branch
      actions={actions}
      active={selected}
      title={tooltip}
      label={label}
      expanded={dropTarget ? dragContext?.openItems.has(`${dropTarget.type}:${id}`) : undefined}
      data-tree-id={id}
      draggable={Boolean(dragNode)}
      onDragStart={(event: React.DragEvent<HTMLElement>) => {
        if (!dragNode || !dragContext) return;
        dragContext.setDragging(dragNode);
        event.dataTransfer.setData("application/x-api-tree-node", JSON.stringify(dragNode));
        event.dataTransfer.effectAllowed = "move";
      }}
      onDragEnd={() => dragContext?.setDragging(null)}
      onDragOver={onDragOver}
      onDrop={(event: React.DragEvent<HTMLElement>) => {
        if (!dropTarget || !dragContext) return;
        const source = dragContext.dragging ?? readDragNode(event);
        if (!source || !canDropTreeNode(dragContext.tree, source, dropTarget)) return;
        event.preventDefault();
        dragContext.setDragging(null);
        dragContext.move(source, dropTarget);
      }}
      onSelect={() => {
        onSelect();
        if (dragNode?.type === "folder" || dragNode?.type === "endpoint")
          dragContext?.toggleOpen(`${dragNode.type}:${id}`);
      }}
    >
      {children}
    </Branch>
  );
}

function readDragNode(event: DragEvent): TreeDragNode | null {
  try {
    const value = JSON.parse(event.dataTransfer.getData("application/x-api-tree-node")) as TreeDragNode;
    return value &&
      (value.type === "folder" || value.type === "endpoint" || value.type === "variant") &&
      typeof value.id === "string"
      ? value
      : null;
  } catch {
    return null;
  }
}

function canDropTreeNode(tree: MockManagementTree, source: TreeDragNode, target: TreeDropTarget) {
  if (source.type === "endpoint") {
    const endpoint = tree.endpoints.find((item) => item.id === source.id);
    if (!endpoint) return false;
    if (target.type === "root") return Boolean(endpoint.folderId);
    if (target.type !== "folder" || endpoint.folderId === target.id) return false;
    return tree.folders.find((folder) => folder.id === target.id)?.responseEndpointId == null;
  }
  if (source.type === "variant") {
    const endpointId = source.endpointId;
    const endpoint = tree.endpoints.find((item) => item.id === endpointId);
    const variant = endpoint?.variants.find((item) => item.id === source.id);
    if (!variant || !endpoint) return false;
    if (target.type === "endpoint") return target.id === endpointId && Boolean(variant.folderId);
    if (target.type !== "folder") return false;
    const folder = tree.folders.find((item) => item.id === target.id);
    return Boolean(folder?.responseEndpointId === endpointId && variant.folderId !== target.id);
  }
  const folder = tree.folders.find((item) => item.id === source.id);
  if (!folder) return false;
  if (target.type === "endpoint")
    return folder.responseEndpointId === target.id && folder.parentEndpointId !== target.id;
  if (target.type === "root")
    return folder.responseEndpointId == null && Boolean(folder.parentId || folder.parentEndpointId);
  if (target.id === folder.id) return false;
  let ancestor = tree.folders.find((item) => item.id === target.id);
  while (ancestor) {
    if (ancestor.id === folder.id) return false;
    ancestor = ancestor.parentId ? tree.folders.find((item) => item.id === ancestor?.parentId) : undefined;
  }
  const destination = tree.folders.find((item) => item.id === target.id);
  return Boolean(
    destination &&
    destination.id !== folder.parentId &&
    destination.responseEndpointId === folder.responseEndpointId,
  );
}





