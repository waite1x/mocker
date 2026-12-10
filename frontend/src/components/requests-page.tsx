"use client";

import { useEffect, useState } from "react";
import { Copy, RefreshCw, Search, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { api } from "@/lib/client-api";
import type { RequestLog } from "@/lib/mock-types";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { PageHeading } from "@/components/page-heading";
import { MethodBadge } from "@/components/method-badge";

type Result = { logs: RequestLog[]; total: number; page: number; limit: number };

export function RequestsPage() {
  const [result, setResult] = useState<Result>({ logs: [], total: 0, page: 1, limit: 25 });
  const [search, setSearch] = useState(""); const [method, setMethod] = useState("all"); const [status, setStatus] = useState("all"); const [page, setPage] = useState(1); const [loading, setLoading] = useState(true);
  async function reload() {
    setLoading(true);
    const params = new URLSearchParams({ page: String(page), limit: "25" });
    if (search) params.set("search", search); if (method !== "all") params.set("method", method); if (status !== "all") params.set("status", status);
    try { setResult(await api<Result>(`/api/requests?${params}`)); }
    catch (error) { toast.error(error instanceof Error ? error.message : "加载请求记录失败"); }
    finally { setLoading(false); }
  }
  useEffect(() => {
    let active = true;
    const params = new URLSearchParams({ page: String(page), limit: "25" });
    if (search) params.set("search", search); if (method !== "all") params.set("method", method); if (status !== "all") params.set("status", status);
    api<Result>(`/api/requests?${params}`).then((data) => { if (active) setResult(data); })
      .catch((error) => { if (active) toast.error(error instanceof Error ? error.message : "加载请求记录失败"); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [search, method, status, page]);

  async function clear() {
    if (!window.confirm("清空全部请求记录吗？规则不会受到影响。")) return;
    try { await api("/api/requests", { method: "DELETE" }); toast.success("请求记录已清空"); setPage(1); await reload(); }
    catch (error) { toast.error(error instanceof Error ? error.message : "清空失败"); }
  }

  return <>
    <PageHeading title="请求记录" description="查看已匹配与未匹配的调用，以及每次响应的状态和耗时。" actions={<><Button variant="outline" onClick={() => void reload()}><RefreshCw />刷新</Button><Button variant="destructive" onClick={() => void clear()} disabled={!result.total}><Trash2 />清空记录</Button></>} />
    <Card><CardContent className="space-y-4 pt-6">
      <div className="flex flex-col gap-3 sm:flex-row"><div className="relative min-w-48 flex-1"><Search className="absolute top-2.5 left-3 size-4 text-muted-foreground" /><Input className="pl-9" placeholder="搜索请求路径或匹配规则" value={search} onChange={(event) => { setSearch(event.target.value); setPage(1); }} /></div><Select value={method} onValueChange={(value) => { setMethod(value ?? "all"); setPage(1); }}><SelectTrigger className="w-full sm:w-40" aria-label="按请求方法筛选"><SelectValue /></SelectTrigger><SelectContent><SelectItem value="all">全部方法</SelectItem>{["GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"].map((value) => <SelectItem key={value} value={value}>{value}</SelectItem>)}</SelectContent></Select><Select value={status} onValueChange={(value) => { setStatus(value ?? "all"); setPage(1); }}><SelectTrigger className="w-full sm:w-40" aria-label="按响应状态筛选"><SelectValue /></SelectTrigger><SelectContent><SelectItem value="all">全部状态</SelectItem><SelectItem value="success">成功（&lt; 400）</SelectItem><SelectItem value="error">错误（≥ 400）</SelectItem></SelectContent></Select></div>
      <div className="overflow-x-auto rounded-md border"><Table><TableHeader><TableRow><TableHead>方法</TableHead><TableHead>请求路径</TableHead><TableHead>匹配规则</TableHead><TableHead>状态</TableHead><TableHead>耗时</TableHead><TableHead>请求时间</TableHead><TableHead className="w-10" /></TableRow></TableHeader><TableBody>
        {loading ? <TableRow><TableCell colSpan={7} className="py-12 text-center text-muted-foreground">加载中…</TableCell></TableRow> : result.logs.length ? result.logs.map((log) => <TableRow key={log.id}><TableCell><MethodBadge method={log.method} /></TableCell><TableCell className="max-w-80 truncate font-mono text-xs">{log.path}</TableCell><TableCell className="max-w-48 truncate">{log.matchedRuleName ?? <span className="text-muted-foreground">未匹配</span>}</TableCell><TableCell><Badge variant={log.status >= 400 ? "destructive" : "secondary"}>{log.status}</Badge></TableCell><TableCell>{log.durationMs} ms</TableCell><TableCell className="whitespace-nowrap text-muted-foreground">{new Date(log.createdAt).toLocaleString("zh-CN")}</TableCell><TableCell><Button variant="ghost" size="icon-sm" aria-label="复制请求路径" onClick={() => { void navigator.clipboard.writeText(log.path); toast.success("请求路径已复制"); }}><Copy /></Button></TableCell></TableRow>) : <TableRow><TableCell colSpan={7} className="py-12 text-center"><p className="font-medium">没有请求记录</p><p className="mt-1 text-sm text-muted-foreground">尝试调整筛选条件，或通过 Mock 服务入口发送请求。</p></TableCell></TableRow>}
      </TableBody></Table></div>
      <div className="flex items-center justify-between text-sm text-muted-foreground"><span>共 {result.total} 条记录</span><div className="flex items-center gap-2"><Button variant="outline" size="sm" disabled={page <= 1 || loading} onClick={() => setPage((value) => value - 1)}>上一页</Button><span>第 {page} / {Math.max(1, Math.ceil(result.total / 25))} 页</span><Button variant="outline" size="sm" disabled={page >= Math.ceil(result.total / 25) || loading} onClick={() => setPage((value) => value + 1)}>下一页</Button></div></div>
    </CardContent></Card>
  </>;
}
