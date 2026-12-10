import React from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter, Link, Navigate, Route, Routes, useLocation, useParams } from "react-router-dom";
import { AppShell } from "@/components/app-shell";
import { EndpointEditor } from "@/components/endpoint-editor";
import { MocksList } from "@/components/mocks-list";
import { RequestsPage } from "@/components/requests-page";
import { VariantEditor } from "@/components/variant-editor";
import { Toaster } from "@/components/ui/sonner";
import Home from "@/app/page";
import SettingsPage from "@/app/settings/page";
import { appBasePath, mockPrefix } from "@/lib/utils";
import "@/app/globals.css";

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
  return id && variantId ? <VariantEditor endpointId={id} variantId={variantId} /> : <Navigate to="/mocks" replace />;
}

function NotFound() {
  return <div className="py-16 text-center"><h1 className="text-xl font-semibold">找不到这个页面</h1><Link className="mt-3 inline-block text-sm underline" to="/">返回总览</Link></div>;
}

function RoutedApp() {
  const location = useLocation();
  const titles: Record<string, string> = { "/": "总览", "/mocks": "Mock API", "/mocks/new": "新建 Mock API", "/requests": "请求记录", "/settings": "服务设置" };
  const title = titles[location.pathname] ?? (location.pathname.includes("variants") ? "条件响应" : location.pathname.startsWith("/mocks/") ? "编辑 Mock API" : "Mock API Studio");
  document.title = `${title} · Mock API Studio`;
  return <AppShell endpoint={`${appBasePath()}${mockPrefix()}`}>
    <Routes>
      <Route path="/" element={<Home />} />
      <Route path="/mocks" element={<MocksList />} />
      <Route path="/mocks/new" element={<EndpointEditor />} />
      <Route path="/mocks/:id" element={<EditEndpointRoute />} />
      <Route path="/mocks/:id/variants/new" element={<NewVariantRoute />} />
      <Route path="/mocks/:id/variants/:variantId" element={<EditVariantRoute />} />
      <Route path="/requests" element={<RequestsPage />} />
      <Route path="/settings" element={<SettingsPage />} />
      <Route path="*" element={<NotFound />} />
    </Routes>
  </AppShell>;
}

function App() {
  return <BrowserRouter basename={appBasePath() || "/"}><RoutedApp /><Toaster richColors position="top-right" /></BrowserRouter>;
}

createRoot(document.getElementById("root")!).render(<React.StrictMode><App /></React.StrictMode>);
