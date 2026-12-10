import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { Activity, ArrowRight, Braces, CircleAlert, Plus } from "lucide-react";
import { api } from "@/lib/client-api";
import { appBasePath, mockPrefix } from "@/lib/utils";
import type { RequestLog } from "@/lib/mock-types";
import { PageHeading } from "@/components/page-heading";
import { MethodBadge } from "@/components/method-badge";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { usePreferences } from "@/lib/preferences";

type Dashboard = { endpoints: number; enabledEndpoints: number; variants: number; enabledVariants: number; requests: number; errors: number; recent: RequestLog[] };

export default function Home() {
  const { t, dateLocale, locale } = usePreferences();
  const [stats, setStats] = useState<Dashboard | null>(null);
  useEffect(() => { void api<Dashboard>("/api/dashboard").then(setStats).catch(() => setStats({ endpoints: 0, enabledEndpoints: 0, variants: 0, enabledVariants: 0, requests: 0, errors: 0, recent: [] })); }, []);
  if (!stats) return <div className="py-12 text-center text-sm text-muted-foreground">{t("dashboard.loadingOverview")}</div>;
  const baseUrl = `${appBasePath()}${mockPrefix()}`;
  return <>
    <PageHeading title={t("common.overview")} description={t("dashboard.viewMock")} actions={<Button render={<Link to="/mocks/new" />}><Plus />{t("common.newMock")}</Button>} />
    <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <Stat title={t("dashboard.totalEndpoints")} value={stats.endpoints} detail={t("dashboard.endpointsEnabled", { enabled: stats.enabledEndpoints, variants: stats.variants })} icon={<Braces className="size-4 text-muted-foreground" />} locale={locale} />
      <Stat title={t("dashboard.totalRequests")} value={stats.requests} detail={t("dashboard.mostRecent")} icon={<Activity className="size-4 text-muted-foreground" />} locale={locale} />
      <Stat title={t("dashboard.errorResponses")} value={stats.errors} detail={t("dashboard.status400")} icon={<CircleAlert className="size-4 text-muted-foreground" />} locale={locale} />
      <Card><CardHeader className="pb-2"><CardTitle className="text-sm font-medium">{t("common.mockService")}</CardTitle></CardHeader><CardContent><code className="break-all text-sm">{baseUrl}/...</code><p className="mt-2 text-xs text-muted-foreground">{t("dashboard.pathsChecked")}</p></CardContent></Card>
    </div>
    <Card className="mt-6">
      <CardHeader className="flex flex-row items-center justify-between"><CardTitle className="text-base">{t("dashboard.recentRequests")}</CardTitle><Button variant="ghost" size="sm" render={<Link to="/requests" />}>{t("dashboard.viewAll")}<ArrowRight /></Button></CardHeader>
      <CardContent>
        {stats.recent.length ? <div className="overflow-x-auto"><Table><TableHeader><TableRow><TableHead>{t("common.requestMethod")}</TableHead><TableHead>{t("common.requestPath")}</TableHead><TableHead>{t("common.matchedRule")}</TableHead><TableHead>{t("dashboard.statusCode")}</TableHead><TableHead>{t("common.duration")}</TableHead><TableHead>{t("dashboard.time")}</TableHead></TableRow></TableHeader><TableBody>{stats.recent.map((log) => <TableRow key={log.id}><TableCell><MethodBadge method={log.method} /></TableCell><TableCell className="max-w-72 truncate font-mono text-xs">{log.path}</TableCell><TableCell className="max-w-48 truncate">{log.matchedRuleName ?? <span className="text-muted-foreground">{t("common.noMatch")}</span>}</TableCell><TableCell><Badge variant={log.status >= 400 ? "destructive" : "secondary"}>{log.status}</Badge></TableCell><TableCell>{log.durationMs} ms</TableCell><TableCell className="whitespace-nowrap text-muted-foreground">{new Date(log.createdAt).toLocaleString(dateLocale)}</TableCell></TableRow>)}</TableBody></Table></div> : <div className="flex flex-col items-center gap-2 py-12 text-center"><Activity className="size-8 text-muted-foreground" /><p className="font-medium">{t("dashboard.noRequests")}</p><p className="text-sm text-muted-foreground">{t("dashboard.requestsSent")}</p><Button variant="outline" render={<Link to="/mocks" />}>{t("dashboard.manageMock")}</Button></div>}
      </CardContent>
    </Card>
  </>;
}

function Stat({ title, value, detail, icon, locale }: { title: string; value: number; detail: string; icon: React.ReactNode; locale: string }) {
  return <Card><CardHeader className="flex flex-row items-center justify-between pb-2"><CardTitle className="text-sm font-medium">{title}</CardTitle>{icon}</CardHeader><CardContent><div className="text-2xl font-semibold">{value.toLocaleString(locale)}</div><p className="mt-1 text-xs text-muted-foreground">{detail}</p></CardContent></Card>;
}
