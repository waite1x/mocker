import { Typography, Container } from "@mantine/core";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { PageHeading } from "@/components/page-heading";
import { usePreferences } from "@/lib/preferences";
import { locales } from "@/i18n";
import enHelp from "../../../../backend/help/help.en.md?raw";
import zhCNHelp from "../../../../backend/help/help.zh-CN.md?raw";
import zhTWHelp from "../../../../backend/help/help.zh-TW.md?raw";

const helpByLocale = [enHelp, zhCNHelp, zhTWHelp] as const;

export default function SettingsPage() {
  const { locale, t } = usePreferences();
  const content = helpByLocale[locales.indexOf(locale)] ?? zhCNHelp;
  return (
    <>
      <PageHeading title={t("app.help")} />
      <Container size="md" px={0}>
        <Typography>
          <ReactMarkdown remarkPlugins={[remarkGfm]}>{content}</ReactMarkdown>
        </Typography>
      </Container>
    </>
  );
}
