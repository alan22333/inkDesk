import { useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Check, Clipboard as ClipboardIcon, Copy, LoaderCircle } from "lucide-react";
import { Clipboard } from "@wailsio/runtime";
import { shouldResolveImageSrc } from "../lib/imageSrc";
import { resolveSiteImage } from "../lib/siteImages";
import {
  RICH_THEMES,
  copyRichText,
  htmlToPlainText,
  renderRichText,
} from "../lib/richtext";
import { btn, btnPrimary } from "../lib/ui";
import { useApp } from "../store";
import { ErrorBox } from "./ErrorBox";
import { Modal } from "./Modal";
import { errorInfo, type ErrorInfo } from "../lib/errors";

export function RichTextDialog({
  source,
  postPath,
  siteUrl,
  onClose,
}: {
  source: string;
  postPath: string;
  siteUrl?: string;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const toast = useApp((s) => s.toast);
  const [themeId, setThemeId] = useState(RICH_THEMES[0].id);
  const [embedImages, setEmbedImages] = useState(true);
  const [html, setHtml] = useState("");
  const [plain, setPlain] = useState("");
  const [rendering, setRendering] = useState(true);
  const [err, setErr] = useState<ErrorInfo | null>(null);
  const [copied, setCopied] = useState(false);

  const theme = useMemo(
    () => RICH_THEMES.find((x) => x.id === themeId) ?? RICH_THEMES[0],
    [themeId]
  );

  useEffect(() => {
    let alive = true;
    setRendering(true);
    setErr(null);
    setCopied(false);
    const resolveImage = async (src: string): Promise<string | null> => {
      if (!shouldResolveImageSrc(src)) return null;
      if (embedImages) {
        const data = await resolveSiteImage(src, postPath);
        return data || null;
      }
      if (src.startsWith("/") && siteUrl) {
        return siteUrl.replace(/\/+$/, "") + src;
      }
      return null;
    };
    renderRichText(source, theme, { resolveImage })
      .then((out) => {
        if (!alive) return;
        setHtml(out);
        setPlain(htmlToPlainText(out));
        setRendering(false);
      })
      .catch((e) => {
        if (!alive) return;
        setErr(errorInfo(e));
        setRendering(false);
      });
    return () => {
      alive = false;
    };
  }, [source, theme, embedImages, postPath, siteUrl]);

  const copyRich = async () => {
    if (rendering || !html) return;
    const ok = await copyRichText(html, plain);
    if (ok) {
      setCopied(true);
      toast("info", t("richtext.copied"));
      window.setTimeout(() => setCopied(false), 2000);
    } else {
      toast("error", t("richtext.copyFailed"));
    }
  };

  const copyHtmlSource = async () => {
    if (!html) return;
    try {
      await Clipboard.SetText(html);
      toast("info", t("richtext.htmlCopied"));
    } catch (e) {
      toast("error", t("richtext.copyFailed"), e instanceof Error ? e.message : undefined);
    }
  };

  return (
    <Modal title={t("richtext.title")} onClose={onClose} width={760}>
      <div className="space-y-3">
        <p className="text-[12px] leading-relaxed text-muted">{t("richtext.desc")}</p>

        <div>
          <div className="mb-1.5 text-[12px] font-medium text-muted">{t("richtext.theme")}</div>
          <div className="grid grid-cols-3 gap-2">
            {RICH_THEMES.map((th) => {
              const active = th.id === themeId;
              return (
                <button
                  key={th.id}
                  type="button"
                  onClick={() => setThemeId(th.id)}
                  className={`flex items-center gap-2 rounded-xl border px-3 py-2 text-left transition-colors ${
                    active
                      ? "border-accent bg-accent-soft"
                      : "border-line bg-raised hover:bg-hover"
                  }`}
                >
                  <span
                    className="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg text-[12px] font-semibold text-white"
                    style={{ background: th.accent, fontFamily: th.font }}
                  >
                    A
                  </span>
                  <span className="min-w-0 flex-1">
                    <span className={`block truncate text-[12.5px] ${active ? "font-medium text-accent" : "text-ink"}`}>
                      {t(th.nameKey)}
                    </span>
                    <span className="mt-1 flex gap-0.5">
                      <span className="h-1.5 w-5 rounded-full" style={{ background: th.accent }} />
                      <span className="h-1.5 w-5 rounded-full" style={{ background: th.codeKeyword }} />
                      <span className="h-1.5 w-5 rounded-full" style={{ background: th.codeString }} />
                    </span>
                  </span>
                  {active && <Check size={14} className="shrink-0 text-accent" />}
                </button>
              );
            })}
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-[12px] text-muted">
          <label className="flex cursor-pointer items-center gap-1.5">
            <input
              type="checkbox"
              checked={embedImages}
              onChange={(e) => setEmbedImages(e.target.checked)}
              className="h-3.5 w-3.5"
            />
            {t("richtext.embedImages")}
          </label>
          <span className="text-[11.5px] text-faint">{t("richtext.note")}</span>
        </div>

        {err && <ErrorBox info={err} />}

        <div className="relative max-h-[320px] overflow-auto rounded-xl border border-line bg-white p-4">
          {rendering && (
            <div className="absolute inset-0 z-10 flex items-center justify-center gap-2 bg-white/80 text-[12px] text-muted">
              <LoaderCircle size={14} className="animate-spin" />
              {t("richtext.rendering")}
            </div>
          )}
          {html ? (
            <div
              className="richtext-preview"
              dangerouslySetInnerHTML={{ __html: html }}
            />
          ) : (
            !rendering && <div className="py-8 text-center text-[12px] text-faint">{t("richtext.empty")}</div>
          )}
        </div>

        <div className="flex flex-wrap justify-end gap-2 pt-1">
          <button type="button" className={btn} onClick={onClose}>
            {t("common.close")}
          </button>
          <button
            type="button"
            className={btn}
            disabled={rendering || !html}
            onClick={() => void copyHtmlSource()}
          >
            <ClipboardIcon size={14} />
            {t("richtext.copyHtml")}
          </button>
          <button
            type="button"
            className={btnPrimary}
            disabled={rendering || !html}
            onClick={() => void copyRich()}
          >
            {copied ? <Check size={14} /> : <Copy size={14} />}
            {copied ? t("richtext.copiedButton") : t("richtext.copy")}
          </button>
        </div>
      </div>
    </Modal>
  );
}
