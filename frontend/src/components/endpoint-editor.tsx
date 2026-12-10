"use client";

import { Link, useNavigate } from "react-router-dom";
import { useEffect, useState } from "react";
import { ArrowDown, ArrowLeft, ArrowUp, Plus, Save, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { api } from "@/lib/client-api";
import { EMPTY_ENDPOINT, type HttpMethod, type MockEndpointDetail, type MockVariantSummary } from "@/lib/mock-types";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { PageHeading } from "@/components/page-heading";
import { usePreferences } from "@/lib/preferences";
import type { TFunction } from "i18next";

const methods: HttpMethod[] = ["GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "ANY"];

export function EndpointEditor({ id }: { id?: string }) {
  const navigate = useNavigate();
  const { t } = usePreferences();
  const [form, setForm] = useState({ ...EMPTY_ENDPOINT });
  const [detail, setDetail] = useState<MockEndpointDetail | null>(null);
  const [loading, setLoading] = useState(Boolean(id));
  const [saving, setSaving] = useState(false);

  async function reload() {
    if (!id) return;
    try { const { data } = await api<{ data: MockEndpointDetail }>(`/api/endpoints/${id}`); setDetail(data); setForm({ name: data.name, description: data.description, enabled: data.enabled, method: data.method, path: data.path }); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("failedToLoadEndpoints")); }
  }
  useEffect(() => {
    if (!id) return;
    let active = true;
    api<{ data: MockEndpointDetail }>(`/api/endpoints/${id}`).then(({ data }) => { if (active) { setDetail(data); setForm({ name: data.name, description: data.description, enabled: data.enabled, method: data.method, path: data.path }); } })
      .catch((error) => { if (active) toast.error(error instanceof Error ? error.message : t("failedToLoadEndpoints")); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [id]);

  async function save(event: React.FormEvent) {
    event.preventDefault(); setSaving(true);
    try {
      const response = await api<{ data: { id: string } }>(id ? `/api/endpoints/${id}` : "/api/endpoints", { method: id ? "PUT" : "POST", body: JSON.stringify(form) });
      toast.success(id ? t("endpointUpdated") : t("endpointCreated"));
      if (!id) navigate(`/mocks/${response.data.id}`); else await reload();
    } catch (error) { toast.error(error instanceof Error ? error.message : t("saveFailed")); }
    finally { setSaving(false); }
  }

  async function toggleEndpoint(enabled: boolean) {
    if (!id) { setForm((current) => ({ ...current, enabled })); return; }
    try { await api(`/api/endpoints/${id}/toggle`, { method: "PATCH", body: JSON.stringify({ enabled }) }); setForm((current) => ({ ...current, enabled })); if (detail) setDetail({ ...detail, enabled }); toast.success(enabled ? t("endpointEnabled") : t("endpointDisabled")); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("updateFailed")); }
  }

  async function deleteEndpoint() {
    if (!id || !window.confirm(t("deletingThisEndpointAlsoDeletesItsResponseVariantsAndMatchingRulesContinue"))) return;
    try { await api(`/api/endpoints/${id}`, { method: "DELETE" }); toast.success(t("endpointDeleted")); navigate("/mocks"); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("deleteFailed")); }
  }

  async function toggleVariant(variant: MockVariantSummary, enabled: boolean) {
    try { await api(`/api/endpoints/${id}/variants/${variant.id}/toggle`, { method: "PATCH", body: JSON.stringify({ enabled }) }); await reload(); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("failedToUpdateResponseVariants")); }
  }

  async function removeVariant(variant: MockVariantSummary) {
    if (!window.confirm(t("deleteResponseVariant", { name: variant.name }))) return;
    try { await api(`/api/endpoints/${id}/variants/${variant.id}`, { method: "DELETE" }); toast.success(t("responseVariantDeleted")); await reload(); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("deleteFailed")); }
  }

  async function moveVariant(index: number, offset: number) {
    if (!detail) return;
    const variants = [...detail.variants]; const target = index + offset;
    if (target < 0 || target >= variants.length) return;
    [variants[index], variants[target]] = [variants[target], variants[index]];
    try { await api(`/api/endpoints/${id}/variants/reorder`, { method: "POST", body: JSON.stringify({ ids: variants.map((variant) => variant.id) }) }); await reload(); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("failedToReorderVariants")); }
  }

  if (loading) return <div className="py-12 text-center text-sm text-muted-foreground">{t("loadingEndpoint")}</div>;
  return <div className="space-y-6">
    <PageHeading title={id ? t("endpointSettings") : t("newAPI")} description={t("defineTheUniqueMethodAndPathHereManageConditionsAndResponsesBelow")} actions={<Button variant="outline" render={<Link to="/mocks" />}><ArrowLeft />{t("backToList")}</Button>} />
    <form onSubmit={save}>
      <Card><CardHeader><CardTitle className="text-base">{t("level1Endpoint")}</CardTitle><CardDescription>{t("eachMethodAndPathPairCanHaveOneEndpointAddVariantsForDifferentParameterConditions")}</CardDescription></CardHeader><CardContent className="grid gap-4 sm:grid-cols-2">
        <Field label={t("endpointName")}><Input value={form.name} onChange={(event) => setForm((current) => ({ ...current, name: event.target.value }))} required maxLength={100} /></Field>
        <Field label={t("endpointStatus")}><div className="flex h-9 items-center gap-3"><Switch checked={form.enabled} onCheckedChange={(value) => void toggleEndpoint(value)} /><span className="text-sm text-muted-foreground">{t(form.enabled ? "enabledState" : "disabled")}</span></div></Field>
        <Field label={t("method")}><Select value={form.method} onValueChange={(method) => setForm((current) => ({ ...current, method: method as HttpMethod }))}><SelectTrigger className="w-full"><SelectValue /></SelectTrigger><SelectContent>{methods.map((method) => <SelectItem key={method} value={method}>{method}</SelectItem>)}</SelectContent></Select></Field>
        <Field label={t("requestPath")} hint={t("supportsIdForOnePathSegmentAndForMultipleSegmentsTrailingSlashesAreIgnored")}><Input value={form.path} onChange={(event) => setForm((current) => ({ ...current, path: event.target.value }))} placeholder="/api/users/:id" required /></Field>
        <div className="sm:col-span-2"><Field label={t("descriptionOptional")}><Input value={form.description} onChange={(event) => setForm((current) => ({ ...current, description: event.target.value }))} maxLength={500} placeholder={t("purposeOrIntegrationNotes")} /></Field></div>
        <div className="flex justify-between gap-2 sm:col-span-2"><div>{id && <Button type="button" variant="destructive" onClick={() => void deleteEndpoint()}><Trash2 />{t("deleteEndpoint")}</Button>}</div><Button type="submit" disabled={saving}><Save />{saving ? t("saving") : t("saveEndpoint")}</Button></div>
      </CardContent></Card>
    </form>

    {id && detail && <Card><CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between"><div><CardTitle className="text-base">{t("level2ResponseVariants")}</CardTitle><CardDescription>{t("conditionsAreCheckedInOrderTheFirstEnabledMatchIsUsed")}</CardDescription></div><Button render={<Link to={`/mocks/${id}/variants/new`} />}><Plus />{t("addResponseVariant")}</Button></CardHeader><CardContent>
      {!detail.variants.length ? <div className="rounded-md border border-dashed p-8 text-center"><p className="font-medium">{t("thisEndpointHasNoResponseVariantsYet")}</p><p className="mt-1 text-sm text-muted-foreground">{t("addAResponseSoThisEndpointCanReturnMockData")}</p><Button className="mt-4" render={<Link to={`/mocks/${id}/variants/new`} />}><Plus />{t("addFirstResponse")}</Button></div> : <div className="overflow-x-auto rounded-md border"><Table><TableHeader><TableRow><TableHead className="w-16">{t("order")}</TableHead><TableHead>{t("responseVariants")}</TableHead><TableHead>{t("matchConditions")}</TableHead><TableHead>{t("response")}</TableHead><TableHead>{t("status")}</TableHead><TableHead className="w-40" /></TableRow></TableHeader><TableBody>{detail.variants.map((variant, index) => <TableRow key={variant.id}>
        <TableCell><div className="flex items-center gap-1"><Button type="button" variant="ghost" size="icon-xs" aria-label={t("moveUp")} disabled={index === 0} onClick={() => void moveVariant(index, -1)}><ArrowUp /></Button><Button type="button" variant="ghost" size="icon-xs" aria-label={t("moveDown")} disabled={index === detail.variants.length - 1} onClick={() => void moveVariant(index, 1)}><ArrowDown /></Button></div></TableCell>
        <TableCell><Link to={`/mocks/${id}/variants/${variant.id}`} className="font-medium hover:underline">{variant.name}</Link>{index === 0 && variant.enabled && <Badge className="ml-2" variant="secondary">{t("priority")}</Badge>}</TableCell>
        <TableCell className="max-w-64 text-xs text-muted-foreground">{summarizeConditions(variant, t)}</TableCell><TableCell><Badge variant="outline">{variant.responseType.toUpperCase()}</Badge><span className="ml-2 text-xs text-muted-foreground">{variant.status}</span></TableCell>
        <TableCell><Switch checked={variant.enabled} onCheckedChange={(value) => void toggleVariant(variant, value)} aria-label={`${t(variant.enabled ? "disableAction" : "enableAction")} ${variant.name}`} /></TableCell>
        <TableCell><div className="flex items-center justify-end gap-1"><Button type="button" variant="outline" size="sm" render={<Link to={`/mocks/${id}/variants/${variant.id}`} />}>{t("edit")}</Button><Button type="button" variant="ghost" size="icon-sm" aria-label={t("deleteResponseVariantAriaLabel")} onClick={() => void removeVariant(variant)}><Trash2 /></Button></div></TableCell>
      </TableRow>)}</TableBody></Table></div>}
      <p className="mt-3 text-xs text-muted-foreground">{t("endpointUrlHint", { method: form.method, path: form.path })}</p>
    </CardContent></Card>}
  </div>;
}

function Field({ label, hint, children }: { label: string; hint?: string; children: React.ReactNode }) {
  return <label className="block space-y-1.5"><span className="text-sm font-medium">{label}</span>{children}{hint && <span className="block text-xs text-muted-foreground">{hint}</span>}</label>;
}

function summarizeConditions(variant: MockVariantSummary, t: TFunction<"translation">) {
  const count = variant.query.length + variant.headers.length + variant.body.length;
  if (!count) return t("noConditionsDefaultResponse");
  const parts = [variant.query.length && `Query ${variant.query.length}`, variant.headers.length && `Header ${variant.headers.length}`, variant.body.length && `Body ${variant.body.length}`].filter(Boolean);
  return parts.join(" · ");
}
