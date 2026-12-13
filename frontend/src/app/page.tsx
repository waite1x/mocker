import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { PulseRegular as Activity, ArrowRightRegular as ArrowRight, CodeRegular as Braces, WarningRegular as CircleAlert, AddRegular as Plus } from "@fluentui/react-icons";
import { api } from "@/lib/client-api";
import { appBasePath, mockPrefix } from "@/lib/utils";
import type { RequestLog } from "@/lib/mock-types";
import { PageHeading } from "@/components/page-heading";
import { MethodBadge } from "@/components/method-badge";
import { Badge } from "@fluentui/react-components";
import { Button } from "@fluentui/react-components";
import { Card, CardHeader, Text } from "@fluentui/react-components";
import { Table, TableBody, TableCell, TableHeaderCell as TableHead, TableHeader, TableRow } from "@fluentui/react-components";
import { usePreferences } from "@/lib/preferences";

type Dashboard = { endpoints: number; enabledEndpoints: number; variants: number; enabledVariants: number; requests: number; errors: number; recent: RequestLog[] };

export default function Home() {
  const { t, dateLocale, locale } = usePreferences();
  const [stats, setStats] = useState<Dashboard | null>(null);
  useEffect(() => { void api<Dashboard>("/api/dashboard").then(setStats).catch(() => setStats({ endpoints: 0, enabledEndpoints: 0, variants: 0, enabledVariants: 0, requests: 0, errors: 0, recent: [] })); }, []);
  if (!stats) return <div className="py-12 text-center text-sm ">{t("dashboard.loadingOverview")}</div>;
  const baseUrl = `${appBasePath()}${mockPrefix()}`;
  return <>
    <PageHeading title={t("common.overview")} actions={<Link to="/mocks/new"><Button><Plus />{t("common.newMock")}</Button></Link>} />
    <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <Stat title={t("dashboard.totalEndpoints")} value={stats.endpoints} icon={<Braces className="size-4 " />} locale={locale} />
      <Stat title={t("dashboard.totalRequests")} value={stats.requests} icon={<Activity className="size-4 " />} locale={locale} />
      <Stat title={t("dashboard.errorResponses")} value={stats.errors} icon={<CircleAlert className="size-4 " />} locale={locale} />
      <Card><CardHeader><Text size={300} weight="semibold">{t("common.mockService")}</Text></CardHeader><div><code className="break-all text-sm">{baseUrl}/...</code></div></Card>
    </div>
    <Card>
      <CardHeader><Text size={400} weight="semibold">{t("dashboard.recentRequests")}</Text><Link to="/requests"><Button appearance="subtle" size="small">{t("dashboard.viewAll")}<ArrowRight /></Button></Link></CardHeader>
      <div>
        {stats.recent.length ? <div className="overflow-x-auto"><Table><TableHeader><TableRow><TableHead>{t("common.requestMethod")}</TableHead><TableHead>{t("common.requestPath")}</TableHead><TableHead>{t("common.matchedRule")}</TableHead><TableHead>{t("dashboard.statusCode")}</TableHead><TableHead>{t("common.duration")}</TableHead><TableHead>{t("dashboard.time")}</TableHead></TableRow></TableHeader><TableBody>{stats.recent.map((log) => <TableRow key={log.id}><TableCell><MethodBadge method={log.method} /></TableCell><TableCell>{log.path}</TableCell><TableCell>{log.matchedRuleName ?? <span className="">{t("common.noMatch")}</span>}</TableCell><TableCell><Badge appearance={log.status >= 400 ? "filled" : "tint"} color={log.status >= 400 ? "danger" : "informative"}>{log.status}</Badge></TableCell><TableCell>{log.durationMs} ms</TableCell><TableCell>{new Date(log.createdAt).toLocaleString(dateLocale)}</TableCell></TableRow>)}</TableBody></Table></div> : <div className="flex flex-col items-center gap-2 py-12 text-center"><Activity className="size-8 " /><p className="font-medium">{t("dashboard.noRequests")}</p><Link to="/mocks"><Button appearance="outline">{t("dashboard.manageMock")}</Button></Link></div>}
      </div>
    </Card>
  </>;
}

function Stat({ title, value, icon, locale }: { title: string; value: number; icon: React.ReactNode; locale: string }) {
  return <Card><CardHeader><Text size={300} weight="semibold">{title}</Text>{icon}</CardHeader><div><div className="text-2xl font-semibold">{value.toLocaleString(locale)}</div></div></Card>;
}



