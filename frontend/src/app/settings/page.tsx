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
    ["PORT", runtime.PORT, t("settings.listeningPort")],
    ["HOSTNAME", runtime.HOSTNAME, t("settings.listeningAddress")],
    ["MOCK_API_PREFIX", runtime.MOCK_API_PREFIX, t("settings.mockRequest")],
    ["NEXT_PUBLIC_BASE_PATH", runtime.NEXT_PUBLIC_BASE_PATH || t("settings.rootPath"), t("settings.basePath")],
    ["DATABASE_PATH", runtime.DATABASE_PATH, t("settings.sqliteFile")],
  ];
  return <>
    <PageHeading title={t("common.settings")} description={t("settings.viewService")} />
    <Card><CardHeader><CardTitle className="text-base">{t("settings.runtime")}</CardTitle><CardDescription>{t("settings.valuesRead")}</CardDescription></CardHeader><CardContent><div className="overflow-x-auto"><Table><TableHeader><TableRow><TableHead>{t("settings.variable")}</TableHead><TableHead>{t("settings.currentValue")}</TableHead><TableHead>{t("settings.description")}</TableHead></TableRow></TableHeader><TableBody>{config.map(([key, value, description]) => <TableRow key={key}><TableCell><code className="text-xs">{key}</code></TableCell><TableCell><Badge variant="secondary" className="max-w-72 truncate font-mono">{value}</Badge></TableCell><TableCell className="text-sm text-muted-foreground">{description}</TableCell></TableRow>)}</TableBody></Table></div></CardContent></Card>
    <Card className="mt-5"><CardHeader><CardTitle className="text-base">{t("settings.mockEndpoint")}</CardTitle><CardDescription>{t("settings.requestsNot")}</CardDescription></CardHeader><CardContent className="space-y-4">
      <div className="rounded-md border p-3"><p className="mb-1 text-xs text-muted-foreground">{t("settings.serviceUrl")}</p><code className="break-all text-sm">{root}/...</code></div>
      <div className="rounded-md border p-3"><p className="mb-1 text-xs text-muted-foreground">{t("settings.example")}</p><pre className="overflow-x-auto text-xs">{`curl -i "http://localhost:${runtime.PORT}${root}/users/42?locale=zh" \\\n  -H "Accept: application/json"`}</pre></div>
      <div className="overflow-x-auto rounded-md border"><Table><TableHeader><TableRow><TableHead>{t("common.endpoint")}</TableHead><TableHead>{t("common.requestMethod")}</TableHead><TableHead>{t("settings.purpose")}</TableHead></TableRow></TableHeader><TableBody>
        <ApiRow path="/api/endpoints" method="GET / POST" text={t("settings.listSearch")} />
        <ApiRow path="/api/endpoints/:id" method="GET / PUT / DELETE" text={t("settings.readUpdate")} />
        <ApiRow path="/api/folders" method="GET / POST" text={t("settings.folderListCreate")} />
        <ApiRow path="/api/folders/:id" method="PUT / DELETE" text={t("settings.folderRenameDelete")} />
        <ApiRow path="/api/tree" method="GET" text={t("settings.apiTree")} />
        <ApiRow path="/api/endpoints/:id/variants" method="POST" text={t("settings.addConditional")} />
        <ApiRow path="/api/endpoints/:id/variants/:variantId" method="GET / PUT / DELETE" text={t("settings.readUpdateDelete")} />
        <ApiRow path="/api/endpoints/:id/variants/reorder" method="POST" text={t("settings.reorderResponse")} />
        <ApiRow path="/api/endpoints/export" method="GET" text={t("settings.exportEndpoints")} />
        <ApiRow path="/api/endpoints/import" method="POST" text={t("settings.importJson")} />
        <ApiRow path="/api/requests" method="GET / DELETE" text={t("settings.pageThrough")} />
        <ApiRow path="/api/dashboard" method="GET" text={t("settings.dashboardStats")} />
        <ApiRow path="/api/health" method="GET" text={t("settings.checkService")} />
      </TableBody></Table></div>
      <p className="text-xs text-muted-foreground">{t("settings.pathsSupport")}</p>
    </CardContent></Card>
    <Card className="mt-5"><CardHeader><CardTitle className="text-base">{t("settings.envExample")}</CardTitle></CardHeader><CardContent><pre className="overflow-x-auto rounded-md bg-muted p-4 text-xs">{`PORT=3000\nHOSTNAME=0.0.0.0\nMOCK_API_PREFIX=/mock\nVITE_BASE_PATH=\nDATABASE_PATH=data/mock-api.sqlite`}</pre><p className="mt-3 text-xs text-muted-foreground">{t("settings.noLogin")}</p></CardContent></Card>
  </>;
}

function ApiRow({ path, method, text }: { path: string; method: string; text: string }) {
  return <TableRow><TableCell><code className="text-xs">{path}</code></TableCell><TableCell className="whitespace-nowrap"><Badge variant="outline">{method}</Badge></TableCell><TableCell className="text-sm text-muted-foreground">{text}</TableCell></TableRow>;
}
