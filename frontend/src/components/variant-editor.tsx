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
      } catch (error) { if (active) toast.error(error instanceof Error ? error.message : t("加载条件响应失败")); }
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
      toast.success(variantId ? t("条件响应已更新") : t("条件响应已添加")); navigate(`/mocks/${endpointId}`);
    } catch (error) { toast.error(error instanceof Error ? error.message : t("保存失败")); }
    finally { setSaving(false); }
  }

  async function upload(file?: File) {
    if (!file) return;
    if (file.size > 5 * 1024 * 1024) { toast.error(t("文件大小不能超过 5 MB")); return; }
    const bytes = new Uint8Array(await file.arrayBuffer()); let binary = "";
    for (let offset = 0; offset < bytes.length; offset += 0x8000) binary += String.fromCharCode(...bytes.subarray(offset, offset + 0x8000));
    set("responseBody", JSON.stringify({ name: file.name, mimeType: file.type || "application/octet-stream", data: btoa(binary) })); setFileName(file.name);
  }

  if (loading) return <div className="py-12 text-center text-sm text-muted-foreground">{t("正在加载条件响应…")}</div>;
  if (!endpoint) return <div className="py-12 text-center"><p className="font-medium">{t("找不到父级 API")}</p><Button className="mt-4" variant="outline" render={<Link to="/mocks" />}>{t("返回列表")}</Button></div>;

  return <form onSubmit={save} className="space-y-5">
    <PageHeading title={variantId ? t("编辑条件响应") : t("添加条件响应")} description={t("第二级设置匹配条件以及命中后的响应内容。")} actions={<Button variant="outline" render={<Link to={`/mocks/${endpointId}`} />}><ArrowLeft />{t("返回接口")}</Button>} />
    <Card><CardHeader><CardTitle className="text-base">{t("所属接口")}</CardTitle><CardDescription>{t("请求方法和路径在第一级接口中定义，这里只配置条件和响应。")}</CardDescription></CardHeader><CardContent className="flex flex-wrap items-center gap-3"><Badge variant="outline" className="font-mono">{endpoint.method}</Badge><code className="text-sm">{endpoint.path}</code><span className="text-sm text-muted-foreground">{endpoint.name}</span></CardContent></Card>
    <Card><CardHeader><CardTitle className="text-base">{t("条件响应信息")}</CardTitle><CardDescription>{t("同一组内所有条件都要满足；无条件时作为默认响应。按接口页的优先级顺序检查。")}</CardDescription></CardHeader><CardContent className="grid gap-4 sm:grid-cols-2">
      <Field label={t("条件响应名称")}><Input value={form.name} onChange={(event) => set("name", event.target.value)} required maxLength={100} /></Field>
      <Field label={t("启用状态")}><div className="flex h-9 items-center gap-3"><Switch checked={form.enabled} onCheckedChange={(value) => set("enabled", value)} /><span className="text-sm text-muted-foreground">{t(form.enabled ? "参与匹配" : "停用")}</span></div></Field>
    </CardContent></Card>

    <Card><CardHeader><CardTitle className="text-base">{t("请求参数匹配")}</CardTitle><CardDescription>{t("Query 和 Header 可以设置精确值、包含、正则或存在；JSON/XML Body 支持字段路径匹配。")}</CardDescription></CardHeader><CardContent className="space-y-6">
      <ConditionsEditor title={t("查询参数")} help={t("按 URL 查询参数名称匹配。")} value={form.query} onChange={(value) => set("query", value)} keyPlaceholder={t("参数名，例如 page")} />
      <ConditionsEditor title={t("请求 Header")} help={t("Header 名称不区分大小写。")} value={form.headers} onChange={(value) => set("headers", value)} keyPlaceholder={t("Header，例如 x-tenant")} />
      <div className="space-y-3"><div className="flex flex-wrap items-center gap-3"><div><h3 className="text-sm font-medium">{t("请求 Body 字段")}</h3><p className="text-xs text-muted-foreground">{t("可不设置，或添加多个字段条件。")}</p></div><Select value={form.bodyFormat} onValueChange={(value) => set("bodyFormat", value as "json" | "xml")}><SelectTrigger className="w-28"><SelectValue /></SelectTrigger><SelectContent><SelectItem value="json">JSON</SelectItem><SelectItem value="xml">XML</SelectItem></SelectContent></Select></div>
        <p className="text-xs text-muted-foreground">JSON：$.user.id、$.items[*].sku。XML：order.id、order.item[0].@_sku。</p>
        <ConditionsEditor title={t("Body 条件")} value={form.body} onChange={(value) => set("body", value)} keyPlaceholder={form.bodyFormat === "json" ? "$.user.id" : "order.id"} />
      </div>
    </CardContent></Card>

    <Card><CardHeader><CardTitle className="text-base">{t("命中后的响应")}</CardTitle><CardDescription>{t("JSON/XML 会在保存前校验格式；Content-Type 默认根据类型自动设置。")}</CardDescription></CardHeader><CardContent className="space-y-4">
      <div className="grid gap-4 sm:grid-cols-3"><Field label={t("HTTP 状态码")}><Input type="number" min={200} max={599} value={form.status} onChange={(event) => set("status", Number(event.target.value))} required /></Field><Field label={t("响应类型")}><Select value={form.responseType} onValueChange={(value) => set("responseType", value as ResponseType)}><SelectTrigger className="w-full"><SelectValue /></SelectTrigger><SelectContent>{responseTypes.map((value) => <SelectItem key={value} value={value}>{value.toUpperCase()}</SelectItem>)}</SelectContent></Select></Field><Field label={t("自动 Content-Type")}><div className="flex h-9 items-center"><Badge variant="secondary" className="font-mono">{form.responseType === "file" && fileName ? t("文件 MIME 类型") : CONTENT_TYPES[form.responseType]}</Badge></div></Field></div>
      {form.responseType === "file" ? <div className="space-y-2"><label className="text-sm font-medium">{t("响应文件")}</label><div className="flex flex-wrap items-center gap-2"><Button type="button" variant="outline" onClick={() => document.getElementById("response-file")?.click()}><Upload />{t("选择文件")}</Button><span className="text-sm text-muted-foreground">{fileName || t("最大 5 MB，文件保存在 SQLite 中")}</span><input id="response-file" type="file" className="hidden" onChange={(event) => void upload(event.target.files?.[0])} /></div></div> : form.responseType !== "empty" ? <Field label={t("响应体")}><Textarea className="min-h-56 font-mono text-sm" value={form.responseBody} onChange={(event) => set("responseBody", event.target.value)} spellCheck={false} /></Field> : <p className="text-sm text-muted-foreground">{t("响应体为空。")}</p>}
      <div className="space-y-2"><div className="flex items-center justify-between"><div><h3 className="text-sm font-medium">{t("自定义响应 Header")}</h3><p className="text-xs text-muted-foreground">{t("可覆盖自动 Content-Type。")}</p></div><Button type="button" variant="outline" size="sm" onClick={() => setHeaderRows((rows) => [...rows, ["", ""]])}><Plus />{t("添加 Header")}</Button></div>
        {headerRows.map(([key, value], index) => <div className="flex gap-2" key={index}><Input aria-label={t("Header 名称")} placeholder="Cache-Control" value={key} onChange={(event) => setHeaderRows((rows) => rows.map((row, i) => i === index ? [event.target.value, row[1]] : row))} /><Input aria-label={t("Header 值")} placeholder={t("Header 值")} value={value} onChange={(event) => setHeaderRows((rows) => rows.map((row, i) => i === index ? [row[0], event.target.value] : row))} /><Button type="button" variant="ghost" size="icon" aria-label={t("删除 Header")} onClick={() => setHeaderRows((rows) => rows.filter((_, i) => i !== index))}><Trash2 /></Button></div>)}
      </div>
    </CardContent></Card>
    <div className="flex justify-end gap-2"><Button type="button" variant="outline" render={<Link to={`/mocks/${endpointId}`} />}>{t("取消")}</Button><Button type="submit" disabled={saving}><Save />{saving ? t("保存中…") : t("保存条件响应")}</Button></div>
  </form>;
}

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return <label className="block space-y-1.5"><span className="text-sm font-medium">{label}</span>{children}</label>;
}
