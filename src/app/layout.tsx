import type { Metadata } from "next";
import { AppShell } from "@/components/app-shell";
import { Toaster } from "@/components/ui/sonner";
import { appBasePath, mockPrefix } from "@/lib/utils";
import "./globals.css";

export const metadata: Metadata = {
  title: { default: "Mock API Studio", template: "%s · Mock API Studio" },
  description: "用于开发和联调的本地 API 模拟服务",
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="zh-CN" suppressHydrationWarning>
      <body className="min-h-screen bg-background text-foreground antialiased">
        <AppShell endpoint={`${appBasePath()}${mockPrefix()}`}>{children}</AppShell>
        <Toaster richColors position="top-right" />
      </body>
    </html>
  );
}
