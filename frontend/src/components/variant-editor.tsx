"use client";

import { Link, useNavigate } from "react-router-dom";
import { useEffect, useState } from "react";
import { ArrowLeft, Plus, Save, Trash2, Upload } from "lucide-react";
import { toast } from "sonner";
import { api } from "@/lib/client-api";
import { CONTENT_TYPES, EMPTY_VARIANT, type MockEndpointDetail, type MockVariant, type ResponseType } from "@/lib/mock-types";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Switch } from "@/components/ui/switch";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { ConditionsEditor } from "@/components/conditions-editor";
import { PageHeading } from "@/components/page-heading";
import { usePreferences } from "@/lib/preferences";

const responseTypes: ResponseType[] = ["json", "xml", "text", "file", "empty"];
type VariantForm = Omit<MockVariant, "id" | "endpointId" | "position" | "createdAt" | "updatedAt">;

export function VariantEditor({ endpointId, variantId }: { endpointId: string; variantId?: string }) {
  const navigate = useNavigate();
  const { t } = usePreferences();
  const [endpoint, setEndpoint] = useState<MockEndpointDetail | null>(null);
  const [form, setForm] = useState<VariantForm>({ ...EMPTY_VARIANT });
  const [headerRows, setHeaderRows] = useState<Array<[string, string]>>([]);
  const [fileName, setFileName] = useState("");
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    let active = true;
    const load = async () => {
      try {
        const parent = await api<{ data: MockEndpointDetail }>(`/api/endpoints/${endpointId}`);
        if (active) setEndpoint(parent.data);
        if (variantId) {
          const result = await api<{ data: MockVariant }>(`/api/endpoints/${endpointId}/variants/${variantId}`);
          if (active) {
            setForm(result.data);
            setHeaderRows(Object.entries(result.data.responseHeaders ?? {}));
            if (result.data.responseType === "file") { try { setFileName((JSON.parse(result.data.responseBody) as { name: string }).name); } catch { setFileName(""); } }
          }
        }
      } catch (error) { if (active) toast.error(error instanceof Error ? error.message : t("failedToLoadResponseVariant")); }
      finally { if (active) setLoading(false); }
    };
    void load();
    return () => { active = false; };
  }, [endpointId, variantId]);

  function set<K extends keyof VariantForm>(key: K, value: VariantForm[K]) { setForm((current) => ({ ...current, [key]: value })); }

  async function save(event: React.FormEvent) {
    event.preventDefault(); setSaving(true);
    try {
      const payload = { ...form, responseHeaders: Object.fromEntries(headerRows.filter(([key]) => key.trim()).map(([key, value]) => [key.trim(), value])) };
      await api(variantId ? `/api/endpoints/${endpointId}/variants/${variantId}` : `/api/endpoints/${endpointId}/variants`, { method: variantId ? "PUT" : "POST", body: JSON.stringify(payload) });
      toast.success(variantId ? t("responseVariantUpdated") : t("responseVariantAdded")); navigate(`/mocks/${endpointId}`);
    } catch (error) { toast.error(error instanceof Error ? error.message : t("saveFailed")); }
    finally { setSaving(false); }
  }

  async function upload(file?: File) {
    if (!file) return;
    if (file.size > 5 * 1024 * 1024) { toast.error(t("fileMustBe5MBOrSmaller")); return; }
    const bytes = new Uint8Array(await file.arrayBuffer()); let binary = "";
    for (let offset = 0; offset < bytes.length; offset += 0x8000) binary += String.fromCharCode(...bytes.subarray(offset, offset + 0x8000));
    set("responseBody", JSON.stringify({ name: file.name, mimeType: file.type || "application/octet-stream", data: btoa(binary) })); setFileName(file.name);
  }

  if (loading) return <div className="py-12 text-center text-sm text-muted-foreground">{t("loadingResponseVariant")}</div>;
  if (!endpoint) return <div className="py-12 text-center"><p className="font-medium">{t("parentAPINotFound")}</p><Button className="mt-4" variant="outline" render={<Link to="/mocks" />}>{t("backToList")}</Button></div>;

  return <form onSubmit={save} className="space-y-5">
    <PageHeading title={variantId ? t("editResponseVariant") : t("addResponseVariant")} description={t("setMatchingConditionsAndTheResponseReturnedWhenTheyMatch")} actions={<Button variant="outline" render={<Link to={`/mocks/${endpointId}`} />}><ArrowLeft />{t("backToEndpoint")}</Button>} />
    <Card><CardHeader><CardTitle className="text-base">{t("parentEndpoint")}</CardTitle><CardDescription>{t("theMethodAndPathAreDefinedOnTheEndpointConfigureConditionsAndResponsesHere")}</CardDescription></CardHeader><CardContent className="flex flex-wrap items-center gap-3"><Badge variant="outline" className="font-mono">{endpoint.method}</Badge><code className="text-sm">{endpoint.path}</code><span className="text-sm text-muted-foreground">{endpoint.name}</span></CardContent></Card>
    <Card><CardHeader><CardTitle className="text-base">{t("responseVariantDetails")}</CardTitle><CardDescription>{t("allConditionsInAGroupMustMatchAVariantWithoutConditionsIsTheDefaultVariantsAreCheckedInEndpointOrder")}</CardDescription></CardHeader><CardContent className="grid gap-4 sm:grid-cols-2">
      <Field label={t("variantName")}><Input value={form.name} onChange={(event) => set("name", event.target.value)} required maxLength={100} /></Field>
      <Field label={t("enabled")}><div className="flex h-9 items-center gap-3"><Switch checked={form.enabled} onCheckedChange={(value) => set("enabled", value)} /><span className="text-sm text-muted-foreground">{t(form.enabled ? "includedInMatching" : "disabledState")}</span></div></Field>
    </CardContent></Card>

    <Card><CardHeader><CardTitle className="text-base">{t("requestParameterMatching")}</CardTitle><CardDescription>{t("queryAndHeadersSupportEqualsContainsRegexOrExistsJSONXMLBodiesSupportFieldPaths")}</CardDescription></CardHeader><CardContent className="space-y-6">
      <ConditionsEditor title={t("queryParameters")} help={t("matchURLQueryParameterNames")} value={form.query} onChange={(value) => set("query", value)} keyPlaceholder={t("parameterNameEGPage")} />
      <ConditionsEditor title={t("requestHeaders")} help={t("headerNamesAreCaseInsensitive")} value={form.headers} onChange={(value) => set("headers", value)} keyPlaceholder={t("headerEGXTenant")} />
      <div className="space-y-3"><div className="flex flex-wrap items-center gap-3"><div><h3 className="text-sm font-medium">{t("requestBodyFields")}</h3><p className="text-xs text-muted-foreground">{t("optionalAddOneOrMoreFieldConditions")}</p></div><Select value={form.bodyFormat} onValueChange={(value) => set("bodyFormat", value as "json" | "xml")}><SelectTrigger className="w-28"><SelectValue /></SelectTrigger><SelectContent><SelectItem value="json">JSON</SelectItem><SelectItem value="xml">XML</SelectItem></SelectContent></Select></div>
        <p className="text-xs text-muted-foreground">{t("bodyConditionExamples")}</p>
        <ConditionsEditor title={t("bodyConditions")} value={form.body} onChange={(value) => set("body", value)} keyPlaceholder={form.bodyFormat === "json" ? "$.user.id" : "order.id"} />
      </div>
    </CardContent></Card>

    <Card><CardHeader><CardTitle className="text-base">{t("responseOnMatch")}</CardTitle><CardDescription>{t("jsonXMLIsValidatedBeforeSavingContentTypeIsSetAutomaticallyByDefault")}</CardDescription></CardHeader><CardContent className="space-y-4">
      <div className="grid gap-4 sm:grid-cols-3"><Field label={t("httpStatus")}><Input type="number" min={200} max={599} value={form.status} onChange={(event) => set("status", Number(event.target.value))} required /></Field><Field label={t("responseType")}><Select value={form.responseType} onValueChange={(value) => set("responseType", value as ResponseType)}><SelectTrigger className="w-full"><SelectValue /></SelectTrigger><SelectContent>{responseTypes.map((value) => <SelectItem key={value} value={value}>{value.toUpperCase()}</SelectItem>)}</SelectContent></Select></Field><Field label={t("automaticContentType")}><div className="flex h-9 items-center"><Badge variant="secondary" className="font-mono">{form.responseType === "file" && fileName ? t("fileMIMEType") : CONTENT_TYPES[form.responseType]}</Badge></div></Field></div>
      {form.responseType === "file" ? <div className="space-y-2"><label className="text-sm font-medium">{t("responseFile")}</label><div className="flex flex-wrap items-center gap-2"><Button type="button" variant="outline" onClick={() => document.getElementById("response-file")?.click()}><Upload />{t("chooseFile")}</Button><span className="text-sm text-muted-foreground">{fileName || t("max5MBFilesAreStoredInSQLite")}</span><input id="response-file" type="file" className="hidden" onChange={(event) => void upload(event.target.files?.[0])} /></div></div> : form.responseType !== "empty" ? <Field label={t("responseBody")}><Textarea className="min-h-56 font-mono text-sm" value={form.responseBody} onChange={(event) => set("responseBody", event.target.value)} spellCheck={false} /></Field> : <p className="text-sm text-muted-foreground">{t("responseBodyIsEmpty")}</p>}
      <div className="space-y-2"><div className="flex items-center justify-between"><div><h3 className="text-sm font-medium">{t("customResponseHeaders")}</h3><p className="text-xs text-muted-foreground">{t("canOverrideTheAutomaticContentType")}</p></div><Button type="button" variant="outline" size="sm" onClick={() => setHeaderRows((rows) => [...rows, ["", ""]])}><Plus />{t("addHeader")}</Button></div>
        {headerRows.map(([key, value], index) => <div className="flex gap-2" key={index}><Input aria-label={t("headerName")} placeholder="Cache-Control" value={key} onChange={(event) => setHeaderRows((rows) => rows.map((row, i) => i === index ? [event.target.value, row[1]] : row))} /><Input aria-label={t("headerValue")} placeholder={t("headerValue")} value={value} onChange={(event) => setHeaderRows((rows) => rows.map((row, i) => i === index ? [row[0], event.target.value] : row))} /><Button type="button" variant="ghost" size="icon" aria-label={t("removeHeader")} onClick={() => setHeaderRows((rows) => rows.filter((_, i) => i !== index))}><Trash2 /></Button></div>)}
      </div>
    </CardContent></Card>
    <div className="flex justify-end gap-2"><Button type="button" variant="outline" render={<Link to={`/mocks/${endpointId}`} />}>{t("cancel")}</Button><Button type="submit" disabled={saving}><Save />{saving ? t("saving") : t("saveResponseVariant")}</Button></div>
  </form>;
}

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return <label className="block space-y-1.5"><span className="text-sm font-medium">{label}</span>{children}</label>;
}
