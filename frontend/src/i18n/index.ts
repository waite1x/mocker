import i18n from "i18next";
import { initReactI18next } from "react-i18next";
import en from "./locales/en/translation.json";
import zhCN from "./locales/zh-CN/translation.json";
import zhTW from "./locales/zh-TW/translation.json";

export const locales = ["en", "zh-CN", "zh-TW"] as const;
export type Locale = (typeof locales)[number];

const resources = {
  en: { translation: en },
  "zh-CN": { translation: zhCN },
  "zh-TW": { translation: zhTW },
} as const;

function isLocale(value: string): value is Locale {
  return locales.some((locale) => locale === value);
}

function getInitialLocale(): Locale {
  try {
    const saved = window.localStorage.getItem("mock-api-locale");
    if (saved && isLocale(saved)) return saved;
  } catch {
    // Continue with the browser's language when storage is unavailable.
  }

  const browserLanguage = window.navigator.language.toLowerCase();
  if (browserLanguage.startsWith("zh-tw") || browserLanguage.startsWith("zh-hk") || browserLanguage.startsWith("zh-mo") || browserLanguage.startsWith("zh-hant")) {
    return "zh-TW";
  }
  if (browserLanguage.startsWith("zh")) return "zh-CN";
  if (browserLanguage.startsWith("en")) return "en";
  return "zh-CN";
}

i18n.use(initReactI18next);

export const i18nReady = i18n.init({
  resources,
  lng: getInitialLocale(),
  supportedLngs: [...locales],
  fallbackLng: "zh-CN",
  defaultNS: "translation",
  ns: ["translation"],
  load: "currentOnly",
  returnNull: false,
  interpolation: {
    // React escapes text nodes. Never pass translated strings to innerHTML.
    escapeValue: false,
  },
  debug: import.meta.env.DEV,
});

i18n.on("languageChanged", (language) => {
  const locale = isLocale(language) ? language : "zh-CN";
  document.documentElement.lang = locale;
  try {
    window.localStorage.setItem("mock-api-locale", locale);
  } catch {
    // The active locale remains available for this session without storage.
  }
});

export default i18n;
