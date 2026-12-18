import { ActionIcon, Button, Card, Group, Text, Table, Select, TextInput, Badge, Switch } from "@mantine/core";
import { toast } from "@/components/toast";

import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { useEffect, useState } from "react";
import { ArrowDown, ArrowLeft, ArrowUp, Plus, Save, Trash2 } from "lucide-react";
import { useMockProject } from "@/components/mock-project";
import {
  EMPTY_ENDPOINT,
  type HttpMethod,
  type MockEndpointDetail,
  type MockFolder,
  type MockVariantSummary,
} from "@/lib/mock-types";
import { PageHeading } from "@/components/page-heading";
import { usePreferences } from "@/lib/preferences";
import { ConfirmDialog } from "@/components/managed-dialog";
import type { TFunction } from "i18next";

const methods: HttpMethod[] = ["GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "ANY"];

export function EndpointEditor({
  id,
  embedded = false,
  folderId,
  onSaved,
  treeEnabled,
  onDeleted,
}: {
  id?: string;
  embedded?: boolean;
  folderId?: string;
  onSaved?: (id: string) => void;
  treeEnabled?: boolean;
  onDeleted?: () => void;
}) {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const returnQuery = searchParams.toString() ? `?${searchParams.toString()}` : "";
  const { t } = usePreferences();
  const { api } = useMockProject();
  const [form, setForm] = useState({
    ...EMPTY_ENDPOINT,
    folderId: folderId ?? searchParams.get("folderId") ?? "root",
  });
  const [detail, setDetail] = useState<MockEndpointDetail | null>(null);
  const [folders, setFolders] = useState<MockFolder[]>([]);
  const [loading, setLoading] = useState(Boolean(id));
  const [saving, setSaving] = useState(false);
  const [pendingConfirm, setPendingConfirm] = useState<{ description: string; onConfirm: () => void } | null>(
    null,
  );

  useEffect(() => {
    if (treeEnabled !== undefined) setForm((current) => ({ ...current, enabled: treeEnabled }));
  }, [treeEnabled]);

  async function reload() {
    if (!id) return;
    try {
      const { data } = await api<{ data: MockEndpointDetail }>(`/endpoints/${id}`);
      setDetail(data);
      setForm({
        name: data.name,
        description: data.description,
        enabled: data.enabled,
        method: data.method,
        path: data.path,
        folderId: data.folderId ?? "root",
      });
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("common.failedLoad"));
    }
  }
  useEffect(() => {
    let active = true;
    api<{ data: MockFolder[] }>("/folders")
      .then(({ data }) => {
        if (active) setFolders(data.filter((folder) => !folder.responseEndpointId));
      })
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, []);
  useEffect(() => {
    if (!id) return;
    let active = true;
    api<{ data: MockEndpointDetail }>(`/endpoints/${id}`)
      .then(({ data }) => {
        if (active) {
          setDetail(data);
          setForm({
            name: data.name,
            description: data.description,
            enabled: data.enabled,
            method: data.method,
            path: data.path,
            folderId: data.folderId ?? "root",
          });
        }
      })
      .catch((error) => {
        if (active) toast.error(error instanceof Error ? error.message : t("common.failedLoad"));
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [id]);

  async function save(event: React.FormEvent) {
    event.preventDefault();
    setSaving(true);
    try {
      const response = await api<{ data: { id: string } }>(id ? `/endpoints/${id}` : "/endpoints", {
        method: id ? "PUT" : "POST",
        body: JSON.stringify(form),
      });
      toast.success(id ? t("endpoint.endpointUpdated") : t("endpoint.endpointCreated"));
      if (!id) {
        if (onSaved) onSaved(response.data.id);
        else navigate(`/mocks/${response.data.id}${returnQuery}`);
      } else {
        await reload();
        onSaved?.(id);
      }
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("common.saveFailed"));
    } finally {
      setSaving(false);
    }
  }

  async function toggleEndpoint(enabled: boolean) {
    if (!id) {
      setForm((current) => ({ ...current, enabled }));
      return;
    }
    try {
      await api(`/endpoints/${id}/toggle`, { method: "PATCH", body: JSON.stringify({ enabled }) });
      setForm((current) => ({ ...current, enabled }));
      if (detail) setDetail({ ...detail, enabled });
      onSaved?.(id);
      toast.success(enabled ? t("endpoint.endpointEnabled") : t("endpoint.endpointDisabled"));
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("common.updateFailed"));
    }
  }

  async function performDeleteEndpoint() {
    if (!id) return;
    try {
      await api(`/endpoints/${id}`, { method: "DELETE" });
      toast.success(t("endpoint.endpointDeleted"));
      if (onDeleted) onDeleted();
      else navigate(`/mocks${returnQuery}`);
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("endpoint.deleteFailed"));
    }
  }

  function deleteEndpoint() {
    setPendingConfirm({
      description: t("endpoint.deletingEndpoint"),
      onConfirm: () => void performDeleteEndpoint(),
    });
  }

  async function toggleVariant(variant: MockVariantSummary, enabled: boolean) {
    try {
      await api(`/endpoints/${id}/variants/${variant.id}/toggle`, {
        method: "PATCH",
        body: JSON.stringify({ enabled }),
      });
      await reload();
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("endpoint.failedUpdate"));
    }
  }

  async function performRemoveVariant(variant: MockVariantSummary) {
    try {
      await api(`/endpoints/${id}/variants/${variant.id}`, { method: "DELETE" });
      toast.success(t("endpoint.responseVariant"));
      await reload();
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("endpoint.deleteFailed"));
    }
  }

  function removeVariant(variant: MockVariantSummary) {
    setPendingConfirm({
      description: t("endpoint.deleteResponse", { name: variant.name }),
      onConfirm: () => void performRemoveVariant(variant),
    });
  }

  async function moveVariant(index: number, offset: number) {
    if (!detail) return;
    const variants = [...detail.variants];
    const target = index + offset;
    if (target < 0 || target >= variants.length) return;
    [variants[index], variants[target]] = [variants[target], variants[index]];
    try {
      await api(`/endpoints/${id}/variants/reorder`, {
        method: "POST",
        body: JSON.stringify({ ids: variants.map((variant) => variant.id) }),
      });
      await reload();
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t("endpoint.failedReorder"));
    }
  }

  const selectedMethod = methods.includes(form.method) ? form.method : "ANY";
  const selectedFolderId =
    form.folderId === "root" || folders.some((folder) => folder.id === form.folderId) ? form.folderId : "root";

  if (loading) return <div className="py-12 text-center text-sm ">{t("endpoint.loadingEndpoint")}</div>;
  return (
    <div className="space-y-6">
      <PageHeading
        title={id ? t("endpoint.endpointSettings") : t("common.newApi")}
        actions={
          !embedded && (
            <Button
              component={Link}
              to={`/mocks${returnQuery}`}
              variant="outline"
              leftSection={<ArrowLeft size={16} />}
            >
              {t("common.backList")}
            </Button>
          )
        }
      />
      <form onSubmit={save}>
        <Card withBorder>
          <Group justify="space-between" mb="md">
            <Text fw={600}>{t("endpoint.level1")}</Text>
          </Group>
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label={t("endpoint.endpointName")}>
              <TextInput
                className="w-full"
                value={form.name}
                onChange={(event) => setForm((current) => ({ ...current, name: event.target.value }))}
                required
                maxLength={100}
              />
            </Field>
            <Field label={t("endpoint.endpointStatus")}>
              <div className="flex h-9 items-center gap-3">
                <Switch
                  checked={form.enabled}
                  onChange={({ currentTarget: { checked: value } }) => void toggleEndpoint(value)}
                />
                <span className="text-sm ">{t(form.enabled ? "common.enabled" : "common.disabled")}</span>
              </div>
            </Field>
            <Field label={t("common.method")}>
              <Select
                allowDeselect={false}
                className="w-full"
                value={selectedMethod}
                onChange={(optionValue) => {
                  if (optionValue) setForm((current) => ({ ...current, method: optionValue as HttpMethod }));
                }}
                data={methods}
              />
            </Field>
            <Field label={t("common.requestPath")} hint={t("endpoint.supportsId")}>
              <TextInput
                className="w-full"
                value={form.path}
                onChange={(event) => setForm((current) => ({ ...current, path: event.target.value }))}
                placeholder="/api/users/:id"
                required
              />
            </Field>
            <Field label={t("folders.title")}>
              <Select
                allowDeselect={false}
                className="w-full"
                value={selectedFolderId}
                onChange={(optionValue) => {
                  if (optionValue) setForm((current) => ({ ...current, folderId: optionValue ?? "root" }));
                }}
                data={[
                  { value: "root", label: t("folders.root") },
                  ...folders.map((folder) => ({ value: folder.id, label: folderPath(folder, folders) })),
                ]}
              />
            </Field>
            <div className="sm:col-span-2">
              <Field label={t("endpoint.optionalDescription")}>
                <TextInput
                  className="w-full"
                  value={form.description}
                  onChange={(event) => setForm((current) => ({ ...current, description: event.target.value }))}
                  maxLength={500}
                  placeholder={t("endpoint.purpose")}
                />
              </Field>
            </div>
            <div className="flex justify-between gap-2 sm:col-span-2">
              <div>
                {id && (
                  <Button type="button" color="red" variant="light" onClick={() => void deleteEndpoint()}>
                    <Trash2 size={16} />
                    {t("endpoint.deleteEndpoint")}
                  </Button>
                )}
              </div>
              <Button type="submit" disabled={saving} leftSection={<Save size={16} />}>
                {saving ? t("common.saving") : t("endpoint.saveEndpoint")}
              </Button>
            </div>
          </div>
        </Card>
      </form>

      {id && detail && !embedded && (
        <Card withBorder>
          <Group justify="space-between" mb="md">
            <div>
              <Text fw={600}>{t("endpoint.level2")}</Text>
            </div>
            <Button
              component={Link}
              to={`/mocks/${id}/variants/new${returnQuery}`}
              leftSection={<Plus size={16} />}
            >
              {t("common.addResponse")}
            </Button>
          </Group>
          <div>
            {!detail.variants.length ? (
              <Card withBorder>
                <div className="space-y-2 p-8 text-center">
                  <p className="font-medium">{t("endpoint.endpointHas")}</p>
                  <p className="mt-1 text-sm">{t("endpoint.addResponse")}</p>
                  <Button
                    component={Link}
                    to={`/mocks/${id}/variants/new${returnQuery}`}
                    leftSection={<Plus size={16} />}
                  >
                    {t("endpoint.addFirst")}
                  </Button>
                </div>
              </Card>
            ) : (
              <Table.ScrollContainer minWidth={720}>
                <Table highlightOnHover verticalSpacing="sm" miw={720}>
                  <Table.Thead>
                    <Table.Tr>
                      <Table.Th>{t("endpoint.order")}</Table.Th>
                      <Table.Th>{t("common.responseVariants")}</Table.Th>
                      <Table.Th>{t("endpoint.matchConditions")}</Table.Th>
                      <Table.Th>{t("endpoint.response")}</Table.Th>
                      <Table.Th>{t("common.status")}</Table.Th>
                      <Table.Th />
                    </Table.Tr>
                  </Table.Thead>
                  <Table.Tbody>
                    {detail.variants.map((variant, index) => (
                      <Table.Tr key={variant.id}>
                        <Table.Td>
                          <div className="flex items-center gap-2">
                            <ActionIcon
                              type="button"
                              variant="subtle"
                              size="xs"
                              aria-label={t("endpoint.moveUp")}
                              disabled={index === 0}
                              onClick={() => void moveVariant(index, -1)}
                            >
                              <ArrowUp size={16} />
                            </ActionIcon>
                            <ActionIcon
                              type="button"
                              variant="subtle"
                              size="xs"
                              aria-label={t("endpoint.moveDown")}
                              disabled={index === detail.variants.length - 1}
                              onClick={() => void moveVariant(index, 1)}
                            >
                              <ArrowDown size={16} />
                            </ActionIcon>
                          </div>
                        </Table.Td>
                        <Table.Td>
                          <Link
                            to={`/mocks/${id}/variants/${variant.id}${returnQuery}`}
                            className="font-medium underline"
                          >
                            {variant.name}
                          </Link>
                          {index === 0 && variant.enabled && (
                            <Badge variant="light">{t("endpoint.priority")}</Badge>
                          )}
                        </Table.Td>
                        <Table.Td>{summarizeConditions(variant, t)}</Table.Td>
                        <Table.Td>
                          <Badge variant="outline">{variant.responseType.toUpperCase()}</Badge>
                          <span className="ml-2 text-xs ">{variant.status}</span>
                        </Table.Td>
                        <Table.Td>
                          <Switch
                            checked={variant.enabled}
                            onChange={({ currentTarget: { checked: value } }) =>
                              void toggleVariant(variant, value)
                            }
                            aria-label={`${t(variant.enabled ? "common.disable" : "common.enable")} ${variant.name}`}
                          />
                        </Table.Td>
                        <Table.Td>
                          <div className="flex items-center justify-end gap-2">
                            <Button
                              component={Link}
                              to={`/mocks/${id}/variants/${variant.id}${returnQuery}`}
                              type="button"
                              variant="outline"
                              size="xs"
                            >
                              {t("endpoint.edit")}
                            </Button>
                            <ActionIcon
                              type="button"
                              variant="subtle"
                              size="xs"
                              aria-label={t("endpoint.deleteVariant")}
                              onClick={() => void removeVariant(variant)}
                            >
                              <Trash2 size={16} />
                            </ActionIcon>
                          </div>
                        </Table.Td>
                      </Table.Tr>
                    ))}
                  </Table.Tbody>
                </Table>
              </Table.ScrollContainer>
            )}
          </div>
        </Card>
      )}
      <ConfirmDialog
        open={Boolean(pendingConfirm)}
        onOpenChange={(open) => {
          if (!open) setPendingConfirm(null);
        }}
        title={t("common.confirm")}
        description={pendingConfirm?.description ?? ""}
        confirmLabel={t("common.delete")}
        destructive
        onConfirm={() => {
          const action = pendingConfirm?.onConfirm;
          setPendingConfirm(null);
          action?.();
        }}
      />
    </div>
  );
}

function Field({ label, hint, children }: { label: string; hint?: string; children: React.ReactNode }) {
  return (
    <label className="block space-y-2.5">
      <span className="text-sm font-medium">{label}</span>
      {children}
      {hint && <span className="block text-xs ">{hint}</span>}
    </label>
  );
}

function summarizeConditions(variant: MockVariantSummary, t: TFunction<"translation">) {
  const count = variant.query.length + variant.headers.length + variant.body.length;
  if (!count) return t("endpoint.noConditions");
  const parts = [
    variant.query.length && `Query ${variant.query.length}`,
    variant.headers.length && `Header ${variant.headers.length}`,
    variant.body.length && `Body ${variant.body.length}`,
  ].filter(Boolean);
  return parts.join(" · ");
}

function folderPath(folder: MockFolder, folders: MockFolder[]) {
  const names = [folder.name];
  let parentId = folder.parentId;
  while (parentId) {
    const parent = folders.find((item) => item.id === parentId);
    if (!parent) break;
    names.unshift(parent.name);
    parentId = parent.parentId;
  }
  return names.join(" / ");
}





