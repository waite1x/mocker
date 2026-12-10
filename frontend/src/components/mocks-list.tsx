"use client";

import { useEffect, useState } from "react";
import { Braces, ChevronDown, ChevronRight, Download, Ellipsis, FileUp, Folder, FolderOpen, FolderPlus, GitBranch, Pencil, Plus, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { api } from "@/lib/client-api";
import type { MockFolder, MockManagementTree, MockTreeEndpoint } from "@/lib/mock-types";
import { EndpointEditor } from "@/components/endpoint-editor";
import { VariantEditor } from "@/components/variant-editor";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { PageHeading } from "@/components/page-heading";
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

export function MocksList() {
  const { t } = usePreferences();
  const [tree, setTree] = useState<MockManagementTree>({ folders: [], endpoints: [] });
  const [selection, setSelection] = useState<TreeSelection>({ type: "root" });
  const [loading, setLoading] = useState(true);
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
    const message = folder.parentEndpointId ? t("folders.deleteResponseFolderConfirm", { name: folder.name }) : t("folders.deleteConfirm", { name: folder.name });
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

  return <>
    <PageHeading title={t("common.manageApis")} description={t("mocks.createUnique")} actions={<>
      <Button variant="outline" render={<a href={appUrl("/api/endpoints/export")} />}><Download />{t("mocks.export")}</Button>
      <Button variant="outline" disabled={selection.type !== "root" && (selection.type !== "folder" || Boolean(tree.folders.find((folder) => folder.id === selection.id)?.parentEndpointId))} onClick={() => document.getElementById("import-endpoints")?.click()}><FileUp />{t("mocks.import")}</Button>
      <input id="import-endpoints" type="file" accept="application/json,.json" className="hidden" onChange={(event) => { void importFile(event.target.files?.[0]); event.target.value = ""; }} />
      <Button variant="outline" disabled={selection.type === "variant" || selection.type === "newVariant" || (selection.type === "folder" && Boolean(tree.folders.find((folder) => folder.id === selection.id)?.parentEndpointId))} onClick={() => startAction("folder", selection.type === "folder" ? { folderId: selection.id } : selection.type === "endpoint" ? { endpointId: selection.id } : {})}><FolderPlus />{t("folders.create")}</Button>
      <Button disabled={selection.type === "endpoint" || selection.type === "variant" || selection.type === "newVariant" || (selection.type === "folder" && Boolean(tree.folders.find((folder) => folder.id === selection.id)?.parentEndpointId))} onClick={() => startAction("endpoint", selection.type === "folder" ? { folderId: selection.id } : {})}><Plus />{t("common.newApi")}</Button>
      {(selection.type === "endpoint" || selection.type === "variant" || (selection.type === "folder" && Boolean(tree.folders.find((folder) => folder.id === selection.id)?.parentEndpointId))) && <Button onClick={() => startAction("variant", selection.type === "endpoint" ? { endpointId: selection.id } : selection.type === "variant" ? { endpointId: selection.endpointId } : { endpointId: tree.folders.find((folder) => folder.id === selection.id)?.parentEndpointId ?? undefined, folderId: selection.id })}><Plus />{t("common.addResponse")}</Button>}
    </>} />

    <div className="grid min-w-0 gap-4 xl:grid-cols-[17rem_minmax(0,1fr)]">
      <Card className="h-fit min-w-0"><CardContent className="space-y-2 p-3">
        <h2 className="px-2 py-1 text-sm font-semibold">{t("folders.title")}</h2>
        {loading ? <p className="px-2 py-4 text-sm text-muted-foreground">{t("common.loading")}</p> : <nav aria-label={t("folders.title")} className="space-y-1">
          <TreeRow id={ROOT} name={t("folders.root")} selected={selection.type === "root"} icon="folder" onSelect={() => setSelection({ type: "root" })} />
          {tree.folders.filter((folder) => !folder.parentId && !folder.parentEndpointId).map((folder) => <FolderBranch key={folder.id} folder={folder} folders={tree.folders} endpoints={tree.endpoints} depth={0} selection={selection} onSelect={setSelection} onAction={startAction} onRename={renameFolder} onDelete={deleteFolder} onToggleEndpoint={toggleEndpoint} onToggleVariant={toggleVariant} onRemoveVariant={removeVariant} onMoveVariant={moveVariant} t={t} />)}
          {tree.endpoints.filter((endpoint) => !endpoint.folderId).map((endpoint) => <EndpointBranch key={endpoint.id} endpoint={endpoint} folders={tree.folders} endpoints={tree.endpoints} depth={0} selection={selection} onSelect={setSelection} onAction={startAction} onRename={renameFolder} onDelete={deleteFolder} onToggleEndpoint={toggleEndpoint} onToggleVariant={toggleVariant} onRemoveVariant={removeVariant} onMoveVariant={moveVariant} t={t} />)}
        </nav>}
      </CardContent></Card>

      <Card className="min-w-0"><CardContent className="p-4 md:p-6">
        {selection.type === "endpoint" && selectedEndpoint && <EndpointEditor key={selectedEndpoint.id} id={selectedEndpoint.id} embedded onSaved={() => void reloadTree()} onDeleted={() => { setSelection(selectedEndpoint.folderId ? { type: "folder", id: selectedEndpoint.folderId } : { type: "root" }); void reloadTree(); }} />}
        {selection.type === "newEndpoint" && <EndpointEditor key={`new-${selection.folderId}`} folderId={selection.folderId} embedded onSaved={(id) => { setSelection({ type: "endpoint", id }); void reloadTree(); }} />}
        {(selection.type === "variant" || selection.type === "newVariant") && endpointForVariant && <VariantEditor key={`${endpointForVariant}-${variantId ?? `new-${selection.type === "newVariant" ? selection.folderId ?? "root" : "root"}`}`} endpointId={endpointForVariant} variantId={variantId} folderId={selection.type === "newVariant" ? selection.folderId : undefined} embedded onSaved={(id) => { setSelection({ type: "variant", id, endpointId: endpointForVariant }); void reloadTree(); }} onCancel={() => setSelection({ type: "endpoint", id: endpointForVariant })} />}
        {(selection.type === "root" || selection.type === "folder") && <div className="flex min-h-72 flex-col items-center justify-center gap-2 text-center"><Braces className="size-9 text-muted-foreground" /><p className="font-medium">{selectedFolder?.name ?? t("folders.root")}</p><p className="text-sm text-muted-foreground">{t("folders.selectDetails")}</p></div>}
      </CardContent></Card>
    </div>
    <PromptDialog open={Boolean(folderPrompt)} onOpenChange={(open) => { if (!open) setFolderPrompt(null); }} title={t(folderPrompt?.mode === "rename" ? "folders.renamePrompt" : "folders.namePrompt")} initialValue={folderPrompt?.folder?.name ?? ""} submitLabel={folderPrompt?.mode === "rename" ? t("folders.rename") : t("folders.create")} onSubmit={(name) => void saveFolderPrompt(name)} />
    <ConfirmDialog open={Boolean(pendingConfirm)} onOpenChange={(open) => { if (!open) setPendingConfirm(null); }} title={t("common.confirm")} description={pendingConfirm?.description ?? ""} confirmLabel={t("common.delete")} destructive onConfirm={() => { const action = pendingConfirm?.onConfirm; setPendingConfirm(null); action?.(); }} />
  </>;
}

function FolderBranch({ folder, folders, endpoints, depth, selection, onSelect, onAction, onRename, onDelete, onToggleEndpoint, onToggleVariant, onRemoveVariant, onMoveVariant, t }: { folder: MockFolder; folders: MockFolder[]; endpoints: MockTreeEndpoint[]; depth: number; selection: TreeSelection; onSelect: (selection: TreeSelection) => void; onAction: (action: TreeAction, context: { folderId?: string; endpointId?: string }) => void; onRename: (folder: MockFolder) => void; onDelete: (folder: MockFolder) => void; onToggleEndpoint: (endpoint: MockTreeEndpoint) => void; onToggleVariant: (endpointId: string, variant: MockTreeEndpoint["variants"][number]) => void; onRemoveVariant: (endpointId: string, variant: MockTreeEndpoint["variants"][number]) => void; onMoveVariant: (endpoint: MockTreeEndpoint, variantId: string, offset: number) => void; t: ReturnType<typeof usePreferences>["t"] }) {
  const [expanded, setExpanded] = useState(true);
  const childFolders = folders.filter((item) => item.parentId === folder.id);
  const childEndpoints = endpoints.filter((item) => item.folderId === folder.id);
  const responseOwner = folder.parentEndpointId ? endpoints.find((item) => item.id === folder.parentEndpointId) : undefined;
  const folderVariants = responseOwner?.variants.filter((item) => item.folderId === folder.id) ?? [];
  const hasChildren = childFolders.length + childEndpoints.length + folderVariants.length > 0;
  const selected = selection.type === "folder" && selection.id === folder.id;
  return <div>
    <div className="group flex min-w-0 items-center gap-1">
      <TreeExpander expanded={expanded} hasChildren={hasChildren} onToggle={() => setExpanded((value) => !value)} />
      <TreeRow id={folder.id} name={folder.name} detail={t(responseOwner ? "folders.responseCount" : "folders.apiCount", { count: responseOwner ? folder.variantCount : folder.endpointCount })} depth={depth} selected={selected} icon="folder" onSelect={() => onSelect({ type: "folder", id: folder.id })} />
      <DropdownMenu><DropdownMenuTrigger render={<Button type="button" variant="ghost" size="icon-xs" className="sm:opacity-0 sm:group-hover:opacity-100 sm:focus-visible:opacity-100" aria-label={`${folder.name} ${t("folders.actions")}`} />}><Ellipsis /></DropdownMenuTrigger><DropdownMenuContent align="end">{responseOwner ? <DropdownMenuItem onClick={() => onAction("variant", { endpointId: responseOwner.id, folderId: folder.id })}><Plus />{t("common.addResponse")}</DropdownMenuItem> : <><DropdownMenuItem onClick={() => onAction("folder", { folderId: folder.id })}><FolderPlus />{t("folders.addChild")}</DropdownMenuItem><DropdownMenuItem onClick={() => onAction("endpoint", { folderId: folder.id })}><Plus />{t("common.newApi")}</DropdownMenuItem></>}<DropdownMenuItem onClick={() => onRename(folder)}><Pencil />{t("folders.rename")}</DropdownMenuItem><DropdownMenuItem onClick={() => onDelete(folder)}><Trash2 />{t("folders.delete")}</DropdownMenuItem></DropdownMenuContent></DropdownMenu>
    </div>
    {expanded && <div>{childFolders.map((item) => <FolderBranch key={item.id} folder={item} folders={folders} endpoints={endpoints} depth={depth + 1} selection={selection} onSelect={onSelect} onAction={onAction} onRename={onRename} onDelete={onDelete} onToggleEndpoint={onToggleEndpoint} onToggleVariant={onToggleVariant} onRemoveVariant={onRemoveVariant} onMoveVariant={onMoveVariant} t={t} />)}{childEndpoints.map((item) => <EndpointBranch key={item.id} endpoint={item} folders={folders} endpoints={endpoints} depth={depth + 1} selection={selection} onSelect={onSelect} onAction={onAction} onRename={onRename} onDelete={onDelete} onToggleEndpoint={onToggleEndpoint} onToggleVariant={onToggleVariant} onRemoveVariant={onRemoveVariant} onMoveVariant={onMoveVariant} t={t} />)}{responseOwner && folderVariants.map((variant) => { const index = responseOwner.variants.findIndex((item) => item.id === variant.id); return <VariantBranch key={variant.id} variant={variant} depth={depth + 1} index={index} count={responseOwner.variants.length} selected={selection.type === "variant" && selection.id === variant.id} onSelect={() => onSelect({ type: "variant", id: variant.id, endpointId: responseOwner.id })} onToggle={() => onToggleVariant(responseOwner.id, variant)} onDelete={() => onRemoveVariant(responseOwner.id, variant)} onMove={(offset) => onMoveVariant(responseOwner, variant.id, offset)} t={t} />; })}</div>}
  </div>;
}

function EndpointBranch({ endpoint, folders, endpoints, depth, selection, onSelect, onAction, onRename, onDelete, onToggleEndpoint, onToggleVariant, onRemoveVariant, onMoveVariant, t }: { endpoint: MockTreeEndpoint; folders: MockFolder[]; endpoints: MockTreeEndpoint[]; depth: number; selection: TreeSelection; onSelect: (selection: TreeSelection) => void; onAction: (action: TreeAction, context: { folderId?: string; endpointId?: string }) => void; onRename: (folder: MockFolder) => void; onDelete: (folder: MockFolder) => void; onToggleEndpoint: (endpoint: MockTreeEndpoint) => void; onToggleVariant: (endpointId: string, variant: MockTreeEndpoint["variants"][number]) => void; onRemoveVariant: (endpointId: string, variant: MockTreeEndpoint["variants"][number]) => void; onMoveVariant: (endpoint: MockTreeEndpoint, variantId: string, offset: number) => void; t: ReturnType<typeof usePreferences>["t"] }) {
  const [expanded, setExpanded] = useState(true);
  const childFolders = folders.filter((folder) => folder.parentEndpointId === endpoint.id);
  const hasChildren = childFolders.length + endpoint.variants.length > 0;
  const selected = selection.type === "endpoint" && selection.id === endpoint.id;
  return <div>
    <div className="group flex min-w-0 items-center gap-1">
      <TreeExpander expanded={expanded} hasChildren={hasChildren} onToggle={() => setExpanded((value) => !value)} />
      <TreeRow id={endpoint.id} name={endpoint.name} detail={`${endpoint.method} ${endpoint.path}`} depth={depth} selected={selected} icon="endpoint" onSelect={() => onSelect({ type: "endpoint", id: endpoint.id })} />
      <DropdownMenu><DropdownMenuTrigger render={<Button type="button" variant="ghost" size="icon-xs" className="sm:opacity-0 sm:group-hover:opacity-100 sm:focus-visible:opacity-100" aria-label={`${endpoint.name} ${t("folders.actions")}`} />}><Ellipsis /></DropdownMenuTrigger><DropdownMenuContent align="end"><DropdownMenuItem onClick={() => onAction("folder", { endpointId: endpoint.id })}><FolderPlus />{t("folders.addChild")}</DropdownMenuItem><DropdownMenuItem onClick={() => onAction("variant", { endpointId: endpoint.id })}><Plus />{t("common.addResponse")}</DropdownMenuItem><DropdownMenuItem onClick={() => onToggleEndpoint(endpoint)}><Braces />{t(endpoint.enabled ? "common.disableEndpoint" : "common.enableEndpoint")}</DropdownMenuItem></DropdownMenuContent></DropdownMenu>
    </div>
    {expanded && <div>{childFolders.map((folder) => <FolderBranch key={folder.id} folder={folder} folders={folders} endpoints={endpoints} depth={depth + 1} selection={selection} onSelect={onSelect} onAction={onAction} onRename={onRename} onDelete={onDelete} onToggleEndpoint={onToggleEndpoint} onToggleVariant={onToggleVariant} onRemoveVariant={onRemoveVariant} onMoveVariant={onMoveVariant} t={t} />)}{endpoint.variants.filter((variant) => !variant.folderId).map((variant) => { const index = endpoint.variants.findIndex((item) => item.id === variant.id); return <VariantBranch key={variant.id} variant={variant} depth={depth + 1} index={index} count={endpoint.variants.length} selected={selection.type === "variant" && selection.id === variant.id} onSelect={() => onSelect({ type: "variant", id: variant.id, endpointId: endpoint.id })} onToggle={() => onToggleVariant(endpoint.id, variant)} onDelete={() => onRemoveVariant(endpoint.id, variant)} onMove={(offset) => onMoveVariant(endpoint, variant.id, offset)} t={t} />; })}</div>}
  </div>;
}

function VariantBranch({ variant, depth, index, count, selected, onSelect, onToggle, onDelete, onMove, t }: { variant: MockTreeEndpoint["variants"][number]; depth: number; index: number; count: number; selected: boolean; onSelect: () => void; onToggle: () => void; onDelete: () => void; onMove: (offset: number) => void; t: ReturnType<typeof usePreferences>["t"] }) {
  return <div className="group flex min-w-0 items-center gap-1">
    <span className="w-6 shrink-0" />
    <TreeRow id={variant.id} name={variant.name} detail={variant.enabled ? undefined : t("common.disabled")} depth={depth} selected={selected} icon="variant" onSelect={onSelect} />
    <DropdownMenu><DropdownMenuTrigger render={<Button type="button" variant="ghost" size="icon-xs" className="sm:opacity-0 sm:group-hover:opacity-100 sm:focus-visible:opacity-100" aria-label={`${variant.name} ${t("folders.actions")}`} />}><Ellipsis /></DropdownMenuTrigger><DropdownMenuContent align="end"><DropdownMenuItem onClick={onToggle}>{t(variant.enabled ? "common.disable" : "common.enable")}</DropdownMenuItem><DropdownMenuItem disabled={index === 0} onClick={() => onMove(-1)}>{t("endpoint.moveUp")}</DropdownMenuItem><DropdownMenuItem disabled={index === count - 1} onClick={() => onMove(1)}>{t("endpoint.moveDown")}</DropdownMenuItem><DropdownMenuItem onClick={onDelete}><Trash2 />{t("endpoint.deleteVariant")}</DropdownMenuItem></DropdownMenuContent></DropdownMenu>
  </div>;
}

function TreeExpander({ expanded, hasChildren, onToggle }: { expanded: boolean; hasChildren: boolean; onToggle: () => void }) {
  const { t } = usePreferences();
  const collapseLabel = t("folders.collapse");
  const expandLabel = t("folders.expand");
  return hasChildren ? <Button type="button" variant="ghost" size="icon-xs" className="shrink-0" aria-label={expanded ? collapseLabel : expandLabel} onClick={onToggle}>{expanded ? <ChevronDown /> : <ChevronRight />}</Button> : <span className="w-6 shrink-0" />;
}

function TreeRow({ id, name, detail, depth = 0, selected, icon, onSelect }: { id: string; name: string; detail?: string; depth?: number; selected: boolean; icon: "folder" | "endpoint" | "variant"; onSelect: () => void }) {
  return <Button type="button" variant="ghost" data-tree-id={id} onClick={onSelect} aria-current={selected ? "page" : undefined} className={`h-9 min-w-0 flex-1 justify-start gap-2 px-2 text-left text-sm ${selected ? "bg-accent font-medium text-accent-foreground" : "text-muted-foreground"}`} style={{ marginLeft: depth * 12 }}>
    {icon === "folder" ? selected ? <FolderOpen className="size-4 shrink-0" /> : <Folder className="size-4 shrink-0" /> : icon === "endpoint" ? <Braces className="size-4 shrink-0" /> : <GitBranch className="size-4 shrink-0" />}
    <span className="min-w-0 flex-1 truncate"><span className="block truncate">{name}</span>{detail && <span className="block truncate text-[10px] font-normal opacity-75">{detail}</span>}</span>
  </Button>;
}
