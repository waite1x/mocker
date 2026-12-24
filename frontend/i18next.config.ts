import { defineConfig } from "i18next-cli";

export default defineConfig({
  locales: ["en", "zh-CN", "zh-TW"],
  extract: {
    input: ["src/**/*.{ts,tsx}"],
    ignore: ["src/i18n/index.ts", "src/lib/preferences.tsx"],
    output: "src/i18n/locales/{{language}}/{{namespace}}.json",
    defaultNS: "translation",
    primaryLanguage: "en",
    removeUnusedKeys: false,
    useTranslationNames: ["useTranslation", "usePreferences"],
    acceptedAttributes: {
      option: ["!value"],
    },
  },
  status: {
    ignoreKeys: ["light", "dark", "system"],
  },
  types: {
    input: ["src/i18n/locales/en/translation.json"],
    output: "src/i18next.d.ts",
  },
});
