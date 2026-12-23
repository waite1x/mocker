import { Flexbox, ActionIcon, Text } from "@lobehub/ui";
import { Button, Block, Drawer, DropdownMenu, Collapsible } from "@lobehub/ui";
import { RouteButton } from "@/components/route-button";
import { LocalDownloads } from "@/components/local-downloads";
import { SingleSelect as Select } from "@/components/single-select";
import { useLocation, useNavigate } from "react-router-dom";
import {
  Menu as MenuIcon,
  ChevronDown,
  ChevronRight,
  Activity,
  Braces,
  Server,
  Send,
  Layers as Layers3,
  CircleHelp as HelpIcon,
} from "lucide-react";
import { Check, Globe, Languages, Monitor, Moon, Settings2, Sun } from "lucide-react";
import { mockServicePath } from "@/lib/utils";
import { useState } from "react";
import { usePreferences } from "@/lib/preferences";

export function AppShell({ children }: { children: React.ReactNode }) {
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const { locale, setLocale, theme, setTheme, t, projects, activeProjectId, setActiveProjectId } =
    usePreferences();
  const [opened, setOpened] = useState(false);
  const httpWorkspace = pathname.startsWith("/http");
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
    {
      href: "/projects",
      label: locale === "zh-CN" ? "项目管理" : locale === "zh-TW" ? "專案管理" : "Projects",
      icon: Layers3,
    },
    {
      href: "/settings",
      label: locale === "zh-CN" ? "帮助" : locale === "zh-TW" ? "說明" : "Help",
      icon: HelpIcon,
    },
  ];

  const httpItems = [
    {
      href: "/http",
      label: locale === "zh-CN" ? "发送请求" : locale === "zh-TW" ? "傳送請求" : "Send request",
      icon: Send,
    },
    {
      href: "/http/environments",
      label: locale === "zh-CN" ? "环境配置" : locale === "zh-TW" ? "環境設定" : "Environment settings",
      icon: Settings2,
    },
  ];
  function link({ href, label, icon }: (typeof navItems)[number]) {
    const active = href === "/http" ? pathname === href || pathname === "/http/" : pathname.startsWith(href);
    return (
      <RouteButton
        key={href}
        to={href}
        icon={icon}
        variant={active ? "secondary" : "ghost"}
        aria-current={active ? "page" : undefined}
        className="justify-start!"
        onClick={() => setOpened(false)}
      >
        {label}
      </RouteButton>
    );
  }
  const navigation = (
    <Flexbox as="nav" height="100%" gap={8} padding={12}>
      <Flexbox flex={1} className="min-h-0 overflow-y-auto" gap={4}>
        <NavGroup label="Mock Server" icon={Server}>
          {mockItems.map(link)}
        </NavGroup>
        <NavGroup label="HTTP Request" icon={Globe}>
          {httpItems.map(link)}
        </NavGroup>
        {navItems.map(link)}
      </Flexbox>
      <Text type="secondary" fontSize={12}>
        {t("common.mockService")}
      </Text>
      <Block variant="filled" padding={8}>
        <code className="break-all">{endpoint}</code>
      </Block>
    </Flexbox>
  );
  const workspace = httpWorkspace || pathname === "/mocks";
  return (
    <Flexbox height="100dvh">
      <Flexbox
        as="header"
        horizontal
        align="center"
        justify="space-between"
        className="shrink-0 px-3"
        height={60}
      >
        <ActionIcon
          className="sm:hidden!"
          icon={MenuIcon}
          onClick={() => setOpened(true)}
          aria-label={t("app.name")}
        />
        <RouteButton className="hidden! sm:inline-flex!" to="/mocks" variant="ghost" icon={Layers3}>
          {t("app.name")}
        </RouteButton>
        <Flexbox horizontal align="center" gap={4}>
          <LocalDownloads />
          <Select
            size="small"
            className="w-[110px] sm:w-[180px]"
            aria-label={locale === "zh-CN" ? "项目" : locale === "zh-TW" ? "專案" : "Project"}
            placeholder={locale === "zh-CN" ? "项目" : locale === "zh-TW" ? "專案" : "Project"}
            value={activeProjectId || null}
            options={projects.map((project) => ({ value: project.id, label: project.name }))}
            onChange={(id) => {
              if (!id || id === activeProjectId) return;
              if (pathname.startsWith("/mocks/")) navigate("/mocks", { replace: true });
              setActiveProjectId(id);
            }}
          />
          <DropdownMenu
            placement="bottomRight"
            items={languages.map(({ value, label }) => ({
              key: value,
              label,
              icon: value === locale ? Check : undefined,
              onClick: () => setLocale(value),
            }))}
          >
            <ActionIcon icon={Languages} aria-label={t("app.language")} />
          </DropdownMenu>
          <DropdownMenu
            placement="bottomRight"
            items={themes.map(({ value, label, icon }) => ({
              key: value,
              label: (
                <Flexbox horizontal gap={8}>
                  {label}
                  {value === theme && <Check size={16} />}
                </Flexbox>
              ),
              icon,
              onClick: () => setTheme(value),
            }))}
          >
            <ActionIcon icon={ThemeIcon} aria-label={t("app.theme")} />
          </DropdownMenu>
        </Flexbox>
      </Flexbox>
      <Flexbox horizontal flex={1} className="min-h-0">
        <aside className="hidden w-[210px] shrink-0 sm:block">{navigation}</aside>
        <Drawer
          placement="left"
          width={260}
          title={t("app.name")}
          open={opened}
          onClose={() => setOpened(false)}
        >
          {navigation}
        </Drawer>
        <main className={workspace ? "flex min-w-0 flex-1 overflow-hidden" : "min-w-0 flex-1 overflow-auto"}>
          {workspace ? children : <div className="mx-auto max-w-7xl p-4 md:p-8">{children}</div>}
        </main>
      </Flexbox>
    </Flexbox>
  );
}

function NavGroup({
  label,
  icon,
  children,
}: {
  label: string;
  icon: typeof Server;
  children: React.ReactNode;
}) {
  const [expanded, setExpanded] = useState(true);
  const Chevron = expanded ? ChevronDown : ChevronRight;
  return (
    <>
      <Button variant="ghost" icon={icon} aria-expanded={expanded} onClick={() => setExpanded(!expanded)}>
        {label}
        <Chevron size={14} className="ml-auto" />
      </Button>
      <Collapsible open={expanded}>
        <Flexbox gap={4} className="pl-4">
          {children}
        </Flexbox>
      </Collapsible>
    </>
  );
}
