import { ActionIcon, Button, Card, Table, Select, TextInput, Badge } from "@mantine/core";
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
            <Button variant="filled" color="red" onClick={() => setConfirming(true)} disabled={!result.total}>
              <Trash2 size={16} />
              {t("requests.clearLogs")}
            </Button>
          </>
        }
      />
      <Card withBorder>
        <div className="space-y-4">
          <div className="flex flex-col gap-3 sm:flex-row">
            <div className="relative min-w-48 flex-1">
              <TextInput
                leftSection={<Search size={16} />}
                placeholder={t("requests.searchRequest")}
                value={search}
                onChange={(event) => {
                  setSearch(event.target.value);
                  setPage(1);
                }}
              />
            </div>
            <Select
              allowDeselect={false}
              className="w-full sm:w-44 sm:shrink-0"
              value={method}
              onChange={(optionValue) => {
                if (optionValue) {
                  setMethod(optionValue);
                  setPage(1);
                }
              }}
              data={[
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
              allowDeselect={false}
              className="w-full sm:w-44 sm:shrink-0"
              value={status}
              onChange={(optionValue) => {
                if (optionValue) {
                  setStatus(optionValue);
                  setPage(1);
                }
              }}
              data={[
                { value: "all", label: t("common.allStatuses") },
                { value: "success", label: t("requests.success400") },
                { value: "error", label: t("requests.error400") },
              ]}
            />
          </div>
          <Table.ScrollContainer minWidth={720}>
            <Table highlightOnHover verticalSpacing="sm" miw={720}>
              <Table.Thead>
                <Table.Tr>
                  <Table.Th>{t("common.requestMethod")}</Table.Th>
                  <Table.Th>{t("common.requestPath")}</Table.Th>
                  <Table.Th>{t("common.matchedRule")}</Table.Th>
                  <Table.Th>{t("common.status")}</Table.Th>
                  <Table.Th>{t("common.duration")}</Table.Th>
                  <Table.Th>{t("requests.requestTime")}</Table.Th>
                  <Table.Th />
                </Table.Tr>
              </Table.Thead>
              <Table.Tbody>
                {loading ? (
                  <Table.Tr>
                    <Table.Td colSpan={7}>{t("common.loading")}</Table.Td>
                  </Table.Tr>
                ) : result.logs.length ? (
                  result.logs.map((log) => (
                    <Table.Tr key={log.id}>
                      <Table.Td>
                        <MethodBadge method={log.method} />
                      </Table.Td>
                      <Table.Td>{log.path}</Table.Td>
                      <Table.Td>{log.matchedRuleName ?? <span className="">{t("common.noMatch")}</span>}</Table.Td>
                      <Table.Td>
                        <Badge
                          variant={log.status >= 400 ? "filled" : "light"}
                          color={log.status >= 400 ? "red" : "teal"}
                        >
                          {log.status}
                        </Badge>
                      </Table.Td>
                      <Table.Td>{log.durationMs} ms</Table.Td>
                      <Table.Td>{new Date(log.createdAt).toLocaleString(dateLocale)}</Table.Td>
                      <Table.Td>
                        <ActionIcon
                          variant="subtle"
                          size="xs"
                          aria-label={t("requests.copyRequest")}
                          onClick={() => {
                            void navigator.clipboard.writeText(log.path);
                            toast.success(t("requests.requestPath"));
                          }}
                        >
                          <Copy size={16} />
                        </ActionIcon>
                      </Table.Td>
                    </Table.Tr>
                  ))
                ) : (
                  <Table.Tr>
                    <Table.Td colSpan={7}>
                      <p className="font-medium">{t("requests.noRequest")}</p>
                    </Table.Td>
                  </Table.Tr>
                )}
              </Table.Tbody>
            </Table>
          </Table.ScrollContainer>
          <div className="flex flex-wrap gap-2 items-center justify-between text-sm">
            <span>{t("requests.records", { count: result.total })}</span>
            <div className="flex items-center gap-2">
              <Button
                variant="outline"
                size="xs"
                disabled={page <= 1 || loading}
                onClick={() => setPage((value) => value - 1)}
              >
                {t("requests.previous")}
              </Button>
              <span>{t("requests.page", { page, total: Math.max(1, Math.ceil(result.total / 25)) })}</span>
              <Button
                variant="outline"
                size="xs"
                disabled={page >= Math.ceil(result.total / 25) || loading}
                onClick={() => setPage((value) => value + 1)}
              >
                {t("requests.next")}
              </Button>
            </div>
          </div>
        </div>
      </Card>
    </>
  );
}



