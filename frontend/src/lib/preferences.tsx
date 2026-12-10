import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import i18n, { type Locale } from "@/i18n";

export type { Locale } from "@/i18n";
export type Theme = "light" | "dark";

type ThemePreferences = {
  theme: Theme;
  toggleTheme: () => void;
};

const ThemeContext = createContext<ThemePreferences | null>(null);

function readTheme(): Theme {
  try {
    return window.localStorage.getItem("mock-api-theme") === "dark" ? "dark" : "light";
  } catch {
    return "light";
  }
}

export function PreferencesProvider({ children }: { children: ReactNode }) {
  const [theme, setTheme] = useState<Theme>(readTheme);

  useEffect(() => {
    document.documentElement.classList.toggle("dark", theme === "dark");
    document.documentElement.style.colorScheme = theme;
    try {
      window.localStorage.setItem("mock-api-theme", theme);
    } catch {
      // Theme still works for this session when browser storage is unavailable.
    }
  }, [theme]);

  const value = useMemo<ThemePreferences>(() => ({
    theme,
    toggleTheme: () => setTheme((current) => current === "light" ? "dark" : "light"),
  }), [theme]);

  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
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
