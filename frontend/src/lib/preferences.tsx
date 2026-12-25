import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import i18n, { locales, type Locale } from "@/i18n";
import { Center, createTheme, Loader, MantineProvider, NavLink, type MantineColorsTuple } from "@mantine/core";
import { api } from "@/lib/client-api";
import { readBrowserStorage, writeBrowserStorage } from "@/lib/browser-storage";

export type { Locale } from "@/i18n";
export const themeOptions = ["light", "dark", "system"] as const;
export type Theme = (typeof themeOptions)[number];

const primaryColorStorageKey = "reqmocker:primary-color";
export const defaultPrimaryColor = "#228be6";
export const themeColorPresets = [
  "#228be6",
  "#15aabf",
  "#12b886",
  "#40c057",
  "#82c91e",
  "#fab005",
  "#fd7e14",
  "#fa5252",
  "#e64980",
  "#be4bdb",
  "#7950f2",
  "#495057",
];

type ThemePreferences = {
  theme: Theme;
  setTheme: (theme: Theme) => void;
  primaryColor: string;
  setPrimaryColor: (color: string) => void;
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
  set: () => undefined,
  subscribe: () => undefined,
  unsubscribe: () => undefined,
  clear: () => undefined,
};

export function normalizeThemeColor(value: string) {
  const match = /^#?([0-9a-f]{3}|[0-9a-f]{6})$/i.exec(value.trim());
  if (!match) return null;
  const hex = match[1].length === 3
    ? match[1].split("").map((character) => character.repeat(2)).join("")
    : match[1];
  return `#${hex.toLowerCase()}`;
}

function mixHex(base: string, target: [number, number, number], amount: number) {
  const channels = [1, 3, 5].map((offset) => Number.parseInt(base.slice(offset, offset + 2), 16));
  return `#${channels
    .map((channel, index) => Math.round(channel + (target[index] - channel) * amount).toString(16).padStart(2, "0"))
    .join("")}`;
}

function createPrimaryPalette(color: string): MantineColorsTuple {
  const white: [number, number, number] = [255, 255, 255];
  const black: [number, number, number] = [0, 0, 0];
  return [
    mixHex(color, white, 0.92),
    mixHex(color, white, 0.82),
    mixHex(color, white, 0.68),
    mixHex(color, white, 0.48),
    mixHex(color, white, 0.24),
    color,
    mixHex(color, black, 0.14),
    mixHex(color, black, 0.28),
    mixHex(color, black, 0.42),
    mixHex(color, black, 0.56),
  ];
}

function createAppTheme(primaryColor: string) {
  return createTheme({
    components: {
      NavLink: NavLink.extend({
        styles: { root: { borderRadius: "var(--mantine-radius-default)" } },
      }),
    },
    colors: {
      appPrimary: createPrimaryPalette(primaryColor),
    },
    primaryColor: "appPrimary",
    primaryShade: 5,
    autoContrast: true,
  });
}

const ThemeContext = createContext<ThemePreferences | null>(null);

export function PreferencesProvider({ children }: { children: ReactNode }) {
  const [theme, setThemeState] = useState<Theme>("light");
  const [primaryColor, setPrimaryColorState] = useState(() => {
    const stored = readBrowserStorage<unknown>(primaryColorStorageKey, defaultPrimaryColor);
    return typeof stored === "string" ? normalizeThemeColor(stored) ?? defaultPrimaryColor : defaultPrimaryColor;
  });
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

  const setPrimaryColor = useCallback((color: string) => {
    const normalized = normalizeThemeColor(color);
    if (!normalized) return;
    setPrimaryColorState(normalized);
    writeBrowserStorage(primaryColorStorageKey, normalized);
  }, []);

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
      primaryColor,
      setPrimaryColor,
      settings,
      saveSetting,
      activeProjectId,
      setActiveProjectId,
      projects,
      setProjects,
    }),
    [theme, setTheme, primaryColor, setPrimaryColor, settings, saveSetting, activeProjectId, setActiveProjectId, projects],
  );

  const resolvedTheme = theme === "system" ? (systemDark ? "dark" : "light") : theme;
  const appTheme = useMemo(() => createAppTheme(primaryColor), [primaryColor]);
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
