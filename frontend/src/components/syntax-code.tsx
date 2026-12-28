import { useLayoutEffect, useRef, type ComponentProps, type UIEvent } from "react";
import { Button, Textarea } from "@mantine/core";
import { AlignLeft } from "lucide-react";
import hljs from "highlight.js/lib/core";
import json from "highlight.js/lib/languages/json";
import xml from "highlight.js/lib/languages/xml";
import "highlight.js/styles/github.css";
import "./syntax-code.css";
import { usePreferences } from "@/lib/preferences";

export type BodySyntax = "json" | "xml" | "text";

hljs.registerLanguage("json", json);
hljs.registerLanguage("xml", xml);

export function detectBodySyntax(value: string, contentType = ""): BodySyntax {
  if (/json/i.test(contentType)) return "json";
  if (/xml/i.test(contentType)) return "xml";
  if (!value.trim()) return "text";
  const detected = hljs.highlightAuto(value, ["json", "xml"]);
  return detected.relevance > 0 && (detected.language === "json" || detected.language === "xml")
    ? detected.language
    : "text";
}

function SyntaxMarkup({ value, syntax }: { value: string; syntax: BodySyntax }) {
  if (syntax === "text") return <code className="hljs syntax-highlight">{value}</code>;
  const result = hljs.highlight(value, { language: syntax, ignoreIllegals: true });
  return <code className="hljs syntax-highlight" dangerouslySetInnerHTML={{ __html: result.value }} />;
}

export function SyntaxCode({
  value,
  contentType,
  syntax,
  className = "",
}: {
  value: string;
  contentType?: string;
  syntax?: BodySyntax;
  className?: string;
}) {
  const resolvedSyntax = syntax ?? detectBodySyntax(value, contentType);
  return (
    <pre
      className={`syntax-code-block overflow-x-auto whitespace-pre-wrap break-all rounded border p-3 font-mono text-xs ${className}`}
    >
      <SyntaxMarkup value={value} syntax={resolvedSyntax} />
    </pre>
  );
}

export function formatSyntaxText(value: string, syntax: Exclude<BodySyntax, "text">) {
  if (syntax === "json") {
    try { return JSON.stringify(JSON.parse(value), null, 2); } catch { return value; }
  }
  const tokens = value.trim().match(/<!--[^]*?-->|<!\[CDATA\[[^]*?\]\]>|<[^>]+>|[^<]+/g) ?? [];
  let depth = 0;
  const lines: string[] = [];
  for (const token of tokens) {
    const part = token.trim();
    if (!part) continue;
    if (/^<\//.test(part)) depth = Math.max(0, depth - 1);
    lines.push(`${"  ".repeat(depth)}${part}`);
    if (/^<[^!?/][^>]*>$/.test(part) && !/\/>$/.test(part)) depth += 1;
  }
  return lines.join("\n");
}

type SyntaxTextareaProps = ComponentProps<typeof Textarea> & {
  syntax: Exclude<BodySyntax, "text">;
  onFormat?: (value: string) => void;
};

export function SyntaxTextarea({ syntax, value, onScroll, onFormat, ...props }: SyntaxTextareaProps) {
  const { t } = usePreferences();
  const highlightRef = useRef<HTMLPreElement>(null);
  const inputRef = useRef<HTMLTextAreaElement>(null);
  useLayoutEffect(() => {
    const input = inputRef.current;
    const layer = highlightRef.current;
    if (!input || !layer) return;
    // Match the editable viewport even when a scrollbar takes up space.
    const align = () => {
      layer.style.width = `${input.clientWidth}px`;
      layer.style.height = `${input.clientHeight}px`;
      layer.scrollTop = input.scrollTop;
      layer.scrollLeft = input.scrollLeft;
    };
    align();
    const observer = new ResizeObserver(align);
    observer.observe(input);
    if (layer.parentElement) observer.observe(layer.parentElement);
    window.addEventListener("resize", align);
    return () => {
      observer.disconnect();
      window.removeEventListener("resize", align);
    };
  }, []);
  const text = typeof value === "string" ? value : String(value ?? "");
  function syncScroll(event: UIEvent<HTMLTextAreaElement>) {
    if (highlightRef.current) {
      highlightRef.current.scrollTop = event.currentTarget.scrollTop;
      highlightRef.current.scrollLeft = event.currentTarget.scrollLeft;
    }
    onScroll?.(event);
  }

  return (
    <div>
      {onFormat && (
        <div className="mb-1 flex justify-end">
          <Button size="xs" variant="subtle" leftSection={<AlignLeft size={14} />} onClick={() => onFormat(formatSyntaxText(text, syntax))}>
            {t("httpRequest.format")}
          </Button>
        </div>
      )}
      <div className="syntax-editor-surface relative">
        <pre
          ref={highlightRef}
          aria-hidden="true"
          className="pointer-events-none absolute top-px left-px z-0 m-0 select-none overflow-hidden rounded bg-transparent"
        >
          <SyntaxMarkup value={text} syntax={syntax} />
          {text.endsWith("\n") ? " " : null}
        </pre>
        <Textarea
          {...props}
          ref={inputRef}
          value={value}
          onScroll={syncScroll}
          className={`relative z-10 ${props.className ?? ""}`}
          styles={{
            input: {
              color: "transparent",
              WebkitTextFillColor: "transparent",
              caretColor: "var(--mantine-color-text)",
              backgroundColor: "transparent",
            },
          }}
        />
      </div>
    </div>
  );
}
