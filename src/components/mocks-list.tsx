"use client";

import { Link } from "react-router-dom";
import { useEffect, useMemo, useState } from "react";
import { Download, Ellipsis, FileUp, Plus, Search, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { api } from "@/lib/client-api";
import type { MockEndpoint } from "@/lib/mock-types";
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

export function MocksList() {
  const [endpoints, setEndpoints] = useState<MockEndpoint[]>([]);
  const [search, setSearch] = useState("");
  const [method, setMethod] = useState("all");
  const [enabled, setEnabled] = useState("all");
  const [selected, setSelected] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);
  const query = useMemo(() => { const params = new URLSearchParams(); if (search) params.set("search", search); if (method !== "all") params.set("method", method); if (enabled !== "all") params.set("enabled", enabled); return params; }, [search, method, enabled]);

  async function reload() {
    try { const result = await api<{ data: MockEndpoint[] }>(`/api/endpoints?${query}`); setEndpoints(result.data); setSelected([]); }
    catch (error) { toast.error(error instanceof Error ? error.message : "加载接口失败"); }
    finally { setLoading(false); }
  }
  useEffect(() => {
    let active = true;
    api<{ data: MockEndpoint[] }>(`/api/endpoints?${query}`).then((result) => { if (active) { setEndpoints(result.data); setSelected([]); } })
      .catch((error) => { if (active) toast.error(error instanceof Error ? error.message : "加载接口失败"); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [query]);

  async function toggle(endpoint: MockEndpoint, value: boolean) {
    try { await api(`/api/endpoints/${endpoint.id}/toggle`, { method: "PATCH", body: JSON.stringify({ enabled: value }) }); setEndpoints((items) => items.map((item) => item.id === endpoint.id ? { ...item, enabled: value } : item)); }
    catch (error) { toast.error(error instanceof Error ? error.message : "更新失败"); }
  }

  async function removeSelected() {
    if (!window.confirm(`确定删除选中的 ${selected.length} 个接口及其条件响应吗？`)) return;
    try { await api("/api/endpoints/bulk", { method: "POST", body: JSON.stringify({ ids: selected }) }); toast.success(`已删除 ${selected.length} 个接口`); await reload(); }
    catch (error) { toast.error(error instanceof Error ? error.message : "批量删除失败"); }
  }

  async function importFile(file?: File) {
    if (!file) return;
    if (file.size > 25 * 1024 * 1024) { toast.error("导入文件不能超过 25 MB"); return; }
    try { const result = await api<{ imported: number }>("/api/endpoints/import", { method: "POST", body: await file.text() }); toast.success(`已导入 ${result.imported} 个接口`); await reload(); }
    catch (error) { toast.error(error instanceof Error ? error.message : "导入失败"); }
  }

  const selectedCount = endpoints.filter((endpoint) => selected.includes(endpoint.id)).length;
  const allSelected = endpoints.length > 0 && selectedCount === endpoints.length;
  return <>
    <PageHeading title="API 管理" description="先建立唯一的请求方法和路径，再为这个接口添加不同条件和响应。" actions={<><Button variant="outline" render={<a href={appUrl("/api/endpoints/export")} />}><Download />导出</Button><Button variant="outline" onClick={() => document.getElementById("import-endpoints")?.click()}><FileUp />导入</Button><input id="import-endpoints" type="file" accept="application/json,.json" className="hidden" onChange={(event) => { void importFile(event.target.files?.[0]); event.target.value = ""; }} /><Button render={<Link to="/mocks/new" />}><Plus />新建 API</Button></>} />
    <Card><CardContent className="space-y-4 pt-6">
      <div className="flex flex-col gap-3 lg:flex-row"><div className="relative min-w-48 flex-1"><Search className="absolute top-2.5 left-3 size-4 text-muted-foreground" /><Input value={search} onChange={(event) => setSearch(event.target.value)} placeholder="搜索接口名称、路径或描述…" className="pl-9" /></div>
        <FilterSelect label="请求方法" value={method} onChange={setMethod} options={[["all", "全部方法"], ...["GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "ANY"].map((value) => [value, value])]} />
        <FilterSelect label="启用状态" value={enabled} onChange={setEnabled} options={[["all", "全部状态"], ["true", "已启用"], ["false", "已停用"]]} />
      </div>
      {selected.length > 0 && <div className="flex items-center gap-2"><span className="text-sm text-muted-foreground">已选 {selected.length} 个接口</span><Button variant="destructive" size="sm" onClick={() => void removeSelected()}><Trash2 />批量删除</Button></div>}
      <div className="overflow-x-auto rounded-md border"><Table><TableHeader><TableRow><TableHead className="w-10"><Checkbox aria-label="选择全部接口" checked={allSelected} indeterminate={!allSelected && selectedCount > 0} onCheckedChange={(checked) => setSelected(checked === true ? endpoints.map(({ id }) => id) : [])} /></TableHead><TableHead>接口</TableHead><TableHead>方法</TableHead><TableHead>条件响应</TableHead><TableHead>状态</TableHead><TableHead className="w-20" /></TableRow></TableHeader><TableBody>
        {loading ? <TableRow><TableCell colSpan={6} className="py-10 text-center text-muted-foreground">加载中…</TableCell></TableRow> : endpoints.length === 0 ? <TableRow><TableCell colSpan={6} className="py-12 text-center"><p className="font-medium">没有找到 API</p><p className="mt-1 text-sm text-muted-foreground">调整筛选条件或创建一个接口。</p></TableCell></TableRow> : endpoints.map((endpoint) => <TableRow key={endpoint.id}>
          <TableCell><Checkbox aria-label={`选择 ${endpoint.name}`} checked={selected.includes(endpoint.id)} onCheckedChange={(checked) => setSelected((items) => checked ? [...items, endpoint.id] : items.filter((id) => id !== endpoint.id))} /></TableCell>
          <TableCell><Link to={`/mocks/${endpoint.id}`} className="font-medium hover:underline">{endpoint.name}</Link><div className="mt-1 flex items-center gap-2"><code className="max-w-96 truncate text-xs text-muted-foreground">{endpoint.path}</code><span className="text-xs text-muted-foreground">{endpoint.description}</span></div></TableCell>
          <TableCell><MethodBadge method={endpoint.method} /></TableCell><TableCell><Badge variant="secondary">{endpoint.enabledVariantCount} / {endpoint.variantCount}</Badge><span className="ml-2 text-xs text-muted-foreground">已启用 / 总数</span></TableCell>
          <TableCell><Switch checked={endpoint.enabled} onCheckedChange={(value) => void toggle(endpoint, value)} aria-label={`${endpoint.enabled ? "停用" : "启用"} ${endpoint.name}`} /></TableCell>
          <TableCell><DropdownMenu><DropdownMenuTrigger render={<Button variant="ghost" size="icon-sm" aria-label={`${endpoint.name} 操作`} />}><Ellipsis /></DropdownMenuTrigger><DropdownMenuContent align="end"><DropdownMenuItem render={<Link to={`/mocks/${endpoint.id}`} />}>接口设置与条件响应</DropdownMenuItem><DropdownMenuItem onClick={() => void toggle(endpoint, !endpoint.enabled)}>{endpoint.enabled ? "停用接口" : "启用接口"}</DropdownMenuItem></DropdownMenuContent></DropdownMenu></TableCell>
        </TableRow>)}
      </TableBody></Table></div>
      <p className="text-xs text-muted-foreground">共 {endpoints.length} 个接口。相同方法和规范化路径无法重复创建。</p>
    </CardContent></Card>
  </>;
}

function FilterSelect({ label, value, onChange, options }: { label: string; value: string; onChange: (value: string) => void; options: string[][] }) {
  return <Select value={value} onValueChange={(next) => onChange(next ?? "all")}><SelectTrigger className="w-full sm:w-40" aria-label={label}><SelectValue /></SelectTrigger><SelectContent>{options.map(([key, text]) => <SelectItem key={key} value={key}>{text}</SelectItem>)}</SelectContent></Select>;
}
