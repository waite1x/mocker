"use client";

import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { useEffect, useState } from "react";
import { ArrowLeftRegular as ArrowLeft, AddRegular as Plus, SaveRegular as Save, DeleteRegular as Trash2, ArrowUploadRegular as Upload } from "@fluentui/react-icons";
import { Toast, ToastTitle, useToastController, type ToastIntent } from "@fluentui/react-components";
import { api } from "@/lib/client-api";
import { CONTENT_TYPES, EMPTY_VARIANT, type MockEndpointDetail, type MockVariant, type ResponseType } from "@/lib/mock-types";
import { Button } from "@fluentui/react-components";
import { Badge } from "@fluentui/react-components";
import { Card, CardHeader, Text } from "@fluentui/react-components";
import { Input } from "@fluentui/react-components";
import { Textarea } from "@fluentui/react-components";
import { Switch } from "@fluentui/react-components";
import { Dropdown, Option } from "@fluentui/react-components";
import { ConditionsEditor } from "@/components/conditions-editor";
import { PageHeading } from "@/components/page-heading";
import { usePreferences } from "@/lib/preferences";

const responseTypes: ResponseType[] = ["json", "xml", "text", "file", "empty"];
type VariantForm = Omit<MockVariant, "id" | "endpointId" | "position" | "createdAt" | "updatedAt">;

export function VariantEditor({ endpointId, variantId, folderId, embedded = false, onSaved, onCancel }: { endpointId: string; variantId?: string; folderId?: string; embedded?: boolean; onSaved?: (id: string) => void; onCancel?: () => void }) {
  const { dispatchToast } = useToastController("app");
  const toast = { success: (message: string) => dispatchToast(<Toast><ToastTitle>{message}</ToastTitle></Toast>, { intent: "success", timeout: 5000 }), error: (message: string) => dispatchToast(<Toast><ToastTitle>{message}</ToastTitle></Toast>, { intent: "error", timeout: 5000 }) };
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const returnQuery = searchParams.toString() ? `?${searchParams.toString()}` : "";
  const { t } = usePreferences();
  const [endpoint, setEndpoint] = useState<MockEndpointDetail | null>(null);
  const [form, setForm] = useState<VariantForm>({ ...EMPTY_VARIANT, folderId: folderId ?? null });
  const [responseFolders, setResponseFolders] = useState<Array<{ id: string; name: string }>>([]);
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
        const folders = await api<{ data: Array<{ id: string; name: string; responseEndpointId: string | null }> }>("/api/folders");
        if (active) setResponseFolders(folders.data.filter((folder) => folder.responseEndpointId === endpointId));
        if (variantId) {
          const result = await api<{ data: MockVariant }>(`/api/endpoints/${endpointId}/variants/${variantId}`);
          if (active) {
            setForm(result.data);
            setHeaderRows(Object.entries(result.data.responseHeaders ?? {}));
            if (result.data.responseType === "file") { try { setFileName((JSON.parse(result.data.responseBody) as { name: string }).name); } catch { setFileName(""); } }
          }
        }
      } catch (error) { if (active) toast.error(error instanceof Error ? error.message : t("variant.failedLoad")); }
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
      const result = await api<{ data: MockVariant }>(variantId ? `/api/endpoints/${endpointId}/variants/${variantId}` : `/api/endpoints/${endpointId}/variants`, { method: variantId ? "PUT" : "POST", body: JSON.stringify(payload) });
      toast.success(variantId ? t("variant.updated") : t("variant.responseVariant"));
      if (onSaved) onSaved(result.data.id); else navigate(`/mocks/${endpointId}${returnQuery}`);
    } catch (error) { toast.error(error instanceof Error ? error.message : t("common.saveFailed")); }
    finally { setSaving(false); }
  }

  async function upload(file?: File) {
    if (!file) return;
    if (file.size > 5 * 1024 * 1024) { toast.error(t("variant.fileMust")); return; }
    const bytes = new Uint8Array(await file.arrayBuffer()); let binary = "";
    for (let offset = 0; offset < bytes.length; offset += 0x8000) binary += String.fromCharCode(...bytes.subarray(offset, offset + 0x8000));
    set("responseBody", JSON.stringify({ name: file.name, mimeType: file.type || "application/octet-stream", data: btoa(binary) })); setFileName(file.name);
  }

  const selectedResponseFolderId = form.folderId && responseFolders.some((folder) => folder.id === form.folderId) ? form.folderId : "root";
  const selectedResponseType = responseTypes.includes(form.responseType) ? form.responseType : "json";

  if (loading) return <div className="py-12 text-center text-sm ">{t("variant.loadingResponse")}</div>;
  if (!endpoint) return <div className="py-12 text-center"><p className="font-medium">{t("variant.parentApi")}</p>{embedded ? <Button appearance="outline" onClick={onCancel}>{t("common.backList")}</Button> : <Link to="/mocks"><Button appearance="outline">{t("common.backList")}</Button></Link>}</div>;

  return <form onSubmit={save} className="space-y-5">
    <PageHeading title={variantId ? t("variant.editResponse") : t("common.addResponse")} actions={embedded ? <Button appearance="outline" onClick={onCancel}><ArrowLeft />{t("variant.backEndpoint")}</Button> : <Link to={`/mocks/${endpointId}${returnQuery}`}><Button appearance="outline"><ArrowLeft />{t("variant.backEndpoint")}</Button></Link>} />
    <Card><CardHeader><Text size={400} weight="semibold">{t("variant.endpoint")}</Text></CardHeader><div className="flex flex-wrap items-center gap-3"><Badge appearance="outline">{endpoint.method}</Badge><code className="text-sm">{endpoint.path}</code><span className="text-sm ">{endpoint.name}</span></div></Card>
    <Card><CardHeader><Text size={400} weight="semibold">{t("variant.details")}</Text></CardHeader><div className="grid gap-4 sm:grid-cols-2">
      <Field label={t("variant.variantName")}><Input className="w-full" value={form.name} onChange={(event) => set("name", event.target.value)} required maxLength={100} /></Field>
      {responseFolders.length > 0 && <Field label={t("folders.title")}><Dropdown className="w-full" selectedOptions={[selectedResponseFolderId]} value={selectedResponseFolderId === "root" ? t("folders.root") : responseFolders.find((folder) => folder.id === selectedResponseFolderId)?.name ?? t("folders.root")} onOptionSelect={(_, { optionValue }) => set("folderId", optionValue === "root" ? "" : optionValue ?? "")} listbox={{ style: { maxHeight: "min(20rem, 40vh)", overflowY: "auto" } }}><Option value="root" text={t("folders.root")}>{t("folders.root")}</Option>{responseFolders.map((folder) => <Option key={folder.id} value={folder.id} text={folder.name}>{folder.name}</Option>)}</Dropdown></Field>}
      <Field label={t("common.enabled")}><div className="flex h-9 items-center gap-3"><Switch checked={form.enabled} onChange={(_, { checked: value }) => set("enabled", value)} /><span className="text-sm ">{t(form.enabled ? "common.includedMatching" : "common.disabled")}</span></div></Field>
    </div></Card>

    <Card><CardHeader><Text size={400} weight="semibold">{t("variant.requestParameter")}</Text></CardHeader><div className="space-y-6">
      <ConditionsEditor title={t("variant.queryParameters")} value={form.query} onChange={(value) => set("query", value)} keyPlaceholder={t("variant.parameterName")} />
      <ConditionsEditor title={t("variant.requestHeaders")} value={form.headers} onChange={(value) => set("headers", value)} keyPlaceholder={t("variant.headerE")} />
      <div className="space-y-3"><div className="flex flex-wrap items-center gap-3"><div><h3 className="text-sm font-medium">{t("variant.requestBody")}</h3></div><Dropdown className="w-28" selectedOptions={[form.bodyFormat]} value={form.bodyFormat.toUpperCase()} onOptionSelect={(_, { optionValue }) => { if (optionValue === "json" || optionValue === "xml") set("bodyFormat", optionValue); }}><Option value="json" text="JSON">JSON</Option><Option value="xml" text="XML">XML</Option></Dropdown></div>
        
        <ConditionsEditor title={t("variant.bodyConditions")} value={form.body} onChange={(value) => set("body", value)} keyPlaceholder={form.bodyFormat === "json" ? "$.user.id" : "order.id"} />
      </div>
    </div></Card>

    <Card><CardHeader><Text size={400} weight="semibold">{t("variant.responseMatch")}</Text></CardHeader><div className="space-y-4">
      <div className="grid gap-4 sm:grid-cols-3"><Field label={t("variant.httpStatus")}><Input className="w-full" type="number" min={200} max={599} value={String(form.status)} onChange={(event) => set("status", Number(event.target.value))} required /></Field><Field label={t("variant.responseType")}><Dropdown className="w-full" selectedOptions={[selectedResponseType]} value={selectedResponseType.toUpperCase()} onOptionSelect={(_, { optionValue }) => { if (responseTypes.includes(optionValue as ResponseType)) set("responseType", optionValue as ResponseType); }} listbox={{ style: { maxHeight: "min(20rem, 40vh)", overflowY: "auto" } }}>{responseTypes.map((value) => <Option key={value} value={value} text={value.toUpperCase()}>{value.toUpperCase()}</Option>)}</Dropdown></Field><Field label={t("variant.automaticContent")}><div className="flex h-9 items-center"><Badge appearance="tint">{form.responseType === "file" && fileName ? t("variant.fileMime") : CONTENT_TYPES[form.responseType]}</Badge></div></Field></div>
      {form.responseType === "file" ? <div className="space-y-2"><label className="text-sm font-medium">{t("variant.responseFile")}</label><div className="flex flex-wrap items-center gap-2"><Button type="button" appearance="outline" onClick={() => document.getElementById("response-file")?.click()}><Upload />{t("variant.chooseFile")}</Button><span className="text-sm ">{fileName || t("variant.max5")}</span><input id="response-file" type="file" className="hidden" onChange={(event) => void upload(event.target.files?.[0])} /></div></div> : form.responseType !== "empty" ? <Field label={t("variant.responseBody")}><Textarea rows={12} className="w-full min-h-72 resize-y" style={{ minHeight: "18rem", resize: "vertical" }} value={form.responseBody} onChange={(event) => set("responseBody", event.target.value)} spellCheck={false} /></Field> : <p className="text-sm ">{t("variant.responseBodyEmpty")}</p>}
      <div className="space-y-2"><div className="flex items-center justify-between"><div><h3 className="text-sm font-medium">{t("variant.customResponse")}</h3></div><Button type="button" appearance="outline" size="small" onClick={() => setHeaderRows((rows) => [...rows, ["", ""]])}><Plus />{t("variant.addHeader")}</Button></div>
        {headerRows.map(([key, value], index) => <div className="flex min-w-0 gap-2" key={index}><Input className="min-w-0 flex-1" aria-label={t("variant.headerName")} placeholder="Cache-Control" value={key} onChange={(event) => setHeaderRows((rows) => rows.map((row, i) => i === index ? [event.target.value, row[1]] : row))} /><Input className="min-w-0 flex-1" aria-label={t("variant.headerValue")} placeholder={t("variant.headerValue")} value={value} onChange={(event) => setHeaderRows((rows) => rows.map((row, i) => i === index ? [row[0], event.target.value] : row))} /><Button type="button" appearance="subtle" size="medium" aria-label={t("variant.removeHeader")} onClick={() => setHeaderRows((rows) => rows.filter((_, i) => i !== index))}><Trash2 /></Button></div>)}
      </div>
    </div></Card>
    <div className="flex justify-end gap-2">{embedded ? <Button type="button" appearance="outline" onClick={onCancel}>{t("variant.cancel")}</Button> : <Link to={`/mocks/${endpointId}${returnQuery}`}><Button type="button" appearance="outline">{t("variant.cancel")}</Button></Link>}<Button type="submit" disabled={saving}><Save />{saving ? t("common.saving") : t("variant.saveResponse")}</Button></div>
  </form>;
}

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return <label className="block space-y-2.5"><span className="text-sm font-medium">{label}</span>{children}</label>;
}






