import { useState } from "react";
import { useTranslation } from "react-i18next";
import { btn, btnPrimary, input } from "../lib/ui";
import { Modal } from "./Modal";

export interface ImageEditValue {
  src: string;
  previewSrc: string;
  alt: string;
  caption: string;
  width: number | null;
}

export function ImageEditDialog({
  image,
  onCancel,
  onSave,
}: {
  image: ImageEditValue;
  onCancel: () => void;
  onSave: (alt: string, caption: string, width: number | null) => void;
}) {
  const { t } = useTranslation();
  const [alt, setAlt] = useState(image.alt);
  const [caption, setCaption] = useState(image.caption);
  const [width, setWidth] = useState(image.width ? String(image.width) : "");

  const parsedWidth = (() => {
    if (width.trim() === "") return null;
    const n = Number(width);
    return Number.isFinite(n) && n > 0 ? Math.round(n) : null;
  })();

  return (
    <Modal title={t("image.editTitle")} onClose={onCancel} width={600}>
      <div className="flex gap-4">
        <div className="flex h-[180px] w-[220px] shrink-0 items-center justify-center overflow-hidden rounded-lg border border-line bg-paper">
          {image.previewSrc ? (
            <img src={image.previewSrc} alt="" className="max-h-full max-w-full object-contain" />
          ) : null}
        </div>
        <div className="min-w-0 flex-1 space-y-3">
          <label className="block">
            <span className="mb-1 block text-[12px] text-muted">{t("image.alt")}</span>
            <input value={alt} onChange={(e) => setAlt(e.target.value)} className={input} />
          </label>
          <label className="block">
            <span className="mb-1 block text-[12px] text-muted">{t("image.caption")}</span>
            <input
              value={caption}
              onChange={(e) => setCaption(e.target.value)}
              placeholder={t("image.captionPlaceholder")}
              className={input}
            />
          </label>
          <label className="block">
            <span className="mb-1 block text-[12px] text-muted">{t("image.width")}</span>
            <div className="flex items-center gap-2">
              <input
                type="number"
                min={40}
                max={2400}
                value={width}
                onChange={(e) => setWidth(e.target.value)}
                placeholder={t("image.widthAuto")}
                className={`${input} w-[120px]`}
              />
              <input
                type="range"
                min={120}
                max={1200}
                step={10}
                value={Math.min(1200, parsedWidth ?? 600)}
                onChange={(e) => setWidth(e.target.value)}
                className="flex-1 accent-[var(--accent)]"
                disabled={parsedWidth === null && width.trim() === ""}
              />
              <button
                type="button"
                className={`${btn} px-2 py-1 text-[12px]`}
                onClick={() => setWidth("")}
              >
                {t("image.widthAuto")}
              </button>
            </div>
          </label>
          <p className="break-all font-mono text-[10.5px] text-faint">{image.src}</p>
        </div>
      </div>
      <div className="mt-4 flex justify-end gap-2">
        <button type="button" className={btn} onClick={onCancel}>
          {t("common.cancel")}
        </button>
        <button
          type="button"
          className={btnPrimary}
          onClick={() => onSave(alt.trim(), caption.trim(), parsedWidth)}
        >
          {t("image.saveEdit")}
        </button>
      </div>
    </Modal>
  );
}
