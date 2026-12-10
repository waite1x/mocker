"use client";

import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { useEffect, useState } from "react";
import { ArrowDown, ArrowLeft, ArrowUp, Plus, Save, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { api } from "@/lib/client-api";
import { EMPTY_ENDPOINT, type HttpMethod, type MockEndpointDetail, type MockFolder, type MockVariantSummary } from "@/lib/mock-types";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { PageHeading } from "@/components/page-heading";
import { usePreferences } from "@/lib/preferences";
import { ConfirmDialog } from "@/components/managed-dialog";
import type { TFunction } from "i18next";

const methods: HttpMethod[] = ["GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "ANY"];

export function EndpointEditor({ id, embedded = false, folderId, onSaved, onDeleted }: { id?: string; embedded?: boolean; folderId?: string; onSaved?: (id: string) => void; onDeleted?: () => void }) {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const returnQuery = searchParams.toString() ? `?${searchParams.toString()}` : "";
  const { t } = usePreferences();
  const [form, setForm] = useState({ ...EMPTY_ENDPOINT, folderId: folderId ?? searchParams.get("folderId") ?? "root" });
  const [detail, setDetail] = useState<MockEndpointDetail | null>(null);
  const [folders, setFolders] = useState<MockFolder[]>([]);
  const [loading, setLoading] = useState(Boolean(id));
  const [saving, setSaving] = useState(false);
  const [pendingConfirm, setPendingConfirm] = useState<{ description: string; onConfirm: () => void } | null>(null);

  async function reload() {
    if (!id) return;
    try { const { data } = await api<{ data: MockEndpointDetail }>(`/api/endpoints/${id}`); setDetail(data); setForm({ name: data.name, description: data.description, enabled: data.enabled, method: data.method, path: data.path, folderId: data.folderId ?? "root" }); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("common.failedLoad")); }
  }
  useEffect(() => {
    let active = true;
    api<{ data: MockFolder[] }>("/api/folders").then(({ data }) => { if (active) setFolders(data.filter((folder) => !folder.responseEndpointId)); }).catch(() => undefined);
    return () => { active = false; };
  }, []);
  useEffect(() => {
    if (!id) return;
    let active = true;
    api<{ data: MockEndpointDetail }>(`/api/endpoints/${id}`).then(({ data }) => { if (active) { setDetail(data); setForm({ name: data.name, description: data.description, enabled: data.enabled, method: data.method, path: data.path, folderId: data.folderId ?? "root" }); } })
      .catch((error) => { if (active) toast.error(error instanceof Error ? error.message : t("common.failedLoad")); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [id]);

  async function save(event: React.FormEvent) {
    event.preventDefault(); setSaving(true);
    try {
      const response = await api<{ data: { id: string } }>(id ? `/api/endpoints/${id}` : "/api/endpoints", { method: id ? "PUT" : "POST", body: JSON.stringify(form) });
      toast.success(id ? t("endpoint.endpointUpdated") : t("endpoint.endpointCreated"));
      if (!id) {
        if (onSaved) onSaved(response.data.id);
        else navigate(`/mocks/${response.data.id}${returnQuery}`);
      } else {
        await reload();
        onSaved?.(id);
      }
    } catch (error) { toast.error(error instanceof Error ? error.message : t("common.saveFailed")); }
    finally { setSaving(false); }
  }

  async function toggleEndpoint(enabled: boolean) {
    if (!id) { setForm((current) => ({ ...current, enabled })); return; }
    try { await api(`/api/endpoints/${id}/toggle`, { method: "PATCH", body: JSON.stringify({ enabled }) }); setForm((current) => ({ ...current, enabled })); if (detail) setDetail({ ...detail, enabled }); toast.success(enabled ? t("endpoint.endpointEnabled") : t("endpoint.endpointDisabled")); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("common.updateFailed")); }
  }

  async function performDeleteEndpoint() {
    if (!id) return;
    try { await api(`/api/endpoints/${id}`, { method: "DELETE" }); toast.success(t("endpoint.endpointDeleted")); if (onDeleted) onDeleted(); else navigate(`/mocks${returnQuery}`); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("endpoint.deleteFailed")); }
  }

  function deleteEndpoint() { setPendingConfirm({ description: t("endpoint.deletingEndpoint"), onConfirm: () => void performDeleteEndpoint() }); }

  async function toggleVariant(variant: MockVariantSummary, enabled: boolean) {
    try { await api(`/api/endpoints/${id}/variants/${variant.id}/toggle`, { method: "PATCH", body: JSON.stringify({ enabled }) }); await reload(); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("endpoint.failedUpdate")); }
  }

  async function performRemoveVariant(variant: MockVariantSummary) {
    try { await api(`/api/endpoints/${id}/variants/${variant.id}`, { method: "DELETE" }); toast.success(t("endpoint.responseVariant")); await reload(); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("endpoint.deleteFailed")); }
  }

  function removeVariant(variant: MockVariantSummary) { setPendingConfirm({ description: t("endpoint.deleteResponse", { name: variant.name }), onConfirm: () => void performRemoveVariant(variant) }); }

  async function moveVariant(index: number, offset: number) {
    if (!detail) return;
    const variants = [...detail.variants]; const target = index + offset;
    if (target < 0 || target >= variants.length) return;
    [variants[index], variants[target]] = [variants[target], variants[index]];
    try { await api(`/api/endpoints/${id}/variants/reorder`, { method: "POST", body: JSON.stringify({ ids: variants.map((variant) => variant.id) }) }); await reload(); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("endpoint.failedReorder")); }
  }

  if (loading) return <div className="py-12 text-center text-sm text-muted-foreground">{t("endpoint.loadingEndpoint")}</div>;
  return <div className="space-y-6">
    <PageHeading title={id ? t("endpoint.endpointSettings") : t("common.newApi")} description={t("endpoint.defineUnique")} actions={!embedded && <Button variant="outline" render={<Link to={`/mocks${returnQuery}`} />}><ArrowLeft />{t("common.backList")}</Button>} />
    <form onSubmit={save}>
      <Card><CardHeader><CardTitle className="text-base">{t("endpoint.level1")}</CardTitle><CardDescription>{t("endpoint.eachMethod")}</CardDescription></CardHeader><CardContent className="grid gap-4 sm:grid-cols-2">
        <Field label={t("endpoint.endpointName")}><Input value={form.name} onChange={(event) => setForm((current) => ({ ...current, name: event.target.value }))} required maxLength={100} /></Field>
        <Field label={t("endpoint.endpointStatus")}><div className="flex h-9 items-center gap-3"><Switch checked={form.enabled} onCheckedChange={(value) => void toggleEndpoint(value)} /><span className="text-sm text-muted-foreground">{t(form.enabled ? "common.enabled" : "common.disabled")}</span></div></Field>
        <Field label={t("common.method")}><Select value={form.method} onValueChange={(method) => setForm((current) => ({ ...current, method: method as HttpMethod }))}><SelectTrigger className="w-full"><SelectValue /></SelectTrigger><SelectContent>{methods.map((method) => <SelectItem key={method} value={method}>{method}</SelectItem>)}</SelectContent></Select></Field>
        <Field label={t("common.requestPath")} hint={t("endpoint.supportsId")}><Input value={form.path} onChange={(event) => setForm((current) => ({ ...current, path: event.target.value }))} placeholder="/api/users/:id" required /></Field>
        <Field label={t("folders.title")}><Select value={form.folderId || "root"} onValueChange={(folderId) => setForm((current) => ({ ...current, folderId: folderId ?? "root" }))}><SelectTrigger className="w-full"><SelectValue /></SelectTrigger><SelectContent><SelectItem value="root">{t("folders.root")}</SelectItem>{folders.map((folder) => <SelectItem key={folder.id} value={folder.id}>{folderPath(folder, folders)}</SelectItem>)}</SelectContent></Select></Field>
        <div className="sm:col-span-2"><Field label={t("endpoint.optionalDescription")}><Input value={form.description} onChange={(event) => setForm((current) => ({ ...current, description: event.target.value }))} maxLength={500} placeholder={t("endpoint.purpose")} /></Field></div>
        <div className="flex justify-between gap-2 sm:col-span-2"><div>{id && <Button type="button" variant="destructive" onClick={() => void deleteEndpoint()}><Trash2 />{t("endpoint.deleteEndpoint")}</Button>}</div><Button type="submit" disabled={saving}><Save />{saving ? t("common.saving") : t("endpoint.saveEndpoint")}</Button></div>
      </CardContent></Card>
    </form>

    {id && detail && !embedded && <Card><CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between"><div><CardTitle className="text-base">{t("endpoint.level2")}</CardTitle><CardDescription>{t("endpoint.conditionsChecked")}</CardDescription></div><Button render={<Link to={`/mocks/${id}/variants/new${returnQuery}`} />}><Plus />{t("common.addResponse")}</Button></CardHeader><CardContent>
      {!detail.variants.length ? <div className="rounded-md border border-dashed p-8 text-center"><p className="font-medium">{t("endpoint.endpointHas")}</p><p className="mt-1 text-sm text-muted-foreground">{t("endpoint.addResponse")}</p><Button className="mt-4" render={<Link to={`/mocks/${id}/variants/new${returnQuery}`} />}><Plus />{t("endpoint.addFirst")}</Button></div> : <div className="overflow-x-auto rounded-md border"><Table><TableHeader><TableRow><TableHead className="w-16">{t("endpoint.order")}</TableHead><TableHead>{t("common.responseVariants")}</TableHead><TableHead>{t("endpoint.matchConditions")}</TableHead><TableHead>{t("endpoint.response")}</TableHead><TableHead>{t("common.status")}</TableHead><TableHead className="w-40" /></TableRow></TableHeader><TableBody>{detail.variants.map((variant, index) => <TableRow key={variant.id}>
        <TableCell><div className="flex items-center gap-1"><Button type="button" variant="ghost" size="icon-xs" aria-label={t("endpoint.moveUp")} disabled={index === 0} onClick={() => void moveVariant(index, -1)}><ArrowUp /></Button><Button type="button" variant="ghost" size="icon-xs" aria-label={t("endpoint.moveDown")} disabled={index === detail.variants.length - 1} onClick={() => void moveVariant(index, 1)}><ArrowDown /></Button></div></TableCell>
        <TableCell><Link to={`/mocks/${id}/variants/${variant.id}${returnQuery}`} className="font-medium hover:underline">{variant.name}</Link>{index === 0 && variant.enabled && <Badge className="ml-2" variant="secondary">{t("endpoint.priority")}</Badge>}</TableCell>
        <TableCell className="max-w-64 text-xs text-muted-foreground">{summarizeConditions(variant, t)}</TableCell><TableCell><Badge variant="outline">{variant.responseType.toUpperCase()}</Badge><span className="ml-2 text-xs text-muted-foreground">{variant.status}</span></TableCell>
        <TableCell><Switch checked={variant.enabled} onCheckedChange={(value) => void toggleVariant(variant, value)} aria-label={`${t(variant.enabled ? "common.disable" : "common.enable")} ${variant.name}`} /></TableCell>
        <TableCell><div className="flex items-center justify-end gap-1"><Button type="button" variant="outline" size="sm" render={<Link to={`/mocks/${id}/variants/${variant.id}${returnQuery}`} />}>{t("endpoint.edit")}</Button><Button type="button" variant="ghost" size="icon-sm" aria-label={t("endpoint.deleteVariant")} onClick={() => void removeVariant(variant)}><Trash2 /></Button></div></TableCell>
      </TableRow>)}</TableBody></Table></div>}
      <p className="mt-3 text-xs text-muted-foreground">{t("endpoint.mockEndpoint", { method: form.method, path: form.path })}</p>
    </CardContent></Card>}
    <ConfirmDialog open={Boolean(pendingConfirm)} onOpenChange={(open) => { if (!open) setPendingConfirm(null); }} title={t("common.confirm")} description={pendingConfirm?.description ?? ""} confirmLabel={t("common.delete")} destructive onConfirm={() => { const action = pendingConfirm?.onConfirm; setPendingConfirm(null); action?.(); }} />
  </div>;
}

function Field({ label, hint, children }: { label: string; hint?: string; children: React.ReactNode }) {
  return <label className="block space-y-1.5"><span className="text-sm font-medium">{label}</span>{children}{hint && <span className="block text-xs text-muted-foreground">{hint}</span>}</label>;
}

function summarizeConditions(variant: MockVariantSummary, t: TFunction<"translation">) {
  const count = variant.query.length + variant.headers.length + variant.body.length;
  if (!count) return t("endpoint.noConditions");
  const parts = [variant.query.length && `Query ${variant.query.length}`, variant.headers.length && `Header ${variant.headers.length}`, variant.body.length && `Body ${variant.body.length}`].filter(Boolean);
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
