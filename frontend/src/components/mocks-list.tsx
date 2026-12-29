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
import { useSearchParams } from "react-router-dom";
import {
  Search,
  ListFilter,
  Braces,
  Copy,
  GripVertical,
  Download,
  Ellipsis,
  FileUp,
  FolderPlus,
  Pencil,
  Plus,
  Trash2,
  Folder,
  GitBranch,
  ArrowDown,
  ArrowUp,
  Power,
} from "lucide-react";
import { useMockProject } from "@/components/mock-project";
import type { MockEndpoint, MockFolder, MockManagementTree, MockTreeEndpoint, MockVariant } from "@/lib/mock-types";
import { EndpointEditor } from "@/components/endpoint-editor";
import { VariantEditor } from "@/components/variant-editor";
import { HttpMethodText } from "@/components/http-method-text";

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

type TreeAction = "folder" | "endpoint" | "variant" | "copyEndpoint" | "deleteEndpoint";
type TreeDragNode = { type: "folder" | "endpoint" | "variant"; id: string; endpointId?: string };
type TreeDropTarget = { type: "root" | TreeDragNode["type"]; id: string; position?: "before" | "after" };

function copiedNodeName(name: string, suffix: string, existingNames: Set<string>) {
  for (let index = 1; ; index++) {
    const marker = ` (${suffix}${index > 1 ? ` ${index}` : ""})`;
    const trimmedName = Array.from(name).slice(0, 100 - Array.from(marker).length).join("");
    const copiedName = `${trimmedName}${marker}`;
    if (!existingNames.has(copiedName)) return copiedName;
  }
}

const TreeDragContext = createContext<{
  tree: MockManagementTree;
  move: (source: TreeDragNode, target: TreeDropTarget) => void;
  dragging: TreeDragNode | null;
  setDragging: (node: TreeDragNode | null) => void;
  hoverTarget: TreeDropTarget | null;
  setHoverTarget: (target: TreeDropTarget | null) => void;
  openItems: Set<string>;
  toggleOpen: (value: string) => void;
} | null>(null);

export function MocksList() {
  const { t } = usePreferences();
  const { api, exportUrl } = useMockProject();
  const [searchParams, setSearchParams] = useSearchParams();
  const focusEndpointId = searchParams.get("endpointId") ?? "";
  const focusVariantId = searchParams.get("variantId") ?? "";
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
  const handledFocus = useRef("");
  const [selection, setSelection] = useState<TreeSelection>({ type: "root" });
  const [loading, setLoading] = useState(true);
  const [dragging, setDragging] = useState<TreeDragNode | null>(null);
  const [hoverTarget, setHoverTarget] = useState<TreeDropTarget | null>(null);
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
      const result = await api<{ data: MockManagementTree }>("/tree");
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

  useEffect(() => {
    if (!focusVariantId || loading) return;
    const focusKey = `${focusEndpointId}:${focusVariantId}`;
    if (handledFocus.current === focusKey) return;
    handledFocus.current = focusKey;

    const endpoint = focusEndpointId
      ? tree.endpoints.find((item) => item.id === focusEndpointId)
      : tree.endpoints.find((item) => item.variants.some((variantItem) => variantItem.id === focusVariantId));
    const variant = endpoint?.variants.find((item) => item.id === focusVariantId);
    if (!endpoint || !variant) {
      toast.error(t("requests.matchedTargetMissing"));
    } else {
      const expanded = new Set<string>([`endpoint:${endpoint.id}`]);
      const addFolderPath = (startId?: string | null) => {
        let folderId = startId;
        const visited = new Set<string>();
        while (folderId && !visited.has(folderId)) {
          visited.add(folderId);
          const folder = tree.folders.find((item) => item.id === folderId);
          if (!folder) break;
          expanded.add(`folder:${folder.id}`);
          if (folder.parentEndpointId === endpoint.id) break;
          folderId = folder.parentId;
        }
      };
      addFolderPath(endpoint.folderId);
      addFolderPath(variant.folderId);
      setSelection({ type: "variant", id: variant.id, endpointId: endpoint.id });
      setOpenItems((current) => new Set([...current, ...expanded]));
      requestAnimationFrame(() => {
        requestAnimationFrame(() => {
          document.querySelector<HTMLElement>(`[data-tree-id="${variant.id}"]`)?.scrollIntoView({ block: "center" });
        });
      });
    }

    const nextParams = new URLSearchParams(searchParams);
    nextParams.delete("endpointId");
    nextParams.delete("variantId");
    setSearchParams(nextParams, { replace: true });
  }, [focusEndpointId, focusVariantId, loading, searchParams, setSearchParams, t, tree]);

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
        const result = await api<{ data: MockFolder }>("/folders", {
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
        await api(`/folders/${action.folder.id}`, { method: "PUT", body: JSON.stringify({ name }) });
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
      await api(`/folders/${folder.id}`, { method: "DELETE" });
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
      await api(`/endpoints/${endpoint.id}/toggle`, {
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
      await api(`/endpoints/${endpointId}/variants/${variant.id}/toggle`, {
        method: "PATCH",
        body: JSON.stringify({ enabled: !variant.enabled }),
      });
      await reloadTree();
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("endpoint.failedUpdate"));
    }
  }

  async function copyEndpoint(endpoint: MockTreeEndpoint) {
    const name = copiedNodeName(
      endpoint.name,
      t("common.copySuffix"),
      new Set(tree.endpoints.map((item) => item.name)),
    );
    try {
      const result = await api<{ data: MockEndpoint }>(`/endpoints/${endpoint.id}/copy`, {
        method: "POST",
        body: JSON.stringify({ name }),
      });
      await reloadTree();
      setSelection({ type: "endpoint", id: result.data.id });
      toast.success(t("endpoint.endpointCopied", { path: result.data.path }));
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("endpoint.copyFailed"));
    }
  }

  async function copyVariant(endpointId: string, variant: MockTreeEndpoint["variants"][number]) {
    const endpoint = tree.endpoints.find((item) => item.id === endpointId);
    if (!endpoint) return;
    const name = copiedNodeName(
      variant.name,
      t("common.copySuffix"),
      new Set(endpoint.variants.map((item) => item.name)),
    );
    try {
      const result = await api<{ data: MockVariant }>(
        `/endpoints/${endpointId}/variants/${variant.id}/copy`,
        { method: "POST", body: JSON.stringify({ name }) },
      );
      await reloadTree();
      setSelection({ type: "variant", id: result.data.id, endpointId });
      toast.success(t("endpoint.responseCopied"));
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("endpoint.copyFailed"));
    }
  }

  async function performRemoveVariant(endpointId: string, variant: MockTreeEndpoint["variants"][number]) {
    try {
      await api(`/endpoints/${endpointId}/variants/${variant.id}`, { method: "DELETE" });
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
      await api(`/endpoints/${endpoint.id}/variants/reorder`, {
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
      if (source.type === "variant" && target.position) {
        const endpoint = tree.endpoints.find((item) => item.id === source.endpointId);
        if (!endpoint) return;
        const variants = endpoint.variants;
        const folder = variants.find((v) => v.id === source.id)?.folderId;
        const siblings = variants.filter((v) => v.folderId === folder && v.id !== source.id).map((v) => v.id);
        const index = siblings.indexOf(target.id);
        if (index < 0) return;
        siblings.splice(index + Number(target.position === "after"), 0, source.id);
        let slot = 0;
        const ids = variants.map((v) => v.folderId === folder ? siblings[slot++] : v.id);
        await api(`/endpoints/${endpoint.id}/variants/reorder`, {
          method: "POST", body: JSON.stringify({ ids }),
        });
        await reloadTree();
        return;
      }
      await api("/tree/move", {
        method: "POST",
        body: JSON.stringify({
          type: source.type,
          id: source.id,
          endpointId: source.endpointId,
          position: target.position,
          targetId: target.position ? target.id : undefined,
          parentType: target.position ? undefined : target.type,
          parentId: target.position || target.type === "root" ? "" : target.id,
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
        `/endpoints/import?folderId=${encodeURIComponent(folderId)}`,
        { method: "POST", body: await file.text() },
      );
      toast.success(t("mocks.importedCount", { count: result.imported }));
      await reloadTree();
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("mocks.importFailed"));
    }
  }

  async function deleteEndpoint(endpoint: MockTreeEndpoint) {
    try {
      await api(`/endpoints/${endpoint.id}`, { method: "DELETE" });
      setSelection((current) => {
        const belongsToEndpoint =
          (current.type === "endpoint" && current.id === endpoint.id) ||
          ("endpointId" in current && current.endpointId === endpoint.id) ||
          (current.type === "folder" && tree.folders.some(
            (folder) => folder.id === current.id && folder.responseEndpointId === endpoint.id,
          ));
        if (!belongsToEndpoint) return current;
        return endpoint.folderId ? { type: "folder", id: endpoint.folderId } : { type: "root" };
      });
      toast.success(t("endpoint.endpointDeleted"));
      await reloadTree();
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("endpoint.deleteFailed"));
    }
  }

  function startAction(action: TreeAction, context: { folderId?: string; endpointId?: string } = {}) {
    if (action === "copyEndpoint") {
      const endpoint = tree.endpoints.find((item) => item.id === context.endpointId);
      if (endpoint) void copyEndpoint(endpoint);
      return;
    }
    if (action === "deleteEndpoint") {
      const endpoint = tree.endpoints.find((item) => item.id === context.endpointId);
      if (endpoint) {
        setPendingConfirm({
          description: `${endpoint.name} (${endpoint.method} ${endpoint.path}) · ${t("endpoint.deletingEndpoint")}`,
          onConfirm: () => void deleteEndpoint(endpoint),
        });
      }
      return;
    }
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
                        onClick={() => window.location.assign(exportUrl)}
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
                      withAlignedLabels
                      checkIconPosition="right"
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
                      withAlignedLabels
                      checkIconPosition="right"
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
                  value={{ tree, move: moveTreeNode, dragging, setDragging, hoverTarget, setHoverTarget, openItems, toggleOpen }}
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
                      ) {
                        if (dragging) event.dataTransfer.dropEffect = "none";
                        setHoverTarget(null);
                        return;
                      }
                      event.preventDefault();
                      event.dataTransfer.dropEffect = "move";
                      setHoverTarget((current) => current?.type === target.type && current.id === target.id ? current : target);
                    }}
                    onDragLeave={(event) => {
                      if (!event.currentTarget.contains(event.relatedTarget as Node | null)) setHoverTarget(null);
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
                      setHoverTarget(null);
                    }}
                    style={hoverTarget?.type === "root" ? { background: "var(--mantine-primary-color-light)", outline: "1px dashed var(--mantine-primary-color-filled)", borderRadius: 4 } : undefined}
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
                            onCopyVariant={copyVariant}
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
                        onCopyVariant={copyVariant}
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
        autoSave={folderPrompt?.mode === "rename"}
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
  onCopyVariant,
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
  onCopyVariant: (endpointId: string, variant: MockTreeEndpoint["variants"][number]) => void;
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
      icon={<Folder size={16} />}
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
          onCopyVariant={onCopyVariant}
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
          onCopyVariant={onCopyVariant}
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
              onCopy={() => onCopyVariant(responseOwner.id, variant)}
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
  onCopyVariant,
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
  onCopyVariant: (endpointId: string, variant: MockTreeEndpoint["variants"][number]) => void;
  onRemoveVariant: (endpointId: string, variant: MockTreeEndpoint["variants"][number]) => void;
  onMoveVariant: (endpoint: MockTreeEndpoint, variantId: string, offset: number) => void;
  t: ReturnType<typeof usePreferences>["t"];
}) {
  const { serviceUrl } = useMockProject();
  const copyLabel = t("endpoint.copyUrl");
  async function copyAddress() {
    const url = serviceUrl + endpoint.path;
    try {
      await navigator.clipboard.writeText(url);
      toast.success(t("endpoint.apiUrlCopied"));
    } catch {
      window.prompt(copyLabel, url);
    }
  }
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
      <Menu.Item onClick={() => onAction("copyEndpoint", { endpointId: endpoint.id })} leftSection={<Copy size={16} />}>
        {t("endpoint.copyEndpoint")}
      </Menu.Item>
      <Menu.Item onClick={() => void copyAddress()} leftSection={<Copy size={16} />}>
        {copyLabel}
      </Menu.Item>
      <Menu.Item onClick={() => onToggleEndpoint(endpoint)} leftSection={<Braces size={16} />}>
        {t(endpoint.enabled ? "common.disableEndpoint" : "common.enableEndpoint")}
      </Menu.Item>
      <Menu.Item
        color="red"
        leftSection={<Trash2 size={16} />}
        onClick={() => onAction("deleteEndpoint", { endpointId: endpoint.id })}
      >
        {t("endpoint.deleteEndpoint")}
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
      icon={<HttpMethodText method={endpoint.method} />}
      label={
        <Text component="span" size="sm" c={endpoint.enabled ? undefined : "dimmed"}>
          {endpoint.name}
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
          onCopyVariant={onCopyVariant}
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
              onCopy={() => onCopyVariant(endpoint.id, variant)}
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
  onCopy,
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
  onCopy: () => void;
  onDelete: () => void;
  onMove: (offset: number) => void;
  t: ReturnType<typeof usePreferences>["t"];
}) {
  const actions = (
    <>
      <Menu.Item onClick={onToggle} leftSection={<Power size={16} />}>
        {t(variant.enabled ? "common.disable" : "common.enable")}
      </Menu.Item>
      <Menu.Item onClick={onCopy} leftSection={<Copy size={16} />}>
        {t("endpoint.copyResponse")}
      </Menu.Item>
      <Menu.Item disabled={index === 0} onClick={() => onMove(-1)} leftSection={<ArrowUp size={16} />}>
        {t("endpoint.moveUp")}
      </Menu.Item>
      <Menu.Item disabled={index === count - 1} onClick={() => onMove(1)} leftSection={<ArrowDown size={16} />}>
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
      icon={<GitBranch size={16} />}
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
  icon,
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
  icon?: React.ReactNode;
  label: React.ReactNode;
  children?: React.ReactNode;
}) {
  const dragContext = useContext(TreeDragContext);
  function resolveDrop(event: DragEvent<HTMLElement>, source: TreeDragNode) {
    if (!dragContext) return;
    const { tree } = dragContext;
    if (dragNode && source.type === dragNode.type && source.id !== dragNode.id) {
      const { top, height } = event.currentTarget.getBoundingClientRect();
      const y = (event.clientY - top) / height;
      if ((source.type !== "folder" || y < 0.25 || y > 0.75) && areSiblings(tree, source, dragNode))
        return { type: source.type, id: dragNode.id, position: y > 0.5 ? "after" as const : "before" as const };
    }
    if (dropTarget && canDropTreeNode(tree, source, dropTarget)) return dropTarget;
  }
  function onDragOver(event: DragEvent<HTMLElement>) {
    if (!dragContext) return;
    event.stopPropagation();
    const source = dragContext.dragging;
    const target = source && resolveDrop(event, source);
    if (target) {
      event.preventDefault();
      event.dataTransfer.dropEffect = "move";
      if (dragContext.hoverTarget?.id !== target.id || dragContext.hoverTarget.position !== target.position)
        dragContext.setHoverTarget(target);
    } else {
      event.dataTransfer.dropEffect = "none";
      dragContext.setHoverTarget(null);
    }
  }
  return (
    <Branch
      actions={actions}
      active={selected}
      title={tooltip}
      icon={icon}
      label={label}
      expanded={dropTarget ? dragContext?.openItems.has(`${dropTarget.type}:${id}`) : undefined}
      dropPosition={dragContext?.hoverTarget?.id === id ? dragContext.hoverTarget.position ?? "inside" : undefined}
      draggable={Boolean(dragNode)}
      data-tree-id={id}
      onDragStart={(event: React.DragEvent<HTMLElement>) => {
        if (!dragNode || !dragContext) return;
        dragContext.setDragging(dragNode);
        event.dataTransfer.setData("application/x-api-tree-node", JSON.stringify(dragNode));
        event.dataTransfer.effectAllowed = "move";
      }}
      onDragEnd={() => { dragContext?.setDragging(null); dragContext?.setHoverTarget(null); }}
      onDragLeave={(event: React.DragEvent<HTMLElement>) => {
        if (dragContext?.hoverTarget?.id === id && !event.currentTarget.contains(event.relatedTarget as Node | null))
          dragContext.setHoverTarget(null);
      }}
      onDragOver={onDragOver}
      onDrop={(event: React.DragEvent<HTMLElement>) => {
        if (!dragContext) return;
        event.stopPropagation();
        const source = dragContext.dragging;
        const target = source && resolveDrop(event, source);
        if (!source || !target) return;
        event.preventDefault();
        dragContext.setDragging(null);
        dragContext.setHoverTarget(null);
        dragContext.move(source, target);
      }}
      onSelect={onSelect}
      onToggleExpanded={dropTarget ? () => dragContext?.toggleOpen(`${dropTarget.type}:${id}`) : undefined}
    >
      {children}
    </Branch>
  );
}

function areSiblings(tree: MockManagementTree, a: TreeDragNode, b: TreeDragNode) {
  if (a.type === "folder") {
    const x = tree.folders.find((f) => f.id === a.id);
    const y = tree.folders.find((f) => f.id === b.id);
    return x && y && x.parentId === y.parentId && x.parentEndpointId === y.parentEndpointId;
  }
  if (a.endpointId !== b.endpointId) return false;
  const items = a.type === "endpoint" ? tree.endpoints : tree.endpoints.find((e) => e.id === a.endpointId)?.variants;
  const x = items?.find((v) => v.id === a.id);
  const y = items?.find((v) => v.id === b.id);
  return x && y && x.folderId === y.folderId;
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
