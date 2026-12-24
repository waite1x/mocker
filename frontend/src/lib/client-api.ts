import { appUrl } from "@/lib/utils";
import i18n from "@/i18n";

export async function api<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(appUrl(path), { ...init, headers: { "Content-Type": "application/json", ...init?.headers }, cache: "no-store" });
  const data = await response.json().catch(() => ({})) as T & { error?: string };
  if (!response.ok) throw new Error(data.error ?? i18n.t("common.requestFailed", { status: response.status }));
  return data;
}
