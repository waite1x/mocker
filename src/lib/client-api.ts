import { appUrl } from "@/lib/utils";

export async function api<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(appUrl(path), { ...init, headers: { "Content-Type": "application/json", ...init?.headers }, cache: "no-store" });
  const data = await response.json().catch(() => ({})) as T & { error?: string };
  if (!response.ok) throw new Error(data.error ?? `请求失败（${response.status}）`);
  return data;
}
