import { ActionIcon, Block, Flexbox, Text } from "@lobehub/ui";
import { Button, Tag as Badge } from "@lobehub/ui";
import { RouteButton } from "@/components/route-button";
import { SingleSelect as Select } from "@/components/single-select";
import { Input as TextInput, Switch } from "@lobehub/ui";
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
}: {
  id?: string;
  embedded?: boolean;
  folderId?: string;
  onSaved?: (id: string) => void;
  treeEnabled?: boolean;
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
    form.folderId === "root" || folders.some((folder) => folder.id === form.folderId)
      ? form.folderId
      : "root";

  if (loading) return <div className="py-12 text-center text-sm ">{t("endpoint.loadingEndpoint")}</div>;
  return (
    <div className="space-y-6">
      <PageHeading
        title={id ? t("endpoint.endpointSettings") : t("common.newApi")}
        actions={
          !embedded && (
            <RouteButton to={`/mocks${returnQuery}`} variant="outline" icon={<ArrowLeft size={16} />}>
              {t("common.backList")}
            </RouteButton>
          )
        }
      />
      <form onSubmit={save}>
        <Block padding={16} variant="outlined">
          <Flexbox
            horizontal
            align="center"
            wrap="wrap"
            gap={16}
            justify="space-between"
            style={{ marginBottom: 16 }}
          >
            <Text weight={600}>{t("endpoint.level1")}</Text>
          </Flexbox>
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
                <Switch checked={form.enabled} onChange={(value) => void toggleEndpoint(value)} />
                <span className="text-sm ">{t(form.enabled ? "common.enabled" : "common.disabled")}</span>
              </div>
            </Field>
            <Field label={t("common.method")}>
              <Select
                className="w-full"
                value={selectedMethod}
                onChange={(optionValue) => {
                  if (optionValue) setForm((current) => ({ ...current, method: optionValue as HttpMethod }));
                }}
                options={methods}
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
                className="w-full"
                value={selectedFolderId}
                onChange={(optionValue) => {
                  if (optionValue) setForm((current) => ({ ...current, folderId: optionValue ?? "root" }));
                }}
                options={[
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
                  onChange={(event) =>
                    setForm((current) => ({ ...current, description: event.target.value }))
                  }
                  maxLength={500}
                  placeholder={t("endpoint.purpose")}
                />
              </Field>
            </div>
            <div className="flex justify-end sm:col-span-2">
              <Button htmlType="submit" disabled={saving} icon={<Save size={16} />}>
                {saving ? t("common.saving") : t("endpoint.saveEndpoint")}
              </Button>
            </div>
          </div>
        </Block>
      </form>

      {id && detail && !embedded && (
        <Block padding={16} variant="outlined">
          <Flexbox
            horizontal
            align="center"
            wrap="wrap"
            gap={16}
            justify="space-between"
            style={{ marginBottom: 16 }}
          >
            <div>
              <Text weight={600}>{t("endpoint.level2")}</Text>
            </div>
            <RouteButton to={`/mocks/${id}/variants/new${returnQuery}`} icon={<Plus size={16} />}>
              {t("common.addResponse")}
            </RouteButton>
          </Flexbox>
          <div>
            {!detail.variants.length ? (
              <Block padding={16} variant="outlined">
                <div className="space-y-2 p-8 text-center">
                  <p className="font-medium">{t("endpoint.endpointHas")}</p>
                  <p className="mt-1 text-sm">{t("endpoint.addResponse")}</p>
                  <RouteButton to={`/mocks/${id}/variants/new${returnQuery}`} icon={<Plus size={16} />}>
                    {t("endpoint.addFirst")}
                  </RouteButton>
                </div>
              </Block>
            ) : (
              <TableRoot hoverable>
                <TableContainer>
                  <TableScroll className="overflow-x-auto">
                    <TableElement style={{ minWidth: 720 }}>
                      <TableHeader>
                        <TableRow>
                          <TableHeaderCell>{t("endpoint.order")}</TableHeaderCell>
                          <TableHeaderCell>{t("common.responseVariants")}</TableHeaderCell>
                          <TableHeaderCell>{t("endpoint.matchConditions")}</TableHeaderCell>
                          <TableHeaderCell>{t("endpoint.response")}</TableHeaderCell>
                          <TableHeaderCell>{t("common.status")}</TableHeaderCell>
                          <TableHeaderCell />
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {detail.variants.map((variant, index) => (
                          <TableRow key={variant.id}>
                            <TableCell>
                              <div className="flex items-center gap-2">
                                <ActionIcon
                                  size="small"
                                  aria-label={t("endpoint.moveUp")}
                                  disabled={index === 0}
                                  onClick={() => void moveVariant(index, -1)}
                                  icon={<ArrowUp size={16} />}
                                />
                                <ActionIcon
                                  size="small"
                                  aria-label={t("endpoint.moveDown")}
                                  disabled={index === detail.variants.length - 1}
                                  onClick={() => void moveVariant(index, 1)}
                                  icon={<ArrowDown size={16} />}
                                />
                              </div>
                            </TableCell>
                            <TableCell>
                              <Link
                                to={`/mocks/${id}/variants/${variant.id}${returnQuery}`}
                                className="font-medium underline"
                              >
                                {variant.name}
                              </Link>
                              {index === 0 && variant.enabled && <Badge>{t("endpoint.priority")}</Badge>}
                            </TableCell>
                            <TableCell>{summarizeConditions(variant, t)}</TableCell>
                            <TableCell>
                              <Badge>{variant.responseType.toUpperCase()}</Badge>
                              <span className="ml-2 text-xs ">{variant.status}</span>
                            </TableCell>
                            <TableCell>
                              <Switch
                                checked={variant.enabled}
                                onChange={(value) => void toggleVariant(variant, value)}
                                aria-label={`${t(variant.enabled ? "common.disable" : "common.enable")} ${variant.name}`}
                              />
                            </TableCell>
                            <TableCell>
                              <div className="flex items-center justify-end gap-2">
                                <RouteButton
                                  to={`/mocks/${id}/variants/${variant.id}${returnQuery}`}
                                  htmlType="button"
                                  variant="outline"
                                  size="small"
                                >
                                  {t("endpoint.edit")}
                                </RouteButton>
                                <ActionIcon
                                  size="small"
                                  aria-label={t("endpoint.deleteVariant")}
                                  onClick={() => void removeVariant(variant)}
                                  icon={<Trash2 size={16} />}
                                />
                              </div>
                            </TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </TableElement>
                  </TableScroll>
                </TableContainer>
              </TableRoot>
            )}
          </div>
        </Block>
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
