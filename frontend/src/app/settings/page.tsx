import { Markdown } from "@lobehub/ui";
import { PageHeading } from "@/components/page-heading";
import { usePreferences } from "@/lib/preferences";
import enHelp from "../../../../backend/help/help.en.md?raw";
import zhCNHelp from "../../../../backend/help/help.zh-CN.md?raw";
import zhTWHelp from "../../../../backend/help/help.zh-TW.md?raw";

const helpByLocale = { en: enHelp, "zh-CN": zhCNHelp, "zh-TW": zhTWHelp };

export default function SettingsPage() {
  const { locale } = usePreferences();
  const content = helpByLocale[locale] ?? zhCNHelp;
  return (
    <>
      <PageHeading title={locale === "zh-CN" ? "帮助" : locale === "zh-TW" ? "說明" : "Help"} />
      <div className="mx-auto max-w-3xl">
        <Markdown>{content}</Markdown>
      </div>
    </>
  );
}
