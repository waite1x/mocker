import { Link, useLocation, useNavigate } from "react-router-dom";
import { Activity, Braces, Server, Send, Layers as Layers3, CircleHelp as HelpIcon } from "lucide-react";
import { Check, Globe, Languages, Monitor, Moon, Settings2, Sun } from "lucide-react";
import { mockServicePath } from "@/lib/utils";
import { LocalDownloads } from "@/components/local-downloads";
import { useDisclosure } from "@mantine/hooks";
import { usePreferences } from "@/lib/preferences";
import {
  AppShell as Shell,
  Burger,
  Group,
  ActionIcon,
  Menu,
  NavLink,
  Stack,
  Code,
  Text,
  Button,
  Container,
  Box,
  Select,
} from "@mantine/core";

export function AppShell({ children }: { children: React.ReactNode }) {
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const { locale, setLocale, theme, setTheme, t, projects, activeProjectId, setActiveProjectId } = usePreferences();
  const [opened, menu] = useDisclosure();
  const httpWorkspace = pathname.startsWith("/http");
  const requestsWorkspace = pathname.startsWith("/requests");
  const endpoint = mockServicePath(activeProjectId);
  const themes = [
    { value: "light", label: t("app.light"), icon: Sun },
    { value: "dark", label: t("app.dark"), icon: Moon },
    { value: "system", label: t("app.system"), icon: Monitor },
  ] as const;
  const languages = [
    { value: "en", label: t("app.english") },
    { value: "zh-CN", label: t("app.simplified") },
    { value: "zh-TW", label: t("app.traditional") },
  ] as const;
  const ThemeIcon = themes.find((item) => item.value === theme)?.icon ?? Monitor;
  const mockItems = [
    { href: "/mocks", label: t("common.manageApis"), icon: Braces },
    { href: "/requests", label: t("common.requestLogs"), icon: Activity },
  ];
  const navItems = [
    { href: "/projects", label: locale === "zh-CN" ? "项目管理" : locale === "zh-TW" ? "專案管理" : "Projects", icon: Layers3 },
    {
      href: "/settings",
      label: locale === "zh-CN" ? "帮助" : locale === "zh-TW" ? "說明" : "Help",
      icon: HelpIcon,
    },
  ];
  return (
    <Shell
      header={{ height: 60 }}
      navbar={{ width: 210, breakpoint: "sm", collapsed: { mobile: !opened } }}
    >
      <Shell.Header>
        <Group h="100%" px={{ base: "xs", sm: "md" }} justify="space-between" wrap="nowrap" gap={0}>
          <Group gap={4} wrap="nowrap">
            <Burger hiddenFrom="sm" opened={opened} onClick={menu.toggle} aria-label={t("app.name")} size="sm" />
            <Button
              visibleFrom="sm"
              component={Link}
              to="/mocks"
              variant="subtle"
              leftSection={<Layers3 size={16} />}
              onClick={menu.close}
            >
              {t("app.name")}
            </Button>
          </Group>
          <Group gap={0} wrap="nowrap">
            <LocalDownloads />
            <Select
              size="sm"
              w={{ base: 110, sm: 180 }}
              aria-label={locale === "zh-CN" ? "项目" : locale === "zh-TW" ? "專案" : "Project"}
              placeholder={locale === "zh-CN" ? "项目" : locale === "zh-TW" ? "專案" : "Project"}
              value={activeProjectId || null}
              data={projects.map((project) => ({ value: project.id, label: project.name }))}
              allowDeselect={false}
              onChange={(id) => {
                if (!id || id === activeProjectId) return;
                if (pathname.startsWith("/mocks/")) navigate("/mocks", { replace: true });
                setActiveProjectId(id);
              }}
              comboboxProps={{ withinPortal: true }}
            />
            <Menu position="bottom-end" width={180}>
              <Menu.Target>
                <ActionIcon variant="subtle" color="gray" size="lg" aria-label={t("app.language")}>
                  <Languages size={19} />
                </ActionIcon>
              </Menu.Target>
              <Menu.Dropdown>
                <Menu.Label>{t("app.language")}</Menu.Label>
                {languages.map((item) => (
                  <Menu.Item
                    key={item.value}
                    role="menuitemradio"
                    aria-checked={item.value === locale}
                    rightSection={item.value === locale ? <Check size={16} /> : null}
                    onClick={() => setLocale(item.value)}
                  >
                    {item.label}
                  </Menu.Item>
                ))}
              </Menu.Dropdown>
            </Menu>
            <Menu position="bottom-end" width={180}>
              <Menu.Target>
                <ActionIcon variant="subtle" color="gray" size="lg" aria-label={t("app.theme")}>
                  <ThemeIcon size={19} />
                </ActionIcon>
              </Menu.Target>
              <Menu.Dropdown>
                <Menu.Label>{t("app.theme")}</Menu.Label>
                {themes.map(({ value, label, icon: Icon }) => (
                  <Menu.Item
                    key={value}
                    role="menuitemradio"
                    aria-checked={value === theme}
                    leftSection={<Icon size={16} />}
                    rightSection={value === theme ? <Check size={16} /> : null}
                    onClick={() => setTheme(value)}
                  >
                    {label}
                  </Menu.Item>
                ))}
              </Menu.Dropdown>
            </Menu>
          </Group>
        </Group>
      </Shell.Header>
      <Shell.Navbar p="sm">
        <Shell.Section grow style={{ overflowY: "auto" }}>
          <NavLink
            component="button"
            label="Mock Server"
            leftSection={<Server size={18} />}
            defaultOpened
            childrenOffset="lg"
          >
            {mockItems.map(({ href, label, icon: Icon }) => (
              <NavLink
                component={Link}
                key={href}
                to={href}
                label={label}
                leftSection={<Icon size={16} />}
                active={pathname.startsWith(href)}
                onClick={menu.close}
              />
            ))}
          </NavLink>
          <NavLink
            component="button"
            label="HTTP Request"
            leftSection={<Globe size={18} />}
            defaultOpened
            childrenOffset="lg"
          >
            <NavLink
              component={Link}
              to="/http"
              label={locale === "zh-CN" ? "发送请求" : locale === "zh-TW" ? "傳送請求" : "Send request"}
              leftSection={<Send size={16} />}
              active={pathname === "/http" || pathname === "/http/"}
              onClick={menu.close}
            />
            <NavLink
              component={Link}
              to="/http/environments"
              label={locale === "zh-CN" ? "环境配置" : locale === "zh-TW" ? "環境設定" : "Environment settings"}
              leftSection={<Settings2 size={16} />}
              active={pathname.startsWith("/http/environments")}
              onClick={menu.close}
            />
          </NavLink>
          {navItems.map(({ href, label, icon: Icon }) => (
            <NavLink
              component={Link}
              key={href}
              to={href}
              label={label}
              leftSection={<Icon size={18} />}
              active={pathname.startsWith(href)}
              onClick={menu.close}
            />
          ))}
        </Shell.Section>
        <Stack gap="xs" p="xs">
          <Text size="xs" c="dimmed">{t("common.mockService")}</Text>
          <Code block className="break-all">{endpoint}</Code>
        </Stack>
      </Shell.Navbar>
      <Shell.Main>
        {httpWorkspace || pathname === "/mocks" || requestsWorkspace ? (
          <Box display="flex" h="calc(100dvh - var(--app-shell-header-height))" className="min-h-0">
            {requestsWorkspace ? (
              <Container size="xl" p={{ base: "md", md: "xl" }} className="flex min-h-0 w-full flex-1 flex-col">
                {children}
              </Container>
            ) : (
              children
            )}
          </Box>
        ) : (
          <Container size="xl" p={{ base: "md", md: "xl" }}>
            {children}
          </Container>
        )}
      </Shell.Main>
    </Shell>
  );
}
