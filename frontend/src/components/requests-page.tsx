"use client";

import { useEffect, useState } from "react";
import { CopyRegular as Copy, ArrowClockwiseRegular as RefreshCw, SearchRegular as Search, DeleteRegular as Trash2 } from "@fluentui/react-icons";
import { Toast, ToastTitle, useToastController, type ToastIntent } from "@fluentui/react-components";
import { api } from "@/lib/client-api";
import type { RequestLog } from "@/lib/mock-types";
import { Button } from "@fluentui/react-components";
import { Badge } from "@fluentui/react-components";
import { Card } from "@fluentui/react-components";
import { Input } from "@fluentui/react-components";
import { Table, TableBody, TableCell, TableHeaderCell as TableHead, TableHeader, TableRow } from "@fluentui/react-components";
import { Dropdown, Option } from "@fluentui/react-components";
import { PageHeading } from "@/components/page-heading";
import { MethodBadge } from "@/components/method-badge";
import { usePreferences } from "@/lib/preferences";

type Result = { logs: RequestLog[]; total: number; page: number; limit: number };

export function RequestsPage() {
  const { dispatchToast } = useToastController("app");
  const toast = { success: (message: string) => dispatchToast(<Toast><ToastTitle>{message}</ToastTitle></Toast>, { intent: "success", timeout: 5000 }), error: (message: string) => dispatchToast(<Toast><ToastTitle>{message}</ToastTitle></Toast>, { intent: "error", timeout: 5000 }) };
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
    <PageHeading title={t("common.requestLogs")} actions={<><Button appearance="outline" onClick={() => void reload()}><RefreshCw />{t("requests.refresh")}</Button><Button appearance="primary" onClick={() => void clear()} disabled={!result.total}><Trash2 />{t("requests.clearLogs")}</Button></>} />
    <Card><div className="space-y-4 pt-6">
      <div className="flex flex-col gap-3 sm:flex-row"><div className="relative min-w-48 flex-1"><Search className="absolute top-2.5 left-3 size-4 " /><Input className="w-full pl-9" placeholder={t("requests.searchRequest")} value={search} onChange={(event) => { setSearch(event.target.value); setPage(1); }} /></div><Dropdown className="w-full sm:w-44 sm:shrink-0" selectedOptions={[method]} value={method === "all" ? t("common.allMethods") : method} onOptionSelect={(_, data) => { if (data.optionValue) { setMethod(data.optionValue); setPage(1); } }} listbox={{ style: { maxHeight: "min(20rem, 40vh)", overflowY: "auto" } }}><Option value="all" text={t("common.allMethods")}>{t("common.allMethods")}</Option>{["GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"].map((value) => <Option key={value} value={value} text={value}>{value}</Option>)}</Dropdown><Dropdown className="w-full sm:w-44 sm:shrink-0" selectedOptions={[status]} value={status === "all" ? t("common.allStatuses") : status === "success" ? t("requests.success400") : t("requests.error400")} onOptionSelect={(_, data) => { if (data.optionValue) { setStatus(data.optionValue); setPage(1); } }} listbox={{ style: { maxHeight: "min(20rem, 40vh)", overflowY: "auto" } }}><Option value="all" text={t("common.allStatuses")}>{t("common.allStatuses")}</Option><Option value="success" text={t("requests.success400")}>{t("requests.success400")}</Option><Option value="error" text={t("requests.error400")}>{t("requests.error400")}</Option></Dropdown></div>
      <Card className="overflow-x-auto"><Table><TableHeader><TableRow><TableHead>{t("common.requestMethod")}</TableHead><TableHead>{t("common.requestPath")}</TableHead><TableHead>{t("common.matchedRule")}</TableHead><TableHead>{t("common.status")}</TableHead><TableHead>{t("common.duration")}</TableHead><TableHead>{t("requests.requestTime")}</TableHead><TableHead /></TableRow></TableHeader><TableBody>
        {loading ? <TableRow><TableCell colSpan={7}>{t("common.loading")}</TableCell></TableRow> : result.logs.length ? result.logs.map((log) => <TableRow key={log.id}><TableCell><MethodBadge method={log.method} /></TableCell><TableCell>{log.path}</TableCell><TableCell>{log.matchedRuleName ?? <span className="">{t("common.noMatch")}</span>}</TableCell><TableCell><Badge appearance={log.status >= 400 ? "filled" : "tint"} color={log.status >= 400 ? "danger" : "informative"}>{log.status}</Badge></TableCell><TableCell>{log.durationMs} ms</TableCell><TableCell>{new Date(log.createdAt).toLocaleString(dateLocale)}</TableCell><TableCell><Button appearance="subtle" size="small" aria-label={t("requests.copyRequest")} onClick={() => { void navigator.clipboard.writeText(log.path); toast.success(t("requests.requestPath")); }}><Copy /></Button></TableCell></TableRow>) : <TableRow><TableCell colSpan={7}><p className="font-medium">{t("requests.noRequest")}</p></TableCell></TableRow>}
      </TableBody></Table></Card>
      <div className="flex items-center justify-between text-sm "><span>{t("requests.records", { count: result.total })}</span><div className="flex items-center gap-2"><Button appearance="outline" size="small" disabled={page <= 1 || loading} onClick={() => setPage((value) => value - 1)}>{t("requests.previous")}</Button><span>{t("requests.page", { page, total: Math.max(1, Math.ceil(result.total / 25)) })}</span><Button appearance="outline" size="small" disabled={page >= Math.ceil(result.total / 25) || loading} onClick={() => setPage((value) => value + 1)}>{t("requests.next")}</Button></div></div>
    </div></Card>
  </>;
}



