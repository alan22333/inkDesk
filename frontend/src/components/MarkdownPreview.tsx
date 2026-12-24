import { useEffect, useMemo, useRef } from "react";
import { useTranslation } from "react-i18next";
import { Clipboard } from "@wailsio/runtime";
import { renderMarkdown } from "../lib/markdown";
import { shouldResolveImageSrc } from "../lib/imageSrc";
import { resolveSiteImage } from "../lib/siteImages";

let mermaidSeq = 0;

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

export function MarkdownPreview({
  source,
  postPath,
  className,
}: {
  source: string;
  postPath?: string;
  className?: string;
}) {
  const { t, i18n } = useTranslation();
  const html = useMemo(() => renderMarkdown(source), [source]);
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const root = ref.current;
    if (!root) return;
    let cancelled = false;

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
      void import("mermaid")
        .then(async ({ default: mermaid }) => {
          if (cancelled) return;
          mermaid.initialize({
            startOnLoad: false,
            securityLevel: "strict",
            theme: isDarkTheme() ? "dark" : "default",
          });
          for (const node of mermaidNodes) {
            try {
              const id = `ink-mermaid-${++mermaidSeq}-${Date.now()}`;
              const { svg } = await mermaid.render(id, node.textContent ?? "");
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

    return () => {
      cancelled = true;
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
