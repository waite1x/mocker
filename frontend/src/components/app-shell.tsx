import { Link, useLocation } from "react-router-dom";
import { Activity, Braces, CircleHelp, House, Layers3, Settings2 } from "lucide-react";
import { cn } from "@/lib/utils";
import { usePreferences, type Locale, type Theme } from "@/lib/preferences";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";

export function AppShell({ children, endpoint }: { children: React.ReactNode; endpoint: string }) {
  const { pathname } = useLocation();
  const { locale, setLocale, theme, setTheme, t } = usePreferences();
  const apiManagement = pathname === "/mocks";
  const httpWorkspace = pathname.startsWith("/http");
  const fullHeightWorkspace = apiManagement || httpWorkspace;
  const navItems = [
    { href: "/", label: t("common.overview"), icon: House },
    { href: "/mocks", label: t("common.manageApis"), icon: Braces },
    { href: "/requests", label: t("common.requestLogs"), icon: Activity },
    { href: "/settings", label: t("common.settings"), icon: Settings2 },
  ];
  return (
    <div className={fullHeightWorkspace ? "flex h-dvh flex-col overflow-hidden" : "flex min-h-screen flex-col"}>
        <header className="flex h-14 shrink-0 items-center justify-between border-b px-4 md:px-6">
          <div className="flex min-w-0 items-center">
          <Link to="/" className="inline-flex shrink-0 items-center gap-2 rounded-md px-2 py-2 font-semibold" aria-label={t("app.name")}><Layers3 className="size-5" /><span className="max-w-36 truncate text-sm">{t("app.name")}</span></Link>
          <div className="mx-2 h-6 shrink-0 border-l" />
          <nav aria-label="Product" className="flex h-full items-center gap-1">
            <Link to="/mocks" aria-current={!httpWorkspace ? "page" : undefined} className={cn("inline-flex h-9 items-center rounded-md px-3 text-sm font-medium text-muted-foreground hover:bg-accent hover:text-accent-foreground", !httpWorkspace && "bg-accent text-accent-foreground")}>Mock Server</Link>
            <Link to="/http" aria-current={httpWorkspace ? "page" : undefined} className={cn("inline-flex h-9 items-center rounded-md px-3 text-sm font-medium text-muted-foreground hover:bg-accent hover:text-accent-foreground", httpWorkspace && "bg-accent text-accent-foreground")}>HTTP Request</Link>
          </nav>
          </div>
          {httpWorkspace && <h1 className="ml-4 border-l pl-4 text-sm font-semibold">{pathname.startsWith("/http/environments") ? locale === "zh-CN" ? "环境配置" : locale === "zh-TW" ? "環境設定" : "Environment settings" : "HTTP Request"}</h1>}
          <div className="flex shrink-0 items-center gap-2">
            <Select value={locale} onValueChange={(value) => { if (value) setLocale(value as Locale); }}>
              <SelectTrigger aria-label={t("app.language")} className="h-9 w-auto min-w-28 px-2 text-xs"><SelectValue>{t(locale === "en" ? "app.english" : locale === "zh-TW" ? "app.traditional" : "app.simplified")}</SelectValue></SelectTrigger>
              <SelectContent align="end"><SelectItem value="en">{t("app.english")}</SelectItem><SelectItem value="zh-CN">{t("app.simplified")}</SelectItem><SelectItem value="zh-TW">{t("app.traditional")}</SelectItem></SelectContent>
            </Select>
            <Select value={theme} onValueChange={(value) => { if (value) setTheme(value as Theme); }}>
              <SelectTrigger aria-label={t("app.theme")} className="h-9 w-auto min-w-24 px-2 text-xs"><SelectValue>{t(theme === "dark" ? "app.dark" : theme === "system" ? "app.system" : "app.light")}</SelectValue></SelectTrigger>
              <SelectContent align="end"><SelectItem value="light">{t("app.light")}</SelectItem><SelectItem value="dark">{t("app.dark")}</SelectItem><SelectItem value="system">{t("app.system")}</SelectItem></SelectContent>
            </Select>
          </div>
        </header>
      <div className="flex min-h-0 flex-1 flex-col md:flex-row">
        {!httpWorkspace && <aside className="flex w-full shrink-0 flex-col border-b bg-muted/30 md:fixed md:top-14 md:bottom-0 md:w-60 md:border-b-0 md:border-r">
          <nav className="flex gap-1 overflow-x-auto p-2 md:flex-col md:gap-1 md:p-3">
            {navItems.map(({ href, label, icon: Icon }) => {
              const active = href === "/" ? pathname === "/" : pathname.startsWith(href);
              return (
                <Link key={href} to={href} aria-current={active ? "page" : undefined} className={cn("inline-flex h-9 shrink-0 items-center gap-2 rounded-md px-3 text-sm font-medium text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground md:w-full", active && "bg-accent text-accent-foreground")}>
                  <Icon className="size-4" />{label}
                </Link>
              );
            })}
          </nav>
          <div className="hidden flex-1 md:block" />
          <div className="hidden border-t p-3 md:block">
            <p className="mb-1 text-xs font-medium text-muted-foreground">{t("common.mockService")}</p>
            <code className="block truncate rounded bg-muted px-2 py-1.5 text-xs">{endpoint}</code>
            <p className="mt-2 flex items-center gap-1.5 text-xs text-muted-foreground"><CircleHelp className="size-3.5" />{t("app.rulesMatched")}</p>
          </div>
        </aside>}
        <main className={cn("min-w-0 flex-1", !httpWorkspace && "md:ml-60", fullHeightWorkspace && "flex min-h-0 flex-col overflow-hidden")}>
        <div className={cn("mx-auto w-full", apiManagement ? "flex min-h-0 flex-1 flex-col p-0" : httpWorkspace ? "flex min-h-0 flex-1 flex-col p-0" : "max-w-7xl p-4 md:p-6 lg:p-8")}>{children}</div>
      </main>
      </div>
    </div>
  );
}
