import { DropdownMenu } from "@lobehub/ui";
import { Upload as FileUpload } from "@lobehub/ui";
import { Flexbox, Text, ActionIcon, Block } from "@lobehub/ui";
import { Button } from "@lobehub/ui";
import { SingleSelect as Select } from "@/components/single-select";
import { Input as TextInput } from "@lobehub/ui";
import { Popover } from "@lobehub/ui";
import { X as ClearIcon } from "lucide-react";
import { RequestTree, type BranchNode } from "./branch";

import { toast } from "@/components/toast";

import { useEffect, useRef, useState, type CSSProperties, type DragEvent, type PointerEvent } from "react";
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
} from "lucide-react";
import { useMockProject } from "@/components/mock-project";
import type { MockFolder, MockManagementTree, MockTreeEndpoint } from "@/lib/mock-types";
import { EndpointEditor } from "@/components/endpoint-editor";
import { VariantEditor } from "@/components/variant-editor";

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

type TreeAction = "folder" | "endpoint" | "variant" | "deleteEndpoint";
type TreeDragNode = { type: "folder" | "endpoint" | "variant"; id: string; endpointId?: string };
type TreeDropTarget = { type: "root" | "folder" | "endpoint"; id: string };

export function MocksList() {
  const { t, locale } = usePreferences();
  const { api, exportUrl, serviceUrl } = useMockProject();
  const [tree, setTree] = useState<MockManagementTree>({ folders: [], endpoints: [] });
  const [openItems, setOpenItems] = useState<Set<string>>(new Set());
  const [treeWidth, setTreeWidth] = useState(320);
  const importTrigger = useRef<HTMLSpanElement>(null);
  const hasInitializedOpenItems = useRef(false);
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
      await api("/tree/move", {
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
          (current.type === "folder" &&
            tree.folders.some(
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
  function makeFolderBranch(folder: MockFolder): BranchNode {
    const childFolders = tree.folders.filter((item) => item.parentId === folder.id);
    const childEndpoints = tree.endpoints.filter((item) => item.folderId === folder.id);
    const responseOwner = folder.responseEndpointId
      ? tree.endpoints.find((item) => item.id === folder.responseEndpointId)
      : undefined;
    const folderVariants = responseOwner?.variants.filter((item) => item.folderId === folder.id) ?? [];
    const selected = selection.type === "folder" && selection.id === folder.id;
    const actions = [
      ...(responseOwner
        ? [
            {
              onClick: () => startAction("variant", { endpointId: responseOwner.id, folderId: folder.id }),
              icon: Plus,
              label: <>{t("common.addResponse")}</>,
            },
            {
              onClick: () => startAction("folder", { folderId: folder.id }),
              icon: FolderPlus,
              label: <>{t("folders.addChild")}</>,
            },
          ]
        : [
            {
              onClick: () => startAction("folder", { folderId: folder.id }),
              icon: FolderPlus,
              label: <>{t("folders.addChild")}</>,
            },
            {
              onClick: () => startAction("endpoint", { folderId: folder.id }),
              icon: Plus,
              label: <>{t("common.newApi")}</>,
            },
          ]),
      { onClick: () => renameFolder(folder), icon: Pencil, label: <>{t("folders.rename")}</> },
      { onClick: () => deleteFolder(folder), icon: Trash2, label: <>{t("folders.delete")}</> },
    ];
    return makeTreeRow({
      id: folder.id,
      selected,
      onSelect: () => setSelection({ type: "folder", id: folder.id }),
      dragNode: { type: "folder", id: folder.id },
      dropTarget: { type: "folder", id: folder.id },
      actions,

      label: folder.name,
      children: [
        ...(childFolders.map((item) => makeFolderBranch(item)) || []),
        ...(childEndpoints.map((item) => makeEndpointBranch(item)) || []),
        ...((responseOwner &&
          folderVariants.map((variant) => {
            const index = responseOwner.variants.findIndex((item) => item.id === variant.id);
            return makeVariantBranch({
              variant,
              endpointId: responseOwner.id,
              index,
              count: responseOwner.variants.length,
              selected: selection.type === "variant" && selection.id === variant.id,
              onSelect: () => setSelection({ type: "variant", id: variant.id, endpointId: responseOwner.id }),
              onToggle: () => toggleVariant(responseOwner.id, variant),
              onDelete: () => removeVariant(responseOwner.id, variant),
              onMove: (offset) => moveVariant(responseOwner, variant.id, offset),
              t,
            });
          })) ||
          []),
      ],
    });
  }

  function makeEndpointBranch(endpoint: MockTreeEndpoint): BranchNode {
    const copyLabel =
      locale === "zh-CN" ? "复制 API 地址" : locale === "zh-TW" ? "複製 API 位址" : "Copy API URL";
    async function copyAddress() {
      const url = serviceUrl + endpoint.path;
      try {
        await navigator.clipboard.writeText(url);
        toast.success(
          locale === "zh-CN" ? "API 地址已复制" : locale === "zh-TW" ? "已複製 API 位址" : "API URL copied",
        );
      } catch {
        window.prompt(copyLabel, url);
      }
    }
    const childFolders = tree.folders.filter((folder) => folder.parentEndpointId === endpoint.id);
    const selected = selection.type === "endpoint" && selection.id === endpoint.id;
    const actions = [
      {
        onClick: () => startAction("folder", { endpointId: endpoint.id }),
        icon: FolderPlus,
        label: <>{t("folders.addChild")}</>,
      },
      {
        onClick: () => startAction("variant", { endpointId: endpoint.id }),
        icon: Plus,
        label: <>{t("common.addResponse")}</>,
      },
      { onClick: () => void copyAddress(), icon: Copy, label: <>{copyLabel}</> },
      {
        onClick: () => toggleEndpoint(endpoint),
        icon: Braces,
        label: <>{t(endpoint.enabled ? "common.disableEndpoint" : "common.enableEndpoint")}</>,
      },
      {
        danger: true,
        icon: Trash2,
        onClick: () => startAction("deleteEndpoint", { endpointId: endpoint.id }),
        label: <>{t("endpoint.deleteEndpoint")}</>,
      },
    ];
    return makeTreeRow({
      id: endpoint.id,
      selected,
      onSelect: () => setSelection({ type: "endpoint", id: endpoint.id }),
      dragNode: { type: "endpoint", id: endpoint.id },
      dropTarget: { type: "endpoint", id: endpoint.id },
      tooltip: `${endpoint.method} ${endpoint.path}`,
      actions,

      label: (
        <>
          {endpoint.method} · {endpoint.name}
          {!endpoint.enabled && ` (${t("common.disabled")})`}
        </>
      ),
      children: [
        ...(childFolders.map((folder) => makeFolderBranch(folder)) || []),
        ...(endpoint.variants
          .filter((variant) => !variant.folderId)
          .map((variant) => {
            const index = endpoint.variants.findIndex((item) => item.id === variant.id);
            return makeVariantBranch({
              variant,
              endpointId: endpoint.id,
              index,
              count: endpoint.variants.length,
              selected: selection.type === "variant" && selection.id === variant.id,
              onSelect: () => setSelection({ type: "variant", id: variant.id, endpointId: endpoint.id }),
              onToggle: () => toggleVariant(endpoint.id, variant),
              onDelete: () => removeVariant(endpoint.id, variant),
              onMove: (offset) => moveVariant(endpoint, variant.id, offset),
              t,
            });
          }) || []),
      ],
    });
  }

  function makeVariantBranch({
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
  }): BranchNode {
    const actions = [
      { onClick: onToggle, label: <>{t(variant.enabled ? "common.disable" : "common.enable")}</> },
      { disabled: index === 0, onClick: () => onMove(-1), label: <>{t("endpoint.moveUp")}</> },
      { disabled: index === count - 1, onClick: () => onMove(1), label: <>{t("endpoint.moveDown")}</> },
      { onClick: onDelete, icon: Trash2, label: <>{t("endpoint.deleteVariant")}</> },
    ];
    return makeTreeRow({
      id: variant.id,
      selected,
      onSelect,
      dragNode: { type: "variant", id: variant.id, endpointId },
      actions,

      label: variant.name,
    });
  }

  function makeTreeRow({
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
    actions: import("@lobehub/ui").ContextMenuItem[];
    label: React.ReactNode;
    children?: BranchNode[];
  }): BranchNode {
    function onDragOver(event: DragEvent<HTMLElement>) {
      event.stopPropagation();
      const source = dragging;
      if (source && dropTarget && canDropTreeNode(tree, source, dropTarget)) {
        event.preventDefault();
        event.dataTransfer.dropEffect = "move";
        if (hoverTarget?.type !== dropTarget.type || hoverTarget.id !== dropTarget.id)
          setHoverTarget(dropTarget);
      } else {
        event.dataTransfer.dropEffect = "none";
        setHoverTarget(null);
      }
    }
    return {
      actions,
      active: selected,
      title: tooltip,
      label,
      dropPosition:
        dropTarget && hoverTarget?.type === dropTarget.type && hoverTarget.id === dropTarget.id
          ? "inside"
          : undefined,
      onDragStart: dragNode
        ? (transfer) => {
            setDragging(dragNode);
            transfer.setData("application/x-api-tree-node", JSON.stringify(dragNode));
            transfer.effectAllowed = "move";
          }
        : undefined,
      onDragEnd: () => {
        setDragging(null);
        setHoverTarget(null);
      },
      onDragLeave: (event: React.DragEvent<HTMLElement>) => {
        if (hoverTarget?.id === id && !event.currentTarget.contains(event.relatedTarget as Node | null))
          setHoverTarget(null);
      },
      onDragOver,
      onDrop: (event: React.DragEvent<HTMLElement>) => {
        if (!dropTarget) return;
        event.stopPropagation();
        const source = dragging;
        if (!source || !canDropTreeNode(tree, source, dropTarget)) return;
        event.preventDefault();
        setDragging(null);
        setHoverTarget(null);
        moveTreeNode(source, dropTarget);
      },
      onSelect,
      key: (dragNode?.type ?? "node") + ":" + id,
      children,
    };
  }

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
        <Block padding={16} variant="outlined" className="overflow-y-auto">
          <div className="flex min-h-full flex-col gap-3">
            <div className="flex items-center justify-between px-1 py-1">
              <h2 className="text-sm font-semibold">
                <Button variant="ghost" onClick={() => setSelection({ type: "root" })}>
                  {t("folders.title")}
                </Button>
              </h2>
              <>
                <FileUpload
                  className="hidden!"
                  ref={importTrigger}
                  accept="application/json,.json"
                  onFiles={([file]) => void importFile(file ?? undefined)}
                >
                  <span />
                </FileUpload>

                <DropdownMenu
                  placement="bottomRight"
                  items={[
                    {
                      onClick: () => window.location.assign(exportUrl),
                      icon: Download,
                      label: <>{t("mocks.export")}</>,
                    },
                    {
                      disabled:
                        selection.type !== "root" &&
                        (selection.type !== "folder" || Boolean(selectedFolder?.responseEndpointId)),
                      onClick: () => importTrigger.current?.click(),
                      icon: FileUp,
                      label: <>{t("mocks.import")}</>,
                    },
                    {
                      disabled: !canCreateFolder,
                      onClick: () =>
                        startAction(
                          "folder",
                          selection.type === "folder"
                            ? { folderId: selection.id }
                            : selection.type === "endpoint"
                              ? { endpointId: selection.id }
                              : {},
                        ),
                      icon: FolderPlus,
                      label: <>{t("folders.create")}</>,
                    },
                    {
                      disabled: !canCreateEndpoint,
                      onClick: () =>
                        startAction(
                          "endpoint",
                          selection.type === "folder" ? { folderId: selection.id } : {},
                        ),
                      icon: Plus,
                      label: <>{t("common.newApi")}</>,
                    },
                    ...(canAddResponse
                      ? [
                          {
                            onClick: () =>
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
                              ),
                            icon: Plus,
                            label: <>{t("common.addResponse")}</>,
                          },
                        ]
                      : []),
                  ]}
                >
                  <ActionIcon
                    size="small"
                    aria-label={t("folders.actions")}
                    title={t("folders.actions")}
                    icon={<Ellipsis size={16} />}
                  />
                </DropdownMenu>
              </>
            </div>
            <Flexbox horizontal align="center" gap={8} wrap="nowrap">
              <TextInput
                style={{ flex: 1, minWidth: 0 }}
                size="small"
                prefix={<Search size={15} />}
                suffix={
                  search && (
                    <ActionIcon
                      icon={ClearIcon}
                      size="small"
                      onClick={() => setSearch("")}
                      aria-label={t("mocks.resetFilters")}
                    />
                  )
                }
                aria-label={t("mocks.searchEndpoints")}
                placeholder={t("mocks.searchEndpoints")}
                value={search}
                onChange={(event) => setSearch(event.currentTarget.value)}
              />
              <Popover
                placement="bottomRight"
                content={
                  <div className="w-60">
                    <Flexbox gap={12}>
                      <Select
                        label={t("common.method")}
                        value={method}
                        onChange={(value) => setMethod(value ?? "all")}
                        options={[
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
                        label={t("common.status")}
                        value={status}
                        onChange={(value) => setStatus(value ?? "all")}
                        options={[
                          { value: "all", label: t("common.allStatuses") },
                          { value: "enabled", label: t("common.enabled") },
                          { value: "disabled", label: t("common.disabled") },
                        ]}
                      />
                      <Button size="small" variant="ghost" disabled={!filtering} onClick={resetFilters}>
                        {t("mocks.resetFilters")}
                      </Button>
                    </Flexbox>
                  </div>
                }
              >
                <ActionIcon aria-label={t("mocks.filterEndpoints")} icon={<ListFilter size={16} />} />
              </Popover>
            </Flexbox>
            {loading ? (
              <p className="px-2 py-4 text-sm ">{t("common.loading")}</p>
            ) : (
              <div
                className="flex-1 min-h-20"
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
                  setHoverTarget((current) =>
                    current?.type === target.type && current.id === target.id ? current : target,
                  );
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
                style={hoverTarget?.type === "root" ? { outline: "1px dashed currentColor" } : undefined}
              >
                {filtering && !visibleEndpoints.length && (
                  <Flexbox align="center" gap={8} paddingBlock={12}>
                    <Text fontSize={14} type="secondary">
                      {t("mocks.noResults")}
                    </Text>
                    <Button size="small" variant="ghost" onClick={resetFilters}>
                      {t("mocks.resetFilters")}
                    </Button>
                  </Flexbox>
                )}
                <RequestTree
                  dragging={Boolean(dragging)}
                  expanded={openItems}
                  onExpand={setOpenItems}
                  nodes={[
                    ...(!filtering
                      ? tree.folders
                          .filter((folder) => !folder.parentId && !folder.parentEndpointId)
                          .map((folder) => makeFolderBranch(folder))
                      : []),
                    ...visibleEndpoints.map((endpoint) => makeEndpointBranch(endpoint)),
                  ]}
                />
              </div>
            )}
          </div>
        </Block>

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
        <Block padding={16} variant="outlined">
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
                <Text weight={500}>{selectedFolder?.name ?? t("folders.root")}</Text>
                <Flexbox
                  horizontal
                  align="center"
                  wrap="wrap"
                  style={{ marginTop: 12 }}
                  justify="center"
                  gap={8}
                >
                  <Button
                    variant="outline"
                    icon={<FolderPlus size={16} />}
                    onClick={() => createFolder({ folderId: selectedFolder?.id })}
                  >
                    {t("folders.create")}
                  </Button>
                  {selectedFolder?.responseEndpointId ? (
                    <Button
                      icon={<Plus size={16} />}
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
                      icon={<Plus size={16} />}
                      onClick={() => startAction("endpoint", { folderId: selectedFolder?.id })}
                    >
                      {t("common.newApi")}
                    </Button>
                  )}
                </Flexbox>
              </div>
            )}
          </div>
        </Block>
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
