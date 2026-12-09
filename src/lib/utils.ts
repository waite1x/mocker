import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export function mockPrefix() {
  const segments = (process.env.MOCK_API_PREFIX ?? "/mock").split("/").filter(Boolean);
  return segments.length ? `/${segments.join("/")}` : "/mock";
}

export function appBasePath() {
  const segments = (process.env.NEXT_PUBLIC_BASE_PATH ?? "").split("/").filter(Boolean);
  return segments.length ? `/${segments.join("/")}` : "";
}
