"use client";

import { createContext, useContext, useEffect, useRef, useState, type CSSProperties, type DragEvent, type KeyboardEvent, type PointerEvent } from "react";
import { Braces, ChevronDown, ChevronRight, Download, Ellipsis, FileUp, Folder, FolderOpen, FolderPlus, GitBranch, Pencil, Plus, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { api } from "@/lib/client-api";
import type { MockFolder, MockManagementTree, MockTreeEndpoint } from "@/lib/mock-types";
import { EndpointEditor } from "@/components/endpoint-editor";
import { VariantEditor } from "@/components/variant-editor";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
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
const TreeDragContext = createContext<{ tree: MockManagementTree; move: (source: TreeDragNode, target: TreeDropTarget) => void; dragging: TreeDragNode | null; setDragging: (node: TreeDragNode | null) => void } | null>(null);

export function MocksList() {
  const { t } = usePreferences();
  const [tree, setTree] = useState<MockManagementTree>({ folders: [], endpoints: [] });
  const [selection, setSelection] = useState<TreeSelection>({ type: "root" });
  const [loading, setLoading] = useState(true);
  const [dragging, setDragging] = useState<TreeDragNode | null>(null);
  const [treeWidth, setTreeWidth] = useState(272);
  const layoutRef = useRef<HTMLDivElement>(null);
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

  function resizeTree(clientX: number) {
    const bounds = layoutRef.current?.getBoundingClientRect();
    if (!bounds) return;
    const maximum = Math.max(180, Math.min(480, bounds.width - 380));
    setTreeWidth(Math.max(180, Math.min(maximum, clientX - bounds.left)));
  }

  function onResizeKeyDown(event: KeyboardEvent<HTMLDivElement>) {
    if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;
    event.preventDefault();
    resizeTree((layoutRef.current?.getBoundingClientRect().left ?? 0) + treeWidth + (event.key === "ArrowRight" ? 16 : -16));
  }

  const selectedEndpoint = selection.type === "endpoint" ? tree.endpoints.find((item) => item.id === selection.id) : undefined;
  const selectedFolder = selection.type === "folder" ? tree.folders.find((item) => item.id === selection.id) : undefined;
  const endpointForVariant = selection.type === "variant" ? selection.endpointId : selection.type === "newVariant" ? selection.endpointId : undefined;
  const variantId = selection.type === "variant" ? selection.id : undefined;
  const canCreateFolder = selection.type !== "variant" && selection.type !== "newVariant";
  const canCreateEndpoint = selection.type !== "endpoint" && selection.type !== "variant" && selection.type !== "newVariant" && !(selection.type === "folder" && Boolean(selectedFolder?.responseEndpointId));
  const canAddResponse = selection.type === "endpoint" || selection.type === "variant" || (selection.type === "folder" && Boolean(selectedFolder?.responseEndpointId));

  return <div className="flex min-h-0 flex-1 flex-col">
    <div ref={layoutRef} className="grid min-h-0 flex-1 grid-cols-1 grid-rows-[minmax(8rem,30%)_minmax(0,1fr)] gap-4 xl:grid-cols-[var(--tree-width)_12px_minmax(0,1fr)] xl:grid-rows-1 xl:gap-0" style={{ "--tree-width": `${treeWidth}px` } as CSSProperties}>
      <Card className="h-full min-h-0 min-w-0 overflow-hidden py-0"><CardContent className="flex h-full min-h-0 flex-col space-y-2 p-3">
        <div className="flex items-center justify-between px-2 py-1">
          <h2 className="text-sm font-semibold"><button type="button" className="cursor-pointer" onClick={() => setSelection({ type: "root" })}>{t("folders.title")}</button></h2>
          <DropdownMenu><DropdownMenuTrigger render={<Button type="button" variant="ghost" size="icon-xs" aria-label={t("folders.actions")} title={t("folders.actions")} />}><Ellipsis /></DropdownMenuTrigger><DropdownMenuContent align="end">
            <DropdownMenuItem render={<a href={appUrl("/api/endpoints/export")} />}><Download />{t("mocks.export")}</DropdownMenuItem>
            <DropdownMenuItem disabled={selection.type !== "root" && (selection.type !== "folder" || Boolean(selectedFolder?.responseEndpointId))} onClick={() => document.getElementById("import-endpoints")?.click()}><FileUp />{t("mocks.import")}</DropdownMenuItem>
            <DropdownMenuItem disabled={!canCreateFolder} onClick={() => startAction("folder", selection.type === "folder" ? { folderId: selection.id } : selection.type === "endpoint" ? { endpointId: selection.id } : {})}><FolderPlus />{t("folders.create")}</DropdownMenuItem>
            <DropdownMenuItem disabled={!canCreateEndpoint} onClick={() => startAction("endpoint", selection.type === "folder" ? { folderId: selection.id } : {})}><Plus />{t("common.newApi")}</DropdownMenuItem>
            {canAddResponse && <DropdownMenuItem onClick={() => startAction("variant", selection.type === "endpoint" ? { endpointId: selection.id } : selection.type === "variant" ? { endpointId: selection.endpointId } : { endpointId: selectedFolder?.responseEndpointId ?? undefined, folderId: selection.type === "folder" ? selection.id : undefined })}><Plus />{t("common.addResponse")}</DropdownMenuItem>}
          </DropdownMenuContent></DropdownMenu><input id="import-endpoints" type="file" accept="application/json,.json" className="hidden" onChange={(event) => { void importFile(event.target.files?.[0]); event.target.value = ""; }} />
        </div>
        {loading ? <p className="px-2 py-4 text-sm text-muted-foreground">{t("common.loading")}</p> : <TreeDragContext.Provider value={{ tree, move: moveTreeNode, dragging, setDragging }}><nav aria-label={t("folders.title")} className="min-h-0 flex-1 space-y-1 overflow-y-auto" onDragOver={(event) => { const target = { type: "root" as const, id: ROOT }; if (event.target !== event.currentTarget || !dragging || !canDropTreeNode(tree, dragging, target)) return; event.preventDefault(); event.dataTransfer.dropEffect = "move"; }} onDrop={(event) => { const target = { type: "root" as const, id: ROOT }; if (event.target !== event.currentTarget || !dragging || !canDropTreeNode(tree, dragging, target)) return; event.preventDefault(); void moveTreeNode(dragging, target); setDragging(null); }}>
          {tree.folders.filter((folder) => !folder.parentId && !folder.parentEndpointId).map((folder) => <FolderBranch key={folder.id} folder={folder} folders={tree.folders} endpoints={tree.endpoints} depth={0} selection={selection} onSelect={setSelection} onAction={startAction} onRename={renameFolder} onDelete={deleteFolder} onToggleEndpoint={toggleEndpoint} onToggleVariant={toggleVariant} onRemoveVariant={removeVariant} onMoveVariant={moveVariant} t={t} />)}
          {tree.endpoints.filter((endpoint) => !endpoint.folderId).map((endpoint) => <EndpointBranch key={endpoint.id} endpoint={endpoint} folders={tree.folders} endpoints={tree.endpoints} depth={0} selection={selection} onSelect={setSelection} onAction={startAction} onRename={renameFolder} onDelete={deleteFolder} onToggleEndpoint={toggleEndpoint} onToggleVariant={toggleVariant} onRemoveVariant={removeVariant} onMoveVariant={moveVariant} t={t} />)}
        </nav></TreeDragContext.Provider>}
      </CardContent></Card>

      <div role="separator" aria-orientation="vertical" aria-label={t("folders.title")} aria-valuemin={180} aria-valuemax={480} aria-valuenow={treeWidth} tabIndex={0} className="group hidden cursor-col-resize touch-none items-center justify-center outline-none xl:flex" onPointerDown={(event: PointerEvent<HTMLDivElement>) => { event.preventDefault(); event.currentTarget.setPointerCapture(event.pointerId); }} onPointerMove={(event: PointerEvent<HTMLDivElement>) => { if (event.buttons === 1) resizeTree(event.clientX); }} onKeyDown={onResizeKeyDown}>
        <span className="h-10 w-1 rounded-full bg-border transition-colors group-hover:bg-primary group-focus-visible:bg-primary" />
      </div>

      <Card className="h-full min-h-0 min-w-0 overflow-hidden py-0"><CardContent className="h-full min-h-0 overflow-y-auto p-4 md:p-6">
        {selection.type === "endpoint" && selectedEndpoint && <EndpointEditor key={selectedEndpoint.id} id={selectedEndpoint.id} embedded onSaved={() => void reloadTree()} onDeleted={() => { setSelection(selectedEndpoint.folderId ? { type: "folder", id: selectedEndpoint.folderId } : { type: "root" }); void reloadTree(); }} />}
        {selection.type === "newEndpoint" && <EndpointEditor key={`new-${selection.folderId}`} folderId={selection.folderId} embedded onSaved={(id) => { setSelection({ type: "endpoint", id }); void reloadTree(); }} />}
        {(selection.type === "variant" || selection.type === "newVariant") && endpointForVariant && <VariantEditor key={`${endpointForVariant}-${variantId ?? `new-${selection.type === "newVariant" ? selection.folderId ?? "root" : "root"}`}`} endpointId={endpointForVariant} variantId={variantId} folderId={selection.type === "newVariant" ? selection.folderId : undefined} embedded onSaved={(id) => { setSelection({ type: "variant", id, endpointId: endpointForVariant }); void reloadTree(); }} onCancel={() => setSelection({ type: "endpoint", id: endpointForVariant })} />}
        {(selection.type === "root" || selection.type === "folder") && <div className="flex min-h-72 flex-col items-center justify-center gap-2 text-center"><Braces className="size-9 text-muted-foreground" /><p className="font-medium">{selectedFolder?.name ?? t("folders.root")}</p><p className="text-sm text-muted-foreground">{t("folders.selectDetails")}</p></div>}
      </CardContent></Card>
    </div>
    <PromptDialog open={Boolean(folderPrompt)} onOpenChange={(open) => { if (!open) setFolderPrompt(null); }} title={t(folderPrompt?.mode === "rename" ? "folders.renamePrompt" : "folders.namePrompt")} initialValue={folderPrompt?.folder?.name ?? ""} submitLabel={folderPrompt?.mode === "rename" ? t("folders.rename") : t("folders.create")} onSubmit={(name) => void saveFolderPrompt(name)} />
    <ConfirmDialog open={Boolean(pendingConfirm)} onOpenChange={(open) => { if (!open) setPendingConfirm(null); }} title={t("common.confirm")} description={pendingConfirm?.description ?? ""} confirmLabel={t("common.delete")} destructive onConfirm={() => { const action = pendingConfirm?.onConfirm; setPendingConfirm(null); action?.(); }} />
  </div>;
}

function FolderBranch({ folder, folders, endpoints, depth, selection, onSelect, onAction, onRename, onDelete, onToggleEndpoint, onToggleVariant, onRemoveVariant, onMoveVariant, t }: { folder: MockFolder; folders: MockFolder[]; endpoints: MockTreeEndpoint[]; depth: number; selection: TreeSelection; onSelect: (selection: TreeSelection) => void; onAction: (action: TreeAction, context: { folderId?: string; endpointId?: string }) => void; onRename: (folder: MockFolder) => void; onDelete: (folder: MockFolder) => void; onToggleEndpoint: (endpoint: MockTreeEndpoint) => void; onToggleVariant: (endpointId: string, variant: MockTreeEndpoint["variants"][number]) => void; onRemoveVariant: (endpointId: string, variant: MockTreeEndpoint["variants"][number]) => void; onMoveVariant: (endpoint: MockTreeEndpoint, variantId: string, offset: number) => void; t: ReturnType<typeof usePreferences>["t"] }) {
  const [expanded, setExpanded] = useState(true);
  const childFolders = folders.filter((item) => item.parentId === folder.id);
  const childEndpoints = endpoints.filter((item) => item.folderId === folder.id);
  const responseOwner = folder.responseEndpointId ? endpoints.find((item) => item.id === folder.responseEndpointId) : undefined;
  const folderVariants = responseOwner?.variants.filter((item) => item.folderId === folder.id) ?? [];
  const hasChildren = childFolders.length + childEndpoints.length + folderVariants.length > 0;
  const selected = selection.type === "folder" && selection.id === folder.id;
  return <Collapsible open={expanded} onOpenChange={setExpanded}>
    <div className="group flex min-w-0 items-center gap-1">
      <TreeExpander expanded={expanded} hasChildren={hasChildren} depth={depth} />
      <TreeRow id={folder.id} name={folder.name} detail={t(responseOwner ? "folders.responseCount" : "folders.apiCount", { count: responseOwner ? folder.variantCount : folder.endpointCount })} selected={selected} icon="folder" onSelect={() => onSelect({ type: "folder", id: folder.id })} dragNode={{ type: "folder", id: folder.id }} dropTarget={{ type: "folder", id: folder.id }} />
      <DropdownMenu><DropdownMenuTrigger render={<Button type="button" variant="ghost" size="icon-xs" className="sm:opacity-0 sm:group-hover:opacity-100 sm:focus-visible:opacity-100" aria-label={`${folder.name} ${t("folders.actions")}`} />}><Ellipsis /></DropdownMenuTrigger><DropdownMenuContent align="end">{responseOwner ? <><DropdownMenuItem onClick={() => onAction("variant", { endpointId: responseOwner.id, folderId: folder.id })}><Plus />{t("common.addResponse")}</DropdownMenuItem><DropdownMenuItem onClick={() => onAction("folder", { folderId: folder.id })}><FolderPlus />{t("folders.addChild")}</DropdownMenuItem></> : <><DropdownMenuItem onClick={() => onAction("folder", { folderId: folder.id })}><FolderPlus />{t("folders.addChild")}</DropdownMenuItem><DropdownMenuItem onClick={() => onAction("endpoint", { folderId: folder.id })}><Plus />{t("common.newApi")}</DropdownMenuItem></>}<DropdownMenuItem onClick={() => onRename(folder)}><Pencil />{t("folders.rename")}</DropdownMenuItem><DropdownMenuItem onClick={() => onDelete(folder)}><Trash2 />{t("folders.delete")}</DropdownMenuItem></DropdownMenuContent></DropdownMenu>
    </div>
    <CollapsibleContent><div>{childFolders.map((item) => <FolderBranch key={item.id} folder={item} folders={folders} endpoints={endpoints} depth={depth + 1} selection={selection} onSelect={onSelect} onAction={onAction} onRename={onRename} onDelete={onDelete} onToggleEndpoint={onToggleEndpoint} onToggleVariant={onToggleVariant} onRemoveVariant={onRemoveVariant} onMoveVariant={onMoveVariant} t={t} />)}{childEndpoints.map((item) => <EndpointBranch key={item.id} endpoint={item} folders={folders} endpoints={endpoints} depth={depth + 1} selection={selection} onSelect={onSelect} onAction={onAction} onRename={onRename} onDelete={onDelete} onToggleEndpoint={onToggleEndpoint} onToggleVariant={onToggleVariant} onRemoveVariant={onRemoveVariant} onMoveVariant={onMoveVariant} t={t} />)}{responseOwner && folderVariants.map((variant) => { const index = responseOwner.variants.findIndex((item) => item.id === variant.id); return <VariantBranch key={variant.id} variant={variant} endpointId={responseOwner.id} depth={depth + 1} index={index} count={responseOwner.variants.length} selected={selection.type === "variant" && selection.id === variant.id} onSelect={() => onSelect({ type: "variant", id: variant.id, endpointId: responseOwner.id })} onToggle={() => onToggleVariant(responseOwner.id, variant)} onDelete={() => onRemoveVariant(responseOwner.id, variant)} onMove={(offset) => onMoveVariant(responseOwner, variant.id, offset)} t={t} />; })}</div></CollapsibleContent>
  </Collapsible>;
}

function EndpointBranch({ endpoint, folders, endpoints, depth, selection, onSelect, onAction, onRename, onDelete, onToggleEndpoint, onToggleVariant, onRemoveVariant, onMoveVariant, t }: { endpoint: MockTreeEndpoint; folders: MockFolder[]; endpoints: MockTreeEndpoint[]; depth: number; selection: TreeSelection; onSelect: (selection: TreeSelection) => void; onAction: (action: TreeAction, context: { folderId?: string; endpointId?: string }) => void; onRename: (folder: MockFolder) => void; onDelete: (folder: MockFolder) => void; onToggleEndpoint: (endpoint: MockTreeEndpoint) => void; onToggleVariant: (endpointId: string, variant: MockTreeEndpoint["variants"][number]) => void; onRemoveVariant: (endpointId: string, variant: MockTreeEndpoint["variants"][number]) => void; onMoveVariant: (endpoint: MockTreeEndpoint, variantId: string, offset: number) => void; t: ReturnType<typeof usePreferences>["t"] }) {
  const [expanded, setExpanded] = useState(true);
  const childFolders = folders.filter((folder) => folder.parentEndpointId === endpoint.id);
  const hasChildren = childFolders.length + endpoint.variants.length > 0;
  const selected = selection.type === "endpoint" && selection.id === endpoint.id;
  return <Collapsible open={expanded} onOpenChange={setExpanded}>
    <div className="group flex min-w-0 items-center gap-1">
      <TreeExpander expanded={expanded} hasChildren={hasChildren} depth={depth} />
      <TreeRow id={endpoint.id} name={endpoint.name} detail={`${endpoint.method} ${endpoint.path}`} selected={selected} icon="endpoint" onSelect={() => onSelect({ type: "endpoint", id: endpoint.id })} dragNode={{ type: "endpoint", id: endpoint.id }} dropTarget={{ type: "endpoint", id: endpoint.id }} />
      <DropdownMenu><DropdownMenuTrigger render={<Button type="button" variant="ghost" size="icon-xs" className="sm:opacity-0 sm:group-hover:opacity-100 sm:focus-visible:opacity-100" aria-label={`${endpoint.name} ${t("folders.actions")}`} />}><Ellipsis /></DropdownMenuTrigger><DropdownMenuContent align="end"><DropdownMenuItem onClick={() => onAction("folder", { endpointId: endpoint.id })}><FolderPlus />{t("folders.addChild")}</DropdownMenuItem><DropdownMenuItem onClick={() => onAction("variant", { endpointId: endpoint.id })}><Plus />{t("common.addResponse")}</DropdownMenuItem><DropdownMenuItem onClick={() => onToggleEndpoint(endpoint)}><Braces />{t(endpoint.enabled ? "common.disableEndpoint" : "common.enableEndpoint")}</DropdownMenuItem></DropdownMenuContent></DropdownMenu>
    </div>
    <CollapsibleContent><div>{childFolders.map((folder) => <FolderBranch key={folder.id} folder={folder} folders={folders} endpoints={endpoints} depth={depth + 1} selection={selection} onSelect={onSelect} onAction={onAction} onRename={onRename} onDelete={onDelete} onToggleEndpoint={onToggleEndpoint} onToggleVariant={onToggleVariant} onRemoveVariant={onRemoveVariant} onMoveVariant={onMoveVariant} t={t} />)}{endpoint.variants.filter((variant) => !variant.folderId).map((variant) => { const index = endpoint.variants.findIndex((item) => item.id === variant.id); return <VariantBranch key={variant.id} variant={variant} endpointId={endpoint.id} depth={depth + 1} index={index} count={endpoint.variants.length} selected={selection.type === "variant" && selection.id === variant.id} onSelect={() => onSelect({ type: "variant", id: variant.id, endpointId: endpoint.id })} onToggle={() => onToggleVariant(endpoint.id, variant)} onDelete={() => onRemoveVariant(endpoint.id, variant)} onMove={(offset) => onMoveVariant(endpoint, variant.id, offset)} t={t} />; })}</div></CollapsibleContent>
  </Collapsible>;
}

function VariantBranch({ variant, endpointId, depth, index, count, selected, onSelect, onToggle, onDelete, onMove, t }: { variant: MockTreeEndpoint["variants"][number]; endpointId: string; depth: number; index: number; count: number; selected: boolean; onSelect: () => void; onToggle: () => void; onDelete: () => void; onMove: (offset: number) => void; t: ReturnType<typeof usePreferences>["t"] }) {
  return <div className="group flex min-w-0 items-center gap-1">
    <span className="w-6 shrink-0" style={{ marginLeft: depth * 12 }} />
    <TreeRow id={variant.id} name={variant.name} detail={variant.enabled ? undefined : t("common.disabled")} selected={selected} icon="variant" onSelect={onSelect} dragNode={{ type: "variant", id: variant.id, endpointId }} />
    <DropdownMenu><DropdownMenuTrigger render={<Button type="button" variant="ghost" size="icon-xs" className="sm:opacity-0 sm:group-hover:opacity-100 sm:focus-visible:opacity-100" aria-label={`${variant.name} ${t("folders.actions")}`} />}><Ellipsis /></DropdownMenuTrigger><DropdownMenuContent align="end"><DropdownMenuItem onClick={onToggle}>{t(variant.enabled ? "common.disable" : "common.enable")}</DropdownMenuItem><DropdownMenuItem disabled={index === 0} onClick={() => onMove(-1)}>{t("endpoint.moveUp")}</DropdownMenuItem><DropdownMenuItem disabled={index === count - 1} onClick={() => onMove(1)}>{t("endpoint.moveDown")}</DropdownMenuItem><DropdownMenuItem onClick={onDelete}><Trash2 />{t("endpoint.deleteVariant")}</DropdownMenuItem></DropdownMenuContent></DropdownMenu>
  </div>;
}

function TreeExpander({ expanded, hasChildren, depth }: { expanded: boolean; hasChildren: boolean; depth: number }) {
  const { t } = usePreferences();
  const collapseLabel = t("folders.collapse");
  const expandLabel = t("folders.expand");
  return hasChildren ? <CollapsibleTrigger render={<Button type="button" variant="ghost" size="icon-xs" className="shrink-0" style={{ marginLeft: depth * 12 }} aria-label={expanded ? collapseLabel : expandLabel} />}>{expanded ? <ChevronDown /> : <ChevronRight />}</CollapsibleTrigger> : <span className="w-6 shrink-0" style={{ marginLeft: depth * 12 }} />;
}

function TreeRow({ id, name, detail, selected, icon, onSelect, dragNode, dropTarget }: { id: string; name: string; detail?: string; selected: boolean; icon: "folder" | "endpoint" | "variant"; onSelect: () => void; dragNode?: TreeDragNode; dropTarget?: TreeDropTarget }) {
  const dragContext = useContext(TreeDragContext);
  const [dragOver, setDragOver] = useState(false);
  function onDragOver(event: DragEvent<HTMLButtonElement>) {
    if (!dropTarget || !dragContext) return;
    const source = dragContext.dragging;
    if (source && canDropTreeNode(dragContext.tree, source, dropTarget)) {
      event.preventDefault();
      event.dataTransfer.dropEffect = "move";
      setDragOver(true);
    }
  }
  return <Button type="button" variant="ghost" data-tree-id={id} draggable={Boolean(dragNode)} onDragStart={(event) => { if (!dragNode || !dragContext) return; dragContext.setDragging(dragNode); event.dataTransfer.setData("application/x-api-tree-node", JSON.stringify(dragNode)); event.dataTransfer.effectAllowed = "move"; }} onDragEnd={() => { setDragOver(false); dragContext?.setDragging(null); }} onDragOver={onDragOver} onDragLeave={() => setDragOver(false)} onDrop={(event) => { if (!dropTarget || !dragContext) return; const source = dragContext.dragging ?? readDragNode(event); if (!source || !canDropTreeNode(dragContext.tree, source, dropTarget)) return; event.preventDefault(); setDragOver(false); dragContext.setDragging(null); dragContext.move(source, dropTarget); }} onClick={onSelect} aria-current={selected ? "page" : undefined} className={`h-9 min-w-0 flex-1 justify-start gap-2 px-2 text-left text-sm ${selected ? "bg-accent font-medium text-accent-foreground" : "text-muted-foreground"} ${dragNode ? "cursor-grab active:cursor-grabbing" : ""} ${dragOver ? "ring-2 ring-primary" : ""}`}>
    {icon === "folder" ? selected ? <FolderOpen className="size-4 shrink-0" /> : <Folder className="size-4 shrink-0" /> : icon === "endpoint" ? <Braces className="size-4 shrink-0" /> : <GitBranch className="size-4 shrink-0" />}
    <span className="min-w-0 flex-1 truncate"><span className="block truncate">{name}</span>{detail && <span className="block truncate text-[10px] font-normal opacity-75">{detail}</span>}</span>
  </Button>;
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
