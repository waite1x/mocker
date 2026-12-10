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
import { usePreferences } from "@/lib/preferences";

type Result = { logs: RequestLog[]; total: number; page: number; limit: number };

export function RequestsPage() {
  const { t, dateLocale } = usePreferences();
  const [result, setResult] = useState<Result>({ logs: [], total: 0, page: 1, limit: 25 });
  const [search, setSearch] = useState(""); const [method, setMethod] = useState("all"); const [status, setStatus] = useState("all"); const [page, setPage] = useState(1); const [loading, setLoading] = useState(true);
  async function reload() {
    setLoading(true);
    const params = new URLSearchParams({ page: String(page), limit: "25" });
    if (search) params.set("search", search); if (method !== "all") params.set("method", method); if (status !== "all") params.set("status", status);
    try { setResult(await api<Result>(`/api/requests?${params}`)); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("requests.failedLoad")); }
    finally { setLoading(false); }
  }
  useEffect(() => {
    let active = true;
    const params = new URLSearchParams({ page: String(page), limit: "25" });
    if (search) params.set("search", search); if (method !== "all") params.set("method", method); if (status !== "all") params.set("status", status);
    api<Result>(`/api/requests?${params}`).then((data) => { if (active) setResult(data); })
      .catch((error) => { if (active) toast.error(error instanceof Error ? error.message : t("requests.failedLoad")); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [search, method, status, page]);

  async function clear() {
    if (!window.confirm(t("requests.clearAll"))) return;
    try { await api("/api/requests", { method: "DELETE" }); toast.success(t("requests.requestLogs")); setPage(1); await reload(); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("requests.failedClear")); }
  }

  return <>
    <PageHeading title={t("common.requestLogs")} description={t("requests.reviewMatched")} actions={<><Button variant="outline" onClick={() => void reload()}><RefreshCw />{t("requests.refresh")}</Button><Button variant="destructive" onClick={() => void clear()} disabled={!result.total}><Trash2 />{t("requests.clearLogs")}</Button></>} />
    <Card><CardContent className="space-y-4 pt-6">
      <div className="flex flex-col gap-3 sm:flex-row"><div className="relative min-w-48 flex-1"><Search className="absolute top-2.5 left-3 size-4 text-muted-foreground" /><Input className="pl-9" placeholder={t("requests.searchRequest")} value={search} onChange={(event) => { setSearch(event.target.value); setPage(1); }} /></div><Select value={method} onValueChange={(value) => { setMethod(value ?? "all"); setPage(1); }}><SelectTrigger className="w-full sm:w-40" aria-label={t("requests.filterRequest")}><SelectValue /></SelectTrigger><SelectContent><SelectItem value="all">{t("common.allMethods")}</SelectItem>{["GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"].map((value) => <SelectItem key={value} value={value}>{value}</SelectItem>)}</SelectContent></Select><Select value={status} onValueChange={(value) => { setStatus(value ?? "all"); setPage(1); }}><SelectTrigger className="w-full sm:w-40" aria-label={t("requests.filterResponse")}><SelectValue /></SelectTrigger><SelectContent><SelectItem value="all">{t("common.allStatuses")}</SelectItem><SelectItem value="success">{t("requests.success400")}</SelectItem><SelectItem value="error">{t("requests.error400")}</SelectItem></SelectContent></Select></div>
      <div className="overflow-x-auto rounded-md border"><Table><TableHeader><TableRow><TableHead>{t("common.requestMethod")}</TableHead><TableHead>{t("common.requestPath")}</TableHead><TableHead>{t("common.matchedRule")}</TableHead><TableHead>{t("common.status")}</TableHead><TableHead>{t("common.duration")}</TableHead><TableHead>{t("requests.requestTime")}</TableHead><TableHead className="w-10" /></TableRow></TableHeader><TableBody>
        {loading ? <TableRow><TableCell colSpan={7} className="py-12 text-center text-muted-foreground">{t("common.loading")}</TableCell></TableRow> : result.logs.length ? result.logs.map((log) => <TableRow key={log.id}><TableCell><MethodBadge method={log.method} /></TableCell><TableCell className="max-w-80 truncate font-mono text-xs">{log.path}</TableCell><TableCell className="max-w-48 truncate">{log.matchedRuleName ?? <span className="text-muted-foreground">{t("common.noMatch")}</span>}</TableCell><TableCell><Badge variant={log.status >= 400 ? "destructive" : "secondary"}>{log.status}</Badge></TableCell><TableCell>{log.durationMs} ms</TableCell><TableCell className="whitespace-nowrap text-muted-foreground">{new Date(log.createdAt).toLocaleString(dateLocale)}</TableCell><TableCell><Button variant="ghost" size="icon-sm" aria-label={t("requests.copyRequest")} onClick={() => { void navigator.clipboard.writeText(log.path); toast.success(t("requests.requestPath")); }}><Copy /></Button></TableCell></TableRow>) : <TableRow><TableCell colSpan={7} className="py-12 text-center"><p className="font-medium">{t("requests.noRequest")}</p><p className="mt-1 text-sm text-muted-foreground">{t("requests.adjustFilters")}</p></TableCell></TableRow>}
      </TableBody></Table></div>
      <div className="flex items-center justify-between text-sm text-muted-foreground"><span>{t("requests.records", { count: result.total })}</span><div className="flex items-center gap-2"><Button variant="outline" size="sm" disabled={page <= 1 || loading} onClick={() => setPage((value) => value - 1)}>{t("requests.previous")}</Button><span>{t("requests.page", { page, total: Math.max(1, Math.ceil(result.total / 25)) })}</span><Button variant="outline" size="sm" disabled={page >= Math.ceil(result.total / 25) || loading} onClick={() => setPage((value) => value + 1)}>{t("requests.next")}</Button></div></div>
    </CardContent></Card>
  </>;
}
