export function mockPrefix() {
  const segments = (import.meta.env.VITE_MOCK_API_PREFIX ?? "/mock").split("/").filter(Boolean);
  return segments.length ? `/${segments.join("/")}` : "/mock";
}

export function appBasePath() {
  const configuredPath = typeof document === "undefined"
    ? ""
    : document.querySelector<HTMLBaseElement>("base[data-web-sub-path]")?.getAttribute("href") ?? "";
  const segments = configuredPath.split(/[?#]/, 1)[0].split("/").filter(Boolean);
  return segments.length ? `/${segments.join("/")}` : "";
}

export function appUrl(path: string) {
  return `${appBasePath()}${path.startsWith("/") ? path : `/${path}`}`;
}

export function mockServicePath(projectId: string) {
  return appUrl(`${mockPrefix()}/${encodeURIComponent(projectId)}`);
}
