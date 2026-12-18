import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import i18n, { locales, type Locale } from "@/i18n";
import { Center, createTheme, Loader, MantineProvider } from "@mantine/core";
import { api } from "@/lib/client-api";

export type { Locale } from "@/i18n";
export type Theme = "light" | "dark" | "system";

type ThemePreferences = {
  theme: Theme;
  setTheme: (theme: Theme) => void;
  settings: Record<string, string>;
  saveSetting: (key: string, value: string) => void;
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
  primaryColor: "violet",
  primaryShade: { light: 4, dark: 5 },
  autoContrast: true,
});

const ThemeContext = createContext<ThemePreferences | null>(null);

export function PreferencesProvider({ children }: { children: ReactNode }) {
  const [theme, setThemeState] = useState<Theme>("light");
  const [settings, setSettings] = useState<Record<string, string>>({});
  const [settingsLoaded, setSettingsLoaded] = useState(false);
  const [systemDark, setSystemDark] = useState(() => window.matchMedia("(prefers-color-scheme: dark)").matches);
  const settingsWriteQueues = useRef(new Map<string, Promise<void>>());

  useEffect(() => {
    let active = true;
    api<{ data: Record<string, string> }>("/api/settings")
      .then(({ data }) => {
        if (!active) return;
        setSettings(data);
        if (data.theme === "dark" || data.theme === "system") setThemeState(data.theme);
        if (locales.some((locale) => locale === data.locale)) void i18n.changeLanguage(data.locale);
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
    }),
    [theme, setTheme, settings, saveSetting],
  );

  const resolvedTheme = theme === "system" ? (systemDark ? "dark" : "light") : theme;
  return (
    <MantineProvider
      theme={appTheme}
      forceColorScheme={resolvedTheme}
      colorSchemeManager={colorSchemeManager}
    >
      {!settingsLoaded ? (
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

