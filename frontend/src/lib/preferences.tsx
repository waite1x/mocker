import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import i18n, { locales, type Locale } from "@/i18n";
import { Center, createTheme, Loader, MantineProvider, NavLink } from "@mantine/core";
import { api } from "@/lib/client-api";

export type { Locale } from "@/i18n";
export const themeOptions = ["light", "dark", "system"] as const;
export type Theme = (typeof themeOptions)[number];

type ThemePreferences = {
  theme: Theme;
  setTheme: (theme: Theme) => void;
  settings: Record<string, string>;
  saveSetting: (key: string, value: string) => void;
  activeProjectId: string;
  setActiveProjectId: (id: string) => void;
  projects: { id: string; name: string }[];
  setProjects: (projects: { id: string; name: string }[]) => void;
};

type ColorScheme = "light" | "dark" | "auto";

const colorSchemeManager = {
  get: (defaultValue: ColorScheme) => defaultValue,
  set: (_value: ColorScheme) => undefined,
  subscribe: (_onUpdate: (value: ColorScheme) => void) => undefined,
  unsubscribe: () => undefined,
  clear: () => undefined,
};

const appTheme = createTheme({
  components: {
    NavLink: NavLink.extend({
      styles: { root: { borderRadius: "var(--mantine-radius-default)" } },
    }),
  },
  primaryColor: "blue",
  primaryShade: { light: 4, dark: 5 },
  autoContrast: true,
});

const ThemeContext = createContext<ThemePreferences | null>(null);

export function PreferencesProvider({ children }: { children: ReactNode }) {
  const [theme, setThemeState] = useState<Theme>("light");
  const [settings, setSettings] = useState<Record<string, string>>({});
  const [settingsLoaded, setSettingsLoaded] = useState(false);
  const [projectsLoaded, setProjectsLoaded] = useState(false);
  const [projects, setProjects] = useState<{ id: string; name: string }[]>([]);
  const [systemDark, setSystemDark] = useState(() => window.matchMedia("(prefers-color-scheme: dark)").matches);
  const settingsWriteQueues = useRef(new Map<string, Promise<void>>());

  useEffect(() => {
    let active = true;
    api<{ data: Record<string, string> }>("/api/settings")
      .then(({ data }) => {
        if (!active) return;
        setSettings(data);
        const migratedProject = data["active-project"] ?? data["mock-active-project"] ?? data["http-active-project"] ?? "";
        if (migratedProject && !data["active-project"]) {
          void api("/api/settings/active-project", { method: "PUT", body: JSON.stringify({ value: migratedProject }) });
        }
        if (data.theme === "dark" || data.theme === "system") setThemeState(data.theme);
        if (locales.some((locale) => locale === data.locale)) void i18n.changeLanguage(data.locale);
        api<{ data: { id: string; name: string }[] }>("/api/projects")
          .then(({ data: nextProjects }) => {
            if (!active) return;
            setProjects(nextProjects);
            const selected = nextProjects.some((project) => project.id === migratedProject) ? migratedProject : nextProjects[0]?.id ?? "";
            if (selected && selected !== data["active-project"]) {
              setSettings((current) => ({ ...current, "active-project": selected }));
              void api("/api/settings/active-project", { method: "PUT", body: JSON.stringify({ value: selected }) });
            }
          })
          .catch((error) => console.error("Could not load projects", error))
          .finally(() => { if (active) setProjectsLoaded(true); });
      })
      .catch((error) => console.error("Could not load application settings", error))
      .finally(() => {
        if (active) setSettingsLoaded(true);
      });
    return () => {
      active = false;
    };
  }, []);

  const saveSetting = useCallback((key: string, value: string) => {
    setSettings((current) => ({ ...current, [key]: value }));
    const previous = settingsWriteQueues.current.get(key) ?? Promise.resolve();
    const next = previous
      .catch((error) => console.error("Previous application setting write failed", error))
      .then(() => api(`/api/settings/${encodeURIComponent(key)}`, {
        method: "PUT",
        body: JSON.stringify({ value }),
      }))
      .then(() => undefined);
    settingsWriteQueues.current.set(key, next);
    void next.catch((error) => console.error("Could not save application setting", error));
  }, []);

  const setTheme = useCallback((nextTheme: Theme) => {
    setThemeState(nextTheme);
    saveSetting("theme", nextTheme);
  }, [saveSetting]);

  const activeProjectId = settings["active-project"] ?? settings["mock-active-project"] ?? settings["http-active-project"] ?? "";
  const setActiveProjectId = useCallback((id: string) => {
    setSettings((current) => ({ ...current, "active-project": id }));
    saveSetting("active-project", id);
  }, [saveSetting]);

  useEffect(() => {
    const systemTheme = window.matchMedia("(prefers-color-scheme: dark)");
    const updateSystemTheme = () => setSystemDark(systemTheme.matches);
    systemTheme.addEventListener("change", updateSystemTheme);
    const applyTheme = () => {
      const resolvedTheme = theme === "system" ? (systemTheme.matches ? "dark" : "light") : theme;
      document.documentElement.style.colorScheme = resolvedTheme;
    };

    applyTheme();
    if (theme === "system") systemTheme.addEventListener("change", applyTheme);
    return () => {
      systemTheme.removeEventListener("change", updateSystemTheme);
      systemTheme.removeEventListener("change", applyTheme);
    };
  }, [theme]);

  const value = useMemo<ThemePreferences>(
    () => ({
      theme,
      setTheme,
      settings,
      saveSetting,
      activeProjectId,
      setActiveProjectId,
      projects,
      setProjects,
    }),
    [theme, setTheme, settings, saveSetting, activeProjectId, setActiveProjectId, projects],
  );

  const resolvedTheme = theme === "system" ? (systemDark ? "dark" : "light") : theme;
  return (
    <MantineProvider
      theme={appTheme}
      forceColorScheme={resolvedTheme}
      colorSchemeManager={colorSchemeManager}
    >
      {!settingsLoaded || !projectsLoaded ? (
        <Center h="100dvh"><Loader /></Center>
      ) : (
        <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>
      )}
    </MantineProvider>
  );
}

export function usePreferences() {
  const preferences = useContext(ThemeContext);
  if (!preferences) throw new Error("usePreferences must be used inside PreferencesProvider");

  const { t } = useTranslation();
  const locale = (i18n.resolvedLanguage ?? i18n.language) as Locale;
  const setLocale = useCallback((nextLocale: Locale) => {
    void i18n.changeLanguage(nextLocale);
    preferences.saveSetting("locale", nextLocale);
  }, [preferences.saveSetting]);

  return {
    ...preferences,
    locale,
    setLocale,
    t,
    dateLocale: locale === "en" ? "en-US" : locale === "zh-TW" ? "zh-TW" : "zh-CN",
  };
}
