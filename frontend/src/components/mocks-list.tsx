"use client";

import { cloneElement, createContext, useContext, useEffect, useRef, useState, type CSSProperties, type DragEvent, type PointerEvent } from "react";
import { CodeRegular as Braces, ArrowDownloadRegular as Download, MoreHorizontalRegular as Ellipsis, DocumentArrowUpRegular as FileUp, FolderAddRegular as FolderPlus, EditRegular as Pencil, AddRegular as Plus, DeleteRegular as Trash2 } from "@fluentui/react-icons";
import { Toast, ToastTitle, Tooltip, useToastController } from "@fluentui/react-components";
import { api } from "@/lib/client-api";
import type { MockFolder, MockManagementTree, MockTreeEndpoint } from "@/lib/mock-types";
import { EndpointEditor } from "@/components/endpoint-editor";
import { VariantEditor } from "@/components/variant-editor";
import { Button } from "@fluentui/react-components";
import { Card } from "@fluentui/react-components";
import { Menu, MenuItem, MenuList, MenuPopover, MenuTrigger, tokens, Tree, TreeItem, TreeItemLayout, type TreeItemValue } from "@fluentui/react-components";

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
const TreeDragContext = createContext<{ tree: MockManagementTree; move: (source: TreeDragNode, target: TreeDropTarget) => void; dragging: TreeDragNode | null; setDragging: (node: TreeDragNode | null) => void; toggleOpen: (value: TreeItemValue) => void } | null>(null);

export function MocksList() {
  const { dispatchToast } = useToastController("app");
  const toast = { success: (message: string) => dispatchToast(<Toast><ToastTitle>{message}</ToastTitle></Toast>, { intent: "success", timeout: 5000 }), error: (message: string) => dispatchToast(<Toast><ToastTitle>{message}</ToastTitle></Toast>, { intent: "error", timeout: 5000 }) };
  const { t } = usePreferences();
  const [tree, setTree] = useState<MockManagementTree>({ folders: [], endpoints: [] });
  const [openItems, setOpenItems] = useState<Set<TreeItemValue>>(new Set());
  const [treeWidth, setTreeWidth] = useState(320);
  function toggleOpen(value: TreeItemValue) { setOpenItems((current) => { const next = new Set(current); if (next.has(value)) next.delete(value); else next.add(value); return next; }); }
  const hasInitializedOpenItems = useRef(false);
  const [selection, setSelection] = useState<TreeSelection>({ type: "root" });
  const [loading, setLoading] = useState(true);
  const [dragging, setDragging] = useState<TreeDragNode | null>(null);
  const [folderPrompt, setFolderPrompt] = useState<{ mode: "create" | "rename"; folder?: MockFolder; parent: { folderId?: string; endpointId?: string } } | null>(null);
  const [pendingConfirm, setPendingConfirm] = useState<{ description: string; onConfirm: () => void } | null>(null);

  async function reloadTree() {
    try {
      const result = await api<{ data: MockManagementTree }>("/api/tree");
      setTree(result.data);
    } catch (error) { toast.error(error instanceof Error ? error.message : t("common.failedLoad")); }
    finally { setLoading(false); }
  }

  useEffect(() => { void reloadTree(); }, []);

  useEffect(() => {
    if (tree.folders.length === 0 && tree.endpoints.length === 0) return;
    const validItems = new Set<TreeItemValue>([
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
        const result = await api<{ data: MockFolder }>("/api/folders", { method: "POST", body: JSON.stringify({ name, parentId: action.parent.folderId ?? null, parentEndpointId: action.parent.endpointId ?? null }) });
        await reloadTree();
        setSelection({ type: "folder", id: result.data.id });
        toast.success(t("folders.created"));
      } else if (action.folder) {
        await api(`/api/folders/${action.folder.id}`, { method: "PUT", body: JSON.stringify({ name }) });
        await reloadTree();
        toast.success(t("folders.renamed"));
      }
    } catch (error) { toast.error(error instanceof Error ? error.message : action.mode === "create" ? t("folders.createFailed") : t("folders.renameFailed")); }
  }

  function renameFolder(folder: MockFolder) {
    setFolderPrompt({ mode: "rename", folder, parent: {} });
  }

  async function performDeleteFolder(folder: MockFolder) {
    try {
      await api(`/api/folders/${folder.id}`, { method: "DELETE" });
      await reloadTree();
      if (selection.type === "folder" && selection.id === folder.id) {
        setSelection(folder.parentId ? { type: "folder", id: folder.parentId } : folder.parentEndpointId ? { type: "endpoint", id: folder.parentEndpointId } : { type: "root" });
      }
      toast.success(t("folders.deleted"));
    } catch (error) { toast.error(error instanceof Error ? error.message : t("folders.deleteFailed")); }
  }

  function deleteFolder(folder: MockFolder) {
    const message = folder.responseEndpointId ? t("folders.deleteResponseFolderConfirm", { name: folder.name }) : t("folders.deleteConfirm", { name: folder.name });
    setPendingConfirm({ description: message, onConfirm: () => void performDeleteFolder(folder) });
  }

  async function toggleEndpoint(endpoint: MockTreeEndpoint) {
    try {
      await api(`/api/endpoints/${endpoint.id}/toggle`, { method: "PATCH", body: JSON.stringify({ enabled: !endpoint.enabled }) });
      await reloadTree();
    } catch (error) { toast.error(error instanceof Error ? error.message : t("common.updateFailed")); }
  }

  async function toggleVariant(endpointId: string, variant: MockTreeEndpoint["variants"][number]) {
    try {
      await api(`/api/endpoints/${endpointId}/variants/${variant.id}/toggle`, { method: "PATCH", body: JSON.stringify({ enabled: !variant.enabled }) });
      await reloadTree();
    } catch (error) { toast.error(error instanceof Error ? error.message : t("endpoint.failedUpdate")); }
  }

  async function performRemoveVariant(endpointId: string, variant: MockTreeEndpoint["variants"][number]) {
    try {
      await api(`/api/endpoints/${endpointId}/variants/${variant.id}`, { method: "DELETE" });
      if (selection.type === "variant" && selection.id === variant.id) setSelection({ type: "endpoint", id: endpointId });
      await reloadTree();
      toast.success(t("endpoint.responseVariant"));
    } catch (error) { toast.error(error instanceof Error ? error.message : t("endpoint.deleteFailed")); }
  }

  function removeVariant(endpointId: string, variant: MockTreeEndpoint["variants"][number]) {
    setPendingConfirm({ description: t("endpoint.deleteResponse", { name: variant.name }), onConfirm: () => void performRemoveVariant(endpointId, variant) });
  }

  async function moveVariant(endpoint: MockTreeEndpoint, variantId: string, offset: number) {
    const variants = [...endpoint.variants].sort((a, b) => a.position - b.position);
    const index = variants.findIndex((item) => item.id === variantId);
    const target = index + offset;
    if (index < 0 || target < 0 || target >= variants.length) return;
    [variants[index], variants[target]] = [variants[target], variants[index]];
    try {
      await api(`/api/endpoints/${endpoint.id}/variants/reorder`, { method: "POST", body: JSON.stringify({ ids: variants.map((item) => item.id) }) });
      await reloadTree();
    } catch (error) { toast.error(error instanceof Error ? error.message : t("endpoint.failedReorder")); }
  }

  async function moveTreeNode(source: TreeDragNode, target: TreeDropTarget) {
    try {
      await api("/api/tree/move", { method: "POST", body: JSON.stringify({ type: source.type, id: source.id, endpointId: source.endpointId, parentType: target.type, parentId: target.type === "root" ? "" : target.id }) });
      await reloadTree();
    } catch (error) { toast.error(error instanceof Error ? error.message : t("common.updateFailed")); }
  }

  async function importFile(file?: File) {
    if (!file) return;
    if (file.size > 25 * 1024 * 1024) { toast.error(t("mocks.importFile")); return; }
    const folderId = selection.type === "folder" ? selection.id : selection.type === "root" ? ROOT : "";
    try {
      const result = await api<{ imported: number }>(`/api/endpoints/import?folderId=${encodeURIComponent(folderId)}`, { method: "POST", body: await file.text() });
      toast.success(t("mocks.importedCount", { count: result.imported }));
      await reloadTree();
    } catch (error) { toast.error(error instanceof Error ? error.message : t("mocks.importFailed")); }
  }

  function startAction(action: TreeAction, context: { folderId?: string; endpointId?: string } = {}) {
    if (action === "folder") { void createFolder(context); return; }
    if (action === "endpoint") { setSelection({ type: "newEndpoint", folderId: context.folderId ?? "root" }); return; }
    if (context.endpointId) setSelection({ type: "newVariant", endpointId: context.endpointId, folderId: context.folderId });
  }

  const selectedEndpoint = selection.type === "endpoint" ? tree.endpoints.find((item) => item.id === selection.id) : undefined;
  const selectedFolder = selection.type === "folder" ? tree.folders.find((item) => item.id === selection.id) : undefined;
  const endpointForVariant = selection.type === "variant" ? selection.endpointId : selection.type === "newVariant" ? selection.endpointId : undefined;
  const variantId = selection.type === "variant" ? selection.id : undefined;
  const canCreateFolder = selection.type !== "variant" && selection.type !== "newVariant";
  const canCreateEndpoint = selection.type !== "endpoint" && selection.type !== "variant" && selection.type !== "newVariant" && !(selection.type === "folder" && Boolean(selectedFolder?.responseEndpointId));
  const canAddResponse = selection.type === "endpoint" || selection.type === "variant" || (selection.type === "folder" && Boolean(selectedFolder?.responseEndpointId));
  return <div className="flex min-h-0 flex-1 flex-col p-3">
    <div className="grid min-h-0 flex-1 grid-cols-1 grid-rows-[minmax(8rem,30%)_minmax(0,1fr)] gap-4 xl:gap-0 xl:grid-cols-[var(--tree-width)_8px_minmax(0,1fr)] xl:grid-rows-1" style={{ "--tree-width": `${treeWidth}px` } as CSSProperties}>
      <Card><div className="flex h-full min-h-0 flex-col gap-3">
        <div className="flex items-center justify-between px-1 py-1">
          <h2 className="text-sm font-semibold"><button type="button" className="cursor-pointer" onClick={() => setSelection({ type: "root" })}>{t("folders.title")}</button></h2>
          <Menu><MenuTrigger><Button type="button" appearance="subtle" size="small" aria-label={t("folders.actions")} title={t("folders.actions")} ><Ellipsis /></Button></MenuTrigger><MenuPopover><MenuList>
            <MenuItem onClick={() => window.location.assign(appUrl("/api/endpoints/export"))}><Download />{t("mocks.export")}</MenuItem>
            <MenuItem disabled={selection.type !== "root" && (selection.type !== "folder" || Boolean(selectedFolder?.responseEndpointId))} onClick={() => document.getElementById("import-endpoints")?.click()}><FileUp />{t("mocks.import")}</MenuItem>
            <MenuItem disabled={!canCreateFolder} onClick={() => startAction("folder", selection.type === "folder" ? { folderId: selection.id } : selection.type === "endpoint" ? { endpointId: selection.id } : {})}><FolderPlus />{t("folders.create")}</MenuItem>
            <MenuItem disabled={!canCreateEndpoint} onClick={() => startAction("endpoint", selection.type === "folder" ? { folderId: selection.id } : {})}><Plus />{t("common.newApi")}</MenuItem>
            {canAddResponse && <MenuItem onClick={() => startAction("variant", selection.type === "endpoint" ? { endpointId: selection.id } : selection.type === "variant" ? { endpointId: selection.endpointId } : { endpointId: selectedFolder?.responseEndpointId ?? undefined, folderId: selection.type === "folder" ? selection.id : undefined })}><Plus />{t("common.addResponse")}</MenuItem>}
          </MenuList></MenuPopover></Menu><input id="import-endpoints" type="file" accept="application/json,.json" className="hidden" onChange={(event) => { void importFile(event.target.files?.[0]); event.target.value = ""; }} />
        </div>
        {loading ? <p className="px-2 py-4 text-sm ">{t("common.loading")}</p> : <TreeDragContext.Provider value={{ tree, move: moveTreeNode, dragging, setDragging, toggleOpen }}><Tree aria-label={t("folders.title")} openItems={openItems} onOpenChange={(_, data) => { if (data.type === "ExpandIconClick" || data.type === "ArrowLeft" || data.type === "ArrowRight") setOpenItems(data.openItems); }} onDragOver={(event) => { const target = { type: "root" as const, id: ROOT }; if (event.target !== event.currentTarget || !dragging || !canDropTreeNode(tree, dragging, target)) return; event.preventDefault(); event.dataTransfer.dropEffect = "move"; }} onDrop={(event) => { const target = { type: "root" as const, id: ROOT }; if (event.target !== event.currentTarget || !dragging || !canDropTreeNode(tree, dragging, target)) return; event.preventDefault(); void moveTreeNode(dragging, target); setDragging(null); }}>
          {tree.folders.filter((folder) => !folder.parentId && !folder.parentEndpointId).map((folder) => <FolderBranch key={folder.id} folder={folder} folders={tree.folders} endpoints={tree.endpoints} selection={selection} onSelect={setSelection} onAction={startAction} onRename={renameFolder} onDelete={deleteFolder} onToggleEndpoint={toggleEndpoint} onToggleVariant={toggleVariant} onRemoveVariant={removeVariant} onMoveVariant={moveVariant} t={t} />)}
          {tree.endpoints.filter((endpoint) => !endpoint.folderId).map((endpoint) => <EndpointBranch key={endpoint.id} endpoint={endpoint} folders={tree.folders} endpoints={tree.endpoints} selection={selection} onSelect={setSelection} onAction={startAction} onRename={renameFolder} onDelete={deleteFolder} onToggleEndpoint={toggleEndpoint} onToggleVariant={toggleVariant} onRemoveVariant={removeVariant} onMoveVariant={moveVariant} t={t} />)}
        </Tree></TreeDragContext.Provider>}
      </div></Card>

      <div role="separator" aria-orientation="vertical" aria-label={t("folders.title")} aria-valuenow={treeWidth} tabIndex={0} className="hidden cursor-col-resize touch-none items-center justify-center rounded-full outline-none hover:bg-neutral-200 focus-visible:bg-neutral-200 xl:flex" onPointerDown={(event: PointerEvent<HTMLDivElement>) => { event.currentTarget.setPointerCapture(event.pointerId); }} onPointerMove={(event: PointerEvent<HTMLDivElement>) => { if (!(event.buttons & 1)) return; const bounds = event.currentTarget.parentElement?.getBoundingClientRect(); if (!bounds) return; setTreeWidth(Math.min(Math.max(event.clientX - bounds.left, 256), bounds.width * 0.6)); }} onKeyDown={(event) => { if (event.key === "ArrowLeft") setTreeWidth((width) => Math.max(256, width - 16)); if (event.key === "ArrowRight") setTreeWidth((width) => width + 16); }}><span className="h-10 w-1 rounded-full bg-neutral-300" /></div>
      <Card><div className="h-full min-h-0 overflow-y-auto">
        {selection.type === "endpoint" && selectedEndpoint && <EndpointEditor key={selectedEndpoint.id} id={selectedEndpoint.id} embedded onSaved={() => void reloadTree()} onDeleted={() => { setSelection(selectedEndpoint.folderId ? { type: "folder", id: selectedEndpoint.folderId } : { type: "root" }); void reloadTree(); }} />}
        {selection.type === "newEndpoint" && <EndpointEditor key={`new-${selection.folderId}`} folderId={selection.folderId} embedded onSaved={(id) => { setSelection({ type: "endpoint", id }); void reloadTree(); }} />}
        {(selection.type === "variant" || selection.type === "newVariant") && endpointForVariant && <VariantEditor key={`${endpointForVariant}-${variantId ?? `new-${selection.type === "newVariant" ? selection.folderId ?? "root" : "root"}`}`} endpointId={endpointForVariant} variantId={variantId} folderId={selection.type === "newVariant" ? selection.folderId : undefined} embedded onSaved={(id) => { setSelection({ type: "variant", id, endpointId: endpointForVariant }); void reloadTree(); }} onCancel={() => setSelection({ type: "endpoint", id: endpointForVariant })} />}
        {(selection.type === "root" || selection.type === "folder") && <div className="flex min-h-72 flex-col items-center justify-center gap-2 text-center"><Braces className="size-9 " /><p className="font-medium">{selectedFolder?.name ?? t("folders.root")}</p></div>}
      </div></Card>
    </div>
    <PromptDialog open={Boolean(folderPrompt)} onOpenChange={(open) => { if (!open) setFolderPrompt(null); }} title={t(folderPrompt?.mode === "rename" ? "folders.renamePrompt" : "folders.namePrompt")} initialValue={folderPrompt?.folder?.name ?? ""} submitLabel={folderPrompt?.mode === "rename" ? t("folders.rename") : t("folders.create")} onSubmit={(name) => void saveFolderPrompt(name)} />
    <ConfirmDialog open={Boolean(pendingConfirm)} onOpenChange={(open) => { if (!open) setPendingConfirm(null); }} title={t("common.confirm")} description={pendingConfirm?.description ?? ""} confirmLabel={t("common.delete")} destructive onConfirm={() => { const action = pendingConfirm?.onConfirm; setPendingConfirm(null); action?.(); }} />
  </div>;
}

function FolderBranch({ folder, folders, endpoints, selection, onSelect, onAction, onRename, onDelete, onToggleEndpoint, onToggleVariant, onRemoveVariant, onMoveVariant, t }: { folder: MockFolder; folders: MockFolder[]; endpoints: MockTreeEndpoint[]; selection: TreeSelection; onSelect: (selection: TreeSelection) => void; onAction: (action: TreeAction, context: { folderId?: string; endpointId?: string }) => void; onRename: (folder: MockFolder) => void; onDelete: (folder: MockFolder) => void; onToggleEndpoint: (endpoint: MockTreeEndpoint) => void; onToggleVariant: (endpointId: string, variant: MockTreeEndpoint["variants"][number]) => void; onRemoveVariant: (endpointId: string, variant: MockTreeEndpoint["variants"][number]) => void; onMoveVariant: (endpoint: MockTreeEndpoint, variantId: string, offset: number) => void; t: ReturnType<typeof usePreferences>["t"] }) {
  const childFolders = folders.filter((item) => item.parentId === folder.id);
  const childEndpoints = endpoints.filter((item) => item.folderId === folder.id);
  const responseOwner = folder.responseEndpointId ? endpoints.find((item) => item.id === folder.responseEndpointId) : undefined;
  const folderVariants = responseOwner?.variants.filter((item) => item.folderId === folder.id) ?? [];
  const selected = selection.type === "folder" && selection.id === folder.id;
  const actions = <>{responseOwner ? <><MenuItem onClick={() => onAction("variant", { endpointId: responseOwner.id, folderId: folder.id })}><Plus />{t("common.addResponse")}</MenuItem><MenuItem onClick={() => onAction("folder", { folderId: folder.id })}><FolderPlus />{t("folders.addChild")}</MenuItem></> : <><MenuItem onClick={() => onAction("folder", { folderId: folder.id })}><FolderPlus />{t("folders.addChild")}</MenuItem><MenuItem onClick={() => onAction("endpoint", { folderId: folder.id })}><Plus />{t("common.newApi")}</MenuItem></>}<MenuItem onClick={() => onRename(folder)}><Pencil />{t("folders.rename")}</MenuItem><MenuItem onClick={() => onDelete(folder)}><Trash2 />{t("folders.delete")}</MenuItem></>;
  return <TreeItem value={`folder:${folder.id}`} itemType="branch">
    <TreeRow id={folder.id} selected={selected} onSelect={() => onSelect({ type: "folder", id: folder.id })} dragNode={{ type: "folder", id: folder.id }} dropTarget={{ type: "folder", id: folder.id }} actions={actions}>{folder.name}</TreeRow>
    <Tree>{childFolders.map((item) => <FolderBranch key={item.id} folder={item} folders={folders} endpoints={endpoints} selection={selection} onSelect={onSelect} onAction={onAction} onRename={onRename} onDelete={onDelete} onToggleEndpoint={onToggleEndpoint} onToggleVariant={onToggleVariant} onRemoveVariant={onRemoveVariant} onMoveVariant={onMoveVariant} t={t} />)}{childEndpoints.map((item) => <EndpointBranch key={item.id} endpoint={item} folders={folders} endpoints={endpoints} selection={selection} onSelect={onSelect} onAction={onAction} onRename={onRename} onDelete={onDelete} onToggleEndpoint={onToggleEndpoint} onToggleVariant={onToggleVariant} onRemoveVariant={onRemoveVariant} onMoveVariant={onMoveVariant} t={t} />)}{responseOwner && folderVariants.map((variant) => { const index = responseOwner.variants.findIndex((item) => item.id === variant.id); return <VariantBranch key={variant.id} variant={variant} endpointId={responseOwner.id} index={index} count={responseOwner.variants.length} selected={selection.type === "variant" && selection.id === variant.id} onSelect={() => onSelect({ type: "variant", id: variant.id, endpointId: responseOwner.id })} onToggle={() => onToggleVariant(responseOwner.id, variant)} onDelete={() => onRemoveVariant(responseOwner.id, variant)} onMove={(offset) => onMoveVariant(responseOwner, variant.id, offset)} t={t} />; })}</Tree>
  </TreeItem>;
}

function EndpointBranch({ endpoint, folders, endpoints, selection, onSelect, onAction, onRename, onDelete, onToggleEndpoint, onToggleVariant, onRemoveVariant, onMoveVariant, t }: { endpoint: MockTreeEndpoint; folders: MockFolder[]; endpoints: MockTreeEndpoint[]; selection: TreeSelection; onSelect: (selection: TreeSelection) => void; onAction: (action: TreeAction, context: { folderId?: string; endpointId?: string }) => void; onRename: (folder: MockFolder) => void; onDelete: (folder: MockFolder) => void; onToggleEndpoint: (endpoint: MockTreeEndpoint) => void; onToggleVariant: (endpointId: string, variant: MockTreeEndpoint["variants"][number]) => void; onRemoveVariant: (endpointId: string, variant: MockTreeEndpoint["variants"][number]) => void; onMoveVariant: (endpoint: MockTreeEndpoint, variantId: string, offset: number) => void; t: ReturnType<typeof usePreferences>["t"] }) {
  const childFolders = folders.filter((folder) => folder.parentEndpointId === endpoint.id);
  const selected = selection.type === "endpoint" && selection.id === endpoint.id;
  const actions = <><MenuItem onClick={() => onAction("folder", { endpointId: endpoint.id })}><FolderPlus />{t("folders.addChild")}</MenuItem><MenuItem onClick={() => onAction("variant", { endpointId: endpoint.id })}><Plus />{t("common.addResponse")}</MenuItem><MenuItem onClick={() => onToggleEndpoint(endpoint)}><Braces />{t(endpoint.enabled ? "common.disableEndpoint" : "common.enableEndpoint")}</MenuItem></>;
  return <TreeItem value={`endpoint:${endpoint.id}`} itemType="branch">
    <TreeRow id={endpoint.id} selected={selected} onSelect={() => onSelect({ type: "endpoint", id: endpoint.id })} dragNode={{ type: "endpoint", id: endpoint.id }} dropTarget={{ type: "endpoint", id: endpoint.id }} tooltip={`${endpoint.method} ${endpoint.path}`} actions={actions}>{endpoint.name}</TreeRow>
    <Tree>{childFolders.map((folder) => <FolderBranch key={folder.id} folder={folder} folders={folders} endpoints={endpoints} selection={selection} onSelect={onSelect} onAction={onAction} onRename={onRename} onDelete={onDelete} onToggleEndpoint={onToggleEndpoint} onToggleVariant={onToggleVariant} onRemoveVariant={onRemoveVariant} onMoveVariant={onMoveVariant} t={t} />)}{endpoint.variants.filter((variant) => !variant.folderId).map((variant) => { const index = endpoint.variants.findIndex((item) => item.id === variant.id); return <VariantBranch key={variant.id} variant={variant} endpointId={endpoint.id} index={index} count={endpoint.variants.length} selected={selection.type === "variant" && selection.id === variant.id} onSelect={() => onSelect({ type: "variant", id: variant.id, endpointId: endpoint.id })} onToggle={() => onToggleVariant(endpoint.id, variant)} onDelete={() => onRemoveVariant(endpoint.id, variant)} onMove={(offset) => onMoveVariant(endpoint, variant.id, offset)} t={t} />; })}</Tree>
  </TreeItem>;
}

function VariantBranch({ variant, endpointId, index, count, selected, onSelect, onToggle, onDelete, onMove, t }: { variant: MockTreeEndpoint["variants"][number]; endpointId: string; index: number; count: number; selected: boolean; onSelect: () => void; onToggle: () => void; onDelete: () => void; onMove: (offset: number) => void; t: ReturnType<typeof usePreferences>["t"] }) {
  const actions = <><MenuItem onClick={onToggle}>{t(variant.enabled ? "common.disable" : "common.enable")}</MenuItem><MenuItem disabled={index === 0} onClick={() => onMove(-1)}>{t("endpoint.moveUp")}</MenuItem><MenuItem disabled={index === count - 1} onClick={() => onMove(1)}>{t("endpoint.moveDown")}</MenuItem><MenuItem onClick={onDelete}><Trash2 />{t("endpoint.deleteVariant")}</MenuItem></>;
  return <TreeItem value={`variant:${variant.id}`} itemType="leaf"><TreeRow id={variant.id} selected={selected} onSelect={onSelect} dragNode={{ type: "variant", id: variant.id, endpointId }} actions={actions}>{variant.name}</TreeRow></TreeItem>;
}

function OptionalTreeTooltip({ content, children, ...triggerProps }: { content?: string; children: React.ReactElement; [key: string]: any }) {
  const trigger = cloneElement(children, triggerProps);
  return content?.trim() ? <Tooltip content={content} relationship="description">{trigger}</Tooltip> : trigger;
}

function TreeRow({ id, selected, onSelect, dragNode, dropTarget, tooltip, actions, children }: { id: string; selected: boolean; onSelect: () => void; dragNode?: TreeDragNode; dropTarget?: TreeDropTarget; tooltip?: string; actions: React.ReactNode; children: React.ReactNode }) {
  const dragContext = useContext(TreeDragContext);
  function onDragOver(event: DragEvent<HTMLElement>) {
    if (!dropTarget || !dragContext) return;
    const source = dragContext.dragging;
    if (source && canDropTreeNode(dragContext.tree, source, dropTarget)) {
      event.preventDefault();
      event.dataTransfer.dropEffect = "move";
    }
  }
  return <Menu openOnContext><MenuTrigger disableButtonEnhancement><OptionalTreeTooltip content={tooltip}><TreeItemLayout data-tree-id={id} style={{ backgroundColor: selected ? tokens.colorNeutralBackground1Selected : undefined }} draggable={Boolean(dragNode)} onDragStart={(event: React.DragEvent<HTMLElement>) => { if (!dragNode || !dragContext) return; dragContext.setDragging(dragNode); event.dataTransfer.setData("application/x-api-tree-node", JSON.stringify(dragNode)); event.dataTransfer.effectAllowed = "move"; }} onDragEnd={() => dragContext?.setDragging(null)} onDragOver={onDragOver} onDrop={(event: React.DragEvent<HTMLElement>) => { if (!dropTarget || !dragContext) return; const source = dragContext.dragging ?? readDragNode(event); if (!source || !canDropTreeNode(dragContext.tree, source, dropTarget)) return; event.preventDefault(); dragContext.setDragging(null); dragContext.move(source, dropTarget); }} onClick={() => { onSelect(); if (dragNode?.type === "folder" || dragNode?.type === "endpoint") dragContext?.toggleOpen(`${dragNode.type}:${id}`); }} aria-selected={selected}>{children}</TreeItemLayout></OptionalTreeTooltip></MenuTrigger><MenuPopover><MenuList>{actions}</MenuList></MenuPopover></Menu>;
}

function readDragNode(event: DragEvent): TreeDragNode | null {
  try {
    const value = JSON.parse(event.dataTransfer.getData("application/x-api-tree-node")) as TreeDragNode;
    return value && (value.type === "folder" || value.type === "endpoint" || value.type === "variant") && typeof value.id === "string" ? value : null;
  } catch { return null; }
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
  if (target.type === "endpoint") return folder.responseEndpointId === target.id && folder.parentEndpointId !== target.id;
  if (target.type === "root") return folder.responseEndpointId == null && Boolean(folder.parentId || folder.parentEndpointId);
  if (target.id === folder.id) return false;
  let ancestor = tree.folders.find((item) => item.id === target.id);
  while (ancestor) {
    if (ancestor.id === folder.id) return false;
    ancestor = ancestor.parentId ? tree.folders.find((item) => item.id === ancestor?.parentId) : undefined;
  }
  const destination = tree.folders.find((item) => item.id === target.id);
  return Boolean(destination && destination.id !== folder.parentId && destination.responseEndpointId === folder.responseEndpointId);
}





