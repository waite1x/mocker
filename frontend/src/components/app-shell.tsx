import { useLocation, useNavigate } from "react-router-dom";
import { PulseRegular as Activity, CodeRegular as Braces, HomeRegular as House, StackRegular as Layers3, QuestionCircleRegular as HelpIcon } from "@fluentui/react-icons";
import { cn } from "@/lib/utils";
import { usePreferences } from "@/lib/preferences";
import { Button, Card, Dropdown, Option, Tab, TabList } from "@fluentui/react-components";

export function AppShell({ children, endpoint }: { children: React.ReactNode; endpoint: string }) {
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const { locale, setLocale, theme, setTheme, t } = usePreferences();
  const apiManagement = pathname === "/mocks";
  const httpWorkspace = pathname.startsWith("/http");
  const fullHeightWorkspace = apiManagement || httpWorkspace;
  const navItems = [
    { href: "/", label: t("common.overview"), icon: House },
    { href: "/mocks", label: t("common.manageApis"), icon: Braces },
    { href: "/requests", label: t("common.requestLogs"), icon: Activity },
    { href: "/settings", label: locale === "zh-CN" ? "帮助" : locale === "zh-TW" ? "說明" : "Help", icon: HelpIcon },
  ];
  return (
    <div className={fullHeightWorkspace ? "flex h-dvh flex-col overflow-hidden" : "flex min-h-screen flex-col"}>
        <header className="flex h-14 shrink-0 items-center justify-between px-4 md:px-6">
          <div className="flex min-w-0 items-center">
          <Button appearance="subtle" icon={<Layers3 />} onClick={() => navigate("/")} aria-label={t("app.name")}>{t("app.name")}</Button>
          <div className="mx-2 h-6 shrink-0" />
          <TabList selectedValue={httpWorkspace ? "http" : "mocks"} onTabSelect={(_, data) => navigate(data.value as string)} aria-label="Product">
            <Tab value="mocks">Mock Server</Tab><Tab value="http">HTTP Request</Tab>
          </TabList>
          </div>
          {(httpWorkspace || pathname === "/settings") && <h1 className="ml-4 pl-4 text-sm font-semibold">{pathname === "/settings" ? locale === "zh-CN" ? "帮助" : locale === "zh-TW" ? "說明" : "Help" : pathname.startsWith("/http/environments") ? locale === "zh-CN" ? "环境配置" : locale === "zh-TW" ? "環境設定" : "Environment settings" : "HTTP Request"}</h1>}
          <div className="flex shrink-0 items-center gap-2">
            <Dropdown className="w-32" listbox={{ style: { maxHeight: "min(20rem, 40vh)", overflowY: "auto" } }} aria-label={t("app.language")} selectedOptions={[locale]} value={t(locale === "en" ? "app.english" : locale === "zh-TW" ? "app.traditional" : "app.simplified")} onOptionSelect={(_, { optionValue }) => { if (optionValue === "en" || optionValue === "zh-CN" || optionValue === "zh-TW") setLocale(optionValue); }}>
              <Option value="en" text={t("app.english")}>{t("app.english")}</Option><Option value="zh-CN" text={t("app.simplified")}>{t("app.simplified")}</Option><Option value="zh-TW" text={t("app.traditional")}>{t("app.traditional")}</Option>
            </Dropdown>
            <Dropdown className="w-32" listbox={{ style: { maxHeight: "min(20rem, 40vh)", overflowY: "auto" } }} aria-label={t("app.theme")} selectedOptions={[theme]} value={t(theme === "light" ? "app.light" : theme === "dark" ? "app.dark" : "app.system")} onOptionSelect={(_, { optionValue }) => { if (optionValue === "light" || optionValue === "dark" || optionValue === "system") setTheme(optionValue); }}>
              <Option value="light" text={t("app.light")}>{t("app.light")}</Option><Option value="dark" text={t("app.dark")}>{t("app.dark")}</Option><Option value="system" text={t("app.system")}>{t("app.system")}</Option>
            </Dropdown>
          </div>
        </header>
      <div className="flex min-h-0 flex-1 flex-col md:flex-row">
        {!httpWorkspace && <aside className="w-full shrink-0 md:fixed md:top-14 md:bottom-0 md:w-60"><Card className="h-full">
          <nav className="flex gap-2 overflow-x-auto md:flex-col">
            {navItems.map(({ href, label, icon: Icon }) => {
              const active = href === "/" ? pathname === "/" : pathname.startsWith(href);
              return (
                <Button key={href} appearance={active ? "primary" : "subtle"} onClick={() => navigate(href)} icon={<Icon />}>{label}</Button>
              );
            })}
          </nav>
          <div className="hidden flex-1 md:block" />
          <div className="hidden p-3 md:block">
            <p className="mb-1 text-xs font-medium ">{t("common.mockService")}</p>
            <code className="block truncate rounded  px-2 py-1.5 text-xs">{endpoint}</code>
            
          </div>
        </Card></aside>}
        <main className={cn("min-w-0 flex-1", !httpWorkspace && "md:ml-60", fullHeightWorkspace && "flex min-h-0 flex-col overflow-hidden")}>
        <div className={cn("mx-auto w-full", apiManagement ? "flex min-h-0 flex-1 flex-col p-0" : httpWorkspace ? "flex min-h-0 flex-1 flex-col p-0" : "max-w-7xl p-4 md:p-6 lg:p-8")}>{children}</div>
      </main>
      </div>
    </div>
  );
}


