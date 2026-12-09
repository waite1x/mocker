"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Activity, Braces, CircleHelp, House, Layers3, Settings2 } from "lucide-react";
import { cn } from "@/lib/utils";

const navItems = [
  { href: "/", label: "总览", icon: House },
  { href: "/mocks", label: "Mock API", icon: Braces },
  { href: "/requests", label: "请求记录", icon: Activity },
  { href: "/settings", label: "服务设置", icon: Settings2 },
];

export function AppShell({ children, endpoint }: { children: React.ReactNode; endpoint: string }) {
  const pathname = usePathname();
  return (
    <div className="min-h-screen md:flex">
      <aside className="flex w-full shrink-0 flex-col border-b bg-muted/30 md:fixed md:inset-y-0 md:w-60 md:border-b-0 md:border-r">
        <div className="flex h-14 items-center gap-2 border-b px-4 font-semibold">
          <Layers3 className="size-5" />
          <span>Mock API Studio</span>
        </div>
        <nav className="flex gap-1 overflow-x-auto p-2 md:flex-col md:gap-1 md:p-3">
          {navItems.map(({ href, label, icon: Icon }) => {
            const active = href === "/" ? pathname === "/" : pathname.startsWith(href);
            return (
              <Link key={href} href={href} aria-current={active ? "page" : undefined} className={cn("inline-flex h-9 shrink-0 items-center gap-2 rounded-md px-3 text-sm font-medium text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground md:w-full", active && "bg-accent text-accent-foreground")}>
                <Icon className="size-4" />{label}
              </Link>
            );
          })}
        </nav>
        <div className="hidden flex-1 md:block" />
        <div className="hidden border-t p-3 md:block">
          <p className="mb-1 text-xs font-medium text-muted-foreground">Mock 服务入口</p>
          <code className="block truncate rounded bg-muted px-2 py-1.5 text-xs">{endpoint}</code>
          <p className="mt-2 flex items-center gap-1.5 text-xs text-muted-foreground"><CircleHelp className="size-3.5" />规则按列表顺序匹配</p>
        </div>
      </aside>
      <main className="min-w-0 flex-1 md:ml-60">
        <header className="hidden h-14 items-center justify-between border-b px-6 md:flex">
          <span className="text-sm text-muted-foreground">本地开发工具</span>
          <span className="inline-flex items-center gap-2 text-xs text-muted-foreground"><span className="size-2 rounded-full bg-emerald-500" />服务已就绪</span>
        </header>
        <div className="mx-auto w-full max-w-7xl p-4 md:p-6 lg:p-8">{children}</div>
      </main>
    </div>
  );
}
