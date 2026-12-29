import { useEditorSave } from "./use-save-cycle";
import { FileButton } from "@mantine/core";
import { ActionIcon, Button, Card, Group, Text, Select, TextInput, Badge, Switch, Textarea } from "@mantine/core";
import { toast } from "@/components/toast";

import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { useEffect, useState } from "react";
import { ArrowLeft, Plus, Save, Trash2, Upload } from "lucide-react";
import { useMockProject } from "@/components/mock-project";
import {
  CONTENT_TYPES,
  EMPTY_VARIANT,
  type MockEndpointDetail,
  type MockVariant,
  type ResponseType,
} from "@/lib/mock-types";
import { ConditionsEditor } from "@/components/conditions-editor";
import { PageHeading } from "@/components/page-heading";
import { usePreferences } from "@/lib/preferences";
import { SyntaxTextarea } from "@/components/syntax-code";

const responseTypes: ResponseType[] = ["json", "xml", "text", "file", "empty"];
type VariantForm = Omit<MockVariant, "id" | "endpointId" | "position" | "createdAt" | "updatedAt">;

export function VariantEditor({
  endpointId,
  variantId,
  folderId,
  embedded = false,
  onSaved,
  onCancel,
}: {
  endpointId: string;
  variantId?: string;
  folderId?: string;
  embedded?: boolean;
  onSaved?: (id: string) => void;
  onCancel?: () => void;
}) {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const returnQuery = searchParams.toString() ? `?${searchParams.toString()}` : "";
  const { t } = usePreferences();
  const { api } = useMockProject();
  const [endpoint, setEndpoint] = useState<MockEndpointDetail | null>(null);
  const [form, setForm] = useState<VariantForm>({
    ...EMPTY_VARIANT,
    name: t("variant.defaultName"),
    folderId: folderId ?? null,
  });
  const [responseFolders, setResponseFolders] = useState<Array<{ id: string; name: string }>>([]);
  const [headerRows, setHeaderRows] = useState<Array<[string, string]>>([]);
  const [fileName, setFileName] = useState("");
  const [loading, setLoading] = useState(true);
  const [loaded, setLoaded] = useState(false);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    let active = true;
    const load = async () => {
      try {
        const parent = await api<{ data: MockEndpointDetail }>(`/endpoints/${endpointId}`);
        if (active) setEndpoint(parent.data);
        const folders = await api<{
          data: Array<{ id: string; name: string; responseEndpointId: string | null }>;
        }>("/folders");
        if (active) setResponseFolders(folders.data.filter((folder) => folder.responseEndpointId === endpointId));
        if (variantId) {
          const result = await api<{ data: MockVariant }>(`/endpoints/${endpointId}/variants/${variantId}`);
          if (active) {
            setForm({ ...result.data, delayMs: result.data.delayMs ?? 0 });
            setHeaderRows(Object.entries(result.data.responseHeaders ?? {}));
            if (result.data.responseType === "file") {
              try {
                setFileName((JSON.parse(result.data.responseBody) as { name: string }).name);
              } catch {
                setFileName("");
              }
            }
          }
        }
        if (active) setLoaded(true);
      } catch (error) {
        if (active) toast.error(error instanceof Error ? error.message : t("variant.failedLoad"));
      } finally {
        if (active) setLoading(false);
      }
    };
    void load();
    return () => {
      active = false;
    };
  }, [endpointId, variantId]);

  function set<K extends keyof VariantForm>(key: K, value: VariantForm[K]) {
    setForm((current) => ({ ...current, [key]: value }));
  }

  const saveForm = useEditorSave(!loading && loaded, { form, headerRows }, save);

  async function save(automatic: boolean) {
    setSaving(true);
    try {
      const payload = {
        ...form,
        responseHeaders: Object.fromEntries(
          headerRows.filter(([key]) => key.trim()).map(([key, value]) => [key.trim(), value]),
        ),
      };
      const result = await api<{ data: MockVariant }>(
        variantId ? `/endpoints/${endpointId}/variants/${variantId}` : `/endpoints/${endpointId}/variants`,
        { method: variantId ? "PUT" : "POST", body: JSON.stringify(payload) },
      );
      if (!automatic) toast.success(variantId ? t("variant.updated") : t("variant.responseVariant"));
      if (onSaved) onSaved(result.data.id);
      else if (!automatic || !variantId) navigate(`/mocks/${endpointId}${returnQuery}`);
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("common.saveFailed"));
      throw error;
    } finally {
      setSaving(false);
    }
  }

  async function upload(file?: File) {
    if (!file) return;
    if (file.size > 5 * 1024 * 1024) {
      toast.error(t("variant.fileMust"));
      return;
    }
    const bytes = new Uint8Array(await file.arrayBuffer());
    let binary = "";
    for (let offset = 0; offset < bytes.length; offset += 0x8000)
      binary += String.fromCharCode(...bytes.subarray(offset, offset + 0x8000));
    set(
      "responseBody",
      JSON.stringify({ name: file.name, mimeType: file.type || "application/octet-stream", data: btoa(binary) }),
    );
    setFileName(file.name);
  }

  const selectedResponseFolderId =
    form.folderId && responseFolders.some((folder) => folder.id === form.folderId) ? form.folderId : "root";
  const selectedResponseType = responseTypes.includes(form.responseType) ? form.responseType : "json";

  if (loading) return <div className="py-12 text-center text-sm ">{t("variant.loadingResponse")}</div>;
  if (!endpoint)
    return (
      <div className="py-12 text-center">
        <p className="font-medium">{t("variant.parentApi")}</p>
        {embedded ? (
          <Button variant="outline" onClick={onCancel}>
            {t("common.backList")}
          </Button>
        ) : (
          <Button component={Link} to="/mocks" variant="outline">
            {t("common.backList")}
          </Button>
        )}
      </div>
    );

  return (
    <form {...saveForm} className="space-y-4">
      <PageHeading
        title={variantId ? t("variant.editResponse") : t("common.addResponse")}
        actions={
          embedded ? (
            <Button variant="outline" onClick={onCancel} leftSection={<ArrowLeft size={16} />}>
              {t("variant.backEndpoint")}
            </Button>
          ) : (
            <Button
              component={Link}
              to={`/mocks/${endpointId}${returnQuery}`}
              variant="outline"
              leftSection={<ArrowLeft size={16} />}
            >
              {t("variant.backEndpoint")}
            </Button>
          )
        }
      />
      <Card withBorder>
        <Group justify="space-between" mb="md">
          <Text fw={600}>{t("variant.endpoint")}</Text>
        </Group>
        <div className="flex flex-wrap items-center gap-3">
          <Badge variant="outline">{endpoint.method}</Badge>
          <code className="text-sm">{endpoint.path}</code>
          <span className="text-sm ">{endpoint.name}</span>
        </div>
      </Card>
      <Card withBorder>
        <Group justify="space-between" mb="md">
          <Text fw={600}>{t("variant.details")}</Text>
        </Group>
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label={t("variant.variantName")}>
            <TextInput
              className="w-full"
              value={form.name}
              onChange={(event) => set("name", event.target.value)}
              required
              maxLength={100}
            />
          </Field>
          {responseFolders.length > 0 && (
            <Field label={t("folders.title")}>
              <Select
                withAlignedLabels
                checkIconPosition="right"
                allowDeselect={false}
                className="w-full"
                value={selectedResponseFolderId}
                onChange={(optionValue) => {
                  void set("folderId", optionValue === "root" ? "" : (optionValue ?? ""));
                }}
                data={[
                  { value: "root", label: t("folders.root") },
                  ...responseFolders.map((folder) => ({ value: folder.id, label: folder.name })),
                ]}
              />
            </Field>
          )}
          <Field label={t("common.enabled")}>
            <div className="flex h-9 items-center gap-3">
              <Switch
                checked={form.enabled}
                onChange={({ currentTarget: { checked: value } }) => set("enabled", value)}
              />
              <span className="text-sm ">{t(form.enabled ? "common.includedMatching" : "common.disabled")}</span>
            </div>
          </Field>
        </div>
      </Card>

      <Card withBorder>
        <Group justify="space-between" mb="md">
          <Text fw={600}>{t("variant.requestParameter")}</Text>
        </Group>
        <div className="space-y-6">
          <ConditionsEditor
            title={t("variant.queryParameters")}
            value={form.query}
            onChange={(value) => set("query", value)}
            keyPlaceholder={t("variant.parameterName")}
          />
          <ConditionsEditor
            title={t("variant.requestHeaders")}
            value={form.headers}
            onChange={(value) => set("headers", value)}
            keyPlaceholder={t("variant.headerE")}
          />
          <div className="space-y-3">
            <div className="flex flex-wrap items-center gap-3">
              <div>
                <h3 className="text-sm font-medium">{t("variant.requestBody")}</h3>
              </div>
              <Select
                withAlignedLabels
                checkIconPosition="right"
                allowDeselect={false}
                className="w-28"
                value={form.bodyFormat}
                onChange={(optionValue) => {
                  if (optionValue === "json" || optionValue === "xml") set("bodyFormat", optionValue);
                }}
                data={[
                  { value: "json", label: "JSON" },
                  { value: "xml", label: "XML" },
                ]}
              />
            </div>

            <ConditionsEditor
              title={t("variant.bodyConditions")}
              value={form.body}
              onChange={(value) => set("body", value)}
              keyPlaceholder={form.bodyFormat === "json" ? "$.user.id" : "order.id"}
            />
          </div>
        </div>
      </Card>

      <Card withBorder>
        <Group justify="space-between" mb="md">
          <Text fw={600}>{t("variant.responseMatch")}</Text>
        </Group>
        <div className="space-y-4">
          <div className="grid gap-4 sm:grid-cols-4">
            <Field label={t("variant.httpStatus")}>
              <TextInput
                className="w-full"
                type="number"
                min={200}
                max={599}
                value={String(form.status)}
                onChange={(event) => set("status", Number(event.target.value))}
                required
              />
            </Field>
            <Field label={t("variant.responseType")}>
              <Select
                withAlignedLabels
                checkIconPosition="right"
                allowDeselect={false}
                className="w-full"
                value={selectedResponseType}
                onChange={(optionValue) => {
                  if (responseTypes.includes(optionValue as ResponseType))
                    set("responseType", optionValue as ResponseType);
                }}
                data={responseTypes.map((value) => ({ value, label: value.toUpperCase() }))}
              />
            </Field>
            <Field label={t("variant.delayMs")}>
              <TextInput
                className="w-full"
                type="number"
                min={0}
                max={60000}
                step={1}
                value={String(form.delayMs)}
                onChange={(event) => set("delayMs", Number(event.target.value))}
                required
              />
            </Field>
            <Field label={t("variant.automaticContent")}>
              <div className="flex h-9 items-center">
                <Badge variant="light">
                  {form.responseType === "file" && fileName
                    ? t("variant.fileMime")
                    : CONTENT_TYPES[form.responseType]}
                </Badge>
              </div>
            </Field>
          </div>
          {form.responseType === "file" ? (
            <div className="space-y-2">
              <label className="text-sm font-medium">{t("variant.responseFile")}</label>
              <div className="flex flex-wrap items-center gap-2">
                <FileButton
                  inputProps={{
                    onClick: (event) => {
                      event.currentTarget.value = "";
                    },
                  }}
                  onChange={(file) => void upload(file ?? undefined)}
                >
                  {(props) => (
                    <Button {...props} variant="outline" leftSection={<Upload size={16} />}>
                      {t("variant.chooseFile")}
                    </Button>
                  )}
                </FileButton>
                <Text size="sm">{fileName || t("variant.max5")}</Text>
              </div>
            </div>
          ) : form.responseType !== "empty" ? (
            <Field label={t("variant.responseBody")}>
              <Text size="xs" c="dimmed" mb="xs">{t("requests.requestPlaceholderHelp")}</Text>
              {form.responseType === "json" || form.responseType === "xml" ? (
                <SyntaxTextarea
                  syntax={form.responseType}
                  rows={12}
                  className="w-full min-h-72 resize-y"
                  resize="vertical"
                  value={form.responseBody}
                  onChange={(event) => set("responseBody", event.target.value)}
                  onFormat={(formatted) => set("responseBody", formatted)}
                  spellCheck={false}
                />
              ) : (
                <Textarea
                  rows={12}
                  className="w-full min-h-72 resize-y"
                  resize="vertical"
                  value={form.responseBody}
                  onChange={(event) => set("responseBody", event.target.value)}
                  spellCheck={false}
                />
              )}
            </Field>
          ) : (
            <p className="text-sm ">{t("variant.responseBodyEmpty")}</p>
          )}
          <div className="space-y-2">
            <div className="flex items-center justify-between">
              <div>
                <h3 className="text-sm font-medium">{t("variant.customResponse")}</h3>
              </div>
              <Button
                type="button"
                variant="outline"
                size="xs"
                onClick={() => setHeaderRows((rows) => [...rows, ["", ""]])}
              >
                <Plus size={16} />
                {t("variant.addHeader")}
              </Button>
            </div>
            {headerRows.map(([key, value], index) => (
              <div className="flex min-w-0 gap-2" key={index}>
                <TextInput
                  className="min-w-0 flex-1"
                  aria-label={t("variant.headerName")}
                  placeholder="Cache-Control"
                  value={key}
                  onChange={(event) =>
                    setHeaderRows((rows) =>
                      rows.map((row, i) => (i === index ? [event.target.value, row[1]] : row)),
                    )
                  }
                />
                <TextInput
                  className="min-w-0 flex-1"
                  aria-label={t("variant.headerValue")}
                  placeholder={t("variant.headerValue")}
                  value={value}
                  onChange={(event) =>
                    setHeaderRows((rows) =>
                      rows.map((row, i) => (i === index ? [row[0], event.target.value] : row)),
                    )
                  }
                />
                <ActionIcon
                  type="button"
                  variant="subtle"
                  size="sm"
                  aria-label={t("variant.removeHeader")}
                  onClick={() => setHeaderRows((rows) => rows.filter((_, i) => i !== index))}
                >
                  <Trash2 size={16} />
                </ActionIcon>
              </div>
            ))}
          </div>
        </div>
      </Card>
      <div className="flex justify-end gap-2">
        {embedded ? (
          <Button type="button" variant="outline" onClick={onCancel}>
            {t("variant.cancel")}
          </Button>
        ) : (
          <Button component={Link} to={`/mocks/${endpointId}${returnQuery}`} type="button" variant="outline">
            {t("variant.cancel")}
          </Button>
        )}
        <Button type="submit" disabled={saving} leftSection={<Save size={16} />}>
          {saving ? t("common.saving") : t("variant.saveResponse")}
        </Button>
      </div>
    </form>
  );
}

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <label className="block space-y-2.5">
      <span className="text-sm font-medium">{label}</span>
      {children}
    </label>
  );
}
