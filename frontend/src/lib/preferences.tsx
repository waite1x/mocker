import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import i18n, { type Locale } from "@/i18n";
import { createTheme, MantineProvider } from "@mantine/core";

export type { Locale } from "@/i18n";
export type Theme = "light" | "dark" | "system";

type ThemePreferences = {
  theme: Theme;
  setTheme: (theme: Theme) => void;
};

const appTheme = createTheme({
  primaryColor: "violet",
  primaryShade: { light: 4, dark: 5 },
  autoContrast: true,
});

const ThemeContext = createContext<ThemePreferences | null>(null);

function readTheme(): Theme {
  try {
    const stored = window.localStorage.getItem("mock-api-theme");
    return stored === "dark" || stored === "system" ? stored : "light";
  } catch {
    return "light";
  }
}

export function PreferencesProvider({ children }: { children: ReactNode }) {
  const [theme, setTheme] = useState<Theme>(readTheme);
  const [systemDark, setSystemDark] = useState(() => window.matchMedia("(prefers-color-scheme: dark)").matches);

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
    try {
      window.localStorage.setItem("mock-api-theme", theme);
    } catch {
      // Theme still works for this session when browser storage is unavailable.
    }

    return () => {
      systemTheme.removeEventListener("change", updateSystemTheme);
      systemTheme.removeEventListener("change", applyTheme);
    };
  }, [theme]);

  const value = useMemo<ThemePreferences>(
    () => ({
      theme,
      setTheme,
    }),
    [theme],
  );

  const resolvedTheme = theme === "system" ? (systemDark ? "dark" : "light") : theme;
  return (
    <MantineProvider theme={appTheme} forceColorScheme={resolvedTheme}>
      <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>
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
  }, []);

  return {
    ...preferences,
    locale,
    setLocale,
    t,
    dateLocale: locale === "en" ? "en-US" : locale === "zh-TW" ? "zh-TW" : "zh-CN",
  };
}

