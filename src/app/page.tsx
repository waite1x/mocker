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

type Dashboard = { endpoints: number; enabledEndpoints: number; variants: number; enabledVariants: number; requests: number; errors: number; recent: RequestLog[] };

export default function Home() {
  const [stats, setStats] = useState<Dashboard | null>(null);
  useEffect(() => { void api<Dashboard>("/api/dashboard").then(setStats).catch(() => setStats({ endpoints: 0, enabledEndpoints: 0, variants: 0, enabledVariants: 0, requests: 0, errors: 0, recent: [] })); }, []);
  if (!stats) return <div className="py-12 text-center text-sm text-muted-foreground">正在加载总览…</div>;
  const baseUrl = `${appBasePath()}${mockPrefix()}`;
  return <>
    <PageHeading title="总览" description="查看 Mock 服务运行情况和最近收到的请求。" actions={<Button render={<Link to="/mocks/new" />}><Plus />新建 Mock API</Button>} />
    <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <Stat title="API 接口总数" value={stats.endpoints} detail={`${stats.enabledEndpoints} 个接口已启用 · ${stats.variants} 条条件响应`} icon={<Braces className="size-4 text-muted-foreground" />} />
      <Stat title="累计请求" value={stats.requests} detail="最近 5,000 条请求记录" icon={<Activity className="size-4 text-muted-foreground" />} />
      <Stat title="错误响应" value={stats.errors} detail="状态码 ≥ 400" icon={<CircleAlert className="size-4 text-muted-foreground" />} />
      <Card><CardHeader className="pb-2"><CardTitle className="text-sm font-medium">Mock 服务入口</CardTitle></CardHeader><CardContent><code className="break-all text-sm">{baseUrl}/...</code><p className="mt-2 text-xs text-muted-foreground">按接口创建顺序匹配路径，接口内按条件响应顺序检查</p></CardContent></Card>
    </div>
    <Card className="mt-6">
      <CardHeader className="flex flex-row items-center justify-between"><CardTitle className="text-base">最近请求</CardTitle><Button variant="ghost" size="sm" render={<Link to="/requests" />}>查看全部<ArrowRight /></Button></CardHeader>
      <CardContent>
        {stats.recent.length ? <div className="overflow-x-auto"><Table><TableHeader><TableRow><TableHead>方法</TableHead><TableHead>请求路径</TableHead><TableHead>匹配规则</TableHead><TableHead>状态码</TableHead><TableHead>耗时</TableHead><TableHead>时间</TableHead></TableRow></TableHeader><TableBody>{stats.recent.map((log) => <TableRow key={log.id}><TableCell><MethodBadge method={log.method} /></TableCell><TableCell className="max-w-72 truncate font-mono text-xs">{log.path}</TableCell><TableCell className="max-w-48 truncate">{log.matchedRuleName ?? <span className="text-muted-foreground">未匹配</span>}</TableCell><TableCell><Badge variant={log.status >= 400 ? "destructive" : "secondary"}>{log.status}</Badge></TableCell><TableCell>{log.durationMs} ms</TableCell><TableCell className="whitespace-nowrap text-muted-foreground">{new Date(log.createdAt).toLocaleString("zh-CN")}</TableCell></TableRow>)}</TableBody></Table></div> : <div className="flex flex-col items-center gap-2 py-12 text-center"><Activity className="size-8 text-muted-foreground" /><p className="font-medium">还没有请求记录</p><p className="text-sm text-muted-foreground">通过 Mock 入口发送请求后，记录会显示在这里。</p><Button variant="outline" render={<Link to="/mocks" />}>管理 Mock API</Button></div>}
      </CardContent>
    </Card>
  </>;
}

function Stat({ title, value, detail, icon }: { title: string; value: number; detail: string; icon: React.ReactNode }) {
  return <Card><CardHeader className="flex flex-row items-center justify-between pb-2"><CardTitle className="text-sm font-medium">{title}</CardTitle>{icon}</CardHeader><CardContent><div className="text-2xl font-semibold">{value.toLocaleString("zh-CN")}</div><p className="mt-1 text-xs text-muted-foreground">{detail}</p></CardContent></Card>;
}
