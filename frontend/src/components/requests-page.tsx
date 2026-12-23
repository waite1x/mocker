import { ActionIcon, Block } from "@lobehub/ui";
import { Button, Tag as Badge } from "@lobehub/ui";
import { SingleSelect as Select } from "@/components/single-select";
import { Input as TextInput } from "@lobehub/ui";
import {
  TableRoot,
  TableContainer,
  TableScroll,
  TableElement,
  TableHeader,
  TableRow,
  TableHeaderCell,
  TableBody,
  TableCell,
} from "@lobehub/ui";
import { toast } from "@/components/toast";

import { useEffect, useState } from "react";
import { Copy, RefreshCw, Search, Trash2 } from "lucide-react";
import { useMockProject } from "@/components/mock-project";
import type { RequestLog } from "@/lib/mock-types";
import { PageHeading } from "@/components/page-heading";
import { MethodBadge } from "@/components/method-badge";
import { usePreferences } from "@/lib/preferences";

import { ConfirmDialog } from "./managed-dialog";
type Result = { logs: RequestLog[]; total: number; page: number; limit: number };

export function RequestsPage() {
  const { t, dateLocale } = usePreferences();
  const { api } = useMockProject();
  const [result, setResult] = useState<Result>({ logs: [], total: 0, page: 1, limit: 25 });
  const [search, setSearch] = useState("");
  const [method, setMethod] = useState("all");
  const [status, setStatus] = useState("all");
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  async function reload() {
    setLoading(true);
    const params = new URLSearchParams({ page: String(page), limit: "25" });
    if (search) params.set("search", search);
    if (method !== "all") params.set("method", method);
    if (status !== "all") params.set("status", status);
    try {
      setResult(await api<Result>(`/requests?${params}`));
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("requests.failedLoad"));
    } finally {
      setLoading(false);
    }
  }
  useEffect(() => {
    let active = true;
    const params = new URLSearchParams({ page: String(page), limit: "25" });
    if (search) params.set("search", search);
    if (method !== "all") params.set("method", method);
    if (status !== "all") params.set("status", status);
    api<Result>(`/requests?${params}`)
      .then((data) => {
        if (active) setResult(data);
      })
      .catch((error) => {
        if (active) toast.error(error instanceof Error ? error.message : t("requests.failedLoad"));
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [search, method, status, page]);

  const [confirming, setConfirming] = useState(false);
  async function clear() {
    setConfirming(false);
    try {
      await api("/requests", { method: "DELETE" });
      toast.success(t("requests.requestLogs"));
      setPage(1);
      await reload();
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("requests.failedClear"));
    }
  }

  return (
    <>
      <ConfirmDialog
        open={confirming}
        onOpenChange={setConfirming}
        title={t("requests.clearLogs")}
        description={t("requests.clearAll")}
        confirmLabel={t("common.delete")}
        destructive
        onConfirm={() => void clear()}
      />
      <PageHeading
        title={t("common.requestLogs")}
        actions={
          <>
            <Button variant="outline" onClick={() => void reload()}>
              <RefreshCw size={16} />
              {t("requests.refresh")}
            </Button>
            <Button variant="primary" danger onClick={() => setConfirming(true)} disabled={!result.total}>
              <Trash2 size={16} />
              {t("requests.clearLogs")}
            </Button>
          </>
        }
      />
      <Block padding={16} variant="outlined">
        <div className="space-y-4">
          <div className="flex flex-col gap-3 sm:flex-row">
            <div className="relative min-w-48 flex-1">
              <TextInput
                prefix={<Search size={16} />}
                placeholder={t("requests.searchRequest")}
                value={search}
                onChange={(event) => {
                  setSearch(event.target.value);
                  setPage(1);
                }}
              />
            </div>
            <Select
              className="w-full sm:w-44 sm:shrink-0"
              value={method}
              onChange={(optionValue) => {
                if (optionValue) {
                  setMethod(optionValue);
                  setPage(1);
                }
              }}
              options={[
                { value: "all", label: t("common.allMethods") },
                "GET",
                "POST",
                "PUT",
                "PATCH",
                "DELETE",
                "HEAD",
                "OPTIONS",
              ]}
            />
            <Select
              className="w-full sm:w-44 sm:shrink-0"
              value={status}
              onChange={(optionValue) => {
                if (optionValue) {
                  setStatus(optionValue);
                  setPage(1);
                }
              }}
              options={[
                { value: "all", label: t("common.allStatuses") },
                { value: "success", label: t("requests.success400") },
                { value: "error", label: t("requests.error400") },
              ]}
            />
          </div>
          <TableRoot hoverable>
            <TableContainer>
              <TableScroll className="overflow-x-auto">
                <TableElement style={{ minWidth: 720 }}>
                  <TableHeader>
                    <TableRow>
                      <TableHeaderCell>{t("common.requestMethod")}</TableHeaderCell>
                      <TableHeaderCell>{t("common.requestPath")}</TableHeaderCell>
                      <TableHeaderCell>{t("common.matchedRule")}</TableHeaderCell>
                      <TableHeaderCell>{t("common.status")}</TableHeaderCell>
                      <TableHeaderCell>{t("common.duration")}</TableHeaderCell>
                      <TableHeaderCell>{t("requests.requestTime")}</TableHeaderCell>
                      <TableHeaderCell />
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {loading ? (
                      <TableRow>
                        <TableCell colSpan={7}>{t("common.loading")}</TableCell>
                      </TableRow>
                    ) : result.logs.length ? (
                      result.logs.map((log) => (
                        <TableRow key={log.id}>
                          <TableCell>
                            <MethodBadge method={log.method} />
                          </TableCell>
                          <TableCell>{log.path}</TableCell>
                          <TableCell>
                            {log.matchedRuleName ?? <span className="">{t("common.noMatch")}</span>}
                          </TableCell>
                          <TableCell>
                            <Badge>{log.status}</Badge>
                          </TableCell>
                          <TableCell>{log.durationMs} ms</TableCell>
                          <TableCell>{new Date(log.createdAt).toLocaleString(dateLocale)}</TableCell>
                          <TableCell>
                            <ActionIcon
                              size="small"
                              aria-label={t("requests.copyRequest")}
                              onClick={() => {
                                void navigator.clipboard.writeText(log.path);
                                toast.success(t("requests.requestPath"));
                              }}
                              icon={<Copy size={16} />}
                            />
                          </TableCell>
                        </TableRow>
                      ))
                    ) : (
                      <TableRow>
                        <TableCell colSpan={7}>
                          <p className="font-medium">{t("requests.noRequest")}</p>
                        </TableCell>
                      </TableRow>
                    )}
                  </TableBody>
                </TableElement>
              </TableScroll>
            </TableContainer>
          </TableRoot>
          <div className="flex flex-wrap gap-2 items-center justify-between text-sm">
            <span>{t("requests.records", { count: result.total })}</span>
            <div className="flex items-center gap-2">
              <Button
                variant="outline"
                size="small"
                disabled={page <= 1 || loading}
                onClick={() => setPage((value) => value - 1)}
              >
                {t("requests.previous")}
              </Button>
              <span>{t("requests.page", { page, total: Math.max(1, Math.ceil(result.total / 25)) })}</span>
              <Button
                variant="outline"
                size="small"
                disabled={page >= Math.ceil(result.total / 25) || loading}
                onClick={() => setPage((value) => value + 1)}
              >
                {t("requests.next")}
              </Button>
            </div>
          </div>
        </div>
      </Block>
    </>
  );
}
