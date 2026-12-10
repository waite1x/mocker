import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export function mockPrefix() {
  const segments = (import.meta.env.VITE_MOCK_API_PREFIX ?? "/mock").split("/").filter(Boolean);
  return segments.length ? `/${segments.join("/")}` : "/mock";
}

export function appBasePath() {
  const segments = (import.meta.env.VITE_BASE_PATH ?? "").split("/").filter(Boolean);
  return segments.length ? `/${segments.join("/")}` : "";
}

export function appUrl(path: string) {
  return `${appBasePath()}${path.startsWith("/") ? path : `/${path}`}`;
}
