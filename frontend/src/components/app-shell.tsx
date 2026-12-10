import { Link, useLocation } from "react-router-dom";
import { Activity, Braces, CircleHelp, House, Layers3, Moon, Settings2, Sun } from "lucide-react";
import { cn } from "@/lib/utils";
import { usePreferences, type Locale } from "@/lib/preferences";

export function AppShell({ children, endpoint }: { children: React.ReactNode; endpoint: string }) {
  const { pathname } = useLocation();
  const { locale, setLocale, theme, toggleTheme, t } = usePreferences();
  const navItems = [
    { href: "/", label: t("common.overview"), icon: House },
    { href: "/mocks", label: t("common.manageApis"), icon: Braces },
    { href: "/requests", label: t("common.requestLogs"), icon: Activity },
    { href: "/settings", label: t("common.settings"), icon: Settings2 },
  ];
  return (
    <div className="min-h-screen md:flex">
      <aside className="flex w-full shrink-0 flex-col border-b bg-muted/30 md:fixed md:inset-y-0 md:w-60 md:border-b-0 md:border-r">
        <div className="flex h-14 items-center justify-between gap-2 border-b px-3 font-semibold md:px-4">
          <div className="flex min-w-0 items-center gap-2"><Layers3 className="size-5 shrink-0" /><span className="truncate">{t("app.name")}</span></div>
          <div className="flex shrink-0 items-center gap-2">
            <select aria-label={t("app.language")} value={locale} onChange={(event) => setLocale(event.target.value as Locale)} className="h-9 rounded-md border bg-background px-2 text-xs font-normal">
              <option value="en">{t("app.english")}</option><option value="zh-CN">{t("app.simplified")}</option><option value="zh-TW">{t("app.traditional")}</option>
            </select>
            <button type="button" onClick={toggleTheme} aria-label={t(theme === "light" ? "common.switchDark" : "common.switchLight")} title={t(theme === "light" ? "common.switchDark" : "common.switchLight")} className="inline-flex size-9 items-center justify-center rounded-md border bg-background text-foreground transition-colors hover:bg-accent hover:text-accent-foreground">
              {theme === "light" ? <Moon className="size-4" /> : <Sun className="size-4" />}
            </button>
          </div>
        </div>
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
      </aside>
      <main className="min-w-0 flex-1 md:ml-60">
        <header className="hidden h-14 items-center justify-between border-b px-6 md:flex">
          <span className="text-sm text-muted-foreground">{t("app.localDevelopment")}</span>
          <span className="inline-flex items-center gap-2 text-xs text-muted-foreground"><span className="size-2 rounded-full bg-emerald-500" />{t("app.serviceReady")}</span>
        </header>
        <div className="mx-auto w-full max-w-7xl p-4 md:p-6 lg:p-8">{children}</div>
      </main>
    </div>
  );
}
