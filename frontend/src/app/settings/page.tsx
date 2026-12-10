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
    ["PORT", runtime.PORT, t("listeningPortReadAtStartup")],
    ["HOSTNAME", runtime.HOSTNAME, t("listeningAddressContainersUsuallyUse0000")],
    ["MOCK_API_PREFIX", runtime.MOCK_API_PREFIX, t("mockRequestPrefix")],
    ["NEXT_PUBLIC_BASE_PATH", runtime.NEXT_PUBLIC_BASE_PATH || t("rootPath"), t("applicationSubpathConfiguredWhenBuildingTheFrontend")],
    ["DATABASE_PATH", runtime.DATABASE_PATH, t("sqliteFilePathRelativePathsUseTheApplicationWorkingDirectory")],
  ];
  return <>
    <PageHeading title={t("settings")} description={t("viewServiceURLsEnvironmentVariablesAndAvailableAPIsVariablesAreSuppliedAtDeployment")} />
    <Card><CardHeader><CardTitle className="text-base">{t("runtimeConfiguration")}</CardTitle><CardDescription>{t("valuesReadByTheCurrentProcessRestartTheServiceAfterChangingVariables")}</CardDescription></CardHeader><CardContent><div className="overflow-x-auto"><Table><TableHeader><TableRow><TableHead>{t("variable")}</TableHead><TableHead>{t("currentValue")}</TableHead><TableHead>{t("description")}</TableHead></TableRow></TableHeader><TableBody>{config.map(([key, value, description]) => <TableRow key={key}><TableCell><code className="text-xs">{key}</code></TableCell><TableCell><Badge variant="secondary" className="max-w-72 truncate font-mono">{value}</Badge></TableCell><TableCell className="text-sm text-muted-foreground">{description}</TableCell></TableRow>)}</TableBody></Table></div></CardContent></Card>
    <Card className="mt-5"><CardHeader><CardTitle className="text-base">{t("mockEndpoint")}</CardTitle><CardDescription>{t("requestsNotUsedByTheManagementUIOrAPIAreMatchedByMethodPathAndConditions")}</CardDescription></CardHeader><CardContent className="space-y-4">
      <div className="rounded-md border p-3"><p className="mb-1 text-xs text-muted-foreground">{t("serviceURL")}</p><code className="break-all text-sm">{root}/...</code></div>
      <div className="rounded-md border p-3"><p className="mb-1 text-xs text-muted-foreground">{t("example")}</p><pre className="overflow-x-auto text-xs">{`curl -i "http://localhost:${runtime.PORT}${root}/users/42?locale=zh" \\\n  -H "Accept: application/json"`}</pre></div>
      <div className="overflow-x-auto rounded-md border"><Table><TableHeader><TableRow><TableHead>{t("endpoint")}</TableHead><TableHead>{t("requestMethod")}</TableHead><TableHead>{t("purpose")}</TableHead></TableRow></TableHeader><TableBody>
        <ApiRow path="/api/endpoints" method="GET / POST" text={t("listSearchOrCreateAnEndpointWithAUniqueMethodAndPath")} />
        <ApiRow path="/api/endpoints/:id" method="GET / PUT / DELETE" text={t("readUpdateOrDeleteAnEndpoint")} />
        <ApiRow path="/api/endpoints/:id/variants" method="POST" text={t("addAConditionalResponseAndHeadersToAnEndpoint")} />
        <ApiRow path="/api/endpoints/:id/variants/:variantId" method="GET / PUT / DELETE" text={t("readUpdateOrDeleteAResponseVariant")} />
        <ApiRow path="/api/endpoints/:id/variants/reorder" method="POST" text={t("reorderResponseVariantsUsingAnIdsArray")} />
        <ApiRow path="/api/endpoints/export" method="GET" text={t("exportEndpointsAndAllTheirResponseVariants")} />
        <ApiRow path="/api/endpoints/import" method="POST" text={t("importAJSONCollectionOfEndpointsAndResponseVariants")} />
        <ApiRow path="/api/requests" method="GET / DELETE" text={t("pageThroughRequestLogsOrClearThem")} />
        <ApiRow path="/api/dashboard" method="GET" text={t("dashboardStatisticsAndRecentRequests")} />
        <ApiRow path="/api/health" method="GET" text={t("checkServiceAndSQLiteAvailability")} />
      </TableBody></Table></div>
      <p className="text-xs text-muted-foreground">{t("pathsSupportLiteralsParametersForOneSegmentAndForMultipleSegmentsRequestBodiesAreLimitedTo1MBAndResponseFilesTo5MBUnmatchedRequestsReturn404AndAppearInTheLogs")}</p>
    </CardContent></Card>
    <Card className="mt-5"><CardHeader><CardTitle className="text-base">{t("environmentVariableExample")}</CardTitle></CardHeader><CardContent><pre className="overflow-x-auto rounded-md bg-muted p-4 text-xs">{`PORT=3000\nHOSTNAME=0.0.0.0\nMOCK_API_PREFIX=/mock\nVITE_BASE_PATH=\nDATABASE_PATH=data/mock-api.sqlite`}</pre><p className="mt-3 text-xs text-muted-foreground">{t("noLoginIsRequiredTheManagementAPIIsAvailableToUsersWhoCanAccessThisService")}</p></CardContent></Card>
  </>;
}

function ApiRow({ path, method, text }: { path: string; method: string; text: string }) {
  return <TableRow><TableCell><code className="text-xs">{path}</code></TableCell><TableCell className="whitespace-nowrap"><Badge variant="outline">{method}</Badge></TableCell><TableCell className="text-sm text-muted-foreground">{text}</TableCell></TableRow>;
}
