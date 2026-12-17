import { Button, Card, Group, Text, Table, Badge } from "@mantine/core";
import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import {
  Activity,
  ArrowRight,
  Braces,
  CircleAlert,
  Plus,
} from "lucide-react";
import { api } from "@/lib/client-api";
import { appBasePath, mockPrefix } from "@/lib/utils";
import type { RequestLog } from "@/lib/mock-types";
import { PageHeading } from "@/components/page-heading";
import { MethodBadge } from "@/components/method-badge";
import { usePreferences } from "@/lib/preferences";

type Dashboard = {
  endpoints: number;
  enabledEndpoints: number;
  variants: number;
  enabledVariants: number;
  requests: number;
  errors: number;
  recent: RequestLog[];
};

export default function Home() {
  const { t, dateLocale, locale } = usePreferences();
  const [stats, setStats] = useState<Dashboard | null>(null);
  useEffect(() => {
    void api<Dashboard>("/api/dashboard")
      .then(setStats)
      .catch(() =>
        setStats({
          endpoints: 0,
          enabledEndpoints: 0,
          variants: 0,
          enabledVariants: 0,
          requests: 0,
          errors: 0,
          recent: [],
        }),
      );
  }, []);
  if (!stats) return <div className="py-12 text-center text-sm ">{t("dashboard.loadingOverview")}</div>;
  const baseUrl = `${appBasePath()}${mockPrefix()}`;
  return (
    <>
      <PageHeading
        title={t("common.overview")}
        actions={
          <Button component={Link} to="/mocks/new" leftSection={<Plus size={16} />}>
            {t("common.newMock")}
          </Button>
        }
      />
      <div className="mb-6 grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <Stat
          title={t("dashboard.totalEndpoints")}
          value={stats.endpoints}
          icon={<Braces size={16} />}
          locale={locale}
        />
        <Stat
          title={t("dashboard.totalRequests")}
          value={stats.requests}
          icon={<Activity size={16} />}
          locale={locale}
        />
        <Stat
          title={t("dashboard.errorResponses")}
          value={stats.errors}
          icon={<CircleAlert size={16} />}
          locale={locale}
        />
        <Card withBorder>
          <Group justify="space-between" mb="md">
            <Text size="sm" fw={500}>
              {t("common.mockService")}
            </Text>
          </Group>
          <div>
            <code className="break-all text-sm">{baseUrl}/...</code>
          </div>
        </Card>
      </div>
      <Card withBorder>
        <Group justify="space-between" mb="md">
          <Text fw={600}>{t("dashboard.recentRequests")}</Text>
          <Button component={Link} to="/requests" variant="subtle" size="xs">
            {t("dashboard.viewAll")}
            <ArrowRight size={16} />
          </Button>
        </Group>
        <div>
          {stats.recent.length ? (
            <div className="overflow-x-auto">
              <Table highlightOnHover verticalSpacing="sm" miw={720}>
                <Table.Thead>
                  <Table.Tr>
                    <Table.Th>{t("common.requestMethod")}</Table.Th>
                    <Table.Th>{t("common.requestPath")}</Table.Th>
                    <Table.Th>{t("common.matchedRule")}</Table.Th>
                    <Table.Th>{t("dashboard.statusCode")}</Table.Th>
                    <Table.Th>{t("common.duration")}</Table.Th>
                    <Table.Th>{t("dashboard.time")}</Table.Th>
                  </Table.Tr>
                </Table.Thead>
                <Table.Tbody>
                  {stats.recent.map((log) => (
                    <Table.Tr key={log.id}>
                      <Table.Td>
                        <MethodBadge method={log.method} />
                      </Table.Td>
                      <Table.Td>{log.path}</Table.Td>
                      <Table.Td>{log.matchedRuleName ?? <span className="">{t("common.noMatch")}</span>}</Table.Td>
                      <Table.Td>
                        <Badge
                          variant={log.status >= 400 ? "filled" : "light"}
                          color={log.status >= 400 ? "red" : "teal"}
                        >
                          {log.status}
                        </Badge>
                      </Table.Td>
                      <Table.Td>{log.durationMs} ms</Table.Td>
                      <Table.Td>{new Date(log.createdAt).toLocaleString(dateLocale)}</Table.Td>
                    </Table.Tr>
                  ))}
                </Table.Tbody>
              </Table>
            </div>
          ) : (
            <div className="flex flex-col items-center gap-2 py-12 text-center">
              <Activity size={32} />
              <p className="font-medium">{t("dashboard.noRequests")}</p>
              <Button component={Link} to="/mocks" variant="outline">
                {t("dashboard.manageMock")}
              </Button>
            </div>
          )}
        </div>
      </Card>
    </>
  );
}

function Stat({
  title,
  value,
  icon,
  locale,
}: {
  title: string;
  value: number;
  icon: React.ReactNode;
  locale: string;
}) {
  return (
    <Card withBorder>
      <Group justify="space-between" mb="md">
        <Text size="sm" fw={500}>
          {title}
        </Text>
        {icon}
      </Group>
      <div>
        <div className="text-2xl font-semibold">{value.toLocaleString(locale)}</div>
      </div>
    </Card>
  );
}



