import { useEffect, useMemo, useRef } from "react";
import { useTranslation } from "react-i18next";
import { Clipboard } from "@wailsio/runtime";
import { renderMarkdown } from "../lib/markdown";
import { shouldResolveImageSrc } from "../lib/imageSrc";
import { resolveSiteImage } from "../lib/siteImages";

let mermaidSeq = 0;
const mermaidCache = new Map<string, Promise<string>>();

interface MermaidRenderer {
  render(id: string, text: string): Promise<{ svg: string }>;
}

// Re-rendering every diagram while typing makes long documents with charts
// laggy; identical diagram text for the same theme reuses the previous SVG.
function renderMermaidCached(
  mermaid: MermaidRenderer,
  theme: string,
  source: string
): Promise<string> {
  const key = `${theme}\n${source}`;
  const hit = mermaidCache.get(key);
  if (hit) return hit;
  const id = `ink-mermaid-${++mermaidSeq}-${Date.now()}`;
  const pending = mermaid
    .render(id, source)
    .then(({ svg }) => svg)
    .catch((err) => {
      mermaidCache.delete(key);
      throw err;
    });
  if (mermaidCache.size >= 60) {
    for (const old of Array.from(mermaidCache.keys()).slice(0, 20)) mermaidCache.delete(old);
  }
  mermaidCache.set(key, pending);
  return pending;
}

async function copyText(text: string): Promise<boolean> {
  try {
    await Clipboard.SetText(text);
    return true;
  } catch {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch {
      return false;
    }
  }
}

function isDarkTheme(): boolean {
  const mode = document.documentElement.dataset.appearance;
  if (mode === "dark") return true;
  if (mode === "light") return false;
  return typeof window !== "undefined" && window.matchMedia("(prefers-color-scheme: dark)").matches;
}

function makeCodeButton(label: string, onClick: (btn: HTMLButtonElement) => void): HTMLButtonElement {
  const btn = document.createElement("button");
  btn.type = "button";
  btn.className = "md-code-btn";
  btn.textContent = label;
  btn.addEventListener("click", (e) => {
    e.preventDefault();
    e.stopPropagation();
    onClick(btn);
  });
  return btn;
}

export interface PreviewImageInfo {
  src: string;
  previewSrc: string;
  alt: string;
  caption: string;
  width: number | null;
}

export function MarkdownPreview({
  source,
  postPath,
  className,
  onEditImage,
  onResizeImage,
  onOpenLink,
}: {
  source: string;
  postPath?: string;
  className?: string;
  onEditImage?: (info: PreviewImageInfo) => void;
  onResizeImage?: (src: string, width: number) => void;
  /** Return true when the link was handled (internal post or external browser). */
  onOpenLink?: (href: string) => boolean;
}) {
  const { t, i18n } = useTranslation();
  const html = useMemo(() => renderMarkdown(source), [source]);
  const ref = useRef<HTMLDivElement>(null);
  const editRef = useRef(onEditImage);
  editRef.current = onEditImage;
  const resizeRef = useRef(onResizeImage);
  resizeRef.current = onResizeImage;
  const openLinkRef = useRef(onOpenLink);
  openLinkRef.current = onOpenLink;

  useEffect(() => {
    const root = ref.current;
    if (!root) return;
    let cancelled = false;

    const onClick = (e: MouseEvent) => {
      const target = e.target as HTMLElement | null;
      const anchor = target?.closest?.("a[href]") as HTMLAnchorElement | null;
      if (!anchor || !root.contains(anchor)) return;
      const href = anchor.getAttribute("href");
      if (!href) return;
      if (openLinkRef.current?.(href)) {
        e.preventDefault();
        e.stopPropagation();
      }
    };
    root.addEventListener("click", onClick);

    // Resolve site- and post-relative images through the backend.
    const images = Array.from(root.querySelectorAll("img")).filter(
      (img) => !img.dataset.resolved && shouldResolveImageSrc(img.getAttribute("src") ?? "")
    );
    for (const img of images) {
      const src = img.getAttribute("src") ?? "";
      img.dataset.resolved = "1";
      void resolveSiteImage(src, postPath).then((dataUrl) => {
        if (!cancelled && dataUrl && img.isConnected) img.src = dataUrl;
      });
    }

    // Mermaid diagrams: convert fenced mermaid blocks into render targets.
    const mermaidNodes: HTMLElement[] = [];
    for (const pre of Array.from(root.querySelectorAll("pre"))) {
      const code = pre.querySelector("code");
      if (!code || !code.classList.contains("language-mermaid")) continue;
      const host = document.createElement("div");
      host.className = "mermaid";
      host.textContent = code.textContent ?? "";
      pre.replaceWith(host);
      mermaidNodes.push(host);
    }
    if (mermaidNodes.length > 0) {
      const theme = isDarkTheme() ? "dark" : "default";
      void import("mermaid")
        .then(async ({ default: mermaid }) => {
          if (cancelled) return;
          mermaid.initialize({
            startOnLoad: false,
            securityLevel: "strict",
            theme,
          });
          for (const node of mermaidNodes) {
            try {
              const svg = await renderMermaidCached(mermaid, theme, node.textContent ?? "");
              if (!cancelled && node.isConnected) node.innerHTML = svg;
            } catch {
              node.classList.add("md-mermaid-error");
            }
          }
        })
        .catch(() => {
          for (const node of mermaidNodes) node.classList.add("md-mermaid-error");
        });
    }

    // Code blocks: language label, copy button and fold for tall blocks.
    for (const pre of Array.from(root.querySelectorAll("pre"))) {
      if (pre.dataset.enhanced) continue;
      pre.dataset.enhanced = "1";
      const code = pre.querySelector("code");
      const lang = code
        ? Array.from(code.classList)
            .find((c) => c.startsWith("language-"))
            ?.slice("language-".length)
        : "";
      const wrapper = document.createElement("div");
      wrapper.className = "md-code-wrap";
      const head = document.createElement("div");
      head.className = "md-code-head";
      const label = document.createElement("span");
      label.className = "md-code-lang";
      label.textContent = lang || "code";
      head.appendChild(label);
      const actions = document.createElement("div");
      actions.className = "md-code-actions";
      const copy = makeCodeButton(t("editor.codeCopy"), (btn) => {
        void copyText(code?.textContent ?? pre.textContent ?? "").then((ok) => {
          if (!ok) return;
          btn.textContent = t("editor.codeCopied");
          window.setTimeout(() => {
            btn.textContent = t("editor.codeCopy");
          }, 1500);
        });
      });
      actions.appendChild(copy);
      head.appendChild(actions);
      pre.parentNode?.insertBefore(wrapper, pre);
      wrapper.appendChild(head);
      wrapper.appendChild(pre);
      if (pre.scrollHeight > 360) {
        wrapper.classList.add("is-collapsed");
        const fold = makeCodeButton(t("editor.codeExpand"), (btn) => {
          const collapsed = wrapper.classList.toggle("is-collapsed");
          btn.textContent = t(collapsed ? "editor.codeExpand" : "editor.codeCollapse");
        });
        actions.insertBefore(fold, copy);
      }
    }

    // Make images editable (click) and resizable (drag handle via CSS resize).
    const cleanups: (() => void)[] = [];
    for (const img of Array.from(root.querySelectorAll("img"))) {
      if (img.dataset.enhanced) continue;
      img.dataset.enhanced = "1";
      const originalSrc = img.getAttribute("src") ?? "";
      const alt = img.getAttribute("alt") ?? "";
      const caption = img.getAttribute("title") ?? img.dataset.caption ?? "";
      const widthAttr = img.getAttribute("width");
      const parsedWidth = widthAttr && Number(widthAttr) > 0 ? Number(widthAttr) : null;
      img.dataset.originalSrc = originalSrc;
      img.dataset.caption = caption;
      if (caption) img.removeAttribute("title");
      img.classList.add("md-editable-image");

      const click = (e: MouseEvent) => {
        e.preventDefault();
        e.stopPropagation();
        editRef.current?.({
          src: originalSrc,
          previewSrc: img.currentSrc || img.src,
          alt,
          caption,
          width: parsedWidth ?? (Number(img.dataset.userWidth) || null),
        });
      };
      img.addEventListener("click", click);
      cleanups.push(() => img.removeEventListener("click", click));

      let wrapper: HTMLElement;
      if (caption) {
        const figure = document.createElement("figure");
        figure.className = "md-figure md-image-wrap";
        const cap = document.createElement("figcaption");
        cap.textContent = caption;
        img.replaceWith(figure);
        figure.appendChild(img);
        figure.appendChild(cap);
        wrapper = figure;
      } else {
        const span = document.createElement("span");
        span.className = "md-image-wrap";
        img.replaceWith(span);
        span.appendChild(img);
        wrapper = span;
      }
      if (parsedWidth) wrapper.style.width = `${parsedWidth}px`;
      img.style.maxWidth = "100%";

      let base = 0;
      let ready = false;
      let timer = 0;
      let observer: ResizeObserver | null = null;
      let lastWindowWidth = window.innerWidth;
      const startObserve = () => {
        if (!wrapper.isConnected) return;
        const rect = wrapper.getBoundingClientRect();
        if (rect.width > 0 && !parsedWidth) {
          wrapper.style.width = `${Math.round(rect.width)}px`;
          img.style.width = "100%";
          img.style.height = "auto";
        }
        observer = new ResizeObserver((entries) => {
          const w = Math.round(entries[0].contentRect.width);
          if (!ready || window.innerWidth !== lastWindowWidth) {
            lastWindowWidth = window.innerWidth;
            base = w;
            ready = true;
            return;
          }
          if (Math.abs(w - base) < 4) return;
          window.clearTimeout(timer);
          timer = window.setTimeout(() => {
            base = w;
            img.dataset.userWidth = String(w);
            resizeRef.current?.(originalSrc, w);
          }, 350);
        });
        observer.observe(wrapper);
      };
      const init = () => requestAnimationFrame(startObserve);
      if (img.complete) init();
      else img.addEventListener("load", init, { once: true });
      cleanups.push(() => {
        observer?.disconnect();
        window.clearTimeout(timer);
      });
    }

    return () => {
      cancelled = true;
      root.removeEventListener("click", onClick);
      for (const fn of cleanups) fn();
    };
  }, [html, postPath, t, i18n.language]);

  return (
    <div
      ref={ref}
      className={`md-body mx-auto w-full max-w-[760px] px-8 py-6 ${className ?? ""}`}
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
}
