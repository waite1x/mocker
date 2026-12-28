import { useState } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { Activity, Braces, Server, Send, Layers as Layers3, CircleHelp as HelpIcon } from "lucide-react";
import { Check, Globe, Languages, Monitor, Moon, Settings2, Sun } from "lucide-react";
import { mockServicePath } from "@/lib/utils";
import { LocalDownloads } from "@/components/local-downloads";
import { useDisclosure } from "@mantine/hooks";
import {
  defaultPrimaryColor,
  normalizeThemeColor,
  themeColorPresets,
  themeOptions,
  usePreferences,
  type Theme,
} from "@/lib/preferences";
import { locales } from "@/i18n";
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
  TextInput,
  ColorPicker,
  ColorSwatch,
  Popover,
} from "@mantine/core";

export function AppShell({ children }: { children: React.ReactNode }) {
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const {
    locale,
    setLocale,
    theme,
    setTheme,
    primaryColor,
    setPrimaryColor,
    t,
    projects,
    activeProjectId,
    setActiveProjectId,
  } = usePreferences();
  const [opened, menu] = useDisclosure();
  const [themeColorOpened, themeColorPopover] = useDisclosure();
  const [themeColorDraft, setThemeColorDraft] = useState(primaryColor);
  const httpWorkspace = pathname.startsWith("/http");
  const requestsWorkspace = pathname.startsWith("/requests");
  const endpoint = mockServicePath(activeProjectId);
  const themeLabels: Record<Theme, string> = {
    light: t("app.light"),
    dark: t("app.dark"),
    system: t("app.system"),
  };
  const themeIcons: Record<Theme, typeof Sun> = { light: Sun, dark: Moon, system: Monitor };
  const themes = themeOptions.map((value) => ({ value, label: themeLabels[value], icon: themeIcons[value] }));
  const languageLabels = [t("app.english"), t("app.simplified"), t("app.traditional")];
  const languages = locales.map((value) => ({ value, label: languageLabels[locales.indexOf(value)] ?? t("app.language") }));
  const ThemeIcon = themes.find((item) => item.value === theme)?.icon ?? Monitor;
  const mockItems = [
    { href: "/mocks", label: t("common.manageApis"), icon: Braces },
    { href: "/requests", label: t("common.requestLogs"), icon: Activity },
  ];

  function changeThemeColor(value: string) {
    setThemeColorDraft(value);
    if (normalizeThemeColor(value)) setPrimaryColor(value);
  }

  function closeThemeColorPicker() {
    themeColorPopover.close();
    setThemeColorDraft(primaryColor);
  }

  function toggleThemeColorPicker() {
    if (themeColorOpened) setThemeColorDraft(primaryColor);
    themeColorPopover.toggle();
  }

  function finishThemeColorInput() {
    const normalized = normalizeThemeColor(themeColorDraft);
    if (!normalized) {
      setThemeColorDraft(primaryColor);
      return;
    }
    setThemeColorDraft(normalized);
    setPrimaryColor(normalized);
  }

  const navItems = [
    { href: "/projects", label: t("projects.title"), icon: Layers3 },
    {
      href: "/settings",
      label: t("app.help"),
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
          <Group gap={6} wrap="nowrap">
            <LocalDownloads />
            <Select
              withAlignedLabels
              checkIconPosition="right"
              size="sm"
              w={{ base: 140, sm: 180 }}
              className="app-project-select"
              aria-label={t("app.project")}
              placeholder={t("app.project")}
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
            <Popover
              opened={themeColorOpened}
              onChange={(nextOpened) => {
                if (nextOpened) themeColorPopover.open();
                else closeThemeColorPicker();
              }}
              position="bottom-end"
              width={248}
              shadow="md"
              withinPortal
              closeOnClickOutside
              closeOnEscape
            >
              <Popover.Target>
                <ActionIcon
                  variant="subtle"
                  color="gray"
                  size="lg"
                  radius="xl"
                  aria-label={t("app.themeColor")}
                  title={t("app.themeColor")}
                  onClick={toggleThemeColorPicker}
                >
                  <ColorSwatch color={primaryColor} size={22} radius="xl" />
                </ActionIcon>
              </Popover.Target>
              <Popover.Dropdown p="sm">
                <Stack gap="sm">
                  <TextInput
                    size="sm"
                    label={t("app.themeColorCustom")}
                    placeholder={defaultPrimaryColor}
                    value={themeColorDraft}
                    onChange={(event) => changeThemeColor(event.currentTarget.value)}
                    onBlur={finishThemeColorInput}
                  />
                  <ColorPicker
                    value={primaryColor}
                    onChange={changeThemeColor}
                    format="hex"
                    swatches={themeColorPresets}
                    swatchesPerRow={6}
                    size="sm"
                    fullWidth
                  />
                </Stack>
              </Popover.Dropdown>
            </Popover>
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
            label={t("app.mockServer")}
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
            label={t("app.httpRequest")}
            leftSection={<Globe size={18} />}
            defaultOpened
            childrenOffset="lg"
          >
            <NavLink
              component={Link}
              to="/http"
              label={t("httpRequest.sendRequest")}
              leftSection={<Send size={16} />}
              active={pathname === "/http" || pathname === "/http/"}
              onClick={menu.close}
            />
            <NavLink
              component={Link}
              to="/http/environments"
              label={t("httpRequest.environmentSettings")}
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
