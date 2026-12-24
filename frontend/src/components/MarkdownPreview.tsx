import { useMemo } from "react";
import { renderMarkdown } from "../lib/markdown";

export function MarkdownPreview({
  source,
  className,
}: {
  source: string;
  className?: string;
}) {
  const html = useMemo(() => renderMarkdown(source), [source]);
  return (
    <div
      className={`md-body mx-auto w-full max-w-[760px] px-8 py-6 ${className ?? ""}`}
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
}
