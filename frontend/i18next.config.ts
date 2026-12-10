import { defineConfig } from "i18next-cli";

export default defineConfig({
  locales: ["en", "zh-CN", "zh-TW"],
  extract: {
    input: ["src/**/*.{ts,tsx}"],
    ignore: ["src/i18n/index.ts"],
    output: "src/i18n/locales/{{language}}/{{namespace}}.json",
    defaultNS: "translation",
    primaryLanguage: "en",
    useTranslationNames: ["useTranslation", "usePreferences"],
  },
  status: {
    ignoreKeys: ["en", "zh-CN", "zh-TW"],
  },
  types: {
    input: ["src/i18n/locales/en/translation.json"],
    output: "src/i18next.d.ts",
  },
});
