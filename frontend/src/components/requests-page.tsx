import { ActionIcon, Badge, Button, Card, Group, Loader, Select, Table, Tabs, Text, TextInput } from "@mantine/core";
import { toast } from "@/components/toast";

import { useEffect, useRef, useState } from "react";
import { useNavigate } from "react-router-dom";
import { Copy, RefreshCw, Search, Trash2 } from "lucide-react";
import { useMockProject } from "@/components/mock-project";
import type { MatchCondition, RequestLog, RequestLogDetail } from "@/lib/mock-types";
import { PageHeading } from "@/components/page-heading";
import { MethodBadge } from "@/components/method-badge";
import { usePreferences } from "@/lib/preferences";
import { SyntaxCode, type BodySyntax } from "@/components/syntax-code";
import { useFloatingTabs } from "@/components/floating-tabs";

import { ConfirmDialog } from "./managed-dialog";
type Result = { logs: RequestLog[]; total: number; page: number; limit: number };

export function RequestsPage() {
  const { t, dateLocale } = usePreferences();
  const { api } = useMockProject();
  const navigate = useNavigate();
  const [result, setResult] = useState<Result>({ logs: [], total: 0, page: 1, limit: 25 });
  const [search, setSearch] = useState("");
  const [method, setMethod] = useState("all");
  const [status, setStatus] = useState("all");
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [selectedLog, setSelectedLog] = useState<RequestLog | null>(null);
  const [selectedDetail, setSelectedDetail] = useState<RequestLogDetail | null>(null);
  const [detailLoading, setDetailLoading] = useState(false);
  const [detailTab, setDetailTab] = useState("request");
  const detailController = useRef<AbortController | null>(null);
  const floatingTabs = useFloatingTabs(detailTab);

  useEffect(() => () => detailController.current?.abort(), []);

  async function openDetails(log: RequestLog) {
    detailController.current?.abort();
    const controller = new AbortController();
    detailController.current = controller;
    setSelectedLog(log);
    setSelectedDetail(null);
    setDetailTab("request");
    setDetailLoading(true);
    try {
      const detail = await api<RequestLogDetail>(`/requests/${encodeURIComponent(log.id)}`, {
        signal: controller.signal,
      });
      if (!controller.signal.aborted) setSelectedDetail(detail);
    } catch (error) {
      if (!controller.signal.aborted) {
        toast.error(error instanceof Error ? error.message : t("requests.detailLoadFailed"));
      }
    } finally {
      if (!controller.signal.aborted) setDetailLoading(false);
    }
  }

  function closeDetails() {
    detailController.current?.abort();
    setSelectedLog(null);
    setSelectedDetail(null);
    setDetailLoading(false);
  }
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
      closeDetails();
      toast.success(t("requests.requestLogs"));
      setPage(1);
      await reload();
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("requests.failedClear"));
    }
  }

  return (
    <div className="flex h-full min-h-0 w-full flex-col">
      <ConfirmDialog
        open={confirming}
        onOpenChange={setConfirming}
        title={t("requests.clearLogs")}
        description={t("requests.clearAll")}
        confirmLabel={t("common.delete")}
        destructive
        onConfirm={() => void clear()}
      />
      <div className="shrink-0">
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
      </div>
      <div className="flex min-h-0 flex-1 flex-col gap-3">
        <Card withBorder className="flex min-h-0 flex-1 flex-col overflow-hidden">
          <div className="flex min-h-0 flex-1 flex-col gap-4">
            <div className="flex shrink-0 flex-col gap-3 sm:flex-row">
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
                withAlignedLabels
                checkIconPosition="right"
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
                withAlignedLabels
                checkIconPosition="right"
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
            <div className="min-h-0 flex-1 overflow-y-auto">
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
                        <Table.Tr
                          key={log.id}
                          tabIndex={0}
                          aria-selected={selectedLog?.id === log.id}
                          bg={selectedLog?.id === log.id ? "var(--mantine-primary-color-light)" : undefined}
                          className="cursor-pointer"
                          onClick={() => void openDetails(log)}
                          onKeyDown={(event) => {
                            if (event.key === "Enter" || event.key === " ") {
                              event.preventDefault();
                              void openDetails(log);
                            }
                          }}
                        >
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
                              onClick={(event) => {
                                event.stopPropagation();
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
            </div>
            <div className="flex shrink-0 flex-wrap items-center justify-between gap-2 text-sm">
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
      {selectedLog && (
        <Card withBorder id="request-log-details" className="flex min-h-0 flex-1 flex-col overflow-hidden">
          <Group justify="space-between" align="flex-start" mb="sm" className="shrink-0">
            <div className="min-w-0 space-y-1">
              <Group gap="xs">
                <MethodBadge method={selectedLog.method} />
                <Badge
                  variant={selectedLog.status >= 400 ? "filled" : "light"}
                  color={selectedLog.status >= 400 ? "red" : "teal"}
                >
                  {selectedLog.status}
                </Badge>
              </Group>
              <Text className="break-all" fw={500}>
                {selectedLog.path}
              </Text>
            </div>
            <ActionIcon variant="subtle" aria-label={t("common.close")} onClick={closeDetails}>
              <span aria-hidden="true">×</span>
            </ActionIcon>
          </Group>
          <Tabs
            variant="none"
            value={detailTab}
            onChange={(value) => value && setDetailTab(value)}
            className="flex min-h-0 flex-1 flex-col"
          >
            <Tabs.List ref={floatingTabs.listRef} className="floating-tabs-list shrink-0">
              <Tabs.Tab
                ref={floatingTabs.tabRef("request")}
                className="floating-tabs-tab"
                value="request"
              >
                {t("requests.detailRequest")}
              </Tabs.Tab>
              <Tabs.Tab
                ref={floatingTabs.tabRef("response")}
                className="floating-tabs-tab"
                value="response"
              >
                {t("requests.detailResponse")}
              </Tabs.Tab>
              <Tabs.Tab ref={floatingTabs.tabRef("match")} className="floating-tabs-tab" value="match">
                {t("requests.matchConditions")}
              </Tabs.Tab>
              {floatingTabs.indicator}
            </Tabs.List>
            {detailLoading ? (
              <div className="flex min-h-0 flex-1 items-center justify-center gap-2">
                <Loader size="sm" />
                <Text size="sm" c="dimmed">
                  {t("common.loading")}
                </Text>
              </div>
            ) : selectedDetail ? (
              <>
                <Tabs.Panel value="request" pt="md" className="min-h-0 flex-1 overflow-y-auto">
                  <div className="grid gap-4 md:grid-cols-2">
                    {!hasCapturedDetails(selectedDetail) && (
                      <Text size="sm" c="dimmed" className="md:col-span-2">
                        {t("requests.detailsUnavailable")}
                      </Text>
                    )}
                    <DetailValue label={t("common.requestMethod")} value={selectedDetail.method} />
                    <DetailValue label={t("common.requestPath")} value={selectedDetail.path} />
                    <DetailBlock
                      label={t("requests.requestHeaders")}
                      value={formatHeaders(selectedDetail.details.requestHeaders, t("requests.emptyDetails"))}
                    />
                    <DetailBlock
                      label={t("requests.requestBody")}
                      value={formatLoggedBody(
                        selectedDetail.details.requestBody,
                        selectedDetail.details.requestBodyBase64,
                        t("requests.binaryBody"),
                        t("requests.emptyDetails"),
                      )}
                      contentType={getHeaderValue(selectedDetail.details.requestHeaders, "content-type")}
                      syntax={selectedDetail.details.requestBodyBase64 ? "text" : undefined}
                      truncated={selectedDetail.details.requestBodyTruncated}
                      truncatedLabel={t("requests.bodyTruncated")}
                    />
                  </div>
                </Tabs.Panel>
                <Tabs.Panel value="response" pt="md" className="min-h-0 flex-1 overflow-y-auto">
                  <div className="grid gap-4 md:grid-cols-2">
                    {!hasCapturedDetails(selectedDetail) && (
                      <Text size="sm" c="dimmed" className="md:col-span-2">
                        {t("requests.detailsUnavailable")}
                      </Text>
                    )}
                    <DetailValue label={t("common.status")} value={String(selectedDetail.status)} />
                    <DetailValue label={t("common.duration")} value={`${selectedDetail.durationMs} ms`} />
                    <DetailBlock
                      label={t("requests.responseHeaders")}
                      value={formatHeaders(selectedDetail.details.responseHeaders, t("requests.emptyDetails"))}
                    />
                    <DetailBlock
                      label={t("requests.responseBody")}
                      value={formatLoggedBody(
                        selectedDetail.details.responseBody,
                        selectedDetail.details.responseBodyBase64,
                        t("requests.binaryBody"),
                        t("requests.emptyDetails"),
                      )}
                      contentType={getHeaderValue(selectedDetail.details.responseHeaders, "content-type")}
                      syntax={selectedDetail.details.responseBodyBase64 ? "text" : undefined}
                      truncated={selectedDetail.details.responseBodyTruncated}
                      truncatedLabel={t("requests.bodyTruncated")}
                    />
                  </div>
                </Tabs.Panel>
                <Tabs.Panel value="match" pt="md" className="min-h-0 flex-1 overflow-y-auto">
                  <div className="space-y-4">
                    {selectedDetail.matchedRuleId ? (
                      <>
                        <Group justify="space-between" align="flex-start">
                          <div>
                            <Text size="sm" c="dimmed">
                              {t("common.matchedRule")}
                            </Text>
                            <Text fw={500}>{selectedDetail.matchedRuleName ?? selectedDetail.matchedRuleId}</Text>
                          </div>
                          <Button
                            variant="outline"
                            size="xs"
                            onClick={() => {
                              const params = new URLSearchParams({ variantId: selectedDetail.matchedRuleId! });
                              if (selectedDetail.details.matchedEndpointId)
                                params.set("endpointId", selectedDetail.details.matchedEndpointId);
                              navigate(`/mocks?${params.toString()}`);
                            }}
                          >
                            {t("requests.locateMatchedResponse")}
                          </Button>
                        </Group>
                        <ConditionSummary
                          title={t("conditions.queryParameters")}
                          conditions={selectedDetail.details.matchConditions?.query ?? []}
                          t={t}
                        />
                        <ConditionSummary
                          title={t("conditions.requestHeaders")}
                          conditions={selectedDetail.details.matchConditions?.headers ?? []}
                          t={t}
                        />
                        <ConditionSummary
                          title={t("conditions.bodyConditions")}
                          conditions={selectedDetail.details.matchConditions?.body ?? []}
                          t={t}
                        />
                        {selectedDetail.details.matchConditions?.bodyFormat && (
                          <DetailValue
                            label={t("requests.bodyFormat")}
                            value={selectedDetail.details.matchConditions.bodyFormat.toUpperCase()}
                          />
                        )}
                      </>
                    ) : (
                      <Text c="dimmed">{t("requests.noMatchedRule")}</Text>
                    )}
                    {!hasCapturedDetails(selectedDetail) && (
                      <Text size="sm" c="dimmed">
                        {t("requests.detailsUnavailable")}
                      </Text>
                    )}
                  </div>
                </Tabs.Panel>
              </>
            ) : (
              <div className="min-h-0 flex-1 overflow-y-auto">
                <Text size="sm" c="dimmed" pt="md">
                  {t("requests.detailsUnavailable")}
                </Text>
              </div>
            )}
          </Tabs>
        </Card>
      )}
      </div>
    </div>
  );
}

function formatHeaders(headers: Record<string, string[]> | undefined, empty: string) {
  const lines = Object.entries(headers ?? {})
    .sort(([left], [right]) => left.localeCompare(right))
    .flatMap(([name, values]) => (values.length ? values.map((value) => `${name}: ${value}`) : [`${name}:`]))
    .join("\n");
  return lines || empty;
}

function getHeaderValue(headers: Record<string, string[]> | undefined, name: string) {
  const entry = Object.entries(headers ?? {}).find(([key]) => key.toLowerCase() === name.toLowerCase());
  return entry?.[1]?.[0] ?? "";
}

function formatLoggedBody(body: string | undefined, base64: string | undefined, binaryLabel: string, empty: string) {
  if (base64) return `${binaryLabel}\n${base64}`;
  if (!body) return empty;
  try {
    return JSON.stringify(JSON.parse(body), null, 2);
  } catch {
    return body;
  }
}

function hasCapturedDetails(detail: RequestLogDetail) {
  return Boolean(
    Object.keys(detail.details.requestHeaders ?? {}).length ||
      Object.keys(detail.details.responseHeaders ?? {}).length ||
      detail.details.requestBody ||
      detail.details.requestBodyBase64 ||
      detail.details.responseBody ||
      detail.details.responseBodyBase64,
  );
}

function DetailValue({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <Text size="sm" c="dimmed">
        {label}
      </Text>
      <Text className="break-all" fw={500}>
        {value}
      </Text>
    </div>
  );
}

function DetailBlock({
  label,
  value,
  contentType,
  syntax,
  truncated,
  truncatedLabel,
}: {
  label: string;
  value: string;
  contentType?: string;
  syntax?: BodySyntax;
  truncated?: boolean;
  truncatedLabel?: string;
}) {
  return (
    <div className="min-w-0">
      <Text size="sm" c="dimmed" mb={4}>
        {label}
      </Text>
      <SyntaxCode value={value} contentType={contentType} syntax={syntax} />
      {truncated && (
        <Text size="xs" c="dimmed" mt={4}>
          {truncatedLabel}
        </Text>
      )}
    </div>
  );
}

function ConditionSummary({
  title,
  conditions,
  t,
}: {
  title: string;
  conditions: MatchCondition[];
  t: ReturnType<typeof usePreferences>["t"];
}) {
  const operatorLabels = {
    not_equals: t("conditions.notEquals"),
    not_contains: t("conditions.notContains"),
    not_exists: t("conditions.notExists"),
    equals: t("conditions.equals"),
    contains: t("conditions.contains"),
    exists: t("conditions.exists"),
    regex: t("conditions.matchesRegex"),
  };
  return (
    <section>
      <Text size="sm" fw={600} mb={4}>
        {title}
      </Text>
      {conditions.length ? (
        <div className="space-y-2">
          {conditions.map((condition, index) => (
            <div
              key={`${condition.key}-${index}`}
              className="grid gap-1 rounded border border-gray-200 p-2 sm:grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)]"
            >
              <Text className="break-all" ff="monospace" size="sm">
                {condition.key}
              </Text>
              <Badge variant="light">{operatorLabels[condition.operator]}</Badge>
              <Text className="break-all" ff="monospace" size="sm">
                {condition.operator === "exists" ? "—" : condition.value || "—"}
              </Text>
            </div>
          ))}
        </div>
      ) : (
        <Text size="sm" c="dimmed">—</Text>
      )}
    </section>
  );
}
