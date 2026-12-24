import { useState } from "react";
import { useTranslation } from "react-i18next";
import { LoaderCircle } from "lucide-react";
import type { PreparedImage } from "../lib/images";
import { btn, btnPrimary, input } from "../lib/ui";
import { Modal } from "./Modal";

export function ImageInsertDialog({
  image,
  busy,
  onCancel,
  onConfirm,
}: {
  image: PreparedImage;
  busy: boolean;
  onCancel: () => void;
  onConfirm: (filename: string, alt: string) => void;
}) {
  const { t } = useTranslation();
  const [filename, setFilename] = useState(image.filename);
  const [alt, setAlt] = useState(image.filename.replace(/\.[^.]+$/, ""));
  const sizeKb = Math.round(image.size / 1024);

  return (
    <Modal title={t("image.insertTitle")} onClose={onCancel} width={480}>
      <div className="flex gap-4">
        <div className="flex h-[120px] w-[160px] shrink-0 items-center justify-center overflow-hidden rounded-lg border border-line bg-paper">
          <img src={image.dataURL} alt="" className="max-h-full max-w-full object-contain" />
        </div>
        <div className="min-w-0 flex-1 space-y-3">
          <label className="block">
            <span className="mb-1 block text-[12px] text-muted">{t("image.filename")}</span>
            <input
              value={filename}
              onChange={(e) => setFilename(e.target.value)}
              className={`${input} font-mono text-[12px]`}
            />
          </label>
          <label className="block">
            <span className="mb-1 block text-[12px] text-muted">{t("image.alt")}</span>
            <input value={alt} onChange={(e) => setAlt(e.target.value)} className={input} />
          </label>
          <p className="text-[11px] text-faint">
            {image.compressed
              ? t("image.compressedHint", { from: Math.round(image.originalSize / 1024), to: sizeKb })
              : t("image.sizeHint", { size: sizeKb })}
          </p>
        </div>
      </div>
      <div className="mt-4 flex justify-end gap-2">
        <button type="button" className={btn} onClick={onCancel} disabled={busy}>
          {t("common.cancel")}
        </button>
        <button
          type="button"
          className={btnPrimary}
          disabled={busy || !filename.trim()}
          onClick={() => onConfirm(filename.trim(), alt.trim())}
        >
          {busy && <LoaderCircle size={14} className="animate-spin" />}
          {t("image.insert")}
        </button>
      </div>
    </Modal>
  );
}
