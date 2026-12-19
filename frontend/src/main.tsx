import React from "react";
import { createRoot } from "react-dom/client";
import {
  createBrowserRouter,
  Link,
  Navigate,
  Outlet,
  RouterProvider,
  useLocation,
  useParams,
} from "react-router-dom";
import { AppShell } from "@/components/app-shell";
import { EndpointEditor } from "@/components/endpoint-editor";
import { MocksList } from "@/components/mocks-list";
import { RequestsPage } from "@/components/requests-page";
import { EnvironmentSettingsPage, HttpRequestPage } from "@/components/http-request-page";
import { VariantEditor } from "@/components/variant-editor";
import { Notifications } from "@mantine/notifications";
import { Anchor, Stack, Title } from "@mantine/core";
import "@/app/globals.css";
import "@mantine/core/styles.layer.css";
import "@mantine/notifications/styles.css";
import SettingsPage from "@/app/settings/page";
import ProjectsPage from "@/app/projects/page";
import { MockWorkspace } from "@/components/mock-project";
import { appBasePath } from "@/lib/utils";
import i18n, { i18nReady } from "@/i18n";
import { PreferencesProvider, usePreferences } from "@/lib/preferences";

function EditEndpointRoute() {
  const { id } = useParams();
  return <EndpointEditor id={id} />;
}

function NewVariantRoute() {
  const { id } = useParams();
  return id ? <VariantEditor endpointId={id} /> : <Navigate to="/mocks" replace />;
}

function EditVariantRoute() {
  const { id, variantId } = useParams();
  return id && variantId ? (
    <VariantEditor endpointId={id} variantId={variantId} />
  ) : (
    <Navigate to="/mocks" replace />
  );
}

function NotFound() {
  const { t } = usePreferences();
  return (
    <Stack align="center" py="xl">
      <Title>{t("app.pageNot")}</Title>
      <Anchor component={Link} to="/mocks">
        {t("common.manageApis")}
      </Anchor>
    </Stack>
  );
}

function AppLayout() {
  const location = useLocation();
  const { t, locale } = usePreferences();
  const titles: Record<string, string> = {
    "/mocks": t("common.manageApis"),
    "/mocks/new": t("common.newMock"),
    "/requests": t("common.requestLogs"),
    "/settings": locale === "zh-CN" ? "帮助" : locale === "zh-TW" ? "說明" : "Help",
    "/projects": locale === "zh-CN" ? "项目管理" : locale === "zh-TW" ? "專案管理" : "Projects",
    "/http": "HTTP Request",
    "/http/environments": "Environment settings",
  };
  const title =
    titles[location.pathname] ??
    (location.pathname.includes("variants")
      ? t("common.responseVariants")
      : location.pathname.startsWith("/mocks/")
        ? t("app.editMock")
        : t("app.name"));
  document.title = `${title} · ${t("app.name")}`;
  const mockWorkspace = location.pathname.startsWith("/mocks") || location.pathname === "/requests";
  return (
    <AppShell>
      {mockWorkspace ? <MockWorkspace><Outlet /></MockWorkspace> : <Outlet />}
    </AppShell>
  );
}

const router = createBrowserRouter(
  [
    {
      path: "/",
      element: <AppLayout />,
      children: [
        { index: true, element: <Navigate to="/mocks" replace /> },
        { path: "http", element: <HttpRequestPage /> },
        { path: "http/environments", element: <EnvironmentSettingsPage /> },
        { path: "mocks", element: <MocksList /> },
        { path: "mocks/new", element: <EndpointEditor /> },
        { path: "mocks/:id", element: <EditEndpointRoute /> },
        { path: "mocks/:id/variants/new", element: <NewVariantRoute /> },
        { path: "mocks/:id/variants/:variantId", element: <EditVariantRoute /> },
        { path: "requests", element: <RequestsPage /> },
        { path: "settings", element: <SettingsPage /> },
        { path: "projects", element: <ProjectsPage /> },
        { path: "*", element: <NotFound /> },
      ],
    },
  ],
  { basename: appBasePath() || "/" },
);

function App() {
  return (
    <PreferencesProvider>
      <RouterProvider router={router} />
      <Notifications position="top-right" />
    </PreferencesProvider>
  );
}

void i18nReady.then(() => {
  document.documentElement.lang = i18n.resolvedLanguage ?? i18n.language;
  createRoot(document.getElementById("root")!).render(
    <React.StrictMode>
      <App />
    </React.StrictMode>,
  );
});


