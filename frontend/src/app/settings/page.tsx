import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { PageHeading } from "@/components/page-heading";
import { usePreferences } from "@/lib/preferences";
import enHelp from "@/content/help.en.md?raw";
import zhCNHelp from "@/content/help.zh-CN.md?raw";
import zhTWHelp from "@/content/help.zh-TW.md?raw";

const helpByLocale = { en: enHelp, "zh-CN": zhCNHelp, "zh-TW": zhTWHelp };

export default function SettingsPage() {
  const { locale } = usePreferences();
  const content = helpByLocale[locale] ?? zhCNHelp;
  return <>
    <PageHeading title={locale === "zh-CN" ? "帮助" : locale === "zh-TW" ? "說明" : "Help"} />
    <article className="min-w-0 max-w-5xl space-y-5 text-sm leading-6 [&_h1]:text-2xl [&_h1]:font-semibold [&_h2]:mt-8 [&_h2]:border-b [&_h2]:pb-2 [&_h2]:text-xl [&_h2]:font-semibold [&_h3]:mt-5 [&_h3]:text-base [&_h3]:font-semibold [&_p]:my-3 [&_ul]:my-3 [&_ul]:list-disc [&_ul]:space-y-1 [&_ul]:pl-6 [&_ol]:my-3 [&_ol]:list-decimal [&_ol]:space-y-1 [&_ol]:pl-6 [&_li]:pl-1 [&_pre]:my-4 [&_pre]:overflow-x-auto [&_pre]:rounded-lg [&_pre]:bg-neutral-100 [&_pre]:p-4 [&_pre]:text-xs [&_code]:rounded [&_code]:bg-neutral-100 [&_code]:px-1 [&_code]:py-0.5 [&_pre_code]:bg-transparent [&_pre_code]:p-0">
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        components={{
          table: ({ children, ...props }) => (
            <div className="my-4 max-w-full overflow-x-auto rounded-lg border border-neutral-200">
              <table {...props} className="w-full min-w-max border-collapse text-left text-sm">
                {children}
              </table>
            </div>
          ),
          thead: ({ children, ...props }) => <thead {...props} className="bg-neutral-100">{children}</thead>,
          th: ({ children, ...props }) => <th {...props} className="whitespace-nowrap border-b border-r border-neutral-200 px-3 py-2 font-semibold last:border-r-0">{children}</th>,
          td: ({ children, ...props }) => <td {...props} className="border-r border-b border-neutral-200 px-3 py-2 align-top last:border-r-0">{children}</td>,
        }}
      >
        {content}
      </ReactMarkdown>
    </article>
  </>;
}
