import { Link, useLocation, useNavigate } from "react-router-dom";
import { Activity, Braces, House, Layers as Layers3, CircleHelp as HelpIcon } from "lucide-react";
import { Check, Languages, Monitor, Moon, Sun } from "lucide-react";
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
} from "@mantine/core";

export function AppShell({ children, endpoint, controls }: { children: React.ReactNode; endpoint?: string; controls?: React.ReactNode }) {
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const { locale, setLocale, theme, setTheme, t } = usePreferences();
  const [opened, menu] = useDisclosure();
  const httpWorkspace = pathname.startsWith("/http");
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
  const navItems = [
    { href: "/", label: t("common.overview"), icon: House },
    { href: "/mocks", label: t("common.manageApis"), icon: Braces },
    { href: "/requests", label: t("common.requestLogs"), icon: Activity },
    {
      href: "/settings",
      label: locale === "zh-CN" ? "帮助" : locale === "zh-TW" ? "說明" : "Help",
      icon: HelpIcon,
    },
  ];
  return (
    <Shell
      header={{ height: 60 }}
      navbar={httpWorkspace ? undefined : { width: 210, breakpoint: "sm", collapsed: { mobile: !opened } }}
    >
      <Shell.Header>
        <Group h="100%" px={{ base: "xs", sm: "md" }} justify="space-between" wrap="nowrap" gap={0}>
          <Group gap={4} wrap="nowrap">
            {!httpWorkspace && (
              <Burger hiddenFrom="sm" opened={opened} onClick={menu.toggle} aria-label={t("app.name")} size="sm" />
            )}
            <Button
              visibleFrom="md"
              variant="subtle"
              leftSection={<Layers3 size={16} />}
              onClick={() => navigate("/")}
            >
              {t("app.name")}
            </Button>
            <Group component="nav" gap={0} wrap="nowrap" aria-label="Product">
              <NavLink
                component={Link}
                to="/mocks"
                w="auto"
                px={{ base: 4, sm: "xs" }}
                active={!httpWorkspace}
                label="Mock Server"
                onClick={menu.close}
              />
              <NavLink
                component={Link}
                to="/http"
                w="auto"
                px={{ base: 4, sm: "xs" }}
                active={httpWorkspace}
                label="HTTP Request"
                onClick={menu.close}
              />
            </Group>
          </Group>
          <Group gap={0} wrap="nowrap">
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
      {!httpWorkspace && (
        <Shell.Navbar p="sm">
          {controls}
          <Shell.Section grow>
            {navItems.map(({ href, label, icon: Icon }) => (
              <NavLink
                component="button"
                key={href}
                label={label}
                leftSection={<Icon size={18} />}
                active={href === "/" ? pathname === "/" : pathname.startsWith(href)}
                onClick={() => {
                  menu.close();
                  navigate(href);
                }}
              />
            ))}
          </Shell.Section>
          <Stack gap="xs" p="xs">
            <Text size="xs" c="dimmed">
              {t("common.mockService")}
            </Text>
            <Code block className="break-all">{endpoint}</Code>
          </Stack>
        </Shell.Navbar>
      )}
      <Shell.Main>
        {httpWorkspace || pathname === "/mocks" ? (
          <Box display="flex" h="calc(100dvh - var(--app-shell-header-height))">
            {children}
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


