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
    catch (error) { toast.error(error instanceof Error ? error.message : t("加载接口失败")); }
  }
  useEffect(() => {
    if (!id) return;
    let active = true;
    api<{ data: MockEndpointDetail }>(`/api/endpoints/${id}`).then(({ data }) => { if (active) { setDetail(data); setForm({ name: data.name, description: data.description, enabled: data.enabled, method: data.method, path: data.path }); } })
      .catch((error) => { if (active) toast.error(error instanceof Error ? error.message : t("加载接口失败")); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [id]);

  async function save(event: React.FormEvent) {
    event.preventDefault(); setSaving(true);
    try {
      const response = await api<{ data: { id: string } }>(id ? `/api/endpoints/${id}` : "/api/endpoints", { method: id ? "PUT" : "POST", body: JSON.stringify(form) });
      toast.success(id ? t("接口信息已更新") : t("接口已创建"));
      if (!id) navigate(`/mocks/${response.data.id}`); else await reload();
    } catch (error) { toast.error(error instanceof Error ? error.message : t("保存失败")); }
    finally { setSaving(false); }
  }

  async function toggleEndpoint(enabled: boolean) {
    if (!id) { setForm((current) => ({ ...current, enabled })); return; }
    try { await api(`/api/endpoints/${id}/toggle`, { method: "PATCH", body: JSON.stringify({ enabled }) }); setForm((current) => ({ ...current, enabled })); if (detail) setDetail({ ...detail, enabled }); toast.success(enabled ? t("接口已启用") : t("接口已停用")); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("更新失败")); }
  }

  async function deleteEndpoint() {
    if (!id || !window.confirm(t("删除接口后，其下所有条件响应和请求匹配配置都会一起删除。继续吗？"))) return;
    try { await api(`/api/endpoints/${id}`, { method: "DELETE" }); toast.success(t("接口已删除")); navigate("/mocks"); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("删除失败")); }
  }

  async function toggleVariant(variant: MockVariantSummary, enabled: boolean) {
    try { await api(`/api/endpoints/${id}/variants/${variant.id}/toggle`, { method: "PATCH", body: JSON.stringify({ enabled }) }); await reload(); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("更新条件响应失败")); }
  }

  async function removeVariant(variant: MockVariantSummary) {
    if (!window.confirm(t("删除条件响应“{name}”？", { name: variant.name }))) return;
    try { await api(`/api/endpoints/${id}/variants/${variant.id}`, { method: "DELETE" }); toast.success(t("条件响应已删除")); await reload(); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("删除失败")); }
  }

  async function moveVariant(index: number, offset: number) {
    if (!detail) return;
    const variants = [...detail.variants]; const target = index + offset;
    if (target < 0 || target >= variants.length) return;
    [variants[index], variants[target]] = [variants[target], variants[index]];
    try { await api(`/api/endpoints/${id}/variants/reorder`, { method: "POST", body: JSON.stringify({ ids: variants.map((variant) => variant.id) }) }); await reload(); }
    catch (error) { toast.error(error instanceof Error ? error.message : t("调整优先级失败")); }
  }

  if (loading) return <div className="py-12 text-center text-sm text-muted-foreground">{t("正在加载接口…")}</div>;
  return <div className="space-y-6">
    <PageHeading title={id ? t("接口设置") : t("新建 API")} description={t("第一级定义唯一的请求方法和路径；条件与响应在下方单独管理。")} actions={<Button variant="outline" render={<Link to="/mocks" />}><ArrowLeft />{t("返回列表")}</Button>} />
    <form onSubmit={save}>
      <Card><CardHeader><CardTitle className="text-base">{t("第一级 · 请求接口")}</CardTitle><CardDescription>{t("每个请求方法和路径组合只能建立一个接口。相同接口的不同参数条件请添加为多个条件响应。")}</CardDescription></CardHeader><CardContent className="grid gap-4 sm:grid-cols-2">
        <Field label={t("接口名称")}><Input value={form.name} onChange={(event) => setForm((current) => ({ ...current, name: event.target.value }))} required maxLength={100} /></Field>
        <Field label={t("接口状态")}><div className="flex h-9 items-center gap-3"><Switch checked={form.enabled} onCheckedChange={(value) => void toggleEndpoint(value)} /><span className="text-sm text-muted-foreground">{t(form.enabled ? "已启用" : "已停用")}</span></div></Field>
        <Field label={t("请求方法")}><Select value={form.method} onValueChange={(method) => setForm((current) => ({ ...current, method: method as HttpMethod }))}><SelectTrigger className="w-full"><SelectValue /></SelectTrigger><SelectContent>{methods.map((method) => <SelectItem key={method} value={method}>{method}</SelectItem>)}</SelectContent></Select></Field>
        <Field label={t("请求路径")} hint={t("支持 :id、* 单段通配符和 ** 多段通配符。路径尾部斜线会自动忽略。")}><Input value={form.path} onChange={(event) => setForm((current) => ({ ...current, path: event.target.value }))} placeholder="/api/users/:id" required /></Field>
        <div className="sm:col-span-2"><Field label={t("描述（可选）")}><Input value={form.description} onChange={(event) => setForm((current) => ({ ...current, description: event.target.value }))} maxLength={500} placeholder={t("用途或联调说明")} /></Field></div>
        <div className="flex justify-between gap-2 sm:col-span-2"><div>{id && <Button type="button" variant="destructive" onClick={() => void deleteEndpoint()}><Trash2 />{t("删除接口")}</Button>}</div><Button type="submit" disabled={saving}><Save />{saving ? t("保存中…") : t("保存接口")}</Button></div>
      </CardContent></Card>
    </form>

    {id && detail && <Card><CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between"><div><CardTitle className="text-base">{t("第二级 · 条件响应")}</CardTitle><CardDescription>{t("同一接口下按顺序检查条件，使用第一条启用且匹配的响应。")}</CardDescription></div><Button render={<Link to={`/mocks/${id}/variants/new`} />}><Plus />{t("添加条件响应")}</Button></CardHeader><CardContent>
      {!detail.variants.length ? <div className="rounded-md border border-dashed p-8 text-center"><p className="font-medium">{t("这个接口还没有条件响应")}</p><p className="mt-1 text-sm text-muted-foreground">{t("添加一个响应后，接口即可返回 Mock 内容。")}</p><Button className="mt-4" render={<Link to={`/mocks/${id}/variants/new`} />}><Plus />{t("添加第一个响应")}</Button></div> : <div className="overflow-x-auto rounded-md border"><Table><TableHeader><TableRow><TableHead className="w-16">{t("顺序")}</TableHead><TableHead>{t("条件响应")}</TableHead><TableHead>{t("匹配条件")}</TableHead><TableHead>{t("响应")}</TableHead><TableHead>{t("状态")}</TableHead><TableHead className="w-40" /></TableRow></TableHeader><TableBody>{detail.variants.map((variant, index) => <TableRow key={variant.id}>
        <TableCell><div className="flex items-center gap-1"><Button type="button" variant="ghost" size="icon-xs" aria-label={t("上移")} disabled={index === 0} onClick={() => void moveVariant(index, -1)}><ArrowUp /></Button><Button type="button" variant="ghost" size="icon-xs" aria-label={t("下移")} disabled={index === detail.variants.length - 1} onClick={() => void moveVariant(index, 1)}><ArrowDown /></Button></div></TableCell>
        <TableCell><Link to={`/mocks/${id}/variants/${variant.id}`} className="font-medium hover:underline">{variant.name}</Link>{index === 0 && variant.enabled && <Badge className="ml-2" variant="secondary">{t("优先")}</Badge>}</TableCell>
        <TableCell className="max-w-64 text-xs text-muted-foreground">{summarizeConditions(variant, t)}</TableCell><TableCell><Badge variant="outline">{variant.responseType.toUpperCase()}</Badge><span className="ml-2 text-xs text-muted-foreground">{variant.status}</span></TableCell>
        <TableCell><Switch checked={variant.enabled} onCheckedChange={(value) => void toggleVariant(variant, value)} aria-label={`${variant.enabled ? "停用" : "启用"} ${variant.name}`} /></TableCell>
        <TableCell><div className="flex items-center justify-end gap-1"><Button type="button" variant="outline" size="sm" render={<Link to={`/mocks/${id}/variants/${variant.id}`} />}>{t("编辑")}</Button><Button type="button" variant="ghost" size="icon-sm" aria-label={t("删除条件响应")} onClick={() => void removeVariant(variant)}><Trash2 /></Button></div></TableCell>
      </TableRow>)}</TableBody></Table></div>}
      <p className="mt-3 text-xs text-muted-foreground">{t("接口入口：")}<code>{form.method} {form.path}</code> {t("· 同一路径的多个条件响应依次匹配。")}</p>
    </CardContent></Card>}
  </div>;
}

function Field({ label, hint, children }: { label: string; hint?: string; children: React.ReactNode }) {
  return <label className="block space-y-1.5"><span className="text-sm font-medium">{label}</span>{children}{hint && <span className="block text-xs text-muted-foreground">{hint}</span>}</label>;
}

function summarizeConditions(variant: MockVariantSummary, t: (message: string) => string) {
  const count = variant.query.length + variant.headers.length + variant.body.length;
  if (!count) return t("无条件（默认响应）");
  const parts = [variant.query.length && `Query ${variant.query.length}`, variant.headers.length && `Header ${variant.headers.length}`, variant.body.length && `Body ${variant.body.length}`].filter(Boolean);
  return parts.join(" · ");
}
