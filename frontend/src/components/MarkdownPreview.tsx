import { useEffect, useMemo, useRef } from "react";
import { renderMarkdown } from "../lib/markdown";
import { shouldResolveImageSrc } from "../lib/imageSrc";
import { resolveSiteImage } from "../lib/siteImages";

export function MarkdownPreview({
  source,
  postPath,
  className,
}: {
  source: string;
  postPath?: string;
  className?: string;
}) {
  const html = useMemo(() => renderMarkdown(source), [source]);
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const root = ref.current;
    if (!root) return;
    let cancelled = false;
    const images = Array.from(root.querySelectorAll("img")).filter(
      (img) => !img.dataset.resolved && shouldResolveImageSrc(img.getAttribute("src") ?? ""),
    );
    for (const img of images) {
      const src = img.getAttribute("src") ?? "";
      img.dataset.resolved = "1";
      void resolveSiteImage(src, postPath).then((dataUrl) => {
        if (!cancelled && dataUrl && img.isConnected) img.src = dataUrl;
      });
    }
    return () => {
      cancelled = true;
    };
  }, [html, postPath]);

  return (
    <div
      ref={ref}
      className={`md-body mx-auto w-full max-w-[760px] px-8 py-6 ${className ?? ""}`}
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
}
