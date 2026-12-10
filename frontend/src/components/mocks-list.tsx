"use client";

import { useEffect, useMemo, useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { ChevronDown, ChevronRight, Download, Ellipsis, FileUp, Folder, FolderOpen, FolderPlus, Pencil, Plus, Search, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { api } from "@/lib/client-api";
import type { MockEndpoint, MockFolder } from "@/lib/mock-types";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { Checkbox } from "@/components/ui/checkbox";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { PageHeading } from "@/components/page-heading";
import { MethodBadge } from "@/components/method-badge";
import { appUrl } from "@/lib/utils";
import { usePreferences } from "@/lib/preferences";

const ROOT_FOLDER = "root";

export function MocksList() {
  const { t } = usePreferences();
  const [searchParams, setSearchParams] = useSearchParams();
  const selectedFolderId = searchParams.get("folderId") || ROOT_FOLDER;
  const [folders, setFolders] = useState<MockFolder[]>([]);
  const [endpoints, setEndpoints] = useState<MockEndpoint[]>([]);
  const [search, setSearch] = useState("");
  const [method, setMethod] = useState("all");
  const [enabled, setEnabled] = useState("all");
  const [selected, setSelected] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);
  const query = useMemo(() => {
    const params = new URLSearchParams({ folderId: selectedFolderId });
    if (search) params.set("search", search);
    if (method !== "all") params.set("method", method);
    if (enabled !== "all") params.set("enabled", enabled);
    return params;
  }, [search, method, enabled, selectedFolderId]);

  async function reload() {
    try {
      const result = await api<{ data: MockEndpoint[] }>(`/api/endpoints?${query}`);
      setEndpoints(result.data);
      setSelected([]);
    } catch (error) { toast.error(error instanceof Error ? error.message : t("common.failedLoad")); }
    finally { setLoading(false); }
  }

  async function reloadFolders() {
    try {
      const result = await api<{ data: MockFolder[] }>("/api/folders");
      setFolders(result.data);
    } catch (error) { toast.error(error instanceof Error ? error.message : t("folders.failedLoad")); }
  }

  useEffect(() => {
    let active = true;
    api<{ data: MockFolder[] }>("/api/folders").then((result) => { if (active) setFolders(result.data); })
      .catch((error) => { if (active) toast.error(error instanceof Error ? error.message : t("folders.failedLoad")); });
    return () => { active = false; };
  }, []);

  useEffect(() => {
    let active = true;
    setLoading(true);
    api<{ data: MockEndpoint[] }>(`/api/endpoints?${query}`).then((result) => { if (active) { setEndpoints(result.data); setSelected([]); } })
      .catch((error) => { if (active) toast.error(error instanceof Error ? error.message : t("common.failedLoad")); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [query]);

  function selectFolder(folderId: string) {
    setSearchParams((current) => {
      const next = new URLSearchParams(current);
      if (folderId === ROOT_FOLDER) next.delete("folderId");
      else next.set("folderId", folderId);
      return next;
    });
  }

  async function createFolder() {
    const name = window.prompt(t("folders.namePrompt"));
    if (name === null || !name.trim()) return;
    const parentId = selectedFolderId === ROOT_FOLDER ? null : selectedFolderId;
    try {
      const result = await api<{ data: MockFolder }>("/api/folders", { method: "POST", body: JSON.stringify({ name, parentId }) });
      await reloadFolders();
      selectFolder(result.data.id);
      toast.success(t("folders.created"));
    } catch (error) { toast.error(error instanceof Error ? error.message : t("folders.createFailed")); }
  }

  async function renameFolder(folder: MockFolder) {
    const name = window.prompt(t("folders.renamePrompt"), folder.name);
    if (name === null || !name.trim() || name.trim() === folder.name) return;
    try {
      await api(`/api/folders/${folder.id}`, { method: "PUT", body: JSON.stringify({ name }) });
      await reloadFolders();
      toast.success(t("folders.renamed"));
    } catch (error) { toast.error(error instanceof Error ? error.message : t("folders.renameFailed")); }
  }

  async function deleteFolder(folder: MockFolder) {
    if (!window.confirm(t("folders.deleteConfirm", { name: folder.name }))) return;
    try {
      await api(`/api/folders/${folder.id}`, { method: "DELETE" });
      await reloadFolders();
      if (selectedFolderId === folder.id) selectFolder(folder.parentId || ROOT_FOLDER);
      toast.success(t("folders.deleted"));
    } catch (error) { toast.error(error instanceof Error ? error.message : t("folders.deleteFailed")); }
  }

  async function toggle(endpoint: MockEndpoint, value: boolean) {
    try { await api(`/api/endpoints/${endpoint.id}/toggle`, { method: "PATCH", body: JSON.stringify({ enabled: value }) }); setEndpoints((items) => items.map((item) => item.id === endpoint.id ? { ...item, enabled: value } : item)); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("common.updateFailed")); }
  }

  async function removeSelected() {
    if (!window.confirm(t("mocks.confirmDelete", { count: selected.length }))) return;
    try { await api("/api/endpoints/bulk", { method: "POST", body: JSON.stringify({ ids: selected }) }); toast.success(t("mocks.deletedCount", { count: selected.length })); await reload(); await reloadFolders(); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("mocks.bulkDelete")); }
  }

  async function importFile(file?: File) {
    if (!file) return;
    if (file.size > 25 * 1024 * 1024) { toast.error(t("mocks.importFile")); return; }
    try {
      const result = await api<{ imported: number }>(`/api/endpoints/import?folderId=${encodeURIComponent(selectedFolderId)}`, { method: "POST", body: await file.text() });
      toast.success(t("mocks.importedCount", { count: result.imported })); await reload(); await reloadFolders();
    } catch (error) { toast.error(error instanceof Error ? error.message : t("mocks.importFailed")); }
  }

  const selectedCount = endpoints.filter((endpoint) => selected.includes(endpoint.id)).length;
  const allSelected = endpoints.length > 0 && selectedCount === endpoints.length;
  const selectedFolder = folders.find((folder) => folder.id === selectedFolderId);
  const returnQuery = selectedFolderId === ROOT_FOLDER ? "" : `?folderId=${encodeURIComponent(selectedFolderId)}`;
  const folderTree = buildFolderTree(folders);

  return <>
    <PageHeading title={t("common.manageApis")} description={t("mocks.createUnique")} actions={<><Button variant="outline" render={<a href={appUrl("/api/endpoints/export")} />}><Download />{t("mocks.export")}</Button><Button variant="outline" onClick={() => document.getElementById("import-endpoints")?.click()}><FileUp />{t("mocks.import")}</Button><input id="import-endpoints" type="file" accept="application/json,.json" className="hidden" onChange={(event) => { void importFile(event.target.files?.[0]); event.target.value = ""; }} /><Button render={<Link to={`/mocks/new${returnQuery}`} />}><Plus />{t("common.newApi")}</Button></>} />
    <div className="grid min-w-0 gap-4 xl:grid-cols-[17rem_minmax(0,1fr)]">
      <Card className="h-fit"><CardContent className="space-y-3 p-3">
        <div className="flex items-center justify-between gap-2 px-2"><h2 className="text-sm font-semibold">{t("folders.title")}</h2><Button type="button" variant="ghost" size="icon-sm" aria-label={selectedFolder ? t("folders.addChild") : t("folders.create")} title={selectedFolder ? t("folders.addChild") : t("folders.create")} onClick={() => void createFolder()}><FolderPlus /></Button></div>
        <nav aria-label={t("folders.title")} className="space-y-1">
          <FolderTreeRow id={ROOT_FOLDER} name={t("folders.root")} count={undefined} depth={0} selected={selectedFolderId === ROOT_FOLDER} hasChildren={folderTree.length > 0} onSelect={selectFolder} />
          {folderTree.map((folder) => <FolderBranch key={folder.id} folder={folder} depth={0} selectedFolderId={selectedFolderId} onSelect={selectFolder} onRename={renameFolder} onDelete={deleteFolder} t={t} />)}
        </nav>
      </CardContent></Card>

      <Card className="min-w-0"><CardContent className="space-y-4 pt-6">
        <div className="flex flex-wrap items-center justify-between gap-2"><div><h2 className="font-semibold">{selectedFolder?.name ?? t("folders.rootApis")}</h2><p className="text-xs text-muted-foreground">{selectedFolder ? t("folders.apiCount", { count: selectedFolder.endpointCount }) : t("folders.rootDescription")}</p></div></div>
        <div className="flex flex-col gap-3 lg:flex-row"><div className="relative min-w-48 flex-1"><Search className="absolute top-2.5 left-3 size-4 text-muted-foreground" /><Input value={search} onChange={(event) => setSearch(event.target.value)} placeholder={t("mocks.searchEndpoint")} className="pl-9" /></div>
          <FilterSelect label={t("common.method")} value={method} onChange={setMethod} options={[["all", t("common.allMethods")], ...["GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "ANY"].map((value) => [value, value])]} />
          <FilterSelect label={t("common.enabled")} value={enabled} onChange={setEnabled} options={[["all", t("common.allStatuses")], ["true", t("mocks.enabled")], ["false", t("mocks.disabled")]]} />
        </div>
        {selected.length > 0 && <div className="flex items-center gap-2"><span className="text-sm text-muted-foreground">{t("mocks.selectedCount", { count: selected.length })}</span><Button variant="destructive" size="sm" onClick={() => void removeSelected()}><Trash2 />{t("mocks.deleteSelected")}</Button></div>}
        <div className="overflow-x-auto rounded-md border"><Table><TableHeader><TableRow><TableHead className="w-10"><Checkbox aria-label={t("mocks.selectAll")} checked={allSelected} indeterminate={!allSelected && selectedCount > 0} onCheckedChange={(checked) => setSelected(checked === true ? endpoints.map(({ id }) => id) : [])} /></TableHead><TableHead>{t("common.endpoint")}</TableHead><TableHead>{t("common.requestMethod")}</TableHead><TableHead>{t("common.responseVariants")}</TableHead><TableHead>{t("common.status")}</TableHead><TableHead className="w-20" /></TableRow></TableHeader><TableBody>
          {loading ? <TableRow><TableCell colSpan={6} className="py-10 text-center text-muted-foreground">{t("common.loading")}</TableCell></TableRow> : endpoints.length === 0 ? <TableRow><TableCell colSpan={6} className="py-12 text-center"><p className="font-medium">{t("folders.emptyApis")}</p><p className="mt-1 text-sm text-muted-foreground">{t("mocks.adjustFilters")}</p></TableCell></TableRow> : endpoints.map((endpoint) => <TableRow key={endpoint.id}>
            <TableCell><Checkbox aria-label={t("mocks.select", { name: endpoint.name })} checked={selected.includes(endpoint.id)} onCheckedChange={(checked) => setSelected((items) => checked ? [...items, endpoint.id] : items.filter((id) => id !== endpoint.id))} /></TableCell>
            <TableCell><Link to={`/mocks/${endpoint.id}${returnQuery}`} className="font-medium hover:underline">{endpoint.name}</Link><div className="mt-1 flex items-center gap-2"><code className="max-w-96 truncate text-xs text-muted-foreground">{endpoint.path}</code><span className="text-xs text-muted-foreground">{endpoint.description}</span></div></TableCell>
            <TableCell><MethodBadge method={endpoint.method} /></TableCell><TableCell><Badge variant="secondary">{endpoint.enabledVariantCount} / {endpoint.variantCount}</Badge><span className="ml-2 text-xs text-muted-foreground">{t("mocks.enabledTotal")}</span></TableCell>
            <TableCell><Switch checked={endpoint.enabled} onCheckedChange={(value) => void toggle(endpoint, value)} aria-label={`${t(endpoint.enabled ? "common.disable" : "common.enable")} ${endpoint.name}`} /></TableCell>
            <TableCell><DropdownMenu><DropdownMenuTrigger render={<Button variant="ghost" size="icon-sm" aria-label={`${endpoint.name} ${t("mocks.actions")}`} />}><Ellipsis /></DropdownMenuTrigger><DropdownMenuContent align="end"><DropdownMenuItem render={<Link to={`/mocks/${endpoint.id}${returnQuery}`} />}>{t("mocks.endpointResponse")}</DropdownMenuItem><DropdownMenuItem onClick={() => void toggle(endpoint, !endpoint.enabled)}>{t(endpoint.enabled ? "common.disableEndpoint" : "common.enableEndpoint")}</DropdownMenuItem></DropdownMenuContent></DropdownMenu></TableCell>
          </TableRow>)}
        </TableBody></Table></div>
        <p className="text-xs text-muted-foreground">{t("mocks.duplicateCount", { count: endpoints.length })}</p>
      </CardContent></Card>
    </div>
  </>;
}

type FolderNode = MockFolder & { children: FolderNode[] };

function buildFolderTree(folders: MockFolder[]) {
  const nodes = new Map(folders.map((folder) => [folder.id, { ...folder, children: [] as FolderNode[] }]));
  const roots: FolderNode[] = [];
  for (const node of nodes.values()) {
    const parent = node.parentId ? nodes.get(node.parentId) : undefined;
    if (parent) parent.children.push(node);
    else roots.push(node);
  }
  const sort = (items: FolderNode[]) => { items.sort((a, b) => a.name.localeCompare(b.name)); items.forEach((item) => sort(item.children)); };
  sort(roots);
  return roots;
}

function FolderBranch({ folder, depth, selectedFolderId, onSelect, onRename, onDelete, t }: { folder: FolderNode; depth: number; selectedFolderId: string; onSelect: (id: string) => void; onRename: (folder: MockFolder) => void; onDelete: (folder: MockFolder) => void; t: ReturnType<typeof usePreferences>["t"] }) {
  const [expanded, setExpanded] = useState(true);
  const hasChildren = folder.children.length > 0;
  return <div>
    <div className="group flex items-center gap-1">
      {hasChildren ? <Button type="button" variant="ghost" size="icon-xs" aria-label={expanded ? t("folders.collapse") : t("folders.expand")} onClick={() => setExpanded((value) => !value)}><span className="sr-only">{expanded ? t("folders.collapse") : t("folders.expand")}</span>{expanded ? <ChevronDown /> : <ChevronRight />}</Button> : <span className="w-6 shrink-0" />}
      <FolderTreeRow id={folder.id} name={folder.name} count={folder.endpointCount} depth={depth} selected={selectedFolderId === folder.id} hasChildren={hasChildren} onSelect={onSelect} />
      <DropdownMenu><DropdownMenuTrigger render={<Button type="button" variant="ghost" size="icon-xs" className="sm:opacity-0 sm:group-hover:opacity-100 sm:focus-visible:opacity-100" aria-label={`${folder.name} ${t("folders.actions")}`} />}><Ellipsis /></DropdownMenuTrigger><DropdownMenuContent align="end"><DropdownMenuItem onClick={() => onRename(folder)}><Pencil />{t("folders.rename")}</DropdownMenuItem><DropdownMenuItem onClick={() => onDelete(folder)}><Trash2 />{t("folders.delete")}</DropdownMenuItem></DropdownMenuContent></DropdownMenu>
    </div>
    {expanded && folder.children.map((child) => <FolderBranch key={child.id} folder={child} depth={depth + 1} selectedFolderId={selectedFolderId} onSelect={onSelect} onRename={onRename} onDelete={onDelete} t={t} />)}
  </div>;
}

function FolderTreeRow({ id, name, count, depth, selected, hasChildren, onSelect }: { id: string; name: string; count?: number; depth: number; selected: boolean; hasChildren: boolean; onSelect: (id: string) => void }) {
  return <button type="button" onClick={() => onSelect(id)} aria-current={selected ? "page" : undefined} className={`flex h-8 min-w-0 flex-1 items-center gap-2 rounded-md px-2 text-left text-sm hover:bg-accent ${selected ? "bg-accent font-medium text-accent-foreground" : "text-muted-foreground"}`} style={{ marginLeft: depth * 12 }}>
    {selected || hasChildren ? <FolderOpen className="size-4 shrink-0" /> : <Folder className="size-4 shrink-0" />}<span className="min-w-0 flex-1 truncate">{name}</span>{count !== undefined && <span className="text-xs tabular-nums">{count}</span>}
  </button>;
}

function FilterSelect({ label, value, onChange, options }: { label: string; value: string; onChange: (value: string) => void; options: string[][] }) {
  return <Select value={value} onValueChange={(next) => onChange(next ?? "all")}><SelectTrigger className="w-full sm:w-40" aria-label={label}><SelectValue /></SelectTrigger><SelectContent>{options.map(([key, text]) => <SelectItem key={key} value={key}>{text}</SelectItem>)}</SelectContent></Select>;
}
