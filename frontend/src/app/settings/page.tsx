import { useEffect, useState } from "react";
import { api } from "@/lib/client-api";
import { appBasePath, mockPrefix } from "@/lib/utils";
import { PageHeading } from "@/components/page-heading";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { usePreferences } from "@/lib/preferences";

type Config = { PORT: string; HOSTNAME: string; MOCK_API_PREFIX: string; NEXT_PUBLIC_BASE_PATH: string; DATABASE_PATH: string };

export default function SettingsPage() {
  const { t } = usePreferences();
  const [runtime, setRuntime] = useState<Config>({ PORT: "3000", HOSTNAME: "0.0.0.0", MOCK_API_PREFIX: mockPrefix(), NEXT_PUBLIC_BASE_PATH: appBasePath(), DATABASE_PATH: "data/mock-api.sqlite" });
  useEffect(() => { void api<Config>("/api/config").then(setRuntime).catch(() => undefined); }, []);
  const root = `${appBasePath()}${mockPrefix()}`;
  const config = [
    ["PORT", runtime.PORT, t("服务监听端口，启动时读取。")],
    ["HOSTNAME", runtime.HOSTNAME, t("服务监听地址；容器部署通常使用 0.0.0.0。")],
    ["MOCK_API_PREFIX", runtime.MOCK_API_PREFIX, t("Mock 请求前缀。")],
    ["NEXT_PUBLIC_BASE_PATH", runtime.NEXT_PUBLIC_BASE_PATH || t("（根路径）"), t("应用部署子路径。前端打包时配置。")],
    ["DATABASE_PATH", runtime.DATABASE_PATH, t("SQLite 文件位置。相对路径以应用工作目录为基准。")],
  ];
  return <>
    <PageHeading title={t("服务设置")} description={t("查看服务入口、环境变量和可用 API。环境变量通过部署配置注入。")} />
    <Card><CardHeader><CardTitle className="text-base">{t("运行配置")}</CardTitle><CardDescription>{t("当前进程读取到的配置值。修改环境变量后重启服务。")}</CardDescription></CardHeader><CardContent><div className="overflow-x-auto"><Table><TableHeader><TableRow><TableHead>{t("变量")}</TableHead><TableHead>{t("当前值")}</TableHead><TableHead>{t("说明")}</TableHead></TableRow></TableHeader><TableBody>{config.map(([key, value, description]) => <TableRow key={key}><TableCell><code className="text-xs">{key}</code></TableCell><TableCell><Badge variant="secondary" className="max-w-72 truncate font-mono">{value}</Badge></TableCell><TableCell className="text-sm text-muted-foreground">{description}</TableCell></TableRow>)}</TableBody></Table></div></CardContent></Card>
    <Card className="mt-5"><CardHeader><CardTitle className="text-base">{t("Mock 请求入口")}</CardTitle><CardDescription>{t("所有未被管理界面或管理 API 占用的请求会根据方法、路径和条件匹配规则。")}</CardDescription></CardHeader><CardContent className="space-y-4">
      <div className="rounded-md border p-3"><p className="mb-1 text-xs text-muted-foreground">{t("服务地址")}</p><code className="break-all text-sm">{root}/...</code></div>
      <div className="rounded-md border p-3"><p className="mb-1 text-xs text-muted-foreground">{t("示例")}</p><pre className="overflow-x-auto text-xs">{`curl -i "http://localhost:${runtime.PORT}${root}/users/42?locale=zh" \\\n  -H "Accept: application/json"`}</pre></div>
      <div className="overflow-x-auto rounded-md border"><Table><TableHeader><TableRow><TableHead>{t("接口")}</TableHead><TableHead>{t("方法")}</TableHead><TableHead>{t("用途")}</TableHead></TableRow></TableHeader><TableBody>
        <ApiRow path="/api/endpoints" method="GET / POST" text={t("搜索列表或创建唯一的请求方法 + 路径接口。")} />
        <ApiRow path="/api/endpoints/:id" method="GET / PUT / DELETE" text={t("读取、更新或删除接口。")} />
        <ApiRow path="/api/endpoints/:id/variants" method="POST" text={t("给接口添加一条独立的条件响应和 Header。")} />
        <ApiRow path="/api/endpoints/:id/variants/:variantId" method="GET / PUT / DELETE" text={t("读取、更新或删除条件响应。")} />
        <ApiRow path="/api/endpoints/:id/variants/reorder" method="POST" text={t("按 ids 数组调整条件响应优先级。")} />
        <ApiRow path="/api/endpoints/export" method="GET" text={t("导出接口及其全部条件响应。")} />
        <ApiRow path="/api/endpoints/import" method="POST" text={t("导入接口和条件响应 JSON 集合。")} />
        <ApiRow path="/api/requests" method="GET / DELETE" text={t("分页查看请求记录或清空记录。")} />
        <ApiRow path="/api/dashboard" method="GET" text={t("总览统计和最近请求。")} />
        <ApiRow path="/api/health" method="GET" text={t("服务与 SQLite 可用性检查。")} />
      </TableBody></Table></div>
      <p className="text-xs text-muted-foreground">{t("匹配路径支持静态路径、:参数、* 单段通配符和 ** 多段通配符。请求 Body 最大 1 MB，响应文件最大 5 MB。未匹配请求返回 404，并记录在请求列表。")}</p>
    </CardContent></Card>
    <Card className="mt-5"><CardHeader><CardTitle className="text-base">{t("环境变量示例")}</CardTitle></CardHeader><CardContent><pre className="overflow-x-auto rounded-md bg-muted p-4 text-xs">{`PORT=3000\nHOSTNAME=0.0.0.0\nMOCK_API_PREFIX=/mock\nVITE_BASE_PATH=\nDATABASE_PATH=data/mock-api.sqlite`}</pre><p className="mt-3 text-xs text-muted-foreground">{t("无需登录。管理 API 对当前服务可访问范围内的用户开放。")}</p></CardContent></Card>
  </>;
}

function ApiRow({ path, method, text }: { path: string; method: string; text: string }) {
  return <TableRow><TableCell><code className="text-xs">{path}</code></TableCell><TableCell className="whitespace-nowrap"><Badge variant="outline">{method}</Badge></TableCell><TableCell className="text-sm text-muted-foreground">{text}</TableCell></TableRow>;
}
